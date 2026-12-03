package builtin

import (
	"fmt"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// pkg03：依赖白名单中的包在锁文件中有审计结果且通过（AC-026-3）。只读锁文件，不联网（ADR-025）。
type pkg03 struct{}

func (pkg03) ID() string       { return "pkg.03" }
func (pkg03) Covers() []string { return []string{"AC-026-3"} }
func (pkg03) Fix() string {
	return "由人在终端运行 harness audit deps 审计依赖白名单（联网，结果写入 harness.lock）；审计未通过的包换用其他包，或等冷却期过后重新审计"
}

func (pkg03) Check(s *workspace.Snapshot) []engine.Violation {
	var out []engine.Violation
	seen := map[string]bool{}
	for _, d := range s.Project.Dependencies {
		key := d.Ecosystem + ":" + d.Package
		if seen[key] {
			continue
		}
		seen[key] = true
		a, ok := s.Lock.Deps[key]
		switch {
		case !ok:
			out = append(out, engine.Violation{File: d.File, Line: d.Line,
				Msg: fmt.Sprintf("%s 没有审计结果：运行 harness audit deps", key)})
		case !a.OK:
			out = append(out, engine.Violation{File: d.File, Line: d.Line,
				Msg: fmt.Sprintf("%s 审计未通过：%s", key, a.Reason)})
		}
	}
	return out
}
