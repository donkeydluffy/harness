//go:build !windows

package lock

import (
	"os"
	"syscall"
)

func lockWriter(f *os.File) error {
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			return err
		}
	}
}
