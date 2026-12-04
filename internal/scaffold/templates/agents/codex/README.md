# Codex

由 `harness init --agent codex` 生成。hook 配置写在 `.codex/hooks.json`，skill 写在 `.agents/skills`。两者都是生成文件，改动后 `harness check` 报告 cfg.02；hook 配置只能由人或 harness 命令修改。

## 门禁事件

| 门禁事件 | Codex 的 hook | 支持方式 |
|---|---|---|
| 会话开始 | SessionStart | 注入批准状态、可开工任务与上次会话遗留 |
| 写入前拦截 | PreToolUse（apply_patch、Bash） | 写入前拒绝：从补丁头取出一次补丁涉及的全部文件，其中一个不被允许就整次拒绝；Bash 命令放行前记录命令前快照 |
| 命令执行后比对 | PostToolUse（Bash） | 按实际改动恢复范围外的文件并说明原因 |
| 结束时检查 | Stop | 有失败检查时阻断结束，失败项作为下一轮提示让代理继续修复 |

## 人工设置

- Codex 只在受信任的项目中运行项目 hook。第一次打开项目、以及 hook 配置变化后，由人在 Codex 中用 /hooks 命令审阅并信任它们；未信任时门禁不生效。
- harness 不在 PATH 中时写操作一律拒绝。
