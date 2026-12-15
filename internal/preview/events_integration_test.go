package preview_test

import (
	"os"
	"strings"
	"testing"
)

func TestDomainEventsPreview_AC_072_5_N1(t *testing.T) {
	bin := buildHarnessBin(t)
	dir := writeRepo(t, map[string]string{
		"docs/PRD.md": "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 异步订单\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构总览：evt-demo\n- Status: Draft\n\n" +
			"### MOD-01 order\n- Status: Active\n- Paths: internal/order/**\n- Public: internal/order/order.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Core: true\n- Coverage: 80\n\n" +
			"### MOD-02 notify\n- Status: Active\n- Paths: internal/notify/**\n- Public: internal/notify/notify.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n" +
			"### MOD-03 analytics\n- Status: Active\n- Paths: internal/analytics/**\n- Public: internal/analytics/a.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
		"docs/architecture/modules/MOD-01-order.md": "# MOD-01\n- Status: Draft\n\n### IF-001 CreateOrder\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\nfunc CreateOrder() error\n```\n",
		"docs/architecture/events.md": "# 领域事件\n- Status: Draft\n\n" +
			"### EVT-01 OrderCreated\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: MOD-02, MOD-03\n- Covers: FR-001\n- Channel: order.created\n\n```go\n// EVT-01\ntype OrderCreated struct {\n\tOrderID string\n}\n```\n",
		"docs/architecture/flows.md": "# 调用流程\n- Status: Draft\n\n### FLOW-01 订单发布与扇出\n- Covers: FR-001\n- Steps: MOD-01 -> IF-001, MOD-01 => EVT-01, EVT-01 => MOD-02, EVT-01 => MOD-03\n",
	})

	outPath := strings.TrimSpace(runCLI(t, bin, dir, "preview", "docs/architecture/overview.md"))
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	html := string(raw)
	for _, want := range []string{
		`id="hud-l2-evt"`,
		`data-evt-enabled="true"`,
		`id="btn-evt-overlay"`,
		`aria-pressed="false"`,
		`id="l2-evt-edges"`,
		`id="l2-evt-arr"`,
		`--color-evt:`,
		`--color-evt: #5eead4;`,
		`--color-evt-bg: #042f2e;`,
		`"enabled":true`,
		`"id":"EVT-01"`,
		`"publisher":"MOD-01"`,
		`"subscriber":"MOD-02"`,
		`"subscriber":"MOD-03"`,
		"renderModEventsSection",
		"发布的领域事件",
		"订阅的领域事件",
		`id="seq-async"`,
		`class="seq-async-line"`,
		`MOD-01 =\u003e EVT-01`,
		`EVT-01 =\u003e MOD-02`,
		`MOD-01 =&gt; EVT-01`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("含领域事件的评审页缺少 %q", want)
		}
	}
	if strings.Contains(html, "http://") || strings.Contains(html, "https://") {
		t.Fatal("离线评审页不应含外部网络链接")
	}
}

func TestDomainEventsPreview_AC_072_5_B1(t *testing.T) {
	bin := buildHarnessBin(t)
	dir := writeRepo(t, map[string]string{
		"docs/PRD.md": "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 同步服务\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构总览：sync-only\n- Status: Draft\n\n" +
			"### MOD-01 api\n- Status: Active\n- Paths: internal/api/**\n- Public: internal/api/api.go\n- Depends: MOD-02\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n" +
			"### MOD-02 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
	})

	outPath := strings.TrimSpace(runCLI(t, bin, dir, "preview", "docs/architecture/overview.md"))
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	html := string(raw)
	for _, want := range []string{
		`"enabled":false`,
		`id="l2-svg-root"`,
		`data-node-id="MOD-01"`,
		`data-node-id="MOD-02"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("无领域事件评审页缺少正常架构元素 %q", want)
		}
	}
	for _, forbid := range []string{
		`id="hud-l2-evt"`,
		`id="btn-evt-overlay"`,
		`id="l2-evt-edges"`,
		`class="evt-summary"`,
	} {
		if strings.Contains(html, forbid) {
			t.Errorf("无 docs/architecture/events.md 的项目不应展示多余的事件控件 %q", forbid)
		}
	}
}
