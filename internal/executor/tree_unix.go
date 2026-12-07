//go:build unix

package executor

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// groupTree is a process group led by the shell.
type groupTree struct{ pgid int }

// rawCommand does nothing on Unix: the command is one argument to sh -c.
func rawCommand(*exec.Cmd, string) {}

// prepare puts the shell in a new process group.
func prepare(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// attach returns the tree of a started shell; the group id is its pid.
func attach(cmd *exec.Cmd) (tree, error) {
	return &groupTree{pgid: cmd.Process.Pid}, nil
}

// terminate sends SIGTERM to the whole group, so its processes can clean up.
func (g *groupTree) terminate() bool {
	_ = syscall.Kill(-g.pgid, syscall.SIGTERM) // ESRCH: already gone
	return true
}

// waitGone polls until the group is empty, the deadline passes or killNow
// is closed.
func (g *groupTree) waitGone(deadline time.Time, killNow <-chan struct{}) {
	for time.Now().Before(deadline) {
		if err := syscall.Kill(-g.pgid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}
		select {
		case <-killNow:
			return
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// kill sends SIGKILL to the whole group. A group that is already gone is fine.
func (g *groupTree) kill() {
	_ = syscall.Kill(-g.pgid, syscall.SIGKILL) // ESRCH: already gone
}

// afterExit kills what is left of the group and polls, for about a second,
// until no process of it remains.
func (g *groupTree) afterExit() {
	g.kill()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(-g.pgid, 0); errors.Is(err, syscall.ESRCH) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (g *groupTree) release() {}

// signalName names the signal that ended the process.
func signalName(st *os.ProcessState) string {
	if ws, ok := st.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		return ws.Signal().String()
	}
	return "unknown"
}
