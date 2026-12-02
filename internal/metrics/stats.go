package metrics

import (
	"encoding/json"
	"path/filepath"
	"sort"
	"time"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// RuleStat 是一条规则在统计窗口内的拦截次数。
type RuleStat struct {
	Rule   string
	Blocks int
}

// Stats 是规则统计（AC-028-3）。
type Stats struct {
	Rules     []RuleStat // 已注册的内置规则、项目自定义规则与事件中出现的门禁规则，按编号排序
	FirstPass *float64   // 任务首次提交前检查通过率（0-100）；没有数据时为 nil
	Silent    []string   // 窗口内从未触发的已注册规则与自定义规则
}

// Summarize 读取事件日志，统计 days 天内各规则的拦截次数、首次通过率与从未触发的规则（AC-028-3）。
// 内置规则须由调用方先注册到 engine。
//
// harness:IF-045
func Summarize(root string, days int, now time.Time) (Stats, error) {
	events, err := Read(root, now.Add(-time.Duration(days)*24*time.Hour))
	if err != nil {
		return Stats{}, err
	}
	known, err := ruleIDs(root)
	if err != nil {
		return Stats{}, err
	}
	blocks := map[string]int{}
	for _, id := range known {
		blocks[id] = 0
	}
	for _, e := range events {
		if e.Blocked {
			for _, r := range e.Rules {
				blocks[r]++
			}
		}
	}
	var st Stats
	for id, n := range blocks {
		st.Rules = append(st.Rules, RuleStat{Rule: id, Blocks: n})
	}
	sort.Slice(st.Rules, func(i, j int) bool { return st.Rules[i].Rule < st.Rules[j].Rule })
	for _, id := range known {
		if blocks[id] == 0 {
			st.Silent = append(st.Silent, id)
		}
	}
	st.FirstPass = firstPass(events)
	return st, nil
}

// ruleIDs 返回已注册的规则与项目配置中自定义规则的编号，去重排序。
func ruleIDs(root string) ([]string, error) {
	cfg, err := workspace.LoadConfig(filepath.Join(root, workspace.ConfigFile))
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	add := func(id string) {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, id := range engine.IDs() {
		add(id)
	}
	for _, raw := range cfg.Rules {
		var d struct{ ID string }
		if json.Unmarshal(raw, &d) == nil {
			add(d.ID)
		}
	}
	sort.Strings(out)
	return out, nil
}

// firstPass 按任务取第一条含该任务的 pre-commit 事件，未拦截的占比；没有这类事件时为 nil。
func firstPass(events []Event) *float64 {
	first := map[string]bool{} // 任务 -> 首次是否通过
	for _, e := range events {
		if e.Trigger != "pre-commit" {
			continue
		}
		for _, t := range e.Tasks {
			if _, ok := first[t]; !ok {
				first[t] = !e.Blocked
			}
		}
	}
	if len(first) == 0 {
		return nil
	}
	pass := 0
	for _, ok := range first {
		if ok {
			pass++
		}
	}
	v := float64(pass) * 100 / float64(len(first))
	return &v
}
