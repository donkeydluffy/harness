package builtin

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/vcs"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// test06：相对 HEAD 与 baseline 的合并基点，被追溯测试的断言数减少、被删除、新增跳过标记时，
// 须有合并基点版本的 PRD 中没有的、说明或对象中引用对应用例或接口编号的 CHG（AC-022-3，ADR-020）。
type test06 struct{}

func (test06) ID() string          { return "test.06" }
func (test06) Covers() []string    { return []string{"AC-022-3", "AC-060-1"} }
func (test06) Needs() engine.Input { return engine.InputSources }
func (test06) Fix() string {
	return "恢复被削弱的测试；确需削弱时在 PRD 变更日志新增一行 CHG，说明中写明对应的用例或接口编号及原因；基线分支不存在时在 harness.json 配置 baseline"
}

func (test06) Check(s *workspace.Snapshot) []engine.Violation {
	if s.Repo == nil {
		return nil
	}
	base, err := s.Repo.MergeBase(s.Config.Baseline)
	if errors.Is(err, vcs.ErrNoCommits) {
		return []engine.Violation{{File: workspace.ConfigFile, Line: 1, Warn: true, Msg: "仓库还没有提交，跳过相对基线的比较"}}
	}
	if err != nil {
		return []engine.Violation{{File: workspace.ConfigFile, Line: 1,
			Msg: fmt.Sprintf("基线分支 %s 不存在或与 HEAD 没有合并基点，无法比较测试：在 harness.json 配置 baseline", s.Config.Baseline)}}
	}
	changed, err := s.Repo.DiffFiles(base)
	if err != nil {
		return []engine.Violation{{File: ".", Line: 1, Msg: "读取相对基线的改动失败：" + err.Error()}}
	}
	var out []engine.Violation
	isNew := newChanges(s, base)
	for _, fc := range changed {
		in, ok := lang.InspectorFor(fc.Path)
		if !ok {
			continue
		}
		old, err := s.Repo.FileAt(base, fc.Path)
		if err != nil {
			continue // 基点中没有该文件：新增的测试不会削弱
		}
		now := map[string]lang.TestFunc{}
		if src, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(fc.Path))); err == nil {
			for _, t := range in.Tests(fc.Path, src) {
				now[t.Name] = t
			}
		}
		for _, was := range in.Tests(fc.Path, old) {
			if was.Helper || !traced(was.Name) {
				continue
			}
			is, kept := now[was.Name]
			var what string
			line := 1
			switch {
			case !kept:
				what = "被删除"
			case is.Skipped && !was.Skipped:
				what, line = "新增了跳过标记", is.Line
			case asserts(is) < asserts(was):
				what, line = fmt.Sprintf("的断言从 %d 个减到 %d 个", asserts(was), asserts(is)), is.Line
			default:
				continue
			}
			refs := testRefs(was.Name)
			if !explained(s, isNew, refs) {
				out = append(out, engine.Violation{File: fc.Path, Line: line,
					Msg: fmt.Sprintf("相对基线 %s，被追溯的测试 %s %s，但没有引用 %s 的新 CHG", s.Config.Baseline, was.Name, what, strings.Join(refs, "、"))})
			}
		}
	}
	return out
}

// asserts 是测试函数的断言数：直接断言加上传入测试上下文的辅助函数调用。
func asserts(t lang.TestFunc) int { return len(t.Assertions) + len(t.Calls) }

// testRefs 返回测试名引用的用例与接口编号。
func testRefs(name string) []string {
	refs := caseRefs(name)
	for _, tok := range ifTokenRe.FindAllString(name, -1) {
		refs = append(refs, "IF-"+tok[3:])
	}
	return refs
}

// newChanges 返回判断 CHG 是否为新增的函数：CHG 所在文件的合并基点版本中没有该编号的表格行。
// 不用锁文件判断：提交 PRD 改动前必须锁定，锁定后的 CHG 仍是相对基点新增的（ADR-020）。
func newChanges(s *workspace.Snapshot, base string) func(id, file string) bool {
	old := map[string]string{}
	return func(id, file string) bool {
		text, ok := old[file]
		if !ok {
			b, _ := s.Repo.FileAt(base, file) // 基点中没有该文件：其中的 CHG 都是新增的
			text = string(b)
			old[file] = text
		}
		return !regexp.MustCompile(`(?m)^\|\s*` + regexp.QuoteMeta(id) + `\s*\|`).MatchString(text)
	}
}

// explained 判断是否有新增的 CHG 在说明或对象中引用了 refs 之一（用例也可以只写其验收标准编号）。
func explained(s *workspace.Snapshot, isNew func(id, file string) bool, refs []string) bool {
	for _, c := range s.Project.Changes {
		if !isNew(c.ID, c.File) {
			continue
		}
		for _, r := range refs {
			ac, _, _ := strings.Cut(r, "/")
			if strings.Contains(c.Note, r) || contains(c.Targets, r) || contains(c.Targets, ac) {
				return true
			}
		}
	}
	return false
}
