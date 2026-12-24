package app_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/lock"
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
	initOK(t, dir, "--lang", "go", "--ci-version", "0.2.900")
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
	initOK(t, dir, "--lang", "go", "--ci-version", "0.2.900")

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
	initOK(t, dir, "--lang", "go", "--ci-version", "0.2.900")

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
	initOK(t, dir, "--lang", "go", "--ci-version", "0.2.900")

	var cfg struct{ Baseline string }
	if err := json.Unmarshal([]byte(readFile(t, dir, "harness.json")), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Baseline != "origin/develop" {
		t.Fatalf("已有 baseline 不应被 init 覆盖，得到 %q", cfg.Baseline)
	}
}

// ---- Release 19 IF-082 MigrateBaseline、基线过滤、Clean-as-You-Code 与产品模式 ----

func TestMigrateBaseline_IF_082(t *testing.T) {
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	writeFile(t, dir, "go.mod", "module example.com/legacy\n\ngo 1.24\n")
	writeFile(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	writeFile(t, dir, "internal/a/a.go", "package a\n//nolint:errcheck\nfunc A() {}\n")
	gitRun(t, dir, "add", "-A")
	gitRun(t, dir, "commit", "-q", "-m", "legacy init")

	// 1. MigrateScan 只读盘点：发现可冻结的 supp.01，且不写 .harness/baseline.json
	scan, err := app.MigrateScan(dir)
	if err != nil {
		t.Fatalf("MigrateScan: %v", err)
	}
	if scan.SourceCount != 1 || scan.FreezableCount < 1 {
		t.Fatalf("unexpected scan report: %+v", scan)
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness/baseline.json")); !os.IsNotExist(err) {
		t.Fatalf("MigrateScan must be read-only")
	}

	// 2. BaselineFreeze 冻结存量 supp.01 后，Check("supp.01") 跳过旧债
	fr, err := app.BaselineFreeze(dir)
	if err != nil || fr.After < 1 {
		t.Fatalf("BaselineFreeze: res=%+v err=%v", fr, err)
	}
	gitRun(t, dir, "add", ".harness/baseline.json")
	gitRun(t, dir, "commit", "-q", "-m", "freeze baseline")

	rep, err := app.Check(dir, app.CheckOptions{Rules: []string{"supp.01"}})
	if err != nil || len(rep.Violations) != 0 {
		t.Fatalf("frozen supp.01 should be skipped: err=%v vs=%+v", err, rep.Violations)
	}

	// 3. Clean-as-You-Code：修改旧文件并在新增修改行引入同类违规，不可豁免
	writeFile(t, dir, "internal/a/a.go", "package a\n//nolint:errcheck\nfunc A() {}\n//nolint:errcheck\nfunc B() {}\n")
	repChanged, err := app.Check(dir, app.CheckOptions{Rules: []string{"supp.01"}})
	if err != nil || len(repChanged.Violations) == 0 {
		t.Fatalf("changed line violation must not be exempted: err=%v vs=%+v", err, repChanged.Violations)
	}

	// 4. 修复全部 supp.01 后执行 BaselineShrink 单向收缩，移除 supp.01 条目且绝不新增
	writeFile(t, dir, "internal/a/a.go", "package a\nfunc A() {}\n")
	sh, err := app.BaselineShrink(dir)
	if err != nil || sh.Removed != 1 || sh.After != sh.Before-1 {
		t.Fatalf("BaselineShrink expected shrink by 1: res=%+v err=%v", sh, err)
	}
	if loaded, _ := lock.ReadBaseline(filepath.Join(dir, ".harness/baseline.json")); loaded != nil {
		for _, e := range loaded.Entries {
			if e.Rule == "supp.01" {
				t.Fatalf("supp.01 should have been shrunk out of baseline: %+v", loaded.Entries)
			}
		}
	}

	// 5. 手动将红线规则 prd.01 写入基线文件也绝不豁免（AC-079-1/E1）
	writeFile(t, dir, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-1 bad\n- Status: Active\n- Release: 1\n- Priority: P0\n")
	redRep, err := app.Check(dir, app.CheckOptions{Rules: []string{"prd.01"}})
	if err != nil || len(redRep.Violations) == 0 {
		t.Fatalf("expected prd.01 violation on bad ID")
	}
	v := redRep.Violations[0]
	badBase := &lock.Baseline{Entries: []lock.BaselineEntry{
		{Rule: v.Rule, File: v.File, Message: v.Msg, Fingerprint: lock.Fingerprint(v.Rule, v.File, v.Msg)},
	}}
	if err := badBase.WriteBaseline(filepath.Join(dir, ".harness/baseline.json")); err != nil {
		t.Fatal(err)
	}
	redRep2, err := app.Check(dir, app.CheckOptions{Rules: []string{"prd.01"}})
	if err != nil || len(redRep2.Violations) == 0 {
		t.Fatalf("redline rule prd.01 must never be exempted by baseline")
	}

	// 6. 产品模式（mode: "product"）无源码/无 git 时 Check 仅运行产品层规则并通过
	prodDir := t.TempDir()
	writeFile(t, prodDir, "harness.json", `{"mode":"product"}`)
	writeFile(t, prodDir, ".github/workflows/harness.yml", "run: harness check prd term ui approve\n")
	writeFile(t, prodDir, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n\n## 2. 统一语言\n| ID | 术语 | 代码名 | 定义 | 禁用别名 |\n|---|---|---|---|---|\n| TERM-001 | 需求 | Requirement | x | |\n\n## 3. 功能需求\n### FR-001 示例\n- Status: Active\n- Release: 2\n- Priority: P1\n- AC-001-1: x。\n  - AC-001-1/N1: ok\n  - AC-001-1/E1: err\n\n## 4. 非功能需求\n不预留扩展。\n### NFR-001 示例\n- Status: Active\n- Release: 2\n- Type: Constraint\n- Priority: P1\n- AC-N001-1: x。\n  - AC-N001-1/N1: ok\n  - AC-N001-1/E1: err\n")
	prodRep, err := app.Check(prodDir, app.CheckOptions{})
	if err != nil {
		t.Fatalf("product mode Check err: %v", err)
	}
	// 无 claude settings 时仅 cfg.02 可能报，但绝不应运行 deps/if/lint/unit/task/arch 规则
	for _, ran := range prodRep.Ran {
		if strings.HasPrefix(ran, "deps.") || strings.HasPrefix(ran, "lint.") || strings.HasPrefix(ran, "unit.") || strings.HasPrefix(ran, "task.") || strings.HasPrefix(ran, "arch.") {
			t.Fatalf("product mode should skip code/arch/task rule %s", ran)
		}
	}
}
