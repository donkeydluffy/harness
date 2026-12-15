package preview

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func gitInitCommit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=alice", "GIT_AUTHOR_EMAIL=alice@example.com",
		"GIT_COMMITTER_NAME=alice", "GIT_COMMITTER_EMAIL=alice@example.com",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestBuildEvolutionView_HeatTiersAndTriggers(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"harness.json": `{"languages":["go"],"sourcePaths":["internal/**"],"stability":{"maxFanOut":2},"evolution":{"minSamples":4,"minCoChanges":3,"couplingThreshold":0.50,"minCommits":3,"maxFiles":2,"maxInterfaces":1,"maxBlocks30d":1}}`,
		"docs/architecture/overview.md": "# 架构\n- Status: Draft\n\n" +
			"### MOD-01 hot\n- Status: Active\n- Paths: internal/a/**\n- Public: internal/a/a1.go\n- Depends: MOD-03\n- Interfaces: IF-001\n- Covers: FR-001\n- Owner: @team-a\n- Core: true\n- Coverage: 80\n\n" +
			"### MOD-02 warm\n- Status: Active\n- Paths: internal/b/**\n- Public: internal/b/b.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Owner: @team-b\n- Core: false\n- Coverage: 80\n\n" +
			"### MOD-03 low\n- Status: Active\n- Paths: internal/c/**\n- Public: internal/c/c.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Owner: @team-a\n- Core: false\n- Coverage: 80\n\n" +
			"### MOD-04 cold\n- Status: Active\n- Paths: internal/d/**\n- Public: internal/d/d.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Owner: @team-a\n- Core: false\n- Coverage: 80\n",
		"internal/a/a2.go": "package a\nconst A2 = 1\n",
		"internal/c/c.go":  "package c\nconst C = 1\n",
	})
	gitInitCommit(t, dir, "init", "-q", "-b", "main")
	for i := 1; i <= 4; i++ {
		writeFiles(t, dir, map[string]string{
			"internal/a/a1.go": fmt.Sprintf("package a\nconst A1 = %d\n", i),
			"internal/b/b.go":  fmt.Sprintf("package b\nconst B = %d\n", i),
		})
		gitInitCommit(t, dir, "add", "-A")
		gitInitCommit(t, dir, "commit", "-q", "-m", fmt.Sprintf("feat: %d\n\nTask: T-%03d", i, i))
	}
	if err := metrics.Append(dir, metrics.Event{At: time.Now().UTC().Add(-time.Hour), Trigger: "check", Blocked: true, Rules: []string{"deps.01"}, Files: []string{"internal/a/a1.go"}}); err != nil {
		t.Fatal(err)
	}

	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	ev := buildEvolutionView(s)
	if !ev.Available || ev.Samples != 4 || len(ev.Modules) != 4 || len(ev.Couplings) != 1 {
		t.Fatalf("buildEvolutionView mismatch: %+v", ev)
	}
	hot, warm, low, cold := ev.Modules[0], ev.Modules[1], ev.Modules[2], ev.Modules[3]
	if !hot.Hotspot || hot.HeatTier != 3 || len(hot.Triggers) != 4 {
		t.Fatalf("MOD-01 should be tier-3 hotspot with 4 objective triggers: %+v", hot)
	}
	if warm.Hotspot || warm.HeatTier != 2 {
		t.Fatalf("MOD-02 should be tier-2 non-hotspot: %+v", warm)
	}
	if low.Commits != 1 || low.HeatTier != 1 {
		t.Fatalf("MOD-03 should be tier-1 low frequency: %+v", low)
	}
	if cold.Commits != 0 || cold.HeatTier != 0 {
		t.Fatalf("MOD-04 should be tier-0 cold: %+v", cold)
	}
	if !ev.Couplings[0].Implicit || !ev.Couplings[0].CrossOwner {
		t.Fatalf("coupling flags mismatch: %+v", ev.Couplings[0])
	}

	// Build 产出的 HTML 含演进 JSON 与无障碍摘要
	res, err := Build(dir, Options{Target: "docs/architecture/overview.md"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(res.Path)
	if err != nil {
		t.Fatal(err)
	}
	html := string(raw)
	if !strings.Contains(html, "const EVOLUTION=") || !strings.Contains(html, "非测试源文件 2 &gt;= 2") {
		t.Fatalf("Build HTML 缺少演进数据或热点触发事实")
	}

	// 非 git 目录降级
	ngDir := t.TempDir()
	writeFiles(t, ngDir, map[string]string{"docs/architecture/overview.md": "# 架构\n- Status: Draft\n"})
	ns, err := workspace.Load(ngDir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	nev := buildEvolutionView(ns)
	if nev.Available || nev.InsufficientReason == "" {
		t.Fatalf("non-git should be unavailable with reason: %+v", nev)
	}
	_ = filepath.Clean(res.Path)
}
