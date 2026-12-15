package preview

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type c4Info struct {
	L1      string `json:"l1"`
	L2      string `json:"l2"`
	Summary string `json:"summary"`
}

type depCall struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

type modNode struct {
	ID          string               `json:"id"`
	Title       string               `json:"title"`
	Desc        string               `json:"desc"`
	Resp        string               `json:"resp"`
	NonResp     []string             `json:"nonResp"`
	Status      string               `json:"status"`
	Core        bool                 `json:"core"`
	Coverage    string               `json:"coverage"`
	Owner       string               `json:"owner"`
	Paths       []string             `json:"paths"`
	Public      []string             `json:"public"`
	Depends     []string             `json:"depends"`
	Callers     []string             `json:"callers"`
	DepCalls    map[string][]depCall `json:"depCalls"`
	AddedDeps   []string             `json:"addedDeps"`
	RemovedDeps []string             `json:"removedDeps"`
	Interfaces  []string             `json:"interfaces"`
	Covers      []string             `json:"covers"`
	FanOut      int                  `json:"fanOut"`
	FanIn       int                  `json:"fanIn"`
	Instability float64              `json:"instability"`
	State       string               `json:"state"`
	Cause       string               `json:"cause"`
	Diff        []string             `json:"diff"`
}

type ifCard struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Desc      string   `json:"desc"`
	Module    string   `json:"module"`
	Covers    []string `json:"covers"`
	Signature string   `json:"signature"`
	State     string   `json:"state"`
	Breaking  bool     `json:"breaking"`
	Diff      []string `json:"diff"`
}

type flowCard struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Covers    []string `json:"covers"`
	Steps     []string `json:"steps"`
	StepsText string   `json:"stepsText"`
	State     string   `json:"state"`
}

type extCard struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Status    string   `json:"status"`
	Interface string   `json:"interface"`
	Paths     []string `json:"paths"`
	Closed    []string `json:"closed"`
	Relates   string   `json:"relates"`
	State     string   `json:"state"`
}

type adrCard struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Status  string   `json:"status"`
	Relates []string `json:"relates"`
	State   string   `json:"state"`
	Diff    []string `json:"diff"`
}

type archView struct {
	ProjectName  string
	InitialLevel string
	InitialFocus string
	C4           c4Info
	Layers       []c4Layer
	Modules      []modNode
	Interfaces   []ifCard
	Flows        []flowCard
	Exts         []extCard
	ADRs         []adrCard
	C4L1SVG      template.HTML
	C4L2SVG      template.HTML
	GraphSVG     template.HTML
}

func buildArchView(root string, s *workspace.Snapshot, states map[string]approval.Status, pending map[string]approval.Pending, target string) archView {
	v := archView{
		ProjectName:  extractProjectName(s),
		InitialLevel: initialC4Level(target),
		InitialFocus: initialC4Focus(target),
		C4:           extractC4(s),
	}
	breakingSet := breakingChanges(s)
	ifByID := map[string]ifCard{}
	for _, e := range s.Project.ByKind["IF"] {
		sig := ""
		if len(e.Code) > 0 {
			sig = strings.TrimSpace(e.Code[0].Text)
		}
		var diff []string
		if p, ok := pending[e.ID]; ok {
			diff = simpleDiff(p.Before, p.Unit.Text)
		}
		ic := ifCard{
			ID: e.ID, Title: e.Title, Desc: extractIFDesc(e, sig),
			Module: e.Fields["Module"], Covers: e.List("Covers"),
			Signature: sig, State: stateString(states[e.ID].State),
			Breaking: breakingSet[e.ID], Diff: diff,
		}
		v.Interfaces = append(v.Interfaces, ic)
		ifByID[ic.ID] = ic
	}
	for _, e := range s.Project.ByKind["FLOW"] {
		steps := e.List("Steps")
		v.Flows = append(v.Flows, flowCard{
			ID: e.ID, Title: e.Title, Covers: e.List("Covers"),
			Steps: steps, StepsText: strings.Join(steps, " → "),
			State: stateString(states[e.ID].State),
		})
	}
	for _, e := range s.Project.ByKind["EXT"] {
		v.Exts = append(v.Exts, extCard{
			ID: e.ID, Title: e.Title, Status: e.Fields["Status"],
			Interface: e.Fields["Interface"], Paths: e.List("Paths"),
			Closed: e.List("Closed"), Relates: e.Fields["Relates"],
			State: stateString(states[e.ID].State),
		})
	}
	for _, e := range s.Project.ByKind["ADR"] {
		var diff []string
		if p, ok := pending[e.ID]; ok {
			diff = simpleDiff(p.Before, p.Unit.Text)
		}
		v.ADRs = append(v.ADRs, adrCard{
			ID: e.ID, Title: e.Title, Status: e.Fields["Status"],
			Relates: e.List("Relates"), State: stateString(states[e.ID].State), Diff: diff,
		})
	}

	flowCalls := collectFlowCalls(v.Flows, ifByID)
	modResp, modNonResp := extractModDocs(s)

	mods := s.Project.ByKind["MOD"]
	fanIn := map[string]int{}
	callers := map[string][]string{}
	modIfs := map[string][]string{}
	modTitle := map[string]string{}
	for _, m := range mods {
		modIfs[m.ID] = m.List("Interfaces")
		modTitle[m.ID] = m.Title
		for _, dep := range m.List("Depends") {
			fanIn[dep]++
			callers[dep] = append(callers[dep], m.ID)
		}
	}
	var gNodes []graphNode
	var gEdges []graphEdge
	for _, m := range mods {
		deps := m.List("Depends")
		fi, fo := fanIn[m.ID], len(deps)
		inst := 0.0
		if fi+fo > 0 {
			inst = float64(fo) / float64(fi+fo)
		}
		st := states[m.ID]
		stStr := stateString(st.State)
		var diff, addedDeps, removedDeps []string
		var beforeDeps map[string]bool
		if p, ok := pending[m.ID]; ok {
			diff = simpleDiff(p.Before, p.Unit.Text)
			beforeDeps = parseDependsFromText(p.Before)
		}
		curSet := map[string]bool{}
		for _, dep := range deps {
			curSet[dep] = true
			kind := "normal"
			if beforeDeps != nil && !beforeDeps[dep] {
				kind = "added"
				addedDeps = append(addedDeps, dep)
			}
			gEdges = append(gEdges, graphEdge{From: m.ID, To: dep, Kind: kind})
		}
		for old := range beforeDeps {
			if !curSet[old] {
				removedDeps = append(removedDeps, old)
				gEdges = append(gEdges, graphEdge{From: m.ID, To: old, Kind: "removed"})
			}
		}
		sort.Strings(callers[m.ID])
		sort.Strings(removedDeps)
		summary := entitySummary(m.Raw)
		resp := modResp[m.ID]
		if resp == "" {
			resp = summary
		}
		nonResp := modNonResp[m.ID]
		if len(nonResp) == 0 {
			nonResp = defaultNonResp(fi, fo)
		}
		paths := m.List("Paths")
		depCalls := buildDepCalls(root, m.ID, paths, deps, flowCalls, modIfs, modTitle, ifByID)
		mn := modNode{
			ID: m.ID, Title: m.Title, Desc: summary, Resp: resp, NonResp: nonResp,
			Status: m.Fields["Status"], Core: strings.EqualFold(m.Fields["Core"], "true"),
			Coverage: m.Fields["Coverage"], Owner: m.Fields["Owner"],
			Paths: paths, Public: m.List("Public"),
			Depends: deps, Callers: callers[m.ID], DepCalls: depCalls,
			AddedDeps: addedDeps, RemovedDeps: removedDeps,
			Interfaces: m.List("Interfaces"), Covers: m.List("Covers"),
			FanOut: fo, FanIn: fi, Instability: inst,
			State: stStr, Cause: strings.Join(st.Cause, ", "), Diff: diff,
		}
		v.Modules = append(v.Modules, mn)
		sub := fmt.Sprintf("out:%d in:%d I:%.2f", fo, fi, inst)
		if mn.Core {
			sub = "CORE · " + sub
		}
		gNodes = append(gNodes, graphNode{ID: m.ID, Title: m.Title, Subtitle: sub, State: stStr})
	}
	v.GraphSVG = template.HTML(renderDAGSVG(gNodes, gEdges, "暂无模块依赖"))
	v.C4.Summary = fmt.Sprintf("模块 %d · 接口 %d · 流程 %d · 扩展点 %d · ADR %d",
		len(v.Modules), len(v.Interfaces), len(v.Flows), len(v.Exts), len(v.ADRs))
	v.Layers = extractC4Layers(s, v.Modules)
	v.C4L1SVG = template.HTML(renderC4L1SVG(s, v, len(pending)))
	v.C4L2SVG = template.HTML(renderC4L2SVG(s, v))
	return v
}

var (
	modFileIDRe = regexp.MustCompile(`MOD-\d+`)
	ifIDOnlyRe  = regexp.MustCompile(`^IF-\d+$`)
)

func extractIFDesc(e *model.Entity, sig string) string {
	for _, l := range strings.Split(sig, "\n") {
		t := strings.TrimSpace(l)
		if c, ok := strings.CutPrefix(t, "//"); ok {
			c = strings.TrimSpace(c)
			if c != "" && !ifIDOnlyRe.MatchString(c) {
				return trimText(c, 96)
			}
		}
	}
	if sum := entitySummary(e.Raw); sum != "" {
		return sum
	}
	return e.Title
}

func extractModDocs(s *workspace.Snapshot) (map[string]string, map[string][]string) {
	respMap, nonMap := map[string]string{}, map[string][]string{}
	negKeys := []string{"不修改", "不写", "不依赖", "不读", "不含", "只读", "只处理", "禁止", "不包含", "不直接"}
	for _, d := range s.Project.Docs {
		if !strings.HasPrefix(d.Path, "docs/architecture/modules/") {
			continue
		}
		mid := modFileIDRe.FindString(filepath.Base(d.Path))
		if mid == "" {
			continue
		}
		inSec := false
		var lines []string
		for _, raw := range d.Lines {
			t := strings.TrimSpace(raw)
			if strings.HasPrefix(t, "## ") {
				if inSec {
					break
				}
				if strings.Contains(t, "职责") {
					inSec = true
				}
				continue
			}
			if inSec && t != "" {
				lines = append(lines, t)
			}
		}
		if len(lines) == 0 {
			continue
		}
		full := strings.Join(lines, " ")
		respMap[mid] = trimText(full, 180)
		var nr []string
		for _, sent := range strings.FieldsFunc(full, func(r rune) bool { return r == '。' || r == '；' }) {
			st := strings.TrimSpace(sent)
			for _, k := range negKeys {
				if strings.Contains(st, k) {
					nr = append(nr, st)
					break
				}
			}
			if len(nr) >= 3 {
				break
			}
		}
		if len(nr) > 0 {
			nonMap[mid] = nr
		}
	}
	return respMap, nonMap
}

func defaultNonResp(fanIn, fanOut int) []string {
	if fanOut == 0 {
		return []string{"不依赖任何其他内部模块（Tier 0 基础层约束，I=0.00）", "不承担跨模块用例编排或 CLI 交互"}
	}
	if fanIn == 0 {
		return []string{"不被其他内部模块反向依赖（Tier 4 入口层约束）", "不直接实现底层规则校验或解析算法"}
	}
	return []string{"不反向依赖上层入口与编排模块（严守单向无环分层）", "不绕过导出接口访问其他模块私有实现"}
}

func collectFlowCalls(flows []flowCard, ifByID map[string]ifCard) map[string]map[string]map[string]string {
	out := map[string]map[string]map[string]string{}
	for _, fl := range flows {
		for _, st := range fl.Steps {
			caller, iface, ok := strings.Cut(st, "->")
			if !ok {
				continue
			}
			caller, iface = strings.TrimSpace(caller), strings.TrimSpace(iface)
			ic, ok := ifByID[iface]
			if !ok || ic.Module == "" || ic.Module == caller {
				continue
			}
			if out[caller] == nil {
				out[caller] = map[string]map[string]string{}
			}
			if out[caller][ic.Module] == nil {
				out[caller][ic.Module] = map[string]string{}
			}
			out[caller][ic.Module][iface] = fmt.Sprintf("%s（%s）", ic.Title, fl.ID)
		}
	}
	return out
}

func buildDepCalls(root, mid string, paths, deps []string, flowCalls map[string]map[string]map[string]string, modIfs map[string][]string, modTitle map[string]string, ifByID map[string]ifCard) map[string][]depCall {
	if len(deps) == 0 {
		return nil
	}
	src := readModuleGoSource(root, paths)
	out := map[string][]depCall{}
	for _, dep := range deps {
		reasons := map[string]string{}
		for iid, r := range flowCalls[mid][dep] {
			reasons[iid] = r
		}
		for _, iid := range modIfs[dep] {
			if _, ok := reasons[iid]; ok {
				continue
			}
			ic, ok := ifByID[iid]
			if !ok {
				continue
			}
			sym := strings.Fields(ic.Title)
			if len(sym) > 0 && src != "" && strings.Contains(src, sym[0]) {
				reasons[iid] = ic.Title
			}
		}
		var calls []depCall
		if len(reasons) > 0 {
			ids := make([]string, 0, len(reasons))
			for k := range reasons {
				ids = append(ids, k)
			}
			sort.Strings(ids)
			for _, k := range ids {
				calls = append(calls, depCall{ID: k, Reason: reasons[k]})
			}
		} else if ifs := modIfs[dep]; len(ifs) > 0 {
			for i, iid := range ifs {
				if i >= 2 {
					break
				}
				calls = append(calls, depCall{ID: iid, Reason: ifByID[iid].Title})
			}
		} else {
			calls = append(calls, depCall{ID: dep, Reason: modTitle[dep]})
		}
		out[dep] = calls
	}
	return out
}

func readModuleGoSource(root string, paths []string) string {
	if root == "" || len(paths) == 0 {
		return ""
	}
	dir := strings.TrimRight(strings.TrimSuffix(paths[0], "**"), "/")
	if dir == "" {
		return ""
	}
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	if err != nil {
		return ""
	}
	var b strings.Builder
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		if raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(dir), e.Name())); err == nil {
			b.Write(raw)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func initialC4Level(target string) string {
	t := strings.TrimSpace(target)
	low := strings.ToLower(t)
	switch {
	case strings.HasPrefix(t, "IF-"):
		return "l4"
	case strings.HasPrefix(t, "MOD-") || strings.HasPrefix(t, "FLOW-") || strings.HasPrefix(t, "EXT-"):
		return "l3"
	case strings.HasPrefix(t, "EVT-") || strings.Contains(low, "overview.md") || strings.Contains(low, "events.md"):
		return "l2"
	default:
		return "l1"
	}
}

func initialC4Focus(target string) string {
	t := strings.TrimSpace(target)
	for _, p := range []string{"MOD-", "IF-", "EVT-", "FLOW-", "EXT-"} {
		if strings.HasPrefix(t, p) {
			return t
		}
	}
	return ""
}

func entitySummary(raw string) string {
	blank := false
	for _, l := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(l)
		if t == "" {
			blank = true
			continue
		}
		if blank && !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "```") {
			return trimText(t, 72)
		}
	}
	return ""
}

func extractC4(s *workspace.Snapshot) c4Info {
	info := c4Info{L1: "未声明 C4 L1 系统上下文", L2: "未声明 C4 L2 容器边界"}
	d := s.Doc("docs/architecture/overview.md")
	if d == nil {
		return info
	}
	for _, l := range d.Lines {
		t := strings.TrimSpace(l)
		if (strings.Contains(t, "C4-1") || strings.Contains(t, "L1")) && (strings.Contains(t, "上下文") || strings.Contains(t, "Context")) {
			info.L1 = strings.TrimLeft(t, "-* ")
		} else if (strings.Contains(t, "C4-2") || strings.Contains(t, "L2")) && (strings.Contains(t, "容器") || strings.Contains(t, "Container")) {
			info.L2 = strings.TrimLeft(t, "-* ")
		}
	}
	return info
}

func breakingChanges(s *workspace.Snapshot) map[string]bool {
	out := map[string]bool{}
	for _, c := range s.Project.Changes {
		if strings.HasPrefix(strings.TrimSpace(c.Note), "Breaking:") {
			for _, id := range c.Targets {
				out[id] = true
			}
		}
	}
	return out
}

func parseDependsFromText(text string) map[string]bool {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	out := map[string]bool{}
	for _, l := range strings.Split(text, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), "- Depends:"); ok {
			for _, dep := range model.SplitList(v) {
				out[dep] = true
			}
		}
	}
	return out
}

func stateString(st approval.State) string {
	if st == "" {
		return string(approval.Unapproved)
	}
	return string(st)
}

func simpleDiff(before, after string) []string {
	if before == "" {
		lines := strings.Split(after, "\n")
		out := make([]string, 0, len(lines))
		for _, l := range lines {
			out = append(out, "+ "+l)
		}
		return out
	}
	oldSet, newSet := map[string]bool{}, map[string]bool{}
	oldLines, newLines := strings.Split(before, "\n"), strings.Split(after, "\n")
	for _, l := range oldLines {
		oldSet[l] = true
	}
	for _, l := range newLines {
		newSet[l] = true
	}
	var out []string
	for _, l := range oldLines {
		if !newSet[l] {
			out = append(out, "- "+l)
		}
	}
	for _, l := range newLines {
		if !oldSet[l] {
			out = append(out, "+ "+l)
		}
	}
	sort.Strings(out)
	return out
}
