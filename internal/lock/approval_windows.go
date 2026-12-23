package lock

import (
	"os"
	"syscall"
	"unsafe"
)

// 同步句柄上阻塞等待独占首字节，句柄关闭或进程退出时系统释放锁。
func lockWriter(f *os.File) error {
	const exclusive = 2
	var offset syscall.Overlapped
	ok, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx").Call(f.Fd(), exclusive, 0, 1, 0, uintptr(unsafe.Pointer(&offset)))
	if ok == 0 {
		return err
	}
	return nil
}
