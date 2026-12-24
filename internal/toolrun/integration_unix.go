//go:build !windows

package toolrun

import (
	"os"
	"os/exec"
	"syscall"
)

func tryRunLock(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) }
func groupExited(pid int) bool    { return syscall.Kill(-pid, 0) == syscall.ESRCH }

func previousExited(_ string, pid int) bool { return groupExited(pid) }

func runGroup(c *exec.Cmd, _ string, started func(int) error) (int, bool, error) {
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if e := c.Start(); e != nil {
		return -1, true, e
	}
	pid := c.Process.Pid
	saved := started(pid)
	_ = c.Wait()
	if !groupExited(pid) {
		return -1, false, syscall.EBUSY
	}
	if saved != nil {
		return -1, true, saved
	}
	if c.ProcessState == nil {
		return -1, false, syscall.ECHILD
	}
	return c.ProcessState.ExitCode(), true, nil
}
