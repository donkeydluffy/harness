# Claude Code

由 `harness init --agent claudecode` 生成。hook 配置写在 `.claude/settings.json`，skill 写在 `.claude/skills`。两者都是生成文件，改动后 `harness check` 报告 cfg.02；hook 配置只能由人或 harness 命令修改。

## 门禁事件

| 门禁事件 | Claude Code 的 hook | 支持方式 |
|---|---|---|
| 会话开始 | SessionStart | 注入批准状态、可开工任务与上次会话遗留 |
| 写入前拦截 | PreToolUse（Read、Edit、Write、MultiEdit、NotebookEdit、Bash） | 写入前拒绝；Bash 命令放行前记录命令前快照 |
| 命令执行后比对 | PostToolUse、PostToolUseFailure（Bash） | 按实际改动恢复范围外的文件并说明原因 |
| 结束时检查 | Stop | 有失败检查时阻断结束，连续阻断达到上限后放行 |

## 人工设置

无。Claude Code 打开项目时读取 hook 配置；harness 不在 PATH 中时写操作一律拒绝。
