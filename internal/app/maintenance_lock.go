package app

import (
	"errors"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type approvalWriter func(string, string, func(*lock.Lock) (bool, error)) error

// maintenanceView 在准备阶段取得批准及正文，只有正式写入入口可以恢复。
func maintenanceView(root string, write bool) (*workspace.Snapshot, error) {
	v, err := lock.ReadApprovalView(root, true)
	if write && errors.Is(err, lock.ErrApprovalBusy) {
		if err := recoverForWrite(root); err != nil {
			return nil, err
		}
		v, err = lock.ReadApprovalView(root, true)
	}
	if err != nil {
		return nil, err
	}
	return workspace.Load(root, workspace.LoadOptions{Current: v.Current})
}
