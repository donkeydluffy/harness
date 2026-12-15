package python

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

// 手写的轻量扫描（ADR-019）：在去掉注释与字符串的源码上逐行识别 import 语句。
// importlib.import_module 等动态 import 认不出来，不报告依赖违规。
var (
	importRe = regexp.MustCompile(`(?m)^[ \t]*import[ \t]+([^\n;]+)`)
	fromRe   = regexp.MustCompile(`(?m)^[ \t]*from[ \t]+(\.*[\w.]*)[ \t]+import\b`)
	nameRe   = regexp.MustCompile(`^[\w.]+`)
)

// Imports 返回 import a.b（逗号分隔的每一项）与 from a.b import c 中的模块路径（相对 import 保留开头的点），按位置排序。
func (Lang) Imports(src []byte) []spec.Import {
	s := syntax.Code(src)
	var out []spec.Import
	for _, l := range lineStarts(s) {
		line := s[l.off:l.end]
		if m := fromRe.FindStringSubmatch(line); m != nil && m[1] != "" {
			out = append(out, spec.Import{Path: m[1], Line: l.n})
			continue
		}
		if m := importRe.FindStringSubmatch(line); m != nil {
			for _, item := range strings.Split(m[1], ",") {
				if name := nameRe.FindString(strings.TrimSpace(item)); name != "" {
					out = append(out, spec.Import{Path: name, Line: l.n})
				}
			}
		}
	}
	return out
}

type lineSpan struct{ off, end, n int }

func lineStarts(s string) []lineSpan {
	var out []lineSpan
	off := 0
	for n := 1; off <= len(s); n++ {
		end := strings.IndexByte(s[off:], '\n')
		if end < 0 {
			out = append(out, lineSpan{off, len(s), n})
			break
		}
		out = append(out, lineSpan{off, off + end, n})
		off += end + 1
	}
	return out
}

func (Lang) ModuleDecl(string, []byte) (string, int, bool) { return "", 0, false }

// srcDirs 是绝对 import 的查找根：项目根，其次语言配置包的源码目录。
var srcDirs = []string{".", "src"}

// Resolve 把 import 路径解析为仓库相对目录：相对 import（开头的点）按 from 所在包目录解析，
// 绝对 import 依次在项目根与 src 下找 a/b.py 或包目录 a/b/；找不到的视为标准库或第三方包。
func (Lang) Resolve(root, from, importPath string) (string, bool) {
	rest := strings.TrimLeft(importPath, ".")
	dots := len(importPath) - len(rest)
	rel := strings.ReplaceAll(rest, ".", "/")
	var bases []string
	if dots > 0 {
		base := path.Dir(from)
		for i := 1; i < dots; i++ {
			if base == "." {
				return "", false
			}
			base = path.Dir(base)
		}
		bases = []string{base}
	} else {
		bases = srcDirs
	}
	exists := func(rel string, dir bool) bool {
		fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		return err == nil && fi.IsDir() == dir
	}
	for _, b := range bases {
		p := path.Join(b, rel)
		if rel != "" && exists(p+".py", false) {
			return path.Dir(p), true
		}
		if exists(p, true) && (rel == "" || p != ".") {
			return p, true
		}
	}
	return "", false
}

var (
	anchorRe = regexp.MustCompile(`^#\s*harness:((?:IF|EVT)-\d+)\s*$`)
	declRe   = regexp.MustCompile(`^(?:@|(?:async\s+)?def\b|class\b)`)
	spaceRe  = regexp.MustCompile(`\s+`)
)

// Anchors 返回 `# harness:IF-n` 与 `# harness:EVT-n` 锚点后的声明：跳过紧随的注释行，下一行须是装饰器、def、
// async def 或 class；IF-n 签名含装饰器到声明行末括号外的 :（不含）为止，EVT-n 额外提取缩进类体字段声明（ADR-044）。
func (Lang) Anchors(p string, src []byte) []spec.Decl {
	stripped := syntax.Strip(src)
	var code string
	orig := strings.Split(string(src), "\n")
	spans := lineStarts(stripped)
	var out []spec.Decl
	for i, l := range orig {
		m := anchorRe.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil {
			continue
		}
		d := spec.Decl{ID: m[1], File: p, Line: i + 1}
		j := i + 1
		for j < len(orig) && strings.HasPrefix(strings.TrimSpace(orig[j]), "#") {
			j++
		}
		if j < len(spans) {
			text := strings.TrimLeft(stripped[spans[j].off:spans[j].end], " \t")
			if declRe.MatchString(text) {
				start := spans[j].end - len(text)
				if strings.HasPrefix(d.ID, "EVT-") {
					if code == "" {
						code = syntax.Code(src)
					}
					d.Signature = eventSignature(stripped, code, spans, start)
				} else {
					d.Signature, d.EntryLine = header(stripped, start)
				}
			}
		}
		out = append(out, d)
	}
	return out
}

// eventSignature 提取领域事件类声明及其缩进字段体，跳过注释与文档字符串并合并跨行括号字段。
func eventSignature(stripped, code string, spans []lineSpan, start int) string {
	depth, colonIdx, classOff := 0, -1, -1
	seenDecl, isClass := false, false
	for i := start; i < len(code); i++ {
		c := code[i]
		switch {
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ')' || c == ']' || c == '}':
			if depth > 0 {
				depth--
			}
		case depth == 0 && !seenDecl && (i == start || code[i-1] == ' ' || code[i-1] == '\t' || code[i-1] == '\n'):
			rest := code[i:]
			if strings.HasPrefix(rest, "class ") || strings.HasPrefix(rest, "class(") || strings.HasPrefix(rest, "class:") {
				seenDecl, isClass, classOff = true, true, i
			} else if strings.HasPrefix(rest, "def ") || strings.HasPrefix(rest, "async ") {
				seenDecl = true
			}
		case depth == 0 && seenDecl && c == ':':
			colonIdx = i
			goto afterHeader
		}
	}
afterHeader:
	if colonIdx < 0 {
		return textscan.NormalizeSpace(stripped[start:])
	}
	hdr := textscan.NormalizeSpace(stripped[start:colonIdx])
	if !isClass {
		return hdr
	}
	classLineIdx := textscan.Line(code, classOff) - 1
	classIndent := indentWidth(code[spans[classLineIdx].off:spans[classLineIdx].end])
	colonLineIdx := textscan.Line(code, colonIdx) - 1
	inline := textscan.NormalizeSpace(stripped[colonIdx+1 : spans[colonLineIdx].end])
	if inline != "" {
		return hdr + ": " + inline
	}
	var stmts []string
	var cur strings.Builder
	bdepth := 0
	for k := colonLineIdx + 1; k < len(spans); k++ {
		sLine := stripped[spans[k].off:spans[k].end]
		cLine := code[spans[k].off:spans[k].end]
		trimS := strings.TrimSpace(sLine)
		trimC := strings.TrimSpace(cLine)
		if bdepth == 0 {
			if trimS == "" || isDocstringLine(trimS, trimC) {
				continue // 跳过空行、注释行与独立文档字符串行（含低缩进多行 docstring 与 r"""..."""）
			}
			if indentWidth(sLine) <= classIndent {
				break
			}
		}
		if cur.Len() > 0 && trimS != "" {
			cur.WriteByte(' ')
		}
		cur.WriteString(trimS)
		for idx := 0; idx < len(cLine); idx++ {
			switch cLine[idx] {
			case '(', '[', '{':
				bdepth++
			case ')', ']', '}':
				if bdepth > 0 {
					bdepth--
				}
			}
		}
		if bdepth == 0 {
			if stmt := textscan.NormalizeSpace(cur.String()); stmt != "" {
				stmts = append(stmts, stmt)
			}
			cur.Reset()
		}
	}
	if stmt := textscan.NormalizeSpace(cur.String()); stmt != "" {
		stmts = append(stmts, stmt)
	}
	if len(stmts) == 0 {
		return hdr
	}
	return hdr + ": " + strings.Join(stmts, "; ")
}

func indentWidth(line string) int {
	n := 0
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case ' ':
			n++
		case '\t':
			n += 4
		default:
			return n
		}
	}
	return n
}

func isDocstringLine(trimS, trimC string) bool {
	if trimC == "" {
		return true
	}
	switch strings.ToLower(trimC) {
	case "r", "u", "b", "f", "rb", "br", "rf", "fr":
		rest := strings.TrimLeft(trimS, "rRuUbBfF")
		return strings.HasPrefix(rest, `"`) || strings.HasPrefix(rest, `'`)
	}
	return false
}

// header 从 start 扫描装饰器与 def/class 行，到 def/class 之后括号外的 : 为止；返回规范化的签名，
// 以及函数体第一条内容所在行（class 为 0）。
func header(s string, start int) (string, int) {
	depth, end, entry := 0, len(s), 0
	var q byte
	seenDecl, isDef := false, false
scan:
	for i := start; i < len(s); i++ {
		c := s[i]
		switch {
		case q != 0:
			if c == '\\' {
				i++
			} else if c == q {
				q = 0
			}
		case c == '"' || c == '\'':
			q = c
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ')' || c == ']' || c == '}':
			depth--
		case depth == 0 && !seenDecl && (i == start || s[i-1] == ' ' || s[i-1] == '\t' || s[i-1] == '\n'):
			rest := s[i:]
			if strings.HasPrefix(rest, "def ") || strings.HasPrefix(rest, "async ") {
				seenDecl, isDef = true, true
			} else if strings.HasPrefix(rest, "class ") || strings.HasPrefix(rest, "class(") {
				seenDecl = true
			}
		case depth == 0 && seenDecl && c == ':':
			end = i
			if isDef {
				if k := strings.IndexFunc(s[i+1:], func(r rune) bool { return r != ' ' && r != '\t' && r != '\n' && r != '\r' }); k >= 0 {
					entry = textscan.Line(s, i+1+k)
				}
			}
			break scan
		}
	}
	return strings.TrimSpace(spaceRe.ReplaceAllString(s[start:end], " ")), entry
}
