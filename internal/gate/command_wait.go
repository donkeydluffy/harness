package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
)

func sameWaitFile(a, b string) bool {
	x, e := os.Stat(a)
	y, f := os.Stat(b)
	return e == nil && f == nil && os.SameFile(x, y)
}

// TrustedWait 仅给能与本次门禁自身核对的独立等待命令放行。
func TrustedWait(r Request) bool {
	if !IsReadOnlyWait(r.Command) || !filepath.IsAbs(r.Cwd) {
		return false
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if !filepath.IsAbs(dir) {
			return false
		}
	}
	if st, err := os.Stat(r.Cwd); err != nil || !st.IsDir() {
		return false
	}
	args, _ := singleHarnessArgs(r.Command)
	if len(args) == 0 {
		return false
	}
	if args[0] == "harness" {
		self, err := os.Executable()
		bin, e := exec.LookPath("harness")
		return err == nil && e == nil && filepath.IsAbs(bin) && sameWaitFile(self, bin)
	}
	return trustedSource(r.Cwd)
}

// 源码例外限本次构建的同一干净检出。缺失构建来源、替代工作区或覆盖参数一律走普通快照。
func trustedSource(cwd string) bool {
	_, file, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(file) || !sameWaitFile(cwd, filepath.Join(filepath.Dir(file), "../..")) {
		return false
	}
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Path != "github.com/donkeydluffy/harness/cmd/harness" {
		return false
	}
	settings := map[string]string{}
	for _, v := range info.Settings {
		settings[v.Key] = v.Value
	}
	rev := settings["vcs.revision"]
	if settings["vcs"] != "git" || settings["vcs.modified"] != "false" || rev == "" {
		return false
	}
	for _, k := range []string{"GOFLAGS", "GOROOT", "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY"} {
		if os.Getenv(k) != "" {
			return false
		}
	}
	if tool := os.Getenv("GOTOOLCHAIN"); tool != "" && tool != "local" && tool != "auto" {
		return false
	}
	goBin, err := exec.LookPath("go")
	if err != nil || !sameWaitFile(goBin, filepath.Join(runtime.GOROOT(), "bin", filepath.Base(goBin))) {
		return false
	}
	env := exec.Command(goBin, "env", "GOFLAGS", "GOWORK", "GOMOD")
	env.Dir = cwd
	env.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	out, err := env.Output()
	values := strings.Split(strings.TrimSuffix(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n"), "\n")
	if err != nil || len(values) != 3 || values[0] != "" || values[1] != "" && values[1] != "off" || !sameWaitFile(values[2], filepath.Join(cwd, "go.mod")) {
		return false
	}
	// 只运行系统 Git，拒绝项目通过 PATH 提供的同名程序。
	gitBin := filepath.Join(string(filepath.Separator), "usr", "bin", "git")
	git := func(args ...string) bool {
		c := exec.Command(gitBin, append([]string{"-c", "core.fsmonitor=false", "--no-replace-objects"}, args...)...)
		c.Dir = cwd
		b, e := c.Output()
		return e == nil && len(b) == 0
	}
	return git("diff", "--no-ext-diff", "--no-textconv", "--exit-code", "--quiet", rev, "--", "cmd", "design", "internal", "go.mod", "go.sum", "vendor") &&
		git("ls-files", "--others", "--", "cmd", "design", "internal", "vendor", "go.mod", "go.sum")
}
