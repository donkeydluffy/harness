package preview

import (
	"fmt"
	"html"
	"sort"
	"strings"
)

type graphNode struct {
	ID       string
	Title    string
	Subtitle string
	State    string // approved, unapproved, invalidated
}

type graphEdge struct {
	From string
	To   string
	Kind string // normal, added, removed
}

type point struct{ x, y int }

const (
	nodeW  = 176
	nodeH  = 58
	colGap = 24
	rowGap = 48
	padXY  = 24
)

// renderDAGSVG 将有向图按拓扑分层自绘为自包含交互式 SVG（无外部依赖）。
func renderDAGSVG(nodes []graphNode, edges []graphEdge, emptyMsg string) string {
	if len(nodes) == 0 {
		return fmt.Sprintf(`<svg viewBox="0 0 480 96" class="dag-svg"><text x="24" y="54" fill="#64748b" font-size="14">%s</text></svg>`, html.EscapeString(emptyMsg))
	}
	exists := map[string]bool{}
	for _, n := range nodes {
		exists[n.ID] = true
	}
	adj := map[string][]string{}
	inDeg := map[string]int{}
	for _, e := range edges {
		if exists[e.From] && exists[e.To] && e.From != e.To {
			adj[e.From] = append(adj[e.From], e.To)
			inDeg[e.To]++
		}
	}
	rank := map[string]int{}
	var q []string
	for _, n := range nodes {
		if inDeg[n.ID] == 0 {
			q = append(q, n.ID)
		}
	}
	visited := map[string]bool{}
	for len(q) > 0 {
		u := q[0]
		q = q[1:]
		visited[u] = true
		for _, v := range adj[u] {
			if rank[v] < rank[u]+1 {
				rank[v] = rank[u] + 1
			}
			inDeg[v]--
			if inDeg[v] == 0 {
				q = append(q, v)
			}
		}
	}
	maxRank := 0
	for _, n := range nodes {
		if !visited[n.ID] {
			rank[n.ID] = maxRank + 1
		}
		if rank[n.ID] > maxRank {
			maxRank = rank[n.ID]
		}
	}
	layers := make([][]graphNode, maxRank+1)
	for _, n := range nodes {
		layers[rank[n.ID]] = append(layers[rank[n.ID]], n)
	}
	maxCols := 1
	for i := range layers {
		sort.Slice(layers[i], func(a, b int) bool { return layers[i][a].ID < layers[i][b].ID })
		if len(layers[i]) > maxCols {
			maxCols = len(layers[i])
		}
	}
	width := padXY*2 + maxCols*nodeW + (maxCols-1)*colGap
	height := padXY*2 + len(layers)*nodeH + (len(layers)-1)*rowGap
	pos := map[string]point{}
	for r, row := range layers {
		rowW := len(row)*nodeW + (len(row)-1)*colGap
		startX := (width - rowW) / 2
		y := padXY + r*(nodeH+rowGap)
		for c, n := range row {
			pos[n.ID] = point{x: startX + c*(nodeW+colGap), y: y}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg viewBox="0 0 %d %d" width="%d" height="%d" class="dag-svg">`, width, height, width, height)
	b.WriteString(`<defs>` +
		`<marker id="arr-normal" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#707070"/></marker>` +
		`<marker id="arr-added" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#10b981"/></marker>` +
		`<marker id="arr-removed" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#e11d48"/></marker>` +
		`</defs>`)
	for _, e := range edges {
		p1, ok1 := pos[e.From]
		p2, ok2 := pos[e.To]
		if !ok1 || !ok2 {
			continue
		}
		x1, y1 := p1.x+nodeW/2, p1.y+nodeH
		x2, y2 := p2.x+nodeW/2, p2.y
		midY := (y1 + y2) / 2
		stroke, dash, marker := "#707070", ` stroke-dasharray="5,3"`, "arr-normal"
		switch e.Kind {
		case "added":
			stroke, dash, marker = "#10b981", "", "arr-added"
		case "removed":
			stroke, dash, marker = "#e11d48", ` stroke-dasharray="5,4"`, "arr-removed"
		}
		fmt.Fprintf(&b, `<path class="graph-edge edge-%s" data-from="%s" data-to="%s" d="M%d %d C%d %d, %d %d, %d %d" fill="none" stroke="%s" stroke-width="1.6"%s marker-end="url(#%s)"><title>%s → %s (%s)</title></path>`,
			e.Kind, html.EscapeString(e.From), html.EscapeString(e.To), x1, y1, x1, midY, x2, midY, x2, y2, stroke, dash, marker,
			html.EscapeString(e.From), html.EscapeString(e.To), e.Kind)
	}
	for _, n := range nodes {
		p := pos[n.ID]
		stroke, fill, badge := c4CompStroke, c4CompFill, "#10b981"
		switch n.State {
		case "unapproved":
			stroke, badge = "#d97706", "#f59e0b"
		case "invalidated":
			stroke, badge = "#e11d48", "#e11d48"
		}
		fmt.Fprintf(&b, `<g class="graph-node node-%s" data-node-id="%s" data-state="%s" transform="translate(%d,%d)">`,
			html.EscapeString(n.State), html.EscapeString(n.ID), html.EscapeString(n.State), p.x, p.y)
		fmt.Fprintf(&b, `<rect width="%d" height="%d" rx="7" fill="%s" stroke="%s" stroke-width="1.6"/>`, nodeW, nodeH, fill, stroke)
		fmt.Fprintf(&b, `<circle cx="%d" cy="13" r="4.5" fill="%s" stroke="#fff" stroke-width="1.2"/>`, nodeW-13, badge)
		fmt.Fprintf(&b, `<text x="12" y="21" font-size="12" font-weight="700" fill="#0f172a">%s</text>`, html.EscapeString(trimText(n.ID+" "+n.Title, 20)))
		fmt.Fprintf(&b, `<text x="12" y="41" font-size="10.5" fill="#1e3a5f">%s</text></g>`, html.EscapeString(trimText(n.Subtitle, 24)))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func trimText(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max-1]) + "…"
}
