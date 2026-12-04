package app

import (
	"fmt"
	"strings"

	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// Gate 加载轻量快照并调用门禁判定（IF-025）；cli 负责用 adapter 解码代理输入、编码判定结果。
// Bash 命令放行前记录命令前快照，命令执行后比对并恢复不被允许的改动（FLOW-03）。
// 拿不到写入路径的写入（Verify）同样放行并记录写前快照，写入后按实际改动比对（ADR-027）。
// 任何内部错误都判定为拒绝（失败即阻断）。
//
// harness:IF-025
func Gate(root string, req gate.Request) gate.Decision {
	registerRules()
	// 会话开始与结束运行全量检查，需要源码与测试报告；其余请求用轻量快照。
	full := req.Kind == gate.Stop || req.Kind == gate.SessionStart
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: full, WithTests: full})
	if err != nil {
		return gate.Decision{Rule: "gate.error", Reason: "无法加载项目：" + err.Error()}
	}
	what := "命令"
	if req.Verify {
		what = "写入"
	}
	switch {
	case req.Kind == gate.Command || req.Kind == gate.Write && req.Verify:
		d := gate.Decide(s, req)
		if d.Allow {
			if err := gate.Before(root, req.SessionID); err != nil {
				return gate.Decision{Rule: "gate.error", Reason: "无法记录" + what + "前快照：" + err.Error()}
			}
		}
		return d
	case req.Kind == gate.PostWrite && (req.Command != "" || req.Verify):
		changes, err := gate.After(root, req.SessionID, gate.AfterAllowed(s, req.Command))
		if err != nil {
			return gate.Decision{Rule: "gate.error", Reason: what + "后比对失败：" + err.Error()}
		}
		return gate.Decision{Allow: true, Feedback: restoreReport(what, changes)}
	default:
		return gate.Decide(s, req)
	}
}

// restoreReport 列出命令或写入（what）改动中被恢复或无法恢复的文件；全部被允许时为空。
func restoreReport(what string, changes []gate.Change) string {
	var lines []string
	for _, c := range changes {
		switch {
		case c.Restored && c.Saved != "":
			lines = append(lines, fmt.Sprintf("- %s（%s）已恢复为%s前状态；改动后的内容另存在 %s，需要保留时由人在终端复制回去", c.Path, c.Action, what, c.Saved))
		case c.Restored:
			lines = append(lines, fmt.Sprintf("- %s（%s）已恢复为%s前状态", c.Path, c.Action, what))
		case c.Reason != "允许":
			lines = append(lines, fmt.Sprintf("- %s（%s）：%s", c.Path, c.Action, c.Reason))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "[gate.write] " + what + "改动了不允许写入的文件：\n" + strings.Join(lines, "\n")
}
