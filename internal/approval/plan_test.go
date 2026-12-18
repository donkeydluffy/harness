package approval

import (
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func snapFromDocs(t *testing.T, files map[string]string, units map[string]lock.UnitApproval) *workspace.Snapshot {
	t.Helper()
	var docs []*model.Doc
	for p, content := range files {
		d, _ := model.ParseMarkdown(p, []byte(content))
		docs = append(docs, d)
	}
	proj, _ := model.Build(docs)
	if units == nil {
		units = map[string]lock.UnitApproval{}
	}
	return &workspace.Snapshot{Root: t.TempDir(), Project: proj, Lock: &lock.Lock{Version: lock.UnitVersion, Units: units}}
}

func TestPlan_IF_085_MultiLayerAndByUnit(t *testing.T) {
	if _, err := Plan(nil, false); err == nil {
		t.Fatal("nil snapshot 应报错")
	}
	files := map[string]string{
		"docs/PRD.md":                   "# PRD: demo\n\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 需求一\n- Status: Active\n- Release: 1\n- Priority: P0\n\n描述一。\n",
		"docs/architecture/overview.md": "# 架构\n\n### MOD-01 核心\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
		"docs/adr/ADR-001-demo.md":      "# ADR-001 决策\n\n- Status: Proposed\n- Relates: FR-001, MOD-01\n",
		"docs/dependencies.md":          "# 依赖白名单\n\n| 包 | 生态 | License | ADR |\n|---|---|---|---|\n| pkg | go | MIT | ADR-001 |\n",
		"docs/tasks.md":                 "# 任务\n\n### T-001 实现\n- Status: Todo\n- Covers: FR-001\n- Design: MOD-01, ADR-001\n- Scope: internal/core/**\n- Depends:\n\n实现。\n",
	}
	s := snapFromDocs(t, files, nil)
	plan, err := Plan(s, false)
	if err != nil || len(plan.Cycle) != 0 || len(plan.Batches) != 5 {
		t.Fatalf("期望 5 批且无环，实际 err=%v cycle=%v batches=%d", err, plan.Cycle, len(plan.Batches))
	}
	want := []string{"docs/PRD.md", "docs/architecture/overview.md", "docs/adr/ADR-001-demo.md", "docs/dependencies.md", "docs/tasks.md"}
	for i, wf := range want {
		if plan.Batches[i].File != wf || len(plan.Batches[i].Digest) != 8 {
			t.Errorf("batch[%d]=%+v, want file %s", i, plan.Batches[i], wf)
		}
	}
	if len(plan.Batches[4].DependsOn) != 3 {
		t.Errorf("任务批次 DependsOn = %v, 期望依赖 3 个上游批次", plan.Batches[4].DependsOn)
	}
	unitPlan, err := Plan(s, true)
	if err != nil || len(unitPlan.Batches) != len(plan.All) {
		t.Fatalf("byUnit 批次数 %d != 总单位数 %d (err=%v)", len(unitPlan.Batches), len(plan.All), err)
	}
}

func TestPlan_IF_085_CrossFileInterleavingSplitsCleanly(t *testing.T) {
	files := map[string]string{
		"docs/PRD.md":                   "# PRD: demo\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 需求一\n- Status: Active\n- Release: 1\n- Priority: P0\n\n描述一。\n",
		"docs/architecture/overview.md": "# 架构\n\n### MOD-02 编排\n- Status: Active\n- Paths: internal/app/**\n- Public: internal/app/app.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n### MOD-04 引擎\n- Status: Active\n- Paths: internal/engine/**\n- Public: internal/engine/engine.go\n- Depends:\n- Exempt-Stability: MOD-02 (ADR-022)\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
		"docs/adr/ADR-022-exempt.md":    "# ADR-022 豁免\n\n- Status: Proposed\n- Relates: MOD-02\n",
	}
	s := snapFromDocs(t, files, nil)
	var prdUnits []Unit
	for _, u := range Units(s) {
		if u.File == "docs/PRD.md" {
			prdUnits = append(prdUnits, u)
		}
	}
	s.Lock.Units = Record(s, prdUnits, "human", time.Now())
	plan, err := Plan(s, false)
	if err != nil || len(plan.Batches) != 3 {
		t.Fatalf("跨文件交错应拆为 3 批，实际 err=%v batches=%d", err, len(plan.Batches))
	}
	if plan.Batches[0].File != "docs/architecture/overview.md" || plan.Batches[1].File != "docs/adr/ADR-022-exempt.md" || plan.Batches[2].Units[0].Unit.ID != "MOD-04" {
		t.Fatalf("批次顺序错误：%v", plan.Batches)
	}
}

func TestPlan_IF_085_CycleAndHistoricalDoneFilter(t *testing.T) {
	cs := snapFromDocs(t, map[string]string{
		"docs/adr/ADR-001-a.md": "# ADR-001 A\n\n- Status: Proposed\n- Relates: ADR-002\n",
		"docs/adr/ADR-002-b.md": "# ADR-002 B\n\n- Status: Proposed\n- Relates: ADR-001\n",
	}, nil)
	cp, err := Plan(cs, false)
	if err != nil || len(cp.Cycle) != 2 || len(cp.Batches) != 0 {
		t.Fatalf("应检出 2 个成环单位，实际 err=%v cycle=%v batches=%d", err, cp.Cycle, len(cp.Batches))
	}

	docs := map[string]string{
		"docs/PRD.md":   "# PRD: demo\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 需求\n- Status: Active\n- Release: 1\n- Priority: P0\n\n旧描述。\n",
		"docs/tasks.md": "# 任务\n\n### T-001 历史\n- Status: Done\n- Covers: FR-001\n- Design:\n- Scope: internal/a/**\n- Depends:\n\n完成。\n",
	}
	ds := snapFromDocs(t, docs, nil)
	ds.Lock.Units = Record(ds, Units(ds), "human", time.Now())
	docs["docs/PRD.md"] = "# PRD: demo\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 需求\n- Status: Active\n- Release: 1\n- Priority: P0\n\n新描述。\n"
	ds2 := snapFromDocs(t, docs, ds.Lock.Units)
	for _, u := range Units(ds2) {
		if u.ID == "FR-001" {
			for k, v := range Record(ds2, []Unit{u}, "human", time.Now()) {
				ds2.Lock.Units[k] = v
			}
		}
	}
	dp, err := Plan(ds2, false)
	if err != nil || len(dp.Batches) != 0 || len(dp.All) != 0 {
		t.Fatalf("历史 Done 任务级联失效不应进入待批队列：err=%v all=%v", err, dp.All)
	}
}

func TestPlan_IF_085_ExemptionADRNoPseudoCycle(t *testing.T) {
	// MOD-04 与 MOD-12 通过 Exempt-Stability 引用 ADR-022，EVT-01 通过 Exempt-Cycle 引用 ADR-022，
	// 同时 ADR-022 的 Relates 回指 MOD-02、MOD-04、MOD-12、EVT-01：
	// 应保留 MOD-04/MOD-12/EVT-01 → ADR-022（AC-068-6）并去除 ADR-022 → 被豁免实体的反向边，
	// 产出无环拓扑排序（MOD-02 → ADR-022 → MOD-04/MOD-12/EVT-01）。
	files := map[string]string{
		"docs/PRD.md": "# PRD: demo\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-036 稳定性\n- Status: Active\n- Release: 1\n- Priority: P0\n\n描述。\n",
		"docs/architecture/overview.md": "# 架构\n\n" +
			"### MOD-02 编排\n- Status: Active\n- Paths: internal/app/**\n- Public: internal/app/app.go\n- Depends:\n- Interfaces:\n- Covers: FR-036\n- Core: false\n- Coverage: 80\n\n" +
			"### MOD-04 引擎\n- Status: Active\n- Paths: internal/engine/**\n- Public: internal/engine/engine.go\n- Depends:\n- Exempt-Stability: MOD-02 (ADR-022)\n- Interfaces:\n- Covers: FR-036\n- Core: false\n- Coverage: 80\n\n" +
			"### MOD-12 适配\n- Status: Active\n- Paths: internal/adapter/**\n- Public: internal/adapter/adapter.go\n- Depends:\n- Exempt-Stability: MOD-02 (ADR-022)\n- Interfaces:\n- Covers: FR-036\n- Core: false\n- Coverage: 80\n",
		"docs/architecture/events.md": "# 事件\n\n### EVT-01 异步环豁免事件\n- Status: Active\n- Publisher: MOD-02\n- Subscribers: MOD-04\n- Covers: FR-036\n- Exempt-Cycle: ADR-022\n\n```go\n// EVT-01\ntype Evt struct{}\n```\n",
		"docs/adr/ADR-022-exempt.md":  "# ADR-022 豁免\n\n- Status: Accepted\n- Relates: FR-036, MOD-02, MOD-04, MOD-12, EVT-01\n",
	}
	s := snapFromDocs(t, files, nil)
	byUnit := map[string]Unit{}
	for _, u := range Units(s) {
		byUnit[u.ID] = u
	}
	// 验证 AC-068-6 授权方向：MOD-04、MOD-12、EVT-01 的上游仍含 ADR-022。
	for _, id := range []string{"MOD-04", "MOD-12", "EVT-01"} {
		found := false
		for _, up := range byUnit[id].Upstream {
			if up == "ADR-022" {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s 的上游应保留 ADR-022，实际 %v", id, byUnit[id].Upstream)
		}
	}
	// 验证 ADR-022 的上游保留 FR-036 与 MOD-02，且去除了被其豁免的 MOD-04、MOD-12、EVT-01。
	adrUps := map[string]bool{}
	for _, up := range byUnit["ADR-022"].Upstream {
		adrUps[up] = true
	}
	if !adrUps["FR-036"] || !adrUps["MOD-02"] {
		t.Fatalf("ADR-022 上游应保留 FR-036 与 MOD-02，实际 %v", byUnit["ADR-022"].Upstream)
	}
	for _, exempted := range []string{"MOD-04", "MOD-12", "EVT-01"} {
		if adrUps[exempted] {
			t.Fatalf("ADR-022 上游不应包含已被其豁免的 %s：%v", exempted, byUnit["ADR-022"].Upstream)
		}
	}

	plan, err := Plan(s, false)
	if err != nil || len(plan.Cycle) != 0 {
		t.Fatalf("豁免型 ADR 双向引用不应成环：err=%v cycle=%v", err, plan.Cycle)
	}
	pos := map[string]int{}
	for i, p := range plan.All {
		pos[p.Unit.ID] = i
	}
	if !(pos["FR-036"] < pos["MOD-02"] && pos["MOD-02"] < pos["ADR-022"] && pos["ADR-022"] < pos["MOD-04"] && pos["ADR-022"] < pos["MOD-12"] && pos["ADR-022"] < pos["EVT-01"]) {
		t.Fatalf("拓扑顺序不符合 FR-036 < MOD-02 < ADR-022 < {MOD-04, MOD-12, EVT-01}：%v", pos)
	}

	// 验证真实非豁免循环（MOD-01 Relates ADR-001 且 ADR-001 Relates MOD-01）仍被检出阻断。
	realCycle := snapFromDocs(t, map[string]string{
		"docs/architecture/overview.md": "# 架构\n\n### MOD-01 环\n- Status: Active\n- Paths: a/**\n- Public: a/a.go\n- Relates: ADR-001\n",
		"docs/adr/ADR-001-cycle.md":     "# ADR-001 环\n\n- Status: Proposed\n- Relates: MOD-01\n",
	}, nil)
	rcp, err := Plan(realCycle, false)
	if err != nil || len(rcp.Cycle) != 2 || len(rcp.Batches) != 0 {
		t.Fatalf("非豁免双向 Relates 应仍检出成环：err=%v cycle=%v batches=%d", err, rcp.Cycle, len(rcp.Batches))
	}
}
