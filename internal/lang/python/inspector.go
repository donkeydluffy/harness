package python

import (
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var (
	inspDef   = regexp.MustCompile(`^(\s*)(?:async\s+)?def\s+(test\w*)\s*\(`)
	skipDecor = regexp.MustCompile(`^\s*@(?:pytest\.mark\.skip|unittest\.skip|unittest\.expectedFailure\b)`)
	assertSt  = regexp.MustCompile(`^\s*assert\b(.*)$`)
	callRe    = regexp.MustCompile(`\b(self\.assert\w+|pytest\.raises)\s*\(`)
	patchRe   = regexp.MustCompile(`\b(?:mock\.)?patch\s*\(\s*["']([\w.]+)["']`)
	objectRe  = regexp.MustCompile(`\bpatch\.object\s*\(\s*([\w.]+)\s*,`)
	literalRe = regexp.MustCompile(`^(?:True|False|None|-?\d+(?:\.\d+)?|"[^"]*"|'[^']*')$`)
	cmpRe     = regexp.MustCompile(`^(.+?)\s*(?:==|\bis\b)\s*(.+)$`)
)

// Tests 返回 def test* 测试函数与 unittest 的 test* 方法（IF-041，MOD-14 的识别表）：断言为 assert 语句、
// self.assert*、pytest.raises；跳过为 @pytest.mark.skip*、@unittest.skip*；mock 为函数及其装饰器中
// patch("a.b.c") 的目标模块 a.b 与 patch.object 的第一个参数。
func (Lang) Tests(_ string, src []byte) []spec.TestFunc {
	strip := strings.Split(syntax.Strip(src), "\n")
	code := strings.Split(syntax.Code(src), "\n")
	indent := func(l string) int { return len(l) - len(strings.TrimLeft(l, " \t")) }
	var out []spec.TestFunc
	for i, l := range code {
		m := inspDef.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		tf := spec.TestFunc{Name: m[2], Line: i + 1}
		var scope []int // 装饰器与函数体的行号（从 0 起）
		for j := i - 1; j >= 0 && strings.HasPrefix(strings.TrimSpace(code[j]), "@"); j-- {
			scope = append(scope, j)
			tf.Skipped = tf.Skipped || skipDecor.MatchString(code[j])
		}
		for j := i + 1; j < len(code) && (strings.TrimSpace(code[j]) == "" || indent(code[j]) > len(m[1])); j++ {
			scope = append(scope, j)
		}
		for _, j := range scope {
			for _, p := range patchRe.FindAllStringSubmatch(strip[j], -1) {
				if k := strings.LastIndex(p[1], "."); k > 0 {
					tf.Mocks = append(tf.Mocks, p[1][:k])
				}
			}
			for _, p := range objectRe.FindAllStringSubmatch(strip[j], -1) {
				tf.Mocks = append(tf.Mocks, p[1])
			}
			if j < i {
				continue
			}
			if a := assertSt.FindStringSubmatch(code[j]); a != nil {
				expr := strings.TrimSpace(strip[j][len(strip[j])-len(a[1]):])
				if parts := topSplit(expr); len(parts) > 0 {
					expr = parts[0]
				}
				tf.Assertions = append(tf.Assertions, spec.Assertion{Line: j + 1, Trivial: trivialExpr(expr)})
			}
			for _, c := range callRe.FindAllStringSubmatchIndex(code[j], -1) {
				a := spec.Assertion{Line: j + 1}
				if strings.HasPrefix(code[j][c[2]:c[3]], "self.assert") {
					args := topSplit(callArgs(strip[j], code[j], c[1]-1))
					a.Trivial = len(args) > 0 && allLiteral(args) || len(args) >= 2 && args[0] == args[1]
				}
				tf.Assertions = append(tf.Assertions, a)
			}
		}
		out = append(out, tf)
	}
	return out
}

// trivialExpr：表达式是字面量，或 == / is 两侧相同，或两侧都是字面量。
func trivialExpr(e string) bool {
	if literalRe.MatchString(e) {
		return true
	}
	m := cmpRe.FindStringSubmatch(e)
	return m != nil && (strings.TrimSpace(m[1]) == strings.TrimSpace(m[2]) || literalRe.MatchString(strings.TrimSpace(m[1])) && literalRe.MatchString(strings.TrimSpace(m[2])))
}

func allLiteral(args []string) bool {
	for _, a := range args {
		if !literalRe.MatchString(a) {
			return false
		}
	}
	return true
}

// callArgs 返回同一行中 open 处括号内的原文；按 code（字符串已置空）配对括号。
func callArgs(strip, code string, open int) string {
	depth := 0
	for i := open; i < len(code); i++ {
		switch code[i] {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return strip[open+1 : i]
			}
		}
	}
	return strip[open+1:]
}

// topSplit 按括号与引号之外的逗号切分。
func topSplit(x string) []string {
	var out []string
	depth, start := 0, 0
	var q byte
	for i := 0; i < len(x); i++ {
		c := x[i]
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
		case c == ',' && depth == 0:
			out = append(out, strings.TrimSpace(x[start:i]))
			start = i + 1
		}
	}
	if t := strings.TrimSpace(x[start:]); t != "" {
		out = append(out, t)
	}
	return out
}
