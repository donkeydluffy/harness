package csharp

import (
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// span 是注释或字符串字面量的字节范围。
type span struct {
	start, end, line int
	str              bool // 字符串或字符字面量；否则为注释
}

// isXML 按前导非空白字符（去掉 UTF-8 BOM）是否 `<` 判断内容是否为 XML（.xaml、.csproj）（ADR-035）。
func isXML(s string) bool {
	s = strings.TrimPrefix(s, "\xef\xbb\xbf")
	s = strings.TrimLeft(s, " \t\r\n")
	return strings.HasPrefix(s, "<")
}

// scan 返回 C# 或 XAML/XML 源码中的注释与字面量范围（AC-063-3，ADR-035）。
func scan(s string) []span {
	if isXML(s) {
		return scanXML(s)
	}
	return scanCS(s)
}

func scanXML(s string) []span {
	var out []span
	line := 1
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], "<!--") {
			start, first := i, line
			end := strings.Index(s[i+4:], "-->")
			stop := len(s)
			if end >= 0 {
				stop = i + 4 + end + 3
			}
			line += strings.Count(s[i:stop], "\n")
			out = append(out, span{start, stop, first, false})
			i = stop
			continue
		}
		if s[i] == '\n' {
			line++
		}
		i++
	}
	return out
}

// scanCS 扫描 C# 的 `//`、`///`、`/* */` 注释，跳过普通、逐字（@"..."）、插值（$"..."、@$"..."、$@"..."）、
// 原始（"""..."""）字符串以及字符字面量。
func scanCS(s string) []span {
	var out []span
	line := 1
	for i := 0; i < len(s); {
		c := s[i]
		start, first := i, line
		switch {
		case c == '\n':
			line++
			i++
		case strings.HasPrefix(s[i:], "//"):
			end := strings.IndexByte(s[i:], '\n')
			if end < 0 {
				end = len(s) - i
			}
			i += end
			out = append(out, span{start, i, first, false})
		case strings.HasPrefix(s[i:], "/*"):
			end := strings.Index(s[i+2:], "*/")
			stop := len(s)
			if end >= 0 {
				stop = i + 2 + end + 2
			}
			line += strings.Count(s[i:stop], "\n")
			out = append(out, span{start, stop, first, false})
			i = stop
		case c == '$' || c == '@' || c == '"':
			if stop, ok := scanCSString(s, i); ok {
				line += strings.Count(s[i:stop], "\n")
				out = append(out, span{start, stop, first, true})
				i = stop
			} else {
				i++
			}
		case c == '\'':
			j := i + 1
			for j < len(s) && s[j] != '\'' && s[j] != '\n' {
				if s[j] == '\\' {
					j++
				}
				j++
			}
			if j < len(s) && s[j] == '\'' {
				j++
			}
			out = append(out, span{start, j, first, true})
			i = j
		default:
			i++
		}
	}
	return out
}

func scanCSString(s string, i int) (int, bool) {
	j := i
	verbatim := false
	// 前缀组合：任意个 $（原始插值字符串）以及可选的 @（逐字字符串）
	for j < len(s) && (s[j] == '$' || s[j] == '@') {
		if s[j] == '@' {
			verbatim = true
		}
		j++
	}
	if j >= len(s) || s[j] != '"' {
		return 0, false
	}
	// 原始字符串：非逐字且连续 3 个及以上双引号
	if !verbatim && strings.HasPrefix(s[j:], `"""`) {
		quotes := 0
		for j+quotes < len(s) && s[j+quotes] == '"' {
			quotes++
		}
		closer := strings.Repeat(`"`, quotes)
		if end := strings.Index(s[j+quotes:], closer); end >= 0 {
			return j + quotes + end + quotes, true
		}
		return len(s), true
	}
	j++ // 跳过开头 "
	if verbatim {
		for j < len(s) {
			if s[j] == '"' {
				if j+1 < len(s) && s[j+1] == '"' {
					j += 2 // 逐字字符串中 "" 表示转义引号
					continue
				}
				return j + 1, true
			}
			j++
		}
		return len(s), true
	}
	for j < len(s) {
		if s[j] == '\\' && j+1 < len(s) {
			j += 2
			continue
		}
		if s[j] == '"' {
			return j + 1, true
		}
		if s[j] == '\n' {
			return j, true
		}
		j++
	}
	return len(s), true
}

func comments(src []byte) []spec.Comment {
	var out []spec.Comment
	for _, sp := range scan(string(src)) {
		if !sp.str {
			out = append(out, spec.Comment{Text: string(src[sp.start:sp.end]), Line: sp.line})
		}
	}
	return out
}

func code(src []byte) string {
	b := []byte(string(src))
	for _, sp := range scan(string(src)) {
		for i := sp.start; i < sp.end; i++ {
			if b[i] != '\n' {
				b[i] = ' '
			}
		}
	}
	return string(b)
}
