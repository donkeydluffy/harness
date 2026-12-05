package gate

import (
	"github.com/donkeydluffy/harness/internal/workspace"
)

// Unloaded 在项目无法加载（如锁文件无法解析）时判定（IF-059，ADR-030）。配置读不到，按默认配置判定：
// read 只拒绝默认敏感路径（AC-025-1/B2）；stop 计入连续阻止次数，达到默认上限后放行并把加载错误写入
// 进度文件"未完成"段（AC-012-4/E2）；其余请求拒绝（gate.error），修复由人在终端完成。
//
// harness:IF-059
func Unloaded(root string, req Request, loadErr error) Decision {
	reason := "无法加载项目：" + loadErr.Error()
	cfg := workspace.DefaultConfig()
	switch req.Kind {
	case Read:
		return Decide(&workspace.Snapshot{Root: root, Config: cfg}, req)
	case Stop:
		st, save := loadSession(root, req.SessionID)
		return block(root, req.SessionID, cfg.StopMaxBlocks, st, save, "项目无法加载", reason)
	default:
		return deny("gate.error", "%s", reason)
	}
}
