package java

import (
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

var (
	disabledRe  = regexp.MustCompile(`@(?:Disabled|Ignore)\b`)
	jAssertRe   = regexp.MustCompile(`\b(assert\w*|verify)\s*\(`)
	mockFieldRe = regexp.MustCompile(`@Mock\b(?:\s*\([^)]*\))?\s+(?:(?:private|protected|public|final|lateinit|var|val)\s+)*(\w+)(?:\s*:\s*(\w+))?`)
	mockCallRe  = regexp.MustCompile(`\bmock\s*\(\s*(\w+)(?:\.class|::class(?:\.java)?)`)
	classImport = regexp.MustCompile(`(?m)^[ \t]*import[ \t]+((?:\w+\.)+(\w+))[ \t]*;?[ \t]*$`)
	jLiteralRe  = regexp.MustCompile(`^(?:true|false|null|-?\d+(?:\.\d+)?[LlFfDd]?|"[^"]*"|'[^']*')$`)
	jSpaceRe    = regexp.MustCompile(`\s+`)
	matcherJRe  = regexp.MustCompile(`^\s*\.\s*\w+\s*\(`)
)

// Tests 返回 @Test 方法（IF-041，MOD-14 的识别表）：断言为 assert*、assertThat、verify 调用；
// 跳过为 @Disabled、@Ignore；mock 为 @Mock 字段的类型与 mock(X.class) 中 X 的 import（作用于整个文件）。
func (Lang) Tests(_ string, src []byte) []spec.TestFunc {
	s, c := syntax.Strip(src), syntax.Code(src)
	imports := map[string]string{}
	for _, m := range classImport.FindAllStringSubmatch(s, -1) {
		imports[m[2]] = m[1]
	}
	var mocks []string
	seen := map[string]bool{}
	addMock := func(typ string) {
		if p := imports[typ]; p != "" && !seen[p] {
			seen[p] = true
			mocks = append(mocks, p)
		}
	}
	for _, m := range mockFieldRe.FindAllStringSubmatch(s, -1) {
		addMock(m[1])
		addMock(m[2])
	}
	for _, m := range mockCallRe.FindAllStringSubmatch(s, -1) {
		addMock(m[1])
	}
	var out []spec.TestFunc
	for _, m := range testMethod.FindAllStringSubmatchIndex(s, -1) {
		open := strings.IndexByte(c[m[1]:], '{')
		if open < 0 {
			continue
		}
		open += m[1]
		end := pairOf(c, open)
		tf := spec.TestFunc{
			Name:    strings.Trim(s[m[2]:m[3]], "`"),
			Line:    textscan.Line(s, m[0]),
			Skipped: disabledRe.MatchString(s[annotationsStart(s, m[0]):m[1]]),
			Mocks:   mocks,
		}
		for _, a := range jAssertRe.FindAllStringIndex(c[open:end], -1) {
			p := open + a[1] - 1
			q := pairOf(c, p)
			args := jArgs(s, c, p, q)
			trivial := len(args) > 0 && jAllLiteral(args) || len(args) >= 2 && args[0] == args[1]
			if strings.HasPrefix(c[open+a[0]:], "assertThat") {
				if mm := matcherJRe.FindStringIndex(c[q+1:]); mm != nil {
					mp := q + mm[1]
					margs := jArgs(s, c, mp, pairOf(c, mp))
					trivial = trivial && jAllLiteral(margs) || len(args) == 1 && len(margs) == 1 && args[0] == margs[0]
				}
			}
			tf.Assertions = append(tf.Assertions, spec.Assertion{Line: textscan.Line(s, open+a[0]), Trivial: trivial})
		}
		out = append(out, tf)
	}
	return out
}

// annotationsStart 返回 off 所在注解块的起点（向上包含相邻的注解行）。
func annotationsStart(s string, off int) int {
	start := strings.LastIndexByte(s[:off], '\n') + 1
	for start > 0 {
		prev := strings.LastIndexByte(s[:start-1], '\n') + 1
		if !strings.HasPrefix(strings.TrimSpace(s[prev:start-1]), "@") {
			break
		}
		start = prev
	}
	return start
}

func pairOf(c string, open int) int {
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

func jArgs(s, c string, open, close int) []string {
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
				out = append(out, jNorm(s[start:i]))
				start = i + 1
			}
		}
	}
	if t := jNorm(s[start:min(close, len(s))]); t != "" {
		out = append(out, t)
	}
	return out
}

func jNorm(x string) string { return jSpaceRe.ReplaceAllString(strings.TrimSpace(x), " ") }

func jAllLiteral(args []string) bool {
	for _, a := range args {
		if !jLiteralRe.MatchString(a) {
			return false
		}
	}
	return true
}
