package builtin

import (
	"errors"
	"fmt"
	"github.com/donkeydluffy/harness/internal/vcs"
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
		if t != nil {
			out = append(out, commitDependencies(s, cs, t.ID)...)
		} else if cs.Commit != nil && len(cs.Commit.Trailers["Task"]) == 1 {
			if ar, ok := archivedTaskByID(s, cs.Commit.Trailers["Task"][0]); ok {
				out = append(out, commitDependencies(s, cs, ar.ID)...)
			}
		}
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

// commitDependencies 只使用该提交的任务图和第一父版本的完成记录。
func commitDependencies(s *workspace.Snapshot, cs changeSet, id string) []engine.Violation {
	before, after := "HEAD", ""
	if cs.Commit.Hash != "" {
		after = cs.Commit.Hash
		before = after + "^1"
	}
	fail := func(err error) []engine.Violation {
		return []engine.Violation{commitViolation(cs, tasksFile, "%s 无法核对前置任务：%v", id, err)}
	}
	nodes, err := versionTasks(s.Repo, after)
	if err != nil {
		return fail(err)
	}
	if node, ok := nodes[id]; ok && len(node.Depends) == 0 {
		return nil
	}
	previous, err := versionTasks(s.Repo, before)
	if err != nil && !errors.Is(err, vcs.ErrNoCommits) {
		return fail(err)
	}
	done := map[string]bool{}
	for key, node := range previous {
		done[key] = node.Status == "Done"
	}
	var out []engine.Violation
	for _, issue := range approval.TaskDependencies(id, nodes, done) {
		out = append(out, commitViolation(cs, tasksFile, "%s", issue.String()))
	}
	return out
}

func versionTasks(r vcs.Repo, rev string) (map[string]approval.TaskNode, error) {
	archives, err := vcs.TaskArchivePaths(r, rev)
	if err != nil {
		return nil, err
	}
	nodes := map[string]approval.TaskNode{}
	for _, path := range append([]string{tasksFile}, archives...) {
		data, err := r.FileAt(rev, path)
		if err != nil {
			return nil, err
		}
		doc := parseAt(path, data)
		for _, e := range doc.Entities {
			if e.Kind != "T" {
				continue
			}
			if _, exists := nodes[e.ID]; exists {
				return nil, fmt.Errorf("版本 %s 存在重复任务 %s", rev, e.ID)
			}
			n := approval.TaskNode{Status: e.Fields["Status"]}
			if path == tasksFile {
				n.Depends = e.List("Depends")
			}
			nodes[e.ID] = n
		}
	}
	return nodes, nil
}
