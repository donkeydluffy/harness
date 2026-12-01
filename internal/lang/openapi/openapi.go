// Package openapi 是 OpenAPI 契约语言包（FR-018）：文件名须为 openapi*.yaml|yml|json 或 *.openapi.yaml|yml|json，
// 其他 YAML/JSON 文件不是源文件。锚点为 operation 下的 x-harness-interface: IF-n；不引入 YAML 库（ADR-019）。
package openapi

import (
	"path"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

// Lang 实现 spec.Language、spec.Patterner 与 spec.Analyzer。
type Lang struct{}

var yamlSyntax = textscan.Syntax{Line: []string{"#"}, Quotes: []string{`"`, "'"}}

func (Lang) Name() string         { return "openapi" }
func (Lang) Extensions() []string { return nil }
func (Lang) Patterns() []string {
	return []string{"openapi*.yaml", "openapi*.yml", "openapi*.json", "*.openapi.yaml", "*.openapi.yml", "*.openapi.json"}
}
func (Lang) TestKind(string, []byte) spec.TestKind         { return spec.NotTest }
func (Lang) TestNames([]byte) []string                     { return nil }
func (Lang) Imports([]byte) []spec.Import                  { return nil }
func (Lang) ModuleDecl(string, []byte) (string, int, bool) { return "", 0, false }
func (Lang) Resolve(string, string, string) (string, bool) { return "", false }
func isJSON(src []byte) bool                               { return strings.HasPrefix(strings.TrimSpace(string(src)), "{") }

// Comments 返回 YAML 的 # 注释；JSON 没有注释。
func (Lang) Comments(src []byte) []spec.Comment {
	if isJSON(src) {
		return nil
	}
	return yamlSyntax.Comments(src)
}

var spaceRe = regexp.MustCompile(`\s+`)

// Anchors 返回每个 x-harness-interface 所在的 operation：签名为 `<METHOD> <path>` 加该 operation 的内容
// （YAML 为缩进块，JSON 为对象文本），去掉注释与 x-harness-interface，键按原顺序，空白规范化。
func (Lang) Anchors(p string, src []byte) []spec.Decl {
	if isJSON(src) || path.Ext(p) == ".json" {
		return jsonAnchors(p, string(src))
	}
	return yamlAnchors(p, src)
}

var yamlAnchorRe = regexp.MustCompile(`^\s*x-harness-interface:\s*["']?(IF-\d+)["']?\s*$`)

func yamlAnchors(p string, src []byte) []spec.Decl {
	lines := strings.Split(yamlSyntax.Strip(src), "\n")
	indent := func(l string) int { return len(l) - len(strings.TrimLeft(l, " ")) }
	blank := func(l string) bool { return strings.TrimSpace(l) == "" }
	parent := func(i int) int { // 第 i 行之前缩进更小的最近一行
		for j := i - 1; j >= 0; j-- {
			if !blank(lines[j]) && indent(lines[j]) < indent(lines[i]) {
				return j
			}
		}
		return -1
	}
	key := func(l string) string {
		k := strings.TrimSuffix(strings.TrimSpace(l), ":")
		return strings.Trim(k, `"'`)
	}
	var out []spec.Decl
	for i, l := range lines {
		m := yamlAnchorRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		d := spec.Decl{ID: m[1], File: p, Line: i + 1}
		if op := parent(i); op >= 0 {
			if pt := parent(op); pt >= 0 {
				parts := []string{strings.ToUpper(key(lines[op])), key(lines[pt])}
				for j := op + 1; j < len(lines) && (blank(lines[j]) || indent(lines[j]) > indent(lines[op])); j++ {
					if j != i && !blank(lines[j]) {
						parts = append(parts, strings.TrimSpace(lines[j]))
					}
				}
				d.Signature = spaceRe.ReplaceAllString(strings.Join(parts, " "), " ")
			}
		}
		out = append(out, d)
	}
	return out
}

var jsonAnchorRe = regexp.MustCompile(`"x-harness-interface"\s*:\s*"(IF-\d+)"\s*,?`)

// jsonAnchors 用一次括号配对（跳过字符串）找到锚点所在的 operation 对象及其上一层的 path 对象。
func jsonAnchors(p, s string) []spec.Decl {
	type obj struct{ start, end, parent int }
	var objs []obj
	var stack []int
	inStr := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inStr && c == '\\':
			i++
		case c == '"':
			inStr = !inStr
		case inStr:
		case c == '{':
			par := -1
			if len(stack) > 0 {
				par = stack[len(stack)-1]
			}
			objs = append(objs, obj{i, len(s), par})
			stack = append(stack, len(objs)-1)
		case c == '}' && len(stack) > 0:
			objs[stack[len(stack)-1]].end = i + 1
			stack = stack[:len(stack)-1]
		}
	}
	innermost := func(off int) int {
		best := -1
		for k, o := range objs {
			if o.start < off && off < o.end && (best < 0 || o.start > objs[best].start) {
				best = k
			}
		}
		return best
	}
	keyBefore := func(start int) string { // "key": { 中 { 前面的键
		t := strings.TrimRight(s[:start], " \t\r\n")
		t = strings.TrimRight(strings.TrimSuffix(t, ":"), " \t\r\n")
		if !strings.HasSuffix(t, `"`) {
			return ""
		}
		q := strings.LastIndex(t[:len(t)-1], `"`)
		if q < 0 {
			return ""
		}
		return t[q+1 : len(t)-1]
	}
	var out []spec.Decl
	for _, m := range jsonAnchorRe.FindAllStringSubmatchIndex(s, -1) {
		d := spec.Decl{ID: s[m[2]:m[3]], File: p, Line: textscan.Line(s, m[0])}
		if op := innermost(m[0]); op >= 0 && objs[op].parent >= 0 {
			o := objs[op]
			body := s[o.start:m[0]] + s[m[1]:o.end]
			d.Signature = strings.ToUpper(keyBefore(o.start)) + " " + keyBefore(objs[o.parent].start) + " " +
				strings.TrimSpace(spaceRe.ReplaceAllString(body, " "))
		}
		out = append(out, d)
	}
	return out
}
