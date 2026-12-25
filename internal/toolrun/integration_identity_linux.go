package toolrun

import "os"

func executionDomain() string {
	id, e := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if e != nil || len(id) == 0 {
		return ""
	}
	pid, e := os.Readlink("/proc/self/ns/pid")
	if e != nil {
		return ""
	}
	mount, e := os.Readlink("/proc/self/ns/mnt")
	if e != nil {
		return ""
	}
	return string(id) + ":" + pid + ":" + mount
}
