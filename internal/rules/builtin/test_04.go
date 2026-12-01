package builtin

import (
	"path"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// test04：被追溯的测试函数（测试名引用 AC 用例或 IF）没有断言或只有恒真断言时失败（AC-022-1）。
// 断言写在同目录的测试辅助函数中时，沿 Calls 传递地计入（ADR-020）。
type test04 struct{}

func (test04) ID() string          { return "test.04" }
func (test04) Covers() []string    { return []string{"AC-022-1"} }
func (test04) Needs() engine.Input { return engine.InputSources }
func (test04) Fix() string {
	return "在测试中断言被测行为的结果（比较实际值与预期值），不要只写字面量或两侧相同的断言"
}

// strength 是测试函数（含其调用的辅助函数）中断言的强弱：0 没有断言，1 只有恒真断言，2 有非恒真断言。
type strength int

func (test04) Check(s *workspace.Snapshot) []engine.Violation {
	tests, missing := inspectTests(s)
	byDir := map[string]map[string]*inspectedTest{}
	for i := range tests {
		d := path.Dir(tests[i].File)
		if byDir[d] == nil {
			byDir[d] = map[string]*inspectedTest{}
		}
		if _, dup := byDir[d][tests[i].Name]; !dup {
			byDir[d][tests[i].Name] = &tests[i]
		}
	}
	memo := map[*inspectedTest]strength{}
	var eval func(t *inspectedTest) strength
	eval = func(t *inspectedTest) strength {
		if v, ok := memo[t]; ok {
			return v
		}
		memo[t] = 0 // 递归调用视为没有断言
		var v strength
		for _, a := range t.Assertions {
			v = max(v, map[bool]strength{true: 1, false: 2}[a.Trivial])
		}
		for _, c := range t.Calls {
			if h := byDir[path.Dir(t.File)][c]; h != nil && h.Helper {
				v = max(v, eval(h))
			}
		}
		memo[t] = v
		return v
	}
	var out []engine.Violation
	for i := range tests {
		t := &tests[i]
		if t.Helper || !traced(t.Name) {
			continue
		}
		switch eval(t) {
		case 0:
			out = append(out, engine.Violation{File: t.File, Line: t.Line, Msg: "被追溯的测试 " + t.Name + " 没有断言"})
		case 1:
			out = append(out, engine.Violation{File: t.File, Line: t.Line, Msg: "被追溯的测试 " + t.Name + " 只有恒真断言"})
		}
	}
	return append(out, noInspector(missing)...)
}

// noInspector 为没有测试检查器的语言输出说明告警（MOD-05）。
func noInspector(missing []string) []engine.Violation {
	if len(missing) == 0 {
		return nil
	}
	return []engine.Violation{{File: ".", Line: 1, Warn: true, Msg: "这些语言没有测试检查器，测试有效性检查跳过：" + strings.Join(missing, ", ")}}
}
