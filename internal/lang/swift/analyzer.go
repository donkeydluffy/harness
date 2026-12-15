package swift

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

var (
	importRe     = regexp.MustCompile(`^\s*(?:@testable\s+)?(?:(?:public|internal|package|private|fileprivate)\s+)?import\s+(?:(?:typealias|struct|class|enum|protocol|let|var|func)\s+)?([A-Za-z_]\w*)(?:\.[A-Za-z_]\w*)*\b`)
	pkgNameRe    = regexp.MustCompile(`\bname\s*:\s*"([^"]+)"`)
	pkgPathRe    = regexp.MustCompile(`\bpath\s*:\s*"([^"]+)"`)
	pkgTargetsRe = regexp.MustCompile(`\btargets\s*:\s*\[([^\]]*)\]`)
	quotedRe     = regexp.MustCompile(`"([^"]+)"`)
	anchorRe     = regexp.MustCompile(`^///?\s*harness:((?:IF|EVT)-\d+)\s*$`)
	declRe       = regexp.MustCompile(`^(?:public|open)\s+(?:(?:final|indirect|static|class|override|mutating|nonmutating|nonisolated|distributed)\s+)*(func|protocol|struct|class|enum)\b`)
	evtDeclRe    = regexp.MustCompile(`^(?:public|open)\s+(?:(?:final|indirect|nonisolated|distributed)\s+)*actor\b`)
)

// Imports 提取 Swift 源码中的 import 语句（含 @testable import）（IF-035，AC-062-5）。
func (Lang) Imports(src []byte) []spec.Import {
	var out []spec.Import
	for i, l := range strings.Split(code(src), "\n") {
		if m := importRe.FindStringSubmatch(l); m != nil {
			out = append(out, spec.Import{Path: m[1], Line: i + 1})
		}
	}
	return out
}

// ModuleDecl 返回 Package.swift 中 Package(name: "...") 的包名及其行号（IF-035，AC-062-5）。
func (Lang) ModuleDecl(p string, src []byte) (string, int, bool) {
	if path.Base(p) != "Package.swift" {
		return "", 0, false
	}
	stripped := stripComments(src)
	idx := strings.Index(stripped, "Package(")
	if idx < 0 {
		return "", 0, false
	}
	loc := pkgNameRe.FindStringSubmatchIndex(stripped[idx:])
	if loc == nil {
		return "", 0, false
	}
	name := stripped[idx+loc[2] : idx+loc[3]]
	line := strings.Count(stripped[:idx+loc[0]], "\n") + 1
	return name, line, true
}

// Resolve 解析 Swift 的 import 模块名（IF-035，AC-062-5）：
// 同一 SwiftPM 包内的 target 解析为该 target 的源码目录（默认 Sources/<target>，支持显式 path）；
// Package.swift 中以 .package(path:) 引入的本地包的 product 解析为该包的源码目录；系统框架与远程包返回 false。
func (Lang) Resolve(root, from, importPath string) (string, bool) {
	if root == "" || importPath == "" {
		return "", false
	}
	pkgDir, pkgFile := findPackageSwift(root, from)
	if pkgFile != "" {
		if b, err := os.ReadFile(pkgFile); err == nil {
			pm := parsePackageSwift(b)
			if dir, ok := pm.targetDir(pkgDir, importPath); ok {
				return dir, true
			}
			for _, depPath := range pm.localDeps {
				depRel := path.Clean(path.Join(pkgDir, filepath.ToSlash(depPath)))
				if depRel == ".." || strings.HasPrefix(depRel, "../") {
					continue
				}
				depManifest := filepath.Join(root, filepath.FromSlash(depRel), "Package.swift")
				db, err := os.ReadFile(depManifest)
				if err != nil {
					continue
				}
				dpm := parsePackageSwift(db)
				if dir, ok := dpm.productOrTargetDir(depRel, importPath); ok {
					return dir, true
				}
			}
		}
	}
	// 无 Package.swift 或未显式列出时，检查标准 Sources/<target> 目录是否存在。
	base := pkgDir
	if base == "" {
		base = "."
	}
	cand := path.Clean(path.Join(base, "Sources", importPath))
	if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(cand))); err == nil && fi.IsDir() {
		return cand, true
	}
	return "", false
}

// findPackageSwift 从 from 所在目录向上查找最近的 Package.swift，返回其相对 root 的目录与绝对路径。
func findPackageSwift(root, from string) (relDir, absFile string) {
	cur := path.Dir(path.Clean(strings.ReplaceAll(from, "\\", "/")))
	for {
		cand := filepath.Join(root, filepath.FromSlash(cur), "Package.swift")
		if cur == "." {
			cand = filepath.Join(root, "Package.swift")
		}
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			return cur, cand
		}
		if cur == "." || cur == "/" || cur == "" {
			return "", ""
		}
		cur = path.Dir(cur)
	}
}

type swiftPackage struct {
	targets   map[string]string   // target name -> relative dir inside package
	products  map[string][]string // product name -> target names
	localDeps []string            // .package(path: "...") paths
}

func (p swiftPackage) targetDir(pkgDir, name string) (string, bool) {
	rel, ok := p.targets[name]
	if !ok {
		return "", false
	}
	return joinClean(pkgDir, rel), true
}

func (p swiftPackage) productOrTargetDir(pkgDir, name string) (string, bool) {
	if targets, ok := p.products[name]; ok {
		for _, t := range targets {
			if dir, ok := p.targetDir(pkgDir, t); ok {
				return dir, true
			}
		}
		if len(targets) > 0 {
			return joinClean(pkgDir, path.Join("Sources", targets[0])), true
		}
	}
	return p.targetDir(pkgDir, name)
}

func joinClean(base, rel string) string {
	rel = path.Clean(strings.ReplaceAll(rel, "\\", "/"))
	if base == "" || base == "." {
		return rel
	}
	return path.Clean(path.Join(base, rel))
}

// parsePackageSwift 轻量扫描 Package.swift 中的 target、product 与本地 path 依赖（ADR-034）。
func parsePackageSwift(src []byte) swiftPackage {
	pm := swiftPackage{
		targets:  map[string]string{},
		products: map[string][]string{},
	}
	s := stripComments(src)
	for _, call := range findDotCalls(s, "target", "executableTarget", "testTarget", "macro") {
		nm := pkgNameRe.FindStringSubmatch(call.body)
		if nm == nil {
			continue
		}
		name := nm[1]
		dir := path.Join("Sources", name)
		if call.kind == "testTarget" {
			dir = path.Join("Tests", name)
		}
		if pmPath := pkgPathRe.FindStringSubmatch(call.body); pmPath != nil {
			dir = pmPath[1]
		}
		pm.targets[name] = dir
	}
	for _, call := range findDotCalls(s, "library", "executable") {
		nm := pkgNameRe.FindStringSubmatch(call.body)
		if nm == nil {
			continue
		}
		var ts []string
		if tm := pkgTargetsRe.FindStringSubmatch(call.body); tm != nil {
			for _, q := range quotedRe.FindAllStringSubmatch(tm[1], -1) {
				ts = append(ts, q[1])
			}
		}
		pm.products[nm[1]] = ts
	}
	for _, call := range findDotCalls(s, "package") {
		if pmPath := pkgPathRe.FindStringSubmatch(call.body); pmPath != nil {
			pm.localDeps = append(pm.localDeps, pmPath[1])
		}
	}
	return pm
}

type dotCall struct {
	kind string
	body string
	line int
}

// findDotCalls 查找 s 中形如 `.kind(...)` 的调用并按括号配对提取参数体。
func findDotCalls(s string, kinds ...string) []dotCall {
	want := map[string]bool{}
	for _, k := range kinds {
		want[k] = true
	}
	var out []dotCall
	for i := 0; i < len(s); i++ {
		if s[i] != '.' {
			continue
		}
		j := i + 1
		for j < len(s) && (s[j] == '_' || (s[j] >= 'a' && s[j] <= 'z') || (s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= '0' && s[j] <= '9')) {
			j++
		}
		kind := s[i+1 : j]
		if !want[kind] {
			continue
		}
		k := j
		for k < len(s) && (s[k] == ' ' || s[k] == '\t') {
			k++
		}
		if k >= len(s) || s[k] != '(' {
			continue
		}
		end := matchParen(s, k)
		if end <= k {
			continue
		}
		line := strings.Count(s[:i], "\n") + 1
		out = append(out, dotCall{kind: kind, body: s[k+1 : end-1], line: line})
		i = end - 1
	}
	return out
}

func matchParen(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '"', '#':
			if stop, ok := scanString(s, i); ok {
				i = stop - 1
			}
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return 0
}

// Anchors 返回 `// harness:IF-n` 与 `// harness:EVT-n` 锚点后的声明：跳过注释与 `@属性`，下一个条目须是
// public 或 open 的 func、protocol、struct、class、enum（EVT-n 另含 actor）；IF-n 签名到括号外的 `{` 为止，
// EVT-n 提取包含完整 Payload 字段定义的 `{ ... }` 规范化签名（IF-035，AC-062-5，ADR-044）。
func (Lang) Anchors(p string, src []byte) []spec.Decl {
	orig := strings.Split(string(src), "\n")
	stripped := stripComments(src)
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
		at := skipSwiftAttrs(cd, offs[i+1])
		if at < len(stripped) {
			isEvt := strings.HasPrefix(d.ID, "EVT-")
			if loc := declRe.FindStringSubmatchIndex(stripped[at:]); loc != nil && loc[0] == 0 {
				if isEvt {
					d.Signature, _ = textscan.BlockSignature(stripped, cd, at)
				} else {
					d.Signature, d.EntryLine = signature(stripped, cd, at, stripped[at+loc[2]:at+loc[3]] == "func")
				}
			} else if isEvt && evtDeclRe.MatchString(stripped[at:]) {
				d.Signature, _ = textscan.BlockSignature(stripped, cd, at)
			}
		}
		out = append(out, d)
	}
	return out
}

// skipSwiftAttrs 从 off 开始跳过空白与 `@Attr` / `@Attr(...)` 属性，返回下一个条目的偏移。
func skipSwiftAttrs(cd string, off int) int {
	for {
		for off < len(cd) && strings.ContainsRune(" \t\r\n", rune(cd[off])) {
			off++
		}
		if off >= len(cd) || cd[off] != '@' {
			return off
		}
		off++
		for off < len(cd) && (cd[off] == '_' || (cd[off] >= 'a' && cd[off] <= 'z') || (cd[off] >= 'A' && cd[off] <= 'Z') || (cd[off] >= '0' && cd[off] <= '9')) {
			off++
		}
		if off < len(cd) && cd[off] == '(' {
			if end := matchParen(cd, off); end > off {
				off = end
			}
		}
	}
}

func signature(stripped, cd string, start int, fn bool) (string, int) {
	depth, end := 0, len(cd)
	for i := start; i < len(cd); i++ {
		c := cd[i]
		if c == '(' || c == '[' {
			depth++
		} else if c == ')' || c == ']' {
			depth--
		} else if depth == 0 && c == '{' {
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

// stripComments 返回把注释替换为空格的源码（保留字符串字面量），字节偏移与行号不变。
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
