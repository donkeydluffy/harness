package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/scaffold"
)

func doctorRunGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func initHealthyRepoForDoctor(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	doctorRunGit(t, dir, "init", "-q", "-b", "main")
	if _, err := Init(dir, scaffold.InitOptions{Languages: []string{"go"}, Agents: []string{"claudecode"}, CIVersion: "0.2.900"}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	// 补上 start/smoke 避免 warn
	cfgPath := filepath.Join(dir, "harness.json")
	b, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	updated := strings.Replace(string(b), `"languages": [`, `"start": "none: library", "smoke": "go version", "languages": [`, 1)
	if err := os.WriteFile(cfgPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestDoctor_IF_079(t *testing.T) {
	if _, err := Doctor(""); err == nil {
		t.Fatal("empty root should return error")
	}
	dir := initHealthyRepoForDoctor(t)
	rep, err := Doctor(dir)
	if err != nil {
		t.Fatalf("Doctor healthy: %v", err)
	}
	if rep.Passed+rep.Warned+rep.Failed != len(rep.Items) {
		t.Fatalf("count mismatch: %+v", rep)
	}
	if rep.Failed != 0 || rep.Warned != 0 || rep.Passed == 0 {
		t.Fatalf("expected all pass on healthy repo, got %+v", rep)
	}

	// 代理 hook 漂移与 tools.<lang>.cwd 不存在时报告 fail
	if err := os.WriteFile(filepath.Join(dir, ".claude/settings.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "harness.json"), []byte(`{"languages":["go"],"sourcePaths":["internal/**"],"tools":{"go":{"cwd":"no-such-dir"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	bad, err := Doctor(dir)
	if err != nil {
		t.Fatalf("Doctor drifted: %v", err)
	}
	hasPathFail, hasHookFail, hasStartWarn := false, false, false
	for _, it := range bad.Items {
		if it.Name == "config.paths" && it.Status == "fail" {
			hasPathFail = true
		}
		if it.Name == "agent.hooks" && it.Status == "fail" {
			hasHookFail = true
		}
		if it.Name == "config.start_smoke" && it.Status == "warn" {
			hasStartWarn = true
		}
	}
	if !hasPathFail || !hasHookFail || !hasStartWarn {
		t.Fatalf("expected path fail + hook fail + start warn, got %+v", bad.Items)
	}
}

func TestDoctor_AC_077_1_N1(t *testing.T) {
	dir := initHealthyRepoForDoctor(t)
	rep, err := Doctor(dir)
	if err != nil {
		t.Fatalf("Doctor: %v", err)
	}
	if rep.Failed != 0 || rep.Passed < 5 {
		t.Fatalf("expected healthy pass report, got %+v", rep)
	}
}

func TestDoctor_AC_077_1_E1(t *testing.T) {
	// 缺少 .git + 缺少本地钩子 + 配置不存在的 lint 命令，且绝不改写磁盘
	dir := t.TempDir()
	cfg := `{"languages":["go"],"sourcePaths":["internal/**"],"tools":{"go":{"lint":"no_such_lint_tool_xyz_999"}}}`
	if err := os.WriteFile(filepath.Join(dir, "harness.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := Doctor(dir)
	if err != nil {
		t.Fatalf("Doctor E1: %v", err)
	}
	if rep.Failed < 3 {
		t.Fatalf("expected >= 3 failures (git.repo, git.hooks, toolchain.go), got %+v", rep)
	}
	seen := map[string]DoctorItem{}
	for _, it := range rep.Items {
		seen[it.Name] = it
	}
	for _, name := range []string{"git.repo", "git.hooks", "toolchain.go"} {
		if seen[name].Status != "fail" || seen[name].Fix == "" {
			t.Fatalf("item %s should fail with actionable fix, got %+v", name, seen[name])
		}
	}
	// 只读断言：未生成额外文件
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "harness.json" {
		t.Fatalf("Doctor must be strictly read-only, got entries: %v (%v)", entries, err)
	}
}

func TestDoctor_AC_077_1_B1(t *testing.T) {
	// 空目录（未运行 harness init）优雅返回初始化提示且不写文件
	dir := t.TempDir()
	rep, err := Doctor(dir)
	if err != nil {
		t.Fatalf("Doctor empty dir should not error: %v", err)
	}
	foundInit := false
	for _, it := range rep.Items {
		if it.Name == "config.file" && it.Status == "fail" && strings.Contains(it.Fix, "harness init") {
			foundInit = true
		}
	}
	if !foundInit {
		t.Fatalf("expected config.file fail with harness init hint, got %+v", rep.Items)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("empty dir should remain untouched, got %v (%v)", entries, err)
	}
}
