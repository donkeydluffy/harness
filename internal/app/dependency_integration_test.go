package app_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func dependencyDoc(status, down, depends string) string {
	return taskDoc(task("T-001", status, "FR-001", "MOD-01", "internal/api/**", "", ""),
		task("T-002", down, "FR-002", "MOD-02", "internal/store/**", depends, ""))
}

func dependencyRepo(t *testing.T, doc string) string {
	t.Helper()
	dir := stageGateRepo(t, doc)
	for _, target := range []string{"docs/architecture/overview.md", "docs/architecture/modules/modules.md", "docs/architecture/flows.md", "docs/tasks.md"} {
		mustApprove(t, dir, target)
	}
	gitExec(t, dir, "add", ".")
	gitExec(t, dir, "commit", "--allow-empty", "-m", "approve")
	return dir
}

func checkReady(t *testing.T, dir string, want bool) {
	t.Helper()
	r := runHarness(t, dir, "wait-approve", "--json", "--timeout=100ms")
	var rep struct{ Ready []string }
	if r.Code != 0 || json.Unmarshal([]byte(r.Stdout), &rep) != nil || slices.Contains(rep.Ready, "T-002") != want {
		t.Errorf("wait: %+v", r)
	}
	h := startHook(t, dir)
	_, ready, _ := strings.Cut(h.Reason, "可开工任务：")
	ready, _, _ = strings.Cut(ready, "\n")
	if strings.Contains(ready, "T-002") != want {
		t.Errorf("session: %s", h.Reason)
	}
}

func TestDependency_AC_092_1_E1(t *testing.T) {
	t.Parallel()
	dir := dependencyRepo(t, dependencyDoc("Blocked", "Todo", "T-001"))
	for _, status := range []string{"Blocked", "InProgress", "Todo"} {
		writeFile(t, dir, "docs/tasks.md", dependencyDoc(status, "Todo", "T-001"))
		checkReady(t, dir, false)
	}
}

func TestDependency_AC_092_2_E1(t *testing.T) {
	t.Parallel()
	dir := dependencyRepo(t, dependencyDoc("Blocked", "Todo", "T-001"))
	doc := dependencyDoc("Blocked", "InProgress", "T-001")
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "docs/tasks.md", doc)), "T-002", "T-001", "Blocked")
	writeFile(t, dir, "docs/tasks.md", doc)
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "internal/store/b.go", "package store")), "T-002", "T-001", "Blocked")
	for _, state := range []string{"InProgress", "Done"} {
		writeFile(t, dir, "docs/tasks.md", dependencyDoc("Blocked", state, "T-001"))
		wantViolation(t, checkJSON(t, dir, "task.07"), "task.07", "T-002", "T-001", "Blocked")
	}
	writeFile(t, dir, "docs/tasks.md", dependencyDoc("Done", "InProgress", "T-001"))
	wantViolation(t, checkJSON(t, dir, "task.07"), "task.07", "T-002", "T-001", "尚未提交")
}

func TestDependency_AC_092_1_N1(t *testing.T) {
	t.Parallel()
	doc := dependencyDoc("Done", "Todo", "T-001, T-003") + task("T-003", "Done", "FR-001", "MOD-01", "internal/api/**", "", "")
	checkReady(t, dependencyRepo(t, doc), true)
}

func TestDependency_AC_092_1_E2(t *testing.T) {
	t.Parallel()
	dir := dependencyRepo(t, dependencyDoc("Done", "Todo", "T-001"))
	for _, tc := range []struct{ dep, back, want string }{
		{"T-999", "", "T-999"}, {"T-002", "", "T-002 -> T-002"}, {"T-001", "T-002", "T-001 -> T-002 -> T-001"},
	} {
		doc := strings.Replace(dependencyDoc("Done", "Todo", tc.dep), "- Depends: \n", "- Depends: "+tc.back+"\n", 1)
		writeFile(t, dir, "docs/tasks.md", doc)
		wantViolation(t, checkJSON(t, dir, "task.01"), "task.01", tc.want)
		wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "docs/tasks.md", strings.Replace(doc, "Status: Todo", "Status: InProgress", 1))), "T-002")
	}
}

func TestDependency_AC_092_1_B1(t *testing.T) {
	t.Parallel()
	checkReady(t, dependencyRepo(t, dependencyDoc("Blocked", "Todo", "")), true)
	dir := dependencyRepo(t, dependencyDoc("Done", "Todo", "T-001"))
	writeFile(t, dir, "docs/tasks/archive/release-1.md", taskDoc(t001))
	writeFile(t, dir, "docs/tasks.md", strings.Replace(dependencyDoc("Done", "Todo", "T-001"), t001, "", 1))
	gitExec(t, dir, "add", "docs")
	gitExec(t, dir, "commit", "-m", "archive")
	wantPass(t, checkJSON(t, dir, "task.01"))
	checkReady(t, dir, true)
}

const downstreamMessage = "implement store\n\nTask: T-002"

func installDependencyHook(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "config", "user.email", "test@example.com")
	git(t, dir, "config", "user.name", "test")
	p := filepath.Join(dir, ".git", "hooks", "commit-msg")
	if err := os.WriteFile(p, []byte("#!/bin/sh\nexec \""+harnessBin+"\" check commit --msg-file \"$1\"\n"), 0755); err != nil {
		t.Fatal(err)
	}
}

func TestCommitDependency_AC_092_2_E2(t *testing.T) {
	t.Parallel()
	dir := dependencyRepo(t, dependencyDoc("Blocked", "Todo", "T-001"))
	stage(t, dir, map[string]string{"docs/tasks.md": dependencyDoc("Done", "InProgress", "T-001"), "internal/store/b.go": "package store\n"})
	installDependencyHook(t, dir)
	cmd := exec.Command("git", "commit", "-m", downstreamMessage)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "commit.06") || !strings.Contains(string(out), "T-001") {
		t.Fatalf("hook: %v %s", err, out)
	}
	// 用 Git 对象构造外部提交历史，验证 CI 不依赖本地钩子。
	tree := strings.TrimSpace(git(t, dir, "write-tree"))
	bad := strings.TrimSpace(git(t, dir, "commit-tree", tree, "-p", "HEAD", "-m", downstreamMessage))
	later := strings.TrimSpace(git(t, dir, "commit-tree", tree, "-p", bad, "-m", "finish\n\nTask: T-001"))
	wantViolation(t, checkJSON(t, dir, "commits", "HEAD.."+later), "commit.06", bad[:8], "T-002", "T-001", "尚未提交")
}

func TestCommitDependency_AC_092_2_N1(t *testing.T) {
	t.Parallel()
	dir := dependencyRepo(t, dependencyDoc("Todo", "Todo", "T-001"))
	installDependencyHook(t, dir)
	stage(t, dir, map[string]string{"docs/tasks.md": dependencyDoc("Done", "Todo", "T-001")})
	git(t, dir, "commit", "-m", "api\n\nTask: T-001")
	doc := dependencyDoc("Done", "InProgress", "T-001")
	wantAllow(t, hook(t, dir, "PreToolUse", writeTool(dir, "docs/tasks.md", doc)))
	writeFile(t, dir, "docs/tasks.md", doc)
	wantAllow(t, hook(t, dir, "PreToolUse", writeTool(dir, "internal/store/b.go", "package store")))
	wantPass(t, checkJSON(t, dir, "task.07"))
	stage(t, dir, map[string]string{"internal/store/b.go": "package store\n"})
	git(t, dir, "commit", "-m", downstreamMessage)
	wantPass(t, checkJSON(t, dir, "commits", "HEAD~2..HEAD"))
}

func TestCommitDependency_AC_092_2_B1(t *testing.T) {
	t.Parallel()
	dir := dependencyRepo(t, dependencyDoc("Todo", "Todo", "T-001"))
	installDependencyHook(t, dir)
	stage(t, dir, map[string]string{"docs/tasks.md": dependencyDoc("Blocked", "Todo", "T-001")})
	git(t, dir, "commit", "-m", "planning\n\nChange: CHG-001")
	stage(t, dir, map[string]string{"docs/tasks.md": dependencyDoc("Done", "Todo", "T-001")})
	git(t, dir, "commit", "-m", "api\n\nTask: T-001")
	archive := "docs/tasks/archive/release-1.md"
	active := strings.Replace(dependencyDoc("Done", "Todo", "T-001"), t001, "", 1)
	stage(t, dir, map[string]string{archive: taskDoc(t001), "docs/tasks.md": active})
	git(t, dir, "commit", "-m", "archive\n\nChange: CHG-001")
	stage(t, dir, map[string]string{"docs/tasks.md": strings.Replace(active, "Status: Todo", "Status: Done", 1)})
	git(t, dir, "commit", "-m", downstreamMessage)
	wantPass(t, checkJSON(t, dir, "commits", "HEAD~4..HEAD"))
	writeFile(t, dir, archive, strings.Replace(taskDoc(t001), "Status: Done", "Status: Blocked", 1))
	wantPass(t, checkJSON(t, dir, "commits", "HEAD~1..HEAD"))
}
