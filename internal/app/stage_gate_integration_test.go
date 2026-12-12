package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitExec(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func stageGateRepo(t *testing.T, tasks string) string {
	t.Helper()
	dir := gateDir(t, true, tasks)
	if strings.Contains(tasks, "### T-002") {
		mustApprove(t, dir, "T-002")
	}
	gitExec(t, dir, "init")
	gitExec(t, dir, "add", ".")
	gitExec(t, dir, "commit", "-m", "init")
	return dir
}

func TestStageGate_AC_067_1_N1(t *testing.T) {
	dir := stageGateRepo(t, activeTasks)
	// PRD 修改并提交后，写架构与 ADR 放行；架构提交后再写 tasks.md 放行。
	writeFile(t, dir, "docs/PRD.md", readFile(t, dir, "docs/PRD.md")+"\n<!-- note -->\n")
	gitExec(t, dir, "add", "docs/PRD.md")
	gitExec(t, dir, "commit", "-m", "prd")
	if h := hook(t, dir, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, "docs/architecture/overview.md"), "content": readFile(t, dir, "docs/architecture/overview.md")}}); h.Deny {
		t.Fatalf("PRD 提交后写架构应放行：%s", h.Reason)
	}
	if h := hook(t, dir, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, "docs/adr/ADR-001.md"), "content": "# ADR-001\n"}}); h.Deny {
		t.Fatalf("PRD 提交后写 ADR 应放行：%s", h.Reason)
	}
	writeFile(t, dir, "docs/architecture/overview.md", readFile(t, dir, "docs/architecture/overview.md")+"\n<!-- arch -->\n")
	gitExec(t, dir, "add", "docs/architecture/overview.md")
	gitExec(t, dir, "commit", "-m", "arch")
	if h := hook(t, dir, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, "docs/tasks.md"), "content": activeTasks}}); h.Deny {
		t.Fatalf("架构提交后写 tasks.md 应放行：%s", h.Reason)
	}
}

func TestStageGate_AC_067_1_E1(t *testing.T) {
	dir := stageGateRepo(t, activeTasks)
	writeFile(t, dir, "docs/PRD.md", readFile(t, dir, "docs/PRD.md")+"\n<!-- dirty -->\n")
	for _, rel := range []string{"docs/architecture/overview.md", "docs/tasks.md"} {
		h := hook(t, dir, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, rel), "content": "x"}})
		if !h.Deny || !strings.Contains(h.Reason, "gate.write") && !strings.Contains(h.Raw, "gate.write") && !strings.Contains(h.Reason, "PRD") {
			t.Fatalf("PRD 未提交时写 %s 应被拒绝：%+v", rel, h)
		}
	}
}

func TestStageGate_AC_067_1_E2(t *testing.T) {
	dir := stageGateRepo(t, activeTasks)
	writeFile(t, dir, "docs/architecture/overview.md", readFile(t, dir, "docs/architecture/overview.md")+"\n<!-- dirty -->\n")
	h := hook(t, dir, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, "docs/tasks.md"), "content": activeTasks}})
	if !h.Deny || !strings.Contains(h.Reason, "架构设计阶段") {
		t.Fatalf("架构未提交时写 tasks.md 应被拒绝：%+v", h)
	}
}

func TestStageGate_AC_067_1_B1(t *testing.T) {
	// 非 git 仓库不阻断；仅有 interfaces.txt 变动时不阻断；未来版本新接口在未拆任务时 if.01 跳过。
	noGit := gateDir(t, true, activeTasks)
	writeFile(t, noGit, "docs/PRD.md", readFile(t, noGit, "docs/PRD.md")+"\n<!-- dirty -->\n")
	if h := hook(t, noGit, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(noGit, "docs/tasks.md"), "content": activeTasks}}); h.Deny {
		t.Fatalf("非 git 仓库不应阻断：%s", h.Reason)
	}

	dir := stageGateRepo(t, activeTasks)
	writeFile(t, dir, "docs/architecture/interfaces.txt", "IF-001\nfunc A()\n")
	if h := hook(t, dir, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, "docs/tasks.md"), "content": activeTasks}}); h.Deny {
		t.Fatalf("仅有 interfaces.txt 变动时写 tasks.md 不应阻断：%s", h.Reason)
	}

	futureDir := writeTree(t, map[string]string{
		"docs/PRD.md":                          "# PRD\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 当前\n- Status: Active\n- Release: 1\n- Priority: P0\n\n### FR-002 未来\n- Status: Active\n- Release: 2\n- Priority: P0\n",
		"docs/architecture/overview.md":        "# 架构\n\n- Status: Draft\n\n### MOD-01 api\n- Status: Active\n- Paths: internal/api/**\n- Public: internal/api/api.go\n- Depends:\n- Interfaces: IF-001, IF-002\n- Covers: FR-001, FR-002\n- Core: false\n- Coverage: 70\n",
		"docs/architecture/modules/modules.md": "# 模块\n\n### IF-001 A\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\nfunc A()\n```\n\n### IF-002 Future\n- Module: MOD-01\n- Covers: FR-002\n\n```go\n// IF-002\nfunc Future()\n```\n",
		"internal/api/api.go":                  "package api\n\n// harness:IF-001\nfunc A() {}\n",
	})
	wantPass(t, checkJSON(t, futureDir, "if.01"))
}

func TestStageGate_AC_067_2_N1(t *testing.T) {
	twoTasks := taskDoc(
		task("T-001", "Done", "FR-001", "MOD-01", "internal/api/**", "", ""),
		task("T-002", "Todo", "FR-002", "MOD-02", "internal/store/**", "", "T-001"),
	)
	dir := stageGateRepo(t, twoTasks)
	writeFile(t, dir, "internal/store/s.go", "package store\n")
	gitExec(t, dir, "add", "internal/store/s.go")
	gitExec(t, dir, "commit", "-m", "store")

	t2InProg := strings.Replace(twoTasks, "### T-002 某任务\n- Status: Todo", "### T-002 某任务\n- Status: InProgress", 1)
	if h := hook(t, dir, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, "docs/tasks.md"), "content": t2InProg}}); h.Deny {
		t.Fatalf("干净工作区开启 T-002 应放行：%s", h.Reason)
	}
	writeFile(t, dir, "docs/tasks.md", t2InProg)
	if h := hook(t, dir, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, "internal/store/s.go"), "content": "package store\n// ok\n"}}); h.Deny {
		t.Fatalf("干净工作区写入 T-002 范围源码应放行：%s", h.Reason)
	}
}

func TestStageGate_AC_067_2_E1(t *testing.T) {
	twoTasks := taskDoc(
		task("T-001", "Todo", "FR-001", "MOD-01", "internal/api/**", "", ""),
		task("T-002", "Todo", "FR-002", "MOD-02", "internal/store/**", "", ""),
	)
	dir := stageGateRepo(t, twoTasks)
	// 工作区存在属于 T-001 的未提交源码改动
	writeFile(t, dir, "internal/api/a.go", "package api\n// dirty\n")
	t2InProg := strings.Replace(twoTasks, "### T-002 某任务\n- Status: Todo", "### T-002 某任务\n- Status: InProgress", 1)
	h := hook(t, dir, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, "docs/tasks.md"), "content": t2InProg}})
	if !h.Deny || !strings.Contains(h.Reason, "internal/api/a.go") {
		t.Fatalf("存在范围外未提交源码时开启 T-002 应被拒绝：%+v", h)
	}
}

func TestStageGate_AC_067_2_E2(t *testing.T) {
	twoTasks := taskDoc(
		task("T-001", "InProgress", "FR-001", "MOD-01", "internal/api/**", "", ""),
		task("T-002", "Todo", "FR-002", "MOD-02", "internal/store/**", "", "T-001"),
	)
	dir := stageGateRepo(t, twoTasks)
	// T-001 在工作区新标为 Done 但尚未提交，同时开启 T-002
	t1DoneT2InProg := strings.Replace(
		strings.Replace(twoTasks, "### T-001 某任务\n- Status: InProgress", "### T-001 某任务\n- Status: Done", 1),
		"### T-002 某任务\n- Status: Todo", "### T-002 某任务\n- Status: InProgress", 1,
	)
	h := hook(t, dir, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, "docs/tasks.md"), "content": t1DoneT2InProg}})
	if !h.Deny || !strings.Contains(h.Reason, "T-001") {
		t.Fatalf("存在未提交的新标 Done 任务 T-001 时开启 T-002 应被拒绝：%+v", h)
	}
}

func TestStageGate_AC_067_2_B1(t *testing.T) {
	// 非 git 仓库放行；工作区仅有当前 InProgress 任务自身范围内的改动时放行。
	noGit := gateDir(t, true, activeTasks)
	writeFile(t, noGit, "other/b.go", "package other\n// dirty\n")
	if h := hook(t, noGit, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(noGit, "internal/api/a.go"), "content": "package api\n// ok\n"}}); h.Deny {
		t.Fatalf("非 git 仓库不应触发任务提交门禁：%s", h.Reason)
	}

	dir := stageGateRepo(t, activeTasks)
	writeFile(t, dir, "internal/api/a.go", "package api\n// in-scope dirty\n")
	if h := hook(t, dir, "PreToolUse", map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, "internal/api/a.go"), "content": "package api\n// edit again\n"}}); h.Deny {
		t.Fatalf("工作区仅有当前任务范围内改动时应放行：%s", h.Reason)
	}
}

func TestPreCommitStageDeadlock_AC_067_1(t *testing.T) {
	dir := stageGateRepo(t, activeTasks)
	// 1. 同版本（Release: 1 == Current-Release: 1）新增 FR-009，仅暂存 docs/PRD.md
	prd := readFile(t, dir, "docs/PRD.md")
	newFR := "\n### FR-009 同版本新增需求\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-009-1: 新增能力。\n  - AC-009-1/N1: 正常\n  - AC-009-1/E1: 异常\n"
	prd = strings.Replace(prd, "### FR-001", newFR+"\n### FR-001", 1)
	prd = strings.Replace(prd, "| CHG-001 |", "| CHG-009 | 2026-12-12 | 新增 | FR-009 | 同版本新增需求 |\n| CHG-001 |", 1)
	writeFile(t, dir, "docs/PRD.md", prd)

	// 暂存区为空时运行全套 pre-commit 规则，应报 trace.01 / task.02
	if r := runHarness(t, dir, "check", "pre-commit"); r.Code == 0 {
		t.Fatalf("暂存区为空时 pre-commit 应检查下游覆盖：%s", r.Stdout)
	}

	// Stage 1：仅暂存 docs/PRD.md，pre-commit 只跑 Stage 1 规则，不因 trace.01/task.02 死锁
	gitExec(t, dir, "add", "docs/PRD.md")
	if r := runHarness(t, dir, "check", "pre-commit"); r.Code != 0 {
		t.Fatalf("Stage 1 仅暂存 PRD 时 pre-commit 应通过：%s%s", r.Stdout, r.Stderr)
	}
	gitExec(t, dir, "commit", "-m", "docs(prd): add FR-009")

	// Stage 2：仅暂存 docs/architecture/overview.md（覆盖 FR-009），pre-commit 不跑 task.02，不死锁
	ov := strings.Replace(readFile(t, dir, "docs/architecture/overview.md"), "- Covers: FR-001", "- Covers: FR-001, FR-009", 1)
	writeFile(t, dir, "docs/architecture/overview.md", ov)
	gitExec(t, dir, "add", "docs/architecture/overview.md")
	if r := runHarness(t, dir, "check", "pre-commit"); r.Code != 0 {
		t.Fatalf("Stage 2 仅暂存架构文档时 pre-commit 应通过：%s%s", r.Stdout, r.Stderr)
	}
	gitExec(t, dir, "commit", "-m", "docs(arch): cover FR-009")

	// Stage 3：暂存 docs/tasks.md 但未覆盖 FR-009 时，pre-commit 必须报 task.02
	writeFile(t, dir, "docs/tasks.md", readFile(t, dir, "docs/tasks.md")+"\n<!-- touch -->\n")
	gitExec(t, dir, "add", "docs/tasks.md")
	if r := runHarness(t, dir, "check", "pre-commit"); r.Code == 0 || !strings.Contains(r.Stdout, "task.02") {
		t.Fatalf("Stage 3 暂存 tasks.md 且未覆盖 FR-009 时应报 task.02：%d %s", r.Code, r.Stdout)
	}
}
