package app_test

import (
	"strings"
	"testing"
)

func TestDependencyWithoutGit(t *testing.T) {
	dir := dependencyRepo(t, dependencyDoc("Blocked", "Todo", "T-001"))
	writeFile(t, dir, "docs/tasks.md", dependencyDoc("Done", "Done", "T-001"))
	t.Setenv("PATH", t.TempDir())
	r := runHarness(t, dir, "check", "task.07")
	if r.Code == 0 || !strings.Contains(strings.ToLower(r.Stderr+r.Stdout), "git") {
		t.Fatalf("missing Git must block: %+v", r)
	}
}
