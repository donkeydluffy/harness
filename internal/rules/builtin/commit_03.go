package builtin

import (
	"bytes"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// commit03：单个提交改动的行数（新增加删除，不含产物文件、生成文件与语言依赖锁文件）不超过 commitMaxLines。
type commit03 struct{}

func (commit03) Needs() engine.Input { return engine.InputGit }
func (commit03) ID() string          { return "commit.03" }
func (commit03) Covers() []string    { return []string{"AC-050-2", "AC-069-4"} }
func (commit03) Fix() string {
	return "把提交拆成几个各自独立的小提交（如接口、实现、测试分开）"
}

func (commit03) Check(s *workspace.Snapshot) []engine.Violation {
	sets, missing := changeSets(s)
	if missing != nil {
		return []engine.Violation{*missing}
	}
	limit := s.Config.CommitMaxLines
	var out []engine.Violation
	for _, cs := range sets {
		if mechanical(changeTask(s, cs)) {
			continue // 机械改动任务免于行数限制，由 commit.05 逐行校验（AC-050-2）
		}
		n := 0
		for _, f := range cs.Files {
			if !exemptFile(f.Path) && !lang.IsLockfile(f.Path) && !generatedHeader(cs, f.Path) {
				n += f.Added + f.Deleted
			}
		}
		if n > limit {
			out = append(out, commitViolation(cs, "", "改动 %d 行，超过上限 %d 行（不含产物文件和生成文件）", n, limit))
		}
	}
	return out
}

// generatedHeader 判断文件首行是否包含标准自动生成标记（@generated、DO NOT EDIT、Code generated，AC-069-4）。
func generatedHeader(cs changeSet, p string) bool {
	b := cs.After(p)
	if len(b) == 0 {
		b = cs.Before(p)
	}
	if len(b) == 0 {
		return false
	}
	first, _, _ := bytes.Cut(b, []byte("\n"))
	line := strings.TrimSuffix(string(first), "\r")
	return strings.Contains(line, "@generated") ||
		strings.Contains(line, "DO NOT EDIT") ||
		strings.Contains(line, "Code generated")
}
