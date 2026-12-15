package builtin

import (
	"fmt"
	"strings"

	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// evo02：模块热点与高认知负载事实告警（AC-073-3，ADR-045）。
// 仅列客观事实数值与操作建议，不打分；默认非阻断（Warn: true），非 git 或样本不足时静默跳过。
type evo02 struct{}

func (evo02) ID() string          { return "evo.02" }
func (evo02) Covers() []string    { return []string{"AC-073-3"} }
func (evo02) Needs() engine.Input { return engine.InputGit | engine.InputSources }
func (evo02) Fix() string {
	return "评估拆分高频变更模块的内聚职责、收敛对外接口与下游依赖，或排查持续触发门禁拦截的根因"
}

func (evo02) Check(s *workspace.Snapshot) []engine.Violation {
	rep, err := metrics.AnalyzeEvolution(s, metrics.EvolutionOptions{})
	if err != nil {
		return []engine.Violation{{File: "docs/architecture/overview.md", Line: 1, Warn: true, Msg: fmt.Sprintf("模块演进热点分析失败：%v", err)}}
	}
	if rep.InsufficientReason != "" {
		return nil
	}
	ev := workspace.DefaultConfig().Evolution
	maxFanOut := 7
	if s.Config != nil {
		ev = s.Config.Evolution
		if s.Config.Stability.MaxFanOut > 0 {
			maxFanOut = s.Config.Stability.MaxFanOut
		}
	}
	minCommits := positiveOr(ev.MinCommits, 8)
	maxFiles := positiveOr(ev.MaxFiles, 15)
	maxIfs := positiveOr(ev.MaxInterfaces, 8)
	maxBlocks := positiveOr(ev.MaxBlocks30d, 5)
	fanOutLimit := maxFanOut - 1
	if fanOutLimit < 1 {
		fanOutLimit = 1
	}
	var out []engine.Violation
	for _, m := range rep.Modules {
		if m.Commits < minCommits {
			continue
		}
		var facts []string
		if m.NonTestFiles >= maxFiles {
			facts = append(facts, fmt.Sprintf("非测试源文件 %d >= %d", m.NonTestFiles, maxFiles))
		}
		if m.Interfaces >= maxIfs {
			facts = append(facts, fmt.Sprintf("对外接口 %d >= %d", m.Interfaces, maxIfs))
		}
		if m.FanOut >= fanOutLimit {
			facts = append(facts, fmt.Sprintf("Fan-Out %d >= %d", m.FanOut, fanOutLimit))
		}
		if m.Blocks30d >= maxBlocks {
			facts = append(facts, fmt.Sprintf("近 30 天拦截 %d >= %d", m.Blocks30d, maxBlocks))
		}
		if len(facts) == 0 {
			continue
		}
		file, line := modLocation(s, m.Module)
		out = append(out, engine.Violation{
			File: file, Line: line, Warn: true,
			Msg: fmt.Sprintf("%s 在近 %d 次提交中变更 %d 次（>= %d）且达到结构承载阈值：%s",
				m.Module, rep.WindowCommits, m.Commits, minCommits, strings.Join(facts, "；")),
		})
	}
	return out
}

func positiveOr(v, fallback int) int {
	if v > 0 {
		return v
	}
	return fallback
}
