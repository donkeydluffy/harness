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
	return withRunLockTarget(root, name, "", fn)
}

func withRunLockTarget(root *os.Root, name, platform string, fn func() error) error {
	if name == "" || path.Base(name) != name || strings.ContainsAny(name, "\\:") || name == "." || name == ".." {
		return fmt.Errorf("语言名无效 %q", name)
	}
	if platform != "" && !workspace.ValidPlatform(platform) {
		return fmt.Errorf("平台标识无效 %q", platform)
	}
	target := targetKey(name, platform)
	if err := root.MkdirAll(runDir, 0700); err != nil {
		return err
	}
	f, err := root.OpenFile(path.Join(runDir, target+".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := tryRunLock(f); err != nil {
		return fmt.Errorf("%s 集成运行忙，请稍后重试：%w", target, err)
	}
	marker := runMarker(target)
	b, err := root.ReadFile(marker)
	if err == nil {
		checkout, env := origin(root)
		var rec workspace.IntegrationRun
		data, readErr := root.ReadFile(workspace.IntegrationPathFor(name, platform))
		if readErr != nil || json.Unmarshal(data, &rec) != nil || rec.Language != name || rec.Platform != platform || rec.Complete || !canRecover(string(b), target, rec.RunID, checkout, env, previousExited) {
			return fmt.Errorf("%s 运行忙，请核查遗留进程树和备份，确认退出后再清理 %s 或换独立检出重跑", target, marker)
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
	return executeIntegrationTarget(root, name, id, dir, command)
}

func executeIntegrationTarget(root *os.Root, target, id, dir, command string) (int, error) {
	cmd := shell.Command(context.Background(), dir, command)
	return guardedStart(root, target, id, cmd, runGroup)
}

type groupStart func(*exec.Cmd, string, func(int) error) (int, bool, error)

type treeOps struct {
	associate func() (int, func(), error)
	wait      func() (int, error)
	query     func() (bool, error)
	poll      func()
}

// runManagedTree 将作业关联、主进程等待与进程树清空查询拆为独立阶段：
// 关联失败前不会启动受控进程（safe=true）；启动后等待或查询失败均无法确认进程树退出（safe=false）。
func runManagedTree(ops treeOps, started func(int) error) (int, bool, error) {
	pid, cleanup, err := ops.associate()
	if err != nil {
		return -1, true, fmt.Errorf("作业关联失败：%w", err)
	}
	if cleanup != nil {
		defer cleanup()
	}
	if err := started(pid); err != nil {
		return -1, false, err
	}
	code, err := ops.wait()
	if err != nil {
		return -1, false, fmt.Errorf("等待进程退出失败：%w", err)
	}
	for {
		empty, err := ops.query()
		if err != nil {
			return -1, false, fmt.Errorf("查询进程树状态失败：%w", err)
		}
		if empty {
			return code, true, nil
		}
		if ops.poll != nil {
			ops.poll()
		}
	}
}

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
