package cpp

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

// 手写的轻量扫描（ADR-019）：只识别带引号的 #include；尖括号视为系统头文件，宏展开的 include 认不出来。
var includeRe = regexp.MustCompile(`(?m)^[ \t]*#[ \t]*include[ \t]*"([^"\n]+)"`)

// Imports 返回 #include "x.h" 中的路径。
func (Lang) Imports(src []byte) []spec.Import {
	s := syntax.Strip(src)
	var out []spec.Import
	for _, m := range includeRe.FindAllStringSubmatchIndex(s, -1) {
		out = append(out, spec.Import{Path: s[m[2]:m[3]], Line: textscan.Line(s, m[2])})
	}
	return out
}

func (Lang) ModuleDecl(string, []byte) (string, int, bool) { return "", 0, false }

// Resolve 依次在 from 所在目录、项目根下查找头文件，返回其所在目录；找不到的视为第三方头文件。
func (Lang) Resolve(root, from, include string) (string, bool) {
	for _, base := range []string{path.Dir(from), "."} {
		p := path.Join(base, include)
		if p == ".." || strings.HasPrefix(p, "../") {
			continue
		}
		if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); err == nil && !fi.IsDir() {
			return path.Dir(p), true
		}
	}
	return "", false
}

var (
	anchorRe   = regexp.MustCompile(`^//\s*harness:((?:IF|EVT)-\d+)\s*$`)
	templateRe = regexp.MustCompile(`^template\s*<[^;{}]*>\s*`)
	typeRe     = regexp.MustCompile(`^(?:typedef|struct|class|union|enum)\b`)
	usingRe    = regexp.MustCompile(`^using\b`)
	funcRe     = regexp.MustCompile(`^(?:(?:static|inline|extern|virtual|constexpr|explicit|const|unsigned|signed|long|short)\s+)*([\w:]+)(?:<[^;{}()]*>)?[\s*&]+[\w:~]+\s*\(`)
	notType    = map[string]bool{"return": true, "if": true, "while": true, "for": true, "switch": true, "else": true, "case": true, "new": true, "delete": true, "throw": true}
	spaceRe    = regexp.MustCompile(`\s+`)
)

// Anchors 返回 `// harness:IF-n` 与 `// harness:EVT-n` 锚点后的声明：跳过紧随的注释行，下一行须是函数原型或定义、
// struct、class、union、enum、typedef 或 template；IF-n 签名到括号外的 { 或 ; 为止，
// EVT-n 提取包含完整 Payload 字段定义的 `{ ... }`（含 typedef 别名）规范化签名（ADR-044）。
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
			fm := funcRe.FindStringSubmatch(text)
			isEvt := strings.HasPrefix(d.ID, "EVT-")
			if templateRe.MatchString(text) || typeRe.MatchString(text) || (isEvt && usingRe.MatchString(text)) || (fm != nil && !notType[fm[1]]) {
				start := offsets[j] + len(lines[j]) - len(text)
				if isEvt {
					if code == "" {
						code = syntax.Code(src)
					}
					d.Signature = eventSignature(stripped, code, start)
				} else {
					d.Signature, d.EntryLine = signature(stripped, start)
					if typeRe.MatchString(templateRe.ReplaceAllString(d.Signature, "")) {
						d.EntryLine = 0 // 类型声明没有入口行
					}
				}
			}
		}
		out = append(out, d)
	}
	return out
}

// eventSignature 提取 C/C++ 领域事件完整 `{ ... }` 字段体；若为 `typedef struct { ... } Alias;` 同时保留尾部别名。
func eventSignature(stripped, code string, start int) string {
	sig, end := textscan.BlockSignature(stripped, code, start)
	if end > start && end <= len(code) && code[end-1] == '}' && strings.HasPrefix(sig, "typedef ") {
		if semi := strings.IndexByte(code[end:], ';'); semi >= 0 {
			if alias := textscan.NormalizeSpace(stripped[end : end+semi]); alias != "" {
				return sig + " " + alias
			}
		}
	}
	return sig
}

func isComment(l string) bool {
	t := strings.TrimSpace(l)
	return strings.HasPrefix(t, "//") || strings.HasPrefix(t, "/*") || strings.HasPrefix(t, "*")
}

// signature 从 start 扫描到括号外的 { 或 ;，返回规范化的签名与函数体第一条内容所在行。
func signature(s string, start int) (string, int) {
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
		case c == '"' || c == '\'':
			q = c
		case c == '(' || c == '[':
			depth++
		case c == ')' || c == ']':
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
