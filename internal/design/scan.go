package design

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Finding 是一处规范外样式值。
type Finding struct {
	Line int
	Kind string // color、length、arbitrary（Tailwind 任意值）
	Text string // 命中的字面量，如 #ff0000、13px、bg-[#123456]
	Debt string // 同一行 harness:ignore-ui 注释引用的 DEBT 编号；没有时为空
}

var (
	ignoreRe    = regexp.MustCompile(`harness:ignore-ui\b(?:.*?\b(DEBT-\d+))?`)
	arbitraryRe = regexp.MustCompile(`(?:^|[\s"'` + "`" + `{:!])((?:-?[a-z][a-z0-9-]*:)*-?[a-z][a-z0-9-]*-\[[^\]\s]+\])`)
	hexColorRe  = regexp.MustCompile(`(?:^|[^&\w#])(#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6}|[0-9a-fA-F]{3,4}))\b`)
	colorFuncRe = regexp.MustCompile(`\b((?:rgba?|hsla?|hwb|lab|lch|oklab|oklch)\([^)]*\))`)
	declRe      = regexp.MustCompile(`([A-Za-z][A-Za-z-]*)\s*:\s*['"]?([^;'"{}]+)`)
	jsxDeclRe   = regexp.MustCompile(`([A-Za-z][A-Za-z-]*)\s*:\s*['"]?([^;'"{},]+)`) // 行内样式对象以逗号分隔属性
	lengthRe    = regexp.MustCompile(`(?:^|[^\w.#-])(-?\d*\.?\d+)(px|rem|em|pt)\b`)
	numberRe    = regexp.MustCompile(`^\s*(-?\d*\.?\d+)\s*,?\s*$`)
	varRe       = regexp.MustCompile(`var\([^)]*\)`)
	wordRe      = regexp.MustCompile(`[A-Za-z]+`)
	upperRe     = regexp.MustCompile(`[A-Z]`)
	lengthProp  = regexp.MustCompile(`^(font-size|margin(-\w+)*|padding(-\w+)*|gap|row-gap|column-gap|border(-\w+)*-radius|border-radius|box-shadow|text-shadow)$`)
	colorProp   = regexp.MustCompile(`^(color|background(-color)?|border(-\w+)*(-color)?|outline(-color)?|fill|stroke|caret-color|accent-color|text-decoration-color|column-rule-color|box-shadow|text-shadow)$`)
)

type webScanner struct{}

func (webScanner) Exts() []string {
	return []string{".css", ".scss", ".less", ".html", ".jsx", ".tsx", ".vue", ".svelte"}
}

// Scan 按行扫描 Web 样式与界面代码文件，返回按行排序的规范外样式值。
func (webScanner) Scan(ext string, src []byte) []Finding {
	jsx := ext == ".jsx" || ext == ".tsx"
	var out []Finding
	for i, line := range strings.Split(string(src), "\n") {
		if commentLine(line) {
			continue
		}
		debt := ""
		if m := ignoreRe.FindStringSubmatch(line); m != nil {
			debt = m[1]
		}
		var spans [][2]int // Tailwind 任意值所在区间，其中的颜色与长度不再单独报告
		var found []struct {
			pos int
			f   Finding
		}
		add := func(pos int, kind, text string) {
			for _, s := range spans {
				if pos >= s[0] && pos < s[1] {
					return
				}
			}
			for _, x := range found {
				if x.pos == pos {
					return
				}
			}
			found = append(found, struct {
				pos int
				f   Finding
			}{pos, Finding{Line: i + 1, Kind: kind, Text: text, Debt: debt}})
		}
		for _, m := range arbitraryRe.FindAllStringSubmatchIndex(line, -1) {
			add(m[2], "arbitrary", line[m[2]:m[3]])
			spans = append(spans, [2]int{m[2], m[3]})
		}
		for _, m := range hexColorRe.FindAllStringSubmatchIndex(line, -1) {
			add(m[2], "color", line[m[2]:m[3]])
		}
		for _, m := range colorFuncRe.FindAllStringSubmatchIndex(line, -1) {
			add(m[2], "color", line[m[2]:m[3]])
		}
		decl := declRe
		if jsx {
			decl = jsxDeclRe
		}
		for _, m := range decl.FindAllStringSubmatchIndex(line, -1) {
			prop := kebab(line[m[2]:m[3]])
			vs, ve := m[4], m[5]
			value := varRe.ReplaceAllStringFunc(line[vs:ve], func(s string) string { return strings.Repeat(" ", len(s)) })
			if colorProp.MatchString(prop) {
				for _, w := range wordRe.FindAllStringIndex(value, -1) {
					if namedColors[strings.ToLower(value[w[0]:w[1]])] {
						add(vs+w[0], "color", value[w[0]:w[1]])
					}
				}
			}
			if !lengthProp.MatchString(prop) {
				continue
			}
			for _, l := range lengthRe.FindAllStringSubmatchIndex(value, -1) {
				if f, _ := strconv.ParseFloat(value[l[2]:l[3]], 64); f != 0 {
					add(vs+l[2], "length", value[l[2]:l[5]])
				}
			}
			if n := numberRe.FindStringSubmatchIndex(value); jsx && n != nil {
				if f, _ := strconv.ParseFloat(value[n[2]:n[3]], 64); f != 0 {
					add(vs+n[2], "length", value[n[2]:n[3]])
				}
			}
		}
		sort.Slice(found, func(a, b int) bool { return found[a].pos < found[b].pos })
		for _, x := range found {
			out = append(out, x.f)
		}
	}
	return out
}

// commentLine 判断整行是否为注释：注释中的 #123 之类多为编号而不是颜色。
func commentLine(line string) bool {
	t := strings.TrimSpace(line)
	for _, p := range []string{"//", "/*", "*", "<!--"} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return false
}

// kebab 把 camelCase 属性名转换为 CSS 写法，如 backgroundColor → background-color。
func kebab(s string) string {
	return strings.ToLower(upperRe.ReplaceAllStringFunc(s, func(u string) string { return "-" + u }))
}

// namedColors 是 CSS 颜色名；transparent、currentColor 等关键字不在其中（AC-015-2/B1）。
var namedColors = func() map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(`aliceblue antiquewhite aqua aquamarine azure beige bisque black blanchedalmond blue
blueviolet brown burlywood cadetblue chartreuse chocolate coral cornflowerblue cornsilk crimson cyan darkblue darkcyan
darkgoldenrod darkgray darkgreen darkgrey darkkhaki darkmagenta darkolivegreen darkorange darkorchid darkred darksalmon
darkseagreen darkslateblue darkslategray darkslategrey darkturquoise darkviolet deeppink deepskyblue dimgray dimgrey
dodgerblue firebrick floralwhite forestgreen fuchsia gainsboro ghostwhite gold goldenrod gray green greenyellow grey
honeydew hotpink indianred indigo ivory khaki lavender lavenderblush lawngreen lemonchiffon lightblue lightcoral
lightcyan lightgoldenrodyellow lightgray lightgreen lightgrey lightpink lightsalmon lightseagreen lightskyblue
lightslategray lightslategrey lightsteelblue lightyellow lime limegreen linen magenta maroon mediumaquamarine mediumblue
mediumorchid mediumpurple mediumseagreen mediumslateblue mediumspringgreen mediumturquoise mediumvioletred midnightblue
mintcream mistyrose moccasin navajowhite navy oldlace olive olivedrab orange orangered orchid palegoldenrod palegreen
paleturquoise palevioletred papayawhip peachpuff peru pink plum powderblue purple rebeccapurple red rosybrown royalblue
saddlebrown salmon sandybrown seagreen seashell sienna silver skyblue slateblue slategray slategrey snow springgreen
steelblue tan teal thistle tomato turquoise violet wheat white whitesmoke yellow yellowgreen`) {
		m[n] = true
	}
	return m
}()
