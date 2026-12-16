package metrics

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"sort"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/vcs"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// EvolutionOptions 控制滑动窗口演进耦合与模块认知负载观测参数（IF-071，ADR-045）。
type EvolutionOptions struct {
	Commits int       // 滑动窗口提交数；<= 0 时取配置 evolution.windowCommits（默认 200）
	By      string    // 聚合维度："task"（默认，按 Task: T-n 聚合，无尾注回退单提交）或 "commit"
	Now     time.Time // 用于计算近 30 天拦截次数 blocks30d；零值取当前时间
}

// ModuleEvolution 是单个活跃模块在观测窗口内的演进与结构事实（只列事实，不打分）。
type ModuleEvolution struct {
	Module       string         `json:"module"`
	Commits      int            `json:"commits"`                // 窗口内有效逻辑变更次数（按 By 聚合）
	Tasks        int            `json:"tasks"`                  // 窗口内触达的不同 Task 数
	LinesChanged int            `json:"linesChanged"`           // 窗口内增删总行数
	NonTestFiles int            `json:"nonTestFiles"`           // 非测试源文件数
	LOC          int            `json:"loc"`                    // 非测试代码行数
	Interfaces   int            `json:"interfaces"`             // 对外 Active 接口数
	FanIn        int            `json:"fanIn"`                  // 静态入度
	FanOut       int            `json:"fanOut"`                 // 静态出度
	Instability  float64        `json:"instability"`            // 不稳定度 I = FanOut / (FanIn + FanOut)
	Owners       []string       `json:"owners"`                 // 模块 Owner 列表
	Authors      int            `json:"authors"`                // 窗口内不同提交作者数
	Blocks30d    int            `json:"blocks30d"`              // 近 30 天事件日志拦截次数
	BlocksByRule map[string]int `json:"blocksByRule,omitempty"` // 近 30 天事件日志按规则编号拆解的拦截次数（FR-076，ADR-048）
}

// CoChangePair 是一对达到共现阈值的活跃模块演进耦合事实（ModuleA < ModuleB）。
type CoChangePair struct {
	ModuleA    string  `json:"moduleA"`
	ModuleB    string  `json:"moduleB"`
	CoChanges  int     `json:"coChanges"`  // 共现次数 C_AB
	Coupling   float64 `json:"coupling"`   // 耦合度 C_AB / min(C_A, C_B)
	Implicit   bool    `json:"implicit"`   // 两模块间不存在静态 Depends 边时为 true
	CrossOwner bool    `json:"crossOwner"` // 两模块 Owner 集合不同（含一方有 Owner 另一方不同）时为 true
}

// EvolutionReport 是滑动窗口演进耦合与模块认知负载观测结果（IF-071）。
type EvolutionReport struct {
	WindowCommits      int               `json:"windowCommits"`
	By                 string            `json:"by"`
	Samples            int               `json:"samples"`                      // 过滤后的有效逻辑变更样本数
	InsufficientReason string            `json:"insufficientReason,omitempty"` // 非 git、无提交或样本不足 minSamples 时的明确说明
	Modules            []ModuleEvolution `json:"modules"`
	Couplings          []CoChangePair    `json:"couplings"`
}

func posInt(v, fallback int) int {
	if v > 0 {
		return v
	}
	return fallback
}

// AnalyzeEvolution 基于已加载快照计算模块演进事实与变更共现对（不重复加载快照，供 evo.01/evo.02 与 preview 复用）。
//
// harness:IF-071
func AnalyzeEvolution(s *workspace.Snapshot, opt EvolutionOptions) (EvolutionReport, error) {
	if s == nil {
		return EvolutionReport{}, fmt.Errorf("快照不能为空")
	}
	by := strings.TrimSpace(opt.By)
	if by == "" {
		by = "task"
	}
	if by != "task" && by != "commit" {
		return EvolutionReport{}, fmt.Errorf("不支持的聚合维度 %q，支持：task, commit", by)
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

	rep := EvolutionReport{WindowCommits: window, By: by, Modules: []ModuleEvolution{}, Couplings: []CoChangePair{}}
	if s.Repo == nil {
		rep.InsufficientReason = "当前目录不是 git 仓库，无法观测演进耦合"
		return rep, nil
	}
	entries, err := vcs.RecentHistory(s.Repo, window)
	if errors.Is(err, vcs.ErrNoCommits) || (err == nil && len(entries) == 0) {
		rep.InsufficientReason = "git 仓库尚无任何提交，无法观测演进耦合"
		return rep, nil
	}
	if err != nil {
		return EvolutionReport{}, err
	}

	modIDs, activeSet, mech := activeModules(s)
	modOf := func(rel string) string {
		for _, id := range modIDs {
			if workspace.MatchAny(s.Project.ByID[id].List("Paths"), rel) {
				return id
			}
		}
		return ""
	}
	valid := aggregateChanges(entries, by, maxMods, mech, modOf)
	rep.Samples = len(valid)
	if rep.Samples < minSamples {
		rep.InsufficientReason = fmt.Sprintf("有效逻辑变更样本不足（当前 %d，最小要求 %d）", rep.Samples, minSamples)
		return rep, nil
	}

	commits, lines, modTasks, modAuthors, coChanges := tallyChanges(valid)
	nonTestFiles, loc, ifaceCount, depSet, fanIn, fanOut := countStructure(s, modIDs, activeSet)
	now := opt.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	blocks, blocksByRule, err := countBlocks30d(s.Root, now, modOf)
	if err != nil {
		return EvolutionReport{}, err
	}

	ownersByMod := map[string][]string{}
	rep.Modules = make([]ModuleEvolution, 0, len(modIDs))
	for _, id := range modIDs {
		owners := s.Project.ByID[id].List("Owner")
		if owners == nil {
			owners = []string{}
		}
		ownersByMod[id] = owners
		fi, fo, inst := fanIn[id], fanOut[id], 0.0
		if fi+fo > 0 {
			inst = float64(fo) / float64(fi+fo)
		}
		rep.Modules = append(rep.Modules, ModuleEvolution{
			Module: id, Commits: commits[id], Tasks: len(modTasks[id]), LinesChanged: lines[id],
			NonTestFiles: nonTestFiles[id], LOC: loc[id], Interfaces: ifaceCount[id],
			FanIn: fi, FanOut: fo, Instability: inst, Owners: owners,
			Authors: len(modAuthors[id]), Blocks30d: blocks[id], BlocksByRule: blocksByRule[id],
		})
	}
	rep.Couplings = buildCouplings(coChanges, commits, depSet, ownersByMod, minCo, threshold)
	return rep, nil
}

// Evolution 加载快照（含源码）并调用 AnalyzeEvolution，供 CLI harness stats --evolution 使用（IF-071）。
func Evolution(root string, opt EvolutionOptions) (EvolutionReport, error) {
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true})
	if err != nil {
		return EvolutionReport{}, err
	}
	return AnalyzeEvolution(s, opt)
}

type changeUnit struct {
	mods    map[string]bool
	lines   map[string]int
	tasks   map[string]map[string]bool
	authors map[string]map[string]bool
}

func aggregateChanges(entries []vcs.CommitEntry, by string, maxMods int, mech map[string]bool, modOf func(string) string) []*changeUnit {
	units := map[string]*changeUnit{}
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
		touched := map[string]int{}
		for _, ch := range e.Changes {
			if m := modOf(ch.Path); m != "" {
				touched[m] += ch.Added + ch.Deleted
			}
		}
		if len(touched) == 0 || len(touched) > maxMods {
			continue
		}
		key := "commit:" + e.Hash
		if by == "task" && tid != "" {
			key = "task:" + tid
		}
		u := units[key]
		if u == nil {
			u = &changeUnit{mods: map[string]bool{}, lines: map[string]int{}, tasks: map[string]map[string]bool{}, authors: map[string]map[string]bool{}}
			units[key], order = u, append(order, key)
		}
		for m, delta := range touched {
			u.mods[m] = true
			u.lines[m] += delta
			if tid != "" {
				addSet(u.tasks, m, tid)
			}
			if e.Author != "" {
				addSet(u.authors, m, e.Author)
			}
		}
	}
	var valid []*changeUnit
	for _, k := range order {
		if u := units[k]; len(u.mods) > 0 {
			valid = append(valid, u)
		}
	}
	return valid
}

func tallyChanges(valid []*changeUnit) (commits, lines map[string]int, modTasks, modAuthors map[string]map[string]bool, coChanges map[[2]string]int) {
	commits, lines, coChanges = map[string]int{}, map[string]int{}, map[[2]string]int{}
	modTasks, modAuthors = map[string]map[string]bool{}, map[string]map[string]bool{}
	for _, u := range valid {
		ms := make([]string, 0, len(u.mods))
		for m := range u.mods {
			ms = append(ms, m)
			commits[m]++
			lines[m] += u.lines[m]
			for tid := range u.tasks[m] {
				addSet(modTasks, m, tid)
			}
			for a := range u.authors[m] {
				addSet(modAuthors, m, a)
			}
		}
		sort.Strings(ms)
		for i := 0; i < len(ms); i++ {
			for j := i + 1; j < len(ms); j++ {
				coChanges[[2]string{ms[i], ms[j]}]++
			}
		}
	}
	return commits, lines, modTasks, modAuthors, coChanges
}

func buildCouplings(coChanges map[[2]string]int, commits map[string]int, depSet map[string]map[string]bool, owners map[string][]string, minCo int, threshold float64) []CoChangePair {
	out := []CoChangePair{}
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
		out = append(out, CoChangePair{
			ModuleA: a, ModuleB: b, CoChanges: cab, Coupling: coupling,
			Implicit: !depSet[a][b] && !depSet[b][a], CrossOwner: ownersDiffer(owners[a], owners[b]),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		x, y := out[i], out[j]
		if x.Coupling != y.Coupling {
			return x.Coupling > y.Coupling
		}
		if x.CoChanges != y.CoChanges {
			return x.CoChanges > y.CoChanges
		}
		if x.ModuleA != y.ModuleA {
			return x.ModuleA < y.ModuleA
		}
		return x.ModuleB < y.ModuleB
	})
	return out
}

func addSet(m map[string]map[string]bool, k, v string) {
	if m[k] == nil {
		m[k] = map[string]bool{}
	}
	m[k][v] = true
}

func activeModules(s *workspace.Snapshot) ([]string, map[string]bool, map[string]bool) {
	var ids []string
	set, mech := map[string]bool{}, map[string]bool{}
	if s.Project != nil {
		for _, e := range s.Project.ByKind["MOD"] {
			if e.Fields["Status"] != "Removed" && strings.HasPrefix(e.File, "docs/architecture/") {
				ids, set[e.ID] = append(ids, e.ID), true
			}
		}
		for _, t := range s.Project.ByKind["T"] {
			if strings.TrimSpace(t.Fields["Kind"]) == "mechanical" {
				mech[t.ID] = true
			}
		}
	}
	for id, at := range s.ArchivedTasks {
		if strings.TrimSpace(at.Kind) == "mechanical" {
			mech[id] = true
		}
	}
	sort.Strings(ids)
	return ids, set, mech
}

func countStructure(s *workspace.Snapshot, ids []string, activeSet map[string]bool) (files, loc, ifaces map[string]int, deps map[string]map[string]bool, fanIn, fanOut map[string]int) {
	files, loc, ifaces = map[string]int{}, map[string]int{}, map[string]int{}
	deps, fanIn, fanOut = map[string]map[string]bool{}, map[string]int{}, map[string]int{}
	for _, f := range s.Sources {
		if f.Kind != lang.NotTest {
			continue
		}
		for _, id := range ids {
			if workspace.MatchAny(s.Project.ByID[id].List("Paths"), f.Path) {
				files[id]++
				if b, err := f.Content(); err == nil && len(b) > 0 {
					loc[id] += bytes.Count(b, []byte("\n"))
					if b[len(b)-1] != '\n' {
						loc[id]++
					}
				}
				break
			}
		}
	}
	ifSets := map[string]map[string]bool{}
	for _, id := range ids {
		deps[id] = map[string]bool{}
		m := s.Project.ByID[id]
		for _, ifID := range m.List("Interfaces") {
			if ent := s.Project.ByID[ifID]; ent == nil || ent.Fields["Status"] != "Removed" {
				addSet(ifSets, id, ifID)
			}
		}
		for _, d := range m.List("Depends") {
			if activeSet[d] && d != id && !deps[id][d] {
				deps[id][d], fanOut[id], fanIn[d] = true, fanOut[id]+1, fanIn[d]+1
			}
		}
	}
	if s.Project != nil {
		for _, e := range s.Project.ByKind["IF"] {
			if modID := strings.TrimSpace(e.Fields["Module"]); e.Fields["Status"] != "Removed" && activeSet[modID] {
				addSet(ifSets, modID, e.ID)
			}
		}
	}
	for id, set := range ifSets {
		ifaces[id] = len(set)
	}
	return files, loc, ifaces, deps, fanIn, fanOut
}

func countBlocks30d(root string, now time.Time, modOf func(string) string) (map[string]int, map[string]map[string]int, error) {
	blocks := map[string]int{}
	byRule := map[string]map[string]int{}
	if root == "" {
		return blocks, byRule, nil
	}
	events, err := Read(root, now.Add(-30*24*time.Hour))
	if err != nil {
		return nil, nil, err
	}
	for _, e := range events {
		if !e.Blocked {
			continue
		}
		hit := map[string]bool{}
		for _, f := range e.Files {
			if id := modOf(f); id != "" && !hit[id] {
				hit[id], blocks[id] = true, blocks[id]+1
			}
		}
		if len(hit) == 0 || len(e.Rules) == 0 {
			continue
		}
		seenRules := map[string]bool{}
		for _, raw := range e.Rules {
			r := strings.TrimSpace(raw)
			if r == "" || seenRules[r] {
				continue
			}
			seenRules[r] = true
			for id := range hit {
				if byRule[id] == nil {
					byRule[id] = map[string]int{}
				}
				byRule[id][r]++
			}
		}
	}
	return blocks, byRule, nil
}

func ownersDiffer(a, b []string) bool {
	toSet := func(xs []string) map[string]bool {
		m := map[string]bool{}
		for _, o := range xs {
			if t := strings.ToLower(strings.TrimSpace(o)); t != "" {
				m[t] = true
			}
		}
		return m
	}
	return !maps.Equal(toSet(a), toSet(b))
}
