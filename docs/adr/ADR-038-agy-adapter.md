# ADR-038 Antigravity（agy）适配器

- Status: Proposed
- Relates: FR-066, FR-044, NFR-007, MOD-12, MOD-13, IF-019, EXT-02

## 背景

Release 11 经 EXT-02 新增 Google Antigravity（`agy`）的门禁支持（FR-066）。Antigravity CLI、Antigravity 2.0 与 Antigravity IDE 共用工作区定制目录 `.agents/`，生命周期 hook 写在 `.agents/hooks.json`，skill 写在 `.agents/skills/*/SKILL.md`（与 Codex 共用 skill 目录，但 hook 配置路径分别为 `.agents/hooks.json` 与 `.codex/hooks.json`，互不冲突）。

与 Claude Code 和 Codex 相比，Antigravity 的 hook 协议存在几处结构性差异：

- 配置文件顶层是具名 hook 映射（如 `{"harness": {...}}`），其中 `SessionStart` 与 `Stop` 为扁平处理器数组，而 `PreToolUse` 与 `PostToolUse` 为带 `matcher` 与 `hooks` 的分组数组。
- 输入输出使用严格 protojson 的 camelCase 字段（如 `conversationId`、`workspacePaths`、`toolCall.name`、`toolCall.args`），出现未知键或非零退出码时工作区 hook 会记录错误并 fail-open；唯有退出码 0 且输出合法 `{"decision":"deny","reason":...}` 才会硬阻断工具调用。
- `PreToolUse` 的 `decision` 为必填字段（实测真实 `agy` 会话确认：省略 `decision` 输出 `{}` 时，代理不会透传，而是以空原因直接拒绝该次工具调用）；放行须显式输出 `{"decision":"allow"}`。
- `PostToolUse` 覆盖工具成功与失败（失败时输入带 `error` 字段），但输出协议仅提供 `overwriteResult`（替换工具返回结果），没有附加的 `additionalContext` 字段。
- `Stop` 阻断结束使用 `{"decision":"continue","reason":...}`，`reason` 作为系统消息注入继续执行。
- 活跃工具名为 `read_file`、`write_file`、`edit_file`、`run_command`，IDE 与旧版工具名为 `view_file`、`write_to_file`、`replace_file_content`、`multi_replace_file_content`，`matcher` 按原样匹配不做别名重写。

## 决策

- **遵循 EXT-02 扩展**：新增 agy 适配器包实现 `IF-019`（`Name()` 返回 `"agy"`、`HookConfig` 返回 `.agents/hooks.json`、`SkillDir()` 返回 `".agents/skills"`），在 `internal/adapter/registry.go` 登记一行，并在代理模板目录下新增 agy 说明模板；不修改门禁判定（MOD-11）、脚手架逻辑（MOD-13）与工作区登记机制（IF-052）。
- **双代工具名兼容**：`PreToolUse` / `PostToolUse` 的 `matcher` 与 `Decode` 同时识别当前 CLI/App 工具名（`read_file`、`write_file`、`edit_file`、`run_command`）与 IDE/旧版工具名（`view_file`、`write_to_file`、`replace_file_content`、`multi_replace_file_content`）。编辑类工具在 `PreToolUse` 读取当前文件计算写入后完整内容（含 `write_file` 的 `Append` 与 `edit_file` 的全量替换/`Edits` 列表），读取失败时退回新增片段，与 Claude Code 适配器保持一致。
- **按 protojson 严格编码且退出码恒为 0**：
  - `SessionStart`：有反馈时输出 `{"injectSteps":[{"systemMessage":{"systemMessage":...}}]}`，无反馈时输出 `{}`。
  - `PreToolUse`：放行输出 `{"decision":"allow"}`；拒绝输出 `{"decision":"deny","reason":...}`。
  - `PostToolUse`：仅在有门禁反馈（产物写后检查结果或命令改动恢复报告）或拒绝原因时输出 `{"overwriteResult":...}`；无反馈时输出 `{}`，保持原始工具输出完整。
  - `Stop`：阻断结束时输出 `{"decision":"continue","reason":...}`；放行时输出 `{}`。
- **失败即阻断的 shell 兜底**：`.agents/hooks.json` 中的命令先检查 `command -v <binary>`；找不到 `harness` 时，`PreToolUse` 输出 `{"decision":"deny","reason":...}` 并以退出码 0 结束（避开工作区 hook 非零退出 fail-open 的行为），`SessionStart` 通过 `injectSteps` 注入安装提示，`PostToolUse` 与 `Stop` 输出 `{}` 并退出码 0。
- **工作目录与项目根解析**：`agy` 运行 hook 进程时把进程当前目录设为 hook 配置所在目录（`.agents/`），因此 `Decode` 优先取输入中的 `cwd`，缺失时取 `workspacePaths[0]`，再退回进程当前目录，并按 AC-058-1 向上查找 `harness.json` 或 `.git` 得到 `Request.Root`。

被否决的方案：

- `PreToolUse` 放行时输出 `{}`（省略 `decision`）：在真实 `agy` 会话中实测会导致所有放行的工具调用（含 `read_file`、`run_command`）被直接拒绝且无原因。
- `PreToolUse` 放行时输出 `{"decision":"ask"}`：会导致每次读取和范围内编辑都弹出人工确认，无法正常使用。
- 仅支持 CLI 新工具名而不兼容旧版/IDE 工具名：Antigravity IDE 或旧版本仍可能发出 `view_file`、`write_to_file`、`replace_file_content`、`multi_replace_file_content`，不兼容会造成写操作静默落入默认只读分支而绕过门禁。
- 依赖非零退出码表达失败即阻断：Antigravity 对用户/工作区级 hook 的非零退出码一律按 fail-open 处理，必须显式输出合法 JSON 的 `deny` 并返回退出码 0。

## 后果

- `harness init --agent agy` 自动生成 `.agents/hooks.json`、`.agents/skills/` 与 agy 代理说明文档（`docs/agents/<代理>.md`）；`.agents/hooks.json` 经 `IF-052` 自动成为保护文件与 `cfg.02` 受检文件。与 `codex` 同时启用时共用 `.agents/skills/`，两份 hook 配置互不干扰。
- `PostToolUse` 在产生门禁反馈（如产物写后检查或命令改动恢复清单）时会经 `overwriteResult` 替换该次工具的原始输出；正常源码写入与无范围外改动的命令输出 `{}`，不受影响。该差异写入 agy 代理说明文档。
- 工作区级 `PreToolUse` hook 若发生命令超时或进程崩溃（未输出合法 JSON），Antigravity 仍按 fail-open 放行；找不到 `harness` 与输入解析失败两条路径均返回合法 `deny` 与退出码 0，保证确定性阻断。
