package design

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Finding struct {
	Line             int
	Kind, Text, Debt string
}

var (
	ignore     = regexp.MustCompile(`harness:ignore-ui\b(?:.*?\b(DEBT-[0-9]+))?`)
	comment    = regexp.MustCompile(`^(?://|/\*|\*|<!--)`)
	colorNames = map[string]bool{}
)

func init() {
	for name := range strings.FieldsSeq(`aliceblue antiquewhite aqua aquamarine azure beige bisque black blanchedalmond blue blueviolet brown burlywood cadetblue chartreuse chocolate coral cornflowerblue cornsilk crimson cyan
 darkblue darkcyan darkgoldenrod darkgray darkgreen darkgrey darkkhaki darkmagenta darkolivegreen darkorange darkorchid darkred darksalmon darkseagreen darkslateblue darkslategray darkslategrey darkturquoise darkviolet
 deeppink deepskyblue dimgray dimgrey dodgerblue firebrick floralwhite forestgreen fuchsia gainsboro ghostwhite gold goldenrod gray green greenyellow grey honeydew hotpink indianred indigo ivory khaki lavender lavenderblush lawngreen lemonchiffon
 lightblue lightcoral lightcyan lightgoldenrodyellow lightgray lightgreen lightgrey lightpink lightsalmon lightseagreen lightskyblue lightslategray lightslategrey lightsteelblue lightyellow lime limegreen linen magenta maroon
 mediumaquamarine mediumblue mediumorchid mediumpurple mediumseagreen mediumslateblue mediumspringgreen mediumturquoise mediumvioletred midnightblue mintcream mistyrose moccasin navajowhite navy oldlace olive olivedrab orange orangered orchid palegoldenrod palegreen paleturquoise palevioletred papayawhip peachpuff peru pink plum powderblue purple
 rebeccapurple red rosybrown royalblue saddlebrown salmon sandybrown seagreen seashell sienna silver skyblue slateblue slategray slategrey snow springgreen steelblue tan teal thistle tomato turquoise violet wheat white whitesmoke yellow yellowgreen`) {
		colorNames[name] = true
	}
}
func named(s string) bool { return colorNames[strings.ToLower(s)] }

type scanLine struct {
	text     string
	hits     map[int]Finding
	excluded [][]int
}

func (l *scanLine) add(at int, kind, text string) {
	if _, used := l.hits[at]; used {
		return
	}
	for _, span := range l.excluded {
		if span[2] <= at && at < span[3] {
			return
		}
	}
	if l.hits == nil {
		l.hits = make(map[int]Finding)
	}
	l.hits[at] = Finding{Kind: kind, Text: text}
}
func inspect(src []byte, handle func(*scanLine)) (out []Finding) {
	n := 0
	for raw := range strings.SplitSeq(string(src), "\n") {
		n++
		if comment.MatchString(strings.TrimSpace(raw)) {
			continue
		}
		l := &scanLine{text: raw}
		handle(l)
		if len(l.hits) == 0 {
			continue
		}
		debt := ""
		if ref := ignore.FindStringSubmatch(raw); ref != nil {
			debt = ref[1]
		}
		for _, i := range slices.Sorted(maps.Keys(l.hits)) {
			f := l.hits[i]
			f.Line = n
			f.Debt = debt
			out = append(out, f)
		}
	}
	return
}

const decimalPattern = `(-?[0-9]+(?:\.[0-9]+)?)`

var (
	swiftCall  = regexp.MustCompile(`\b(?:NS|UI)?Color\(\s*(?:white|red|hue|displayP3Red|\.displayP3|\.sRGB)\b[^)]*\)`)
	swiftName  = regexp.MustCompile(`\bColor\.([a-z]+)\b`)
	swiftSize  = regexp.MustCompile(`(?:\b(?:spacing|cornerRadius)\s*:\s*|\.(?:cornerRadius|padding)\(\s*(?:\.[A-Za-z]+\s*,\s*)?|\.system(?:Font)?\(\s*(?:ofSize|size)\s*:\s*)` + decimalPattern)
	sharpCall  = regexp.MustCompile(`\bColor(?:Helper)?\.FromArgb\([^)]*\)`)
	sharpName  = regexp.MustCompile(`\bColors\.([a-zA-Z]+)\b`)
	sharpSize  = regexp.MustCompile(`\b(?:Spacing|FontSize)\s*=\s*` + decimalPattern)
	sharpBox   = regexp.MustCompile(`\bnew\s+(?:CornerRadius|Thickness)\(([^)]*)\)`)
	kotlinCall = regexp.MustCompile(`\bColor\(\s*(?:red\s*=[^)]+|0[xX][[:xdigit:]]+)\)`)
	kotlinName = regexp.MustCompile(`\bColor\.([A-Z][A-Za-z]*)\b`)
	kotlinSize = regexp.MustCompile(`(?:^|[^\w.])` + decimalPattern + `\.(?:dp|sp)\b`)
	attr       = regexp.MustCompile(`\b([A-Za-z][.A-Za-z0-9]*)\s*=\s*"([^"]*)"`)
)

func significant(text string) bool {
	for value := range strings.FieldsFuncSeq(text, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		if num, e := strconv.ParseFloat(strings.TrimSpace(value), 64); e == nil && num != 0 {
			return true
		}
	}
	return false
}
func native(src []byte, call, name, length *regexp.Regexp) []Finding {
	return inspect(src, func(l *scanLine) {
		s := l.text
		for _, loc := range call.FindAllStringIndex(s, -1) {
			l.add(loc[0], "color", s[loc[0]:loc[1]])
		}
		for _, loc := range name.FindAllStringSubmatchIndex(s, -1) {
			if named(s[loc[2]:loc[3]]) {
				l.add(loc[0], "color", s[loc[0]:loc[1]])
			}
		}
		if length == sharpSize {
			for _, loc := range sharpBox.FindAllStringSubmatchIndex(s, -1) {
				if significant(s[loc[2]:loc[3]]) {
					l.add(loc[0], "length", s[loc[0]:loc[1]])
				}
			}
		}
		for _, loc := range length.FindAllStringSubmatchIndex(s, -1) {
			if significant(s[loc[2]:loc[3]]) {
				l.add(loc[2], "length", s[loc[2]:loc[1]])
			}
		}
	})
}
func (swiftScanner) Scan(_ string, src []byte) []Finding {
	return native(src, swiftCall, swiftName, swiftSize)
}
func (kotlinScanner) Scan(_ string, src []byte) []Finding {
	return native(src, kotlinCall, kotlinName, kotlinSize)
}
func (csharpScanner) Scan(_ string, src []byte) []Finding {
	return native(src, sharpCall, sharpName, sharpSize)
}
func (xamlScanner) Scan(_ string, src []byte) []Finding {
	return inspect(src, func(l *scanLine) {
		for _, loc := range attr.FindAllStringSubmatchIndex(l.text, -1) {
			key := l.text[loc[2]:loc[3]]
			value := strings.TrimSpace(l.text[loc[4]:loc[5]])
			if value == "" || value[0] == '{' {
				continue
			}
			switch key[strings.LastIndexByte(key, '.')+1:] {
			case "Color", "Stroke", "Foreground", "Background", "PlaceholderForeground", "BorderBrush", "Fill":
				if named(value) || hexValue.MatchString(value) {
					l.add(loc[4], "color", value)
				}
			case "Spacing", "RowSpacing", "ColumnSpacing", "Margin", "Padding", "FontSize", "CornerRadius":
				if significant(value) {
					l.add(loc[4], "length", value)
				}
			}
		}
	})
}

const (
	util      = `-?[a-z][a-z0-9-]*`
	cssNum    = `(-?\d*\.?\d+)`
	declStart = `([a-zA-Z][a-zA-Z-]*)\s*:\s*['"]?([^;'"{`
)

var (
	arbitrary  = regexp.MustCompile(`(?:^|[\s"'` + "\x60" + `{:!])((?:` + util + `:)*` + util + `-\[[^\s\]]+\])`)
	literal    = regexp.MustCompile(`(?:^|[^#&\w])(` + hexPattern + `)\b`)
	functional = regexp.MustCompile(`\b((?:hwb|rgba?|hsla?|(?:ok)?(?:lab|lch))\([^)]*\))`)
	cssDecl    = regexp.MustCompile(declStart + `}]+)`)
	jsxDecl    = regexp.MustCompile(declStart + `},]+)`)
	upper      = regexp.MustCompile("[A-Z]")
	variable   = regexp.MustCompile(`var\([^)]*\)`)
	word       = regexp.MustCompile("[a-zA-Z]+")
	cssLength  = regexp.MustCompile(`(?:^|[^\w.#-])` + cssNum + `(?:px|r?em|pt)\b`)
	jsxLength  = regexp.MustCompile(`^\s*` + cssNum + `\s*,?\s*$`)
	sized      = regexp.MustCompile(`^(?:font-size|(?:margin|padding)(?:-\w+)*|(?:(?:row|column)-)?gap|border(?:-\w+)*-radius|(?:box|text)-shadow)$`)
	colored    = regexp.MustCompile(`^(?:color|(?:background|outline)(?:-color)?|border(?:-\w+)*|stroke|fill|(?:caret|accent|text-decoration|column-rule)-color|(?:box|text)-shadow)$`)
)

func (webScanner) Scan(ext string, src []byte) []Finding {
	decl := cssDecl
	if ext == ".jsx" || ext == ".tsx" {
		decl = jsxDecl
	}
	return inspect(src, func(l *scanLine) {
		s := l.text
		spans := arbitrary.FindAllStringSubmatchIndex(s, -1)
		for _, m := range spans {
			l.add(m[2], "arbitrary", s[m[2]:m[3]])
		}
		l.excluded = spans
		for _, pat := range []*regexp.Regexp{literal, functional} {
			for _, m := range pat.FindAllStringSubmatchIndex(s, -1) {
				l.add(m[2], "color", s[m[2]:m[3]])
			}
		}
		for _, m := range decl.FindAllStringSubmatchIndex(s, -1) {
			key := strings.ToLower(upper.ReplaceAllString(s[m[2]:m[3]], "-$0"))
			offset := m[4]
			value := variable.ReplaceAllStringFunc(s[offset:m[5]], func(v string) string { return strings.Repeat(" ", len(v)) })
			if colored.MatchString(key) {
				for _, w := range word.FindAllStringIndex(value, -1) {
					name := value[w[0]:w[1]]
					if named(name) {
						l.add(offset+w[0], "color", name)
					}
				}
			}
			if !sized.MatchString(key) {
				continue
			}
			emit := func(loc []int, end int) {
				if n, _ := strconv.ParseFloat(value[loc[2]:loc[3]], 64); n != 0 {
					l.add(offset+loc[2], "length", value[loc[2]:end])
				}
			}
			for _, loc := range cssLength.FindAllStringSubmatchIndex(value, -1) {
				emit(loc, loc[1])
			}
			if decl == jsxDecl {
				if loc := jsxLength.FindStringSubmatchIndex(value); loc != nil {
					emit(loc, loc[3])
				}
			}
		}
	})
}
