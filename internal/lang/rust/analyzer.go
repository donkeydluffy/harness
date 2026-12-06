package rust

import (
	"path"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// 手写的轻量扫描（ADR-019、ADR-031）：在去掉注释与字面量的源码上识别 use 与 mod 声明。
var (
	useRe = regexp.MustCompile(`(?:^|[\s;{}])use\s+([^;]+);`)
	modRe = regexp.MustCompile(`(?m)^[ \t]*(?:pub(?:\s*\([^)]*\))?\s+)?mod\s+(\w+)\s*;`)
)

// Imports 返回 use 路径（`{}` 分组展开第一级，去掉 as 改名、`::*` 与 `::self`）与 `mod x;`（记为 mod:x），按位置排序。
func (Lang) Imports(src []byte) []spec.Import {
	s := code(src)
	type at struct {
		off int
		p   string
	}
	var items []at
	for _, m := range useRe.FindAllStringSubmatchIndex(s, -1) {
		for _, it := range useTree(s[m[2]:m[3]], m[2]) {
			items = append(items, at{it.off, it.p})
		}
	}
	for _, m := range modRe.FindAllStringSubmatchIndex(s, -1) {
		items = append(items, at{m[2], "mod:" + s[m[2]:m[3]]})
	}
	var out []spec.Import
	for len(items) > 0 { // 按偏移排序（条目少，选择排序即可）
		k := 0
		for i := range items {
			if items[i].off < items[k].off {
				k = i
			}
		}
		out = append(out, spec.Import{Path: items[k].p, Line: strings.Count(s[:items[k].off], "\n") + 1})
		items = append(items[:k], items[k+1:]...)
	}
	return out
}

type useItem struct {
	off int
	p   string
}

// useTree 展开 use 树的第一级分组：a::{b::C, d::{E, F}, self} → a::b::C、a::d、a。
func useTree(t string, off int) []useItem {
	i := strings.IndexByte(t, '{')
	if i < 0 {
		if p := usePath(t); p != "" {
			return []useItem{{off + len(t) - len(strings.TrimLeft(t, " \t\r\n")), p}}
		}
		return nil
	}
	prefix := usePath(t[:i])
	end := strings.LastIndexByte(t, '}')
	if end < i {
		end = len(t)
	}
	var out []useItem
	depth, start := 0, i+1
	for j := i + 1; j <= end; j++ {
		if j < end && t[j] == '{' {
			depth++
		}
		if j < end && t[j] == '}' {
			depth--
		}
		if j < end && (t[j] != ',' || depth > 0) {
			continue
		}
		item := t[start:j]
		start = j + 1
		if k := strings.IndexByte(item, '{'); k >= 0 {
			item = item[:k]
		}
		p := usePath(item)
		lead := len(item) - len(strings.TrimLeft(item, " \t\r\n"))
		switch {
		case strings.TrimSpace(item) == "":
			continue
		case p == "":
			p = prefix
		case prefix != "":
			p = prefix + "::" + p
		}
		if p != "" {
			out = append(out, useItem{off + j - len(item) + lead, p})
		}
	}
	return out
}

var asRe = regexp.MustCompile(`\s+as\s+\w+\s*$`)

// usePath 规范化一段 use 路径：去掉空白、as 改名、开头的 ::、结尾的 ::、::* 与 ::self。
func usePath(s string) string {
	s = asRe.ReplaceAllString(s, "")
	s = strings.Join(strings.Fields(s), "")
	s = strings.TrimPrefix(s, "::")
	if s == "self" || s == "*" {
		return ""
	}
	for _, suf := range []string{"::*", "::self", "::"} {
		s = strings.TrimSuffix(s, suf)
	}
	return s
}

var (
	sectionRe = regexp.MustCompile(`^\s*\[([^\]]+)\]`)
	keyRe     = regexp.MustCompile(`^\s*([\w-]+)\s*=\s*(.*)$`)
	strValRe  = regexp.MustCompile(`^"([^"]*)"`)
)

// ModuleDecl 返回 Cargo.toml 中 [package] 的 name 及其行号。
func (Lang) ModuleDecl(p string, src []byte) (string, int, bool) {
	if path.Base(p) != "Cargo.toml" {
		return "", 0, false
	}
	section := ""
	for i, l := range strings.Split(string(src), "\n") {
		if m := sectionRe.FindStringSubmatch(l); m != nil {
			section = strings.TrimSpace(m[1])
			continue
		}
		if m := keyRe.FindStringSubmatch(l); m != nil && section == "package" && m[1] == "name" {
			if v := strValRe.FindStringSubmatch(m[2]); v != nil {
				return v[1], i + 1, true
			}
		}
	}
	return "", 0, false
}

// Resolve 把 use 路径或 mod:x 解析为仓库相对路径；按 crate、模块与 path 依赖解析的部分在下一次提交加入。
func (Lang) Resolve(root, from, importPath string) (string, bool) { return "", false }

var (
	anchorRe = regexp.MustCompile(`^//[/!]?\s*harness:(IF-\d+)\s*$`)
	declRe   = regexp.MustCompile(`^pub(?:\s*\([^)]*\))?\s+(?:(?:const|async|unsafe|extern(?:\s+"[^"]*")?)\s+)*(fn|trait|struct|enum|type)\b`)
)

// Anchors 返回 `// harness:IF-n` 锚点后的声明：跳过紧随的注释与属性（#[…]），下一个条目须是 pub（含 pub(crate)）的
// fn、trait、struct、enum 或 type；签名到括号外的 `{` 或 `;` 为止，fn 的入口行为 `{` 之后第一个字符所在的行。
func (Lang) Anchors(p string, src []byte) []spec.Decl {
	orig := strings.Split(string(src), "\n")
	stripped := stripComments(src) // 去掉注释，保留字符串（如 extern "C"）
	cd := code(src)
	offs := make([]int, len(orig)+1)
	for i, l := range orig {
		offs[i+1] = offs[i] + len(l) + 1
	}
	var out []spec.Decl
	for i, l := range orig {
		m := anchorRe.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil {
			continue
		}
		d := spec.Decl{ID: m[1], File: p, Line: i + 1}
		at := skipAttrs(cd, offs[i+1])
		if loc := declRe.FindStringSubmatchIndex(stripped[at:]); loc != nil && loc[0] == 0 {
			d.Signature, d.EntryLine = signature(stripped, cd, at, stripped[at+loc[2]:at+loc[3]] == "fn")
		}
		out = append(out, d)
	}
	return out
}

// skipAttrs 从 off 开始跳过空白与属性 #[…]（括号配对），返回下一个条目的偏移。
func skipAttrs(cd string, off int) int {
	for {
		for off < len(cd) && strings.ContainsRune(" \t\r\n", rune(cd[off])) {
			off++
		}
		if !strings.HasPrefix(cd[off:], "#[") {
			return off
		}
		depth := 0
		for off < len(cd) {
			c := cd[off]
			off++
			if c == '[' {
				depth++
			} else if c == ']' {
				if depth--; depth == 0 {
					break
				}
			}
		}
	}
}

// signature 返回从 start 到括号外第一个 `{` 或 `;` 的规范化声明，以及 fn 体的入口行（非 fn 或没有函数体时为 0）。
func signature(stripped, cd string, start int, fn bool) (string, int) {
	depth, end := 0, len(cd)
	for i := start; i < len(cd); i++ {
		c := cd[i]
		if c == '(' || c == '[' {
			depth++
		} else if c == ')' || c == ']' {
			depth--
		} else if depth == 0 && (c == '{' || c == ';') {
			end = i
			break
		}
	}
	sig := strings.Join(strings.Fields(stripped[start:end]), " ")
	entry := 0
	if fn && end < len(cd) && cd[end] == '{' {
		if k := strings.IndexFunc(cd[end+1:], func(r rune) bool { return !strings.ContainsRune(" \t\r\n", r) }); k >= 0 {
			entry = strings.Count(cd[:end+1+k], "\n") + 1
		}
	}
	return sig, entry
}

// stripComments 返回把注释替换为空格的源码（保留字面量），字节偏移与行号不变。
func stripComments(src []byte) string {
	b := []byte(string(src))
	for _, sp := range scan(string(src)) {
		for i := sp.start; i < sp.end && !sp.str; i++ {
			if b[i] != '\n' {
				b[i] = ' '
			}
		}
	}
	return string(b)
}
