package swift

import (
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// span 是注释或字符串字面量的字节范围。
type span struct {
	start, end, line int
	str              bool // 字符串字面量；否则为注释
}

// scan 返回 Swift 源码中的注释与字符串字面量范围（AC-062-3，ADR-034）：
// 识别 `//`（含 `///`）行注释、可嵌套的 `/* */` 块注释；跳过普通字符串、`"""` 多行字符串与
// `#` 个数配对的 `#"…"#`、`#"""…"""#` 原始字符串。
func scan(s string) []span {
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
			depth := 0
			for i < len(s) {
				switch {
				case strings.HasPrefix(s[i:], "/*"):
					depth++
					i += 2
				case strings.HasPrefix(s[i:], "*/"):
					depth--
					i += 2
				default:
					if s[i] == '\n' {
						line++
					}
					i++
				}
				if depth == 0 {
					break
				}
			}
			out = append(out, span{start, i, first, false})
		case c == '#' || c == '"':
			if stop, ok := scanString(s, i); ok {
				line += strings.Count(s[i:stop], "\n")
				out = append(out, span{start, stop, first, true})
				i = stop
			} else {
				i++
			}
		default:
			i++
		}
	}
	return out
}

// scanString 从 s[i] 扫描 Swift 字符串字面量（普通、多行 `"""` 与带任意个 `#` 的原始字符串）。
func scanString(s string, i int) (int, bool) {
	hashes := 0
	for i+hashes < len(s) && s[i+hashes] == '#' {
		hashes++
	}
	q := i + hashes
	if q >= len(s) || s[q] != '"' {
		return 0, false
	}
	delim := `"`
	if strings.HasPrefix(s[q:], `"""`) {
		delim = `"""`
	}
	j := q + len(delim)
	closer := delim + strings.Repeat("#", hashes)
	esc := `\` + strings.Repeat("#", hashes)
	for j < len(s) {
		if strings.HasPrefix(s[j:], esc) && j+len(esc) < len(s) {
			j += len(esc) + 1
			continue
		}
		if strings.HasPrefix(s[j:], closer) {
			return j + len(closer), true
		}
		j++
	}
	return len(s), true
}

// comments 返回源码中的注释及起始行号。
func comments(src []byte) []spec.Comment {
	var out []spec.Comment
	for _, sp := range scan(string(src)) {
		if !sp.str {
			out = append(out, spec.Comment{Text: string(src[sp.start:sp.end]), Line: sp.line})
		}
	}
	return out
}

// code 返回把注释与字面量都替换为空格的源码，字节偏移与行号不变。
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
