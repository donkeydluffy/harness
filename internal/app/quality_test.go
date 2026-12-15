package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestQualityTree_IF_069(t *testing.T) {
	if _, err := QualityTree(t.TempDir(), "xml"); err == nil || !strings.Contains(err.Error(), "md, json") {
		t.Fatalf("非法格式应返回支持列表：%v", err)
	}
	if b, err := QualityTree(tree(t, map[string]string{"docs/PRD.md": "# PRD\n- Current-Release: 1\n"}), "md"); err != nil || !strings.Contains(string(b), "无纳入范围") {
		t.Fatalf("空 NFR 的 md 输出异常：%v %s", err, b)
	}
	dir := tree(t, map[string]string{
		"harness.json": `{"languages":["go"],"sourcePaths":["internal/**"],"quality":{"attributes":["Compliance"]},"rules":[{"id":"acme.01","kind":"required","entity":"FR","field":"Owner","samples":"rules/acme.01"},{"id":"acme.02","kind":"command","command":"touch should_not_exist","samples":"rules/acme.02"}]}`,
		"docs/PRD.md": "# PRD\n- Current-Release: 1\n\n## 功能需求\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n- Owner: alice\n\n## 非功能需求\n" +
			"### NFR-001 通过\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P0\n- Attribute: Compliance\n- Stimulus: 提交\n- Environment: CI\n- Response: 校验通过\n- Fitness: acme.01, prd.13, prd.13\n\n" +
			"### NFR-002 告警\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Attribute: Security\n- Fitness: acme.02, approve.01, approve\n\n" +
			"### NFR-003 失败\n- Status: Active\n- Release: 1\n- Type: Quantitative\n- Priority: P1\n- Measure: echo 5\n- Threshold: <= 10\n\n" +
			"### NFR-004 人工豁免\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P2\n- Attribute: Usability\n- Fitness: manual (人工走查)\n\n" +
			"### NFR-005 未绑定\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P2\n\n" +
			"### NFR-006 扩展场景\n- Status: Active\n- Release: 1\n- Type: Scenario\n- Priority: P1\n- Adds: x\n- Allowed-Paths: a\n- Closed-Modules: b\n\n" +
			"### NFR-007 未知规则\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P2\n- Attribute: Reliability\n- Fitness: nosuch.99\n\n" +
			"### NFR-008 未来忽略\n- Status: Active\n- Release: 2\n- Type: Constraint\n- Priority: P2\n\n" +
			"### NFR-009 已删忽略\n- Status: Removed\n- Release: 1\n- Type: Constraint\n- Priority: P2\n",
	})
	js1, err := QualityTree(dir, "json")
	if err != nil {
		t.Fatalf("QualityTree json 失败：%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "should_not_exist")); err == nil {
		t.Fatal("QualityTree 不应执行外部 command 规则")
	}
	var rep QualityTreeReport
	if js2, err := QualityTree(dir, "json"); err != nil || !bytes.Equal(js1, js2) || json.Unmarshal(js1, &rep) != nil {
		t.Fatalf("确定性或 JSON 解析失败：%v", err)
	}
	gotStatus, gotAttr, gotImpl, gotDet := map[string]string{}, map[string]string{}, map[string][]string{}, map[string][]string{}
	for _, g := range rep.Groups {
		for _, it := range g.Items {
			gotStatus[it.ID], gotAttr[it.ID], gotImpl[it.ID], gotDet[it.ID] = it.Status, g.Attribute, it.Implicit, it.Details
		}
	}
	wantStatus := map[string]string{"NFR-001": "pass", "NFR-002": "warn", "NFR-003": "fail", "NFR-004": "manual", "NFR-005": "unbound", "NFR-006": "pass", "NFR-007": "fail"}
	if !reflect.DeepEqual(gotStatus, wantStatus) || !reflect.DeepEqual(gotImpl["NFR-006"], []string{"arch.04", "arch.05"}) || gotAttr["NFR-003"] != "Performance" || gotAttr["NFR-006"] != "Modifiability" || gotAttr["NFR-005"] != "Uncategorized" || gotAttr["NFR-001"] != "Compliance" || !strings.Contains(strings.Join(gotDet["NFR-002"], "\n"), "外部命令规则") {
		t.Fatalf("状态/归组/隐式绑定不符：st=%v attr=%v impl=%v det=%v", gotStatus, gotAttr, gotImpl["NFR-006"], gotDet["NFR-002"])
	}
	md, err := QualityTree(dir, "md")
	if err != nil {
		t.Fatalf("QualityTree md 失败：%v", err)
	}
	for _, sub := range []string{"# 质量场景树", "## Compliance", "## Modifiability", "通过 (pass)", "告警 (warn)", "失败 (fail)", "人工豁免 (manual)", "未绑定 (unbound)"} {
		if !strings.Contains(string(md), sub) {
			t.Errorf("md 输出缺少 %q", sub)
		}
	}
	for _, list := range [][]string{preCommitStage1Rules, preCommitStage2Rules, preCommitAllRules} {
		if !strings.Contains(strings.Join(list, ","), "qual") {
			t.Fatalf("pre-commit 规则集应包含 qual：%v", list)
		}
	}
}
