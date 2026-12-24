package toolrun

import (
	"context"
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/shell"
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
		pid, e := strconv.Atoi(string(b))
		if e != nil || pid <= 0 || !groupExited(pid) {
			return fmt.Errorf("%s 运行忙，确认遗留进程树退出后再清理 %s", name, marker)
		}
		if e := root.Remove(marker); e != nil {
			return e
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return fn()
}

func runMarker(name string) string { return path.Join(runDir, name+".active") }

func executeIntegration(root *os.Root, name, dir, command string) (int, error) {
	cmd := shell.Command(context.Background(), dir, command)
	prepareGroup(cmd)
	marker := runMarker(name)
	if e := root.WriteFile(marker, []byte("starting"), 0600); e != nil {
		return -1, e
	}
	if err := cmd.Start(); err != nil {
		root.Remove(marker)
		return -1, err
	}
	pid := cmd.Process.Pid
	saved := root.WriteFile(marker, []byte(strconv.Itoa(pid)), 0600)
	err := cmd.Wait()
	if !groupReaped(pid) {
		return -1, fmt.Errorf("运行忙，子进程仍在执行，请确认退出后重试 %s", marker)
	}
	if e := root.Remove(marker); e != nil {
		return -1, e
	}
	if saved != nil {
		return -1, saved
	}
	if err != nil && cmd.ProcessState == nil {
		return -1, err
	}
	return cmd.ProcessState.ExitCode(), nil
}
