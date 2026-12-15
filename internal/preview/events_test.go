package preview

import (
	"os"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestBuildEventsView_EnabledAndDisabled(t *testing.T) {
	// 1. 不存在 docs/architecture/events.md 时静默关闭
	noEvtDir := t.TempDir()
	writeFiles(t, noEvtDir, map[string]string{
		"docs/PRD.md":                   "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构\n- Status: Draft\n\n### MOD-01 order\n- Status: Active\n- Paths: internal/order/**\n- Public: internal/order/order.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
	})
	ns, err := workspace.Load(noEvtDir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	nv := buildEventsView(ns, approval.Evaluate(ns), nil, nil)
	if nv.Enabled || len(nv.Items) != 0 || len(nv.Edges) != 0 {
		t.Fatalf("无事件文档时应关闭事件视图：%+v", nv)
	}

	// 2. 存在 docs/architecture/events.md 时提取事件、跳过 Removed、忽略 External 边并标注孤儿与 Breaking
	evtDir := t.TempDir()
	writeFiles(t, evtDir, map[string]string{
		"docs/PRD.md": "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 订单\n- Status: Active\n- Release: 1\n- Priority: P0\n\n## 8. 变更日志\n| ID | 日期 | 动作 | 对象 | 说明 |\n|---|---|---|---|---|\n| CHG-001 | 2026-12-15 | 修改 | EVT-01 | Breaking: 新增字段 |\n",
		"docs/architecture/overview.md": "# 架构总览：evt-unit\n- Status: Draft\n\n" +
			"### MOD-01 order\n- Status: Active\n- Paths: internal/order/**\n- Public: internal/order/order.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n" +
			"### MOD-02 notify\n- Status: Active\n- Paths: internal/notify/**\n- Public: internal/notify/notify.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
		"docs/architecture/events.md": "# 领域事件\n- Status: Draft\n\n" +
			"### EVT-01 OrderCreated\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: MOD-02, External\n- Covers: FR-001\n- Channel: order.created\n- Delivery: at-least-once\n- Domain: Order\n\n```go\n// EVT-01\ntype OrderCreated struct {\n\tOrderID string\n}\n```\n\n" +
			"### EVT-02 OrphanEvt\n- Status: Active\n- Publisher: MOD-01\n- Subscribers:\n- Covers: FR-001\n\n```go\n// EVT-02\ntype OrphanEvt struct{}\n```\n\n" +
			"### EVT-03 LegacyEvt\n- Status: Removed\n- Publisher: MOD-01\n- Subscribers: MOD-02\n- Covers: FR-001\n\n" +
			"### EVT-04 SelfRetry\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: MOD-01\n- Covers: FR-001\n\n```go\n// EVT-04\ntype SelfRetry struct{}\n```\n",
		"docs/architecture/flows.md": "# 调用流程\n- Status: Draft\n\n### FLOW-01 异步下单\n- Covers: FR-001\n- Steps: MOD-01 => EVT-01, EVT-01 => MOD-02\n",
	})
	es, err := workspace.Load(evtDir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	ev := buildEventsView(es, approval.Evaluate(es), nil, breakingChanges(es))
	if !ev.Enabled || len(ev.Items) != 3 || len(ev.Edges) != 2 {
		t.Fatalf("事件视图提取不符：%+v", ev)
	}
	if ev.Items[0].ID != "EVT-01" || !ev.Items[0].Breaking || ev.Items[0].Orphan || ev.Items[0].Channel != "order.created" {
		t.Fatalf("EVT-01 属性不符：%+v", ev.Items[0])
	}
	if ev.Items[1].ID != "EVT-02" || !ev.Items[1].Orphan {
		t.Fatalf("EVT-02 孤儿标识不符：%+v", ev.Items[1])
	}
	if ev.Edges[0].Publisher != "MOD-01" || ev.Edges[0].Subscriber != "MOD-02" {
		t.Fatalf("事件通道边不符：%+v", ev.Edges[0])
	}
	if ev.Edges[1].EventID != "EVT-04" || ev.Edges[1].Publisher != "MOD-01" || ev.Edges[1].Subscriber != "MOD-01" {
		t.Fatalf("自环事件通道边不符：%+v", ev.Edges[1])
	}
	if initialC4Level("EVT-01") != "l2" || initialC4Level("docs/architecture/events.md") != "l2" || initialC4Focus("EVT-01") != "EVT-01" {
		t.Fatalf("EVT 目标默认聚焦层级不符")
	}

	res, err := Build(evtDir, Options{Target: "EVT-01"})
	if err != nil {
		t.Fatalf("Build(EVT-01) 失败：%v", err)
	}
	raw, err := os.ReadFile(res.Path)
	if err != nil {
		t.Fatal(err)
	}
	html := string(raw)
	for _, want := range []string{
		`data-c4-level="l2"`, `id="hud-l2-evt"`, `id="btn-evt-overlay"`, `id="l2-evt-edges"`,
		`const EVENTS=`, `"id":"EVT-01"`, `"downstream":["EVT-01","EVT-02","EVT-04","FLOW-01","MOD-01","MOD-02"]`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("事件预览 HTML 缺少 %q", want)
		}
	}
}
