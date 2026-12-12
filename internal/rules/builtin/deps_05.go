package builtin

import (
	"math"
	"regexp"
	"sort"
	"strconv"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// deps05：模块依赖了不稳定度比自己高出 stability.tolerance 的模块时失败（AC-036-1、AC-036-2）；
// 模块的 Exempt-Stability 逐条豁免被依赖模块，每条须引用存在的 ADR。
type deps05 struct{}

func (deps05) ID() string          { return "deps.05" }
func (deps05) Covers() []string    { return []string{"AC-036-1", "AC-036-2"} }
func (deps05) Needs() engine.Input { return engine.InputSources }
func (deps05) Fix() string {
	return "让依赖指向更稳定的模块（被依赖多、自身依赖少），或在模块的 Exempt-Stability 中登记 `MOD-n (ADR-n)` 并在 ADR 中说明原因"
}

var exemptRe = regexp.MustCompile(`^(MOD-\d+)(?:\s*\((ADR-\d+)\))?$`)

func (deps05) Check(s *workspace.Snapshot) []engine.Violation {
	g := moduleGraph(s)
	in := instability(s, g)
	var out []engine.Violation
	for _, m := range modules(s) {
		exempt := map[string]bool{}
		for _, x := range m.List("Exempt-Stability") {
			e := exemptRe.FindStringSubmatch(x)
			switch {
			case e == nil || e[2] == "":
				out = append(out, at(m, "%s 的 Exempt-Stability 中 %s 没有引用 ADR，应写作 MOD-n (ADR-n)", m.ID, x))
			case s.Project.ByID[e[2]] == nil:
				out = append(out, at(m, "%s 的 Exempt-Stability 引用的 %s 不存在", m.ID, e[2]))
			case !adrApproved(s, e[2]):
				out = append(out, at(m, "%s 的 Exempt-Stability 引用的 %s 未批准或批准已失效，请先执行 harness approve %s", m.ID, e[2], e[2]))
			default:
				exempt[e[1]] = true
			}
		}
		var tos []string
		for to := range g[m.ID] {
			tos = append(tos, to)
		}
		sort.Strings(tos)
		for _, to := range tos {
			if !exempt[to] && in[to]-in[m.ID] > s.Config.Stability.Tolerance+1e-9 {
				out = append(out, at(m, "%s（I = %s）依赖了更不稳定的 %s（I = %s），高出容差 %s", m.ID, ratio(in[m.ID]), to, ratio(in[to]), ratio(s.Config.Stability.Tolerance)))
			}
		}
	}
	return out
}

// ratio 把不稳定度格式化为至多两位小数。
func ratio(x float64) string {
	return strconv.FormatFloat(math.Round(x*100)/100, 'f', -1, 64)
}
