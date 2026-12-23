package approval

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// TaskNode 是选定版本中的任务。归档任务由调用方作为叶节点传入。
type TaskNode struct {
	Status  string
	Depends []string
}

// DependencyIssue 记录从目标出发的第一条阻断路径。
type DependencyIssue struct {
	Path   []string
	Reason string
}

// TaskDependencies 以编号顺序检查传递依赖。仅非 Git 项目可省略完成基线。
//
// harness:IF-095
func TaskDependencies(id string, tasks map[string]TaskNode, committedDone map[string]bool) []DependencyIssue {
	var issues []DependencyIssue
	var path []string
	seen, active := map[string]bool{}, map[string]bool{}
	report := func(reason string) { issues = append(issues, DependencyIssue{slices.Clone(path), reason}) }
	var visit func(string)
	visit = func(key string) {
		path = append(path, key)
		defer func() { path = path[:len(path)-1] }()
		if active[key] {
			report("依赖成环")
			return
		}
		if seen[key] {
			return
		}
		seen[key] = true
		node, ok := tasks[key]
		if !ok {
			report("不存在")
			return
		}
		if key != id {
			if node.Status != "Done" {
				report("未完成（" + node.Status + "）")
			} else if committedDone != nil && !committedDone[key] {
				report("完成尚未提交")
			}
		}
		active[key] = true
		deps := slices.Clone(node.Depends)
		slices.Sort(deps)
		for _, dep := range deps {
			visit(dep)
		}
		delete(active, key)
	}
	visit(id)
	return issues
}

// TaskGraph 复用同一候选版本的节点和已提交基线。
type TaskGraph struct {
	Nodes map[string]TaskNode
	Done  map[string]bool
}

func (g TaskGraph) Issues(id string) []DependencyIssue {
	return TaskDependencies(id, g.Nodes, g.Done)
}

func (i DependencyIssue) String() string {
	return "Depends " + strings.Join(i.Path, " -> ") + " " + i.Reason
}

// WorkspaceTasks 只读取被当前任务引用的归档。归档中的任务不再递归展开。
func WorkspaceTasks(s *workspace.Snapshot, tasks []*model.Entity, planning bool) TaskGraph {
	g := TaskGraph{Nodes: map[string]TaskNode{}}
	if !planning && s.Repo != nil {
		a, ea := os.Stat(s.Root)
		b, eb := os.Stat(s.Repo.Root())
		if ea != nil || eb != nil || os.SameFile(a, b) {
			g.Done = doneTasksInHead(s)
			if g.Done == nil {
				g.Done = map[string]bool{}
			}
		}
	}
	files := map[string]bool{}
	for _, e := range tasks {
		if e.Kind != "T" {
			continue
		}
		deps := e.List("Depends")
		g.Nodes[e.ID] = TaskNode{e.Fields["Status"], deps}
		for _, dep := range deps {
			if ar, ok := s.ArchivedTasks[dep]; ok {
				files[ar.File] = true
			}
		}
	}
	for file := range files {
		raw, err := os.ReadFile(filepath.Join(s.Root, file))
		if err != nil {
			continue
		}
		d, _ := model.ParseMarkdown(file, raw)
		for _, e := range d.Entities {
			if e.Kind == "T" && s.ArchivedTasks[e.ID].File == file {
				if _, live := g.Nodes[e.ID]; !live {
					g.Nodes[e.ID] = TaskNode{Status: e.Fields["Status"]}
				}
			}
		}
		if g.Done == nil {
			continue
		}
		raw, err = s.Repo.FileAt("HEAD", file)
		if err != nil {
			continue
		}
		d, _ = model.ParseMarkdown(file, raw)
		for _, e := range d.Entities {
			if e.Kind == "T" && e.Fields["Status"] == "Done" {
				g.Done[e.ID] = true
			}
		}
	}
	return g
}
