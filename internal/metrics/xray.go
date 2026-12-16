package metrics

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/vcs"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// FileEvolution 是单个模块内单个文件在观测窗口中的演进事实（IF-078，ADR-048）。
type FileEvolution struct {
	File         string `json:"file"`
	Commits      int    `json:"commits"`
	LinesChanged int    `json:"linesChanged"`
	Authors      int    `json:"authors"`
}

// FileCoChange 是同一模块内满足共现阈值的一对文件变更共现事实（FileA < FileB）。
type FileCoChange struct {
	FileA     string  `json:"fileA"`
	FileB     string  `json:"fileB"`
	CoChanges int     `json:"coChanges"`
	Coupling  float64 `json:"coupling"`
}

// XRayReport 是单模块文件级共现剖析结果（IF-078）。
type XRayReport struct {
	Module             string          `json:"module"`
	WindowCommits      int             `json:"windowCommits"`
	By                 string          `json:"by"`
	Samples            int             `json:"samples"`
	InsufficientReason string          `json:"insufficientReason,omitempty"`
	Files              []FileEvolution `json:"files"`
	Couplings          []FileCoChange  `json:"couplings"`
}

type fileChangeUnit struct {
	files   map[string]bool
	lines   map[string]int
	authors map[string]map[string]bool
}

// XRay 加载项目快照并针对 moduleID 对应模块的 Paths 计算滑动窗口内的文件级变更热点与文件共现对。
//
// harness:IF-078
func XRay(root, moduleID string, opt EvolutionOptions) (XRayReport, error) {
	by := strings.TrimSpace(opt.By)
	if by == "" {
		by = "task"
	}
	if by != "task" && by != "commit" {
		return XRayReport{}, fmt.Errorf("不支持的聚合维度 %q，支持：task, commit", by)
	}
	moduleID = strings.TrimSpace(moduleID)
	if moduleID == "" {
		return XRayReport{}, fmt.Errorf("必须指定目标模块编号（如 MOD-01）")
	}

	s, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return XRayReport{}, err
	}
	modIDs, activeSet, mech := activeModules(s)
	if !activeSet[moduleID] {
		return XRayReport{}, fmt.Errorf("模块 %s 不存在或已移除", moduleID)
	}

	cfg := s.Config
	if cfg == nil {
		cfg = workspace.DefaultConfig()
	}
	ev := cfg.Evolution
	window, minSamples := posInt(opt.Commits, posInt(ev.WindowCommits, 200)), posInt(ev.MinSamples, 10)
	maxMods, minCo := posInt(ev.MaxModulesPerCommit, 5), posInt(ev.MinCoChanges, 5)
	threshold := ev.CouplingThreshold
	if threshold <= 0 {
		threshold = 0.50
	}

	rep := XRayReport{
		Module:        moduleID,
		WindowCommits: window,
		By:            by,
		Files:         []FileEvolution{},
		Couplings:     []FileCoChange{},
	}
	if s.Repo == nil {
		rep.InsufficientReason = "当前目录不是 git 仓库，无法执行文件共现剖析"
		return rep, nil
	}
	entries, err := vcs.RecentHistory(s.Repo, window)
	if errors.Is(err, vcs.ErrNoCommits) || (err == nil && len(entries) == 0) {
		rep.InsufficientReason = "git 仓库尚无任何提交，无法执行文件共现剖析"
		return rep, nil
	}
	if err != nil {
		return XRayReport{}, err
	}

	modOf := func(rel string) string {
		for _, id := range modIDs {
			if workspace.MatchAny(s.Project.ByID[id].List("Paths"), rel) {
				return id
			}
		}
		return ""
	}
	targetPaths := s.Project.ByID[moduleID].List("Paths")
	valid := aggregateFileChanges(entries, by, maxMods, mech, modOf, targetPaths)
	rep.Samples = len(valid)
	if rep.Samples < minSamples {
		rep.InsufficientReason = fmt.Sprintf("模块 %s 有效逻辑变更样本不足（当前 %d，最小要求 %d）", moduleID, rep.Samples, minSamples)
		return rep, nil
	}

	rep.Files, rep.Couplings = tallyFileChanges(valid, minCo, threshold)
	return rep, nil
}

func aggregateFileChanges(entries []vcs.CommitEntry, by string, maxMods int, mech map[string]bool, modOf func(string) string, targetPaths []string) []*fileChangeUnit {
	units := map[string]*fileChangeUnit{}
	var order []string
	for _, e := range entries {
		tid, skip := "", false
		for _, raw := range e.Trailers["Task"] {
			t := strings.TrimSpace(raw)
			if mech[t] {
				skip = true
			}
			if tid == "" && t != "" {
				tid = t
			}
		}
		if skip {
			continue
		}
		touchedMods := map[string]bool{}
		touchedFiles := map[string]int{}
		for _, ch := range e.Changes {
			if m := modOf(ch.Path); m != "" {
				touchedMods[m] = true
			}
			if workspace.MatchAny(targetPaths, ch.Path) {
				touchedFiles[ch.Path] += ch.Added + ch.Deleted
			}
		}
		if len(touchedMods) == 0 || len(touchedMods) > maxMods || len(touchedFiles) == 0 {
			continue
		}
		key := "commit:" + e.Hash
		if by == "task" && tid != "" {
			key = "task:" + tid
		}
		u := units[key]
		if u == nil {
			u = &fileChangeUnit{
				files:   map[string]bool{},
				lines:   map[string]int{},
				authors: map[string]map[string]bool{},
			}
			units[key], order = u, append(order, key)
		}
		for f, delta := range touchedFiles {
			u.files[f] = true
			u.lines[f] += delta
			if e.Author != "" {
				addSet(u.authors, f, e.Author)
			}
		}
	}
	valid := make([]*fileChangeUnit, 0, len(order))
	for _, k := range order {
		if u := units[k]; len(u.files) > 0 {
			valid = append(valid, u)
		}
	}
	return valid
}

func tallyFileChanges(valid []*fileChangeUnit, minCo int, threshold float64) ([]FileEvolution, []FileCoChange) {
	commits, lines := map[string]int{}, map[string]int{}
	authors := map[string]map[string]bool{}
	coChanges := map[[2]string]int{}

	for _, u := range valid {
		fs := make([]string, 0, len(u.files))
		for f := range u.files {
			fs = append(fs, f)
			commits[f]++
			lines[f] += u.lines[f]
			for a := range u.authors[f] {
				addSet(authors, f, a)
			}
		}
		sort.Strings(fs)
		for i := 0; i < len(fs); i++ {
			for j := i + 1; j < len(fs); j++ {
				coChanges[[2]string{fs[i], fs[j]}]++
			}
		}
	}

	files := make([]FileEvolution, 0, len(commits))
	for f, c := range commits {
		files = append(files, FileEvolution{
			File:         f,
			Commits:      c,
			LinesChanged: lines[f],
			Authors:      len(authors[f]),
		})
	}
	sort.Slice(files, func(i, j int) bool {
		x, y := files[i], files[j]
		if x.Commits != y.Commits {
			return x.Commits > y.Commits
		}
		if x.LinesChanged != y.LinesChanged {
			return x.LinesChanged > y.LinesChanged
		}
		return x.File < y.File
	})

	couplings := []FileCoChange{}
	for pair, cab := range coChanges {
		a, b := pair[0], pair[1]
		minC := min(commits[a], commits[b])
		if cab < minCo || minC <= 0 {
			continue
		}
		coupling := float64(cab) / float64(minC)
		if coupling+1e-9 < threshold {
			continue
		}
		couplings = append(couplings, FileCoChange{
			FileA:     a,
			FileB:     b,
			CoChanges: cab,
			Coupling:  coupling,
		})
	}
	sort.Slice(couplings, func(i, j int) bool {
		x, y := couplings[i], couplings[j]
		if x.Coupling != y.Coupling {
			return x.Coupling > y.Coupling
		}
		if x.CoChanges != y.CoChanges {
			return x.CoChanges > y.CoChanges
		}
		if x.FileA != y.FileA {
			return x.FileA < y.FileA
		}
		return x.FileB < y.FileB
	})
	return files, couplings
}
