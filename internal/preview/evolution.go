package preview

import (
	"fmt"

	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type evoModuleItem struct {
	metrics.ModuleEvolution
	HeatTier int      `json:"heatTier"` // 0=无变更, 1=低频, 2=中高频, 3=热点（达到结构承载阈值）
	Hotspot  bool     `json:"hotspot"`
	Triggers []string `json:"triggers,omitempty"`
}

type evolutionView struct {
	Available          bool                   `json:"available"`
	WindowCommits      int                    `json:"windowCommits"`
	By                 string                 `json:"by"`
	Samples            int                    `json:"samples"`
	InsufficientReason string                 `json:"insufficientReason,omitempty"`
	MinCommits         int                    `json:"minCommits"`
	MaxFiles           int                    `json:"maxFiles"`
	MaxInterfaces      int                    `json:"maxInterfaces"`
	MaxFanOutLimit     int                    `json:"maxFanOutLimit"`
	MaxBlocks30d       int                    `json:"maxBlocks30d"`
	Modules            []evoModuleItem        `json:"modules"`
	Couplings          []metrics.CoChangePair `json:"couplings"`
}

func evoPosInt(v, fallback int) int {
	if v > 0 {
		return v
	}
	return fallback
}

func buildEvolutionView(s *workspace.Snapshot) evolutionView {
	evCfg := workspace.DefaultConfig().Evolution
	maxFanOut := 7
	if s != nil && s.Config != nil {
		evCfg = s.Config.Evolution
		if s.Config.Stability.MaxFanOut > 0 {
			maxFanOut = s.Config.Stability.MaxFanOut
		}
	}
	minCommits := evoPosInt(evCfg.MinCommits, 8)
	maxFiles := evoPosInt(evCfg.MaxFiles, 15)
	maxIfs := evoPosInt(evCfg.MaxInterfaces, 8)
	maxBlocks := evoPosInt(evCfg.MaxBlocks30d, 5)
	fanOutLimit := maxFanOut - 1
	if fanOutLimit < 1 {
		fanOutLimit = 1
	}

	v := evolutionView{
		MinCommits: minCommits, MaxFiles: maxFiles, MaxInterfaces: maxIfs,
		MaxFanOutLimit: fanOutLimit, MaxBlocks30d: maxBlocks,
		Modules: []evoModuleItem{}, Couplings: []metrics.CoChangePair{},
	}
	rep, err := metrics.AnalyzeEvolution(s, metrics.EvolutionOptions{})
	if err != nil {
		v.InsufficientReason = fmt.Sprintf("演进耦合计算失败：%v", err)
		return v
	}
	v.WindowCommits, v.By, v.Samples = rep.WindowCommits, rep.By, rep.Samples
	if rep.InsufficientReason != "" {
		v.InsufficientReason = rep.InsufficientReason
		return v
	}
	v.Available = true
	v.Couplings = rep.Couplings
	mid := minCommits / 2
	if mid < 2 {
		mid = 2
	}
	v.Modules = make([]evoModuleItem, 0, len(rep.Modules))
	for _, m := range rep.Modules {
		var triggers []string
		if m.Commits >= minCommits {
			if m.NonTestFiles >= maxFiles {
				triggers = append(triggers, fmt.Sprintf("非测试源文件 %d >= %d", m.NonTestFiles, maxFiles))
			}
			if m.Interfaces >= maxIfs {
				triggers = append(triggers, fmt.Sprintf("对外接口 %d >= %d", m.Interfaces, maxIfs))
			}
			if m.FanOut >= fanOutLimit {
				triggers = append(triggers, fmt.Sprintf("Fan-Out %d >= %d", m.FanOut, fanOutLimit))
			}
			if m.Blocks30d >= maxBlocks {
				triggers = append(triggers, fmt.Sprintf("近 30 天拦截 %d >= %d", m.Blocks30d, maxBlocks))
			}
		}
		tier := 0
		hotspot := len(triggers) > 0
		switch {
		case hotspot:
			tier = 3
		case m.Commits >= mid:
			tier = 2
		case m.Commits > 0:
			tier = 1
		}
		v.Modules = append(v.Modules, evoModuleItem{
			ModuleEvolution: m,
			HeatTier:        tier,
			Hotspot:         hotspot,
			Triggers:        triggers,
		})
	}
	return v
}
