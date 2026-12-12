package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func initStageRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	lk := &lock.Lock{Version: lock.UnitVersion, Units: approval.Record(s, approval.Units(s), "dev", time.Now().UTC())}
	if err := lk.Write(filepath.Join(dir, lock.File)); err != nil {
		t.Fatal(err)
	}
	gitRun(t, dir, "init")
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "-m", "init")
	return dir
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestStageCommitGate_AC_067_1(t *testing.T) {
	baseFiles := map[string]string{
		"docs/PRD.md":                   "# PRD\n\n- Status: Approved\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构\n\n- Status: Approved\n\n### MOD-01 a\n- Status: Active\n- Paths: a/**\n- Covers: FR-001\n",
		"docs/tasks.md":                 "# 任务列表\n\n### T-001 任务一\n- Status: InProgress\n- Covers: FR-001\n- Design: MOD-01\n- Scope: a/**\n",
		"a/a.go":                        "package a\n",
	}
	dir := initStageRepo(t, baseFiles)

	// 1. PRD 有未提交改动时：写架构、ADR、任务与源码均被拒绝，继续写 PRD 放行。
	os.WriteFile(filepath.Join(dir, "docs/PRD.md"), []byte(baseFiles["docs/PRD.md"]+"\n- updated\n"), 0o644)
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{"docs/PRD.md"}, Content: "x"}); !d.Allow {
		t.Errorf("同阶段写 PRD 应放行：%s", d.Reason)
	}
	for _, p := range []string{"docs/architecture/overview.md", "docs/adr/ADR-001.md", "docs/tasks.md", "a/a.go"} {
		if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{p}, Content: "x"}); d.Allow || d.Rule != "gate.write" {
			t.Errorf("PRD 未提交时写 %s 应被 gate.write 拒绝：%+v", p, d)
		}
	}

	// 提交 PRD 后，写架构与 ADR 放行。
	gitRun(t, dir, "add", "docs/PRD.md")
	gitRun(t, dir, "commit", "-m", "prd")
	s, _ = workspace.Load(dir, workspace.LoadOptions{})
	if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{"docs/architecture/overview.md"}, Content: "x"}); !d.Allow {
		t.Errorf("PRD 提交后写架构应放行：%s", d.Reason)
	}

	// 2. 架构有未提交改动时：同阶段写 ADR 放行，写 tasks.md 与源码被拒绝。
	os.WriteFile(filepath.Join(dir, "docs/architecture/overview.md"), []byte(baseFiles["docs/architecture/overview.md"]+"\n- updated\n"), 0o644)
	s, _ = workspace.Load(dir, workspace.LoadOptions{})
	if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{"docs/adr/ADR-001.md"}, Content: "x"}); !d.Allow {
		t.Errorf("架构阶段写 ADR 应放行：%s", d.Reason)
	}
	for _, p := range []string{"docs/tasks.md", "a/a.go"} {
		if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{p}, Content: "x"}); d.Allow || d.Rule != "gate.write" {
			t.Errorf("架构未提交时写 %s 应被 gate.write 拒绝：%+v", p, d)
		}
	}

	// 3. 仅有 interfaces.txt 变动时不阻断 tasks.md。
	gitRun(t, dir, "checkout", "--", "docs/architecture/overview.md")
	os.WriteFile(filepath.Join(dir, "docs/architecture/interfaces.txt"), []byte("IF-001\nfunc A()\n"), 0o644)
	s, _ = workspace.Load(dir, workspace.LoadOptions{})
	if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{"docs/tasks.md"}, Content: baseFiles["docs/tasks.md"]}); !d.Allow {
		t.Errorf("仅有 interfaces.txt 变动时写 tasks.md 不应被阻断：%s", d.Reason)
	}
}

func TestTaskCommitGate_AC_067_2(t *testing.T) {
	tasksTodo := `# 任务列表

### T-001 任务一
- Status: Todo
- Covers: FR-001
- Design: MOD-01
- Scope: a/**

### T-002 任务二
- Status: Todo
- Covers: FR-001
- Design: MOD-01
- Scope: b/**
`
	dir := initStageRepo(t, map[string]string{
		"docs/PRD.md":                   "# PRD\n\n- Status: Approved\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构\n\n- Status: Approved\n\n### MOD-01 a\n- Status: Active\n- Paths: a/**, b/**\n- Covers: FR-001\n",
		"docs/tasks.md":                 tasksTodo,
		"a/a.go":                        "package a\n",
		"b/b.go":                        "package b\n",
	})

	// 1. 工作区干净时把 T-001 改为 InProgress 放行。
	s, _ := workspace.Load(dir, workspace.LoadOptions{})
	t1InProg := strings.Replace(tasksTodo, "### T-001 任务一\n- Status: Todo", "### T-001 任务一\n- Status: InProgress", 1)
	if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{"docs/tasks.md"}, Content: t1InProg}); !d.Allow {
		t.Fatalf("干净工作区开启 T-001 应放行：%s", d.Reason)
	}

	// 2. 工作区存在 a/a.go（属于 T-001，不属于 T-002）未提交改动时，把 T-002 改为 InProgress 被拒绝。
	os.WriteFile(filepath.Join(dir, "a/a.go"), []byte("package a\n// dirty\n"), 0o644)
	s, _ = workspace.Load(dir, workspace.LoadOptions{})
	t2InProg := strings.Replace(tasksTodo, "### T-002 任务二\n- Status: Todo", "### T-002 任务二\n- Status: InProgress", 1)
	if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{"docs/tasks.md"}, Content: t2InProg}); d.Allow || d.Rule != "gate.write" || !strings.Contains(d.Reason, "a/a.go") {
		t.Errorf("存在范围外未提交源码时开启 T-002 应被拒绝：%+v", d)
	}

	// 3. 工作区仅有 T-001 新标为 Done（未提交）时，即使源码已提交，开启 T-002 也应被拒绝。
	gitRun(t, dir, "add", "a/a.go")
	gitRun(t, dir, "commit", "-m", "a")
	t1DoneT2InProg := strings.Replace(t2InProg, "### T-001 任务一\n- Status: Todo", "### T-001 任务一\n- Status: Done", 1)
	s, _ = workspace.Load(dir, workspace.LoadOptions{})
	if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{"docs/tasks.md"}, Content: t1DoneT2InProg}); d.Allow || d.Rule != "gate.write" || !strings.Contains(d.Reason, "T-001") {
		t.Errorf("存在未提交的新标 Done 任务 T-001 时开启 T-002 应被拒绝：%+v", d)
	}

	// 4. 提交 T-001 的 Done 状态后，开启 T-002 并写入 b/b.go 放行。
	t1Done := strings.Replace(tasksTodo, "### T-001 任务一\n- Status: Todo", "### T-001 任务一\n- Status: Done", 1)
	os.WriteFile(filepath.Join(dir, "docs/tasks.md"), []byte(t1Done), 0o644)
	gitRun(t, dir, "add", "docs/tasks.md")
	gitRun(t, dir, "commit", "-m", "done T-001")
	t1DoneT2InProg2 := strings.Replace(t1Done, "### T-002 任务二\n- Status: Todo", "### T-002 任务二\n- Status: InProgress", 1)
	s, _ = workspace.Load(dir, workspace.LoadOptions{})
	if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{"docs/tasks.md"}, Content: t1DoneT2InProg2}); !d.Allow {
		t.Fatalf("T-001 提交后开启 T-002 应放行：%s", d.Reason)
	}
}

func TestReopenHeadDoneTask_AC_068_3(t *testing.T) {
	tasksDone := "# 任务列表\n\n- Status: Approved\n\n### T-001 已完成任务\n- Status: Done\n- Covers: FR-001\n- Design: MOD-01\n- Scope: a/**\n\n说明。\n"
	dir := initStageRepo(t, map[string]string{
		"docs/PRD.md":   "# PRD\n\n- Status: Approved\n- Current-Release: 1\n",
		"docs/tasks.md": tasksDone,
	})
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	reopenInProg := strings.Replace(tasksDone, "- Status: Done", "- Status: InProgress", 1)
	if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{"docs/tasks.md"}, Content: reopenInProg}); d.Allow || d.Rule != "gate.write" || !strings.Contains(d.Reason, "T-001") {
		t.Fatalf("将 HEAD Done 任务改回 InProgress 应被拒绝：%+v", d)
	}
	reopenTodo := strings.Replace(tasksDone, "- Status: Done", "- Status: Todo", 1)
	if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{"docs/tasks.md"}, Content: reopenTodo}); d.Allow || d.Rule != "gate.write" {
		t.Fatalf("将 HEAD Done 任务改回 Todo 应被拒绝：%+v", d)
	}
	editTextOnly := strings.Replace(tasksDone, "说明。", "补充说明。", 1)
	if d := Decide(s, Request{Kind: Write, Root: dir, Paths: []string{"docs/tasks.md"}, Content: editTextOnly}); !d.Allow {
		t.Fatalf("不改变 Done 状态仅补充说明应放行：%s", d.Reason)
	}
}
