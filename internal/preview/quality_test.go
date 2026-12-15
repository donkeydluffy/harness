package preview

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type stubRule struct {
	id string
	fn func(*workspace.Snapshot) []engine.Violation
}

func (r stubRule) ID() string                                     { return r.id }
func (r stubRule) Covers() []string                               { return nil }
func (r stubRule) Fix() string                                    { return "fix " + r.id }
func (r stubRule) Check(s *workspace.Snapshot) []engine.Violation { return r.fn(s) }

var regQualTestOnce sync.Once

func registerQualTestRules() {
	regQualTestOnce.Do(func() {
		engine.Register(stubRule{id: "qtest.01", fn: func(*workspace.Snapshot) []engine.Violation { return nil }})
		engine.Register(stubRule{id: "qtest.02", fn: func(*workspace.Snapshot) []engine.Violation {
			return []engine.Violation{{File: "docs/PRD.md", Line: 1, Msg: "warn msg", Warn: true}}
		}})
		engine.Register(stubRule{id: "qtest.03", fn: func(*workspace.Snapshot) []engine.Violation {
			return []engine.Violation{{File: "docs/PRD.md", Line: 1, Msg: "fail msg"}}
		}})
		engine.Register(stubRule{id: "qtest.04", fn: func(*workspace.Snapshot) []engine.Violation { panic("boom") }})
	})
}

func TestBuild_QualityScenarioTree(t *testing.T) {
	registerQualTestRules()
	dir := t.TempDir()
	marker := filepath.Join(dir, "cmd_ran")
	writeFiles(t, dir, map[string]string{
		"harness.json": `{"quality":{"attributes":["Compliance"]},"rules":[` +
			`{"id":"acme.01","kind":"required","entity":"FR","field":"Priority","samples":"rules/a1"},` +
			`{"id":"acme.02","kind":"command","command":"touch ` + filepath.ToSlash(marker) + `","samples":"rules/a2"},` +
			`{"id":"acme.03","kind":"badkind","samples":"rules/a3"},` +
			`{"id":"acme.04","kind":"required","entity":"FR","field":"Owner","samples":"rules/a4"}]}`,
		"docs/PRD.md": "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n\n" +
			"### NFR-001 性能达标\n- Status: Active\n- Release: 1\n- Type: Quantitative\n- Priority: P0\n- Attribute: Performance\n- Stimulus: 并发\n- Environment: 生产\n- Response: <100ms\n- Fitness: qtest.01, acme.01\n\n" +
			"### NFR-002 告警与命令\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Attribute: Compliance\n- Fitness: qtest.02, acme.02\n\n" +
			"### NFR-003 失败与错误\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Attribute: Reliability\n- Fitness: qtest, acme.03, acme.04, nosuch.99\n\n" +
			"### NFR-004 人工豁免\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P2\n- Attribute: Security\n- Fitness: manual (人工渗透)\n\n" +
			"### NFR-005 未绑定\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P2\n\n" +
			"### NFR-006 被取代\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P2\n\n" +
			"### NFR-007 取代者\n- Status: Active\n- Release: 1\n- Type: Scenario\n- Priority: P1\n- Replaces: NFR-006\n- Adds: x\n- Allowed-Paths: a\n- Closed-Modules: b\n\n" +
			"### NFR-008 未来版本\n- Status: Active\n- Release: 2\n- Type: Constraint\n- Priority: P2\n",
		"docs/architecture/overview.md": "# 架构总览\n- Status: Draft\n",
	})
	res, err := Build(dir, Options{Target: "NFR-001"})
	if err != nil {
		t.Fatalf("Build 失败：%v", err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("离线预览不应执行 command 自定义规则")
	}
	raw, err := os.ReadFile(res.Path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, want := range []string{
		`data-active-tab="quality"`, `data-tab="quality"`, "--color-info:",
		`data-attribute="Performance"`, `data-attribute="Compliance"`, `data-attribute="Modifiability"`, `data-attribute="Uncategorized"`,
		`data-qual-id="NFR-001" data-qual-status="pass"`,
		`data-qual-id="NFR-002" data-qual-status="warn"`,
		`data-qual-id="NFR-003" data-qual-status="fail"`,
		`data-qual-id="NFR-004" data-qual-status="manual"`,
		`data-qual-id="NFR-005" data-qual-status="unbound"`,
		"外部命令规则未在离线质量树中执行", "[acme.04]",
		"qtest.01", "acme.01", "manual (人工渗透)", "未绑定自动适应度函数", "boom",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("质量场景树 HTML 缺少 %q", want)
		}
	}
	if strings.Contains(s, `data-qual-id="NFR-006"`) || strings.Contains(s, `data-qual-id="NFR-008"`) {
		t.Error("已取代或未来版本 NFR 不应出现在质量场景树")
	}
	if strings.Contains(s, "http://") || strings.Contains(s, "https://") {
		t.Error("离线评审页不应含外部链接")
	}

	// 空 NFR 仓库应渲染空态占位。
	emptyDir := t.TempDir()
	writeFiles(t, emptyDir, map[string]string{
		"docs/PRD.md":                   "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构总览\n- Status: Draft\n",
	})
	emptyRes, err := Build(emptyDir, Options{})
	if err != nil {
		t.Fatalf("空 NFR Build 失败：%v", err)
	}
	emptyRaw, _ := os.ReadFile(emptyRes.Path)
	if !strings.Contains(string(emptyRaw), "当前范围暂无纳入评审的 Active 非功能需求（NFR）") {
		t.Error("无 NFR 时应渲染质量场景树空态占位")
	}
}
