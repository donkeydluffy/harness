package cpp

import (
	"path"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

var (
	cTestRe    = regexp.MustCompile(`(?m)^\s*(?:TEST|TEST_F|TEST_P)\s*\(\s*\w+\s*,\s*(\w+)\s*\)`)
	cAssertRe  = regexp.MustCompile(`\b(?:EXPECT|ASSERT)_\w+\s*\(`)
	mockClass  = regexp.MustCompile(`\b(?:class|struct)\s+\w+\s*(?:final\s*)?:\s*(?:public\s+|protected\s+|private\s+)?((?:\w+::)*(\w+))[^{]*\{`)
	cLiteralRe = regexp.MustCompile(`^(?:true|false|nullptr|NULL|-?\d+(?:\.\d+)?[uUlLfF]*|"[^"]*"|'[^']*')$`)
	cSpaceRe   = regexp.MustCompile(`\s+`)
	snakeRe    = regexp.MustCompile(`([a-z0-9])([A-Z])`)
)

// Tests 返回 TEST(、TEST_F(、TEST_P( 测试（IF-041，MOD-14 的识别表）：断言为 EXPECT_*、ASSERT_*；
// 跳过为 GTEST_SKIP 或名称以 DISABLED_ 开头；mock 为含 MOCK_METHOD 的类所继承类型的 include（作用于整个文件），
// include 按文件名（不含扩展名）与类型名或其蛇形写法匹配。
func (Lang) Tests(_ string, src []byte) []spec.TestFunc {
	s, c := syntax.Strip(src), syntax.Code(src)
	var includes []string
	for _, im := range (Lang{}).Imports(src) {
		includes = append(includes, im.Path)
	}
	var mocks []string
	for _, m := range mockClass.FindAllStringSubmatchIndex(c, -1) {
		body := c[m[1]-1 : cPair(c, m[1]-1)]
		if !strings.Contains(body, "MOCK_METHOD") {
			continue
		}
		typ := s[m[4]:m[5]]
		for _, inc := range includes {
			base := strings.TrimSuffix(path.Base(inc), path.Ext(inc))
			if strings.EqualFold(base, typ) || base == strings.ToLower(snakeRe.ReplaceAllString(typ, "${1}_${2}")) {
				mocks = append(mocks, inc)
				break
			}
		}
	}
	var out []spec.TestFunc
	for _, m := range cTestRe.FindAllStringSubmatchIndex(c, -1) {
		open := strings.IndexByte(c[m[1]:], '{')
		if open < 0 {
			continue
		}
		open += m[1]
		end := cPair(c, open)
		name := s[m[2]:m[3]]
		tf := spec.TestFunc{
			Name:    name,
			Line:    textscan.Line(s, m[0]+len(c[m[0]:m[1]])-len(strings.TrimLeft(c[m[0]:m[1]], " \t\r\n"))),
			Skipped: strings.HasPrefix(name, "DISABLED_") || strings.Contains(c[open:end], "GTEST_SKIP"),
			Mocks:   mocks,
		}
		for _, a := range cAssertRe.FindAllStringIndex(c[open:end], -1) {
			p := open + a[1] - 1
			args := cArgs(s, c, p, cPair(c, p))
			lit := len(args) > 0
			for _, x := range args {
				lit = lit && cLiteralRe.MatchString(x)
			}
			tf.Assertions = append(tf.Assertions, spec.Assertion{Line: textscan.Line(s, open+a[0]), Trivial: lit || len(args) >= 2 && args[0] == args[1]})
		}
		out = append(out, tf)
	}
	return out
}

func cPair(c string, open int) int {
	want := map[byte]byte{'(': ')', '{': '}'}[c[open]]
	depth := 0
	for i := open; i < len(c); i++ {
		switch c[i] {
		case c[open]:
			depth++
		case want:
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return len(c)
}

func cArgs(s, c string, open, close int) []string {
	var out []string
	depth, start := 0, open+1
	for i := open + 1; i < close && i < len(c); i++ {
		switch c[i] {
		case '(', '[', '{', '<':
			depth++
		case ')', ']', '}', '>':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, cNorm(s[start:i]))
				start = i + 1
			}
		}
	}
	if t := cNorm(s[start:min(close, len(s))]); t != "" {
		out = append(out, t)
	}
	return out
}

func cNorm(x string) string { return cSpaceRe.ReplaceAllString(strings.TrimSpace(x), " ") }
