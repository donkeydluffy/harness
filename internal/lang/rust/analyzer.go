package rust

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

// 手写的轻量扫描（ADR-019、ADR-031）：在去掉注释与字面量的源码上识别 use 与 mod 声明。
var (
	useRe = regexp.MustCompile(`(?:^|[\s;{}])use\s+([^;]+);`)
	modRe = regexp.MustCompile(`(?m)^[ \t]*(?:pub(?:\s*\([^)]*\))?\s+)?mod\s+(\w+)\s*;`)
	// inlineModRe 匹配内联模块 `mod 名称 {` 的开头（含可见性修饰），捕获模块名（T-301）。
	inlineModRe = regexp.MustCompile(`(?:^|[\s;{}])mod\s+(\w+)\s*\{`)
)

// Imports 返回 use 路径（`{}` 分组展开第一级，去掉 as 改名、`::*` 与 `::self`）与 `mod x;`（记为 mod:x），按位置排序。
// 内联模块 `mod 名称 { … }` 中的 self、super 换算为相对文件模块的路径（inlineRelative）。
func (Lang) Imports(src []byte) []spec.Import {
	s := code(src)
	type at struct {
		off int
		p   string
	}
	inline := inlineMods(s)
	var items []at
	for _, m := range useRe.FindAllStringSubmatchIndex(s, -1) {
		depth := 0
		for _, r := range inline {
			if r.open < m[0] && m[0] < r.end {
				depth++
			}
		}
		for _, it := range useTree(s[m[2]:m[3]], m[2]) {
			items = append(items, at{it.off, inlineRelative(it.p, depth)})
		}
	}
	for _, m := range modRe.FindAllStringSubmatchIndex(s, -1) {
		var parts []string
		for _, r := range inline {
			if r.open < m[2] && m[2] < r.end {
				parts = append(parts, r.name)
			}
		}
		parts = append(parts, s[m[2]:m[3]])
		items = append(items, at{m[2], "mod:" + strings.Join(parts, "/")})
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

type inlineMod struct {
	open, end int
	name      string
}

// inlineMods 返回内联模块 `mod 名称 { … }` 的花括号范围与模块名（按外层到内层顺序）；s 为去掉注释与字面量的源码。
func inlineMods(s string) []inlineMod {
	var out []inlineMod
	for _, m := range inlineModRe.FindAllStringSubmatchIndex(s, -1) {
		open, depth := m[1]-1, 0
		end := len(s)
		for j := open; j < len(s); j++ {
			if s[j] == '{' {
				depth++
			} else if s[j] == '}' {
				if depth--; depth == 0 {
					end = j
					break
				}
			}
		}
		out = append(out, inlineMod{open: open, end: end, name: s[m[2]:m[3]]})
	}
	return out
}

// inlineRelative 把位于 depth 层内联模块中的 use 路径换算为相对文件模块的路径：开头的 super 先抵消内联层数，
// 抵消后剩余的 super 照常向上；指向内联模块自身或其中条目的路径（self::…，或 super 少于层数）记为 self，即本文件。
func inlineRelative(p string, depth int) string {
	segs := strings.Split(p, "::")
	if depth == 0 || segs[0] != "self" && segs[0] != "super" {
		return p
	}
	k := 0
	for k < len(segs) && segs[k] == "super" {
		k++
	}
	if k < depth {
		return "self"
	}
	rest := segs[k:]
	if k == depth {
		return strings.Join(append([]string{"self"}, rest...), "::")
	}
	ups := make([]string, k-depth)
	for i := range ups {
		ups[i] = "super"
	}
	return strings.Join(append(ups, rest...), "::")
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
	sectionRe   = regexp.MustCompile(`^\s*\[([^\]]+)\]`)
	keyRe       = regexp.MustCompile(`^\s*([\w-]+)\s*=\s*(.*)$`)
	strValRe    = regexp.MustCompile(`^"([^"]*)"`)
	inlineRe    = regexp.MustCompile(`\b(path|package)\s*=\s*"([^"]*)"`)
	wsTrueRe    = regexp.MustCompile(`\bworkspace\s*=\s*true\b`)
	workspaceRe = regexp.MustCompile(`(?m)^\s*\[workspace\]`)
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

// pathDep 是 Cargo.toml 中一个依赖的 path 或 workspace = true 引用；name 为代码中的 crate 名（- 换成 _）。
type pathDep struct {
	path      string
	workspace bool
}

// pathDeps 返回 Cargo.toml 中 sections 段（含 [段.名称] 子表）里带 path 或 workspace = true 的依赖。
func pathDeps(src string, sections ...string) map[string]pathDep {
	out := map[string]pathDep{}
	section, sub := "", ""
	in := func(s string) bool {
		for _, x := range sections {
			if s == x || strings.HasSuffix(s, "."+x) && strings.HasPrefix(s, "target.") {
				return true
			}
		}
		return false
	}
	for _, l := range strings.Split(src, "\n") {
		if m := sectionRe.FindStringSubmatch(l); m != nil {
			section, sub = strings.TrimSpace(m[1]), ""
			if i := strings.LastIndexByte(section, '.'); i > 0 && in(section[:i]) {
				section, sub = section[:i], section[i+1:]
			}
			continue
		}
		m := keyRe.FindStringSubmatch(l)
		if m == nil || !in(section) {
			continue
		}
		name, val := m[1], m[2]
		if sub != "" { // [dependencies.name] 子表中的 path = "…"、workspace = true
			name, val = sub, m[1]+" = "+m[2]
		}
		d := out[crateName(name)]
		for _, kv := range inlineRe.FindAllStringSubmatch(val, -1) {
			if kv[1] == "path" {
				d.path = kv[2]
			}
		}
		d.workspace = d.workspace || wsTrueRe.MatchString(val)
		if d.path != "" || d.workspace {
			out[crateName(name)] = d
		}
	}
	return out
}

func crateName(s string) string { return strings.ReplaceAll(s, "-", "_") }

// Resolve 把 use 路径或 mod:x 解析为仓库相对路径（ADR-031）：crate::、self::、super:: 与 mod 在同一 crate 的 src 下查找，
// 首段为 Cargo.toml 中 path 依赖（含 workspace = true 引用 workspace.dependencies 中的 path 依赖）的 crate 名时
// 在该 crate 的 src 下查找；取最长匹配的 .rs 文件或 mod.rs，没有匹配时为查找根对应的模块文件（crate 根为 lib.rs
// 或 main.rs，其他为同名 .rs 或 mod.rs），模块文件也不存在时为查找根目录。标准库与第三方 crate 不解析。
func (Lang) Resolve(root, from, importPath string) (string, bool) {
	exists := func(rel string, dir bool) bool { return exists(root, rel, dir) }
	crate := path.Dir(from)
	for !exists(path.Join(crate, "Cargo.toml"), false) {
		if crate == "." || crate == "/" {
			return "", false
		}
		crate = path.Dir(crate)
	}
	src := path.Join(crate, "src")
	if name, ok := strings.CutPrefix(importPath, "mod:"); ok {
		for _, p := range []string{path.Join(modDir(from), name+".rs"), path.Join(modDir(from), name, "mod.rs")} {
			if exists(p, false) {
				return p, true
			}
		}
		return "", false
	}
	segs := strings.Split(importPath, "::")
	var base string
	crateRoot := false // base 是否为 crate 的 src 目录
	switch segs[0] {
	case "crate":
		base, segs = src, segs[1:]
	case "self", "super":
		base = modDir(from)
		for len(segs) > 0 && (segs[0] == "self" || segs[0] == "super") {
			if segs[0] == "super" {
				if base == src {
					return "", false
				}
				base = path.Dir(base)
			}
			segs = segs[1:]
		}
	default:
		dir, ok := depDir(root, crate, segs[0])
		if !ok {
			return "", false
		}
		base, segs, crateRoot = path.Join(dir, "src"), segs[1:], true
	}
	crateRoot = crateRoot || base == src
	for k := len(segs); k > 0; k-- {
		p := path.Join(append([]string{base}, segs[:k]...)...)
		if exists(p+".rs", false) {
			return p + ".rs", true
		}
		if exists(path.Join(p, "mod.rs"), false) {
			return path.Join(p, "mod.rs"), true
		}
	}
	if !exists(base, true) {
		return "", false
	}
	// 没有匹配的子模块文件：条目定义在查找根对应的模块文件中（crate 根为 lib.rs 或 main.rs）。
	files := []string{base + ".rs", path.Join(base, "mod.rs")}
	if crateRoot {
		files = []string{path.Join(base, "lib.rs"), path.Join(base, "main.rs")}
	}
	for _, f := range files {
		if exists(f, false) {
			return f, true
		}
	}
	return base, true
}

// exists 判断仓库相对路径是否存在且类型一致；文件名按大小写精确比较（macOS 默认文件系统不区分大小写，
// 否则 store::Db 会匹配到 store/db.rs）。
func exists(root, rel string, dir bool) bool {
	full := filepath.Join(root, filepath.FromSlash(rel))
	fi, err := os.Stat(full)
	if err != nil || fi.IsDir() != dir {
		return false
	}
	if rel == "." || rel == "" {
		return true
	}
	entries, err := os.ReadDir(filepath.Dir(full))
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.Name() == filepath.Base(full) {
			return true
		}
	}
	return false
}

// modDir 返回文件对应模块的子模块目录：lib.rs、main.rs、mod.rs 为所在目录，其余为去掉 .rs 的同名目录。
func modDir(from string) string {
	switch path.Base(from) {
	case "lib.rs", "main.rs", "mod.rs":
		return path.Dir(from)
	}
	return strings.TrimSuffix(from, ".rs")
}

// depDir 返回 crate 的 Cargo.toml 中名为 name 的 path 依赖所在目录；workspace = true 时到上层 workspace 根的
// [workspace.dependencies] 中查找。
func depDir(root, crate, name string) (string, bool) {
	read := func(dir string) string {
		b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(dir), "Cargo.toml"))
		return string(b)
	}
	d, ok := pathDeps(read(crate), "dependencies", "dev-dependencies", "build-dependencies")[name]
	if !ok {
		return "", false
	}
	if d.path != "" {
		return path.Join(crate, d.path), true
	}
	for ws := crate; ; ws = path.Dir(ws) {
		if txt := read(ws); workspaceRe.MatchString(txt) {
			if w, ok := pathDeps(txt, "workspace.dependencies")[name]; ok && w.path != "" {
				return path.Join(ws, w.path), true
			}
			return "", false
		}
		if ws == "." {
			return "", false
		}
	}
}

var (
	anchorRe = regexp.MustCompile(`^//[/!]?\s*harness:((?:IF|EVT)-\d+)\s*$`)
	declRe   = regexp.MustCompile(`^pub(?:\s*\([^)]*\))?\s+(?:(?:const|async|unsafe|extern(?:\s+"[^"]*")?)\s+)*(fn|trait|struct|enum|type)\b`)
)

// Anchors 返回 `// harness:IF-n` 与 `// harness:EVT-n` 锚点后的声明：跳过紧随的注释与属性（#[…]），下一个条目须是
// pub（含 pub(crate)）的 fn、trait、struct、enum 或 type；IF-n 签名到括号外的 `{` 或 `;` 为止，
// EVT-n 提取包含完整 Payload 字段定义的 `{ ... }`（或元组结构体/类型别名至 `;`）规范化签名（ADR-044）。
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
		if at < len(stripped) {
			if loc := declRe.FindStringSubmatchIndex(stripped[at:]); loc != nil && loc[0] == 0 {
				if strings.HasPrefix(d.ID, "EVT-") {
					d.Signature, _ = textscan.BlockSignature(stripped, cd, at)
				} else {
					d.Signature, d.EntryLine = signature(stripped, cd, at, stripped[at+loc[2]:at+loc[3]] == "fn")
				}
			}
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
		if off >= len(cd) || !strings.HasPrefix(cd[off:], "#[") {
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
