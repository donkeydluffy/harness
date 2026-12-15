package typescript

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

// 手写的轻量扫描（ADR-019）：在去掉注释的源码上按 token 形状识别 import 与锚点后的声明。
// 动态拼接的路径、模板字符串、tsconfig 的 paths 别名认不出来，按第三方处理。
var importRes = []*regexp.Regexp{
	regexp.MustCompile("(?:^|[^.\\w$])(?:import|export)\\b[^;\"'`]*?\\bfrom\\s*([\"'])([^\"'\\n]+)[\"']"),
	regexp.MustCompile(`(?:^|[^.\w$])import\s*(["'])([^"'\n]+)["']`),
	regexp.MustCompile(`(?:^|[^.\w$])(?:require|import)\s*\(\s*(["'])([^"'\n]+)["']\s*\)`),
}

// Imports 返回 import、export ... from、require 与动态 import 的字符串字面量，按出现位置排序。
func (Lang) Imports(src []byte) []spec.Import {
	s := syntax.Strip(src)
	type hit struct {
		off  int
		path string
	}
	seen := map[int]bool{}
	var hits []hit
	for _, re := range importRes {
		for _, m := range re.FindAllStringSubmatchIndex(s, -1) {
			if off := m[2]; !seen[off] && !inString(s, off) {
				seen[off] = true
				hits = append(hits, hit{off, s[m[4]:m[5]]})
			}
		}
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].off < hits[j].off })
	out := make([]spec.Import, 0, len(hits))
	for _, h := range hits {
		out = append(out, spec.Import{Path: h.path, Line: textscan.Line(s, h.off)})
	}
	return out
}

// inString 判断偏移 off 是否位于本行一个未闭合的字符串字面量内（如 "import a from './x'" 这样的字符串）。
func inString(s string, off int) bool {
	start := strings.LastIndexByte(s[:off], '\n') + 1
	var q byte
	for i := start; i < off; i++ {
		switch c := s[i]; {
		case q != 0 && c == '\\':
			i++
		case q != 0 && c == q:
			q = 0
		case q == 0 && (c == '"' || c == '\'' || c == '`'):
			q = c
		}
	}
	return q != 0
}

func (Lang) ModuleDecl(string, []byte) (string, int, bool) { return "", 0, false }

var resolveExts = []string{".ts", ".tsx", ".mts", ".cts", ".d.ts", ".js", ".jsx", ".mjs", ".cjs"}

// Resolve 把以 . 开头的相对路径按 from 所在目录解析，补全扩展名与 index，返回目标文件所在目录；
// 其余视为第三方包，ok 为 false。
func (Lang) Resolve(root, from, importPath string) (string, bool) {
	if !strings.HasPrefix(importPath, ".") {
		return "", false
	}
	p := path.Join(path.Dir(from), importPath)
	if p == ".." || strings.HasPrefix(p, "../") {
		return "", false
	}
	isFile := func(rel string) bool {
		fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		return err == nil && !fi.IsDir()
	}
	if isFile(p) {
		return path.Dir(p), true
	}
	for _, ext := range resolveExts {
		if isFile(p + ext) {
			return path.Dir(p), true
		}
	}
	for _, ext := range resolveExts {
		if isFile(p + "/index" + ext) {
			return p, true
		}
	}
	return "", false
}

var (
	anchorRe = regexp.MustCompile(`^//\s*harness:((?:IF|EVT)-\d+)\s*$`)
	declRe   = regexp.MustCompile(`^(?:export\s+(?:default\s+)?)?(?:declare\s+)?(?:abstract\s+)?(?:async\s+)?(function\b|class\b|interface\b|type\b|enum\b|const\s+enum\b)|^export\s+(?:const|let)\b`)
	spaceRe  = regexp.MustCompile(`\s+`)
)

// Anchors 返回 `// harness:IF-n` 与 `// harness:EVT-n` 锚点后的声明：跳过紧随的注释行，下一行须是 function、class、
// interface、type、enum 或 export const 声明；IF-n 签名到函数体或类体的 {（不含）为止（type 到 ; 为止），
// EVT-n 提取包含完整 Payload 字段定义的 `{ ... }` 规范化类型签名（ADR-044）。
func (Lang) Anchors(p string, src []byte) []spec.Decl {
	stripped := syntax.Strip(src)
	var code string
	orig := strings.Split(string(src), "\n")
	lines := strings.Split(stripped, "\n")
	offsets := make([]int, len(lines)+1)
	for i, l := range lines {
		offsets[i+1] = offsets[i] + len(l) + 1
	}
	var out []spec.Decl
	for i, l := range orig {
		m := anchorRe.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil {
			continue
		}
		d := spec.Decl{ID: m[1], File: p, Line: i + 1}
		j := i + 1
		for j < len(orig) && isComment(orig[j]) {
			j++
		}
		if j < len(lines) {
			text := strings.TrimLeft(lines[j], " \t")
			if dm := declRe.FindStringSubmatch(text); dm != nil {
				start := offsets[j] + len(lines[j]) - len(text)
				isType := strings.HasPrefix(dm[1], "type")
				if strings.HasPrefix(d.ID, "EVT-") {
					if code == "" {
						code = syntax.Code(src)
					}
					if isType {
						d.Signature = typePayloadSignature(stripped, code, start)
					} else {
						d.Signature, _ = textscan.BlockSignature(stripped, code, start)
					}
				} else {
					d.Signature, d.EntryLine = signature(stripped, start, isType)
					if dm[1] != "" && !strings.HasPrefix(dm[1], "function") {
						d.EntryLine = 0 // 只有函数与 export const 有入口行
					}
				}
			}
		}
		out = append(out, d)
	}
	return out
}

// typePayloadSignature 提取 `type Name = ...` 形式的领域事件签名，保留泛型与完整对象字段体并兼容交集/联合及无尾部分号风格。
func typePayloadSignature(stripped, code string, start int) string {
	pdepth, bdepth, end := 0, 0, len(code)
	seenEq := false
	for i := start; i < len(code); i++ {
		c := code[i]
		switch c {
		case '(', '[', '<':
			pdepth++
		case ')', ']':
			if pdepth > 0 {
				pdepth--
			}
		case '>':
			if pdepth > 0 && (i == start || code[i-1] != '=') {
				pdepth--
			}
		case '{':
			bdepth++
		case '}':
			if bdepth > 0 {
				bdepth--
				if bdepth == 0 && pdepth == 0 && seenEq {
					next := strings.TrimLeft(code[i+1:], " \t\r\n")
					if next == "" || (next[0] != '&' && next[0] != '|' && next[0] != '[' && next[0] != '?' && next[0] != ':' && next[0] != ';') {
						end = i + 1
						goto done
					}
				}
			}
		case '=':
			if pdepth == 0 && bdepth == 0 && (i+1 >= len(code) || code[i+1] != '>') {
				seenEq = true
			}
		case ';':
			if pdepth == 0 && bdepth == 0 {
				end = i
				goto done
			}
		case '\n':
			if pdepth == 0 && bdepth == 0 && seenEq {
				prev := strings.TrimRight(stripped[start:i], " \t\r")
				next := strings.TrimLeft(code[i+1:], " \t\r\n")
				prevCont := len(prev) > 0 && strings.ContainsRune("=&|?:,", rune(prev[len(prev)-1]))
				nextCont := len(next) > 0 && strings.ContainsRune("&|?:[{;", rune(next[0]))
				if !prevCont && !nextCont {
					end = i
					goto done
				}
			}
		}
	}
done:
	return textscan.NormalizeSpace(stripped[start:end])
}

func isComment(l string) bool {
	t := strings.TrimSpace(l)
	return strings.HasPrefix(t, "//") || strings.HasPrefix(t, "/*") || strings.HasPrefix(t, "*")
}

// signature 从 start 扫描到括号外的 {（type 声明为 ;），返回规范化的签名与函数体第一条内容所在行。
func signature(s string, start int, isType bool) (string, int) {
	depth, end, entry := 0, len(s), 0
	var q byte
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
		case c == '"' || c == '\'' || c == '`':
			q = c
		case c == '(' || c == '[' || (isType && c == '{'):
			depth++
		case c == ')' || c == ']' || (isType && c == '}'):
			depth--
		case depth == 0 && c == ';':
			end = i
			break scan
		case depth == 0 && c == '{':
			end = i
			if k := strings.IndexFunc(s[i+1:], func(r rune) bool { return r != ' ' && r != '\t' && r != '\n' && r != '\r' }); k >= 0 {
				entry = textscan.Line(s, i+1+k)
			}
			break scan
		}
	}
	return strings.TrimSpace(spaceRe.ReplaceAllString(s[start:end], " ")), entry
}
