package metrics

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func runGit(t *testing.T, dir, authorName, authorEmail string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME="+authorName,
		"GIT_AUTHOR_EMAIL="+authorEmail,
		"GIT_COMMITTER_NAME="+authorName,
		"GIT_COMMITTER_EMAIL="+authorEmail,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAnalyzeEvolution_ErrorsAndBoundaries_IF_071(t *testing.T) {
	if _, err := AnalyzeEvolution(nil, EvolutionOptions{}); err == nil {
		t.Fatal("nil snapshot should fail")
	}

	// 非 git 目录返回明确 InsufficientReason 与空列表
	nonGit := t.TempDir()
	writeFile(t, nonGit, "docs/architecture/overview.md", "# 架构\n- Status: Draft\n")
	rep, err := Evolution(nonGit, EvolutionOptions{})
	if err != nil {
		t.Fatalf("non-git Evolution: %v", err)
	}
	if rep.InsufficientReason == "" || len(rep.Modules) != 0 || len(rep.Couplings) != 0 || rep.By != "task" || rep.WindowCommits != 200 {
		t.Fatalf("non-git report mismatch: %+v", rep)
	}

	// 非法聚合维度返回参数错误
	if _, err := Evolution(nonGit, EvolutionOptions{By: "author"}); err == nil {
		t.Fatal("invalid By should return error")
	}

	// 空 git 仓库（无提交）返回明确 InsufficientReason 与空列表
	emptyGit := t.TempDir()
	runGit(t, emptyGit, "a", "a@example.com", "init", "-q", "-b", "main")
	writeFile(t, emptyGit, "docs/architecture/overview.md", "# 架构\n- Status: Draft\n")
	rep, err = Evolution(emptyGit, EvolutionOptions{})
	if err != nil {
		t.Fatalf("empty git Evolution: %v", err)
	}
	if rep.InsufficientReason == "" || len(rep.Modules) != 0 || len(rep.Couplings) != 0 {
		t.Fatalf("empty git report mismatch: %+v", rep)
	}

	// 有效样本低于 minSamples 返回明确 InsufficientReason 与空列表
	writeFile(t, emptyGit, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"],"evolution":{"minSamples":5}}`)
	writeFile(t, emptyGit, "docs/architecture/overview.md", "# 架构\n- Status: Draft\n\n### MOD-01 a\n- Status: Active\n- Paths: internal/a/**\n- Public: internal/a/a.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n")
	writeFile(t, emptyGit, "internal/a/a.go", "package a\n")
	runGit(t, emptyGit, "a", "a@example.com", "add", "-A")
	runGit(t, emptyGit, "a", "a@example.com", "commit", "-q", "-m", "feat: init\n\nTask: T-001")
	rep, err = Evolution(emptyGit, EvolutionOptions{})
	if err != nil {
		t.Fatalf("low samples Evolution: %v", err)
	}
	if rep.Samples != 1 || rep.InsufficientReason == "" || len(rep.Modules) != 0 || len(rep.Couplings) != 0 {
		t.Fatalf("low samples report mismatch: %+v", rep)
	}
}

func TestEvolution_FactsCouplingAndModes_IF_071(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "alice", "alice@example.com", "init", "-q", "-b", "main")

	writeFile(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"],"evolution":{"windowCommits":50,"minSamples":4,"maxModulesPerCommit":2,"minCoChanges":3,"couplingThreshold":0.50}}`)
	writeFile(t, dir, "docs/architecture/overview.md", strings.Join([]string{
		"# 架构", "- Status: Draft", "",
		"### MOD-01 alpha", "- Status: Active", "- Paths: internal/a/**", "- Public: internal/a/a.go", "- Depends:", "- Interfaces: IF-001, IF-002", "- Covers: FR-001", "- Owner: @team-a", "- Core: false", "- Coverage: 80", "",
		"### MOD-02 beta", "- Status: Active", "- Paths: internal/b/**", "- Public: internal/b/b.go", "- Depends:", "- Interfaces: IF-003", "- Covers: FR-001", "- Owner: @team-b", "- Core: false", "- Coverage: 80", "",
		"### MOD-03 gamma", "- Status: Active", "- Paths: internal/c/**", "- Public: internal/c/c.go", "- Depends: MOD-01", "- Interfaces:", "- Covers: FR-001", "- Owner: @team-a", "- Core: false", "- Coverage: 80", "",
		"### MOD-04 legacy", "- Status: Removed", "- Paths: internal/old/**", "- Public: internal/old/old.go", "- Depends:", "- Interfaces:", "- Covers: FR-001", "- Core: false", "- Coverage: 80", "",
	}, "\n"))
	writeFile(t, dir, "docs/tasks.md", "# Tasks\n- Status: Draft\n\n### T-099 机械重构\n- Status: Done\n- Kind: mechanical\n- Covers: FR-001\n- Design: MOD-01\n- Scope: internal/**\n- Depends:\n")
	writeFile(t, dir, "internal/a/a.go", "package a\nfunc A() {}\n")
	writeFile(t, dir, "internal/a/a_test.go", "package a\n// test excluded\n")
	writeFile(t, dir, "internal/b/b.go", "package b\nfunc B() {}\n")
	writeFile(t, dir, "internal/c/c.go", "package c\nfunc C() {}\n")

	// 提交 1-2：无 Task 尾注，MOD-01 与 MOD-02 共现 2 次（不同作者）
	runGit(t, dir, "alice", "alice@example.com", "add", "-A")
	runGit(t, dir, "alice", "alice@example.com", "commit", "-q", "-m", "feat: c1")
	writeFile(t, dir, "internal/a/a.go", "package a\nfunc A() int { return 1 }\n")
	writeFile(t, dir, "internal/b/b.go", "package b\nfunc B() int { return 1 }\n")
	runGit(t, dir, "bob", "bob@example.com", "add", "-A")
	runGit(t, dir, "bob", "bob@example.com", "commit", "-q", "-m", "feat: c2")

	// 提交 3-4：同一任务 T-001 拆分为两笔提交（分别改 MOD-01 与 MOD-02）
	writeFile(t, dir, "internal/a/a.go", "package a\nfunc A() int { return 2 }\n")
	runGit(t, dir, "alice", "alice@example.com", "add", "-A")
	runGit(t, dir, "alice", "alice@example.com", "commit", "-q", "-m", "feat: t1 part a\n\nTask: T-001")
	writeFile(t, dir, "internal/b/b.go", "package b\nfunc B() int { return 2 }\n")
	runGit(t, dir, "alice", "alice@example.com", "add", "-A")
	runGit(t, dir, "alice", "alice@example.com", "commit", "-q", "-m", "feat: t1 part b\n\nTask: T-001")

	// 提交 5：MOD-01 与 MOD-03（有静态 Depends）共现 1 次，同时作为第 4 个有效样本
	writeFile(t, dir, "internal/a/a.go", "package a\nfunc A() int { return 3 }\n")
	writeFile(t, dir, "internal/c/c.go", "package c\nfunc C() int { return 3 }\n")
	runGit(t, dir, "carol", "carol@example.com", "add", "-A")
	runGit(t, dir, "carol", "carol@example.com", "commit", "-q", "-m", "feat: t2\n\nTask: T-002")

	// 提交 6：机械改动任务 T-099（应被自动排除）
	writeFile(t, dir, "internal/a/a.go", "package a\nfunc A() int { return 4 }\n")
	writeFile(t, dir, "internal/b/b.go", "package b\nfunc B() int { return 4 }\n")
	runGit(t, dir, "bot", "bot@example.com", "add", "-A")
	runGit(t, dir, "bot", "bot@example.com", "commit", "-q", "-m", "chore: mechanical\n\nTask: T-099")

	// 提交 7：同时触达 3 个活跃模块（超过 maxModulesPerCommit=2，应被自动排除）
	writeFile(t, dir, "internal/a/a.go", "package a\nfunc A() int { return 5 }\n")
	writeFile(t, dir, "internal/b/b.go", "package b\nfunc B() int { return 5 }\n")
	writeFile(t, dir, "internal/c/c.go", "package c\nfunc C() int { return 5 }\n")
	runGit(t, dir, "alice", "alice@example.com", "add", "-A")
	runGit(t, dir, "alice", "alice@example.com", "commit", "-q", "-m", "chore: wide sweep\n\nTask: T-003")

	// 写入近 30 天拦截事件（MOD-01 有 2 次有效拦截：deps.01 x2, if.01 x1；40 天前与非阻断不计入）
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	for _, ev := range []Event{
		{At: now.Add(-24 * time.Hour), Trigger: "check", Blocked: true, Rules: []string{"deps.01", "deps.01"}, Files: []string{"internal/a/a.go", "internal/a/a_test.go"}},
		{At: now.Add(-12 * time.Hour), Trigger: "check", Blocked: true, Rules: []string{"deps.01", "if.01"}, Files: []string{"internal/a/a.go"}},
		{At: now.Add(-40 * 24 * time.Hour), Trigger: "check", Blocked: true, Rules: []string{"deps.01"}, Files: []string{"internal/a/a.go"}},
		{At: now.Add(-2 * time.Hour), Trigger: "check", Blocked: false, Rules: []string{"lint.01"}, Files: []string{"internal/b/b.go"}},
	} {
		if err := Append(dir, ev); err != nil {
			t.Fatal(err)
		}
	}

	// 1. 默认 task 模式：c1(3模块? 不! c1 改了 a,b,c -> 3 > 2 被排除!)
	// 等等：c1 首次提交包含 a,b,c 三个模块，超过 maxModulesPerCommit=2，因此 c1 也会被排除！
	// 为使样本达到 4，再补 2 笔 MOD-01 & MOD-02 共现提交（Task: T-004, T-005）
	for _, tid := range []string{"T-004", "T-005"} {
		writeFile(t, dir, "internal/a/a.go", "package a\n// "+tid+"\nfunc A() int { return 6 }\n")
		writeFile(t, dir, "internal/b/b.go", "package b\n// "+tid+"\nfunc B() int { return 6 }\n")
		runGit(t, dir, "alice", "alice@example.com", "add", "-A")
		runGit(t, dir, "alice", "alice@example.com", "commit", "-q", "-m", "feat: "+tid+"\n\nTask: "+tid)
	}

	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	repTask, err := AnalyzeEvolution(s, EvolutionOptions{Now: now})
	if err != nil {
		t.Fatalf("AnalyzeEvolution task: %v", err)
	}
	// 有效样本（task 维度）：c2(a,b) + T-001(a,b 合并) + T-002(a,c) + T-004(a,b) + T-005(a,b) = 5
	if repTask.By != "task" || repTask.InsufficientReason != "" || repTask.Samples != 5 {
		t.Fatalf("task report header mismatch: %+v", repTask)
	}
	if len(repTask.Modules) != 3 {
		t.Fatalf("want 3 active modules (excluding Removed MOD-04), got %+v", repTask.Modules)
	}
	m1 := repTask.Modules[0]
	if m1.Module != "MOD-01" || m1.Commits != 5 || m1.Tasks != 4 || m1.LinesChanged <= 0 || m1.NonTestFiles != 1 || m1.LOC != 3 ||
		m1.Interfaces != 2 || m1.FanIn != 1 || m1.FanOut != 0 || m1.Instability != 0 ||
		m1.Authors != 3 || m1.Blocks30d != 2 || len(m1.Owners) != 1 || m1.Owners[0] != "@team-a" {
		t.Fatalf("MOD-01 facts mismatch: %+v", m1)
	}
	if m1.BlocksByRule["deps.01"] != 2 || m1.BlocksByRule["if.01"] != 1 || len(m1.BlocksByRule) != 2 {
		t.Fatalf("MOD-01 BlocksByRule mismatch: %+v", m1.BlocksByRule)
	}
	if len(repTask.Modules[1].BlocksByRule) != 0 {
		t.Fatalf("MOD-02 should have empty BlocksByRule, got %+v", repTask.Modules[1].BlocksByRule)
	}
	m3 := repTask.Modules[2]
	if m3.Module != "MOD-03" || m3.FanIn != 0 || m3.FanOut != 1 || m3.Instability != 1 {
		t.Fatalf("MOD-03 facts mismatch: %+v", m3)
	}
	// 共现对：(MOD-01, MOD-02) 在 task 模式下共现 4 次，min(5,4)=4，coupling=1.00，implicit=true，crossOwner=true
	if len(repTask.Couplings) != 1 {
		t.Fatalf("want 1 coupling in task mode, got %+v", repTask.Couplings)
	}
	p := repTask.Couplings[0]
	if p.ModuleA != "MOD-01" || p.ModuleB != "MOD-02" || p.CoChanges != 4 || p.Coupling != 1 || !p.Implicit || !p.CrossOwner {
		t.Fatalf("coupling mismatch in task mode: %+v", p)
	}

	// 2. commit 模式下：T-001 的两笔提交拆分计为 2 个样本（总样本 6），(MOD-01, MOD-02) 共现 3 次，min(5,4)=4，coupling=0.75
	repCommit, err := AnalyzeEvolution(s, EvolutionOptions{By: "commit", Now: now})
	if err != nil {
		t.Fatalf("AnalyzeEvolution commit: %v", err)
	}
	if repCommit.By != "commit" || repCommit.Samples != 6 {
		t.Fatalf("commit report header mismatch: %+v", repCommit)
	}
	if len(repCommit.Couplings) != 1 || repCommit.Couplings[0].CoChanges != 3 || repCommit.Couplings[0].Coupling != 0.75 {
		t.Fatalf("commit coupling mismatch: %+v", repCommit.Couplings)
	}

	// 3. 显式 Commits 窗口覆盖 + 静态依赖且同 Owner 的共现对（implicit=false, crossOwner=false）与多对确定性排序
	for _, tid := range []string{"T-006", "T-007"} {
		writeFile(t, dir, "internal/a/a.go", "package a\n// "+tid+"\nfunc A() int { return 7 }\n")
		writeFile(t, dir, "internal/c/c.go", "package c\n// "+tid+"\nfunc C() int { return 7 }\n")
		runGit(t, dir, "alice", "alice@example.com", "add", "-A")
		runGit(t, dir, "alice", "alice@example.com", "commit", "-q", "-m", "feat: "+tid+"\n\nTask: "+tid)
	}
	repAll, err := Evolution(dir, EvolutionOptions{Commits: 30, Now: now})
	if err != nil {
		t.Fatalf("Evolution(Commits=30): %v", err)
	}
	if repAll.WindowCommits != 30 || len(repAll.Couplings) != 2 {
		t.Fatalf("want window=30 and 2 couplings, got %+v", repAll)
	}
	// 两对耦合度均为 1.00，按 CoChanges 降序：(MOD-01,MOD-02)=4 在前，(MOD-01,MOD-03)=3 在后且 implicit=false, crossOwner=false
	if repAll.Couplings[0].ModuleB != "MOD-02" || repAll.Couplings[1].ModuleB != "MOD-03" ||
		repAll.Couplings[1].CoChanges != 3 || repAll.Couplings[1].Implicit || repAll.Couplings[1].CrossOwner {
		t.Fatalf("multi-coupling order/flags mismatch: %+v", repAll.Couplings)
	}
	// 缩小窗口 Commits=2 时样本不足 minSamples=4
	repSmall, err := Evolution(dir, EvolutionOptions{Commits: 2, Now: now})
	if err != nil || repSmall.InsufficientReason == "" || len(repSmall.Modules) != 0 {
		t.Fatalf("small window should report insufficient samples: %+v %v", repSmall, err)
	}
}
