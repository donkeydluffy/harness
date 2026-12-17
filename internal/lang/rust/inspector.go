package rust

import (
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var (
	inlineCfgModRe = regexp.MustCompile(`^(?:pub(?:\s*\([^)]*\))?\s+)?mod\s+\w+\s*\{`)
	fnHeaderRe     = regexp.MustCompile(`^(?:pub(?:\s*\([^)]*\))?\s+)?(?:(?:const|async|unsafe|extern(?:\s+"[^"]*")?)\s+)*fn\s+(\w+)\b`)
	assertMacroRe  = regexp.MustCompile(`\b(assert|assert_eq|assert_ne|debug_assert|debug_assert_eq|debug_assert_ne|assert_matches)\s*!\s*([(\[{])`)
	rustLitRe      = regexp.MustCompile(`^(?:true|false|-?\d[\d_]*(?:\.[\d_]+)?(?:[iu](?:8|16|32|64|128|size)|f(?:32|64))?|[bc]?r#*"[\s\S]*"#*|[bc]?"(?:\\.|[^"\\])*"|b?'(?:\\.|[^'\\])*')$`)
	rustCmpRe      = regexp.MustCompile(`^(.+?)\s*(==|!=|<=|>=|<|>)\s*(.+)$`)
	rustSpaceRe    = regexp.MustCompile(`\s+`)
)

// InspectsInlineTests 声明 Rust 源文件（NotTest）中可含内联 #[cfg(test)] 单元测试块，
// 供规则层通过局部可选接口动态识别而不硬编码语言名（FR-084，ADR-051）。
func (Lang) InspectsInlineTests() bool { return true }

// Tests 从 Rust 测试文件或普通源文件的内联 #[cfg(test)] 模块中提取测试函数、断言、跳过与 mock（IF-041，ADR-051）。
func (l Lang) Tests(p string, src []byte) []spec.TestFunc {
	stripped := stripComments(src)
	cd := code(src)
	ranges := scanRanges(l.TestKind(p, src) != spec.NotTest, cd)
	if len(ranges) == 0 {
		return nil
	}
	mocks := mockImports(l.Imports(src))
	var out []spec.TestFunc
	for _, r := range ranges {
		out = append(out, scanTestFuncs(stripped, cd, r[0], r[1], mocks)...)
	}
	return out
}

// scanRanges 返回需要扫描测试函数的字节区间：独立测试文件扫描全文，普通源文件仅扫描 #[cfg(test)] 修饰的 mod 块。
func scanRanges(isTestFile bool, cd string) [][2]int {
	if isTestFile {
		return [][2]int{{0, len(cd)}}
	}
	var out [][2]int
	for i := 0; i < len(cd); {
		if !strings.HasPrefix(cd[i:], "#[") {
			i++
			continue
		}
		attrs, next := readAttrCluster(cd, i)
		if !hasCfgTest(attrs) {
			i = max(next, i+2)
			continue
		}
		if loc := inlineCfgModRe.FindStringIndex(cd[next:]); loc != nil {
			open := next + loc[1] - 1
			end := matchDelimiter(cd, open)
			out = append(out, [2]int{open + 1, end})
			i = end
			continue
		}
		i = max(next, i+2)
	}
	return out
}

type rustAttr struct {
	text string
	line int
}

// readAttrCluster 从 off 开始连续读取相邻的外部属性 #[...]，返回属性列表与之后首个非空白字节偏移。
func readAttrCluster(cd string, off int) ([]rustAttr, int) {
	var attrs []rustAttr
	i := off
	for {
		for i < len(cd) && isSpace(cd[i]) {
			i++
		}
		if i+1 >= len(cd) || cd[i] != '#' || cd[i+1] != '[' {
			return attrs, i
		}
		end := matchDelimiter(cd, i+1)
		inner := ""
		if end > i+2 {
			inner = cd[i+2 : end-1]
		}
		attrs = append(attrs, rustAttr{text: inner, line: lineAt(cd, i)})
		i = end
	}
}

func hasCfgTest(attrs []rustAttr) bool {
	for _, a := range attrs {
		if rustSpaceRe.ReplaceAllString(a.text, "") == "cfg(test)" {
			return true
		}
	}
	return false
}

func attrFlags(attrs []rustAttr) (isTest, skipped bool, panicLine int) {
	for _, a := range attrs {
		norm := rustSpaceRe.ReplaceAllString(a.text, "")
		head := norm
		if k := strings.IndexAny(head, "(="); k >= 0 {
			head = head[:k]
		}
		switch {
		case head == "test" || strings.HasSuffix(head, "::test"):
			isTest = true
		case head == "ignore":
			skipped = true
		case head == "should_panic":
			if panicLine == 0 {
				panicLine = a.line
			}
		}
	}
	return isTest, skipped, panicLine
}

// scanTestFuncs 在 [start, end) 范围内识别带测试属性的函数并提取断言、跳过与 mock。
func scanTestFuncs(stripped, cd string, start, end int, mocks []string) []spec.TestFunc {
	var out []spec.TestFunc
	for i := start; i < end; {
		if i+1 >= end || cd[i] != '#' || cd[i+1] != '[' {
			i++
			continue
		}
		attrs, next := readAttrCluster(cd, i)
		isTest, skipped, panicLine := attrFlags(attrs)
		if !isTest || next >= end {
			i = max(next, i+2)
			continue
		}
		m := fnHeaderRe.FindStringSubmatchIndex(cd[next:end])
		if m == nil {
			i = max(next, i+2)
			continue
		}
		name := cd[next+m[2] : next+m[3]]
		fnLine := lineAt(cd, next+m[2])
		open := findBodyOpen(cd, next+m[1], end)
		if open < 0 {
			i = next + m[1]
			continue
		}
		closeIdx := min(matchDelimiter(cd, open), end)
		tf := spec.TestFunc{
			Name:    name,
			Line:    fnLine,
			Skipped: skipped,
			Mocks:   mocks,
		}
		if panicLine > 0 {
			tf.Assertions = append(tf.Assertions, spec.Assertion{Line: panicLine, Trivial: false})
		}
		tf.Assertions = append(tf.Assertions, scanAssertions(stripped, cd, open+1, closeIdx)...)
		out = append(out, tf)
		i = closeIdx
	}
	return out
}

// findBodyOpen 从函数名之后查找函数体的 `{`（跳过参数括号与泛型/where 子句，遇 `;` 终止）。
func findBodyOpen(cd string, from, limit int) int {
	depth := 0
	for i := from; i < limit; i++ {
		switch cd[i] {
		case '(', '[':
			depth++
		case ')', ']':
			if depth > 0 {
				depth--
			}
		case ';':
			if depth == 0 {
				return -1
			}
		case '{':
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// scanAssertions 提取函数体中的 Rust 断言宏调用并判定恒真性。
func scanAssertions(stripped, cd string, bodyStart, bodyEnd int) []spec.Assertion {
	var out []spec.Assertion
	sub := cd[bodyStart:bodyEnd]
	for _, m := range assertMacroRe.FindAllStringSubmatchIndex(sub, -1) {
		macro := sub[m[2]:m[3]]
		open := bodyStart + m[4]
		closeIdx := matchDelimiter(cd, open)
		if closeIdx <= open {
			continue
		}
		args := splitMacroArgs(stripped, cd, open, closeIdx-1)
		out = append(out, spec.Assertion{
			Line:    lineAt(cd, bodyStart+m[0]),
			Trivial: isTrivialMacro(macro, args),
		})
	}
	return out
}

func isTrivialMacro(macro string, args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch macro {
	case "assert", "debug_assert":
		return isTrivialCond(args[0])
	case "assert_eq", "assert_ne", "debug_assert_eq", "debug_assert_ne":
		if len(args) < 2 {
			return false
		}
		return (isRustLiteral(args[0]) && isRustLiteral(args[1])) || args[0] == args[1]
	case "assert_matches":
		return isRustLiteral(args[0])
	}
	return false
}

func isTrivialCond(expr string) bool {
	expr = trimParens(expr)
	if isRustLiteral(expr) {
		return true
	}
	if m := rustCmpRe.FindStringSubmatch(expr); m != nil {
		lhs, rhs := trimParens(m[1]), trimParens(m[3])
		if lhs == rhs || (isRustLiteral(lhs) && isRustLiteral(rhs)) {
			return true
		}
	}
	return false
}

func trimParens(s string) string {
	s = strings.TrimSpace(s)
	for len(s) >= 2 && s[0] == '(' && s[len(s)-1] == ')' {
		depth := 0
		balanced := true
		for i := 0; i < len(s)-1; i++ {
			if s[i] == '(' {
				depth++
			} else if s[i] == ')' {
				depth--
				if depth == 0 {
					balanced = false
					break
				}
			}
		}
		if !balanced {
			break
		}
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	return s
}

func isRustLiteral(s string) bool {
	return rustLitRe.MatchString(strings.TrimSpace(s))
}

func splitMacroArgs(stripped, cd string, open, closeIdx int) []string {
	var out []string
	depth, start := 0, open+1
	for i := open + 1; i < closeIdx && i < len(cd); i++ {
		switch cd[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				if t := normSpace(stripped[start:i]); t != "" {
					out = append(out, t)
				}
				start = i + 1
			}
		}
	}
	if t := normSpace(stripped[start:min(closeIdx, len(stripped))]); t != "" {
		out = append(out, t)
	}
	return out
}

func normSpace(s string) string { return rustSpaceRe.ReplaceAllString(strings.TrimSpace(s), " ") }

func matchDelimiter(cd string, open int) int {
	if open < 0 || open >= len(cd) {
		return len(cd)
	}
	var want byte
	switch cd[open] {
	case '(':
		want = ')'
	case '[':
		want = ']'
	case '{':
		want = '}'
	default:
		return open + 1
	}
	depth := 0
	for i := open; i < len(cd); i++ {
		if cd[i] == cd[open] {
			depth++
		} else if cd[i] == want {
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return len(cd)
}

func mockImports(imps []spec.Import) []string {
	seen := map[string]bool{}
	var out []string
	for _, imp := range imps {
		if strings.HasPrefix(imp.Path, "mod:") {
			continue
		}
		if hasMockSeg(imp.Path) && !seen[imp.Path] {
			seen[imp.Path] = true
			out = append(out, imp.Path)
		}
	}
	return out
}

func hasMockSeg(p string) bool {
	for _, seg := range strings.Split(p, "::") {
		if strings.Contains(strings.ToLower(seg), "mock") {
			return true
		}
	}
	return false
}

func isSpace(b byte) bool { return b == ' ' || b == '\t' || b == '\r' || b == '\n' }

func lineAt(s string, off int) int {
	if off > len(s) {
		off = len(s)
	}
	return strings.Count(s[:off], "\n") + 1
}
