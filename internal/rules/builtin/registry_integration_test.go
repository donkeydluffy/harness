package builtin

import (
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ---- AC-028-1 每条内置规则的样本自测 ----

func TestRuleSamples_AC_028_1_N1(t *testing.T) {
	for _, r := range Rules() {
		samples := samplesFor(t, r.ID())
		if err := engine.Verify(r, samples); err != nil {
			t.Errorf("%v", err)
		}
	}
}

// 缺少合规样本时 Verify 失败，registry 的自身测试随之失败。
func TestRuleSamples_AC_028_1_E1(t *testing.T) {
	var onlyBad []engine.Sample
	for _, sm := range samplesFor(t, "prd.02") {
		if sm.WantViolation {
			onlyBad = append(onlyBad, sm)
		}
	}
	err := engine.Verify(prd02{}, onlyBad)
	if err == nil || !strings.Contains(err.Error(), "至少一个违规样本和一个合规样本") {
		t.Fatalf("没有合规样本时应失败：%v", err)
	}
}

// silent 是从不报告违规的规则：违规样本未被报告时 Verify 失败。
type silent struct{ prd02 }

func (silent) Check(*workspace.Snapshot) []engine.Violation { return nil }

func TestRuleSamples_AC_028_1_E2(t *testing.T) {
	err := engine.Verify(silent{}, samplesFor(t, "prd.02"))
	if err == nil || !strings.Contains(err.Error(), "没有报告违规") {
		t.Fatalf("违规样本未被报告时应失败：%v", err)
	}
}
