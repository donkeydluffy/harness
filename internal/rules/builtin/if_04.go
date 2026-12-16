package builtin

import (
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// if04：接口快照中的签名相对锁文件变化时，须有引用该接口的 CHG 或 ADR：修改签名与删除接口须是锁定之后新增的，
// 新增接口（锁文件中没有其快照）任一引用它的 CHG 或未被取代的 ADR 即可，设计阶段登记后被锁定的 CHG 仍算登记；
// 删除接口或修改签名的 CHG 说明以 Breaking: 开头。违规信息列出依赖该接口所属模块的下游模块（AC-009-1、AC-009-2、AC-009-3）。
type if04 struct{}

func (if04) ID() string       { return "if.04" }
func (if04) Covers() []string { return []string{"AC-009-1", "AC-009-2", "AC-009-3"} }
func (if04) Fix() string {
	return "在 PRD 变更日志新增引用该接口的 CHG（删除接口或修改签名时说明以 Breaking: 开头），或新增 Relates 含该接口的 ADR；确认后运行 harness lock"
}

const (
	snapshotPrefix   = "snapshot:"
	ifSnapshotPrefix = "snapshot:IF-"
)

func (if04) Check(s *workspace.Snapshot) []engine.Violation {
	base := s.Lock.Items
	tracked := false
	for k := range base {
		if strings.HasPrefix(k, ifSnapshotPrefix) {
			tracked = true
			break
		}
	}
	if !tracked {
		return nil // 空基线：锁文件还没有记录接口快照
	}
	now := s.LockItems()
	ids := map[string]bool{}
	for _, items := range []map[string]string{base, now} {
		for k := range items {
			if strings.HasPrefix(k, ifSnapshotPrefix) {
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
		what, breaking := "签名有变化", true
		switch {
		case was == "":
			what, breaking = "是新增的接口", false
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
			if _, old := base[e.ID]; (!old || was == "") && e.Fields["Status"] != "Superseded" && contains(e.List("Relates"), id) && adrApproved(s, e.ID) {
				adr = true
			}
		}
		msg := ""
		switch {
		case chg && breaking && !marked:
			msg = id + " " + what + "，登记它的 CHG 说明没有以 Breaking: 开头"
		case chg || adr:
			continue
		default:
			msg = id + " " + what + "，但没有引用它的新 CHG 条目或 ADR"
		}
		if down := downstream(s, id); len(down) > 0 {
			msg += "；受影响的下游模块：" + strings.Join(down, ", ")
		}
		out = append(out, engine.Violation{File: workspace.InterfacesFile, Line: snapshotLine(s, id), Msg: msg})
	}
	return out
}

// downstream 返回 Depends 中含接口所属模块的模块及其负责人（AC-009-2），按编号排序：
// 有 Owner 时写作 MOD-n（@a, @b），没有时标注"无负责人"。
func downstream(s *workspace.Snapshot, ifID string) []string {
	e := s.Project.ByID[ifID]
	if e == nil {
		return nil
	}
	mod := e.Fields["Module"]
	var out []string
	for _, m := range archEntities(s, "MOD") {
		if effective(m) && contains(m.List("Depends"), mod) {
			owner := strings.Join(m.List("Owner"), ", ")
			if owner == "" {
				owner = "无负责人"
			}
			out = append(out, m.ID+"（"+owner+"）")
		}
	}
	sort.Strings(out)
	return out
}
