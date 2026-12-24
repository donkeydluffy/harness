package toolrun

import (
	"os"
	"syscall"
	"unsafe"
)

func tryRunLock(f *os.File) error {
	var offset syscall.Overlapped
	ok, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx").Call(f.Fd(), 3, 0, 1, 0, uintptr(unsafe.Pointer(&offset)))
	if ok == 0 {
		return err
	}
	return nil
}

func groupExited(pid int) bool { return false }
