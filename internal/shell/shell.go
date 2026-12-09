package shell

import (
	"context"
	"os/exec"
	"runtime"
	"sync"
)

var (
	winShOnce sync.Once
	winShOK   bool
)

// Command 返回在 dir 中运行 cmd 的进程，标准输入、输出由调用方设置（AC-061-5）。
// 非 Windows 用 sh -c；Windows 上 PATH 中有 sh 时用 sh -c，否则用 cmd /C。工作目录通过进程的 Dir 设置，不拼接 cd。
//
// harness:IF-061
func Command(ctx context.Context, dir, cmd string) *exec.Cmd {
	name, flag := pickShell(runtime.GOOS, cachedWinLookPath)
	c := exec.CommandContext(ctx, name, flag, cmd)
	c.Dir = dir
	return c
}

// cachedWinLookPath 在 Windows 上每个进程只查一次 PATH 中是否有 sh，结果缓存。
func cachedWinLookPath(name string) (string, error) {
	return lookupCached(&winShOnce, &winShOK, exec.LookPath, name)
}

func lookupCached(once *sync.Once, ok *bool, look func(string) (string, error), name string) (string, error) {
	once.Do(func() {
		_, err := look(name)
		*ok = err == nil
	})
	if *ok {
		return name, nil
	}
	return "", exec.ErrNotFound
}

// pickShell 按操作系统名与查找可执行文件的函数决定使用的 shell 与参数标志。
func pickShell(goos string, lookPath func(string) (string, error)) (string, string) {
	if goos == "windows" {
		if _, err := lookPath("sh"); err != nil {
			return "cmd", "/C"
		}
	}
	return "sh", "-c"
}
