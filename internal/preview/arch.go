package preview

import (
	"fmt"
	"html/template"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type c4Info struct {
	L1      string
	L2      string
	Summary string
}

type modNode struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Status      string   `json:"status"`
	Core        bool     `json:"core"`
	Coverage    string   `json:"coverage"`
	Owner       string   `json:"owner"`
	Paths       []string `json:"paths"`
	Public      []string `json:"public"`
	Depends     []string `json:"depends"`
	Interfaces  []string `json:"interfaces"`
	Covers      []string `json:"covers"`
	FanOut      int      `json:"fanOut"`
	FanIn       int      `json:"fanIn"`
	Instability float64  `json:"instability"`
	State       string   `json:"state"`
	Cause       string   `json:"cause"`
	Diff        []string `json:"diff"`
}

type ifCard struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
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
	C4         c4Info
	Modules    []modNode
	Interfaces []ifCard
	Flows      []flowCard
	Exts       []extCard
	ADRs       []adrCard
	GraphSVG   template.HTML
}

func buildArchView(s *workspace.Snapshot, states map[string]approval.Status, pending map[string]approval.Pending) archView {
	v := archView{C4: extractC4(s)}
	mods := s.Project.ByKind["MOD"]
	fanIn := map[string]int{}
	for _, m := range mods {
		for _, dep := range m.List("Depends") {
			fanIn[dep]++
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
		var diff []string
		var beforeDeps map[string]bool
		if p, ok := pending[m.ID]; ok {
			diff = simpleDiff(p.Before, p.Unit.Text)
			beforeDeps = parseDependsFromText(p.Before)
		}
		mn := modNode{
			ID: m.ID, Title: m.Title, Status: m.Fields["Status"],
			Core: strings.EqualFold(m.Fields["Core"], "true"), Coverage: m.Fields["Coverage"],
			Owner: m.Fields["Owner"], Paths: m.List("Paths"), Public: m.List("Public"),
			Depends: deps, Interfaces: m.List("Interfaces"), Covers: m.List("Covers"),
			FanOut: fo, FanIn: fi, Instability: inst,
			State: stStr, Cause: strings.Join(st.Cause, ", "), Diff: diff,
		}
		v.Modules = append(v.Modules, mn)
		sub := fmt.Sprintf("out:%d in:%d I:%.2f", fo, fi, inst)
		if mn.Core {
			sub = "CORE · " + sub
		}
		gNodes = append(gNodes, graphNode{ID: m.ID, Title: m.Title, Subtitle: sub, State: stStr})
		curSet := map[string]bool{}
		for _, dep := range deps {
			curSet[dep] = true
			kind := "normal"
			if beforeDeps != nil && !beforeDeps[dep] {
				kind = "added"
			}
			gEdges = append(gEdges, graphEdge{From: m.ID, To: dep, Kind: kind})
		}
		for old := range beforeDeps {
			if !curSet[old] {
				gEdges = append(gEdges, graphEdge{From: m.ID, To: old, Kind: "removed"})
			}
		}
	}
	v.GraphSVG = template.HTML(renderDAGSVG(gNodes, gEdges, "暂无模块依赖"))

	breakingSet := breakingChanges(s)
	for _, e := range s.Project.ByKind["IF"] {
		sig := ""
		if len(e.Code) > 0 {
			sig = strings.TrimSpace(e.Code[0].Text)
		}
		var diff []string
		if p, ok := pending[e.ID]; ok {
			diff = simpleDiff(p.Before, p.Unit.Text)
		}
		v.Interfaces = append(v.Interfaces, ifCard{
			ID: e.ID, Title: e.Title, Module: e.Fields["Module"], Covers: e.List("Covers"),
			Signature: sig, State: stateString(states[e.ID].State),
			Breaking: breakingSet[e.ID], Diff: diff,
		})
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
	v.C4.Summary = fmt.Sprintf("模块 %d · 接口 %d · 流程 %d · 扩展点 %d · ADR %d",
		len(v.Modules), len(v.Interfaces), len(v.Flows), len(v.Exts), len(v.ADRs))
	return v
}

func extractC4(s *workspace.Snapshot) c4Info {
	info := c4Info{L1: "未声明 L1 系统上下文", L2: "未声明 L2 容器边界"}
	d := s.Doc("docs/architecture/overview.md")
	if d == nil {
		return info
	}
	for _, l := range d.Lines {
		t := strings.TrimSpace(l)
		if strings.Contains(t, "L1") && (strings.Contains(t, "上下文") || strings.Contains(t, "Context")) {
			info.L1 = strings.TrimLeft(t, "-* ")
		} else if strings.Contains(t, "L2") && (strings.Contains(t, "容器") || strings.Contains(t, "Container")) {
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
