package csharp

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

var (
	usingRe        = regexp.MustCompile(`^\s*(?:global\s+)?using\s+(?:static\s+)?(?:[A-Za-z_]\w*\s*=\s*)?([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*)\s*;`)
	projRefRe      = regexp.MustCompile(`<ProjectReference\b[^>]*\bInclude\s*=\s*"([^"]+)"`)
	rootNsRe       = regexp.MustCompile(`<RootNamespace>\s*([^<\s]+)\s*</RootNamespace>`)
	assemblyNameRe = regexp.MustCompile(`<AssemblyName>\s*([^<\s]+)\s*</AssemblyName>`)
	anchorRe       = regexp.MustCompile(`^///?\s*harness:((?:IF|EVT)-\d+)\s*$`)
	publicRe       = regexp.MustCompile(`^public\b`)
	typeDeclRe     = regexp.MustCompile(`^public\s+(?:(?:static|abstract|sealed|partial|readonly|ref|unsafe|new)\s+)*(?:class|interface|struct|enum|record|delegate)\b`)
)

// Imports 提取 .cs 中的 using 指令与 .csproj 中的 ProjectReference（IF-035，AC-063-5）。
func (Lang) Imports(src []byte) []spec.Import {
	s := string(src)
	if isXML(s) {
		var out []spec.Import
		stripped := stripCSComments(src)
		for _, loc := range projRefRe.FindAllStringSubmatchIndex(stripped, -1) {
			rel := stripped[loc[2]:loc[3]]
			line := strings.Count(stripped[:loc[0]], "\n") + 1
			out = append(out, spec.Import{Path: "proj:" + rel, Line: line})
		}
		return out
	}
	var out []spec.Import
	for i, l := range strings.Split(code(src), "\n") {
		if m := usingRe.FindStringSubmatch(l); m != nil {
			out = append(out, spec.Import{Path: m[1], Line: i + 1})
		}
	}
	return out
}

// ModuleDecl 返回 .csproj 的模块名（优先 AssemblyName，其次文件名去掉 .csproj）及行号（IF-035，AC-063-5）。
func (Lang) ModuleDecl(p string, src []byte) (string, int, bool) {
	if !strings.EqualFold(path.Ext(p), ".csproj") {
		return "", 0, false
	}
	stripped := stripCSComments(src)
	if loc := assemblyNameRe.FindStringSubmatchIndex(stripped); loc != nil {
		line := strings.Count(stripped[:loc[0]], "\n") + 1
		return stripped[loc[2]:loc[3]], line, true
	}
	base := path.Base(p)
	name := base[:len(base)-len(path.Ext(base))]
	return name, 1, true
}

var skipWalkDirs = map[string]bool{
	".git": true, ".harness": true, "bin": true, "obj": true,
	"node_modules": true, "vendor": true, "testdata": true,
}

// Resolve 解析 C# 的 using 命名空间或 .csproj 的 ProjectReference（IF-035，AC-063-5）：
// ProjectReference 按相对路径解析到被引用项目目录；using 按各 .csproj 的 RootNamespace（未设置时取项目名）
// 最长前缀解析到项目目录；系统与 NuGet 命名空间返回 false。
func (Lang) Resolve(root, from, importPath string) (string, bool) {
	if root == "" || importPath == "" {
		return "", false
	}
	if rest, ok := strings.CutPrefix(importPath, "proj:"); ok {
		rel := strings.ReplaceAll(rest, "\\", "/")
		fromDir := path.Dir(path.Clean(strings.ReplaceAll(from, "\\", "/")))
		target := path.Clean(path.Join(fromDir, rel))
		if target == ".." || strings.HasPrefix(target, "../") {
			return "", false
		}
		if strings.EqualFold(path.Ext(target), ".csproj") {
			target = path.Dir(target)
		}
		return target, true
	}
	bestDir, bestLen := "", -1
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != root && skipWalkDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.EqualFold(filepath.Ext(d.Name()), ".csproj") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		ns := projectNamespace(d.Name(), b)
		if (importPath == ns || strings.HasPrefix(importPath, ns+".")) && len(ns) > bestLen {
			rel, err := filepath.Rel(root, filepath.Dir(p))
			if err != nil {
				return nil
			}
			bestDir = filepath.ToSlash(rel)
			bestLen = len(ns)
		}
		return nil
	})
	if bestLen < 0 {
		return "", false
	}
	return bestDir, true
}

func projectNamespace(fileName string, src []byte) string {
	stripped := stripCSComments(src)
	if m := rootNsRe.FindStringSubmatch(stripped); m != nil {
		return m[1]
	}
	return fileName[:len(fileName)-len(path.Ext(fileName))]
}

// Anchors 返回 `// harness:IF-n` 与 `// harness:EVT-n` 锚点后的 public 类型或成员声明：
// IF-n 签名到 `{`、`=>` 或 `;` 为止，方法与表达式体成员记录入口行；
// EVT-n 提取包含完整 Payload 字段定义的 `{ ... }`（或分号结尾位置 record）规范化签名（IF-035，AC-063-5，ADR-044）。
func (Lang) Anchors(p string, src []byte) []spec.Decl {
	if !strings.EqualFold(path.Ext(p), ".cs") {
		return nil
	}
	orig := strings.Split(string(src), "\n")
	stripped := stripCSComments(src)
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
		at := skipCSAttrs(cd, offs[i+1])
		if at < len(stripped) && publicRe.MatchString(stripped[at:]) {
			if strings.HasPrefix(d.ID, "EVT-") {
				d.Signature, _ = textscan.BlockSignature(stripped, cd, at)
			} else {
				isType := typeDeclRe.MatchString(stripped[at:])
				d.Signature, d.EntryLine = csSignature(stripped, cd, at, !isType)
			}
		}
		out = append(out, d)
	}
	return out
}

func skipCSAttrs(cd string, off int) int {
	for {
		for off < len(cd) && strings.ContainsRune(" \t\r\n", rune(cd[off])) {
			off++
		}
		if off >= len(cd) || cd[off] != '[' {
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

func csSignature(stripped, cd string, start int, member bool) (string, int) {
	depth, end := 0, len(cd)
	arrow := false
	for i := start; i < len(cd); i++ {
		c := cd[i]
		switch {
		case c == '(' || c == '[':
			depth++
		case c == ')' || c == ']':
			depth--
		case depth == 0 && strings.HasPrefix(cd[i:], "=>"):
			end, arrow = i, true
			goto done
		case depth == 0 && (c == '{' || c == ';'):
			end = i
			goto done
		}
	}
done:
	sig := strings.Join(strings.Fields(stripped[start:end]), " ")
	entry := 0
	if member && end < len(cd) {
		after := end + 1
		if arrow {
			after = end + 2
		}
		if arrow || cd[end] == '{' {
			if k := strings.IndexFunc(cd[after:], func(r rune) bool { return !strings.ContainsRune(" \t\r\n", r) }); k >= 0 {
				entry = strings.Count(cd[:after+k], "\n") + 1
			}
		}
	}
	return sig, entry
}

func stripCSComments(src []byte) string {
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
