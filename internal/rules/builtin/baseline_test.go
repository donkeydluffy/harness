package builtin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestBaselineNoCommitsWarn(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "harness.json"), []byte(`{"languages":["go"],"baseline":"origin/main"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}

	for _, r := range []engine.Rule{pkg01{}, test06{}} {
		vs := r.Check(s)
		if len(vs) != 1 || !vs[0].Warn || !strings.Contains(vs[0].Msg, "仓库还没有提交，跳过相对基线的比较") {
			t.Fatalf("%s on empty repo: got %+v", r.ID(), vs)
		}
	}

	// 有提交但基线不存在：报告违规并提示配置 baseline（AC-022-3/B1）
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-q", "-m", "init")
	s2, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []engine.Rule{pkg01{}, test06{}} {
		vs := r.Check(s2)
		if len(vs) != 1 || vs[0].Warn || !strings.Contains(vs[0].Msg, "baseline") {
			t.Fatalf("%s with missing baseline: got %+v", r.ID(), vs)
		}
	}
}
