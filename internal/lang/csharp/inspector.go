package csharp

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
	"github.com/donkeydluffy/harness/internal/lang/textscan"
)

var (
	csSkipArgRe   = regexp.MustCompile(`\b(?:Skip|Ignore|IgnoreReason)\s*=`)
	csMethodRe    = regexp.MustCompile(`^(?:(?:public|internal|private|protected|static|async|virtual|override|sealed|new|unsafe|partial|readonly|extern|ref)\s+)*(?:[\w.,?\[\]]+(?:\s*<[^;{}=]+>)?[\[\]?]*|\([^;{}=]+\)[\[\]?]*)\s+(\w+)\s*(?:<[^;{}=]+>)?\s*\(`)
	csSkipCallRe  = regexp.MustCompile(`\bAssert\s*\.\s*(?:Skip|Ignore|Inconclusive)\s*\(`)
	csAssertRe    = regexp.MustCompile(`(?:\b(Assert|StringAssert|CollectionAssert|Should)\s*\.\s*(\w+)|\.\s*Should\s*\(\s*\)\s*\.\s*(\w+)|\.\s*(Should[A-Z]\w*))`)
	csNoTrivialRe = regexp.MustCompile(`^(?:Fail|Throw|NotThrow|DoesNotThrow|ShouldThrow|ShouldNotThrow)`)
	csUsingRe     = regexp.MustCompile(`(?m)^[ \t]*(?:global\s+)?using\s+(?:static\s+)?(?:([A-Za-z_]\w*)\s*=\s*)?(?:global::)?([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*)\s*;`)
	csNamespaceRe = regexp.MustCompile(`(?m)^[ \t]*namespace\s+([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*)\s*[;{]`)
	csMockCallRe  = regexp.MustCompile(`(?:\bnew\s+(?:(?:Moq|global::Moq)\s*\.\s*)?Mock|\b(?:NSubstitute\s*\.\s*)?Substitute\s*\.\s*For|\b(?:FakeItEasy\s*\.\s*)?A\s*\.\s*Fake)\s*<`)
	csFrameworkRe = regexp.MustCompile(`^(?:System|Microsoft|Xunit|NUnit|Moq|NSubstitute|FakeItEasy|FluentAssertions|Shouldly)(?:\.|$)`)
	csMockSegRe   = regexp.MustCompile(`(?i)(?:^|\.)(?:mock\w*|\w*mocks?)(?:\.|$)`)
	csSimpleLitRe = regexp.MustCompile(`^(?:true|false|null|[+-]?(?:0[xX][0-9a-fA-F_]+|0[bB][01_]+|(?:\d[\d_]*(?:\.[\d_]+)?|\.\d[\d_]*)(?:[eE][+-]?\d[\d_]*)?)(?:[uUlL]{1,2}|[fFdDmM])?)$`)
	csCharLitRe   = regexp.MustCompile(`^'(?:\\(?:x[0-9a-fA-F]{1,4}|u[0-9a-fA-F]{4}|U[0-9a-fA-F]{8}|.)|[^'\\])'$`)
	csCmpOpRe     = regexp.MustCompile(`^(?:==|!=|<=|>=|<|>)`)
	csAfterGenRe  = regexp.MustCompile(`^(?:\s*$|\s*(?:[().,\]\[{]|&&|\|\||==|!=))`)
	csTrailNumRe  = regexp.MustCompile(`(?:^|[^\w.])\d\w*$`)
	csDelimPairs  = map[byte]byte{'(': ')', '[': ']', '{': '}', '<': '>', ')': '(', ']': '[', '}': '{'}
)

// Tests 从 C# 测试文件提取 xUnit、MSTest 与 NUnit 测试方法、断言、跳过标记与 mock（IF-041，FR-086，ADR-052）。
func (Lang) Tests(p string, src []byte) []spec.TestFunc {
	if p != "" && !strings.EqualFold(path.Ext(strings.ReplaceAll(p, "\\", "/")), ".cs") || isXML(string(src)) {
		return nil
	}
	spans, stripped, cd := scan(string(src)), stripCSComments(src), code(src)
	var out []spec.TestFunc
	var ranges [][2]int
	for i := 0; i < len(cd); {
		rel := strings.IndexByte(cd[i:], '[')
		if rel < 0 {
			break
		}
		isTest, skipped, line, asserts, next := readCSAttrs(cd, i+rel)
		m := csMethodRe.FindStringSubmatchIndex(cd[min(next, len(cd)):])
		if !isTest || m == nil {
			i = max(next, i+rel+1)
			continue
		}
		if bStart, bEnd, nextOff, ok := findCSMethodBody(cd, next+m[1]-1); !ok {
			i = max(next+m[1], i+rel+1)
		} else {
			tf := spec.TestFunc{
				Name: cd[next+m[2] : next+m[3]], Line: line,
				Skipped:    skipped || csSkipCallRe.MatchString(cd[bStart:bEnd]),
				Assertions: append(asserts, scanCSAssertions(spans, stripped, cd, bStart, bEnd)...),
			}
			out, ranges, i = append(out, tf), append(ranges, [2]int{bStart, bEnd}), max(nextOff, i+rel+1)
		}
	}
	if len(out) > 0 {
		attachCSMocks(cd, out, ranges)
	}
	return out
}

func readCSAttrs(cd string, off int) (isTest, skipped bool, firstLine int, asserts []spec.Assertion, next int) {
	for next = skipSpace(cd, off); next < len(cd) && cd[next] == '['; next = skipSpace(cd, min(matchCSDelim(cd, next, 1, len(cd))+1, len(cd))) {
		line, closeIdx := textscan.Line(cd, next), matchCSDelim(cd, next, 1, len(cd))
		if firstLine == 0 {
			firstLine = line
		}
		for _, item := range splitCS(cd, cd, next+1, closeIdx, false) {
			head, args, _ := strings.Cut(item, "(")
			head = strings.TrimSpace(head)
			if col := strings.IndexByte(head, ':'); col >= 0 && !(col+1 < len(head) && head[col+1] == ':') {
				if strings.TrimSpace(head[:col]) != "method" {
					continue
				}
				head = strings.TrimSpace(head[col+1:])
			}
			head = strings.TrimSpace(strings.TrimPrefix(head, "global::"))
			if dot := strings.LastIndexByte(head, '.'); dot >= 0 {
				head = head[dot+1:]
			}
			switch strings.TrimSuffix(strings.TrimSpace(head), "Attribute") {
			case "Fact", "Theory", "TestMethod", "DataTestMethod", "Test", "TestCase", "TestCaseSource":
				isTest, skipped = true, skipped || (args != "" && csSkipArgRe.MatchString(args))
			case "Ignore", "Explicit":
				skipped = true
			case "ExpectedException":
				asserts = append(asserts, spec.Assertion{Line: line})
			}
		}
	}
	return
}

func findCSMethodBody(cd string, parenOpen int) (bStart, bEnd, nextOff int, ok bool) {
	pClose := matchCSDelim(cd, parenOpen, 1, len(cd))
	for i, depth := pClose+1, 0; pClose < len(cd) && i < len(cd); i++ {
		if ch := cd[i]; depth > 0 || ch == '(' || ch == '[' || ch == ')' || ch == ']' {
			depth = max(0, depth+btoi(ch == '(' || ch == '[')-btoi(ch == ')' || ch == ']'))
		} else if ch == ';' || ch == '}' {
			return 0, 0, 0, false
		} else if ch == '{' {
			c := matchCSDelim(cd, i, 1, len(cd))
			return i + 1, c, min(c+1, len(cd)), true
		} else if strings.HasPrefix(cd[i:], "=>") {
			for j, bd := i+2, 0; j < len(cd); j++ {
				if bd = max(0, bd+btoi(cd[j] == '(' || cd[j] == '[' || cd[j] == '{')-btoi(cd[j] == ')' || cd[j] == ']' || cd[j] == '}')); bd == 0 && cd[j] == ';' {
					return i + 2, j, min(j+1, len(cd)), true
				}
			}
			return i + 2, len(cd), len(cd), true
		}
	}
	return 0, 0, 0, false
}

func scanCSAssertions(spans []span, stripped, cd string, bStart, bEnd int) []spec.Assertion {
	var out []spec.Assertion
	for _, m := range csAssertRe.FindAllStringSubmatchIndex(cd[bStart:bEnd], -1) {
		cls, method, recv := "", "", ""
		if m[2] >= 0 {
			if cls, method = cd[bStart+m[2]:bStart+m[3]], cd[bStart+m[4]:bStart+m[5]]; cls == "Assert" && (method == "Skip" || method == "Ignore" || method == "Inconclusive") {
				continue
			}
		} else {
			method, recv = cd[bStart+max(m[6], m[8]):bStart+max(m[7], m[9])], extractCSReceiver(spans, stripped, cd, bStart+m[0], bStart)
		}
		pos := skipSpace(cd, bStart+m[1])
		if after, ok := skipCSGeneric(cd, pos); ok {
			pos = skipSpace(cd, after)
		}
		if pos < len(cd) && cd[pos] == '(' {
			args := splitCS(stripped, cd, pos+1, matchCSDelim(cd, pos, 1, len(cd)), true)
			if cls == "" {
				args = append([]string{recv}, args...)
			}
			out = append(out, spec.Assertion{Line: textscan.Line(cd, bStart+m[0]), Trivial: isTrivialCSAssert(cls, method, args)})
		}
	}
	return out
}

func isTrivialCSAssert(cls, method string, args []string) bool {
	if csNoTrivialRe.MatchString(method) || len(args) == 0 {
		return false
	}
	if cls == "Assert" && (method == "True" || method == "False" || method == "IsTrue" || method == "IsFalse") {
		return isTrivialCSCond(args[0])
	}
	if cls == "Assert" && method == "That" {
		if stop, ok := scanCSString(args[min(1, len(args)-1)], 0); len(args) == 1 || (ok && stop == len(args[1])) {
			return isTrivialCSCond(args[0])
		}
		if actual, constraint := trimCSParens(args[0]), args[1]; !strings.Contains(constraint, "Throws.") {
			normC := strings.ReplaceAll(constraint, " ", "")
			if normC == "Is.True" || normC == "Is.False" || normC == "Is.Not.True" || normC == "Is.Not.False" {
				return isTrivialCSCond(actual)
			}
			c, inner := code([]byte(constraint)), []string(nil)
			for i := 0; i < len(c); i++ {
				if c[i] == '(' {
					end := matchCSDelim(c, i, 1, len(c))
					inner, i = append(inner, splitCS(constraint, c, i+1, end, true)...), end
				}
			}
			return (len(inner) > 0 && actual == trimCSParens(inner[0])) ||
				(isCSLiteral(actual) && !slices.ContainsFunc(inner, func(a string) bool { return !isCSLiteral(trimCSParens(a)) }))
		}
		return false
	}
	if len(args) == 1 {
		return isCSLiteral(trimCSParens(args[0]))
	}
	return sameOrLit(trimCSParens(args[0]), trimCSParens(args[1]))
}

func isTrivialCSCond(expr string) bool {
	if expr = trimCSParens(expr); strings.HasPrefix(expr, "!") && !strings.HasPrefix(expr, "!=") {
		return isTrivialCSCond(expr[1:])
	}
	if isCSLiteral(expr) {
		return true
	}
	c, start, parts, cmps := code([]byte(expr)), 0, []string(nil), [][2]int(nil)
	for i, depth := 0, 0; i < len(c); i++ {
		if ch := c[i]; depth > 0 || ch == '(' || ch == '[' || ch == '{' || ch == ')' || ch == ']' || ch == '}' {
			depth = max(0, depth+btoi(ch == '(' || ch == '[' || ch == '{')-btoi(ch == ')' || ch == ']' || ch == '}'))
		} else if strings.HasPrefix(c[i:], "&&") || strings.HasPrefix(c[i:], "||") {
			parts, start, i = append(parts, expr[start:i]), i+2, i+1
		} else if strings.HasPrefix(c[i:], "=>") || strings.HasPrefix(c[i:], "<<") || strings.HasPrefix(c[i:], ">>") {
			i++
		} else if after, ok := skipCSGeneric(c, i); ok {
			i = after - 1
		} else if op := csCmpOpRe.FindString(c[i:]); op != "" {
			cmps, i = append(cmps, [2]int{i, len(op)}), i+len(op)-1
		}
	}
	if len(parts) > 0 {
		return !slices.ContainsFunc(append(parts, expr[start:]), func(p string) bool { return !isTrivialCSCond(p) })
	}
	return slices.ContainsFunc(cmps, func(cmp [2]int) bool {
		lhs, rhs := trimCSParens(expr[:cmp[0]]), trimCSParens(expr[cmp[0]+cmp[1]:])
		return lhs != "" && rhs != "" && sameOrLit(lhs, rhs)
	})
}

func skipCSGeneric(c string, open int) (int, bool) {
	if open < 0 || open >= len(c) || c[open] != '<' || strings.HasPrefix(c[open:], "<=") {
		return 0, false
	}
	p := strings.TrimRight(c[:open], " \t\r\n")
	if p == "" || (!isIdentChar(p[len(p)-1]) && p[len(p)-1] != ')' && p[len(p)-1] != ']') || csTrailNumRe.MatchString(p) {
		return 0, false
	}
	for j, angle := open+1, 1; j < len(c); j++ {
		if angle += btoi(c[j] == '<') - btoi(c[j] == '>'); angle == 0 {
			return j + 1, csAfterGenRe.MatchString(c[j+1:])
		}
		if !isIdentChar(c[j]) && !strings.ContainsRune(".,?<>()[] \t\r\n", rune(c[j])) {
			return 0, false
		}
	}
	return 0, false
}

func isCSLiteral(s string) bool {
	if s = strings.TrimSpace(s); csSimpleLitRe.MatchString(s) || csCharLitRe.MatchString(s) {
		return true
	}
	if stop, ok := scanCSString(s, 0); !ok || stop != len(s) {
		return false
	}
	dollars, q := 0, 0
	for ; q < len(s) && (s[q] == '$' || s[q] == '@'); q++ {
		dollars += btoi(s[q] == '$')
	}
	return dollars == 0 || (dollars > 1 && !strings.Contains(s[q:], strings.Repeat("{", dollars))) ||
		(dollars == 1 && !strings.Contains(strings.ReplaceAll(s[q:], "{{", ""), "{"))
}

func extractCSReceiver(spans []span, stripped, cd string, dotIdx, bStart int) string {
	i := dotIdx - 1
	for i >= bStart && strings.ContainsRune(" \t\r\n", rune(stripped[i])) {
		i--
	}
	recvEnd := i + 1
	for i >= bStart {
		if idx := slices.IndexFunc(spans, func(sp span) bool { return sp.str && sp.end-1 == i && sp.start >= bStart }); idx >= 0 {
			return strings.TrimSpace(stripped[spans[idx].start:recvEnd])
		}
		if c := cd[i]; c == ')' || c == ']' || c == '}' {
			i = matchCSDelim(cd, i, -1, bStart-1) - 1
		} else if isIdentChar(c) || c == '.' || (c == '?' && i+1 <= dotIdx && (cd[i+1] == '.' || cd[i+1] == '[')) || (c == '!' && i > bStart && (isIdentChar(cd[i-1]) || cd[i-1] == ')' || cd[i-1] == ']')) {
			i--
		} else {
			return strings.TrimSpace(stripped[i+1 : recvEnd])
		}
	}
	return strings.TrimSpace(stripped[bStart:recvEnd])
}

func attachCSMocks(cd string, out []spec.TestFunc, ranges [][2]int) {
	aliases, nonFw, shared, local := map[string]string{}, []string(nil), []string(nil), make([][]string, len(out))
	for _, m := range csUsingRe.FindAllStringSubmatch(cd, -1) {
		if m[1] != "" {
			aliases[m[1]] = m[2]
		} else if !csFrameworkRe.MatchString(m[2]) {
			nonFw = append(nonFw, m[2])
		}
		if !csFrameworkRe.MatchString(m[2]) && csMockSegRe.MatchString(m[2]) {
			shared = append(shared, m[2])
		}
	}
	fallbackNS := ""
	if m := csNamespaceRe.FindStringSubmatch(cd); m != nil {
		fallbackNS = strings.TrimSuffix(strings.TrimSuffix(m[1], ".Tests"), ".Test")
	}
	for _, m := range csMockCallRe.FindAllStringIndex(cd, -1) {
		closeAngle := matchCSDelim(cd, m[1]-1, 1, len(cd))
		if after := skipSpace(cd, closeAngle+1); closeAngle >= len(cd) || after >= len(cd) || (cd[after] != '(' && cd[after] != '{') || strings.ContainsAny(cd[m[1]:closeAngle], ";{}") {
			continue
		}
		target := &shared
		if idx := slices.IndexFunc(ranges, func(r [2]int) bool { return m[0] >= r[0] && m[0] < r[1] }); idx >= 0 {
			target = &local[idx]
		}
		for _, raw := range splitCS(cd, cd, m[1], closeAngle, false) {
			*target = append(*target, resolveCSMock(raw, aliases, nonFw, fallbackNS)...)
		}
	}
	for i := range out {
		mocks := append(slices.Clone(shared), local[i]...)
		slices.Sort(mocks)
		out[i].Mocks = slices.Compact(mocks)
	}
}

func resolveCSMock(raw string, aliases map[string]string, nonFw []string, fallbackNS string) []string {
	t, _, _ := strings.Cut(strings.TrimPrefix(strings.Join(strings.Fields(raw), ""), "global::"), "<")
	if t = strings.TrimSuffix(t, "?"); t == "" {
		return nil
	}
	if first, rest, ok := strings.Cut(t, "."); ok {
		if base := aliases[first]; base != "" {
			return []string{base + "." + rest}
		}
		return []string{t}
	}
	if exact := aliases[t]; exact != "" {
		return []string{exact}
	}
	if len(t) >= 2 && t[0] == 'I' && t[1] >= 'A' && t[1] <= 'Z' {
		t = t[1:]
	}
	loStem, hits, rev := strings.ToLower(t), []string(nil), []string(nil)
	candidates := nonFw
	if fallbackNS != "" && !slices.Contains(candidates, fallbackNS) {
		candidates = append(slices.Clone(nonFw), fallbackNS)
	}
	for _, u := range candidates {
		for _, seg := range strings.Split(u, ".") {
			if lo := strings.ToLower(seg); lo == loStem || (len(lo) >= 2 && strings.HasPrefix(loStem, lo)) {
				hits = append(hits, u)
				break
			} else if len(loStem) >= 3 && strings.HasPrefix(lo, loStem) {
				rev = append(rev, u)
				break
			}
		}
	}
	for _, list := range [][]string{hits, rev, nonFw} {
		if len(list) > 0 {
			return list
		}
	}
	if fallbackNS != "" {
		return []string{fallbackNS}
	}
	return nil
}

func splitCS(stripped, cd string, from, to int, skipGen bool) []string {
	var out []string
	depth, start := 0, from
	for i := from; i < to && i < len(cd); i++ {
		if ch := cd[i]; ch == '<' && skipGen && depth == 0 {
			if after, ok := skipCSGeneric(cd, i); ok {
				i = after - 1
			}
		} else if ch == ',' && depth == 0 {
			if t := textscan.NormalizeSpace(stripped[start:i]); t != "" {
				out = append(out, t)
			}
			start = i + 1
		} else {
			depth = max(0, depth+btoi((!skipGen && ch == '<') || ch == '(' || ch == '[' || ch == '{')-btoi((!skipGen && ch == '>') || ch == ')' || ch == ']' || ch == '}'))
		}
	}
	if t := textscan.NormalizeSpace(stripped[start:min(to, len(stripped))]); t != "" {
		out = append(out, t)
	}
	return out
}

func sameOrLit(a, b string) bool { return a == b || (isCSLiteral(a) && isCSLiteral(b)) }
func trimCSParens(s string) string {
	for s = strings.TrimSpace(s); len(s) >= 2 && s[0] == '(' && s[len(s)-1] == ')' && matchCSDelim(code([]byte(s)), 0, 1, len(s)) == len(s)-1; s = strings.TrimSpace(s[1 : len(s)-1]) {
	}
	return s
}
func matchCSDelim(cd string, start, step, limit int) int {
	open, want := cd[start], csDelimPairs[cd[start]]
	for i, depth := start, 0; i != limit && i >= 0 && i < len(cd); i += step {
		if depth += btoi(cd[i] == open) - btoi(cd[i] == want); depth == 0 {
			return i
		}
	}
	return min(max(limit, 0), len(cd))
}
func skipSpace(s string, i int) int {
	for ; i < len(s) && strings.ContainsRune(" \t\r\n", rune(s[i])); i++ {
	}
	return i
}
func isIdentChar(b byte) bool {
	return b == '_' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}
func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
