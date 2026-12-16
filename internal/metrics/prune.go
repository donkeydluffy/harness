package metrics

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// PruneCandidate 是一条确定性的无用代码或冗余依赖审计候选（IF-080，ADR-048）。
type PruneCandidate struct {
	Category string `json:"category"` // orphan-source / stale-anchor / unused-interface / orphan-event / dead-test / ghost-dep / unused-dep
	File     string `json:"file"`
	Line     int    `json:"line,omitempty"`
	Ref      string `json:"ref,omitempty"`
	Reason   string `json:"reason"`
	Action   string `json:"action"`
}

// PruneReport 是只读无用代码候选审计报告（IF-080）。
type PruneReport struct {
	Total      int              `json:"total"`
	Candidates []PruneCandidate `json:"candidates"`
}

var pruneCaseTokenRe = regexp.MustCompile(`AC_(N?\d+)_(\d+)_([NBE])(\d+)`)

// Prune 加载含源码的项目快照，零外部网络与第三方工具调用，确定性扫描 7 类无用代码与冗余依赖候选。
//
// harness:IF-080
func Prune(root string) (PruneReport, error) {
	if strings.TrimSpace(root) == "" {
		return PruneReport{}, fmt.Errorf("项目根目录不能为空")
	}
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true})
	if err != nil {
		return PruneReport{}, err
	}
	modIDs, activeSet, _ := activeModules(s)
	ownerOf := func(rel string) string {
		best, bestLen := "", -1
		for _, id := range modIDs {
			for _, g := range s.Project.ByID[id].List("Paths") {
				if !workspace.Match(g, rel) {
					continue
				}
				n := len(g)
				if i := strings.IndexAny(g, "*?["); i >= 0 {
					n = i
				}
				if n > bestLen {
					best, bestLen = id, n
				}
			}
		}
		return best
	}

	cands := []PruneCandidate{}
	add := func(cat, file string, line int, ref, reason, action string) {
		cands = append(cands, PruneCandidate{Category: cat, File: file, Line: line, Ref: ref, Reason: reason, Action: action})
	}
	modHasSource, modAnalyzable, entryMods := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, id := range modIDs {
		if m := s.Project.ByID[id]; isEntryModuleMeta(m.Title, m.List("Paths")) {
			entryMods[id] = true
		}
	}

	// 1. orphan-source
	for _, f := range s.Sources {
		if f.Kind != lang.NotTest || isTestdataPath(f.Path) {
			continue
		}
		mod := ownerOf(f.Path)
		if mod == "" {
			add("orphan-source", f.Path, 1, "", "位于 sourcePaths 内但不属于任何 Active 模块的 Paths", "确认不再使用后删除该源文件，或将其归属至对应 Active 模块的 Paths")
			continue
		}
		modHasSource[mod] = true
		if _, ok := lang.AnalyzerFor(f.Path); ok {
			modAnalyzable[mod] = true
		}
		if b, err := f.Content(); err == nil && isPackageMain(b) {
			entryMods[mod] = true
		}
	}

	// 2. stale-anchor
	anchorFiles, evtAnchored := map[string]string{}, map[string]bool{}
	for _, d := range s.Anchors() {
		if !strings.HasPrefix(d.ID, "IF-") && !strings.HasPrefix(d.ID, "EVT-") {
			continue
		}
		if strings.HasPrefix(d.ID, "EVT-") {
			evtAnchored[d.ID] = true
		}
		if _, ok := anchorFiles[d.ID]; !ok {
			anchorFiles[d.ID] = d.File
		}
		if ent := s.Project.ByID[d.ID]; ent == nil || ent.Fields["Status"] == "Removed" {
			state := "不存在"
			if ent != nil {
				state = "已 Removed "
			}
			add("stale-anchor", d.File, d.Line, d.ID, fmt.Sprintf("源码锚点 %s 指向%s的设计元素", d.ID, state), "确认实现已废弃后移除死代码与锚点，并运行 harness snapshot 同步快照")
		}
	}

	usedDeps, importedMods, importedDirs := scanCrossImports(s, ownerOf)
	flowIFs, flowEVTs, extIFs := scanFlowAndExtRefs(s)

	for _, e := range s.Project.ByKind["IF"] {
		if !strings.HasPrefix(e.File, "docs/architecture/") || e.Fields["Status"] == "Removed" || extIFs[e.ID] || flowIFs[e.ID] {
			continue
		}
		modID := strings.TrimSpace(e.Fields["Module"])
		if modID == "" || !activeSet[modID] || entryMods[modID] || !modHasSource[modID] || importedMods[modID] {
			continue
		}
		if _, ok := anchorFiles[e.ID]; !ok && isFutureOnlyCovers(s, e.List("Covers")) {
			continue
		}
		if af, ok := anchorFiles[e.ID]; ok && (importedDirs[path.Clean(af)] || importedDirs[path.Clean(path.Dir(af))]) {
			continue
		}
		add("unused-interface", e.File, e.Line, e.ID, fmt.Sprintf("非入口模块 %s 的接口 %s 未被任何 FLOW-n 引用且无跨模块 import", modID, e.ID), "确认无外部或动态调用后按变更流程标记为 Removed 并清理实现")
	}
	for _, e := range s.Project.ByKind["EVT"] {
		if !strings.HasPrefix(e.File, "docs/architecture/") {
			continue
		}
		if e.Fields["Status"] == "Removed" && (flowEVTs[e.ID] || evtAnchored[e.ID]) {
			add("orphan-event", e.File, e.Line, e.ID, fmt.Sprintf("已 Removed 的领域事件 %s 仍被流程步骤或源码锚点引用", e.ID), "移除残余 FLOW 步骤与源码 harness:EVT 锚点并运行 harness snapshot")
		} else if e.Fields["Status"] != "Removed" && len(e.List("Subscribers")) == 0 {
			add("orphan-event", e.File, e.Line, e.ID, fmt.Sprintf("领域事件 %s 的 Subscribers 为空且未标注 External", e.ID), "补充订阅模块、标注 External，或确认废弃后标记为 Removed")
		}
	}

	// 5. dead-test
	removedCases := buildRemovedCases(s)
	for _, f := range s.Sources {
		if f.Kind != lang.Integration || f.Lang == nil || isTestdataPath(f.Path) {
			continue
		}
		src, err := f.Content()
		if err != nil {
			continue
		}
		for _, tn := range f.Lang.TestNames(src) {
			var refs []string
			for _, m := range pruneCaseTokenRe.FindAllStringSubmatch(tn, -1) {
				refs = append(refs, "AC-"+m[1]+"-"+m[2]+"/"+m[3]+m[4])
			}
			if len(refs) == 0 || slices.ContainsFunc(refs, func(r string) bool { return !removedCases[r] }) {
				continue
			}
			line := 1
			if idx := strings.Index(string(src), tn); idx >= 0 {
				line = strings.Count(string(src[:idx]), "\n") + 1
			}
			add("dead-test", f.Path, line, tn, fmt.Sprintf("集成测试 %s 仅引用已 Removed 的验收用例（%s）", tn, strings.Join(refs, ", ")), "确认对应需求已退役后删除该废弃测试函数")
		}
	}

	// 6. ghost-dep
	for _, id := range modIDs {
		if !modAnalyzable[id] {
			continue
		}
		m := s.Project.ByID[id]
		for _, depID := range m.List("Depends") {
			if activeSet[depID] && depID != id && modHasSource[depID] && !usedDeps[id][depID] {
				add("ghost-dep", m.File, m.Line, id+"->"+depID, fmt.Sprintf("%s 的 Depends 声明了 %s，但源码中无任何实际 import 指向 %s", id, depID, depID), "确认无需该依赖后从 overview.md 的 Depends 移除并重新批准")
			}
		}
	}

	// 7. unused-dep
	cands = append(cands, scanUnusedDeps(s)...)
	sort.Slice(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		return cmp.Or(cmp.Compare(a.Category, b.Category), cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Ref, b.Ref), cmp.Compare(a.Reason, b.Reason)) < 0
	})
	return PruneReport{Total: len(cands), Candidates: cands}, nil
}

func scanCrossImports(s *workspace.Snapshot, ownerOf func(string) string) (used map[string]map[string]bool, importedMods, importedDirs map[string]bool) {
	used, importedMods, importedDirs = map[string]map[string]bool{}, map[string]bool{}, map[string]bool{}
	dirToMod, fileToMod := map[string]string{}, map[string]string{}
	for _, f := range s.Sources {
		if f.Kind != lang.NotTest || isTestdataPath(f.Path) {
			continue
		}
		if m := ownerOf(f.Path); m != "" {
			fileToMod[path.Clean(f.Path)] = m
			if d := path.Clean(path.Dir(f.Path)); dirToMod[d] == "" {
				dirToMod[d] = m
			}
		}
	}
	for _, f := range s.Sources {
		a, ok := lang.AnalyzerFor(f.Path)
		from := ownerOf(f.Path)
		if f.Kind != lang.NotTest || isTestdataPath(f.Path) || !ok || from == "" {
			continue
		}
		src, err := f.Content()
		if err != nil {
			continue
		}
		for _, im := range a.Imports(src) {
			resolved, ok := a.Resolve(s.Root, f.Path, im.Path)
			if !ok {
				continue
			}
			clean := path.Clean(resolved)
			to := cmp.Or(fileToMod[clean], dirToMod[clean])
			if to != "" && to != from {
				addSet(used, from, to)
				importedMods[to], importedDirs[clean] = true, true
			}
		}
	}
	return used, importedMods, importedDirs
}

func scanFlowAndExtRefs(s *workspace.Snapshot) (ifs, evts, exts map[string]bool) {
	ifs, evts, exts = map[string]bool{}, map[string]bool{}, map[string]bool{}
	if s.Project == nil {
		return ifs, evts, exts
	}
	for _, f := range s.Project.ByKind["FLOW"] {
		if !strings.HasPrefix(f.File, "docs/architecture/") || f.Fields["Status"] == "Removed" {
			continue
		}
		for _, raw := range strings.Split(f.Fields["Steps"], ",") {
			step := strings.TrimSpace(raw)
			if lhs, rhs, ok := strings.Cut(step, "=>"); ok {
				for _, tok := range []string{strings.TrimSpace(lhs), strings.TrimSpace(rhs)} {
					if strings.HasPrefix(tok, "EVT-") {
						evts[tok] = true
					}
				}
			} else if _, rhs, ok := strings.Cut(step, "->"); ok && strings.HasPrefix(strings.TrimSpace(rhs), "IF-") {
				ifs[strings.TrimSpace(rhs)] = true
			}
		}
	}
	for _, e := range s.Project.ByKind["EXT"] {
		if strings.HasPrefix(e.File, "docs/architecture/") && e.Fields["Status"] != "Removed" {
			for _, id := range e.List("Interface") {
				exts[id] = true
			}
		}
	}
	return ifs, evts, exts
}

func buildRemovedCases(s *workspace.Snapshot) map[string]bool {
	out := map[string]bool{}
	if s.Project == nil {
		return out
	}
	curRel := currentRelease(s)
	replaced, removedACs := map[string]bool{}, map[string]bool{}
	for _, kind := range []string{"FR", "NFR"} {
		for _, req := range s.Project.ByKind[kind] {
			if req.Fields["Status"] != "Active" {
				continue
			}
			if rel, err := strconv.Atoi(strings.TrimSpace(req.Fields["Release"])); err != nil || curRel <= 0 || rel <= curRel {
				for _, id := range req.List("Replaces") {
					replaced[id] = true
				}
			}
		}
	}
	for _, kind := range []string{"FR", "NFR"} {
		for _, req := range s.Project.ByKind[kind] {
			reqRemoved := req.Fields["Status"] == "Removed" || replaced[req.ID]
			for _, item := range req.Items {
				if reqRemoved || strings.HasPrefix(strings.TrimSpace(item.Text), "Removed") || replaced[item.ID] {
					removedACs[item.ID] = true
				}
			}
		}
	}
	for id, c := range s.Project.Cases {
		req := s.Project.ByID[c.Req]
		if strings.HasPrefix(strings.TrimSpace(c.Text), "Removed") || removedACs[c.AC] || replaced[c.Req] || (req != nil && req.Fields["Status"] == "Removed") {
			out[id] = true
		}
	}
	return out
}

func scanUnusedDeps(s *workspace.Snapshot) []PruneCandidate {
	if s.Project == nil || len(s.Project.Dependencies) == 0 {
		return nil
	}
	present, ecoSeen := map[string]bool{}, map[string]bool{}
	_ = filepath.WalkDir(s.Root, func(p string, d fs.DirEntry, err error) error {
		rel, rerr := filepath.Rel(s.Root, p)
		if err != nil || rerr != nil || rel == "." {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == ".harness" || d.Name() == "testdata" || (s.Ignore != nil && s.Ignore.Ignored(rel, true)) {
				return filepath.SkipDir
			}
			return nil
		}
		if isTestdataPath(rel) || (s.Ignore != nil && s.Ignore.Ignored(rel, false)) {
			return nil
		}
		m, ok := lang.ManifesterFor(rel)
		if !ok {
			return nil
		}
		src, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		for _, eco := range m.Ecosystems() {
			ecoSeen[eco] = true
		}
		for _, dep := range m.Dependencies(rel, src) {
			if !dep.Indirect {
				present[dep.Ecosystem+" "+dep.Name] = true
			}
		}
		return nil
	})
	var out []PruneCandidate
	for _, w := range s.Project.Dependencies {
		eco, pkg := strings.TrimSpace(w.Ecosystem), strings.TrimSpace(w.Package)
		if eco != "" && pkg != "" && ecoSeen[eco] && !present[eco+" "+pkg] {
			out = append(out, PruneCandidate{
				Category: "unused-dep", File: w.File, Line: w.Line, Ref: pkg,
				Reason: fmt.Sprintf("依赖白名单登记了 %s（%s），但对应生态清单已无该直接依赖", pkg, eco),
				Action: "确认已移除该依赖后从 docs/dependencies.md 清理对应白名单条目",
			})
		}
	}
	return out
}

func currentRelease(s *workspace.Snapshot) int {
	if idx := s.Doc(workspace.PRDIndex); idx != nil {
		n, _ := strconv.Atoi(strings.TrimSpace(idx.Header["Current-Release"]))
		return n
	}
	return 0
}

func isFutureOnlyCovers(s *workspace.Snapshot, covers []string) bool {
	cur := currentRelease(s)
	if cur <= 0 || len(covers) == 0 || s.Project == nil {
		return false
	}
	return !slices.ContainsFunc(covers, func(id string) bool {
		ent := s.Project.ByID[id]
		if ent == nil {
			return true
		}
		rel, err := strconv.Atoi(strings.TrimSpace(ent.Fields["Release"]))
		return err != nil || rel <= cur
	})
}

func isTestdataPath(rel string) bool { return slices.Contains(strings.Split(rel, "/"), "testdata") }
func isEntryModuleMeta(title string, paths []string) bool {
	return strings.Contains(strings.ToLower(title), "cli") || strings.Contains(title, "入口") ||
		slices.ContainsFunc(paths, func(p string) bool { return strings.HasPrefix(p, "cmd/") || strings.Contains(p, "/cmd/") })
}
func isPackageMain(src []byte) bool {
	for _, line := range strings.Split(string(src), "\n") {
		if t := strings.TrimSpace(line); t != "" && !strings.HasPrefix(t, "//") {
			return t == "package main" || strings.HasPrefix(t, "package main ")
		}
	}
	return false
}
