package builtin

import (
	"fmt"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// pkg02：依赖白名单每行填写 license；项目配置 licenses 时 license 须在其中（AC-026-2）。
type pkg02 struct{}

func (pkg02) ID() string       { return "pkg.02" }
func (pkg02) Covers() []string { return []string{"AC-026-2"} }
func (pkg02) Fix() string {
	return "在依赖白名单的 License 列填写包的 license；license 不在 harness.json 的 licenses 中时换用其他包，或经人确认后把它加入 licenses"
}

func (pkg02) Check(s *workspace.Snapshot) []engine.Violation {
	var out []engine.Violation
	for _, d := range s.Project.Dependencies {
		lic := strings.TrimSpace(d.License)
		switch {
		case lic == "":
			out = append(out, engine.Violation{File: d.File, Line: d.Line, Msg: fmt.Sprintf("依赖白名单中 %s 没有填写 license", d.Package)})
		case len(s.Config.Licenses) > 0 && !contains(s.Config.Licenses, lic):
			out = append(out, engine.Violation{File: d.File, Line: d.Line,
				Msg: fmt.Sprintf("%s 的 license %s 不在允许列表 %s 中", d.Package, lic, strings.Join(s.Config.Licenses, ", "))})
		}
	}
	return out
}
