package builtin

import (
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// qual02：开启 harness.json quality.requireFitness: true 时，当前 Release 范围内所有 Active NFR
// 须具备显式或隐式适应度函数绑定（或带原因的 manual 豁免）；未来版本与 Removed 豁免（AC-071-3）。
type qual02 struct{}

func (qual02) ID() string       { return "qual.02" }
func (qual02) Covers() []string { return []string{"AC-071-3"} }
func (qual02) Fix() string {
	return "为该 NFR 补充 - Fitness: <规则编号/前缀> 或 - Fitness: manual (<原因>)，或声明 Measure 与 Threshold"
}

func (qual02) Check(s *workspace.Snapshot) []engine.Violation {
	if s.Config == nil || !s.Config.Quality.RequireFitness {
		return nil
	}
	var out []engine.Violation
	for _, e := range requirements(s) {
		if e.Kind != "NFR" || e.Fields["Status"] != "Active" || !inScope(s, e) || replacedBy(s, e.ID) != "" {
			continue
		}
		if !workspace.ParseQualityScenario(e).HasFitnessBinding() {
			out = append(out, at(e, "%s 未绑定适应度函数（已开启 quality.requireFitness，请补充 Fitness、manual (<原因>)，或 Measure+Threshold）", e.ID))
		}
	}
	return out
}
