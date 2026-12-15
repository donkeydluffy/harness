package app_test

import (
	"strings"
	"testing"
)

func qualRepo(t *testing.T, cfg, nfrs string) string {
	t.Helper()
	files := map[string]string{
		"docs/PRD.md": "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n## 2. 统一语言\n\n| 编号 | 名称 | 代码名 | 定义 | 禁用别名 |\n|---|---|---|---|---|\n| TERM-001 | 订单 | Order | 订单记录 | |\n\n## 3. 功能需求\n\n### FR-001 下单\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 创建订单。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 异常\n\n## 4. 非功能需求\n\n不预留扩展。\n\n" + nfrs,
	}
	if cfg != "" {
		files["harness.json"] = cfg
	}
	return writeTree(t, files)
}

func TestQuality_AC_071_1_N1_AC_071_1_N2_AC_071_1_N3(t *testing.T) {
	wantPass(t, checkJSON(t, qualRepo(t, `{"quality":{"attributes":["Compliance"]}}`,
		"### NFR-001 性能场景\n- Status: Active\n- Release: 1\n- Type: Quantitative\n- Priority: P1\n- Attribute: Performance\n- Stimulus: 5000 源文件触发检查\n- Environment: CI 单核容器\n- Response: 全量耗时 < 10s\n- Fitness: perf.01, deps.05\n\n- AC-N001-1: 全量检查 < 10s。\n  - AC-N001-1/N1: 正常\n  - AC-N001-1/B1: 边界\n\n"+
			"### NFR-002 存量兼容\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P0\n\n- AC-N002-1: 离线可运行。\n  - AC-N002-1/N1: 正常\n  - AC-N002-1/E1: 断网\n\n"+
			"### NFR-003 自定义属性\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Attribute: Compliance\n\n- AC-N003-1: 满足合规要求。\n  - AC-N003-1/N1: 正常\n  - AC-N003-1/E1: 违规\n"), "prd"))
}

func TestQuality_AC_071_1_E1_AC_071_1_B1(t *testing.T) {
	c := checkJSON(t, qualRepo(t, `{"quality":{"attributes":["Compliance"]}}`,
		"### NFR-001 缺失场景字段\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Stimulus: 发起请求\n\n"+
			"### NFR-002 空属性\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Attribute:\n\n"+
			"### NFR-003 非法属性\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Attribute: UnknownAttr\n"), "prd.13")
	wantViolation(t, c, "prd.13", "NFR-001", "Environment", "Response")
	wantViolation(t, c, "prd.13", "NFR-002", "Performance", "Compliance")
	wantViolation(t, c, "prd.13", "NFR-003", "UnknownAttr", "Compliance")
}

func TestQuality_AC_071_2_N1_AC_071_2_N2_AC_071_2_B1(t *testing.T) {
	wantPass(t, checkJSON(t, qualRepo(t, `{"rules":[{"id":"acme.01","kind":"required","entity":"FR","field":"Owner","samples":"rules/acme.01"}]}`,
		"### NFR-001 规则与自定义规则\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P0\n- Fitness: deps.05, acme.01\n\n"+
			"### NFR-002 人工豁免\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Fitness: manual (依赖人工渗透测试，暂不适合单测自动执行)\n\n"+
			"### NFR-003 规则前缀\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Fitness: ui\n"), "qual.01"))
}

func TestQuality_AC_071_2_E1_AC_071_2_E2(t *testing.T) {
	c := checkJSON(t, qualRepo(t, "",
		"### NFR-001 未知规则\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Fitness: nosuch.99\n\n"+
			"### NFR-002 缺少原因\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Fitness: manual\n"), "qual.01")
	wantViolation(t, c, "qual.01", "NFR-001", "nosuch.99", "harness.json")
	wantViolation(t, c, "qual.01", "NFR-002", "manual")
}

func TestQuality_AC_071_3_N1_AC_071_3_B1(t *testing.T) {
	wantPass(t, checkJSON(t, qualRepo(t, `{"quality":{"requireFitness":true}}`,
		"### NFR-001 显式\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P0\n- Fitness: deps.05\n\n"+
			"### NFR-002 人工\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Fitness: manual (人工评审)\n\n"+
			"### NFR-003 隐式性能\n- Status: Active\n- Release: 1\n- Type: Quantitative\n- Priority: P1\n- Measure: echo 1\n- Threshold: <= 10\n\n"+
			"### NFR-004 隐式场景\n- Status: Active\n- Release: 1\n- Type: Scenario\n- Priority: P1\n- Adds: x\n- Allowed-Paths: a\n- Closed-Modules: b\n\n"+
			"### NFR-005 未来豁免\n- Status: Active\n- Release: 2\n- Type: Constraint\n- Priority: P2\n\n"+
			"### NFR-006 删除豁免\n- Status: Removed\n- Release: 1\n- Type: Constraint\n- Priority: P2\n"), "qual.02"))
}

func TestQuality_AC_071_3_E1(t *testing.T) {
	dir := qualRepo(t, `{"quality":{"requireFitness":true}}`, "### NFR-001 无绑定\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P0\n")
	wantViolation(t, checkJSON(t, dir, "qual.02"), "qual.02", "NFR-001", "Fitness")
	if r := runHarness(t, dir, "check", "pre-commit", "--json"); r.Code != 1 || !strings.Contains(r.Stdout, `"rule": "qual.02"`) {
		t.Fatalf("pre-commit 应包含 qual.02 违规：code=%d out=%s", r.Code, r.Stdout)
	}
}
