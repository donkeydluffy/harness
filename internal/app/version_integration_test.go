package app_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

const harnessPkg = "github.com/donkeydluffy/harness/cmd/harness"

var (
	buildCacheMu sync.Mutex
	buildCache   = map[string]string{}
)

func buildInErr(dir string, extra ...string) (string, error) {
	cacheable := testCacheDir != "" && filepath.Clean(dir) == filepath.Clean(repoRoot)
	var key, cachePath string
	if cacheable {
		sum := sha256.Sum256([]byte(filepath.Clean(dir) + "\x00" + strings.Join(extra, "\x00")))
		key = hex.EncodeToString(sum[:8])
		name := "harness"
		if runtime.GOOS == "windows" {
			name = "harness.exe"
		}
		cachePath = filepath.Join(testCacheDir, "builds", key, name)
		buildCacheMu.Lock()
		cached := buildCache[key]
		buildCacheMu.Unlock()
		if cached != "" {
			if st, err := os.Stat(cached); err == nil && !st.IsDir() {
				return cached, nil
			}
		}
	}
	var outPath string
	if !cacheable {
		tmpDir, err := os.MkdirTemp("", "harness-build-")
		if err != nil {
			return "", err
		}
		outPath = filepath.Join(tmpDir, "harness")
	} else {
		if err := os.MkdirAll(filepath.Dir(cachePath), 0o755); err != nil {
			return "", err
		}
		f, err := os.CreateTemp(filepath.Dir(cachePath), ".build-*.tmp")
		if err != nil {
			return "", err
		}
		outPath = f.Name()
		if err := f.Close(); err != nil {
			os.Remove(outPath)
			return "", err
		}
	}
	cmd := exec.Command("go", append(append([]string{"build", "-o", outPath}, extra...), harnessPkg)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		os.Remove(outPath)
		return "", fmt.Errorf("构建失败：%v\n%s", err, out)
	}
	if !cacheable {
		return outPath, nil
	}
	buildCacheMu.Lock()
	defer buildCacheMu.Unlock()
	if cached := buildCache[key]; cached != "" {
		if st, err := os.Stat(cached); err == nil && !st.IsDir() {
			os.Remove(outPath)
			return cached, nil
		}
	}
	if err := os.Rename(outPath, cachePath); err != nil {
		os.Remove(outPath)
		return "", err
	}
	buildCache[key] = cachePath
	return cachePath, nil
}

// buildIn 在 dir 中构建 harness，返回二进制路径。
func buildIn(t *testing.T, dir string, extra ...string) string {
	t.Helper()
	bin, err := buildInErr(dir, extra...)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(dir) != filepath.Clean(repoRoot) {
		t.Cleanup(func() { os.RemoveAll(filepath.Dir(bin)) })
	}
	return bin
}

func versionOf(t *testing.T, bin string, args ...string) result {
	t.Helper()
	cmd := exec.Command(bin, args...)
	var r result
	out, err := cmd.Output()
	r.Stdout = string(out)
	if ee, ok := err.(*exec.ExitError); ok {
		r.Code, r.Stderr = ee.ExitCode(), string(ee.Stderr)
	} else if err != nil {
		t.Fatal(err)
	}
	return r
}

// 发布构建注入的版本号原样输出，去掉前缀 v。
func TestVersion_AC_049_1_N1(t *testing.T) {
	t.Parallel()
	bin := buildIn(t, repoRoot, "-ldflags", "-X github.com/donkeydluffy/harness/internal/version.injected=v0.1.4")
	for _, arg := range []string{"version", "--version"} {
		if r := versionOf(t, bin, arg); r.Code != 0 || r.Stdout != "harness 0.1.4\n" {
			t.Errorf("harness %s：退出码 %d，输出 %q", arg, r.Code, r.Stdout)
		}
	}
}

// 在仓库中从源码构建：输出包含当前提交哈希的前 12 位。
// 在不带 tag 的副本中构建：干净且被 tag 指向的提交，Go 取 tag 为模块版本。
func TestVersion_AC_049_1_N2(t *testing.T) {
	t.Parallel()
	dir := untaggedCopy(t)
	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	r := versionOf(t, buildIn(t, dir), "version")
	if r.Code != 0 || !strings.HasPrefix(r.Stdout, "harness ") || !strings.Contains(r.Stdout, string(head[:12])) {
		t.Errorf("退出码 %d，输出 %q，应包含 %s", r.Code, r.Stdout, head[:12])
	}
}

// 构建时工作区有未提交改动：输出以 -dirty 结尾。
func TestVersion_AC_049_1_B1(t *testing.T) {
	t.Parallel()
	dir := untaggedCopy(t)
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("改动\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := versionOf(t, buildIn(t, dir), "version")
	if r.Code != 0 || !strings.HasSuffix(strings.TrimSpace(r.Stdout), "-dirty") {
		t.Errorf("退出码 %d，输出 %q，应以 -dirty 结尾", r.Code, r.Stdout)
	}
}

// 带多余参数：退出码非 0 并提示用法。
func TestVersion_AC_049_1_E1(t *testing.T) {
	r := runHarness(t, t.TempDir(), "version", "extra")
	if r.Code == 0 || !strings.Contains(r.Stderr, "用法") {
		t.Errorf("退出码 %d，错误输出 %q", r.Code, r.Stderr)
	}
}

func TestVersion_AC_049_2_N1(t *testing.T) {
	r := runHarness(t, t.TempDir(), "help")
	if r.Code != 0 || !strings.Contains(r.Stdout, "version") {
		t.Errorf("help 应列出 version：%q", r.Stdout)
	}
}

func TestVersion_AC_049_2_E1(t *testing.T) {
	r := runHarness(t, t.TempDir(), "no-such-command")
	if r.Code == 0 || !strings.Contains(r.Stderr, "version") {
		t.Errorf("未知命令的用法提示应列出 version：%q", r.Stderr)
	}
}

// untaggedCopy 把仓库的已跟踪与未忽略文件复制到新的 git 仓库并提交一次，返回目录。
// 副本没有 tag，从源码构建时取不到模块版本，版本信息来自提交哈希。
func untaggedCopy(t *testing.T) string {
	t.Helper()
	root := repoRoot
	files, err := exec.Command("git", "-C", root, "ls-files", "-co", "--exclude-standard").Output()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, rel := range strings.Fields(string(files)) {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			continue // 已删除但未暂存的文件
		}
		p := filepath.Join(dir, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v：%v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", "-A")
	git("commit", "-q", "--no-verify", "-m", "snapshot")
	return dir
}
