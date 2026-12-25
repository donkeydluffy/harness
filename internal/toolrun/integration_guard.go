package toolrun

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/shell"
	"github.com/donkeydluffy/harness/internal/workspace"
)

const runDir = ".harness/session/integration"

// 不删除锁文件。崩溃后尚存的子进程也可能继续写输出，不能只检查父进程。
func withRunLock(root *os.Root, name string, fn func() error) error {
	if name == "" || path.Base(name) != name || strings.ContainsAny(name, "\\:") || name == "." || name == ".." {
		return fmt.Errorf("语言名无效 %q", name)
	}
	if err := root.MkdirAll(runDir, 0700); err != nil {
		return err
	}
	f, err := root.OpenFile(path.Join(runDir, name+".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := tryRunLock(f); err != nil {
		return fmt.Errorf("%s 集成运行忙，请稍后重试：%w", name, err)
	}
	marker := runMarker(name)
	b, err := root.ReadFile(marker)
	if err == nil {
		checkout, env := origin(root)
		var rec workspace.IntegrationRun
		data, readErr := root.ReadFile(workspace.IntegrationPath(name))
		if readErr != nil || json.Unmarshal(data, &rec) != nil || rec.Language != name || rec.Complete || !canRecover(string(b), name, rec.RunID, checkout, env, previousExited) {
			return fmt.Errorf("%s 运行忙，请核查遗留进程树和备份，确认退出后再清理 %s 或换独立检出重跑", name, marker)
		}
		if e := releaseMarker(root, marker, string(b)); e != nil {
			return e
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return fn()
}

func runMarker(name string) string { return path.Join(runDir, name+".active") }

// 调用方始终持有本语言的文件锁。记录被替换或丢失时保留现场。
func checkMarker(root *os.Root, marker, expected string) error {
	st, e := root.Lstat(marker)
	if e == nil && st.Mode().IsRegular() {
		b, err := root.ReadFile(marker)
		if err == nil && string(b) == expected {
			return nil
		}
	}
	return fmt.Errorf("运行标记已变化，请核查 %s", marker)
}

func releaseMarker(root *os.Root, marker, expected string) error {
	if e := checkMarker(root, marker, expected); e != nil {
		return e
	}
	return root.Remove(marker)
}

func executeIntegration(root *os.Root, name, id, dir, command string) (int, error) {
	cmd := shell.Command(context.Background(), dir, command)
	return guardedStart(root, name, id, cmd, runGroup)
}

type groupStart func(*exec.Cmd, string, func(int) error) (int, bool, error)

func guardedStart(root *os.Root, name, id string, cmd *exec.Cmd, start groupStart) (int, error) {
	marker := runMarker(name)
	checkout, env := origin(root)
	expected := markerPrefix(name, id, checkout, env)
	f, e := root.OpenFile(marker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return -1, e
	}
	if _, e = f.WriteString(expected); e != nil {
		f.Close()
		return -1, e
	}
	code, safe, err := start(cmd, id, func(pid int) error {
		if e := checkMarker(root, marker, expected); e != nil {
			return e
		}
		suffix := strconv.Itoa(pid) + ":started"
		if _, e := f.WriteString(suffix); e != nil {
			return e
		}
		expected += suffix
		return nil
	})
	if closeErr := f.Close(); closeErr != nil {
		return -1, closeErr
	}
	if !safe {
		return -1, fmt.Errorf("运行忙，无法确认子进程退出，请核查 %s 和备份，确认退出或换独立检出后重跑：%w", marker, err)
	}
	if e := releaseMarker(root, marker, expected); e != nil {
		return -1, e
	}
	return code, err
}
