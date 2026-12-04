# Cursor

由 `harness init --agent cursor` 生成。hook 配置写在 `.cursor/hooks.json`，skill 写在 `.agents/skills`。两者都是生成文件，改动后 `harness check` 报告 cfg.02；hook 配置只能由人或 harness 命令修改。能阻断的 hook 设了 failClosed：harness 出错、超时或没有输出时同样阻断。

## 门禁事件

| 门禁事件 | Cursor 的 hook | 支持方式 |
|---|---|---|
| 会话开始 | sessionStart | 注入批准状态、可开工任务与上次会话遗留 |
| 写入前拦截 | preToolUse（Write、Delete）、beforeReadFile、beforeShellExecution | 写入前拒绝；Cursor 未写明 Write 工具输入的字段，解码不出路径时放行并记录写前快照，改为写入后比对；命令放行前记录命令前快照 |
| 命令执行后比对 | afterShellExecution、afterFileEdit | 按实际改动恢复范围外的文件；这两个事件不能阻断，Cursor 也不读取它们的输出，恢复说明不会反馈给代理 |
| 结束时检查 | stop | 不能硬阻断：有失败检查时以 followup_message 让代理继续修复，超过 loop_limit 次后代理照常结束，由提交检查与 CI 兜底 |

## 人工设置

- 项目 hook 只在受信任的工作区中运行；打开项目时由人信任该工作区。
- harness 不在 PATH 中时写操作一律拒绝。
