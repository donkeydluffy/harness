package builtin

import (
	"fmt"
	"strings"

	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// evo01：隐性变更共现与跨 Owner 变更共现告警（AC-073-3，ADR-045）。
// 默认非阻断（Warn: true），非 git 仓库或有效样本不足 minSamples 时静默跳过。
type evo01 struct{}

func (evo01) ID() string          { return "evo.01" }
func (evo01) Covers() []string    { return []string{"AC-073-3"} }
func (evo01) Needs() engine.Input { return engine.InputGit | engine.InputSources }
func (evo01) Fix() string {
	return "检查高频变更共现模块间的隐性领域依赖：显式声明依赖边界、合并高内聚职责，或通过契约解耦并对齐 Owner"
}

func (evo01) Check(s *workspace.Snapshot) []engine.Violation {
	rep, err := metrics.AnalyzeEvolution(s, metrics.EvolutionOptions{})
	if err != nil {
		return []engine.Violation{{File: "docs/architecture/overview.md", Line: 1, Warn: true, Msg: fmt.Sprintf("演进耦合分析失败：%v", err)}}
	}
	if rep.InsufficientReason != "" {
		return nil
	}
	var out []engine.Violation
	for _, c := range rep.Couplings {
		if !c.Implicit && !c.CrossOwner {
			continue
		}
		var tags []string
		if c.Implicit {
			tags = append(tags, "无静态依赖")
		}
		if c.CrossOwner {
			tags = append(tags, "跨 Owner")
		}
		file, line := modLocation(s, c.ModuleA)
		out = append(out, engine.Violation{
			File: file, Line: line, Warn: true,
			Msg: fmt.Sprintf("%s 与 %s 在近 %d 次提交中变更共现 %d 次（耦合度 %.2f，%s）",
				c.ModuleA, c.ModuleB, rep.WindowCommits, c.CoChanges, c.Coupling, strings.Join(tags, "、")),
		})
	}
	return out
}

func modLocation(s *workspace.Snapshot, modID string) (string, int) {
	if s.Project != nil {
		if e := s.Project.ByID[modID]; e != nil && e.File != "" {
			return e.File, e.Line
		}
	}
	return "docs/architecture/overview.md", 1
}
