package executor

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// found returns a lookPath that finds each name under dir, the way PATH would.
func found(dir string) func(string) (string, error) {
	return func(name string) (string, error) { return dir + name, nil }
}

func notFound(string) (string, error) { return "", exec.ErrNotFound }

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
		got, err := resolveShell(host{goos: tc.goos, lookPath: notFound}, "", "echo hi")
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
		look := func(name string) (string, error) {
			if tc.goos == "windows" {
				name += ".exe"
			}
			return dir + name, nil
		}
		got, err := resolveShell(host{goos: tc.goos, lookPath: look, systemRoot: `C:\Windows`}, tc.name, "x")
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
	look := func(string) (string, error) { t.Fatal("sh was looked up on the PATH"); return "", nil }
	got, err := resolveShell(host{goos: "linux", lookPath: look}, "sh", "x")
	if err != nil || got.program != "/bin/sh" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestResolveShell_CmdIsTheDefaultOnWindows(t *testing.T) {
	t.Setenv("COMSPEC", `D:\sys\cmd.exe`)
	want, _ := resolveShell(host{goos: "windows", lookPath: notFound}, "", "dir")
	got, err := resolveShell(host{goos: "windows", lookPath: notFound}, "cmd", "dir")
	if err != nil || !reflect.DeepEqual(got, want) || !got.raw {
		t.Fatalf("cmd = %+v, %v; want the default %+v", got, err, want)
	}
}

func TestResolveShell_WindowsOnlyShellsOffWindows(t *testing.T) {
	for _, name := range []string{"cmd", "powershell"} {
		for _, goos := range []string{"linux", "darwin"} {
			_, err := resolveShell(host{goos: goos, lookPath: found("/usr/bin/")}, name, "x")
			if !errors.Is(err, ErrShellNotFound) || !strings.Contains(err.Error(), "only available on Windows") {
				t.Errorf("%s on %s: %v", name, goos, err)
			}
		}
	}
}

func TestResolveShell_UnknownNameIsRefused(t *testing.T) {
	for _, name := range []string{"zsh", "/bin/bash", "bash -x", "PWSH", "./bash"} {
		_, err := resolveShell(host{goos: "linux", lookPath: found("/usr/bin/")}, name, "x")
		if err == nil || errors.Is(err, ErrShellNotFound) {
			t.Errorf("%q: err = %v, want an unknown-shell error", name, err)
		}
	}
}

func TestResolveShell_NotFoundHasAClearMessage(t *testing.T) {
	for _, look := range []func(string) (string, error){
		notFound,
		func(string) (string, error) { return "bash", exec.ErrDot },  // found in the current directory
		func(string) (string, error) { return "./bash", nil },        // relative result
		func(string) (string, error) { return "", os.ErrPermission }, // any other failure
	} {
		_, err := resolveShell(host{goos: "linux", lookPath: look}, "bash", "x")
		if !errors.Is(err, ErrShellNotFound) {
			t.Fatalf("err = %v, want ErrShellNotFound", err)
		}
		if want := `shell "bash" was not found on this host`; !strings.Contains(err.Error(), want) {
			t.Errorf("message %q lacks %q", err, want)
		}
	}
}

func TestResolveShell_WindowsRefusals(t *testing.T) {
	h := func(path string) host {
		return host{goos: "windows", systemRoot: `C:\Windows`, lookPath: func(string) (string, error) { return path, nil }}
	}
	for _, tc := range []struct{ name, path, mention string }{
		{"bash", `C:\Windows\System32\bash.exe`, "Git for Windows"},
		{"bash", `c:\windows\system32\BASH.EXE`, "Git for Windows"},
		{"bash", `C:\Users\me\AppData\Local\Microsoft\WindowsApps\bash.exe`, "Git for Windows"},
		{"sh", `C:\Windows\System32\sh.exe`, "Git for Windows"},
		{"bash", `C:\tools\bash.cmd`, ".exe"},
		{"bash", `C:\tools\bash.bat`, ".exe"},
		{"pwsh", `C:\tools\pwsh.cmd`, ".exe"},
		{"bash", `bash.exe`, "not found"},
	} {
		_, err := resolveShell(h(tc.path), tc.name, "x")
		if !errors.Is(err, ErrShellNotFound) || !strings.Contains(err.Error(), tc.mention) {
			t.Errorf("%s at %s: err = %v, want a refusal mentioning %q", tc.name, tc.path, err, tc.mention)
		}
	}
	// Windows PowerShell lives under System32, and is allowed there.
	if _, err := resolveShell(h(`C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`), "powershell", "x"); err != nil {
		t.Errorf("powershell under System32: %v", err)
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
// then covered by the table tests above.
func installed(t *testing.T, name string) {
	t.Helper()
	if _, err := LookShell(name); err != nil {
		t.Skipf("%s is not installed: %v", name, err)
	}
}

func TestStart_NamedShellKeepsExitCodeAndOutput(t *testing.T) {
	for _, name := range []string{"sh", "bash", "pwsh"} {
		t.Run(name, func(t *testing.T) {
			installed(t, name)
			run := "echo out-" + name + "; echo err-" + name + " 1>&2; exit 3"
			if name == "pwsh" {
				run = "Write-Output out-pwsh; [Console]::Error.WriteLine('err-pwsh'); exit 3"
			}
			res, err := Execute(context.Background(), Request{Run: run, Shell: name, Dir: t.TempDir()})
			if err != nil || res.Err != nil {
				t.Fatalf("Execute: %v, %v", err, res.Err)
			}
			if res.ExitCode == nil || *res.ExitCode != 3 {
				t.Fatalf("exit code = %v, want 3", res.ExitCode)
			}
			if !strings.Contains(res.Stdout, "out-"+name) || !strings.Contains(res.Stderr, "err-"+name) {
				t.Errorf("stdout %q, stderr %q", res.Stdout, res.Stderr)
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
	if runtime.GOOS == "windows" {
		t.Skip("a planted bash.exe cannot be made here; the .exe and WSL rules have table tests")
	}
	dir := t.TempDir()
	marker := filepath.Join(dir, "planted-ran")
	script := "#!/bin/sh\necho planted > '" + marker + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "bash"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", ".") // the current directory is on the PATH
	t.Chdir(dir)
	res, err := Execute(context.Background(), Request{Run: "echo hi", Shell: "bash", Dir: dir})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !errors.Is(res.Err, ErrShellNotFound) {
		t.Fatalf("res.Err = %v, want ErrShellNotFound", res.Err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("the bash planted in the working directory ran")
	}
}

func TestStart_StepEnvPathDoesNotChooseTheShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell lookup by the step's PATH is covered by the table tests")
	}
	installed(t, "bash")
	dir := t.TempDir()
	marker := filepath.Join(dir, "planted-ran")
	if err := os.WriteFile(filepath.Join(dir, "bash"), []byte("#!/bin/sh\necho planted > '"+marker+"'\n"), 0o755); err != nil {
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
	if runtime.GOOS == "windows" {
		t.Skip("covered by the tree tests; a named shell on Windows needs one installed")
	}
	installed(t, "bash")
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
