package design

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type posFinding struct {
	pos int
	f   Finding
}

// scanNativeLines 逐行调用 fn 扫描，跳过纯注释行并提取同一行 harness:ignore-ui 引用的 DEBT，按列号去重排序。
func scanNativeLines(src []byte, fn func(line string, add func(pos int, kind, text string))) []Finding {
	var out []Finding
	for i, line := range strings.Split(string(src), "\n") {
		if commentLine(line) {
			continue
		}
		debt := ""
		if m := ignoreRe.FindStringSubmatch(line); m != nil {
			debt = m[1]
		}
		var found []posFinding
		add := func(pos int, kind, text string) {
			for _, x := range found {
				if x.pos == pos {
					return
				}
			}
			found = append(found, posFinding{pos, Finding{Line: i + 1, Kind: kind, Text: text, Debt: debt}})
		}
		fn(line, add)
		sort.Slice(found, func(a, b int) bool { return found[a].pos < found[b].pos })
		for _, x := range found {
			out = append(out, x.f)
		}
	}
	return out
}

func nonZeroNum(s string) bool {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return err == nil && f != 0
}

func anyNonZero(args string) bool {
	for _, part := range strings.FieldsFunc(args, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		if nonZeroNum(part) {
			return true
		}
	}
	return false
}

// ---- Swift 扫描器（.swift） ----

var (
	swiftColorCallRe  = regexp.MustCompile(`\b(?:(?:UI|NS)?Color)\(\s*(?:red|white|hue|displayP3Red|\.sRGB|\.displayP3)\b[^)]*\)`)
	swiftColorNamedRe = regexp.MustCompile(`\bColor\.([a-z]+)\b`)
	swiftLenCallRe    = regexp.MustCompile(`(?:\.(?:padding|cornerRadius)\(\s*(?:\.[a-zA-Z]+\s*,\s*)?|\b(?:cornerRadius|spacing)\s*:\s*|\.(?:system|systemFont)\(\s*(?:size|ofSize)\s*:\s*)(-?\d+(?:\.\d+)?)`)
)

type swiftScanner struct{}

func (swiftScanner) Exts() []string { return []string{".swift"} }

func (swiftScanner) Scan(_ string, src []byte) []Finding {
	return scanNativeLines(src, func(line string, add func(int, string, string)) {
		for _, m := range swiftColorCallRe.FindAllStringIndex(line, -1) {
			add(m[0], "color", line[m[0]:m[1]])
		}
		for _, m := range swiftColorNamedRe.FindAllStringSubmatchIndex(line, -1) {
			if namedColors[line[m[2]:m[3]]] {
				add(m[0], "color", line[m[0]:m[1]])
			}
		}
		for _, m := range swiftLenCallRe.FindAllStringSubmatchIndex(line, -1) {
			if nonZeroNum(line[m[2]:m[3]]) {
				add(m[2], "length", line[m[2]:m[3]])
			}
		}
	})
}

// ---- XAML 扫描器（.xaml） ----

var (
	xamlAttrRe     = regexp.MustCompile(`\b([A-Za-z][A-Za-z0-9.]*)\s*=\s*"([^"]*)"`)
	xamlHexRe      = regexp.MustCompile(`^#(?:[0-9a-fA-F]{8}|[0-9a-fA-F]{6}|[0-9a-fA-F]{3,4})$`)
	xamlColorAttrs = map[string]bool{
		"Background": true, "Foreground": true, "Fill": true, "Stroke": true,
		"BorderBrush": true, "Color": true, "PlaceholderForeground": true,
	}
	xamlLenAttrs = map[string]bool{
		"Margin": true, "Padding": true, "Spacing": true, "CornerRadius": true,
		"FontSize": true, "RowSpacing": true, "ColumnSpacing": true,
	}
)

type xamlScanner struct{}

func (xamlScanner) Exts() []string { return []string{".xaml"} }

func (xamlScanner) Scan(_ string, src []byte) []Finding {
	return scanNativeLines(src, func(line string, add func(int, string, string)) {
		for _, m := range xamlAttrRe.FindAllStringSubmatchIndex(line, -1) {
			attr := line[m[2]:m[3]]
			if dot := strings.LastIndex(attr, "."); dot >= 0 {
				attr = attr[dot+1:]
			}
			val := strings.TrimSpace(line[m[4]:m[5]])
			if val == "" || strings.HasPrefix(val, "{") {
				continue // {ThemeResource}、{StaticResource}、{Binding}、{x:Bind}
			}
			if xamlColorAttrs[attr] {
				if xamlHexRe.MatchString(val) || namedColors[strings.ToLower(val)] {
					add(m[4], "color", val)
				}
			}
			if xamlLenAttrs[attr] && anyNonZero(val) {
				add(m[4], "length", val)
			}
		}
	})
}

// ---- C# 扫描器（.cs） ----

var (
	csFromArgbRe  = regexp.MustCompile(`\bColor(?:Helper)?\.FromArgb\([^)]*\)`)
	csColorsRe    = regexp.MustCompile(`\bColors\.([A-Za-z]+)\b`)
	csStructLenRe = regexp.MustCompile(`\bnew\s+(?:Thickness|CornerRadius)\(([^)]*)\)`)
	csPropLenRe   = regexp.MustCompile(`\b(?:FontSize|Spacing)\s*=\s*(-?\d+(?:\.\d+)?)`)
)

type csharpScanner struct{}

func (csharpScanner) Exts() []string { return []string{".cs"} }

func (csharpScanner) Scan(_ string, src []byte) []Finding {
	return scanNativeLines(src, func(line string, add func(int, string, string)) {
		for _, m := range csFromArgbRe.FindAllStringIndex(line, -1) {
			add(m[0], "color", line[m[0]:m[1]])
		}
		for _, m := range csColorsRe.FindAllStringSubmatchIndex(line, -1) {
			if namedColors[strings.ToLower(line[m[2]:m[3]])] {
				add(m[0], "color", line[m[0]:m[1]])
			}
		}
		for _, m := range csStructLenRe.FindAllStringSubmatchIndex(line, -1) {
			if anyNonZero(line[m[2]:m[3]]) {
				add(m[0], "length", line[m[0]:m[1]])
			}
		}
		for _, m := range csPropLenRe.FindAllStringSubmatchIndex(line, -1) {
			if nonZeroNum(line[m[2]:m[3]]) {
				add(m[2], "length", line[m[2]:m[3]])
			}
		}
	})
}

// ---- Kotlin / Compose 扫描器（.kt） ----

var (
	ktColorHexRe   = regexp.MustCompile(`\bColor\(\s*(?:0[xX][0-9a-fA-F]+|red\s*=[^)]+)\)`)
	ktColorNamedRe = regexp.MustCompile(`\bColor\.([A-Z][a-zA-Z]*)\b`)
	ktUnitRe       = regexp.MustCompile(`(?:^|[^\w.])(-?\d+(?:\.\d+)?)\.(dp|sp)\b`)
)

type kotlinScanner struct{}

func (kotlinScanner) Exts() []string { return []string{".kt"} }

func (kotlinScanner) Scan(_ string, src []byte) []Finding {
	return scanNativeLines(src, func(line string, add func(int, string, string)) {
		for _, m := range ktColorHexRe.FindAllStringIndex(line, -1) {
			add(m[0], "color", line[m[0]:m[1]])
		}
		for _, m := range ktColorNamedRe.FindAllStringSubmatchIndex(line, -1) {
			if namedColors[strings.ToLower(line[m[2]:m[3]])] {
				add(m[0], "color", line[m[0]:m[1]])
			}
		}
		for _, m := range ktUnitRe.FindAllStringSubmatchIndex(line, -1) {
			if nonZeroNum(line[m[2]:m[3]]) {
				add(m[2], "length", line[m[2]:m[5]])
			}
		}
	})
}
