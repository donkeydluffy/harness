package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func defWrite(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func defInitGit(t *testing.T, dir string, approveLock bool) {
	t.Helper()
	if approveLock {
		s, err := workspace.Load(dir, workspace.LoadOptions{})
		if err != nil {
			t.Fatal(err)
		}
		lk := &lock.Lock{Version: 2, Items: s.LockItems(), Units: approval.Record(s, approval.Units(s), "human", time.Now().UTC())}
		if err := lk.Write(filepath.Join(dir, lock.File)); err != nil {
			t.Fatal(err)
		}
	}
	defGit(t, dir, "init")
	defGit(t, dir, "add", ".")
	defGit(t, dir, "commit", "-m", "init")
}

func defGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func defRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	defWrite(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	defWrite(t, dir, "docs/PRD.md", "# PRD\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 需求一\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 核心能力。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 异常\n\n### FR-002 需求二\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-002-1: 扩展能力。\n  - AC-002-1/N1: 正常\n  - AC-002-1/E1: 异常\n\n## 变更日志\n\n| 编号 | 日期 | 动作 | 对象 | 说明 |\n|---|---|---|---|---|\n| CHG-001 | 2026-12-01 | 新增 | FR-001 | 初版 |\n")
	defWrite(t, dir, "docs/architecture/overview.md", "# 架构\n\n- Status: Approved\n\n### MOD-01 api\n- Status: Active\n- Paths: internal/api/**\n- Public: internal/api/api.go\n- Depends:\n- Interfaces: IF-001, IF-002\n- Covers: FR-001, FR-002\n- Core: false\n- Coverage: 70\n")
	defWrite(t, dir, "docs/architecture/modules/api.md", "# api\n\n- Status: Approved\n\n### IF-001 Serve\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\nfunc Serve() error\n```\n\n### IF-002 Extra\n- Module: MOD-01\n- Covers: FR-002\n\n```go\n// IF-002\nfunc Extra() error\n```\n")
	defWrite(t, dir, "docs/tasks.md", "# 任务列表\n\n- Status: Approved\n\n### T-001 需求一实现\n- Status: Done\n- Covers: FR-001\n- Design: MOD-01, IF-001\n- Scope: internal/api/**\n\n实现需求一。\n\n### T-002 需求二实现\n- Status: InProgress\n- Covers: FR-002\n- Design: MOD-01, IF-002\n- Scope: internal/api/**\n\n实现需求二。\n")
	defWrite(t, dir, "internal/api/api.go", "package api\n\nfunc Legacy() {}\n\n// harness:IF-001\nfunc Serve() error { return nil }\n")
	defWrite(t, dir, "internal/api/internal.go", "package api\n\nfunc helper() {}\n")
	defInitGit(t, dir, true)
	return dir
}

func runRules(t *testing.T, dir string, opt CheckOptions, sel ...string) engine.Report {
	t.Helper()
	opt.Rules = sel
	rep, err := Check(dir, opt)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

// ---- AC-068-1: if.05 公开导出面守卫 ----

func TestDefense_AC_068_1_N1(t *testing.T) {
	dir := defRepo(t)
	defWrite(t, dir, "internal/api/api.go", "package api\n\nfunc Legacy() {}\n\n// harness:IF-001\nfunc Serve() error { return nil }\n\n// harness:IF-002\nfunc Extra() error { return nil }\n")
	if rep := runRules(t, dir, CheckOptions{}, "if.05"); len(rep.Violations) != 0 {
		t.Fatalf("带有效锚点的新增导出应通过：%v", rep.Violations)
	}
}

func TestDefense_AC_068_1_E1(t *testing.T) {
	dir := defRepo(t)
	defWrite(t, dir, "internal/api/api.go", "package api\n\nfunc Legacy() {}\n\n// harness:IF-001\nfunc Serve() error { return nil }\nfunc SecretLeak() {}\n")
	if rep := runRules(t, dir, CheckOptions{}, "if.05"); len(rep.Violations) == 0 {
		t.Fatal("无锚点新增公开导出应失败")
	}
}

func TestDefense_AC_068_1_E2(t *testing.T) {
	dir := defRepo(t)
	defEdit(t, dir, "docs/tasks.md", "### T-002 需求二实现\n- Status: InProgress", "### T-002 需求二实现\n- Status: InProgress\n- Kind: fix")
	defWrite(t, dir, "internal/api/api.go", "package api\n\nfunc Legacy() {}\n\n// harness:IF-001\nfunc Serve() error { return nil }\n\n// harness:IF-002\nfunc Extra() error { return nil }\n")
	if rep := runRules(t, dir, CheckOptions{}, "if.05"); len(rep.Violations) == 0 {
		t.Fatal("Kind: fix 新增公开导出即使带锚点也应失败")
	}
}

func TestDefense_AC_068_1_B1(t *testing.T) {
	dir := defRepo(t)
	defWrite(t, dir, "internal/api/internal.go", "package api\n\nfunc helper() {}\nfunc NonPublicExport() {}\n")
	if rep := runRules(t, dir, CheckOptions{}, "if.05"); len(rep.Violations) != 0 {
		t.Fatalf("存量与非 Public 导出不应报告：%v", rep.Violations)
	}
}

// ---- AC-068-2: task.10 防搭便车 ----

func TestDefense_AC_068_2_N1(t *testing.T) {
	dir := defRepo(t)
	if rep := runRules(t, dir, CheckOptions{}, "task.10"); len(rep.Violations) != 0 {
		t.Fatalf("覆盖新需求应通过：%v", rep.Violations)
	}
}

func TestDefense_AC_068_2_E1(t *testing.T) {
	dir := defRepo(t)
	defEdit(t, dir, "docs/tasks.md", "实现需求二。", "实现需求二。\n\n### T-003 搭便车\n- Status: Todo\n- Covers: FR-001\n- Design: MOD-01\n- Scope: internal/api/**\n\n复用已满足需求。\n")
	if rep := runRules(t, dir, CheckOptions{}, "task.10"); len(rep.Violations) == 0 {
		t.Fatal("复用已满足且未变更需求的普通任务应失败")
	}
}

func TestDefense_AC_068_2_B1(t *testing.T) {
	dir := defRepo(t)
	defEdit(t, dir, "docs/tasks.md", "实现需求二。", "实现需求二。\n\n### T-003 缺陷修复\n- Status: Todo\n- Kind: fix\n- Covers: FR-001\n- Design: MOD-01\n- Scope: internal/api/**\n\n修复问题。\n")
	if rep := runRules(t, dir, CheckOptions{}, "task.10"); len(rep.Violations) != 0 {
		t.Fatalf("Kind: fix 覆盖已满足需求应放行：%v", rep.Violations)
	}
}

// ---- AC-068-3: 禁止重开 HEAD Done 任务 ----

func TestDefense_AC_068_3_N1(t *testing.T) {
	dir := defRepo(t)
	if rep := runRules(t, dir, CheckOptions{}, "task.07"); len(rep.Violations) != 0 {
		t.Fatalf("正常推进任务应放行：%v", rep.Violations)
	}
}

func TestDefense_AC_068_3_E1(t *testing.T) {
	dir := defRepo(t)
	b, _ := os.ReadFile(filepath.Join(dir, "docs/tasks.md"))
	reopened := strings.Replace(string(b), "### T-001 需求一实现\n- Status: Done", "### T-001 需求一实现\n- Status: InProgress", 1)
	if d := Gate(dir, gate.Request{Kind: gate.Write, Root: dir, Paths: []string{"docs/tasks.md"}, Content: reopened}); d.Allow {
		t.Fatal("gate.write 应拒绝重开 HEAD Done 任务")
	}
	defWrite(t, dir, "docs/tasks.md", reopened)
	if rep := runRules(t, dir, CheckOptions{}, "task.07"); len(rep.Violations) == 0 {
		t.Fatal("task.07 应拒绝重开 HEAD Done 任务")
	}
	defGit(t, dir, "add", "docs/tasks.md")
	if rep := runRules(t, dir, CheckOptions{MessageFile: writeMsg(t, dir, "fix\n\nTask: T-002\n")}, "commit.06"); len(rep.Violations) == 0 {
		t.Fatal("commit.06 应拒绝重开 HEAD Done 任务")
	}
}

func TestDefense_AC_068_3_B1(t *testing.T) {
	dir := defRepo(t)
	b, _ := os.ReadFile(filepath.Join(dir, "docs/tasks.md"))
	edited := strings.Replace(string(b), "实现需求一。", "实现需求一（补充说明）。", 1)
	if d := Gate(dir, gate.Request{Kind: gate.Write, Root: dir, Paths: []string{"docs/tasks.md"}, Content: edited}); !d.Allow {
		t.Fatalf("不改状态仅改说明应放行：%s", d.Reason)
	}
}

// ---- AC-068-4: 收窄 planned 豁免 ----

func TestDefense_AC_068_4_N1(t *testing.T) {
	dir := defRepo(t)
	if rep := runRules(t, dir, CheckOptions{}, "if.01"); len(rep.Violations) != 0 {
		t.Fatalf("尚未实现的新接口 IF-002 应按 planned 跳过：%v", rep.Violations)
	}
}

func TestDefense_AC_068_4_E1(t *testing.T) {
	dir := defRepo(t)
	defEdit(t, dir, "docs/tasks.md", "实现需求二。", "实现需求二。\n\n### T-003 再次引用\n- Status: Todo\n- Kind: fix\n- Covers: FR-001\n- Design: MOD-01\n- Scope: internal/api/**\n\n修复。\n")
	WriteReportFixture(t, dir, "go", ".harness/reports/go.jsonl", `{"Action":"pass","Package":"p","Test":"TestDummy"}`+"\n")
	if rep := runRules(t, dir, CheckOptions{}, "test.02"); len(rep.Violations) == 0 || !strings.Contains(rep.Violations[0].Msg, "AC-001-1") {
		t.Fatal("已被 Done 任务覆盖的 FR-001 用例不应因新 Todo 任务豁免 test.02")
	}
}

func TestDefense_AC_068_4_B1(t *testing.T) {
	dir := defRepo(t)
	defEdit(t, dir, "docs/tasks.md", "实现需求二。", "实现需求二。\n\n### T-003 再次引用\n- Status: Todo\n- Kind: fix\n- Covers: FR-001\n- Design: MOD-01, IF-001\n- Scope: internal/api/**\n\n修复。\n")
	defWrite(t, dir, "internal/api/api.go", "package api\n\nfunc Legacy() {}\nfunc Serve() error { return nil }\n")
	if rep := runRules(t, dir, CheckOptions{}, "if.01"); len(rep.Violations) == 0 {
		t.Fatal("HEAD 已有锚点的 IF-001 删锚点后不应因新 Todo 任务豁免 if.01")
	}
}

// ---- AC-068-5: 拦截绕过 git 钩子 ----

func TestDefense_AC_068_5_N1(t *testing.T) {
	dir := defRepo(t)
	if d := Gate(dir, gate.Request{Kind: gate.Command, Root: dir, Command: `git commit -m "feat: ok"`}); !d.Allow {
		t.Fatalf("正常提交应放行：%s", d.Reason)
	}
}

func TestDefense_AC_068_5_E1(t *testing.T) {
	dir := defRepo(t)
	for _, cmd := range []string{`git commit --no-verify -m "x"`, `git commit -n -m "x"`, `git commit -anm "x"`, `git -c core.hooksPath=/tmp commit -m "x"`} {
		if d := Gate(dir, gate.Request{Kind: gate.Command, Root: dir, Command: cmd}); d.Allow {
			t.Errorf("应拒绝 %q", cmd)
		}
	}
}

func TestDefense_AC_068_5_B1(t *testing.T) {
	dir := defRepo(t)
	if d := Gate(dir, gate.Request{Kind: gate.Command, Root: dir, Command: `git commit -m "docs: explain --no-verify guard"`}); !d.Allow {
		t.Fatalf("消息正文含 --no-verify 应放行：%s", d.Reason)
	}
}

// ---- AC-068-6: ADR 批准纳入上游链与豁免前提 ----

func TestDefense_AC_068_6_N1(t *testing.T) {
	dir := defRepo(t)
	defWrite(t, dir, "docs/adr/ADR-001-cfg.md", "# ADR-001 配置变更\n\n- Status: Accepted\n- Relates: harness.json\n\n## 背景\n无。\n\n## 决策\n允许。\n\n## 后果\n无。\n")
	s, _ := workspace.Load(dir, workspace.LoadOptions{})
	for id, rec := range approval.Record(s, approval.Units(s), "human", time.Now().UTC()) {
		s.Lock.Units[id] = rec
	}
	s.Lock.Write(filepath.Join(dir, lock.File))
	defWrite(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"],"commitMaxLines":500}`)
	if rep := runRules(t, dir, CheckOptions{}, "cfg.01"); len(rep.Violations) != 0 {
		t.Fatalf("已批准 ADR 应使 cfg.01 豁免生效：%v", rep.Violations)
	}
}

func TestDefense_AC_068_6_E1(t *testing.T) {
	dir := defRepo(t)
	defWrite(t, dir, "docs/adr/ADR-001-cfg.md", "# ADR-001 配置变更\n\n- Status: Proposed\n- Relates: harness.json\n\n## 背景\n无。\n\n## 决策\n允许。\n\n## 后果\n无。\n")
	defWrite(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"],"commitMaxLines":500}`)
	if rep := runRules(t, dir, CheckOptions{}, "cfg.01"); len(rep.Violations) == 0 {
		t.Fatal("未批准 ADR 不应产生 cfg.01 豁免")
	}
}

func TestDefense_AC_068_6_B1(t *testing.T) {
	dir := defRepo(t)
	// 第 1 版锁文件保持向后兼容：未按单位批准的 ADR 仍产生豁免。
	s, _ := workspace.Load(dir, workspace.LoadOptions{})
	lk := &lock.Lock{Version: 1, Items: s.LockItems()}
	lk.Write(filepath.Join(dir, lock.File))
	defWrite(t, dir, "docs/adr/ADR-001-cfg.md", "# ADR-001 配置变更\n\n- Status: Proposed\n- Relates: harness.json\n\n## 背景\n无。\n\n## 决策\n允许。\n\n## 后果\n无。\n")
	defWrite(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"],"commitMaxLines":500}`)
	if rep := runRules(t, dir, CheckOptions{}, "cfg.01"); len(rep.Violations) != 0 {
		t.Fatalf("第 1 版锁文件应保持向后兼容：%v", rep.Violations)
	}
}

// ---- AC-068-7: commit.01 Change 变更日志联动 ----

func TestDefense_AC_068_7_N1(t *testing.T) {
	dir := defRepo(t)
	defEdit(t, dir, "docs/PRD.md", "| CHG-001 | 2026-12-01 | 新增 | FR-001 | 初版 |", "| CHG-001 | 2026-12-01 | 新增 | FR-001 | 初版 |\n| CHG-002 | 2026-12-12 | 修改 | FR-001 | 补充 |")
	defGit(t, dir, "add", "docs/PRD.md")
	if rep := runRules(t, dir, CheckOptions{MessageFile: writeMsg(t, dir, "docs\n\nChange: CHG-002\n")}, "commit.01"); len(rep.Violations) != 0 {
		t.Fatalf("新增 CHG-002 并引用它应通过：%v", rep.Violations)
	}
}

func TestDefense_AC_068_7_E1(t *testing.T) {
	dir := defRepo(t)
	defEdit(t, dir, "docs/PRD.md", "- AC-001-1: 核心能力。", "- AC-001-1: 悄悄修改。")
	defGit(t, dir, "add", "docs/PRD.md")
	if rep := runRules(t, dir, CheckOptions{MessageFile: writeMsg(t, dir, "docs\n\nChange: CHG-001\n")}, "commit.01"); len(rep.Violations) == 0 {
		t.Fatal("修改 PRD 却复用历史 CHG-001 应失败")
	}
}

func TestDefense_AC_068_7_B1(t *testing.T) {
	dir := defRepo(t)
	defEdit(t, dir, "docs/architecture/overview.md", "- Coverage: 70", "- Coverage: 75")
	defGit(t, dir, "add", "docs/architecture/overview.md")
	if rep := runRules(t, dir, CheckOptions{MessageFile: writeMsg(t, dir, "docs\n\nChange: CHG-001\n")}, "commit.01"); len(rep.Violations) != 0 {
		t.Fatalf("未修改 PRD 仅改架构沿用 CHG-001 应放行：%v", rep.Violations)
	}
}

// ---- AC-068-8: approve.01 忽略历史 Done 任务级联失效 ----

func TestDefense_AC_068_8_N1(t *testing.T) {
	dir := defRepo(t)
	defEdit(t, dir, "docs/architecture/overview.md", "- Coverage: 70", "- Coverage: 75")
	if w := defApprovalWarnings(t, dir); strings.Contains(w, "T-001") {
		t.Fatalf("历史 Done 且自身未变的 T-001 不应告警：\n%s", w)
	}
}

func TestDefense_AC_068_8_E1(t *testing.T) {
	dir := defRepo(t)
	defEdit(t, dir, "docs/tasks.md", "实现需求一。", "实现需求一（内容变更）。")
	if w := defApprovalWarnings(t, dir); !strings.Contains(w, "T-001 批准已失效") {
		t.Fatalf("自身内容被修改的 Done 任务 T-001 应告警：\n%s", w)
	}
}

func TestDefense_AC_068_8_B1(t *testing.T) {
	dir := defRepo(t)
	defEdit(t, dir, "docs/architecture/overview.md", "- Coverage: 70", "- Coverage: 75")
	if w := defApprovalWarnings(t, dir); !strings.Contains(w, "T-002 批准已失效") {
		t.Fatalf("InProgress 任务 T-002 级联失效仍应告警：\n%s", w)
	}
}

func writeMsg(t *testing.T, dir, msg string) string {
	t.Helper()
	p := filepath.Join(dir, "COMMIT_MSG")
	if err := os.WriteFile(p, []byte(msg), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}
