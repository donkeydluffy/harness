package builtin

import (
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// task10：禁止非 Done 普通任务仅覆盖已被现有 Done 任务满足且内容未变更的需求来搭便车（AC-068-2，ADR-040）；
// 声明 Kind: fix / Kind: mechanical 或引用 Open 状态技术债的任务放行。
type task10 struct{}

func (task10) ID() string       { return "task.10" }
func (task10) Covers() []string { return []string{"AC-068-2"} }
func (task10) Fix() string {
	return "先经需求变更更新 PRD 并登记 CHG，或将修复类任务标注为 - Kind: fix（技术债清理请引用 Open 状态的 DEBT-n）"
}

func (task10) Check(s *workspace.Snapshot) []engine.Violation {
	allTasks := tasks(s)
	var doneTasks []*model.Entity
	for _, t := range allTasks {
		if t.Fields["Status"] == "Done" {
			doneTasks = append(doneTasks, t)
		}
	}
	if len(doneTasks) == 0 {
		return nil
	}
	unitHash := map[string]string{}
	if s.Lock.ByUnit() {
		for _, u := range approval.Units(s) {
			unitHash[u.ID] = u.Hash
		}
	}
	var out []engine.Violation
	for _, t := range allTasks {
		if t.Fields["Status"] == "Done" {
			continue
		}
		if s.Lock.ByUnit() {
			if rec, ok := s.Lock.Units[t.ID]; ok && unitHash[t.ID] != "" && rec.Hash == unitHash[t.ID] {
				continue // 同批已批准且内容未变更的拆分任务不误判为搭便车
			}
		}
		kind := strings.TrimSpace(t.Fields["Kind"])
		if kind == "fix" || kind == "mechanical" || refsOpenDebt(s, t) {
			continue
		}
		covers := t.List("Covers")
		if len(covers) == 0 {
			continue
		}
		allDup := true
		byDone := map[string]bool{}
		for _, ref := range covers {
			reqID := coveredRequirement(s, ref)
			matched := false
			for _, dt := range doneTasks {
				if !doneCovers(s, dt, ref, reqID) {
					continue
				}
				if s.Lock.ByUnit() && reqID != "" {
					if rec, ok := s.Lock.Units[dt.ID]; ok {
						if prev, ok := rec.Upstream[reqID]; ok && unitHash[reqID] != "" && prev != unitHash[reqID] {
							continue // 需求内容相对该 Done 任务批准时已变化
						}
					}
				}
				matched = true
				byDone[dt.ID] = true
			}
			if !matched {
				allDup = false
				break
			}
		}
		if allDup {
			var doneIDs []string
			for id := range byDone {
				doneIDs = append(doneIDs, id)
			}
			sort.Strings(doneIDs)
			out = append(out, at(t, "%s 关联的需求（%s）均已被已完成任务（%s）覆盖且需求内容未变更，请先变更 PRD 或标注 Kind: fix",
				t.ID, strings.Join(covers, ", "), strings.Join(doneIDs, ", ")))
		}
	}
	return out
}

func doneCovers(s *workspace.Snapshot, dt *model.Entity, ref, reqID string) bool {
	for _, c := range dt.List("Covers") {
		if c == ref || (reqID != "" && c == reqID) {
			return true
		}
	}
	return false
}

func refsOpenDebt(s *workspace.Snapshot, t *model.Entity) bool {
	for _, e := range entityRefs(s, t.Raw) {
		if e.Kind == "DEBT" && e.Fields["Status"] == "Open" {
			return true
		}
	}
	return false
}
