package app_test

import (
	"encoding/json"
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
	dir := dependencyRepo(t, dependencyDoc("Blocked", "Todo", "T-001"))
	for _, status := range []string{"Blocked", "InProgress", "Todo"} {
		writeFile(t, dir, "docs/tasks.md", dependencyDoc(status, "Todo", "T-001"))
		checkReady(t, dir, false)
	}
}

func TestDependency_AC_092_2_E1(t *testing.T) {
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
	doc := dependencyDoc("Done", "Todo", "T-001, T-003") + task("T-003", "Done", "FR-001", "MOD-01", "internal/api/**", "", "")
	checkReady(t, dependencyRepo(t, doc), true)
}

func TestDependency_AC_092_1_E2(t *testing.T) {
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
	checkReady(t, dependencyRepo(t, dependencyDoc("Blocked", "Todo", "")), true)
	dir := dependencyRepo(t, dependencyDoc("Done", "Todo", "T-001"))
	writeFile(t, dir, "docs/tasks/archive/release-1.md", taskDoc(t001))
	writeFile(t, dir, "docs/tasks.md", strings.Replace(dependencyDoc("Done", "Todo", "T-001"), t001, "", 1))
	gitExec(t, dir, "add", "docs")
	gitExec(t, dir, "commit", "-m", "archive")
	wantPass(t, checkJSON(t, dir, "task.01"))
	checkReady(t, dir, true)
}
