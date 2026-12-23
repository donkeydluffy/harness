package app

import (
	"fmt"

	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ViolationsError 表示命令因检查未通过而没有执行。
type ViolationsError struct{ Report engine.Report }

func (e *ViolationsError) Error() string {
	return fmt.Sprintf("检查未通过（%d 条违规）", len(e.Report.Violations))
}

// Lock 在产物文档检查通过后重算哈希写入锁文件；保留批准记录（IF-023）。
// 空批准集合保留第 2 版，已有批准写为第 3 版：第 1 版的按文件批准同时迁移为按单位批准（AC-047-6），读到的 phase 字段丢弃（AC-048-1）。
// 需要源码、测试报告或 git 的规则不参与：只有 PRD、还没有代码时就要能锁定。
// 依赖白名单的规则 pkg.* 也不参与：审计结果由 audit deps 写入锁文件，不阻止锁定需求与设计（AC-004-3）。
// 检查未通过时返回 *ViolationsError，锁文件不变。
//
// harness:IF-023
func Lock(root string) error {
	registerRules()
	return lock.UpdateApproval(root, "lock", func(l *lock.Lock) (bool, error) {
		s, err := workspace.Load(root, workspace.LoadOptions{Current: l})
		if err != nil {
			return false, err
		}
		rep := engine.Run(s, lockRules())
		if len(rep.Errors) > 0 {
			return false, rep.Errors[0]
		}
		if len(rep.Violations) > 0 {
			return false, &ViolationsError{Report: rep}
		}
		refreshLock(s)
		return true, nil
	})
}

func refreshLock(s *workspace.Snapshot) {
	l := s.Lock
	if !l.ByUnit() {
		migrate(s, l)
	}
	l.Items = s.LockItems()
	for id := range s.ArchivedTasks {
		trimArchived(l, id)
	}
}

func trimArchived(l *lock.Lock, id string) {
	if u, ok := l.Units[id]; ok {
		u.Text = ""
		l.Units[id] = u
	}
}

// migrate 把第 1 版锁文件的按文件批准换算为按单位批准，有换算结果时写入审计记录 unit-migration（AC-047-6）。
func migrate(s *workspace.Snapshot, l *lock.Lock) {
	l.Version = lock.UnitVersion
	if len(l.Legacy) == 0 {
		l.Units = map[string]lock.UnitApproval{}
		return
	}
	units, raw := approval.Migrate(s)
	l.Units = units
	l.Legacy = []lock.Approval{}
	l.Audit["unit-migration"] = raw
}

// lockRules 是 Lock 运行的规则：产物文档规则中去掉 pkg.*。
func lockRules() engine.Selector {
	var sel engine.Selector
	for _, id := range docRules().IDs {
		if !strings.HasPrefix(id, "pkg.") {
			sel.IDs = append(sel.IDs, id)
		}
	}
	return sel
}
