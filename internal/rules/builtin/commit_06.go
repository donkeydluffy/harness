package builtin

import (
	"errors"
	"fmt"
	"github.com/donkeydluffy/harness/internal/vcs"
	"sort"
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
	approve := s.Lock.ByUnit() || len(requirements(s)) != 0
	sets, missing := changeSets(s)
	if missing != nil {
		return []engine.Violation{*missing}
	}
	headDone := doneInHead(s)
	var out []engine.Violation
	for _, cs := range sets {
		t := commitTask(s, cs)
		id := ""
		if t != nil {
			id = t.ID
		} else if cs.Commit != nil && len(cs.Commit.Trailers["Task"]) == 1 {
			id = cs.Commit.Trailers["Task"][0]
			if ar, ok := archivedTaskByID(s, id); ok {
				id = ar.ID
			}
		}
		out = append(out, commitDependencies(s, cs, id)...)
		if !approve || t == nil {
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

// commitDependencies 独立读取候选和第一父树。没有 Task 尾注也检查归档和状态变化。
func commitDependencies(s *workspace.Snapshot, cs changeSet, id string) []engine.Violation {
	before, after := "HEAD", ""
	if cs.Commit != nil && cs.Commit.Hash != "" {
		after = cs.Commit.Hash
		before = after + "^1"
	}
	fail := func(err error) []engine.Violation {
		return []engine.Violation{commitViolation(cs, tasksFile, "无法核对前置任务，请补全 Git 历史后重试：%v", err)}
	}
	graph, err := versionTasks(s, after)
	if err != nil {
		return fail(err)
	}
	if _, ok := graph.Nodes[id]; !ok && id != "" && s.Project.ByID[id] != nil {
		return fail(fmt.Errorf("候选版本不存在任务 %s", id))
	}
	prev, err := versionTasks(s, before)
	if err != nil && !errors.Is(err, vcs.ErrNoCommits) {
		return fail(err)
	}
	graph.Done = map[string]bool{}
	for key, n := range prev.Nodes {
		graph.Done[key] = n.Status == "Done"
	}
	for key := range graph.Archived {
		if graph.Done[key] {
			graph.Nodes[key] = approval.TaskNode{Status: graph.Nodes[key].Status}
		}
	}
	return taskTransitions(graph, cs.Name, id, false)
}

func taskTransitions(g approval.TaskGraph, label, target string, archivesOnly bool) []engine.Violation {
	var out []engine.Violation
	var ids []string
	for id := range g.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		file, ar := g.Archived[id]
		if !ar {
			if archivesOnly {
				continue
			}
			file = tasksFile
		}
		report := func(msg string) { out = append(out, engine.Violation{File: file, Line: 1, Msg: label + "：" + msg}) }
		n := g.Nodes[id]
		if ar && !g.Done[id] {
			report(id + " 归档前须先单独提交 Done")
		}
		if g.Done[id] && n.Status != "Done" {
			report(fmt.Sprintf("%s 在父提交中已为 Done，禁止改回 %s", id, n.Status))
		}
		if id == target || (!g.Done[id] && (ar || n.Status == "Done" || n.Status == "InProgress")) {
			for _, issue := range g.Issues(id) {
				report(issue.String())
			}
		}
	}
	return out
}

func versionTasks(s *workspace.Snapshot, rev string) (approval.TaskGraph, error) {
	g := approval.TaskGraph{Nodes: map[string]approval.TaskNode{}, Archived: map[string]string{}}
	files, err := vcs.TaskFiles(s.Repo, s.Root, rev)
	if err != nil {
		return g, err
	}
	for path, data := range files {
		for _, e := range parseAt(path, data).Entities {
			if e.Kind != "T" {
				continue
			}
			if _, ok := g.Nodes[e.ID]; ok {
				return g, fmt.Errorf("版本 %s 存在重复任务 %s", rev, e.ID)
			}
			g.Nodes[e.ID] = approval.TaskNode{Status: e.Fields["Status"], Depends: e.List("Depends")}
			if path != tasksFile {
				g.Archived[e.ID] = path
			}
		}
	}
	return g, nil
}
