package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/rules/engine"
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

type stubStopRule struct{ id string }

func (r stubStopRule) ID() string       { return r.id }
func (r stubStopRule) Covers() []string { return nil }
func (r stubStopRule) Fix() string      { return "fix " + r.id }
func (r stubStopRule) Check(*workspace.Snapshot) []engine.Violation {
	stubStopMu.RLock()
	fail := stubStopFail[r.id]
	stubStopMu.RUnlock()
	if fail {
		return []engine.Violation{{File: "docs/PRD.md", Line: 1, Msg: "fail " + r.id}}
	}
	return nil
}

var (
	stubStopOnce sync.Once
	stubStopMu   sync.RWMutex
	stubStopFail = map[string]bool{}
)

func setStubStopFail(m map[string]bool) {
	stubStopMu.Lock()
	stubStopFail = m
	stubStopMu.Unlock()
}

func setStubStopRule(id string, fail bool) {
	stubStopMu.Lock()
	if fail {
		stubStopFail[id] = true
	} else {
		delete(stubStopFail, id)
	}
	stubStopMu.Unlock()
}

func ensureStopStubRules() {
	stubStopOnce.Do(func() {
		for _, id := range []string{
			"prd.01", "qual.01", "term.01",
			"arch.01", "arch.05", "evt.01", "evt.04", "evt.05", "trace.01", "adr.01",
			"debt.01", "task.02",
			"approve.01",
			"deps.03", "task.08", "lint.01",
		} {
			if _, ok := engine.Lookup(id); !ok {
				engine.Register(stubStopRule{id: id})
			}
		}
	})
}

func TestStopStageAware_AC_067_1(t *testing.T) {
	ensureStopStubRules()
	t.Cleanup(func() { setStubStopFail(map[string]bool{}) })

	baseFiles := map[string]string{
		"docs/PRD.md":                   "# PRD\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构\n\n- Status: Approved\n\n### MOD-01 a\n- Status: Active\n- Paths: a/**\n- Covers: FR-001\n",
		"docs/tasks.md":                 "# 任务列表\n\n### T-000 历史任务\n- Status: Done\n- Covers: FR-001\n- Design: MOD-01\n- Scope: a/**\n\n### T-001 任务一\n- Status: Todo\n- Covers: FR-001\n- Design: MOD-01\n- Scope: a/**\n",
		"docs/progress.md":              "# 进度\n\n### 2026-12-15 T-000\n- 结论：Done。\n- 遗留：无。\n",
		"a/a.go":                        "package a\n",
	}
	dir := initStageRepo(t, baseFiles)

	setDownstreamFail := func() {
		setStubStopFail(map[string]bool{"deps.03": true, "task.08": true, "lint.01": true, "arch.05": true, "evt.04": true, "evt.05": true})
	}
	checkNoUnfinished := func() {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, "docs/progress.md"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "## 未完成") {
			t.Fatalf("纯产物阶段不应向 docs/progress.md 写入未完成段：\n%s", b)
		}
	}

	// 1. Stage 1（含 Done 任务但无 InProgress、仅改 PRD/docs/prd/*.md + .harness）：跳过下游与 arch.01/arch.05/evt.04/05。
	setDownstreamFail()
	setStubStopRule("arch.01", true)
	os.WriteFile(filepath.Join(dir, "docs/PRD.md"), []byte(baseFiles["docs/PRD.md"]+"\n<!-- s1 -->\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "docs/prd"), 0o755)
	os.WriteFile(filepath.Join(dir, "docs/prd/01-domain.md"), []byte("# 域需求\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, ".harness/preview"), 0o755)
	os.WriteFile(filepath.Join(dir, ".harness/preview/all.html"), []byte("<html></html>"), 0o644)
	s := load(t, dir)
	if _, label := stopSelector(s); label != "需求阶段检查" {
		t.Fatalf("Stage 1 标签应为需求阶段检查，实际 %q", label)
	}
	if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-stage1"}); !d.Allow {
		t.Fatalf("Stage 1 仅改 PRD 时不应因下游规则阻塞：%+v", d)
	}
	checkNoUnfinished()

	// Stage 1 触发 prd.01 / qual.01 时正常阻止，修复通过后计数清零且不改写 progress.md。
	setStubStopRule("prd.01", true)
	if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-stage1"}); d.Allow || d.Rule != "gate.stop" || !strings.Contains(d.Reason, "需求阶段检查") || !strings.Contains(d.Reason, "[prd.01]") {
		t.Fatalf("Stage 1 触发 prd.01 应阻塞：%+v", d)
	}
	setStubStopRule("prd.01", false)
	setStubStopRule("qual.01", true)
	if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-stage1"}); d.Allow || !strings.Contains(d.Reason, "[qual.01]") {
		t.Fatalf("Stage 1 触发 qual.01 应阻塞：%+v", d)
	}
	setStubStopRule("qual.01", false)
	if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-stage1"}); !d.Allow {
		t.Fatalf("Stage 1 修复违规后应放行并清零计数：%+v", d)
	}
	st, _ := loadSession(dir, "s-stage1")
	if st.Blocks != 0 {
		t.Fatalf("Stage 1 通过后连续阻止计数应清零，实际 %d", st.Blocks)
	}
	checkNoUnfinished()

	// 2. Stage 2（修改架构、嵌套模块文档并新增未跟踪 ADR/events.md）：跳过 deps.03/task.08/lint.01/arch.05/evt.04/evt.05。
	setDownstreamFail()
	os.WriteFile(filepath.Join(dir, "docs/architecture/overview.md"), []byte(baseFiles["docs/architecture/overview.md"]+"\n<!-- s2 -->\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "docs/architecture/modules"), 0o755)
	os.WriteFile(filepath.Join(dir, "docs/architecture/modules/MOD-01.md"), []byte("# MOD-01\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "docs/adr"), 0o755)
	os.WriteFile(filepath.Join(dir, "docs/adr/ADR-001.md"), []byte("# ADR-001 决策\n\n- Status: Proposed\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "docs/architecture/events.md"), []byte("# 事件\n"), 0o644)
	s = load(t, dir)
	if _, label := stopSelector(s); label != "架构设计阶段检查" {
		t.Fatalf("Stage 2 标签应为架构设计阶段检查，实际 %q", label)
	}
	if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-stage2"}); !d.Allow {
		t.Fatalf("Stage 2 纯架构/ADR 改动不应因下游或源码规则阻塞：%+v", d)
	}
	checkNoUnfinished()

	// Stage 2 触发 arch.01 / evt.01 / adr.01 时正常阻止。
	for _, rid := range []string{"arch.01", "evt.01", "adr.01"} {
		setDownstreamFail()
		setStubStopRule(rid, true)
		if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-stage2-" + rid}); d.Allow || !strings.Contains(d.Reason, "架构设计阶段检查") || !strings.Contains(d.Reason, "["+rid+"]") {
			t.Fatalf("Stage 2 触发 %s 应阻塞：%+v", rid, d)
		}
	}

	// 3. 锁文件阶段（仅改 harness.lock）：仅跑 approve.*，跳过 prd.01 与 deps.03。
	gitRun(t, dir, "checkout", "--", "docs/PRD.md", "docs/architecture/overview.md")
	os.RemoveAll(filepath.Join(dir, "docs/prd"))
	os.RemoveAll(filepath.Join(dir, "docs/architecture/modules"))
	os.Remove(filepath.Join(dir, "docs/adr/ADR-001.md"))
	os.Remove(filepath.Join(dir, "docs/architecture/events.md"))
	os.WriteFile(filepath.Join(dir, "harness.lock"), []byte("{\"version\":2,\"units\":{}}\n"), 0o644)
	setDownstreamFail()
	setStubStopRule("prd.01", true)
	s = load(t, dir)
	if _, label := stopSelector(s); label != "锁文件阶段检查" {
		t.Fatalf("锁文件阶段标签不符：%q", label)
	}
	if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-lock"}); !d.Allow {
		t.Fatalf("仅改 harness.lock 不应因 prd/deps 阻塞：%+v", d)
	}
	setStubStopRule("approve.01", true)
	if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-lock"}); d.Allow || !strings.Contains(d.Reason, "锁文件阶段检查") || !strings.Contains(d.Reason, "[approve.01]") {
		t.Fatalf("锁文件阶段触发 approve.01 应阻塞：%+v", d)
	}

	// 3b. Stage 3（仅改 docs/tasks.md、docs/debt.md 与 harness.lock，且相对 HEAD 无新标 Done 任务）：
	// 裁剪为任务规划阶段检查，跳过 task.08 / deps.03 / lint.01，但仍执行 task.02 与 debt.01。
	gitRun(t, dir, "checkout", "--", "harness.lock")
	setDownstreamFail()
	os.WriteFile(filepath.Join(dir, "docs/tasks.md"), []byte(baseFiles["docs/tasks.md"]+"\n<!-- s3 -->\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "docs/debt.md"), []byte("# 技术债\n"), 0o644)
	s = load(t, dir)
	if _, label := stopSelector(s); label != "任务规划阶段检查" {
		t.Fatalf("Stage 3 标签应为任务规划阶段检查，实际 %q", label)
	}
	if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-stage3"}); !d.Allow {
		t.Fatalf("Stage 3 纯任务规划改动不应因 task.08/deps.03 阻塞：%+v", d)
	}
	checkNoUnfinished()
	for _, rid := range []string{"task.02", "debt.01"} {
		setDownstreamFail()
		setStubStopRule(rid, true)
		if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-stage3-" + rid}); d.Allow || !strings.Contains(d.Reason, "任务规划阶段检查") || !strings.Contains(d.Reason, "["+rid+"]") {
			t.Fatalf("Stage 3 触发 %s 应阻塞：%+v", rid, d)
		}
	}
	os.Remove(filepath.Join(dir, "docs/debt.md"))

	// 4. 回退全量检查场景：干净工作区、嵌套过深 PRD、interfaces.txt、新标 Done 任务（工作区与仅暂存区）、源码改动、已批 PRD+InProgress、非 git 仓库、无 HEAD 仓库。
	gitRun(t, dir, "checkout", "--", "docs/tasks.md")
	setDownstreamFail()
	assertFullCheck := func(name string, snap *workspace.Snapshot) {
		t.Helper()
		if _, label := stopSelector(snap); label != "全量检查" {
			t.Fatalf("%s 应回退全量检查，实际 %q", name, label)
		}
		if d := Decide(snap, Request{Kind: Stop, Root: snap.Root, SessionID: "s-full-" + name}); d.Allow || !strings.Contains(d.Reason, "全量检查") || !strings.Contains(d.Reason, "[deps.03]") {
			t.Fatalf("%s 应按全量检查阻断 deps.03：%+v", name, d)
		}
	}
	assertFullCheck("clean", load(t, dir))

	os.MkdirAll(filepath.Join(dir, "docs/prd/sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "docs/prd/sub/deep.md"), []byte("# deep\n"), 0o644)
	assertFullCheck("deep-prd", load(t, dir))
	os.RemoveAll(filepath.Join(dir, "docs/prd"))

	os.WriteFile(filepath.Join(dir, "docs/architecture/interfaces.txt"), []byte("IF-001\nfunc A()\n"), 0o644)
	assertFullCheck("interfaces-txt", load(t, dir))
	os.Remove(filepath.Join(dir, "docs/architecture/interfaces.txt"))

	// 相对 HEAD 新标 Done（工作区以及仅暂存区）均必须回退全量检查。
	doneT1 := strings.Replace(baseFiles["docs/tasks.md"], "### T-001 任务一\n- Status: Todo", "### T-001 任务一\n- Status: Done", 1)
	os.WriteFile(filepath.Join(dir, "docs/tasks.md"), []byte(doneT1), 0o644)
	assertFullCheck("tasks-newly-done", load(t, dir))
	gitRun(t, dir, "add", "docs/tasks.md")
	os.WriteFile(filepath.Join(dir, "docs/tasks.md"), []byte(baseFiles["docs/tasks.md"]+"\n<!-- reverted -->\n"), 0o644)
	assertFullCheck("tasks-staged-newly-done", load(t, dir))
	gitRun(t, dir, "reset", "HEAD", "docs/tasks.md")
	gitRun(t, dir, "checkout", "--", "docs/tasks.md")

	os.WriteFile(filepath.Join(dir, "a/a.go"), []byte("package a\n// x\n"), 0o644)
	assertFullCheck("source-dirty", load(t, dir))
	gitRun(t, dir, "checkout", "--", "a/a.go")

	// 5. 存在 InProgress 任务时：
	// (a) 无上游改动，或仅改空白/变更日志（不产生待批/失效单位）时，回退全量检查；
	// (b) 若工作区有未提交且尚有待批/失效单位的 Stage 1 PRD 改动，优先按需求阶段检查放行（不写 progress.md 未完成段）；
	// (c) 若同时存在相对 HEAD 新标 Done 任务，必须回退全量检查；
	// (d) 若同时有待批/失效的 Stage 2 架构改动，优先按架构设计阶段检查；
	// (e) v1 锁文件或空 units 锁文件下不得绕过全量检查；
	// (f) 上游文档批准完成后，即使尚未提交，也回退全量检查。
	inProgTasks := strings.Replace(baseFiles["docs/tasks.md"], "- Status: Todo", "- Status: InProgress", 1)
	os.WriteFile(filepath.Join(dir, "docs/tasks.md"), []byte(inProgTasks), 0o644)
	gitRun(t, dir, "add", "docs/tasks.md")
	gitRun(t, dir, "commit", "-m", "start task")
	assertFullCheck("with-inprogress-no-upstream", load(t, dir))

	// 仅改 PRD 变更日志（不改变任何单位哈希，无待批/失效单位）应回退全量检查。
	os.WriteFile(filepath.Join(dir, "docs/PRD.md"), []byte(baseFiles["docs/PRD.md"]+"\n## 变更日志\n\n| 编号 | 说明 |\n|---|---|\n| CHG-001 | 备注 |\n"), 0o644)
	assertFullCheck("with-inprogress-changelog-only", load(t, dir))

	pendingPRD := baseFiles["docs/PRD.md"] + "\n### FR-002 临时变更\n- Status: Active\n- Release: 1\n- Priority: P1\n"
	os.WriteFile(filepath.Join(dir, "docs/PRD.md"), []byte(pendingPRD), 0o644)
	s = load(t, dir)
	if _, label := stopSelector(s); label != "需求阶段检查" {
		t.Fatalf("InProgress 期间存在待批 PRD 时应为需求阶段检查，实际 %q", label)
	}
	if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-inprog-prd"}); !d.Allow {
		t.Fatalf("InProgress 期间等待人工审批 PRD 不应被下游阻断：%+v", d)
	}
	checkNoUnfinished()

	// 若同时存在相对 HEAD 新标 Done 的任务，即使有待批 PRD 也必须回退全量检查。
	os.WriteFile(filepath.Join(dir, "docs/tasks.md"), []byte(inProgTasks+"\n### T-002 新完成\n- Status: Done\n- Covers: FR-001\n- Design: MOD-01\n- Scope: a/**\n"), 0o644)
	assertFullCheck("with-inprogress-and-newly-done", load(t, dir))
	gitRun(t, dir, "checkout", "--", "docs/tasks.md")

	// v1 锁文件或空 units 的 v2 锁文件不得借 pendingUpstreamStopSelector 绕过全量检查。
	origLock, err := os.ReadFile(filepath.Join(dir, lock.File))
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, lock.File), []byte(`{"version":1}`+"\n"), 0o644)
	assertFullCheck("with-inprogress-v1-lock", load(t, dir))
	os.WriteFile(filepath.Join(dir, lock.File), []byte(`{"version":2,"units":{}}`+"\n"), 0o644)
	assertFullCheck("with-inprogress-empty-units-lock", load(t, dir))
	os.WriteFile(filepath.Join(dir, lock.File), origLock, 0o644)

	pendingArch := baseFiles["docs/architecture/overview.md"] + "\n### MOD-02 b\n- Status: Active\n- Paths: b/**\n- Covers: FR-002\n"
	os.WriteFile(filepath.Join(dir, "docs/architecture/overview.md"), []byte(pendingArch), 0o644)
	s = load(t, dir)
	if _, label := stopSelector(s); label != "架构设计阶段检查" {
		t.Fatalf("InProgress 期间存在待批架构改动时应为架构设计阶段检查，实际 %q", label)
	}
	if d := Decide(s, Request{Kind: Stop, Root: dir, SessionID: "s-inprog-arch"}); !d.Allow {
		t.Fatalf("InProgress 期间等待人工审批架构改动不应被下游阻断：%+v", d)
	}
	checkNoUnfinished()

	// 批准待批的 PRD 与架构后（无待批上游单位），InProgress 立即回退全量检查。
	lk := &lock.Lock{Version: lock.UnitVersion, Units: approval.Record(s, approval.Units(s), "dev", time.Now().UTC())}
	if err := lk.Write(filepath.Join(dir, lock.File)); err != nil {
		t.Fatal(err)
	}
	assertFullCheck("with-inprogress-approved-upstream", load(t, dir))

	// 非 git 仓库回退全量检查。
	noGitDir := project(t, baseFiles)
	assertFullCheck("non-git", load(t, noGitDir))

	// 尚无 HEAD 提交的 git 仓库回退全量检查。
	noHeadDir := project(t, baseFiles)
	gitRun(t, noHeadDir, "init")
	assertFullCheck("no-head", load(t, noHeadDir))
}
