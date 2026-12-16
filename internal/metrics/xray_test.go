package metrics

import (
	"strings"
	"testing"
)

func TestXRay_IF_078(t *testing.T) {
	// 1. 非法参数与不存在/已移除模块报错
	nonGit := t.TempDir()
	writeFile(t, nonGit, "docs/architecture/overview.md", strings.Join([]string{
		"# 架构", "- Status: Draft", "",
		"### MOD-01 alpha", "- Status: Active", "- Paths: internal/a/**", "- Public: internal/a/a.go", "- Depends:", "- Interfaces:", "- Covers: FR-001", "- Core: false", "- Coverage: 80", "",
		"### MOD-09 removed", "- Status: Removed", "- Paths: internal/old/**", "- Public: internal/old/old.go", "- Depends:", "- Interfaces:", "- Covers: FR-001", "- Core: false", "- Coverage: 80", "",
	}, "\n"))
	if _, err := XRay(nonGit, "", EvolutionOptions{}); err == nil {
		t.Fatal("empty moduleID should fail")
	}
	if _, err := XRay(nonGit, "MOD-01", EvolutionOptions{By: "invalid"}); err == nil {
		t.Fatal("invalid By should fail")
	}
	if _, err := XRay(nonGit, "MOD-99", EvolutionOptions{}); err == nil {
		t.Fatal("unknown module should fail")
	}
	if _, err := XRay(nonGit, "MOD-09", EvolutionOptions{}); err == nil {
		t.Fatal("removed module should fail")
	}

	// 2. 非 git 目录返回 InsufficientReason 与空列表
	rep, err := XRay(nonGit, "MOD-01", EvolutionOptions{})
	if err != nil {
		t.Fatalf("non-git XRay: %v", err)
	}
	if rep.Module != "MOD-01" || rep.InsufficientReason == "" || len(rep.Files) != 0 || len(rep.Couplings) != 0 {
		t.Fatalf("non-git XRay mismatch: %+v", rep)
	}

	// 3. 含提交历史、机械重构过滤、超广提交过滤、task/commit 模式与文件共现簇
	dir := t.TempDir()
	runGit(t, dir, "alice", "alice@example.com", "init", "-q", "-b", "main")
	writeFile(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"],"evolution":{"windowCommits":50,"minSamples":3,"maxModulesPerCommit":1,"minCoChanges":3,"couplingThreshold":0.50}}`)
	writeFile(t, dir, "docs/architecture/overview.md", strings.Join([]string{
		"# 架构", "- Status: Draft", "",
		"### MOD-01 alpha", "- Status: Active", "- Paths: internal/a/**", "- Public: internal/a/a.go", "- Depends:", "- Interfaces:", "- Covers: FR-001", "- Core: false", "- Coverage: 80", "",
		"### MOD-02 beta", "- Status: Active", "- Paths: internal/b/**", "- Public: internal/b/b.go", "- Depends:", "- Interfaces:", "- Covers: FR-001", "- Core: false", "- Coverage: 80", "",
	}, "\n"))
	writeFile(t, dir, "docs/tasks.md", "# Tasks\n- Status: Draft\n\n### T-099 mech\n- Status: Done\n- Kind: mechanical\n- Covers: FR-001\n- Design: MOD-01\n- Scope: internal/**\n- Depends:\n")

	// 无提交前返回 InsufficientReason
	emptyRep, err := XRay(dir, "MOD-01", EvolutionOptions{})
	if err != nil || emptyRep.InsufficientReason == "" || len(emptyRep.Files) != 0 {
		t.Fatalf("no-commit XRay mismatch: %+v %v", emptyRep, err)
	}

	// 初始提交触达 2 模块（> maxModulesPerCommit=1），被自动排除
	writeFile(t, dir, "internal/a/a.go", "package a\nfunc A() {}\n")
	writeFile(t, dir, "internal/a/b.go", "package a\nfunc B() {}\n")
	writeFile(t, dir, "internal/a/c.go", "package a\nfunc C() {}\n")
	writeFile(t, dir, "internal/b/x.go", "package b\nfunc X() {}\n")
	runGit(t, dir, "alice", "alice@example.com", "add", "-A")
	runGit(t, dir, "alice", "alice@example.com", "commit", "-q", "-m", "init")

	// 样本不足（0 < 3）
	lowRep, err := XRay(dir, "MOD-01", EvolutionOptions{})
	if err != nil || lowRep.InsufficientReason == "" || lowRep.Samples != 0 {
		t.Fatalf("low-sample XRay mismatch: %+v %v", lowRep, err)
	}

	// T-001 拆分 2 笔提交（分别改 a.go 与 b.go，task 模式合并为一次共现）
	writeFile(t, dir, "internal/a/a.go", "package a\n// t1\nfunc A() int { return 1 }\n")
	runGit(t, dir, "alice", "alice@example.com", "add", "-A")
	runGit(t, dir, "alice", "alice@example.com", "commit", "-q", "-m", "feat: t1a\n\nTask: T-001")
	writeFile(t, dir, "internal/a/b.go", "package a\n// t1\nfunc B() int { return 1 }\n")
	runGit(t, dir, "bob", "bob@example.com", "add", "-A")
	runGit(t, dir, "bob", "bob@example.com", "commit", "-q", "-m", "feat: t1b\n\nTask: T-001")

	// T-002 与 T-003 同时改 a.go 和 b.go
	for i, tid := range []string{"T-002", "T-003"} {
		writeFile(t, dir, "internal/a/a.go", "package a\n// "+tid+"\nfunc A() int { return 2 }\n")
		writeFile(t, dir, "internal/a/b.go", "package a\n// "+tid+"\nfunc B() int { return 2 }\n")
		author := "alice"
		if i == 1 {
			author = "carol"
		}
		runGit(t, dir, author, author+"@example.com", "add", "-A")
		runGit(t, dir, author, author+"@example.com", "commit", "-q", "-m", "feat: "+tid+"\n\nTask: "+tid)
	}

	// T-004 只改 c.go
	writeFile(t, dir, "internal/a/c.go", "package a\n// t4\nfunc C() int { return 4 }\n")
	runGit(t, dir, "alice", "alice@example.com", "add", "-A")
	runGit(t, dir, "alice", "alice@example.com", "commit", "-q", "-m", "feat: t4\n\nTask: T-004")

	// T-099 机械重构（排除）
	writeFile(t, dir, "internal/a/a.go", "package a\n// mech\nfunc A() int { return 9 }\n")
	writeFile(t, dir, "internal/a/c.go", "package a\n// mech\nfunc C() int { return 9 }\n")
	runGit(t, dir, "bot", "bot@example.com", "add", "-A")
	runGit(t, dir, "bot", "bot@example.com", "commit", "-q", "-m", "chore: mech\n\nTask: T-099")

	// 默认 task 模式：4 个有效样本；a.go(3次, 2作者)、b.go(3次, 3作者)、c.go(1次, 1作者)；共现 (a.go, b.go) = 3, coupling = 1.0
	repTask, err := XRay(dir, "MOD-01", EvolutionOptions{})
	if err != nil {
		t.Fatalf("XRay task: %v", err)
	}
	if repTask.InsufficientReason != "" || repTask.Samples != 4 || len(repTask.Files) != 3 {
		t.Fatalf("XRay task header mismatch: %+v", repTask)
	}
	if repTask.Files[0].Commits != 3 || repTask.Files[1].Commits != 3 || repTask.Files[2].File != "internal/a/c.go" {
		t.Fatalf("XRay task files order mismatch: %+v", repTask.Files)
	}
	if len(repTask.Couplings) != 1 || repTask.Couplings[0].FileA != "internal/a/a.go" || repTask.Couplings[0].FileB != "internal/a/b.go" || repTask.Couplings[0].CoChanges != 3 || repTask.Couplings[0].Coupling != 1 {
		t.Fatalf("XRay task couplings mismatch: %+v", repTask.Couplings)
	}

	// commit 模式：5 个有效样本，T-001 拆为两笔，(a.go, b.go) 共现降为 2 (< minCoChanges=3) -> 0 对共现
	repCommit, err := XRay(dir, "MOD-01", EvolutionOptions{By: "commit"})
	if err != nil {
		t.Fatalf("XRay commit: %v", err)
	}
	if repCommit.By != "commit" || repCommit.Samples != 5 || len(repCommit.Couplings) != 0 {
		t.Fatalf("XRay commit mismatch: %+v", repCommit)
	}
}
