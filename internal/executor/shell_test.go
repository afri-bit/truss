package executor

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// found returns a host whose PATH holds one file for each name, under dir.
func found(goos, dir string) host {
	return host{goos: goos, candidates: func(name string) []string { return []string{dir + name} }}
}

// listing returns a host whose PATH holds exactly these files, in this order.
func listing(goos string, paths ...string) host {
	return host{goos: goos, candidates: func(string) []string { return paths }}
}

func empty(goos string) host {
	return host{goos: goos, candidates: func(string) []string { return nil }}
}

func TestResolveShell_AbsentKeepsTodaysStart(t *testing.T) {
	t.Setenv("COMSPEC", `C:\Windows\System32\cmd.exe`)
	for _, tc := range []struct {
		goos string
		want shellStart
	}{
		{"linux", shellStart{program: "/bin/sh", args: []string{"-c", "echo hi"}}},
		{"darwin", shellStart{program: "/bin/sh", args: []string{"-c", "echo hi"}}},
		{"windows", shellStart{program: `C:\Windows\System32\cmd.exe`, args: []string{"/c", "echo hi"}, raw: true}},
	} {
		got, err := resolveShell(empty(tc.goos), "", "echo hi")
		if err != nil {
			t.Fatalf("%s: %v", tc.goos, err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, want %+v", tc.goos, got, tc.want)
		}
	}
}

func TestResolveShell_ArgumentsPerShell(t *testing.T) {
	psArgs := func(run string) []string { return []string{"-NoProfile", "-NonInteractive", "-Command", run} }
	for _, tc := range []struct {
		goos, name string
		want       shellStart
	}{
		{"linux", "sh", shellStart{program: "/bin/sh", args: []string{"-c", "x"}}},
		{"linux", "bash", shellStart{program: "/usr/bin/bash", args: []string{"-c", "x"}}},
		{"linux", "pwsh", shellStart{program: "/usr/bin/pwsh", args: psArgs("x")}},
		{"windows", "pwsh", shellStart{program: `C:\Program Files\PowerShell\7\pwsh.exe`, args: psArgs("x")}},
		{"windows", "powershell", shellStart{program: `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`, args: psArgs("x")}},
		{"windows", "bash", shellStart{program: `C:\Program Files\Git\bin\bash.exe`, args: []string{"-c", "x"}}},
		{"windows", "sh", shellStart{program: `C:\Program Files\Git\usr\bin\sh.exe`, args: []string{"-c", "x"}}},
	} {
		dir := "/usr/bin/"
		switch tc.name {
		case "pwsh":
			if tc.goos == "windows" {
				dir = `C:\Program Files\PowerShell\7\`
			}
		case "powershell":
			dir = `C:\Windows\System32\WindowsPowerShell\v1.0\`
		case "bash":
			if tc.goos == "windows" {
				dir = `C:\Program Files\Git\bin\`
			}
		case "sh":
			dir = `C:\Program Files\Git\usr\bin\`
		}
		file := tc.name
		if tc.goos == "windows" {
			file += ".exe"
		}
		got, err := resolveShell(listing(tc.goos, dir+file), tc.name, "x")
		if err != nil {
			t.Fatalf("%s on %s: %v", tc.name, tc.goos, err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s on %s: got %+v, want %+v", tc.name, tc.goos, got, tc.want)
		}
	}
}

func TestResolveShell_ShIsFixedOnUnix(t *testing.T) {
	// sh on Linux and macOS is /bin/sh, not whatever sh the PATH holds.
	h := host{goos: "linux", candidates: func(string) []string { t.Fatal("sh was looked up on the PATH"); return nil }}
	got, err := resolveShell(h, "sh", "x")
	if err != nil || got.program != "/bin/sh" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestResolveShell_CmdIsTheDefaultOnWindows(t *testing.T) {
	t.Setenv("COMSPEC", `D:\sys\cmd.exe`)
	want, _ := resolveShell(empty("windows"), "", "dir")
	got, err := resolveShell(empty("windows"), "cmd", "dir")
	if err != nil || !reflect.DeepEqual(got, want) || !got.raw {
		t.Fatalf("cmd = %+v, %v; want the default %+v", got, err, want)
	}
}

func TestResolveShell_WindowsOnlyShellsOffWindows(t *testing.T) {
	for _, name := range []string{"cmd", "powershell"} {
		for _, goos := range []string{"linux", "darwin"} {
			_, err := resolveShell(found(goos, "/usr/bin/"), name, "x")
			if !errors.Is(err, ErrShellNotFound) || !strings.Contains(err.Error(), "only available on Windows") {
				t.Errorf("%s on %s: %v", name, goos, err)
			}
		}
	}
}

func TestResolveShell_UnknownNameIsRefused(t *testing.T) {
	for _, name := range []string{"zsh", "/bin/bash", "bash -x", "PWSH", "./bash"} {
		_, err := resolveShell(found("linux", "/usr/bin/"), name, "x")
		if err == nil || errors.Is(err, ErrShellNotFound) {
			t.Errorf("%q: err = %v, want an unknown-shell error", name, err)
		}
	}
}

func TestResolveShell_NotFoundHasAClearMessage(t *testing.T) {
	for _, h := range []host{
		empty("linux"),
		listing("linux", "./bash"), // relative: the current directory
		listing("linux", "bash"),
	} {
		_, err := resolveShell(h, "bash", "x")
		if !errors.Is(err, ErrShellNotFound) {
			t.Fatalf("err = %v, want ErrShellNotFound", err)
		}
		if want := `shell "bash" was not found on this host`; !strings.Contains(err.Error(), want) {
			t.Errorf("message %q lacks %q", err, want)
		}
	}
}

func TestResolveShell_WindowsRefusesTheWSLLauncherInEveryForm(t *testing.T) {
	for _, path := range []string{
		`C:\Windows\System32\bash.exe`,
		`c:\windows\system32\BASH.EXE`,
		`C:/Windows/System32/bash.exe`,
		`\\?\C:\Windows\System32\bash.exe`,
		`\\localhost\C$\Windows\System32\bash.exe`,
		`C:\Windows.\System32\bash.exe`,
		`C:\x\..\Windows\System32\bash.exe`,
		`C:\Windows\Sysnative\bash.exe`,
		`C:\Windows\SysWOW64\bash.exe`,
		`C:\Users\me\AppData\Local\Microsoft\WindowsApps\bash.exe`,
	} {
		for _, name := range []string{"bash", "sh"} {
			_, err := resolveShell(listing("windows", path), name, "x")
			if !errors.Is(err, ErrShellNotFound) || !strings.Contains(err.Error(), "Git for Windows") {
				t.Errorf("%s at %s: err = %v, want a refusal that names Git for Windows", name, path, err)
			}
		}
	}
}

func TestResolveShell_WindowsSkipsWhatItRefusesAndTakesTheNextMatch(t *testing.T) {
	git := `C:\Program Files\Git\bin\bash.exe`
	for _, tc := range []struct {
		name  string
		paths []string
	}{
		{"the WSL launcher comes first", []string{`C:\Windows\System32\bash.exe`, git}},
		{"a .cmd comes first", []string{`C:\tools\bash.cmd`, git}},
		{"a relative entry comes first", []string{`bash.exe`, git}},
	} {
		got, err := resolveShell(listing("windows", tc.paths...), "bash", "x")
		if err != nil || got.program != git {
			t.Errorf("%s: got %q, %v; want %q", tc.name, got.program, err, git)
		}
	}
	// Nothing acceptable on the PATH: the WSL launcher is named, a .cmd is just not found.
	if _, err := resolveShell(listing("windows", `C:\Windows\System32\bash.exe`), "bash", "x"); err == nil || !strings.Contains(err.Error(), "WSL") {
		t.Errorf("only the launcher: err = %v", err)
	}
	if _, err := resolveShell(listing("windows", `C:\tools\bash.cmd`), "bash", "x"); !errors.Is(err, ErrShellNotFound) {
		t.Errorf("only a .cmd: err = %v", err)
	}
}

func TestResolveShell_WindowsPowerShellMayLiveInSystem32(t *testing.T) {
	for _, name := range []string{"powershell", "pwsh"} {
		path := `C:\Windows\System32\WindowsPowerShell\v1.0\` + name + `.exe`
		if _, err := resolveShell(listing("windows", path), name, "x"); err != nil {
			t.Errorf("%s under System32: %v", name, err)
		}
	}
}

func TestPathCandidates_SkipsRelativeAndEmptyEntries(t *testing.T) {
	dir := t.TempDir()
	file := "zshellprobe"
	if runtime.GOOS == "windows" {
		file += ".exe"
	}
	if err := os.WriteFile(filepath.Join(dir, file), []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	for _, path := range []string{".", "", string(os.PathListSeparator), "." + string(os.PathListSeparator) + ".."} {
		t.Setenv("PATH", path)
		if got := pathCandidates(runtime.GOOS, "zshellprobe"); len(got) != 0 {
			t.Errorf("PATH %q: found %v in the current directory", path, got)
		}
	}
	t.Setenv("PATH", dir)
	if got := pathCandidates(runtime.GOOS, "zshellprobe"); len(got) != 1 {
		t.Errorf("PATH %q: got %v, want the file", dir, got)
	}
}

func TestPathCandidates_SkipsDirectoriesAndFilesThatCannotRun(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	name := "zdirprobe"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := pathCandidates(runtime.GOOS, "zdirprobe"); len(got) != 0 {
		t.Errorf("a directory was taken for a shell: %v", got)
	}
	if runtime.GOOS == "windows" {
		return // there is no exec bit to test
	}
	if err := os.WriteFile(filepath.Join(dir, "znoexec"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := pathCandidates(runtime.GOOS, "znoexec"); len(got) != 0 {
		t.Errorf("a file without the exec bit was taken for a shell: %v", got)
	}
}

func TestShells_AreTheFiveNames(t *testing.T) {
	want := []string{"bash", "cmd", "powershell", "pwsh", "sh"}
	got := Shells()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Shells() = %v, want %v", got, want)
	}
}

// installed skips the test when the shell is not on this machine; the shell is
// then covered by the table tests above. A shell listed in TRUSS_REQUIRE_SHELLS
// (comma separated, set by CI where the runner has it) fails instead, so a skip
// cannot hide a gap.
func installed(t *testing.T, name string) {
	t.Helper()
	_, err := LookShell(name)
	if err == nil {
		return
	}
	for _, required := range strings.Split(os.Getenv("TRUSS_REQUIRE_SHELLS"), ",") {
		if strings.TrimSpace(required) == name {
			t.Fatalf("%s is required here but cannot be used: %v", name, err)
		}
	}
	t.Skipf("%s is not installed: %v", name, err)
}

func TestStart_NamedShellKeepsExitCodeAndOutput(t *testing.T) {
	for _, tc := range []struct{ name, run string }{
		{"sh", "echo out-sh; echo err-sh 1>&2; exit 3"},
		{"bash", "echo out-bash; echo err-bash 1>&2; exit 3"},
		{"pwsh", "Write-Output out-pwsh; [Console]::Error.WriteLine('err-pwsh'); exit 3"},
		{"powershell", "Write-Output out-powershell; [Console]::Error.WriteLine('err-powershell'); exit 3"},
		{"cmd", "echo out-cmd& echo err-cmd 1>&2& exit /b 3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if (tc.name == "cmd" || tc.name == "powershell") && runtime.GOOS != "windows" {
				t.Skip("Windows only")
			}
			installed(t, tc.name)
			res, err := Execute(context.Background(), Request{Run: tc.run, Shell: tc.name, Dir: t.TempDir()})
			if err != nil || res.Err != nil {
				t.Fatalf("Execute: %v, %v", err, res.Err)
			}
			if res.ExitCode == nil || *res.ExitCode != 3 {
				t.Fatalf("exit code = %v, want 3", res.ExitCode)
			}
			if !strings.Contains(res.Stdout, "out-"+tc.name) || !strings.Contains(res.Stderr, "err-"+tc.name) {
				t.Errorf("stdout %q, stderr %q", res.Stdout, res.Stderr)
			}
		})
	}
}

// The run text reaches the shell as written: quotes, a space-separated pair and
// a literal percent sign survive the quoting TRUSS builds for each OS.
func TestStart_NamedShellGetsTheRunTextAsWritten(t *testing.T) {
	for _, tc := range []struct{ name, run, want string }{
		{"sh", `printf '%s|' "a b" 'c d' '%PATH%'`, "a b|c d|%PATH%|"},
		{"bash", `printf '%s|' "a b" 'c d' '%PATH%'`, "a b|c d|%PATH%|"},
		{"pwsh", `Write-Host -NoNewline ("a b|" + 'c d|' + '%PATH%|')`, "a b|c d|%PATH%|"},
		{"powershell", `Write-Host -NoNewline ("a b|" + 'c d|' + '%PATH%|')`, "a b|c d|%PATH%|"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "powershell" && runtime.GOOS != "windows" {
				t.Skip("Windows only")
			}
			installed(t, tc.name)
			res, err := Execute(context.Background(), Request{Run: tc.run, Shell: tc.name, Dir: t.TempDir()})
			if err != nil || res.Err != nil || res.ExitCode == nil || *res.ExitCode != 0 {
				t.Fatalf("Execute: %v, %+v", err, res)
			}
			if got := strings.TrimSpace(res.Stdout); got != tc.want {
				t.Errorf("stdout = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStart_MissingShellHasNoExitCodeAndStartsNothing(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // an empty folder: no shell on it
	marker := filepath.Join(t.TempDir(), "ran")
	res, err := Execute(context.Background(), Request{Run: "echo x > " + marker, Shell: "pwsh"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if res.ExitCode != nil || !errors.Is(res.Err, ErrShellNotFound) {
		t.Fatalf("res = %+v, want no exit code and ErrShellNotFound", res)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Error("the command ran")
	}
}

func TestStart_ShellFromTheWorkingDirectoryIsNotRun(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "planted-ran")
	file := "bash"
	if runtime.GOOS == "windows" {
		file += ".exe" // never run: only found or not
	}
	script := "#!/bin/sh\necho planted > '" + marker + "'\n"
	if err := os.WriteFile(filepath.Join(dir, file), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	for _, path := range []string{".", "", string(os.PathListSeparator)} {
		t.Setenv("PATH", path) // the current directory is on the PATH
		res, err := Execute(context.Background(), Request{Run: "echo hi", Shell: "bash", Dir: dir})
		if err != nil {
			t.Fatalf("PATH %q: Execute: %v", path, err)
		}
		if !errors.Is(res.Err, ErrShellNotFound) {
			t.Fatalf("PATH %q: res.Err = %v, want ErrShellNotFound", path, res.Err)
		}
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("the bash planted in the working directory ran")
	}
}

func TestStart_StepEnvPathDoesNotChooseTheShell(t *testing.T) {
	installed(t, "bash")
	dir := t.TempDir()
	marker := filepath.Join(dir, "planted-ran")
	planted := "bash"
	if runtime.GOOS == "windows" {
		planted += ".exe" // never run: only found or not
	}
	if err := os.WriteFile(filepath.Join(dir, planted), []byte("#!/bin/sh\necho planted > '"+marker+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	res, err := Execute(context.Background(), Request{Run: "exit 0", Shell: "bash", Env: env, Dir: dir})
	if err != nil || res.Err != nil {
		t.Fatalf("Execute: %v, %v", err, res.Err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("the step's own PATH chose the shell")
	}
}

func TestStart_StoppingANamedShellEndsItsTree(t *testing.T) {
	installed(t, "bash") // Git's bash on Windows has sleep and wait too
	ctx, cancel := context.WithCancel(context.Background())
	p, err := Start(ctx, Request{Run: "sleep 30 & sleep 30; wait", Shell: "bash", Dir: t.TempDir(), KillTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(300*time.Millisecond, cancel)
	done := make(chan Result, 1)
	go func() { done <- p.Wait(ctx) }()
	select {
	case res := <-done:
		if !res.Stopped {
			t.Errorf("Stopped = false: %+v", res)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the stopped bash step did not end")
	}
}
