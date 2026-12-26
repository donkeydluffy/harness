package shell

import (
	"context"
	"os/exec"
	"runtime"
	"sync"
)

var probe sync.Once
var hasSH bool

func lookupCached(once *sync.Once, ok *bool, look func(string) (string, error), name string) (string, error) {
	once.Do(func() { _, failure := look(name); *ok = failure == nil })
	if !*ok {
		return "", exec.ErrNotFound
	}
	return name, nil
}

func pickShell(goos string, lookPath func(string) (string, error)) (string, string) {
	if goos != "windows" {
		return "sh", "-c"
	}
	if _, failure := lookPath("sh"); failure == nil {
		return "sh", "-c"
	}
	return "cmd", "/C"
}

// harness:IF-061
func Command(ctx context.Context, dir, cmd string) *exec.Cmd {
	exe, arg := pickShell(runtime.GOOS, func(s string) (string, error) { return lookupCached(&probe, &hasSH, exec.LookPath, s) })
	process := exec.CommandContext(ctx, exe, arg, cmd)
	process.Dir = dir
	return process
}
