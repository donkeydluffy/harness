package lock

import (
	"os"
	"syscall"
	"unsafe"
)

var fileLock = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")

func acquire(f *os.File, write bool) error {
	flags := uintptr(1)
	if write {
		flags = 2
	}
	start := new(syscall.Overlapped)
	result, _, failure := fileLock.Call(f.Fd(), flags, 0, 1, 0, uintptr(unsafe.Pointer(start)))
	if result != 0 {
		return nil
	}
	if !write && failure == syscall.Errno(33) {
		return ErrApprovalBusy
	}
	return failure
}
