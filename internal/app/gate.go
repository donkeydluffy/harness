package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// Gate 加载轻量快照并调用门禁判定（IF-025）；cli 负责用 adapter 解码代理输入、编码判定结果。
// Bash 命令放行前记录命令前快照，命令执行后比对并恢复不被允许的改动（FLOW-03）。
// 快照无法加载时改调 gate.Unloaded（IF-059）；其余内部错误都判定为拒绝（失败即阻断）。
//
// harness:IF-025
func Gate(root string, req gate.Request) gate.Decision {
	registerRules()
	if req.Kind == gate.Command || req.Kind == gate.PostWrite && req.Command != "" && !gate.IsReadOnlyWait(req.Command) {
		var d gate.Decision
		err := lock.WithSnapshotGuard(root, func() error {
			current, err := lock.Read(filepath.Join(root, lock.File))
			if err != nil {
				if req.Kind != gate.PostWrite {
					return err
				}
				// 命令可能破坏了主锁。仅在后置恢复时按无批准状态核对，禁止用此状态放行新命令。
				current = lock.New()
			}
			d = gateWithLock(root, req, current)
			return nil
		})
		if err != nil {
			return gate.Unloaded(root, req, err)
		}
		return d
	}
	return gateWithLock(root, req, nil)
}

func gateWithLock(root string, req gate.Request, current *lock.Lock) gate.Decision {
	// 会话开始与结束运行全量检查，需要源码与测试报告；其余请求用轻量快照。
	full := req.Kind == gate.Stop || req.Kind == gate.SessionStart
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: full, WithTests: full, Current: current})
	if err != nil {
		return gate.Unloaded(root, req, err) // 读取与会话结束按默认配置判定，其余拒绝（ADR-030）
	}
	switch {
	case req.Kind == gate.Command:
		d := gate.Decide(s, req)
		if d.Allow && !gate.IsReadOnlyWait(req.Command) {
			if err := gate.Before(root, req.SessionID); err != nil {
				return gate.Decision{Rule: "gate.error", Reason: "无法记录命令前快照：" + err.Error()}
			}
		}
		return d
	case req.Kind == gate.PostWrite && req.Command != "" && !gate.IsReadOnlyWait(req.Command):
		changes, err := gate.After(root, req.SessionID, gate.AfterAllowed(s, req.Command))
		if err != nil {
			return gate.Decision{Rule: "gate.error", Reason: "命令后比对失败：" + err.Error()}
		}
		return gate.Decision{Allow: true, Feedback: restoreReport(changes)}
	default:
		return gate.Decide(s, req)
	}
}

// restoreReport 列出命令改动中被恢复或无法恢复的文件；全部被允许时为空。
func restoreReport(changes []gate.Change) string {
	var lines []string
	for _, c := range changes {
		switch {
		case c.Restored && c.Saved != "":
			lines = append(lines, fmt.Sprintf("- %s（%s）已恢复为命令前状态；改动后的内容另存在 %s，需要保留时由人在终端复制回去", c.Path, c.Action, c.Saved))
		case c.Restored:
			lines = append(lines, fmt.Sprintf("- %s（%s）已恢复为命令前状态", c.Path, c.Action))
		case c.Reason != "允许":
			lines = append(lines, fmt.Sprintf("- %s（%s）：%s", c.Path, c.Action, c.Reason))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "[gate.write] 命令改动了不允许写入的文件：\n" + strings.Join(lines, "\n")
}
