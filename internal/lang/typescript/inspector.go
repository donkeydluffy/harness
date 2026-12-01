package typescript

import (
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

var (
	inspTest   = regexp.MustCompile(`\b(xit|xtest|test|it)(\.only|\.skip)?\s*\(\s*(?:"((?:\\.|[^"\\])*)"|'((?:\\.|[^'\\])*)'|` + "`([^`]*)`)")
	expectRe   = regexp.MustCompile(`\bexpect\s*\(`)
	matcherRe  = regexp.MustCompile(`^\s*(?:\.\s*not\s*)?(?:\.\s*(?:resolves|rejects)\s*)?\.\s*\w+\s*\(`)
	assertRe   = regexp.MustCompile(`\bassert(?:\.\w+)?\s*\(`)
	mockRe     = regexp.MustCompile(`\b(?:jest|vi)\.mock\s*\(\s*(?:"([^"]*)"|'([^']*)'|` + "`([^`]*)`)")
	literalRe  = regexp.MustCompile("^(?:true|false|null|undefined|-?\\d+(?:\\.\\d+)?|\"[^\"]*\"|'[^']*'|`[^`$]*`)$")
	spaceRunRe = regexp.MustCompile(`\s+`)
)

// Tests 返回 test(、it( 测试（IF-041，MOD-14 的识别表）：断言为 expect( 与 assert 调用；
// 跳过为 .skip(、xit(、xtest(；mock 为文件中 jest.mock、vi.mock 的参数（会被提升，作用于整个文件）。
func (Lang) Tests(_ string, src []byte) []spec.TestFunc {
	s, c := syntax.Strip(src), syntax.Code(src)
	var mocks []string
	for _, m := range mockRe.FindAllStringSubmatch(s, -1) {
		mocks = append(mocks, m[1]+m[2]+m[3])
	}
	var out []spec.TestFunc
	for _, m := range inspTest.FindAllStringSubmatchIndex(s, -1) {
		if inString(s, m[0]) {
			continue
		}
		open := strings.Index(s[m[0]:], "(") + m[0]
		end := closeOf(c, open)
		tf := spec.TestFunc{
			Name:    strings.TrimSpace(group(s, m, 3) + group(s, m, 4) + group(s, m, 5)),
			Line:    textscan.Line(s, m[0]),
			Skipped: strings.HasPrefix(s[m[2]:m[3]], "x") || group(s, m, 2) == ".skip",
			Mocks:   mocks,
		}
		body := c[open:end]
		for _, e := range expectRe.FindAllStringIndex(body, -1) {
			a := open + e[1] - 1
			b := closeOf(c, a)
			args := splitArgs(s, c, a, b)
			trivial := len(args) == 1 && literalRe.MatchString(args[0])
			if mm := matcherRe.FindStringIndex(c[b+1:]); mm != nil {
				ma := b + 1 + mm[1] - 1
				margs := splitArgs(s, c, ma, closeOf(c, ma))
				trivial = trivial && allLiteral(margs) || len(args) == 1 && len(margs) == 1 && args[0] == margs[0]
			}
			tf.Assertions = append(tf.Assertions, spec.Assertion{Line: textscan.Line(s, open+e[0]), Trivial: trivial})
		}
		for _, e := range assertRe.FindAllStringIndex(body, -1) {
			a := open + e[1] - 1
			args := splitArgs(s, c, a, closeOf(c, a))
			tf.Assertions = append(tf.Assertions, spec.Assertion{Line: textscan.Line(s, open+e[0]), Trivial: trivialArgs(args)})
		}
		out = append(out, tf)
	}
	return out
}

func group(s string, m []int, i int) string {
	if m[2*i] < 0 {
		return ""
	}
	return s[m[2*i]:m[2*i+1]]
}

// closeOf 返回 c[open] 处括号的配对位置（c 中注释与字符串已置空）；找不到时为 len(c)。
func closeOf(c string, open int) int {
	pair := map[byte]byte{'(': ')', '{': '}', '[': ']'}
	want, depth := pair[c[open]], 0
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

// splitArgs 按顶层逗号切分括号 (a, b] 之间的参数，返回原文（含字符串）并规范化空白。
func splitArgs(s, c string, open, close int) []string {
	var out []string
	depth, start := 0, open+1
	for i := open + 1; i < close && i < len(c); i++ {
		switch c[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, norm(s[start:i]))
				start = i + 1
			}
		}
	}
	if t := norm(s[start:min(close, len(s))]); t != "" {
		out = append(out, t)
	}
	return out
}

func norm(x string) string { return spaceRunRe.ReplaceAllString(strings.TrimSpace(x), " ") }

func allLiteral(args []string) bool {
	for _, a := range args {
		if !literalRe.MatchString(a) {
			return false
		}
	}
	return true
}

// trivialArgs：参数全是字面量，或前两个参数是同一表达式。
func trivialArgs(args []string) bool {
	return len(args) > 0 && allLiteral(args) || len(args) >= 2 && args[0] == args[1]
}
