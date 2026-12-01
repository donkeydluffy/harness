package builtin

import (
	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// test05：测试名引用 IF-n 的单元测试中，mock 目标解析到 IF-n 所属模块的路径时失败（AC-022-2）；集成测试不检查。
type test05 struct{}

func (test05) ID() string          { return "test.05" }
func (test05) Covers() []string    { return []string{"AC-022-2"} }
func (test05) Needs() engine.Input { return engine.InputSources }
func (test05) Fix() string {
	return "接口的单元测试应运行接口所属模块的真实实现，只 mock 其依赖的其他模块"
}

func (test05) Check(s *workspace.Snapshot) []engine.Violation {
	tests, missing := inspectTests(s)
	mods := modules(s)
	var out []engine.Violation
	for _, t := range tests {
		if t.Kind != lang.Unit || t.Helper || len(t.Mocks) == 0 {
			continue
		}
		a, ok := lang.AnalyzerFor(t.File)
		if !ok {
			continue
		}
		for _, tok := range ifTokenRe.FindAllString(t.Name, -1) {
			id := "IF-" + tok[3:]
			e := s.Project.ByID[id]
			if e == nil {
				continue
			}
			for _, m := range t.Mocks {
				dir, ok := a.Resolve(s.Root, t.File, m)
				if !ok {
					continue
				}
				if mod := dirOwner(s, mods, dir); mod != nil && mod.ID == e.Fields["Module"] {
					out = append(out, engine.Violation{File: t.File, Line: t.Line,
						Msg: t.Name + " 是 " + id + " 的单元测试，但 mock 了 " + id + " 所属模块 " + mod.ID + " 的 " + m})
				}
			}
		}
	}
	return append(out, noInspector(missing)...)
}
