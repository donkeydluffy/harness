package preview

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/design"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type taskNode struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Status  string   `json:"status"`
	Kind    string   `json:"kind"`
	Covers  []string `json:"covers"`
	Design  []string `json:"design"`
	Scope   []string `json:"scope"`
	Depends []string `json:"depends"`
	State   string   `json:"state"`
	Cause   string   `json:"cause"`
	Diff    []string `json:"diff"`
}

type taskView struct {
	Items          []taskNode
	ActiveCount    int
	TotalCount     int
	GraphSVG       template.HTML
	ActiveGraphSVG template.HTML
}

type prdItem struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Title      string   `json:"title"`
	Release    string   `json:"release"`
	Priority   string   `json:"priority"`
	Status     string   `json:"status"`
	Downstream []string `json:"downstream"`
	State      string   `json:"state"`
	Cause      string   `json:"cause"`
	Diff       []string `json:"diff"`
}

type prdView struct {
	Items    []prdItem
	GraphSVG template.HTML
}

type tokenItem struct {
	Path  string
	Type  string
	Value string
	Dark  string
}

type contrastCard struct {
	FgPath, BgPath string
	FgVal, BgVal   string
	DarkFg, DarkBg string
	Large          bool
	Ratio          string
	DarkRatio      string
	Pass           bool
	DarkPass       bool
	HasDark        bool
}

type uiView struct {
	Enabled   bool
	Colors    []tokenItem
	Scales    []tokenItem
	Contrasts []contrastCard
}

func buildTaskView(s *workspace.Snapshot, states map[string]approval.Status, pending map[string]approval.Pending) taskView {
	var v taskView
	var nodes []graphNode
	var edges []graphEdge
	for _, t := range s.Project.ByKind["T"] {
		st := states[t.ID]
		stStr := stateString(st.State)
		var diff []string
		if p, ok := pending[t.ID]; ok {
			diff = simpleDiff(p.Before, p.Unit.Text)
			if p.TextMissing {
				diff = append([]string{"缺少旧文本基线，以下差异仅作参考"}, diff...)
			}
		}
		deps := t.List("Depends")
		kind := t.Fields["Kind"]
		if kind == "" {
			kind = "feature"
		}
		v.Items = append(v.Items, taskNode{
			ID: t.ID, Title: t.Title, Status: t.Fields["Status"], Kind: kind,
			Covers: t.List("Covers"), Design: t.List("Design"), Scope: t.List("Scope"),
			Depends: deps, State: stStr, Cause: strings.Join(st.Cause, ", "), Diff: diff,
		})
		sub := fmt.Sprintf("%s · %s", t.Fields["Status"], kind)
		nodes = append(nodes, graphNode{ID: t.ID, Title: t.Title, Subtitle: sub, State: stStr})
		for _, dep := range deps {
			edges = append(edges, graphEdge{From: dep, To: t.ID, Kind: "normal"})
		}
	}
	v.TotalCount = len(v.Items)
	v.GraphSVG = template.HTML(renderDAGSVG(nodes, edges, "暂无任务"))
	// 默认只展示活跃/待批准任务及其直接前置依赖（或最近 14 条），避免数百个历史 Done 任务把图挤爆
	if len(nodes) <= 20 {
		v.ActiveCount = len(nodes)
		v.ActiveGraphSVG = v.GraphSVG
	} else {
		keep := map[string]bool{}
		byID := map[string]taskNode{}
		for _, it := range v.Items {
			byID[it.ID] = it
			if it.Status != "Done" || it.State != string(approval.Approved) {
				keep[it.ID] = true
				for _, d := range it.Depends {
					keep[d] = true
				}
			}
		}
		if len(keep) < 6 {
			start := len(v.Items) - 12
			if start < 0 {
				start = 0
			}
			for _, it := range v.Items[start:] {
				keep[it.ID] = true
			}
		}
		var subNodes []graphNode
		var subEdges []graphEdge
		for _, n := range nodes {
			if keep[n.ID] {
				subNodes = append(subNodes, n)
			}
		}
		for _, e := range edges {
			if keep[e.From] && keep[e.To] {
				subEdges = append(subEdges, e)
			}
		}
		v.ActiveCount = len(subNodes)
		v.ActiveGraphSVG = template.HTML(renderDAGSVG(subNodes, subEdges, "暂无活跃任务"))
	}
	return v
}

func buildPRDView(s *workspace.Snapshot, states map[string]approval.Status, pending map[string]approval.Pending) prdView {
	down := map[string][]string{}
	addDown := func(reqID, elemID string) {
		if reqID == "" || elemID == "" {
			return
		}
		down[reqID] = append(down[reqID], elemID)
	}
	for _, kind := range []string{"MOD", "IF", "EVT", "FLOW", "EXT", "ADR", "T"} {
		for _, e := range s.Project.ByKind[kind] {
			if st := e.Fields["Status"]; st == "Removed" || st == "Superseded" {
				continue
			}
			for _, ref := range append(e.List("Covers"), e.List("Relates")...) {
				addDown(ref, e.ID)
			}
		}
	}
	var v prdView
	var nodes []graphNode
	var edges []graphEdge
	addedDown := map[string]bool{}
	for _, kind := range []string{"FR", "NFR"} {
		for _, req := range s.Project.ByKind[kind] {
			if req.Fields["Status"] == "Removed" {
				continue
			}
			ds := uniqueSorted(down[req.ID])
			st := states[req.ID]
			stStr := stateString(st.State)
			var diff []string
			if p, ok := pending[req.ID]; ok {
				diff = simpleDiff(p.Before, p.Unit.Text)
				if p.TextMissing {
					diff = append([]string{"缺少旧文本基线，以下差异仅作参考"}, diff...)
				}
			}
			v.Items = append(v.Items, prdItem{
				ID: req.ID, Kind: req.Kind, Title: req.Title,
				Release: req.Fields["Release"], Priority: req.Fields["Priority"],
				Status: req.Fields["Status"], Downstream: ds,
				State: stStr, Cause: strings.Join(st.Cause, ", "), Diff: diff,
			})
			// 图上聚焦待批准/失效需求或全部需求（最多展示 24 条以保持清晰）
			if len(pending) == 0 || pending[req.ID].Unit.ID != "" || stStr != string(approval.Approved) || len(nodes) < 12 {
				nodes = append(nodes, graphNode{
					ID: req.ID, Title: req.Title,
					Subtitle: fmt.Sprintf("R%s · 下游 %d", req.Fields["Release"], len(ds)), State: stStr,
				})
				for _, dID := range ds {
					if !addedDown[dID] {
						addedDown[dID] = true
						dTitle := dID
						if de := s.Project.ByID[dID]; de != nil {
							dTitle = de.Title
						}
						nodes = append(nodes, graphNode{ID: dID, Title: dTitle, Subtitle: "下游受影响", State: stateString(states[dID].State)})
					}
					edges = append(edges, graphEdge{From: req.ID, To: dID, Kind: "normal"})
				}
			}
		}
	}
	v.GraphSVG = template.HTML(renderDAGSVG(nodes, edges, "暂无需求追溯关系"))
	return v
}

func buildUIView(root string) uiView {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(design.TokenFile)))
	if err != nil {
		return uiView{Enabled: false}
	}
	toks, errs := design.Parse(raw)
	if len(errs) > 0 || toks == nil {
		return uiView{Enabled: false}
	}
	v := uiView{Enabled: true}
	for _, tk := range toks.List {
		it := tokenItem{Path: tk.Path, Type: tk.Type, Value: tk.Value, Dark: tk.Dark}
		if tk.Type == "color" {
			v.Colors = append(v.Colors, it)
		} else {
			v.Scales = append(v.Scales, it)
		}
	}
	for _, p := range toks.Pairs {
		fg, ok1 := toks.Get(p.Foreground)
		bg, ok2 := toks.Get(p.Background)
		if !ok1 || !ok2 {
			continue
		}
		r, err := design.Ratio(fg.Value, bg.Value)
		need := 4.5
		if p.Large {
			need = 3.0
		}
		card := contrastCard{
			FgPath: p.Foreground, BgPath: p.Background,
			FgVal: fg.Value, BgVal: bg.Value, Large: p.Large,
			Ratio: fmt.Sprintf("%.2f:1", r), Pass: err == nil && r >= need,
		}
		if fg.Dark != "" || bg.Dark != "" {
			df, db := fg.DarkValue(), bg.DarkValue()
			dr, derr := design.Ratio(df, db)
			card.HasDark = true
			card.DarkFg, card.DarkBg = df, db
			card.DarkRatio = fmt.Sprintf("%.2f:1", dr)
			card.DarkPass = derr == nil && dr >= need
		}
		v.Contrasts = append(v.Contrasts, card)
	}
	return v
}

func uniqueSorted(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}
