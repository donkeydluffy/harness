package app

import (
	"context"
	"errors"
	"time"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/toolrun"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// AuditDeps 加载快照，经 IF-047 用 fetch 审计依赖白名单并写入锁文件，返回各包的结果（AC-026-3）。
// fetch 由 cli 传入 IF-051，app 不引入网络包（NFR-001）；参数写作函数类型，与 IF-046 的 Fetch 底层类型相同，app 不必依赖 MOD-14。
//
// harness:IF-049
func AuditDeps(root string, fetch func(ctx context.Context, url string) (body []byte, found bool, err error)) (map[string]lock.DepAudit, error) {
	s, err := workspace.Load(root, workspace.LoadOptions{})
	if errors.Is(err, lock.ErrApprovalBusy) {
		if err := recoverForWrite(root); err != nil {
			return nil, err
		}
		s, err = workspace.Load(root, workspace.LoadOptions{})
	}
	if err != nil {
		return nil, err
	}
	return toolrun.AuditDeps(context.Background(), s, fetch, time.Now())
}
