package approval

import (
	"fmt"

	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// PlanBatch 是全量拓扑引导批准计划中的单个有序批次（IF-085，ADR-050）。
type PlanBatch struct {
	ID        string    // 批次编号，如 B1、B2
	Layer     string    // requirement / design / task
	File      string    // 所属产物文件
	Title     string    // 批次可读标题
	Units     []Pending // 已按需回填旧正文的待批单位
	Digest    string    // 本批次 8 位防漂移校验码（IF-072）
	DependsOn []string  // 本计划内直接依赖的前置批次 ID 列表
}

// ApprovalPlan 是全量拓扑引导批准规划结果（IF-085，ADR-050）。
type ApprovalPlan struct {
	Batches  []PlanBatch // 严格先上游后下游的有序批次
	All      []Pending   // 全部待批单位（按拓扑序）
	Cycle    []string    // 检测到上游引用环时的成环单位编号（为空表示无环）
	Degraded bool        // 旧文本基线缺失或损坏导致差异降级时为 true
}

// Plan 汇总快照中全部待批与失效单位（忽略历史 Done 任务因上游演进引起的级联失效），
// 按全局上游依赖拓扑排序并生成有序批次（byUnit 为假时按拓扑层与文件聚类且遇到跨文件依赖交错时自动拆分，
// byUnit 为真时逐单位独立成批）（IF-085，ADR-050）。
//
// harness:IF-085
func Plan(s *workspace.Snapshot, byUnit bool) (ApprovalPlan, error) {
	if s == nil {
		return ApprovalPlan{}, fmt.Errorf("快照为空")
	}
	units := Units(s)
	byID, order, down := make(map[string]Unit, len(units)), make(map[string]int, len(units)), make(map[string][]string, len(units))
	for i, u := range units {
		byID[u.ID], order[u.ID] = u, i
		for _, up := range u.Upstream {
			down[up] = append(down[up], u.ID)
		}
	}

	// 读取失败时不豁免历史任务。由依赖图阻断开工，等待仍可返回批准队列。
	headDone, _ := doneTasksInHead(s)
	states, pendingSet := Evaluate(s), map[string]bool{}
	for _, u := range units {
		if st := states[u.ID]; st.State != Approved && !skipHistoricalDoneTask(s, u, st, headDone) {
			pendingSet[u.ID] = true
		}
	}
	if len(pendingSet) == 0 {
		return ApprovalPlan{}, nil
	}

	inDeg := make(map[string]int, len(pendingSet))
	for id := range pendingSet {
		for _, up := range byID[id].Upstream {
			if pendingSet[up] {
				inDeg[id]++
			}
		}
	}
	lessID := func(a, b string) bool {
		if ra, rb := subLayerRank(byID[a]), subLayerRank(byID[b]); ra != rb {
			return ra < rb
		}
		return order[a] < order[b]
	}

	var ready []string
	for id := range pendingSet {
		if inDeg[id] == 0 {
			ready = append(ready, id)
		}
	}
	sort.Slice(ready, func(i, j int) bool { return lessID(ready[i], ready[j]) })

	type rawBatch struct {
		layer, file string
		ids         []string
	}
	var rawBatches []rawBatch
	var sorted []string
	popReady := func(idx int) string {
		id := ready[idx]
		ready = append(ready[:idx], ready[idx+1:]...)
		sorted = append(sorted, id)
		for _, nxt := range down[id] {
			if pendingSet[nxt] {
				if inDeg[nxt]--; inDeg[nxt] == 0 {
					ready = append(ready, nxt)
				}
			}
		}
		sort.Slice(ready, func(i, j int) bool { return lessID(ready[i], ready[j]) })
		return id
	}

	for len(ready) > 0 {
		first := popReady(0)
		u0 := byID[first]
		rb := rawBatch{layer: layer(u0), file: u0.File, ids: []string{first}}
		for !byUnit {
			idx := -1
			for i, cand := range ready {
				if uc := byID[cand]; layer(uc) == rb.layer && uc.File == rb.file {
					idx = i
					break
				}
			}
			if idx < 0 {
				break
			}
			rb.ids = append(rb.ids, popReady(idx))
		}
		rawBatches = append(rawBatches, rb)
	}

	if len(sorted) < len(pendingSet) {
		seen := make(map[string]bool, len(sorted))
		for _, id := range sorted {
			seen[id] = true
		}
		var cycle []string
		for id := range pendingSet {
			if !seen[id] {
				cycle = append(cycle, id)
			}
		}
		sort.Slice(cycle, func(i, j int) bool { return order[cycle[i]] < order[cycle[j]] })
		return ApprovalPlan{Cycle: cycle}, nil
	}

	all := make([]Pending, 0, len(sorted))
	for _, id := range sorted {
		all = append(all, Pending{Unit: byID[id], Before: s.Lock.Units[id].Text})
	}
	all, degraded, err := HydratePending(s, all)
	if err != nil {
		return ApprovalPlan{}, err
	}
	byPending := make(map[string]Pending, len(all))
	for _, p := range all {
		byPending[p.Unit.ID] = p
	}

	fileCounts, fileSeq := map[string]int{}, map[string]int{}
	for _, rb := range rawBatches {
		fileCounts[rb.file]++
	}
	unitBatch := make(map[string]string, len(sorted))
	batches := make([]PlanBatch, 0, len(rawBatches))
	for i, rb := range rawBatches {
		bid := fmt.Sprintf("B%d", i+1)
		punits, depSet := make([]Pending, 0, len(rb.ids)), map[string]bool{}
		for _, id := range rb.ids {
			punits = append(punits, byPending[id])
			unitBatch[id] = bid
			for _, up := range byID[id].Upstream {
				if upBid, ok := unitBatch[up]; ok && upBid != bid {
					depSet[upBid] = true
				}
			}
		}
		var deps []string
		for d := range depSet {
			deps = append(deps, d)
		}
		sort.Slice(deps, func(a, b int) bool { return batchOrder(deps[a]) < batchOrder(deps[b]) })
		fileSeq[rb.file]++
		batches = append(batches, PlanBatch{
			ID: bid, Layer: rb.layer, File: rb.file,
			Title:     formatBatchTitle(rb.file, rb.layer, rb.ids, byUnit, fileCounts[rb.file], fileSeq[rb.file]),
			Units:     punits,
			Digest:    BatchDigest(s, punits),
			DependsOn: deps,
		})
	}
	return ApprovalPlan{Batches: batches, All: all, Degraded: degraded}, nil
}

func subLayerRank(u Unit) int {
	switch {
	case layer(u) == "requirement":
		return 0
	case u.Kind == ADR || strings.HasPrefix(u.File, "docs/adr/"):
		return 2
	case u.File == model.DependenciesFile:
		return 3
	case layer(u) == "task":
		return 4
	default:
		return 1
	}
}

func formatBatchTitle(file, l string, ids []string, byUnit bool, totalForFile, seq int) string {
	if byUnit && len(ids) == 1 {
		return fmt.Sprintf("%s（%s）", ids[0], file)
	}
	labels := map[string]string{"requirement": "需求", "design": "设计", "task": "任务"}
	lbl := labels[l]
	if lbl == "" {
		lbl = l
	}
	if totalForFile > 1 {
		return fmt.Sprintf("%s（%s #%d）", file, lbl, seq)
	}
	return fmt.Sprintf("%s（%s）", file, lbl)
}

func batchOrder(bid string) int {
	var n int
	_, _ = fmt.Sscanf(bid, "B%d", &n)
	return n
}

func skipHistoricalDoneTask(s *workspace.Snapshot, u Unit, st Status, headDone map[string]bool) bool {
	if st.State != Stale || u.Kind != Task {
		return false
	}
	for _, c := range st.Cause {
		if c == u.ID {
			return false
		}
	}
	e := s.Project.ByID[u.ID]
	return e != nil && e.Fields["Status"] == "Done" && (s.Repo == nil || headDone[u.ID])
}

func doneTasksInHead(s *workspace.Snapshot) (map[string]bool, error) {
	if s.Repo == nil {
		return nil, nil
	}
	if s.HeadTasks == nil {
		return nil, fmt.Errorf("缺少 HEAD 任务快照，请重新加载项目")
	}
	files, err := s.HeadTasks()
	if err != nil {
		return nil, fmt.Errorf("无法核对 HEAD 任务文件，请检查 Git 历史及文件权限后重试：%w", err)
	}
	out := map[string]bool{}
	for path, raw := range files {
		d, _ := model.ParseMarkdown(path, raw)
		for _, e := range d.Entities {
			if e.Kind != "T" {
				continue
			}
			if _, exists := out[e.ID]; exists {
				return nil, fmt.Errorf("HEAD 中任务 %s 重复，请核对 %s 与归档", e.ID, path)
			}
			out[e.ID] = e.Fields["Status"] == "Done"
		}
	}
	return out, nil
}
