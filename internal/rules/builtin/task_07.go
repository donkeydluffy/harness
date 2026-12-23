package builtin

import (
	"github.com/donkeydluffy/harness/internal/approval"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// task07：InProgress 任务（以及 git 仓库中工作区为 Done 但 HEAD 尚未为 Done 的任务）要求自身与整条上游
// 批准链有效、关联需求没有 Open 的待澄清项（AC-011-5、AC-047-4、AC-065-2，ADR-036）。
type task07 struct{}

func (task07) Needs() engine.Input { return engine.InputGit }
func (task07) ID() string          { return "task.07" }
func (task07) Covers() []string {
	return []string{"AC-011-5", "AC-047-4", "AC-065-2", "AC-068-3"}
}
func (task07) Fix() string {
	return "先由人用 harness approve 批准 PRD 与相关设计产物，并关闭关联需求的待澄清项，再把任务改为 InProgress 或 Done；否则把任务改回 Todo"
}

func (task07) Check(s *workspace.Snapshot) []engine.Violation {
	var out []engine.Violation
	graph := approval.WorkspaceTasks(s, tasks(s), false)
	headDone := graph.Done
	if graph.Err != nil {
		return []engine.Violation{{File: tasksFile, Msg: graph.Err.Error()}}
	}
	if s.Repo != nil {
		out = append(out, taskTransitions(graph, "工作区", "", true)...)
		if s.CommitRange == "" {
			sets, missing := changeSets(s)
			if missing != nil {
				return append(out, *missing)
			}
			for _, cs := range sets {
				out = append(out, commitDependencies(s, cs, "")...)
			}
		}
	}
	for _, t := range tasks(s) {
		status := t.Fields["Status"]
		if headDone[t.ID] && status != "Done" {
			out = append(out, at(t, "%s 在 HEAD 中已为 Done，禁止改回 %s；如需后续修正请新建任务（如 Kind: fix）", t.ID, status))
			continue
		}
		newlyDone := status == "Done" && s.Repo != nil && !headDone[t.ID]
		if status != "InProgress" && !newlyDone {
			continue
		}
		for _, issue := range graph.Issues(t.ID) {
			out = append(out, at(t, "%s", issue.String()))
		}
		if newlyDone && !s.Lock.ByUnit() {
			continue
		}
		if s.Lock.ByUnit() {
			out = append(out, chainViolations(s, t.ID, status)...)
		} else if !effectivelyApproved(s, workspace.PRDIndex) {
			out = append(out, at(t, "%s 为 %s，但 PRD 没有处于有效的批准状态（Draft 或批准已失效）", t.ID, status))
		}
		files := map[string][]string{}
		for _, d := range t.List("Design") {
			if s.Lock.ByUnit() {
				break // 第 2 版按批准链判定，不再按文件
			}
			if e := s.Project.ByID[d]; e != nil && workspace.Approvable(e.File) && !effectivelyApproved(s, e.File) {
				files[e.File] = append(files[e.File], d)
			}
		}
		var names []string
		for f := range files {
			names = append(names, f)
		}
		sort.Strings(names)
		for _, f := range names {
			out = append(out, at(t, "%s 为 %s，但引用的 %s 所在的 %s 没有处于有效的批准状态", t.ID, status, strings.Join(files[f], ", "), f))
		}
		reqs := map[string]bool{}
		for _, c := range t.List("Covers") {
			if r := coveredRequirement(s, c); r != "" {
				reqs[r] = true
			}
		}
		for _, oq := range s.Project.ByKind["OQ"] {
			if oq.Fields["Status"] != "Open" {
				continue
			}
			for _, r := range oq.List("Relates") {
				if reqs[r] {
					out = append(out, at(t, "%s 为 %s，但关联需求 %s 有 Open 的待澄清项 %s", t.ID, status, r, oq.ID))
				}
			}
		}
	}
	return out
}

// doneInHead 与任务依赖使用同一项目路径及归档集合。
func doneInHead(s *workspace.Snapshot) map[string]bool {
	return approval.WorkspaceTasks(s, nil, false).Done
}

// chainViolations 在锁文件为第 2 版时要求任务自身与整条上游批准链有效（AC-047-4、AC-065-2）。
func chainViolations(s *workspace.Snapshot, id, status string) []engine.Violation {
	var out []engine.Violation
	for _, st := range approval.Chain(s, id) {
		switch st.State {
		case approval.Unapproved:
			out = append(out, at(s.Project.ByID[id], "%s 为 %s，但批准链中的 %s 未批准", id, status, st.Unit.ID))
		case approval.Stale:
			out = append(out, at(s.Project.ByID[id], "%s 为 %s，但批准链中的 %s 批准已失效（%s 已变化）", id, status, st.Unit.ID, strings.Join(st.Cause, ", ")))
		}
	}
	return out
}
