package app_test

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Release 8 新仓库的基线（FR-060）：没有提交时 pkg.01 与 test.06 跳过并告警，init 按仓库状态写入 baseline。

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// ---- AC-060-1 无提交仓库 pkg.01、test.06 跳过 ----

func TestBaseline_AC_060_1_N1(t *testing.T) {
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	initOK(t, dir, "--lang", "go", "--ci-version", "0.2.0")
	r := runHarness(t, dir, "check", "pkg.01", "test.06", "--json")
	var rep struct{ Violations, Warnings []violation }
	if err := json.Unmarshal([]byte(r.Stdout), &rep); err != nil || r.Code != 0 || len(rep.Violations) != 0 {
		t.Fatalf("空仓库 pkg.01 与 test.06 不应报违规：%d %v %s", r.Code, err, r.Stdout)
	}
	if len(rep.Warnings) != 2 {
		t.Fatalf("期望 2 条跳过告警，得到：%+v", rep.Warnings)
	}
	for _, w := range rep.Warnings {
		if !strings.Contains(w.Msg, "仓库还没有提交，跳过相对基线的比较") {
			t.Fatalf("告警应说明跳过原因：%+v", w)
		}
	}
}

func TestBaseline_AC_060_1_E1(t *testing.T) {
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	writeFile(t, dir, "harness.json", `{"languages":["go"],"baseline":"origin/main"}`)
	writeFile(t, dir, "go.mod", "module demo\n\ngo 1.21\n")
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-q", "-m", "init")
	wantViolation(t, checkJSON(t, dir, "pkg.01"), "pkg.01", "origin/main", "baseline")
}

func TestBaseline_AC_060_1_B1(t *testing.T) {
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	writeFile(t, dir, "harness.json", `{"languages":["go"],"baseline":"origin/main"}`)
	h := hook(t, dir, "Stop", map[string]any{})
	if h.Deny && (strings.Contains(h.Reason, "[pkg.01]") || strings.Contains(h.Reason, "[test.06]")) {
		t.Fatalf("空仓库会话结束检查不应因 pkg.01、test.06 阻止：%s", h.Reason)
	}
}

// ---- AC-060-2 init 按仓库状态写入 baseline ----

func TestBaseline_AC_060_2_N1(t *testing.T) {
	upstream := t.TempDir()
	gitRun(t, upstream, "init", "-q", "-b", "main")
	writeFile(t, upstream, "README.md", "# demo\n")
	gitRun(t, upstream, "add", "-A")
	gitRun(t, upstream, "commit", "-q", "-m", "init")

	dir := filepath.Join(t.TempDir(), "clone")
	gitRun(t, t.TempDir(), "clone", "-q", upstream, dir)
	initOK(t, dir, "--lang", "go", "--ci-version", "0.2.0")

	var cfg struct{ Baseline string }
	if err := json.Unmarshal([]byte(readFile(t, dir, "harness.json")), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Baseline != "origin/main" {
		t.Fatalf("带 origin/main 远端的仓库应写入 origin/main，得到 %q", cfg.Baseline)
	}
}

func TestBaseline_AC_060_2_N2(t *testing.T) {
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	writeFile(t, dir, "go.mod", "module demo\n\ngo 1.21\n")
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-q", "-m", "init")
	initOK(t, dir, "--lang", "go", "--ci-version", "0.2.0")

	var cfg struct{ Baseline string }
	if err := json.Unmarshal([]byte(readFile(t, dir, "harness.json")), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Baseline != "main" {
		t.Fatalf("无远端本地仓库应写入 main，得到 %q", cfg.Baseline)
	}
	// pkg.01 能用 main 求出合并基点，无违规且无告警
	r := runHarness(t, dir, "check", "pkg.01", "--json")
	var rep struct{ Violations, Warnings []violation }
	if err := json.Unmarshal([]byte(r.Stdout), &rep); err != nil || r.Code != 0 || len(rep.Violations) != 0 || len(rep.Warnings) != 0 {
		t.Fatalf("pkg.01 应能求出合并基点并直接通过：%d %v %s", r.Code, err, r.Stdout)
	}
}

func TestBaseline_AC_060_2_B1(t *testing.T) {
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	writeFile(t, dir, "harness.json", `{"languages":["go"],"baseline":"origin/develop"}`)
	initOK(t, dir, "--lang", "go", "--ci-version", "0.2.0")

	var cfg struct{ Baseline string }
	if err := json.Unmarshal([]byte(readFile(t, dir, "harness.json")), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Baseline != "origin/develop" {
		t.Fatalf("已有 baseline 不应被 init 覆盖，得到 %q", cfg.Baseline)
	}
}
