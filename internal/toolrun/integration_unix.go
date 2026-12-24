//go:build !windows

package toolrun

import (
	"os"
	"os/exec"
	"syscall"
)

func tryRunLock(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) }
func prepareGroup(c *exec.Cmd)    { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }
func groupExited(pid int) bool    { return syscall.Kill(-pid, 0) == syscall.ESRCH }
func groupReaped(pid int) bool    { return groupExited(pid) }
