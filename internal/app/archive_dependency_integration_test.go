package app_test

import (
	"strings"
	"testing"
)

const archiveOne = "docs/tasks/archive/release-1.md"

func TestArchiveDependency_AC_096_1_E1(t *testing.T) {
	t.Parallel()
	dir := dependencyRepo(t, dependencyDoc("Blocked", "Todo", "T-001"))
	stage(t, dir, map[string]string{
		"docs/tasks.md":           strings.Replace(dependencyDoc("Blocked", "InProgress", "T-001"), t002, "", 1),
		archiveOne:                taskDoc(strings.Replace(t002, "InProgress", "Done", 1)),
		"internal/store/store.go": "package store\n",
	})
	for _, rule := range []string{"task.07", "pre-commit"} {
		wantViolation(t, checkJSON(t, dir, rule), "task.07", "T-002", "T-001", "Blocked")
	}
	wantViolation(t, checkJSON(t, dir, "commit", "--msg-file", msgFile(t, downstreamMessage)), "commit.06", "T-002", "T-001", "Blocked")
	git(t, dir, "commit", "-qm", downstreamMessage)
	bad := strings.TrimSpace(git(t, dir, "rev-parse", "HEAD"))
	stage(t, dir, map[string]string{"docs/tasks.md": taskDoc(t001)})
	git(t, dir, "commit", "-qm", "later\n\nTask: T-001")
	wantViolation(t, checkJSON(t, dir, "commits", "HEAD~2..HEAD"), "commit.06", bad[:8], "T-002", "T-001", "Blocked")
}

func TestArchiveDependency_AC_096_1_E2(t *testing.T) {
	t.Parallel()
	for _, initial := range []string{taskDoc(), taskDoc(strings.Replace(t001, "Done", "Todo", 1))} {
		dir := dependencyRepo(t, dependencyDoc("Todo", "Todo", "T-001"))
		stage(t, dir, map[string]string{"docs/tasks.md": initial})
		git(t, dir, "commit", "-qm", "base")
		stage(t, dir, map[string]string{"docs/tasks.md": taskDoc(), archiveOne: taskDoc(t001)})
		wantViolation(t, checkJSON(t, dir, "task.07"), "task.07", "T-001", "归档")
		// 保留暂存区，工作区撤去伪造的任务，仍须拒绝。
		writeFile(t, dir, archiveOne, taskDoc())
		wantViolation(t, checkJSON(t, dir, "pre-commit"), "task.07", "暂存区", "T-001", "归档")
		msg := "archive\n\nChange: CHG-001"
		wantViolation(t, checkJSON(t, dir, "commit", "--msg-file", msgFile(t, msg)), "commit.06", "T-001", "归档")
		git(t, dir, "commit", "-qm", msg)
		wantViolation(t, checkJSON(t, dir, "commits", "HEAD~1..HEAD"), "commit.06", "T-001", "归档")
	}
}

func TestArchiveDependency_AC_096_1_N1(t *testing.T) {
	t.Parallel()
	dir := dependencyRepo(t, dependencyDoc("Done", "Todo", "T-001"))
	stage(t, dir, map[string]string{"docs/tasks.md": taskDoc(t002), archiveOne: taskDoc(t001), "internal/store/store.go": "package store\n"})
	wantPass(t, checkJSON(t, dir, "task.07"))
	installDependencyHook(t, dir)
	git(t, dir, "commit", "-qm", downstreamMessage)
	wantPass(t, checkJSON(t, dir, "commits", "HEAD~1..HEAD"))
}

func TestArchiveDependency_AC_096_1_B1(t *testing.T) {
	t.Parallel()
	dir := dependencyRepo(t, dependencyDoc("Done", "Todo", "T-001"))
	stage(t, dir, map[string]string{"docs/tasks.md": taskDoc(strings.Replace(t002, "InProgress", "Todo", 1)), archiveOne: taskDoc(t001)})
	git(t, dir, "commit", "-qm", "archive")
	git(t, dir, "mv", archiveOne, "docs/tasks/archive/release-2.md")
	checkReady(t, dir, true)
	wantPass(t, checkJSON(t, dir, "task.07"))
	git(t, dir, "commit", "-qm", "rename\n\nTask: T-001")
	wantPass(t, checkJSON(t, dir, "commit.06"))
	wantPass(t, checkJSON(t, dir, "commits", "HEAD~1..HEAD"))
}

func TestDependencyParent_AC_096_2_E1(t *testing.T) {
	t.Parallel()
	dir := dependencyRepo(t, dependencyDoc("Blocked", "Todo", "T-001"))
	stage(t, dir, map[string]string{"docs/tasks.md": dependencyDoc("Done", "Done", "T-001")})
	git(t, dir, "commit", "-qm", downstreamMessage)
	shallow := t.TempDir()
	git(t, dir, "clone", "-q", "--depth=1", "file://"+dir, shallow)
	wantViolation(t, checkJSON(t, shallow, "commit.06", "--commits", "HEAD"), "commit.06", "补全 Git 历史")
}
