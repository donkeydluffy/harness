// Package protobuf 是 protobuf 契约语言包，按扩展点 EXT-01 新增（NFR-006 的示例语言，ADR-019）。
// 只提供注释、import 与锚点提取，没有测试、覆盖率与语言配置包。
package protobuf

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

// Lang 实现 spec.Language 与 spec.Analyzer。
type Lang struct{}

var syntax = textscan.Syntax{Line: []string{"//"}, Block: [][2]string{{"/*", "*/"}}, Quotes: []string{`"`, "'"}}

func (Lang) Name() string                                  { return "protobuf" }
func (Lang) Extensions() []string                          { return []string{".proto"} }
func (Lang) Comments(src []byte) []spec.Comment            { return syntax.Comments(src) }
func (Lang) TestKind(string, []byte) spec.TestKind         { return spec.NotTest }
func (Lang) TestNames([]byte) []string                     { return nil }
func (Lang) ModuleDecl(string, []byte) (string, int, bool) { return "", 0, false }

var importRe = regexp.MustCompile(`(?m)^[ \t]*import[ \t]+(?:public[ \t]+|weak[ \t]+)?"([^"\n]+)"`)

// Imports 返回 import "x.proto"（含 public、weak）中的路径。
func (Lang) Imports(src []byte) []spec.Import {
	s := syntax.Strip(src)
	var out []spec.Import
	for _, m := range importRe.FindAllStringSubmatchIndex(s, -1) {
		out = append(out, spec.Import{Path: s[m[2]:m[3]], Line: textscan.Line(s, m[2])})
	}
	return out
}

// Resolve 依次在 from 所在目录、项目根下查找 proto 文件，返回其所在目录；找不到的视为第三方。
func (Lang) Resolve(root, from, imp string) (string, bool) {
	for _, base := range []string{path.Dir(from), "."} {
		p := path.Join(base, imp)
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
	anchorRe = regexp.MustCompile(`^//\s*harness:(IF-\d+)\s*$`)
	declRe   = regexp.MustCompile(`^(?:service|rpc|message)\b`)
	spaceRe  = regexp.MustCompile(`\s+`)
)

// Anchors 返回 `// harness:IF-n` 锚点后的 service、rpc、message 声明：跳过紧随的注释行，
// 签名到括号外的 { 或 ; 为止；契约没有入口行。
func (Lang) Anchors(p string, src []byte) []spec.Decl {
	stripped := syntax.Strip(src)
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
		for j < len(orig) && strings.HasPrefix(strings.TrimSpace(orig[j]), "//") {
			j++
		}
		if j < len(lines) {
			if text := strings.TrimLeft(lines[j], " \t"); declRe.MatchString(text) {
				start := offsets[j] + len(lines[j]) - len(text)
				end := start + strings.IndexAny(stripped[start:]+"{", "{;")
				d.Signature = strings.TrimSpace(spaceRe.ReplaceAllString(stripped[start:end], " "))
			}
		}
		out = append(out, d)
	}
	return out
}
