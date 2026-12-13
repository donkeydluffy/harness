package preview

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// C4 Model 官方推荐配色（Simon Brown / Structurizr 规范）。
const (
	c4PersonFill      = "#08427B"
	c4PersonStroke    = "#073B6F"
	c4SystemFill      = "#1168BD"
	c4SystemStroke    = "#0E5AA7"
	c4ExtFill         = "#999999"
	c4ExtStroke       = "#8A8A8A"
	c4ContainerFill   = "#438DD5"
	c4ContainerStroke = "#3C7FC0"
	c4CompFill        = "#85BBF0"
	c4CompStroke      = "#5D9AD4"
	c4RelStroke       = "#707070"
	c4BoundaryStroke  = "#666666"
)

type c4Layer struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Desc    string   `json:"desc"`
	Modules []string `json:"modules"`
}

var (
	layerHeaderRe = regexp.MustCompile(`^(L\d+\s+\S+)`)
	modIDRe       = regexp.MustCompile(`MOD-\d{2,}`)
)

// extractC4Layers 从 overview.md 提取显式分层，或按模块拓扑深度自动聚成 3~4 个清晰容器层。
func extractC4Layers(s *workspace.Snapshot, mods []modNode) []c4Layer {
	if len(mods) == 0 {
		return nil
	}
	byID := map[string]modNode{}
	for _, m := range mods {
		byID[m.ID] = m
	}
	if d := s.Doc("docs/architecture/overview.md"); d != nil {
		if explicit := parseOverviewLayers(d.Lines, byID); len(explicit) >= 2 {
			return explicit
		}
	}
	// 无显式分层图时，按扇入/扇出自动聚为清晰 C4 分层容器
	var entry, core, base []string
	for _, m := range mods {
		switch {
		case m.FanIn == 0 && m.FanOut > 0:
			entry = append(entry, m.ID)
		case m.FanOut == 0:
			base = append(base, m.ID)
		default:
			core = append(core, m.ID)
		}
	}
	var out []c4Layer
	if len(entry) > 0 {
		out = append(out, c4Layer{ID: "layer-entry", Name: "入口与编排层", Desc: "对外入口、命令与流程编排", Modules: entry})
	}
	if len(core) > 0 {
		out = append(out, c4Layer{ID: "layer-core", Name: "核心能力层", Desc: "领域逻辑、规则校验与能力服务", Modules: core})
	}
	if len(base) > 0 {
		out = append(out, c4Layer{ID: "layer-base", Name: "基础模型层", Desc: "叶子模型、存储与基础工具", Modules: base})
	}
	return out
}

func parseOverviewLayers(lines []string, byID map[string]modNode) []c4Layer {
	inFence := false
	var layers []c4Layer
	cur := -1
	seen := map[string]bool{}
	for _, raw := range lines {
		trim := strings.TrimSpace(raw)
		if strings.HasPrefix(trim, "```") {
			inFence = !inFence
			if !inFence && len(layers) > 0 {
				break
			}
			continue
		}
		if !inFence {
			continue
		}
		if m := layerHeaderRe.FindStringSubmatch(trim); m != nil {
			layers = append(layers, c4Layer{
				ID:   fmt.Sprintf("layer-%d", len(layers)),
				Name: m[1],
				Desc: "Container / 架构分层",
			})
			cur = len(layers) - 1
		}
		if cur >= 0 {
			for _, id := range modIDRe.FindAllString(trim, -1) {
				if _, ok := byID[id]; ok && !seen[id] {
					seen[id] = true
					layers[cur].Modules = append(layers[cur].Modules, id)
				}
			}
		}
	}
	// 归入未出现在文本图中的新增模块（放在倒数第二层或独立未分层）
	var rest []string
	for id := range byID {
		if !seen[id] {
			rest = append(rest, id)
		}
	}
	sort.Strings(rest)
	if len(rest) > 0 && len(layers) > 0 {
		idx := len(layers) / 2
		layers[idx].Modules = append(layers[idx].Modules, rest...)
	}
	var nonEmpty []c4Layer
	for _, l := range layers {
		if len(l.Modules) > 0 {
			nonEmpty = append(nonEmpty, l)
		}
	}
	return nonEmpty
}

func extractProjectName(s *workspace.Snapshot) string {
	if d := s.Doc("docs/architecture/overview.md"); d != nil {
		for _, l := range d.Lines {
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, "# ") {
				name := strings.TrimSpace(strings.TrimPrefix(t, "# "))
				for _, sep := range []string{"：", ":"} {
					if _, after, ok := strings.Cut(name, sep); ok && strings.TrimSpace(after) != "" {
						return strings.TrimSpace(after)
					}
				}
				return name
			}
		}
	}
	return "目标系统"
}

// renderC4L1SVG 按 C4 Model 官方样式自绘 Level 1 系统上下文图。
func renderC4L1SVG(s *workspace.Snapshot, arch archView, pendingCount int) string {
	w, h := 980, 520
	sysName := extractProjectName(s)
	extDeps := len(s.Project.Dependencies)
	extDesc := "第三方包仓库与外部服务接口"
	if extDeps > 0 {
		extDesc = fmt.Sprintf("已登记 %d 项外部依赖白名单", extDeps)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg viewBox="0 0 %d %d" width="%d" height="%d" class="c4-svg c4-l1-svg">`, w, h, w, h)
	b.WriteString(`<defs><marker id="c4-arr" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="` + c4RelStroke + `"/></marker></defs>`)

	// 上排：两个经典 C4 Person 角色（#08427B）
	drawC4Person(&b, 185, 22, 230, 114, "开发者 / 架构师", "编写与评审需求、架构、任务并在终端批准")
	drawC4Person(&b, 565, 22, 230, 114, "AI 编程代理 / 自动化", "遵循流程 skill 并在门禁约束下执行任务")

	// 关系：Person → System
	drawC4Rel(&b, 300, 136, 430, 206, "评审与终端命令")
	drawC4Rel(&b, 680, 136, 550, 206, "Hook 门禁与校验")

	// 中央：Software System（#1168BD，可点击下钻 L2）
	sx, sy, sw, sh := 315, 206, 350, 126
	fmt.Fprintf(&b, `<g class="c4-drill-l2" style="cursor:pointer" data-drill="l2">`)
	fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="10" fill="%s" stroke="%s" stroke-width="2.2"/>`, sx, sy, sw, sh, c4SystemFill, c4SystemStroke)
	fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" fill="#fff" font-size="16" font-weight="700">%s</text>`, sx+sw/2, sy+28, html.EscapeString(trimText(sysName, 26)))
	fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" fill="#dbeafe" font-size="11">[Software System]</text>`, sx+sw/2, sy+46)
	fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" fill="#eff6ff" font-size="12">%s</text>`, sx+sw/2, sy+72, html.EscapeString(trimText(arch.C4.Summary, 40)))
	fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" fill="#bfdbfe" font-size="11.5">待批准单位：%d · 点击下钻 L2 分层容器 →</text>`, sx+sw/2, sy+96, pendingCount)
	if pendingCount > 0 {
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="66" height="20" rx="10" fill="#f59e0b"/><text x="%d" y="%d" text-anchor="middle" fill="#fff" font-size="10.5" font-weight="700">待批 %d</text>`, sx+sw-74, sy+8, sx+sw-41, sy+22, pendingCount)
	}
	b.WriteString(`</g>`)

	// 关系：System → External Systems
	drawC4Rel(&b, 390, 332, 185, 392, "读写文档与源码")
	drawC4Rel(&b, 490, 332, 490, 392, "外部审计 / 依赖")
	drawC4Rel(&b, 590, 332, 795, 392, "生成离线评审页")

	// 下排：External Software Systems（#999999）
	drawC4Ext(&b, 65, 392, 240, 86, "Git 仓库与产物文档", "PRD / 架构 / 任务 / 源码 / 锁文件")
	drawC4Ext(&b, 370, 392, 240, 86, "外部依赖与服务", extDesc)
	drawC4Ext(&b, 675, 392, 240, 86, "本地工具链与浏览器", "测试 / Lint / 离线只读图文评审")

	drawC4Legend(&b, 24, h-20)
	b.WriteString(`</svg>`)
	return b.String()
}

func drawC4Person(b *strings.Builder, x, y, w, h int, name, desc string) {
	cx := x + w/2
	fmt.Fprintf(b, `<g class="c4-person">`)
	fmt.Fprintf(b, `<rect x="%d" y="%d" width="%d" height="%d" rx="18" fill="%s" stroke="%s" stroke-width="1.8"/>`, x, y+26, w, h-26, c4PersonFill, c4PersonStroke)
	fmt.Fprintf(b, `<circle cx="%d" cy="%d" r="20" fill="%s" stroke="%s" stroke-width="1.8"/>`, cx, y+20, c4PersonFill, c4PersonStroke)
	fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" fill="#fff" font-size="13.5" font-weight="700">%s</text>`, cx, y+58, html.EscapeString(name))
	fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" fill="#bfdbfe" font-size="10.5">[Person]</text>`, cx, y+74)
	fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" fill="#e0f2fe" font-size="11">%s</text>`, cx, y+96, html.EscapeString(trimText(desc, 22)))
	b.WriteString(`</g>`)
}

func drawC4Ext(b *strings.Builder, x, y, w, h int, name, desc string) {
	cx := x + w/2
	fmt.Fprintf(b, `<g class="c4-ext">`)
	fmt.Fprintf(b, `<rect x="%d" y="%d" width="%d" height="%d" rx="8" fill="%s" stroke="%s" stroke-width="1.6"/>`, x, y, w, h, c4ExtFill, c4ExtStroke)
	fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" fill="#fff" font-size="13" font-weight="700">%s</text>`, cx, y+26, html.EscapeString(name))
	fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" fill="#f1f5f9" font-size="10.5">[Software System · External]</text>`, cx, y+44)
	fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" fill="#f8fafc" font-size="11">%s</text>`, cx, y+66, html.EscapeString(trimText(desc, 24)))
	b.WriteString(`</g>`)
}

func drawC4Rel(b *strings.Builder, x1, y1, x2, y2 int, label string) {
	mx, my := (x1+x2)/2, (y1+y2)/2
	fmt.Fprintf(b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="1.6" stroke-dasharray="5,4" marker-end="url(#c4-arr)"/>`, x1, y1, x2, y2, c4RelStroke)
	lw := len([]rune(label))*11 + 16
	fmt.Fprintf(b, `<rect x="%d" y="%d" width="%d" height="20" rx="10" fill="#ffffff" stroke="#cbd5e1" stroke-width="1"/>`, mx-lw/2, my-10, lw)
	fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" fill="#475569" font-size="10.5">%s</text>`, mx, my+4, html.EscapeString(label))
}

func drawC4Legend(b *strings.Builder, x, y int) {
	items := []struct {
		fill, label string
	}{
		{c4PersonFill, "Person"},
		{c4SystemFill, "Software System"},
		{c4ContainerFill, "Container / Layer"},
		{c4CompFill, "Component (MOD)"},
		{c4ExtFill, "External System"},
		{"#f59e0b", "待批准"},
		{"#e11d48", "批准失效"},
	}
	cx := x
	for _, it := range items {
		fmt.Fprintf(b, `<rect x="%d" y="%d" width="12" height="12" rx="3" fill="%s"/>`, cx, y-10, it.fill)
		fmt.Fprintf(b, `<text x="%d" y="%d" fill="#475569" font-size="11">%s</text>`, cx+16, y, it.label)
		cx += 26 + len([]rune(it.label))*8
	}
}

// renderC4L2SVG 按 C4 官方虚线系统边界 + 分层容器泳道 + 聚合跨层箭头绘制 Level 2 视图，彻底消除乱线。
func renderC4L2SVG(s *workspace.Snapshot, arch archView) string {
	if len(arch.Modules) == 0 {
		return `<svg viewBox="0 0 640 120" class="c4-svg c4-l2-svg"><rect x="16" y="16" width="608" height="88" rx="8" fill="#f8fafc" stroke="` + c4BoundaryStroke + `" stroke-dasharray="6,4"/><text x="36" y="64" fill="#64748b" font-size="14">暂无模块依赖</text></svg>`
	}
	byID := map[string]modNode{}
	for _, m := range arch.Modules {
		byID[m.ID] = m
	}
	modLayer := map[string]int{}
	for i, l := range arch.Layers {
		for _, id := range l.Modules {
			modLayer[id] = i
		}
	}

	const (
		colsPerRow = 5
		cardW      = 152
		cardH      = 54
		gapX       = 12
		gapY       = 12
		laneLeft   = 36
		laneW      = 840
		laneGap    = 20
		rightRail  = 160
	)
	type laneBox struct {
		y, h int
	}
	boxes := make([]laneBox, len(arch.Layers))
	curY := 34
	for i, l := range arch.Layers {
		rows := (len(l.Modules) + colsPerRow - 1) / colsPerRow
		if rows < 1 {
			rows = 1
		}
		lh := 36 + rows*cardH + (rows-1)*gapY + 14
		boxes[i] = laneBox{y: curY, h: lh}
		curY += lh + laneGap
	}
	totalW := laneLeft + laneW + rightRail
	totalH := curY + 46
	sysName := extractProjectName(s)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg viewBox="0 0 %d %d" width="%d" height="%d" class="c4-svg c4-l2-svg">`, totalW, totalH, totalW, totalH)
	b.WriteString(`<defs>` +
		`<marker id="c4-l2-arr" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="` + c4RelStroke + `"/></marker>` +
		`<marker id="c4-l2-add" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#10b981"/></marker>` +
		`</defs>`)

	// 外层官方 C4 System Boundary 虚线框
	fmt.Fprintf(&b, `<rect x="16" y="14" width="%d" height="%d" rx="10" fill="#ffffff" stroke="%s" stroke-width="1.6" stroke-dasharray="6,4"/>`, totalW-32, totalH-52, c4BoundaryStroke)
	fmt.Fprintf(&b, `<text x="28" y="%d" fill="#475569" font-size="11.5" font-weight="600">%s [Software System]</text>`, totalH-46, html.EscapeString(sysName))

	// 每个分层容器泳道（#438DD5 标题栏 + #85BBF0 模块卡片）
	for i, l := range arch.Layers {
		bx := boxes[i]
		fmt.Fprintf(&b, `<g class="c4-container" data-layer="%s">`, html.EscapeString(l.ID))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="8" fill="#f0f7ff" stroke="%s" stroke-width="1.4"/>`, laneLeft, bx.y, laneW, bx.h, c4ContainerStroke)
		fmt.Fprintf(&b, `<path d="M%d %d h%d a8 8 0 0 1 8 8 v20 h-%d v-20 a8 8 0 0 1 8 -8 z" fill="%s"/>`, laneLeft+8, bx.y, laneW-16, laneW, c4ContainerFill)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="#fff" font-size="12.5" font-weight="700">%s</text>`, laneLeft+14, bx.y+19, html.EscapeString(l.Name))
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="end" fill="#dbeafe" font-size="10.5">[Container · %d 模块]</text>`, laneLeft+laneW-14, bx.y+19, len(l.Modules))

		for idx, id := range l.Modules {
			m := byID[id]
			r, c := idx/colsPerRow, idx%colsPerRow
			cx := laneLeft + 14 + c*(cardW+gapX)
			cy := bx.y + 38 + r*(cardH+gapY)
			stColor := "#10b981"
			stroke := c4CompStroke
			if m.State == "unapproved" {
				stColor, stroke = "#f59e0b", "#d97706"
			} else if m.State == "invalidated" {
				stColor, stroke = "#e11d48", "#e11d48"
			}
			fmt.Fprintf(&b, `<g class="c4-comp graph-node node-%s" data-node-id="%s" data-state="%s" data-layer="%s" transform="translate(%d,%d)">`,
				html.EscapeString(m.State), html.EscapeString(m.ID), html.EscapeString(m.State), html.EscapeString(l.ID), cx, cy)
			fmt.Fprintf(&b, `<rect width="%d" height="%d" rx="6" fill="%s" stroke="%s" stroke-width="1.6"/>`, cardW, cardH, c4CompFill, stroke)
			fmt.Fprintf(&b, `<circle cx="%d" cy="12" r="4.5" fill="%s" stroke="#fff" stroke-width="1.2"/>`, cardW-12, stColor)
			title := m.ID + " " + m.Title
			fmt.Fprintf(&b, `<text x="10" y="21" font-size="11.5" font-weight="700" fill="#0f172a">%s</text>`, html.EscapeString(trimText(title, 18)))
			meta := fmt.Sprintf("IF:%d · out:%d in:%d", len(m.Interfaces), m.FanOut, m.FanIn)
			if m.Core {
				meta = "★ " + meta
			}
			fmt.Fprintf(&b, `<text x="10" y="39" font-size="10" fill="#1e3a5f">%s</text></g>`, html.EscapeString(trimText(meta, 22)))
		}
		b.WriteString(`</g>`)
	}

	// 右侧跨层聚合依赖箭头（按层对汇总，彻底消灭 71 条乱线）
	type pair struct{ from, to int }
	counts := map[pair]int{}
	for _, m := range arch.Modules {
		fi, ok1 := modLayer[m.ID]
		if !ok1 {
			continue
		}
		for _, dep := range m.Depends {
			if ti, ok2 := modLayer[dep]; ok2 && fi != ti {
				counts[pair{fi, ti}]++
			}
		}
	}
	var pairs []pair
	for p := range counts {
		pairs = append(pairs, p)
	}
	sort.Slice(pairs, func(a, b int) bool {
		if pairs[a].from != pairs[b].from {
			return pairs[a].from < pairs[b].from
		}
		return pairs[a].to < pairs[b].to
	})
	railX := laneLeft + laneW + 10
	for idx, p := range pairs {
		y1 := boxes[p.from].y + boxes[p.from].h/2
		y2 := boxes[p.to].y + boxes[p.to].h/2
		span := p.to - p.from
		if span < 0 {
			span = -span
		}
		curveX := railX + 26 + (idx%4)*26 + (span-1)*10
		fmt.Fprintf(&b, `<path d="M%d %d C%d %d, %d %d, %d %d" fill="none" stroke="%s" stroke-width="1.5" stroke-dasharray="4,3" marker-end="url(#c4-l2-arr)"><title>%s → %s（%d 条模块依赖）</title></path>`,
			laneLeft+laneW, y1, curveX, y1, curveX, y2, laneLeft+laneW+2, y2, c4RelStroke,
			html.EscapeString(arch.Layers[p.from].Name), html.EscapeString(arch.Layers[p.to].Name), counts[p])
		ly := (y1 + y2) / 2
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="32" height="16" rx="8" fill="#fff" stroke="#cbd5e1"/><text x="%d" y="%d" text-anchor="middle" fill="#334155" font-size="10" font-weight="600">%d</text>`,
			curveX-16, ly-8, curveX, ly+3, counts[p])
	}

	drawC4Legend(&b, 24, totalH-14)
	b.WriteString(`</svg>`)
	return b.String()
}
