# Antigravity（agy）

由 `harness init --agent agy` 生成。hook 配置写在 `.agents/hooks.json`，skill 写在 `.agents/skills`（与 Codex 共用 skill 目录，两份 hook 配置互不冲突）。两者都是生成文件，改动后 `harness check` 报告 cfg.02；hook 配置只能由人或 harness 命令修改。

## 门禁事件

| 门禁事件 | Antigravity 的 hook | 支持方式 |
|---|---|---|
| 会话开始 | SessionStart | 通过 `injectSteps` 的 `systemMessage` 注入批准状态、可开工任务与上次会话遗留 |
| 写入前拦截 | PreToolUse（`read_file`/`view_file`、`write_file`/`write_to_file`、`edit_file`/`replace_file_content`/`multi_replace_file_content`、`run_command`） | 写入前拒绝输出 `{"decision":"deny","reason":...}`（退出码 0）；放行输出 `{"decision":"allow"}`；`run_command` 放行前记录命令前快照 |
| 命令执行后比对 | PostToolUse（写入工具与 `run_command`，含失败场景） | 按实际改动恢复范围外的文件并说明原因；有反馈时通过 `overwriteResult` 输出（替换该次工具结果），无反馈时输出 `{}` 不影响原始结果 |
| 结束时检查 | Stop | 有失败检查时输出 `{"decision":"continue","reason":...}` 阻断结束，连续阻断达到上限后放行 |

## 人工设置

- 无。Antigravity CLI、Antigravity 2.0 与 Antigravity IDE 打开工作区时自动读取 `.agents/hooks.json` 与 `.agents/skills`。
- Antigravity 对工作区级 hook 的非零退出码或超时按 fail-open 处理；hook 命令在 PATH 找不到 `harness` 以及输入无法解析时均以退出码 0 输出合法的 `deny` 保证拒绝。
