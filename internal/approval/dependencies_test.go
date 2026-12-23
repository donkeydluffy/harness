package approval

import (
	"reflect"
	"testing"
)

func TestTaskDependencies_IF_095(t *testing.T) {
	tasks := map[string]TaskNode{
		"A": {"Todo", []string{"C", "B"}},
		"B": {"Done", []string{"D"}},
		"C": {"Done", []string{"D"}},
		"D": {"Done", nil},
	}
	check := func(id string, done map[string]bool, want ...DependencyIssue) {
		t.Helper()
		if got := TaskDependencies(id, tasks, done); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s issues %+v, want %+v", id, got, want)
		}
	}
	check("A", nil)
	check("D", map[string]bool{})
	check("A", map[string]bool{"B": true, "C": true}, DependencyIssue{[]string{"A", "B", "D"}, "完成尚未提交"})
	tasks["D"] = TaskNode{"Blocked", nil}
	check("A", nil, DependencyIssue{[]string{"A", "B", "D"}, "未完成（Blocked）"})
	tasks["D"] = TaskNode{"Done", []string{"A"}}
	check("A", nil, DependencyIssue{[]string{"A", "B", "D", "A"}, "依赖成环"})
	tasks["D"] = TaskNode{"Done", []string{"D"}}
	check("D", nil, DependencyIssue{[]string{"D", "D"}, "依赖成环"})
	delete(tasks, "D")
	check("A", nil, DependencyIssue{[]string{"A", "B", "D"}, "不存在"})
	if tasks["A"].Depends[0] != "C" {
		t.Fatal("changed input")
	}
}
