package swift

import (
	"regexp"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var (
	swiftTestAttrRe = regexp.MustCompile(`@Test\b`)
	swiftFuncHeadRe = regexp.MustCompile(`^(?:(?:public|internal|package|private|fileprivate|open|static|class|final|override|nonisolated|mutating)\s+)*func\s+(\w+)\s*(?:<[^>]*>\s*)?\(`)
	xcTestDeclRe    = regexp.MustCompile(`\bfunc\s+(test\w*)\s*(?:<[^>]*>\s*)?\(`)
	swiftDisabledRe = regexp.MustCompile(`^(?:ConditionTrait)?\.disabled\b`)
	swiftAssertRe   = regexp.MustCompile(`(?:#(?:expect|require)|\bXCTAssert\w*|\bXCTFail|\bXCTUnwrap|\bIssue\.record)\s*\(`)
	swiftSkipCallRe = regexp.MustCompile(`\bXCTSkip(?:If|Unless)?\s*\(`)
	swiftSimpleLit  = regexp.MustCompile(`^(?:true|false|nil|-?\d[\d_]*(?:\.[\d_]+)?)$`)
	swiftSpaceRe    = regexp.MustCompile(`\s+`)
)

// Tests 从 Swift 测试文件提取 XCTest 与 Swift Testing（@Test）测试函数、断言、跳过与 mock（IF-041，ADR-051）。
func (l Lang) Tests(_ string, src []byte) []spec.TestFunc {
	stripped := stripComments(src)
	cd := code(src)
	mocks := swiftMockImports(l.Imports(src))
	seen := map[int]bool{}
	var out []spec.TestFunc

	// 1. Swift Testing: @Test(...) [@Attr...] [modifiers] func name(...) { ... }
	for _, m := range swiftTestAttrRe.FindAllStringIndex(cd, -1) {
		attrStart := m[0]
		off := m[1]
		skipped := false
		for off < len(cd) && (cd[off] == ' ' || cd[off] == '\t') {
			off++
		}
		if off < len(cd) && cd[off] == '(' {
			end := matchParen(cd, off)
			if end > off {
				if hasDisabledTrait(cd[off+1 : end-1]) {
					skipped = true
				}
				off = end
			}
		}
		fnOff := skipSwiftAttrs(cd, off)
		if fnOff >= len(cd) {
			continue
		}
		fm := swiftFuncHeadRe.FindStringSubmatchIndex(cd[fnOff:])
		if fm == nil {
			continue
		}
		nameOff := fnOff + fm[2]
		if seen[nameOff] {
			continue
		}
		open := findSwiftBodyOpen(cd, fnOff+fm[1]-1)
		if open < 0 {
			continue
		}
		seen[nameOff] = true
		closeIdx := matchBrace(cd, open)
		out = append(out, buildSwiftTest(stripped, cd, cd[nameOff:fnOff+fm[3]], lineAt(cd, attrStart), open+1, closeIdx, skipped, mocks))
	}

	// 2. XCTest: func test...(...) { ... }
	for _, m := range xcTestDeclRe.FindAllStringSubmatchIndex(cd, -1) {
		nameOff := m[2]
		if seen[nameOff] {
			continue
		}
		open := findSwiftBodyOpen(cd, m[1]-1)
		if open < 0 {
			continue
		}
		seen[nameOff] = true
		closeIdx := matchBrace(cd, open)
		out = append(out, buildSwiftTest(stripped, cd, cd[nameOff:m[3]], lineAt(cd, m[0]), open+1, closeIdx, false, mocks))
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Line < out[j].Line })
	return out
}

func buildSwiftTest(stripped, cd, name string, line, bodyStart, bodyEnd int, skipped bool, mocks []string) spec.TestFunc {
	bodyCode := cd[bodyStart:bodyEnd]
	tf := spec.TestFunc{
		Name:    name,
		Line:    line,
		Skipped: skipped || swiftSkipCallRe.MatchString(bodyCode),
		Mocks:   mocks,
	}
	for _, m := range swiftAssertRe.FindAllStringIndex(bodyCode, -1) {
		callStart := bodyStart + m[0]
		open := bodyStart + m[1] - 1
		callee := strings.TrimSpace(cd[callStart:open])
		end := matchParen(cd, open)
		if end <= open {
			continue
		}
		args := splitSwiftArgs(stripped, cd, open, end-1)
		tf.Assertions = append(tf.Assertions, spec.Assertion{
			Line:    lineAt(cd, callStart),
			Trivial: isTrivialSwiftAssert(callee, args),
		})
	}
	return tf
}

func isTrivialSwiftAssert(callee string, args []string) bool {
	if callee == "XCTFail" || callee == "Issue.record" ||
		callee == "XCTAssertThrowsError" || callee == "XCTAssertNoThrow" {
		return false
	}
	if len(args) == 0 {
		return false
	}
	switch callee {
	case "#expect", "#require":
		// #expect(throws: ...) 等带参数标签的异常断言非恒真
		if strings.HasPrefix(args[0], "throws:") || strings.HasPrefix(args[0], "performing:") {
			return false
		}
		return isTrivialSwiftCond(args[0])
	case "XCTUnwrap":
		return isSwiftLiteral(trimSwiftParens(args[0]))
	case "XCTAssert", "XCTAssertTrue", "XCTAssertFalse", "XCTAssertNil", "XCTAssertNotNil":
		return isTrivialSwiftCond(args[0])
	default:
		// XCTAssertEqual / XCTAssertNotEqual / XCTAssertIdentical / XCTAssertGreaterThan 等双参断言
		if len(args) < 2 {
			return isTrivialSwiftCond(args[0])
		}
		a, b := trimSwiftParens(args[0]), trimSwiftParens(args[1])
		return a == b || (isSwiftLiteral(a) && isSwiftLiteral(b))
	}
}

func isTrivialSwiftCond(expr string) bool {
	expr = trimSwiftParens(expr)
	if strings.HasPrefix(expr, "!") && !strings.HasPrefix(expr, "!=") {
		return isTrivialSwiftCond(expr[1:])
	}
	if isSwiftLiteral(expr) {
		return true
	}
	// 先按顶层低优先级逻辑运算符（&& / ||）拆解递归判定，避免与高优先级 == 混淆
	c := code([]byte(expr))
	if parts := splitTopLogical(expr, c); len(parts) > 1 {
		for _, p := range parts {
			if !isTrivialSwiftCond(p) {
				return false
			}
		}
		return true
	}
	depth := 0
	for i := 0; i < len(c); i++ {
		switch c[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		default:
			if depth != 0 {
				continue
			}
			// 跳过非比较运算符 ->、<<、>>、..<
			if strings.HasPrefix(c[i:], "->") || strings.HasPrefix(c[i:], "<<") ||
				strings.HasPrefix(c[i:], ">>") || strings.HasPrefix(c[i:], "..<") {
				i++
				if strings.HasPrefix(c[i-1:], "..<") {
					i++
				}
				continue
			}
			for _, op := range []string{"===", "!==", "==", "!=", "<=", ">=", "<", ">"} {
				if strings.HasPrefix(c[i:], op) {
					lhs := trimSwiftParens(expr[:i])
					rhs := trimSwiftParens(expr[i+len(op):])
					if lhs != "" && rhs != "" && (lhs == rhs || (isSwiftLiteral(lhs) && isSwiftLiteral(rhs))) {
						return true
					}
					i += len(op) - 1
					break
				}
			}
		}
	}
	return false
}

// splitTopLogical 按括号深度 0 处的 && / || 切分复合布尔表达式。
func splitTopLogical(expr, c string) []string {
	var out []string
	depth, start := 0, 0
	for i := 0; i < len(c); i++ {
		switch c[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && (strings.HasPrefix(c[i:], "&&") || strings.HasPrefix(c[i:], "||")) {
				out = append(out, strings.TrimSpace(expr[start:i]))
				start = i + 2
				i++
			}
		}
	}
	if len(out) > 0 {
		out = append(out, strings.TrimSpace(expr[start:]))
	}
	return out
}

func isSwiftLiteral(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	if swiftSimpleLit.MatchString(s) {
		return true
	}
	if s[0] == '"' || s[0] == '#' {
		stop, ok := scanString(s, 0)
		if !ok || stop != len(s) {
			return false
		}
		return !hasSwiftInterpolation(s)
	}
	return false
}

// hasSwiftInterpolation 检测 Swift 字符串字面量中是否包含未转义的插值序列（\ + #*N + (）。
func hasSwiftInterpolation(s string) bool {
	hashes := 0
	for hashes < len(s) && s[hashes] == '#' {
		hashes++
	}
	interp := `\` + strings.Repeat("#", hashes) + "("
	esc := `\` + strings.Repeat("#", hashes) + `\`
	for i := hashes; i < len(s); i++ {
		if strings.HasPrefix(s[i:], esc) {
			i += len(esc) - 1
			continue
		}
		if strings.HasPrefix(s[i:], interp) {
			return true
		}
	}
	return false
}

// hasDisabledTrait 仅在 @Test(...) 顶层参数中按词边界识别 .disabled / ConditionTrait.disabled。
func hasDisabledTrait(args string) bool {
	depth, start := 0, 0
	check := func(seg string) bool {
		return swiftDisabledRe.MatchString(strings.TrimSpace(seg))
	}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				if check(args[start:i]) {
					return true
				}
				start = i + 1
			}
		}
	}
	return check(args[start:])
}

func trimSwiftParens(s string) string {
	s = strings.TrimSpace(s)
	for len(s) >= 2 && s[0] == '(' && s[len(s)-1] == ')' {
		depth, balanced := 0, true
		c := code([]byte(s))
		for i := 0; i < len(c)-1; i++ {
			if c[i] == '(' {
				depth++
			} else if c[i] == ')' {
				if depth--; depth == 0 {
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

func splitSwiftArgs(stripped, cd string, open, closeIdx int) []string {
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
				if t := normSwiftSpace(stripped[start:i]); t != "" {
					out = append(out, t)
				}
				start = i + 1
			}
		}
	}
	if t := normSwiftSpace(stripped[start:min(closeIdx, len(stripped))]); t != "" {
		out = append(out, t)
	}
	return out
}

func normSwiftSpace(s string) string { return swiftSpaceRe.ReplaceAllString(strings.TrimSpace(s), " ") }

func findSwiftBodyOpen(cd string, parenOpen int) int {
	end := matchParen(cd, parenOpen)
	if end <= parenOpen {
		return -1
	}
	depth := 0
	for i := end; i < len(cd); i++ {
		switch cd[i] {
		case '(', '[':
			depth++
		case ')', ']':
			if depth > 0 {
				depth--
			}
		case '}', ';':
			if depth == 0 {
				return -1 // 协议或声明方法无函数体，避免越界错绑后续类体
			}
		case '{':
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func matchBrace(cd string, open int) int {
	depth := 0
	for i := open; i < len(cd); i++ {
		if cd[i] == '{' {
			depth++
		} else if cd[i] == '}' {
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return len(cd)
}

func swiftMockImports(imps []spec.Import) []string {
	seen := map[string]bool{}
	var out []string
	for _, imp := range imps {
		lo := strings.ToLower(imp.Path)
		if (strings.HasPrefix(lo, "mock") || strings.HasSuffix(lo, "mock")) && !seen[imp.Path] {
			seen[imp.Path] = true
			out = append(out, imp.Path)
		}
	}
	return out
}

func lineAt(s string, off int) int {
	if off > len(s) {
		off = len(s)
	}
	return strings.Count(s[:off], "\n") + 1
}
