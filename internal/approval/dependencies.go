package approval

import "slices"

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
