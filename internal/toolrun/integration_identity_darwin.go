package toolrun

import "syscall"

func executionDomain() string {
	id, e := syscall.Sysctl("kern.bootsessionuuid")
	if e != nil {
		return ""
	}
	return id
}
