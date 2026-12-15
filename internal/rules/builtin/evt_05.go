package builtin

import (
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// evt05：领域事件快照（snapshot:EVT-n）相对锁文件变化时，须有引用该事件的 CHG 或有效已批准 ADR：
// 修改 Payload 签名或删除事件须是锁定之后新增的 CHG（说明以 Breaking: 开头）或新增已批准 ADR；
// 新增事件任一引用它的 CHG 或有效已批准 ADR 即可；违规信息列出受影响的订阅方模块及其 Owner（AC-072-4，ADR-044）。
type evt05 struct{}

func (evt05) ID() string          { return "evt.05" }
func (evt05) Covers() []string    { return []string{"AC-072-4"} }
func (evt05) Needs() engine.Input { return engine.InputSources }
func (evt05) Fix() string {
	return "在 PRD 变更日志新增引用该领域事件的 CHG（修改或删除 Payload 签名时说明以 Breaking: 开头），或新增 Relates 含该事件的已批准 ADR；确认后运行 harness lock"
}

const evtSnapshotPrefix = "snapshot:EVT-"

func (evt05) Check(s *workspace.Snapshot) []engine.Violation {
	base := s.Lock.Items
	tracked := false
	for k := range base {
		if strings.HasPrefix(k, evtSnapshotPrefix) {
			tracked = true
			break
		}
	}
	if !tracked {
		return nil // 空基线：锁文件还没有记录领域事件快照
	}
	now := s.LockItems()
	ids := map[string]bool{}
	for _, items := range []map[string]string{base, now} {
		for k := range items {
			if strings.HasPrefix(k, evtSnapshotPrefix) {
				ids[strings.TrimPrefix(k, snapshotPrefix)] = true
			}
		}
	}
	var sorted []string
	for id := range ids {
		sorted = append(sorted, id)
	}
	sort.Strings(sorted)
	var out []engine.Violation
	for _, id := range sorted {
		was, is := base[snapshotPrefix+id], now[snapshotPrefix+id]
		if was == is {
			continue
		}
		what, breaking := "Payload 签名有变化", true
		switch {
		case was == "":
			what, breaking = "是新增的领域事件", false
		case is == "":
			what = "已删除"
		}
		var chg, marked, adr bool
		for _, c := range s.Project.Changes {
			if _, old := base[c.ID]; (!old || was == "") && contains(c.Targets, id) {
				chg = true
				marked = marked || strings.HasPrefix(strings.TrimSpace(c.Note), "Breaking:")
			}
		}
		for _, e := range s.Project.ByKind["ADR"] {
			if _, old := base[e.ID]; (!old || was == "") && effective(e) && contains(e.List("Relates"), id) && adrApproved(s, e.ID) {
				adr = true
			}
		}
		msg := ""
		switch {
		case chg && breaking && !marked && !adr:
			msg = id + " " + what + "，登记它的 CHG 说明没有以 Breaking: 开头"
		case chg || adr:
			continue
		default:
			msg = id + " " + what + "，但没有引用它的新 CHG 条目或已批准 ADR"
		}
		if subs := eventSubscribers(s, id); len(subs) > 0 {
			msg += "；受影响的订阅方：" + strings.Join(subs, ", ")
		}
		out = append(out, engine.Violation{File: workspace.EventsFile, Line: eventSnapshotLine(s, id), Msg: msg})
	}
	return out
}

// eventSubscribers 返回领域事件的订阅方及其负责人，按编号排序：
// 模块有 Owner 时写作 MOD-n（@a, @b），无 Owner 时标注"无负责人"；External 标注为 External（外部系统）。
func eventSubscribers(s *workspace.Snapshot, evtID string) []string {
	e := s.Project.ByID[evtID]
	if e == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, sub := range e.List("Subscribers") {
		if seen[sub] {
			continue
		}
		seen[sub] = true
		if sub == "External" {
			out = append(out, "External（外部系统）")
			continue
		}
		if m := s.Project.ByID[sub]; m != nil && m.Kind == "MOD" {
			owner := strings.Join(m.List("Owner"), ", ")
			if owner == "" {
				owner = "无负责人"
			}
			out = append(out, m.ID+"（"+owner+"）")
		} else {
			out = append(out, sub)
		}
	}
	sort.Strings(out)
	return out
}
