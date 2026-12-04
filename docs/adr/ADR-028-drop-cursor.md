# ADR-028 不再支持 Cursor

- Status: Proposed
- Relates: FR-044, NFR-007, MOD-11, MOD-12, MOD-13, IF-017, EXT-02

## 背景

Release 5 按 ADR-027 接入了 Codex 与 Cursor（v0.5.0）。Cursor 可能下线，人决定不再支持它（PRD 第 28 轮澄清）。Cursor 的 Write 工具输入字段官方未写明，本机也没有 Cursor 可用来确认；为它引入的 Request.Verify（拿不到写入路径时先放行、写入后比对恢复）没有其他使用者。Codex 的 hook 输入已用真实会话确认，apply_patch 在写入前就能取得全部路径。

## 决策

- 删除 cursor 适配器（`internal/adapter/cursor`）、它的说明模板与注册表中的一行。`harness gate cursor` 与 `harness init --agent cursor` 不再可用，报告未知代理。
- 删除 IF-017 Request 的 Verify 字段及 app 中的对应分支；写入前拿不到路径的写入不再有写入后恢复的退路。代理的 shell 写入仍由命令执行后比对（FLOW-03）处理。
- NFR-007 的示例扩展改为 Codex：Codex 适配器的提交只涉及适配器目录与注册表文件。
- 代理文件登记表（IF-052）、IF-019 的 SkillDir 与 `.agents/skills` 保留，Codex 仍在使用。

## 后果

- 已用 `--agent cursor` 初始化的项目留有 `.cursor/hooks.json`：它不再在登记表中，不受门禁保护，也不由 cfg.02 比对；hook 命令 `harness gate cursor` 报告未知代理并以非零退出，Cursor 中配置了 failClosed 的 hook 因此阻断。由人删除 Cursor 的 hook 配置与 docs/agents 下的 Cursor 说明。
- 以后接入的代理若也拿不到写入路径，需要重新设计写入后比对，并另立 ADR。
- 被否决：保留 Cursor 适配器但不再维护。没有真实会话验证过它的输入，保留只会留下未经验证的门禁。被否决：保留 Verify 供以后的代理使用。没有使用者的代码路径无法验证，需要时再按当时代理的行为设计。
