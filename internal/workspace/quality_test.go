package workspace

import (
	"reflect"
	"testing"
)

func TestAllowedQualityAttributes_IF_010(t *testing.T) {
	want := []string{"Performance", "Reliability", "Security", "Modifiability", "Maintainability", "Usability", "Portability"}
	if got := AllowedQualityAttributes(nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("默认 7 项枚举不符：got=%v want=%v", got, want)
	}
	cfg := &Config{Quality: QualityConfig{Attributes: []string{" Compliance ", "Performance", "", "Auditability", "Compliance"}}}
	wantMerged := append(append([]string{}, want...), "Compliance", "Auditability")
	if got := AllowedQualityAttributes(cfg); !reflect.DeepEqual(got, wantMerged) {
		t.Fatalf("自定义属性合并去重不符：got=%v want=%v", got, wantMerged)
	}
	if !IsAllowedQualityAttribute("Compliance", cfg) || !IsAllowedQualityAttribute("Performance", nil) ||
		IsAllowedQualityAttribute("Unknown", cfg) || IsAllowedQualityAttribute("", cfg) {
		t.Fatal("属性合法性校验不符预期")
	}
}

func TestParseQualityScenario_AndImplicitBindings_IF_009(t *testing.T) {
	dir := t.TempDir()
	prd := "# PRD\n- Current-Release: 1\n\n## 非功能需求\n" +
		"### NFR-001 存量约束\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P0\n\n" +
		"### NFR-002 性能质量场景\n- Status: Active\n- Release: 1\n- Type: Quantitative\n- Priority: P1\n" +
		"- Attribute: Performance\n- Stimulus: 5000 源文件触发全量检查\n- Environment: CI 单核容器\n- Response: 全量检查耗时 < 10s\n" +
		"- Measure: echo 5\n- Threshold: <= 10\n- Fitness: perf.01, deps.05\n\n" +
		"### NFR-003 扩展场景无显式属性\n- Status: Active\n- Release: 1\n- Type: Scenario\n- Priority: P1\n" +
		"- Adds: 新语言\n- Allowed-Paths: internal/lang/**\n- Closed-Modules: MOD-03\n\n" +
		"### NFR-004 人工豁免与括号内逗号\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P0\n" +
		"- Attribute: Security\n- Stimulus: 渗透探测\n- Environment: 生产环境\n- Response: 无高危越权\n" +
		"- Fitness: manual (依赖人工渗透测试, 暂不适合单测自动执行), ui\n\n" +
		"### NFR-005 缺失四元组与非法 manual\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P2\n" +
		"- Attribute:\n- Environment: 生产环境\n- Fitness: manual\n\n" +
		"### NFR-006 自定义属性\n- Status: Active\n- Release: 1\n- Type: Quantitative\n- Priority: P1\n- Attribute: Compliance\n\n" +
		"### NFR-007 未登记显式属性\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P2\n- Attribute: ZetaAttr\n"
	write(t, dir, "docs/PRD.md", prd)
	write(t, dir, ConfigFile, `{"quality":{"attributes":["Compliance"]}}`)
	s, err := Load(dir, LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	scs := QualityScenarios(s)
	if len(scs) != 7 {
		t.Fatalf("应提取 7 条 NFR，实际 %d", len(scs))
	}
	if scs[0].HasAttributeField || scs[0].HasScenarioFields || scs[0].HasFitnessField || scs[0].MissingScenarioFields() != nil || scs[0].EffectiveAttr != UncategorizedQualityAttribute || scs[0].HasFitnessBinding() {
		t.Fatalf("存量 NFR 兼容不符：%+v", scs[0])
	}
	if scs[1].EffectiveAttr != "Performance" || len(scs[1].MissingScenarioFields()) != 0 || !reflect.DeepEqual(scs[1].ImplicitFitness, []string{"perf.01"}) || !reflect.DeepEqual(scs[1].AllFitness, []string{"perf.01", "deps.05"}) || !scs[1].HasFitnessBinding() {
		t.Fatalf("NFR-002 解析与隐式绑定去重错误：%+v", scs[1])
	}
	if scs[2].EffectiveAttr != "Modifiability" || !reflect.DeepEqual(scs[2].ImplicitFitness, []string{"arch.04", "arch.05"}) || !scs[2].HasFitnessBinding() {
		t.Fatalf("Scenario 默认归组与隐式绑定不符：%+v", scs[2])
	}
	if !scs[3].Manual || scs[3].ManualMalformed || scs[3].ManualReason != "依赖人工渗透测试, 暂不适合单测自动执行" || !reflect.DeepEqual(scs[3].ExplicitFitness, []string{"ui"}) {
		t.Fatalf("manual 括号逗号解析错误：%+v", scs[3])
	}
	if !scs[4].HasAttributeField || scs[4].Attribute != "" || !reflect.DeepEqual(scs[4].MissingScenarioFields(), []string{"Stimulus", "Response"}) || !scs[4].ManualMalformed || scs[4].HasFitnessBinding() {
		t.Fatalf("NFR-005 缺失字段与非法 manual 判定错误：%+v", scs[4])
	}
	if DefaultQualityAttribute("", "Quantitative") != "Performance" {
		t.Fatal("Quantitative 默认归组应为 Performance")
	}
	var attrs []string
	for _, g := range GroupQualityScenarios(scs, s.Config) {
		attrs = append(attrs, g.Attribute)
	}
	if want := []string{"Performance", "Security", "Modifiability", "Compliance", "ZetaAttr", UncategorizedQualityAttribute}; !reflect.DeepEqual(attrs, want) {
		t.Fatalf("归组顺序不符：got=%v want=%v", attrs, want)
	}
}

func TestParseManualEdgeCases(t *testing.T) {
	if ParseQualityScenario(nil).ID != "" || QualityScenarios(nil) != nil {
		t.Fatal("nil 输入应安全返回零值")
	}
	cases := []struct {
		raw, reason, rule string
		manual, malformed bool
	}{
		{"manual", "", "", true, true},
		{"manual ()", "", "", true, true},
		{"manual (  )", "", "", true, true},
		{"manual (未闭合", "", "", true, true},
		{"manual (a) extra", "", "", true, true},
		{"manual (a) (b)", "", "", true, true},
		{"manual(合法原因)", "合法原因", "", true, false},
		{"manual (嵌套(说明))", "嵌套(说明)", "", true, false},
		{"manualcheck.01", "", "manualcheck.01", false, false},
	}
	for _, tc := range cases {
		toks := parseFitnessTokens(tc.raw)
		if len(toks) != 1 || toks[0].Manual != tc.manual || toks[0].Malformed != tc.malformed || toks[0].Reason != tc.reason || toks[0].Rule != tc.rule {
			t.Errorf("%q: got %+v", tc.raw, toks)
		}
	}
}
