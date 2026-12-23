package lock

import (
	"os"
	"syscall"
	"unsafe"
)

// 同步句柄上阻塞等待独占首字节，句柄关闭或进程退出时系统释放锁。
func lockWriter(f *os.File) error {
	return lockRange(f, 2)
}

func tryReader(f *os.File) error {
	// LOCKFILE_FAIL_IMMEDIATELY，未设置排他位即为共享。
	err := lockRange(f, 1)
	if err == syscall.Errno(33) {
		return ErrApprovalBusy
	} // ERROR_LOCK_VIOLATION
	return err
}

func lockRange(f *os.File, flags uintptr) error {
	var offset syscall.Overlapped
	ok, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx").Call(f.Fd(), flags, 0, 1, 0, uintptr(unsafe.Pointer(&offset)))
	if ok == 0 {
		return err
	}
	return nil
}
