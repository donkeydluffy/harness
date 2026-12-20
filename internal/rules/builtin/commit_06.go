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
func (commit06) Covers() []string    { return []string{"AC-065-1", "AC-068-3"} }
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
	headDone := doneInHead(s)
	var out []engine.Violation
	for _, cs := range sets {
		out = append(out, reopenedDoneViolations(cs)...)
		t := commitTask(s, cs)
		if t == nil {
			continue
		}
		for _, st := range approval.Chain(s, t.ID) {
			// 历史提交范围检查中，与 approve.01 / approval.Plan 对齐：已在 HEAD 为 Done 且自身文本未变的历史任务，
			// 不因后续版本演进并重新批准共享上游而误报级联失效（上游本身未批准、自身篡改或实时暂存区提交仍拦截）。
			if s.CommitRange != "" && st.State == approval.Stale && st.Unit.ID == t.ID &&
				st.Unit.Kind == approval.Task && !contains(st.Cause, t.ID) &&
				t.Fields["Status"] == "Done" && (s.Repo == nil || headDone[t.ID]) {
				continue
			}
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

// reopenedDoneViolations 检查本次提交是否将父提交中已为 Done 的任务改回非 Done（AC-068-3）。
func reopenedDoneViolations(cs changeSet) []engine.Violation {
	beforeDoc := parseAt(tasksFile, cs.Before(tasksFile))
	afterDoc := parseAt(tasksFile, cs.After(tasksFile))
	if beforeDoc == nil || afterDoc == nil {
		return nil
	}
	wasDone := map[string]bool{}
	for _, e := range beforeDoc.Entities {
		if e.Kind == "T" && e.Fields["Status"] == "Done" {
			wasDone[e.ID] = true
		}
	}
	if len(wasDone) == 0 {
		return nil
	}
	var out []engine.Violation
	for _, e := range afterDoc.Entities {
		if e.Kind == "T" && wasDone[e.ID] && e.Fields["Status"] != "Done" {
			out = append(out, commitViolation(cs, tasksFile, "%s 在父提交中已为 Done，禁止改回 %s", e.ID, e.Fields["Status"]))
		}
	}
	return out
}
