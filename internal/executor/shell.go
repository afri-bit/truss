package executor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrShellNotFound is the error, matched with errors.Is, of a step whose
// named shell cannot be used on this host: it is not installed, it is not
// offered on this OS, or it was refused (spec 034). The step does not start.
var ErrShellNotFound = errors.New("shell not found")

// shellError is an ErrShellNotFound with a message of its own.
type shellError struct{ msg string }

func (e *shellError) Error() string        { return e.msg }
func (e *shellError) Is(target error) bool { return target == ErrShellNotFound }

func shellNotFound(name string) error {
	return &shellError{fmt.Sprintf("shell %q was not found on this host", name)}
}

// Shells returns the names a step may give as its shell, sorted. Nothing else
// is a shell: a flow cannot name a program (ADR 0029).
func Shells() []string { return []string{"bash", "cmd", "powershell", "pwsh", "sh"} }

// shellStart says how a step's command is started: the program, its
// arguments, and whether the command line is built by hand (cmd.exe, which
// does not read the quoting Go writes).
type shellStart struct {
	program string
	args    []string
	raw     bool
}

// host is what resolveShell needs to know about the machine, so that the rules
// of every OS are tested on any OS. candidates lists the files called name on
// the PATH of the TRUSS process, in PATH order.
type host struct {
	goos       string
	candidates func(name string) []string
}

func thisHost() host {
	return host{goos: runtime.GOOS, candidates: func(name string) []string { return pathCandidates(runtime.GOOS, name) }}
}

// pathCandidates walks the PATH of this process. An empty or relative entry
// is the current directory, which a flow's repository can fill, so it is
// skipped. On Windows only name.exe is considered, and a link is followed so
// that the rules below see where the file really is.
func pathCandidates(goos, name string) []string {
	file := name
	if goos == "windows" {
		file += ".exe"
	}
	var out []string
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if goos == "windows" {
			dir = strings.Trim(dir, `"`) // a quoted entry; on Unix a quote is part of the name
		}
		if !filepath.IsAbs(dir) {
			continue
		}
		path := filepath.Join(dir, file)
		info, err := os.Stat(path) //nolint:gosec // G703: TRUSS's own PATH plus a fixed shell name, stat'ed here and started only after find's rules
		if err != nil || !info.Mode().IsRegular() || (goos != "windows" && info.Mode()&0o111 == 0) {
			continue
		}
		if goos == "windows" {
			if real, err := filepath.EvalSymlinks(path); err == nil {
				path = real
			}
		}
		out = append(out, path)
	}
	return out
}

// defaultStart is how a step starts without a named shell: /bin/sh, or on
// Windows %COMSPEC% (else cmd.exe) with a command line built by hand.
func defaultStart(goos, run string) shellStart {
	if goos == "windows" {
		program := os.Getenv("COMSPEC")
		if program == "" {
			program = "cmd.exe"
		}
		return shellStart{program: program, args: []string{"/c", run}, raw: true}
	}
	return shellStart{program: "/bin/sh", args: []string{"-c", run}}
}

// resolveShell decides how to start run in the shell called name. An empty
// name is the host's default, exactly as before shells could be named.
func resolveShell(h host, name, run string) (shellStart, error) {
	powershell := []string{"-NoProfile", "-NonInteractive", "-Command", run}
	switch name {
	case "":
		return defaultStart(h.goos, run), nil
	case "cmd":
		if h.goos != "windows" {
			return shellStart{}, windowsOnly(name)
		}
		return defaultStart(h.goos, run), nil
	case "sh":
		if h.goos != "windows" {
			return defaultStart(h.goos, run), nil
		}
		program, err := h.find(name)
		return shellStart{program: program, args: []string{"-c", run}}, err
	case "bash":
		program, err := h.find(name)
		return shellStart{program: program, args: []string{"-c", run}}, err
	case "pwsh":
		program, err := h.find(name)
		return shellStart{program: program, args: powershell}, err
	case "powershell":
		if h.goos != "windows" {
			return shellStart{}, windowsOnly(name)
		}
		program, err := h.find(name)
		return shellStart{program: program, args: powershell}, err
	}
	return shellStart{}, fmt.Errorf("unknown shell %q: use one of %s", name, strings.Join(Shells(), ", "))
}

func windowsOnly(name string) error {
	return &shellError{fmt.Sprintf("shell %q is only available on Windows", name)}
}

// find looks name up on the PATH of the TRUSS process, never on the PATH of a
// step's environment and never relative to its folder. It skips what a flow
// must not start by accident and takes the next match, so a WSL launcher early
// on the PATH does not hide Git's bash after it.
//
// The Windows rules read the path as text (not with filepath) so that they are
// tested on every OS.
func (h host) find(name string) (string, error) {
	var refusal error
	for _, path := range h.candidates(name) {
		if !h.absolute(path) {
			continue
		}
		if h.goos != "windows" {
			return path, nil
		}
		parts := winParts(path)
		if !strings.HasSuffix(parts[len(parts)-1], ".exe") {
			continue
		}
		// The WSL launcher starts a Linux shell outside the job object that ends a
		// step's processes, and does not see the step's paths or environment. Git
		// for Windows never lives in one of these folders.
		if (name == "bash" || name == "sh") && inWindowsFolder(parts) {
			if refusal == nil {
				refusal = &shellError{fmt.Sprintf("shell %q resolved to %s, the WSL launcher; install Git for Windows and put it on the PATH before it", name, path)}
			}
			continue
		}
		return path, nil
	}
	if refusal != nil {
		return "", refusal
	}
	return "", shellNotFound(name)
}

func (h host) absolute(path string) bool {
	if h.goos == "windows" {
		return strings.HasPrefix(path, `\\`) || (len(path) > 2 && path[1] == ':' && (path[2] == '\\' || path[2] == '/'))
	}
	return strings.HasPrefix(path, "/")
}

// winParts splits a Windows path into lower-case components the way Win32
// reads them: either slash, no \\?\ prefix, "." and ".." applied, trailing
// dots and spaces dropped.
func winParts(path string) []string {
	path = strings.TrimPrefix(strings.ReplaceAll(strings.ToLower(path), "/", `\`), `\\?\`)
	var parts []string
	for _, c := range strings.Split(path, `\`) {
		switch c {
		case "", ".":
			continue
		case "..":
			if len(parts) > 0 {
				parts = parts[:len(parts)-1]
			}
			continue
		}
		parts = append(parts, strings.TrimRight(c, ". "))
	}
	if len(parts) == 0 {
		return []string{""}
	}
	return parts
}

// inWindowsFolder reports whether a folder of the path (not the file) is one
// where Windows keeps its own launchers.
func inWindowsFolder(parts []string) bool {
	for _, dir := range parts[:len(parts)-1] {
		switch dir {
		case "system32", "sysnative", "syswow64", "windowsapps":
			return true
		}
	}
	return false
}

// LookShell returns the program a step would start for the shell called name
// on this host, or an error that matches ErrShellNotFound when it cannot start.
// An empty name is the host's default shell.
func LookShell(name string) (string, error) {
	st, err := resolveShell(thisHost(), name, "")
	return st.program, err
}
