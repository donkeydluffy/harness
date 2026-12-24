package toolrun

import (
	"os"
	"os/exec"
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
func prepareGroup(c *exec.Cmd) {}
func groupReaped(pid int) bool { return true }

// 中断后仅凭 PID 无法确定进程树退出，保留标记等待人工核实。
func groupExited(pid int) bool { return false }
