package rust

import (
	"strings"
	"unicode/utf8"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// span 是注释或字符串字面量的字节范围。
type span struct {
	start, end, line int
	str              bool // 字符串或字符字面量；否则为注释
}

// scan 返回 Rust 源码中的注释与字面量范围（ADR-031）：`//` 行注释（含 `///`、`//!`），
// 可嵌套的 `/* */` 块注释，普通字符串、字节字符串、raw string（r#"…"#，# 个数配对）与字符字面量；
// 单引号后是标识符且其后不是单引号时为生命周期或标签，不当作字面量。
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
			continue
		case strings.HasPrefix(s[i:], "//"):
			end := strings.IndexByte(s[i:], '\n')
			if end < 0 {
				end = len(s) - i
			}
			i += end
			out = append(out, span{start, i, first, false})
			continue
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
			continue
		}
		if identByte(c) && (i == 0 || !identByte(s[i-1])) {
			if n := rawPrefix(s[i:]); n > 0 {
				closer := "\"" + strings.Repeat("#", strings.Count(s[i:i+n], "#"))
				end := strings.Index(s[i+n:], closer)
				stop := len(s)
				if end >= 0 {
					stop = i + n + end + len(closer)
				}
				line += strings.Count(s[i:stop], "\n")
				out = append(out, span{start, stop, first, true})
				i = stop
				continue
			}
		}
		switch c {
		case '"':
			i++
			for i < len(s) && s[i] != '"' {
				if s[i] == '\\' {
					i++
				}
				if i < len(s) && s[i] == '\n' {
					line++
				}
				i++
			}
			i++
			if i > len(s) {
				i = len(s)
			}
			out = append(out, span{start, i, first, true})
		case '\'':
			if end := charEnd(s, i); end > 0 {
				out = append(out, span{start, end, first, true})
				i = end
			} else {
				i++ // 生命周期或标签
			}
		default:
			i++
		}
	}
	return out
}

// rawPrefix 返回 raw string 开头（r"、r#"、br##"、cr" 等）的长度；不是 raw string 时返回 0。
func rawPrefix(s string) int {
	j := 0
	if j < len(s) && (s[j] == 'b' || s[j] == 'c') {
		j++
	}
	if j >= len(s) || s[j] != 'r' {
		return 0
	}
	j++
	for j < len(s) && s[j] == '#' {
		j++
	}
	if j < len(s) && s[j] == '"' {
		return j + 1
	}
	return 0
}

// charEnd 返回从 s[i] 的单引号开始的字符字面量的结束位置；是生命周期或标签时返回 0。
func charEnd(s string, i int) int {
	j := i + 1
	if j >= len(s) {
		return 0
	}
	if s[j] == '\\' {
		for j += 2; j < len(s) && s[j] != '\'' && s[j] != '\n'; j++ {
		}
		if j < len(s) && s[j] == '\'' {
			return j + 1
		}
		return 0
	}
	_, n := utf8.DecodeRuneInString(s[j:])
	if j+n < len(s) && s[j+n] == '\'' && s[j] != '\n' {
		return j + n + 1
	}
	return 0
}

func identByte(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80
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
