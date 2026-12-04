# ADR-027 Codex 与 Cursor 适配器

- Status: Proposed
- Relates: FR-044, FR-029, NFR-007, MOD-09, MOD-11, MOD-12, MOD-13, EXT-02

## 背景

Release 5 接入 Codex 与 Cursor（FR-044），并以 Cursor 验证扩展点 EXT-02 的开闭（NFR-007）。两个代理的官方 hook 文档（2026-12-03 读取）：

- Codex：项目配置 `.codex/hooks.json`，事件 SessionStart、PreToolUse、PostToolUse、Stop，输入输出与 Claude Code 基本相同；文件编辑的工具名为 `apply_patch`，补丁文本在 `tool_input.command`，一次补丁可改多个文件；拒绝用 `hookSpecificOutput.permissionDecision: "deny"`；Stop 返回 `decision: "block"` 时以 reason 作为下一轮提示继续。项目 hook 只在受信任的项目中运行，新增或改动的 hook 要在 `/hooks` 中审阅信任后才生效。repo 级 skill 目录为 `.agents/skills`。
- Cursor：项目配置 `.cursor/hooks.json`（`"version": 1`），能阻断的事件有 preToolUse、beforeShellExecution、beforeReadFile；afterShellExecution、afterFileEdit、sessionStart 不能阻断；stop 只能用 `followup_message` 让代理再跑一轮，次数受 `loop_limit` 限制。preToolUse 的写入工具名为 Write，`tool_input` 的字段官方未写明。hook 失败默认放行，`failClosed: true` 时失败即阻断。skill 目录读取 `.agents/skills`、`.cursor/skills`，并兼容读取 `.claude/skills`。

现有代码中门禁的保护文件、生成文件豁免、受检 Markdown 与 init 都写死了 `.claude/settings.json` 与 `.claude/skills`，新增代理就要改门禁判定（MOD-11），违反 EXT-02 的封闭约束。

## 决策

- 代理文件登记在 workspace（IF-052）：适配器注册时登记自己的 hook 配置路径与 skill 目录。门禁把全部已登记代理的 hook 配置视为保护文件；生成文件豁免、受检 Markdown、init 与 cfg.02 都从登记表取路径。新增代理只改适配器目录、模板目录与注册表一行。
- IF-019 增加 SkillDir：claudecode 为 `.claude/skills`，codex 与 cursor 都为 `.agents/skills`，init 对同一目录只写一次。
- 事件映射：
  - codex：SessionStart → session_start；PreToolUse(apply_patch) 解析补丁头（Add/Update/Delete File、Move to）得到全部路径，内容取新增行 → write；PreToolUse(Bash) → command；PostToolUse → post_write；Stop → stop。
  - cursor：sessionStart → session_start（`additional_context`）；preToolUse(Write、Delete) → write；beforeReadFile → read；beforeShellExecution → command；afterShellExecution 与 afterFileEdit → post_write；stop → stop（`followup_message`）。
- 拿不到写入路径时退到写入后比对：Request 增加 Verify（IF-017）。cursor 的 preToolUse 解码不出路径时发出 Verify 的 write 请求，app 放行并记录写前快照；afterFileEdit 发出 Verify 的 post_write，按实际改动恢复范围外的文件，与命令执行后比对（FLOW-03）同一机制。
- 失败即阻断：cursor 的能阻断的 hook 配置 `failClosed: true`；两个代理的 hook 命令在找不到 harness 时输出拒绝，与 claudecode 相同（AC-012-5）。
- 每个代理的支持方式与人工设置（Codex 的 `/hooks` 信任、Cursor 的受信任工作区）写在模板 `agents/<代理>/README.md`，init 为启用的代理写到 `docs/agents/<代理>.md`；三份文档的事件表合起来就是差异表（AC-044-2/B1）。
- 评审 skill（FR-029）作为普通 skill 模板随 init 分发到各代理的 skill 目录；frontmatter 的 `context: fork` 让 Claude Code 在子代理中运行，其他代理忽略该字段，正文要求在新会话或子代理中运行。

## 后果

- 门禁判定的保护文件来自登记表：进程内未注册的代理不受保护。cli 链接全部内置适配器，单元测试需要先注册。
- Cursor 在没有 claudecode 的项目中读 `.agents/skills`；与 claudecode 同时启用时会同时读到 `.claude/skills` 与 `.agents/skills` 中的同名 skill，内容相同，接受这一重复。
- Cursor 的 stop 无法硬阻断：失败项作为 followup_message 让代理继续修复，超过 loop_limit 后代理照常结束，靠 pre-commit 与 CI 兜底。差异表写明这一点。
- Cursor 的 Write 输入字段以真实 payload 样本为准；解码不出路径时走 Verify，安全性不降低，只是拒绝变为事后恢复。
- Cursor 适配器与 Request.Verify 已由 ADR-028 删除，本文中有关 Cursor 与 Verify 的决策不再有效。
- 被否决：在 gate 中按代理名写死路径表。新增代理就要改封闭模块。被否决：把 skill 写到 `.cursor/skills`。与 `.agents/skills` 相比多一份拷贝，Codex 也读不到。被否决：只为启用的代理保护 hook 配置。启用状态没有记录在项目配置中，按文件是否存在判定会让代理先删除文件再绕过。
