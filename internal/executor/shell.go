package executor

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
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
// of every OS are tested on any OS.
type host struct {
	goos       string
	lookPath   func(string) (string, error)
	systemRoot string
}

func thisHost() host {
	return host{goos: runtime.GOOS, lookPath: exec.LookPath, systemRoot: os.Getenv("SystemRoot")}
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
// step's environment and never relative to its folder, and refuses what a flow
// must not be able to start by accident.
func (h host) find(name string) (string, error) {
	path, err := h.lookPath(name)
	if err != nil || !h.absolute(path) { // exec.ErrDot is the current directory
		return "", shellNotFound(name)
	}
	if h.goos != "windows" {
		return path, nil
	}
	lower := strings.ToLower(strings.ReplaceAll(path, "/", `\`))
	if !strings.HasSuffix(lower, ".exe") {
		return "", &shellError{fmt.Sprintf("shell %q resolved to %s, which is not an .exe", name, path)}
	}
	// The WSL launcher starts a Linux shell outside the job object that ends a
	// step's processes, and does not see the step's paths or environment.
	if name == "bash" || name == "sh" {
		root := strings.ToLower(strings.TrimRight(strings.ReplaceAll(h.systemRoot, "/", `\`), `\`))
		if (root != "" && strings.HasPrefix(lower, root+`\`)) || strings.Contains(lower, `\windowsapps\`) {
			return "", &shellError{fmt.Sprintf("shell %q resolved to %s, the WSL launcher; install Git for Windows and put it on the PATH", name, path)}
		}
	}
	return path, nil
}

func (h host) absolute(path string) bool {
	if h.goos == "windows" {
		return strings.HasPrefix(path, `\\`) || (len(path) > 2 && path[1] == ':' && (path[2] == '\\' || path[2] == '/'))
	}
	return strings.HasPrefix(path, "/")
}

// LookShell returns the program a step would start for the shell called name
// on this host, or an error that matches ErrShellNotFound when it cannot start.
// An empty name is the host's default shell.
func LookShell(name string) (string, error) {
	st, err := resolveShell(thisHost(), name, "")
	return st.program, err
}
