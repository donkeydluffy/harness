package toolrun

import (
	"github.com/donkeydluffy/harness/internal/workspace"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// 标记只保留不透明身份。无法取得环境身份仍可在锁内正常运行，但不允许跨进程恢复。
func markerPrefix(name, id, checkout, environment string) string {
	return "v2:" + name + ":" + id + ":" + workspace.Digest([]byte(runtime.GOOS+"\x00"+checkout+"\x00"+environment)) + ":pid="
}
func origin(root *os.Root) (string, string) {
	host, e := os.Hostname()
	boot := executionDomain()
	if e != nil || host == "" || boot == "" {
		return "", ""
	}
	return checkoutID(root), host + "\x00" + boot
}
func canRecover(raw, name, id, checkout, environment string, exited func(string, int) bool) bool {
	if id == "" || checkout == "" || environment == "" {
		return false
	}
	value, ok := strings.CutPrefix(raw, markerPrefix(name, id, checkout, environment))
	pidText, complete := strings.CutSuffix(value, ":started")
	pid, e := strconv.ParseInt(pidText, 10, 32)
	return ok && complete && e == nil && pid > 0 && strconv.FormatInt(pid, 10) == pidText && exited(id, int(pid))
}
