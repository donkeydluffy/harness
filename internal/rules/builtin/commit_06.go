package builtin

import (
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// commit06：仓库存在第 2 版锁文件或 PRD 时，带 Task 尾注的提交要求该任务及整条上游批准链有效（AC-065-1，ADR-036）。
type commit06 struct{}

func (commit06) Needs() engine.Input { return engine.InputGit }
func (commit06) ID() string          { return "commit.06" }
func (commit06) Covers() []string    { return []string{"AC-065-1"} }
func (commit06) Fix() string {
	return "先由人在终端执行 harness approve 批准失效的上游产物与任务，再提交；纯文档草稿改动请改用 Change: CHG-n 尾注"
}

func (commit06) Check(s *workspace.Snapshot) []engine.Violation {
	if !s.Lock.ByUnit() && len(requirements(s)) == 0 {
		return nil
	}
	sets, missing := changeSets(s)
	if missing != nil {
		return []engine.Violation{*missing}
	}
	var out []engine.Violation
	for _, cs := range sets {
		t := commitTask(s, cs)
		if t == nil {
			continue
		}
		for _, st := range approval.Chain(s, t.ID) {
			switch st.State {
			case approval.Unapproved:
				out = append(out, commitViolation(cs, tasksFile, "%s 的批准链中 %s 未批准", t.ID, st.Unit.ID))
			case approval.Stale:
				out = append(out, commitViolation(cs, tasksFile, "%s 的批准链中 %s 批准已失效（%s 已变化）", t.ID, st.Unit.ID, strings.Join(st.Cause, ", ")))
			}
		}
	}
	return out
}
