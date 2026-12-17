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
