package toolrun

import (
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
