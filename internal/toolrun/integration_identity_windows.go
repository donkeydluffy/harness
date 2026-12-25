package toolrun

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func executionDomain() string {
	// SystemBootEnvironmentInformation 的首字段为本次启动的 GUID。
	var info [4]uint64
	query := syscall.NewLazyDLL("ntdll.dll").NewProc("NtQuerySystemInformation")
	if query.Find() != nil {
		return ""
	}
	status, _, _ := query.Call(90, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), 0)
	if status != 0 || info[0] == 0 && info[1] == 0 {
		return ""
	}
	return string(unsafe.Slice((*byte)(unsafe.Pointer(&info)), 16))
}

func checkoutID(root *os.Root) string {
	f, e := root.Open(".")
	if e != nil {
		return ""
	}
	defer f.Close()
	var info syscall.ByHandleFileInformation
	if syscall.GetFileInformationByHandle(syscall.Handle(f.Fd()), &info) != nil {
		return ""
	}
	return fmt.Sprintf("%s:%d:%d:%d", root.Name(), info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow)
}
