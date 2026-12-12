package approval

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// CascadePendingIn 返回 target 自身（若未批准或已失效）及批准链上直接或传递依赖它的全部待批准/失效下游单位，
// 按先上游后下游的拓扑顺序排列（AC-068-9，ADR-040）。target 可为 prd、产物路径或单位编号。
func CascadePendingIn(s *workspace.Snapshot, target string) ([]Pending, error) {
	units := Units(s)
	byID := map[string]Unit{}
	order := map[string]int{}
	down := map[string][]string{}
	for i, u := range units {
		byID[u.ID] = u
		order[u.ID] = i
		for _, up := range u.Upstream {
			down[up] = append(down[up], u.ID)
		}
	}

	var seeds []string
	t := path.Clean(strings.TrimPrefix(target, "./"))
	switch {
	case strings.EqualFold(target, "prd"):
		for _, u := range units {
			if isPRD(u.File) {
				seeds = append(seeds, u.ID)
			}
		}
	case unitFile(t) && s.Doc(t) != nil:
		for _, u := range units {
			if u.File == t {
				seeds = append(seeds, u.ID)
			}
		}
	default:
		if _, ok := byID[target]; !ok {
			return nil, fmt.Errorf("无法识别 %s：应为 prd、产物路径（docs/ 下的 PRD、设计、ADR、任务列表）或单位编号", target)
		}
		seeds = []string{target}
	}

	// 从 seeds 沿下游方向 BFS，收集所有受影响单位。
	reach := map[string]bool{}
	queue := append([]string(nil), seeds...)
	for _, id := range seeds {
		reach[id] = true
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, nxt := range down[cur] {
			if !reach[nxt] {
				reach[nxt] = true
				queue = append(queue, nxt)
			}
		}
	}

	states := Evaluate(s)
	pendingSet := map[string]bool{}
	for id := range reach {
		if states[id].State != Approved {
			pendingSet[id] = true
		}
	}
	if len(pendingSet) == 0 {
		return nil, nil
	}

	// 拓扑排序（Kahn）：集合内先上游后下游，同层按原顺序（文件、行号）排列。
	inDeg := map[string]int{}
	for id := range pendingSet {
		inDeg[id] = 0
	}
	for id := range pendingSet {
		for _, up := range byID[id].Upstream {
			if pendingSet[up] {
				inDeg[id]++
			}
		}
	}
	var ready []string
	for id, deg := range inDeg {
		if deg == 0 {
			ready = append(ready, id)
		}
	}
	sort.Slice(ready, func(i, j int) bool { return order[ready[i]] < order[ready[j]] })

	var sorted []string
	for len(ready) > 0 {
		cur := ready[0]
		ready = ready[1:]
		sorted = append(sorted, cur)
		for _, nxt := range down[cur] {
			if !pendingSet[nxt] {
				continue
			}
			inDeg[nxt]--
			if inDeg[nxt] == 0 {
				ready = append(ready, nxt)
				sort.Slice(ready, func(i, j int) bool { return order[ready[i]] < order[ready[j]] })
			}
		}
	}
	// 若存在引用环，将剩余节点按原顺序追加，保证不遗漏。
	if len(sorted) < len(pendingSet) {
		seen := map[string]bool{}
		for _, id := range sorted {
			seen[id] = true
		}
		var rem []string
		for id := range pendingSet {
			if !seen[id] {
				rem = append(rem, id)
			}
		}
		sort.Slice(rem, func(i, j int) bool { return order[rem[i]] < order[rem[j]] })
		sorted = append(sorted, rem...)
	}

	out := make([]Pending, 0, len(sorted))
	for _, id := range sorted {
		u := byID[id]
		out = append(out, Pending{Unit: u, Before: s.Lock.Units[id].Text})
	}
	return out, nil
}
