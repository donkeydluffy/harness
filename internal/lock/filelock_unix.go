//go:build !windows

package lock

import (
	"os"
	"syscall"
)

func acquire(f *os.File, write bool) error {
	mode := syscall.LOCK_SH | syscall.LOCK_NB
	if write {
		mode = syscall.LOCK_EX
	}
	for {
		failure := syscall.Flock(int(f.Fd()), mode)
		switch failure {
		case syscall.EINTR:
			continue
		case syscall.EWOULDBLOCK:
			if !write {
				return ErrApprovalBusy
			}
		}
		return failure
	}
}
