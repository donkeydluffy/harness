package app_test

import (
	"os"
	"path/filepath"
	"testing"
)

// approvedGitRepo 返回已初始化 git 仓库并提交初始基线的仓库：PRD、MOD-02 与 InProgress 的 T-002 均已按单位批准。
func approvedGitRepo(t *testing.T) string {
	t.Helper()
	dir := chainRepo(t)
	start(t, dir, "T-002")
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "init")
	return dir
}

func msgFile(t *testing.T, msg string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "COMMIT_EDITMSG")
	if err := os.WriteFile(p, []byte(msg), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// ---- AC-065-1 commit.06 提交批准链校验 ----

func TestCommitApproval_AC_065_1_N1(t *testing.T) {
	dir := approvedGitRepo(t)
	stage(t, dir, map[string]string{"internal/store/store.go": "package store\n\nvar X = 1\n"})
	msg := "feat: 存储实现\n\nTask: T-002\n"
	wantPass(t, checkJSON(t, dir, "commit", "--msg-file", msgFile(t, msg)))
	git(t, dir, "commit", "-q", "-m", msg)
	wantPass(t, checkJSON(t, dir, "commits", "HEAD~1..HEAD"))
}

func TestCommitApproval_AC_065_1_E1(t *testing.T) {
	dir := approvedGitRepo(t)
	// 修改上游需求 FR-002 使 T-002 批准失效，并试图同时把 T-002 改为 Done 绕过门禁。
	editFile(t, dir, "docs/PRD.md", "- AC-002-1: 记录问答。", "- AC-002-1: 记录问答与结论。")
	editFile(t, dir, "docs/tasks.md", "- Status: InProgress", "- Status: Done")
	writeFile(t, dir, "internal/store/store.go", "package store\n\nvar X = 1\n")
	git(t, dir, "add", "-A")
	msg := "feat: 绕过批准直接完成\n\nTask: T-002\n"
	wantViolation(t, checkJSON(t, dir, "commit", "--msg-file", msgFile(t, msg)), "commit.06", "T-002", "FR-002")
	git(t, dir, "commit", "-q", "-m", msg)
	wantViolation(t, checkJSON(t, dir, "commits", "HEAD~1..HEAD"), "commit.06", "T-002", "FR-002")
}

func TestCommitApproval_AC_065_1_E2(t *testing.T) {
	dir := unitRepo(t)
	writeFile(t, dir, "docs/tasks.md", t002Todo)
	writeFile(t, dir, "internal/store/store.go", "package store\n")
	mustApprove(t, dir, "prd", "MOD-02") // T-002 未批准
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "init")
	stage(t, dir, map[string]string{"internal/store/store.go": "package store\n\nvar X = 1\n"})
	msg := "feat: 未批准任务提交\n\nTask: T-002\n"
	wantViolation(t, checkJSON(t, dir, "commit", "--msg-file", msgFile(t, msg)), "commit.06", "T-002", "未批准")
}

func TestCommitApproval_AC_065_1_B1(t *testing.T) {
	dir := approvedGitRepo(t)
	// 只改动 PRD 并带 Change 尾注，commit.06 不应阻断。
	prd := readFile(t, dir, "docs/PRD.md") + "\n## 变更日志\n\n| 编号 | 日期 | 动作 | 对象 | 说明 |\n|---|---|---|---|---|\n| CHG-001 | 2026-12-09 | 修改 | FR-002 | 补充说明 |\n"
	writeFile(t, dir, "docs/PRD.md", prd)
	editFile(t, dir, "docs/PRD.md", "- AC-002-1: 记录问答。", "- AC-002-1: 记录问答与结论。")
	git(t, dir, "add", "docs/PRD.md")
	msg := "docs: 修改 FR-002 草稿\n\nChange: CHG-001\n"
	wantPass(t, checkJSON(t, dir, "commit", "--msg-file", msgFile(t, msg)))
}

func TestCommitApproval_AC_065_1_HistoricalDoneEvolvedUpstream(t *testing.T) {
	dir := approvedGitRepo(t)
	base := r24GitOut(t, dir, "rev-parse", "HEAD")

	// 1. 先按有效批准链实现并完成 T-002
	writeFile(t, dir, "internal/store/store.go", "package store\n\nvar X = 1\n")
	editFile(t, dir, "docs/tasks.md", "- Status: InProgress", "- Status: Done")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "feat: 完成存储实现\n\nTask: T-002\n")

	// 2. 后续版本演进共享上游 FR-002 并重新批准 FR-002 与 MOD-02（历史 Done 任务 T-002 按设计跳过重批）
	editFile(t, dir, "docs/PRD.md",
		"- AC-002-1: 记录问答。", "- AC-002-1: 记录问答与后续演进。",
		"| CHG-001 | 2026-11-25 | 新增 | NFR-001, NFR-002 | 初稿 |",
		"| CHG-001 | 2026-11-25 | 新增 | NFR-001, NFR-002 | 初稿 |\n| CHG-002 | 2026-12-20 | 修改 | FR-002 | 后续版本演进 |")
	mustApprove(t, dir, "prd", "MOD-02")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "docs: 演进上游需求\n\nChange: CHG-002\n")

	// 跨多提交历史范围检查应放行已 Done 且自身未变的历史任务（与 approve.01 / approval.Plan 一致）
	wantPass(t, checkJSON(t, dir, "commits", base+"..HEAD"))

	// 但实时暂存区新增指向该历史级联失效任务的提交仍须被 commit.06 拦截
	stage(t, dir, map[string]string{"internal/store/store.go": "package store\n\nvar X = 2\n"})
	wantViolation(t, checkJSON(t, dir, "commit", "--msg-file", msgFile(t, "feat: 复用历史任务\n\nTask: T-002\n")), "commit.06", "T-002")
	git(t, dir, "reset", "-q", "HEAD", "--", "internal/store/store.go")
	git(t, dir, "checkout", "--", "internal/store/store.go")

	// 且若历史 Done 任务自身正文被篡改，历史范围检查仍须拦截
	writeFile(t, dir, "docs/tasks.md", readFile(t, dir, "docs/tasks.md")+"\n篡改历史任务正文。\n")
	git(t, dir, "add", "docs/tasks.md")
	git(t, dir, "commit", "-q", "-m", "docs: 篡改历史任务\n\nChange: CHG-002\n")
	wantViolation(t, checkJSON(t, dir, "commits", base+"..HEAD"), "commit.06", "T-002")
}

// ---- AC-065-2 task.07 拦截工作区新标 Done 的未批准任务 ----

func TestTaskDoneGate_AC_065_2_N1(t *testing.T) {
	dir := approvedGitRepo(t)
	editFile(t, dir, "docs/tasks.md", "- Status: InProgress", "- Status: Done")
	wantPass(t, checkJSON(t, dir, "task.07"))
}

func TestTaskDoneGate_AC_065_2_E1(t *testing.T) {
	dir := approvedGitRepo(t)
	editFile(t, dir, "docs/PRD.md", "- AC-002-1: 记录问答。", "- AC-002-1: 记录问答与结论。")
	editFile(t, dir, "docs/tasks.md", "- Status: InProgress", "- Status: Done")
	wantViolation(t, checkJSON(t, dir, "task.07"), "task.07", "T-002", "FR-002")
}

func TestTaskDoneGate_AC_065_2_B1(t *testing.T) {
	dir := approvedGitRepo(t)
	// 先把 T-002 作为 Done 提交进 HEAD，随后再修改上游需求 FR-002。
	editFile(t, dir, "docs/tasks.md", "- Status: InProgress", "- Status: Done")
	git(t, dir, "add", "docs/tasks.md")
	git(t, dir, "commit", "-q", "-m", "done\n\nTask: T-002")
	editFile(t, dir, "docs/PRD.md", "- AC-002-1: 记录问答。", "- AC-002-1: 记录问答与后续版本调整。")
	wantPass(t, checkJSON(t, dir, "task.07"))
}
