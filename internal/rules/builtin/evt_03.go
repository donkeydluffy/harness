package builtin

import (
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// evt03：基于领域事件发布/订阅有向图（MOD-a => EVT-n => MOD-b）静态检测跨事件异步逻辑环；
// 若闭环上无任一事件通过 Exempt-Cycle 指向有效已批准 ADR（IF-028），则失败并输出完整环路路径（AC-072-3，ADR-044）。
type evt03 struct{}

func (evt03) ID() string       { return "evt.03" }
func (evt03) Covers() []string { return []string{"AC-072-3"} }
func (evt03) Fix() string {
	return "调整领域事件的发布/订阅关系打断异步闭环，或在闭环上任一事件添加 Exempt-Cycle: <ADR-n> 指向已批准的 ADR 说明幂等与终止条件"
}

type asyncEdge struct {
	to  string
	evt *model.Entity
}

type asyncFrame struct {
	mod string
	via *model.Entity
}

func (evt03) Check(s *workspace.Snapshot) []engine.Violation {
	evts := liveArch(s, "EVT")
	if s.EventsDoc() == nil && len(evts) == 0 {
		return nil
	}
	mods := map[string]*model.Entity{}
	var modIDs []string
	for _, m := range liveArch(s, "MOD") {
		mods[m.ID] = m
		modIDs = append(modIDs, m.ID)
	}
	sort.Strings(modIDs)

	adj := map[string][]asyncEdge{}
	for _, e := range evts {
		if hasApprovedCycleExempt(s, e) {
			continue // 闭环上任一事件已由有效已批准 ADR 豁免时，不构成本规则违规（AC-072-3/B1）
		}
		for _, pub := range e.List("Publisher") {
			if mods[pub] == nil {
				continue
			}
			for _, sub := range e.List("Subscribers") {
				if sub == "External" || mods[sub] == nil {
					continue
				}
				adj[pub] = append(adj[pub], asyncEdge{to: sub, evt: e})
			}
		}
	}
	for id := range adj {
		sort.Slice(adj[id], func(i, j int) bool {
			if adj[id][i].to != adj[id][j].to {
				return adj[id][i].to < adj[id][j].to
			}
			return adj[id][i].evt.ID < adj[id][j].evt.ID
		})
	}

	const (
		white = iota
		grey
		black
	)
	color := map[string]int{}
	seen := map[string]bool{}
	var out []engine.Violation
	var stack []asyncFrame
	var visit func(mod string)
	visit = func(mod string) {
		color[mod] = grey
		for _, edge := range adj[mod] {
			switch color[edge.to] {
			case white:
				stack = append(stack, asyncFrame{mod: edge.to, via: edge.evt})
				visit(edge.to)
				stack = stack[:len(stack)-1]
			case grey:
				nodes, edges := asyncCycleFrom(stack, edge)
				key := formatAsyncCycle(nodes, edges)
				if !seen[key] {
					seen[key] = true
					hint := ""
					for _, ev := range edges {
						if len(ev.List("Exempt-Cycle")) > 0 {
							hint = "（环上声明的 Exempt-Cycle ADR 不存在、已 Superseded 或未批准）"
							break
						}
					}
					out = append(out, at(edges[0], "领域事件异步发布/订阅存在逻辑环：%s%s", key, hint))
				}
			}
		}
		color[mod] = black
	}
	for _, id := range modIDs {
		if color[id] == white && len(adj[id]) > 0 {
			stack = []asyncFrame{{mod: id}}
			visit(id)
		}
	}
	return out
}

func hasApprovedCycleExempt(s *workspace.Snapshot, e *model.Entity) bool {
	for _, ref := range e.List("Exempt-Cycle") {
		adr := s.Project.ByID[ref]
		if adr != nil && adr.Kind == "ADR" && effective(adr) && adrApproved(s, ref) {
			return true
		}
	}
	return false
}

// asyncCycleFrom 从 DFS 栈与回边构造规范旋转后的异步闭环（以最小 (MOD, EVT) 对开头）。
func asyncCycleFrom(stack []asyncFrame, back asyncEdge) ([]string, []*model.Entity) {
	idx := len(stack) - 1
	for idx >= 0 && stack[idx].mod != back.to {
		idx--
	}
	n := len(stack) - idx
	nodes := make([]string, n)
	edges := make([]*model.Entity, n)
	for i := 0; i < n; i++ {
		nodes[i] = stack[idx+i].mod
		if i+1 < n {
			edges[i] = stack[idx+i+1].via
		} else {
			edges[i] = back.evt
		}
	}
	best := 0
	for i := 1; i < n; i++ {
		if nodes[i] < nodes[best] || (nodes[i] == nodes[best] && edges[i].ID < edges[best].ID) {
			best = i
		}
	}
	return append(nodes[best:], nodes[:best]...), append(edges[best:], edges[:best]...)
}

func formatAsyncCycle(nodes []string, edges []*model.Entity) string {
	var b strings.Builder
	for i := range nodes {
		b.WriteString(nodes[i])
		b.WriteString(" => ")
		b.WriteString(edges[i].ID)
		b.WriteString(" => ")
	}
	b.WriteString(nodes[0])
	return b.String()
}
