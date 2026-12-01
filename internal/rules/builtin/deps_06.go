package builtin

import (
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// deps06：模块在非测试代码中直接依赖的模块数超过 stability.maxFanOut 时失败（AC-036-3）。
type deps06 struct{}

func (deps06) ID() string          { return "deps.06" }
func (deps06) Covers() []string    { return []string{"AC-036-3"} }
func (deps06) Needs() engine.Input { return engine.InputSources }
func (deps06) Fix() string {
	return "拆分模块或把一组依赖收拢到一个门面模块；确有必要时在 harness.json 的 stability.maxFanOut 中调高上限并在 ADR 中说明原因"
}

func (deps06) Check(s *workspace.Snapshot) []engine.Violation {
	g := moduleGraph(s)
	max := s.Config.Stability.MaxFanOut
	var out []engine.Violation
	for _, m := range modules(s) {
		if n := len(g[m.ID]); n > max {
			out = append(out, at(m, "%s 直接依赖 %d 个模块，超过上限 %d（harness.json 的 stability.maxFanOut）", m.ID, n, max))
		}
	}
	return out
}
