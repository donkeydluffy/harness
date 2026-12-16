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
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	TierName string   `json:"tierName"`
	TierEn   string   `json:"tierEn"`
	Desc     string   `json:"desc"`
	Standard string   `json:"standard"`
	Modules  []string `json:"modules"`
}

var (
	layerHeaderRe = regexp.MustCompile(`^((?:Tier\s+\d+|L\d+)\s+\S+)`)
	tierNumRe     = regexp.MustCompile(`^(?:Tier\s+|L)(\d+)`)
	modIDRe       = regexp.MustCompile(`MOD-\d{2,}`)
)

type tierMeta struct {
	name, en, desc, std string
}

var defaultTiers = map[string]tierMeta{
	"4": {"Tier 4 入口层", "Entry / CLI", "命令行参数解析、格式化输出、退出码与事件记录", "准入标准：Fan-In = 0 · 禁止内嵌业务校验逻辑"},
	"3": {"Tier 3 编排层", "Orchestration", "跨能力用例编排、交互式终端判定与流程协调", "准入标准：仅依赖 Tier 2/1/0 · 严禁依赖入口层"},
	"2": {"Tier 2 能力层", "Domain Capabilities", "门禁、规则引擎、批准链、脚手架、预览与工具运行器", "准入标准：仅依赖下层或稳定深模块 · 单向无环"},
	"1": {"Tier 1 加载层", "Workspace Snapshot", "一次性加载配置、产物、锁文件、Git 与报告为只读快照", "准入标准：严格仅依赖 Tier 0 基础层"},
	"0": {"Tier 0 基础层", "Foundation / Leaf", "纯领域模型、解析器、哈希、VCS、语言包与薄封装", "准入标准：Fan-Out = 0（Depends 为空）· I = 0.00"},
}

// extractC4Layers 从 overview.md 提取显式分层，或按模块拓扑深度自动聚成 3 个清晰容器层。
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
		out = append(out, c4Layer{ID: "layer-entry", Name: "Tier 2 入口层", TierName: "Tier 2 入口层", TierEn: "Entry", Desc: "对外入口、命令与流程编排", Standard: "准入标准：Fan-In = 0", Modules: entry})
	}
	if len(core) > 0 {
		out = append(out, c4Layer{ID: "layer-core", Name: "Tier 1 能力层", TierName: "Tier 1 能力层", TierEn: "Capabilities", Desc: "领域逻辑、规则校验与能力服务", Standard: "准入标准：单向依赖基础层，严禁环依赖", Modules: core})
	}
	if len(base) > 0 {
		out = append(out, c4Layer{ID: "layer-base", Name: "Tier 0 基础层", TierName: "Tier 0 基础层", TierEn: "Foundation", Desc: "叶子模型、存储与基础工具", Standard: "准入标准：Fan-Out = 0 · I = 0.00", Modules: base})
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
			rawName := m[1]
			l := c4Layer{
				ID:       fmt.Sprintf("layer-%d", len(layers)),
				Name:     rawName,
				TierName: rawName,
				TierEn:   "Container",
				Desc:     "架构分层容器",
				Standard: "单向依赖下层，严禁环依赖",
			}
			if tm := tierNumRe.FindStringSubmatch(rawName); tm != nil {
				if meta, ok := defaultTiers[tm[1]]; ok {
					l.TierEn = meta.en
					l.Desc = meta.desc
					l.Standard = meta.std
					if strings.HasPrefix(rawName, "Tier ") {
						l.TierName = rawName
					} else {
						l.TierName = rawName
					}
				}
			}
			layers = append(layers, l)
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

// renderC4L1SVG 按 C4 Model 官方样式（Structurizr 经典人像轮廓与高对比配色）自绘 C4-1 系统上下文图。
func renderC4L1SVG(s *workspace.Snapshot, arch archView, pendingCount int) string {
	w, h := 1040, 590
	sysName := extractProjectName(s)
	extDeps := len(s.Project.Dependencies)
	extDesc := "第三方包仓库与外部服务接口"
	if extDeps > 0 {
		extDesc = fmt.Sprintf("已登记 %d 项外部依赖白名单", extDeps)
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg viewBox="0 0 %d %d" width="%d" height="%d" class="c4-svg c4-l1-svg">`, w, h, w, h)
	b.WriteString(`<defs><marker id="c4-arr" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="` + c4RelStroke + `"/></marker></defs>`)

	drawC4Person(&b, 185, 8, "person-dev", "开发者 / 架构师", "澄清需求、评审架构并在终端人工批准")
	drawC4Person(&b, 605, 8, "person-ai", "AI 编程代理", "按 skill 编写产物代码，受门禁约束")

	drawC4Rel(&b, 310, 190, 440, 256, "审阅与终端批准", "CLI / TTY")
	drawC4Rel(&b, 730, 190, 600, 256, "读写校验与门禁", "Hook JSON")

	sx, sy, sw, sh := 320, 256, 400, 142
	fmt.Fprintf(&b, `<g class="c4-node c4-drill-l2" data-ctx-id="sys-main" data-drill="l2" transform="translate(%d,%d)">`, sx, sy)
	fmt.Fprintf(&b, `<rect class="node-box" width="%d" height="%d" rx="12" fill="%s" stroke="%s" stroke-width="2.4"/>`, sw, sh, c4SystemFill, c4SystemStroke)
	fmt.Fprintf(&b, `<text x="200" y="34" text-anchor="middle" fill="#FFFFFF" font-size="18" font-weight="800">%s</text>`, html.EscapeString(trimText(sysName, 26)))
	b.WriteString(`<text x="200" y="54" text-anchor="middle" fill="#DBEAFE" font-size="11.5">[Software System]</text>`)
	fmt.Fprintf(&b, `<text x="200" y="82" text-anchor="middle" fill="#F0F9FF" font-size="12.5">%s</text>`, html.EscapeString(trimText(arch.C4.Summary, 40)))
	b.WriteString(`<rect x="98" y="98" width="204" height="28" rx="14" fill="rgba(255,255,255,0.16)" stroke="rgba(255,255,255,0.42)"/>`)
	fmt.Fprintf(&b, `<text x="200" y="116" text-anchor="middle" fill="#FFFFFF" font-size="11.5" font-weight="700">待批 %d · 点击下钻 C4-2 →</text>`, pendingCount)
	if pendingCount > 0 {
		fmt.Fprintf(&b, `<rect x="318" y="10" width="70" height="22" rx="11" fill="#FEF3C7" stroke="#F59E0B"/><text x="353" y="25" text-anchor="middle" fill="#92400E" font-size="10.5" font-weight="800">● 待批 %d</text>`, pendingCount)
	}
	b.WriteString(`</g>`)

	drawC4Rel(&b, 400, 398, 198, 466, "解析文档与锁文件", "File / Git")
	drawC4Rel(&b, 520, 398, 520, 466, "依赖与许可审计", "HTTPS GET")
	drawC4Rel(&b, 640, 398, 842, 466, "输出只读图文页", "Offline HTML")

	drawC4Ext(&b, 64, 466, 268, 98, "ext-git", "Git 仓库与产物", "FS / Git", "PRD、架构、ADR、任务与锁文件")
	drawC4Ext(&b, 386, 466, 268, 98, "ext-reg", "外部包仓库服务", "Registry", extDesc)
	drawC4Ext(&b, 708, 466, 268, 98, "ext-os", "工具链与浏览器", "Local OS", "测试、Lint 报告与离线只读评审")

	b.WriteString(`</svg>`)
	return b.String()
}

func drawC4Person(b *strings.Builder, x, y int, ctxID, name, desc string) {
	fmt.Fprintf(b, `<g class="c4-node c4-person" data-ctx-id="%s" transform="translate(%d,%d)">`, ctxID, x, y)
	fmt.Fprintf(b, `<path class="node-box" d="M 32 62 C 12 62, 0 74, 0 94 L 0 156 C 0 172, 12 182, 28 182 L 222 182 C 238 182, 250 172, 250 156 L 250 94 C 250 74, 238 62, 218 62 Z" fill="%s" stroke="%s" stroke-width="2.2"/>`, c4PersonFill, c4PersonStroke)
	fmt.Fprintf(b, `<circle cx="125" cy="36" r="34" fill="%s" stroke="%s" stroke-width="2.2"/>`, c4PersonFill, c4PersonStroke)
	b.WriteString(`<path d="M 96 62 A 34 34 0 0 0 154 62" fill="none" stroke="rgba(255,255,255,0.22)" stroke-width="1.5"/>`)
	fmt.Fprintf(b, `<text x="125" y="102" text-anchor="middle" fill="#FFFFFF" font-size="15" font-weight="800">%s</text>`, html.EscapeString(name))
	b.WriteString(`<text x="125" y="120" text-anchor="middle" fill="#BFDBFE" font-size="11">[Person]</text>`)
	fmt.Fprintf(b, `<text x="125" y="146" text-anchor="middle" fill="#E0F2FE" font-size="11.5">%s</text>`, html.EscapeString(trimText(desc, 19)))
	b.WriteString(`</g>`)
}

func drawC4Ext(b *strings.Builder, x, y, w, h int, ctxID, name, tech, desc string) {
	cx := w / 2
	fmt.Fprintf(b, `<g class="c4-node c4-ext" data-ctx-id="%s" transform="translate(%d,%d)">`, ctxID, x, y)
	fmt.Fprintf(b, `<rect class="node-box" width="%d" height="%d" rx="10" fill="%s" stroke="%s" stroke-width="1.8"/>`, w, h, c4ExtFill, c4ExtStroke)
	fmt.Fprintf(b, `<text x="%d" y="28" text-anchor="middle" fill="#081E38" font-size="14" font-weight="800">%s</text>`, cx, html.EscapeString(name))
	fmt.Fprintf(b, `<text x="%d" y="45" text-anchor="middle" fill="#1E293B" font-size="10.5">[Software System · %s]</text>`, cx, html.EscapeString(tech))
	fmt.Fprintf(b, `<text x="%d" y="70" text-anchor="middle" fill="#0F172A" font-size="11.5">%s</text>`, cx, html.EscapeString(trimText(desc, 22)))
	b.WriteString(`</g>`)
}

func drawC4Rel(b *strings.Builder, x1, y1, x2, y2 int, label, tech string) {
	mx, my := (x1+x2)/2, (y1+y2)/2
	lw := len([]rune(label))*12 + 24
	if lw < 124 {
		lw = 124
	}
	fmt.Fprintf(b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="1.8" stroke-dasharray="6,4" marker-end="url(#c4-arr)"/>`, x1, y1, x2, y2, c4RelStroke)
	fmt.Fprintf(b, `<rect x="%d" y="%d" width="%d" height="34" rx="8" fill="#FFFFFF" stroke="#CBD5E1" stroke-width="1.2"/>`, mx-lw/2, my-18, lw)
	fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" fill="#334155" font-size="11" font-weight="700">%s</text>`, mx, my-2, html.EscapeString(label))
	fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" fill="%s" font-size="9.5">[%s]</text>`, mx, my+11, c4RelStroke, html.EscapeString(tech))
}

// renderC4L2SVG 按 C4 官方虚线系统边界 + 左侧容器色脊（含 Tier 可衡量准入标准）+ 层间单向依赖绘制 C4-2 视图。
func renderC4L2SVG(s *workspace.Snapshot, arch archView) string {
	if len(arch.Modules) == 0 {
		return `<svg viewBox="0 0 640 120" width="640" height="120" class="c4-svg c4-l2-svg"><rect x="16" y="16" width="608" height="88" rx="8" fill="#F6F9FD" stroke="` + c4BoundaryStroke + `" stroke-dasharray="6,4"/><text x="36" y="64" fill="#475569" font-size="14">暂无模块依赖</text></svg>`
	}
	byID := map[string]modNode{}
	for _, m := range arch.Modules {
		byID[m.ID] = m
	}

	const (
		colsPerRow = 4
		cardW      = 198
		cardH      = 68
		gapX       = 14
		gapY       = 14
		spineW     = 248
		laneLeft   = 36
		laneGap    = 34
	)
	laneW := spineW + 20 + colsPerRow*cardW + (colsPerRow-1)*gapX + 18
	type laneBox struct{ y, h int }
	boxes := make([]laneBox, len(arch.Layers))
	curY := 28
	for i, l := range arch.Layers {
		rows := (len(l.Modules) + colsPerRow - 1) / colsPerRow
		if rows < 1 {
			rows = 1
		}
		lh := rows*cardH + (rows-1)*gapY + 32
		if lh < 110 {
			lh = 110
		}
		boxes[i] = laneBox{y: curY, h: lh}
		curY += lh + laneGap
	}
	totalW := laneLeft + laneW + 40
	totalH := curY + 36
	sysName := extractProjectName(s)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg id="l2-svg-root" viewBox="0 0 %d %d" width="%d" height="%d" class="c4-svg c4-l2-svg">`, totalW, totalH, totalW, totalH)
	evtEnabled := s != nil && s.EventsDoc() != nil
	evtMarker := ""
	if evtEnabled {
		evtMarker = `<marker id="l2-evt-arr" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto"><path d="M1 1 L9 5 L1 9" fill="none" stroke="var(--color-evt)" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/></marker>`
	}
	b.WriteString(`<defs>` +
		`<marker id="l2-arr-up" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#1168BD"/></marker>` +
		`<marker id="l2-arr-dn" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="#047857"/></marker>` +
		`<marker id="l2-tier-arr" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 1 L10 5 L0 9 z" fill="` + c4RelStroke + `"/></marker>` +
		evtMarker +
		`</defs>`)

	fmt.Fprintf(&b, `<rect x="14" y="10" width="%d" height="%d" rx="12" fill="#FFFFFF" stroke="%s" stroke-width="1.8" stroke-dasharray="8,6"/>`, totalW-28, totalH-22, c4BoundaryStroke)
	fmt.Fprintf(&b, `<text x="32" y="%d" fill="#334155" font-size="12.5" font-weight="800">%s [Software System · 单向分层]</text>`, totalH-22, html.EscapeString(sysName))

	for i := 0; i < len(arch.Layers)-1; i++ {
		y1 := boxes[i].y + boxes[i].h
		y2 := boxes[i+1].y
		cx := laneLeft + spineW + (laneW-spineW)/2
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="1.6" stroke-dasharray="4,3" marker-end="url(#l2-tier-arr)"/>`, cx, y1+2, cx, y2-3, c4RelStroke)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="224" height="20" rx="10" fill="#FFFFFF" stroke="#CBD5E1"/><text x="%d" y="%d" text-anchor="middle" fill="#475569" font-size="10.5" font-weight="700">↓ 单向依赖下层（禁止逆向调用）</text>`, cx-112, (y1+y2)/2-10, cx, (y1+y2)/2+4)
	}

	for i, l := range arch.Layers {
		bx := boxes[i]
		fmt.Fprintf(&b, `<g class="c4-container" data-layer="%s">`, html.EscapeString(l.ID))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="10" fill="#F2F7FD" stroke="%s" stroke-width="1.5"/>`, laneLeft, bx.y, laneW, bx.h, c4ContainerStroke)
		fmt.Fprintf(&b, `<path d="M%d %d H%d V%d H%d A10 10 0 0 1 %d %d V%d A10 10 0 0 1 %d %d Z" fill="%s"/>`,
			laneLeft+10, bx.y, laneLeft+spineW, bx.y+bx.h, laneLeft+10, laneLeft, bx.y+bx.h-10, bx.y+10, laneLeft+10, bx.y, c4ContainerFill)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="#081E38" font-size="14" font-weight="800">%s</text>`, laneLeft+14, bx.y+24, html.EscapeString(l.TierName))
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="end" fill="#081E38" font-size="10.5" font-weight="700">%d MOD</text>`, laneLeft+spineW-12, bx.y+23, len(l.Modules))
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="#081E38" font-size="10">[Container · %s]</text>`, laneLeft+14, bx.y+40, html.EscapeString(l.TierEn))
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="#081E38" font-size="11" font-weight="600">%s</text>`, laneLeft+14, bx.y+58, html.EscapeString(trimText(l.Desc, 19)))
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="24" rx="5" fill="rgba(8,30,56,0.14)"/><text x="%d" y="%d" fill="#081E38" font-size="9.8" font-weight="700">%s</text>`,
			laneLeft+10, bx.y+bx.h-34, spineW-20, laneLeft+16, bx.y+bx.h-18, html.EscapeString(trimText(l.Standard, 23)))

		for idx, id := range l.Modules {
			m := byID[id]
			r, c := idx/colsPerRow, idx%colsPerRow
			cx := laneLeft + spineW + 18 + c*(cardW+gapX)
			cy := bx.y + 16 + r*(cardH+gapY)
			stColor, stroke := "#047857", c4CompStroke
			if m.State == "unapproved" {
				stColor, stroke = "#D97706", "#D97706"
			} else if m.State == "invalidated" {
				stColor, stroke = "#BE123C", "#BE123C"
			}
			fmt.Fprintf(&b, `<g class="c4-node c4-comp graph-node node-%s" data-node-id="%s" data-state="%s" data-x="%d" data-y="%d" data-w="%d" data-h="%d" transform="translate(%d,%d)">`,
				html.EscapeString(m.State), html.EscapeString(m.ID), html.EscapeString(m.State), cx, cy, cardW, cardH, cx, cy)
			fmt.Fprintf(&b, `<rect class="node-box" width="%d" height="%d" rx="8" fill="%s" stroke="%s" stroke-width="1.6"/>`, cardW, cardH, c4CompFill, stroke)
			fmt.Fprintf(&b, `<g class="rel-tag rel-tag-up" transform="translate(%d,-11)"><rect width="74" height="18" rx="9" fill="#1168BD"/><text x="37" y="12.5" text-anchor="middle" fill="#FFFFFF" font-size="9.5" font-weight="800">← 上游调我</text></g>`, cardW-76)
			fmt.Fprintf(&b, `<g class="rel-tag rel-tag-down" transform="translate(%d,-11)"><rect width="74" height="18" rx="9" fill="#047857"/><text x="37" y="12.5" text-anchor="middle" fill="#FFFFFF" font-size="9.5" font-weight="800">→ 我依赖它</text></g>`, cardW-76)
			fmt.Fprintf(&b, `<g class="rel-tag rel-tag-self" transform="translate(%d,-11)"><rect width="64" height="18" rx="9" fill="#08427B"/><text x="32" y="12.5" text-anchor="middle" fill="#FFFFFF" font-size="9.5" font-weight="800">★ 当前聚焦</text></g>`, cardW-66)
			fmt.Fprintf(&b, `<rect x="10" y="9" width="54" height="17" rx="4" fill="rgba(8,30,56,0.12)"/><text x="37" y="21" text-anchor="middle" fill="#081E38" font-size="10.5" font-weight="800">%s</text>`, html.EscapeString(m.ID))
			if m.Core {
				fmt.Fprintf(&b, `<text x="%d" y="21" text-anchor="end" fill="#08427B" font-size="10.5" font-weight="800">★ Core</text>`, cardW-28)
			}
			fmt.Fprintf(&b, `<circle cx="%d" cy="16" r="5" fill="%s" stroke="#FFFFFF" stroke-width="1.4"/>`, cardW-14, stColor)
			fmt.Fprintf(&b, `<text x="10" y="42" fill="#081E38" font-size="13" font-weight="800">%s</text>`, html.EscapeString(trimText(m.Title, 18)))
			fmt.Fprintf(&b, `<text x="10" y="58" fill="#1E3A5F" font-size="10.5">IF:%d · ↑%d ↓%d</text></g>`, len(m.Interfaces), m.FanIn, m.FanOut)
		}
		b.WriteString(`</g>`)
	}
	b.WriteString(`<g id="l2-evo-badges" style="pointer-events:none"></g><g id="l2-evo-edges"></g>`)
	if evtEnabled {
		b.WriteString(`<g id="l2-evt-edges"></g>`)
	}
	b.WriteString(`<g id="l2-dynamic-edges" style="pointer-events:none"></g></svg>`)
	return b.String()
}
