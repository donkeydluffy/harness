package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDependencyWithoutGit(t *testing.T) {
	dir := dependencyRepo(t, dependencyDoc("Blocked", "Todo", "T-001"))
	writeFile(t, dir, "docs/tasks.md", dependencyDoc("Done", "Todo", "T-001"))
	t.Setenv("PATH", t.TempDir())
	if r := runHarness(t, dir, "wait-approve", "--json", "--timeout=100ms"); r.Code == 0 || !strings.Contains(r.Stderr, "Git") {
		t.Fatalf("wait: %+v", r)
	}
	if h := hook(t, dir, "SessionStart", map[string]any{}); !strings.Contains(h.Raw, "Git") || strings.Contains(h.Raw, "可开工任务：T-002") {
		t.Fatalf("session: %+v", h)
	}
	doc := dependencyDoc("Done", "InProgress", "T-001")
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "docs/tasks.md", doc)), "Git")
	writeFile(t, dir, "docs/tasks.md", doc)
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "internal/store/b.go", "package store")), "Git")
	writeFile(t, dir, "docs/tasks.md", dependencyDoc("Done", "Done", "T-001"))
	r := runHarness(t, dir, "check", "task.07")
	if r.Code == 0 || !strings.Contains(strings.ToLower(r.Stderr+r.Stdout), "git") {
		t.Fatalf("missing Git must block: %+v", r)
	}
}

func TestDependency_AC_096_2_N1(t *testing.T) {
	src := dependencyRepo(t, dependencyDoc("Blocked", "Todo", "T-001"))
	root := t.TempDir()
	dir := filepath.Join(root, "project")
	if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, ".git"), filepath.Join(root, ".git")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "harness.json", "{}")
	gitExec(t, root, "add", "-A")
	gitExec(t, root, "commit", "-m", "nested")
	writeFile(t, dir, "docs/tasks.md", dependencyDoc("Done", "Todo", "T-001"))
	checkReady(t, dir, false)
	progress := dependencyDoc("Done", "InProgress", "T-001")
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "docs/tasks.md", progress)), "T-001", "尚未提交")
	gitExec(t, dir, "add", "docs/tasks.md")
	gitExec(t, dir, "commit", "-m", "complete")
	checkReady(t, dir, true)
	wantAllow(t, hook(t, dir, "PreToolUse", writeTool(dir, "docs/tasks.md", progress)))
	writeFile(t, dir, "docs/tasks.md", progress)
	wantAllow(t, hook(t, dir, "PreToolUse", writeTool(dir, "internal/store/b.go", "package store")))
	wantPass(t, checkJSON(t, dir, "task.07"))
}

func TestDependency_AC_096_2_B1(t *testing.T) {
	for _, version := range []string{"absent", "v1", "v2"} {
		t.Run(version, func(t *testing.T) {
			dir := dependencyRepo(t, dependencyDoc("Blocked", "Todo", "T-001"))
			switch version {
			case "absent":
				if err := os.Remove(filepath.Join(dir, "harness.lock")); err != nil {
					t.Fatal(err)
				}
			case "v1":
				writeFile(t, dir, "harness.lock", `{"version":1}`)
			}
			writeFile(t, dir, "docs/tasks.md", dependencyDoc("Done", "Done", "T-001"))
			wantViolation(t, checkJSON(t, dir, "task.07"), "task.07", "T-002", "T-001", "尚未提交")
			gitExec(t, dir, "add", "docs/tasks.md")
			gitExec(t, dir, "commit", "-m", "historical")
			wantPass(t, checkJSON(t, dir, "task.07"))
		})
	}
}

func TestDependency_AC_096_2_B2(t *testing.T) {
	dir := dependencyRepo(t, dependencyDoc("Done", "Todo", "T-001"))
	if err := os.Rename(filepath.Join(dir, ".git"), filepath.Join(t.TempDir(), "repo")); err != nil {
		t.Fatal(err)
	}
	checkReady(t, dir, true)
	writeFile(t, dir, "docs/tasks.md", dependencyDoc("Blocked", "Todo", "T-001"))
	checkReady(t, dir, false)
	writeFile(t, dir, "docs/tasks.md", dependencyDoc("Done", "Todo", "T-001"))
	gitExec(t, dir, "init")
	checkReady(t, dir, false)
	writeFile(t, dir, "docs/tasks.md", dependencyDoc("Done", "InProgress", "T-001"))
	wantViolation(t, checkJSON(t, dir, "task.07"), "task.07", "T-001", "尚未提交")
}

func TestDependency_AC_096_2_E1(t *testing.T) {
	dir := dependencyRepo(t, dependencyDoc("Blocked", "Todo", "T-001"))
	writeFile(t, dir, "docs/tasks.md", dependencyDoc("Done", "Todo", "T-001"))
	// 保留仓库和引用，暂时移走 HEAD 的任务内容对象。
	oid := strings.TrimSpace(git(t, dir, "rev-parse", "HEAD:docs/tasks.md"))
	file := filepath.Join(dir, ".git", "objects", oid[:2], oid[2:])
	if err := os.Rename(file, file+".save"); err != nil {
		t.Fatal(err)
	}
	checkReady(t, dir, false)
	doc := dependencyDoc("Done", "InProgress", "T-001")
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "docs/tasks.md", doc)), "HEAD", "docs/tasks.md")
	writeFile(t, dir, "docs/tasks.md", doc)
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "internal/store/b.go", "package store")), "HEAD", "docs/tasks.md")
	wantViolation(t, checkJSON(t, dir, "task.07"), "task.07", "HEAD", "docs/tasks.md")
	if err := os.Rename(file+".save", file); err != nil {
		t.Fatal(err)
	}
	wantViolation(t, checkJSON(t, dir, "task.07"), "task.07", "尚未提交")
}
