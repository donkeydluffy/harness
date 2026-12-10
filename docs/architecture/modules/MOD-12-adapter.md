# MOD-12 adapter 详细设计

- Status: Approved

## 接口

### IF-019 Adapter
- Module: MOD-12
- Covers: FR-012, FR-044, FR-058, FR-066

```go
// IF-019
type Adapter interface {
	Name() string
	// Decode 把代理 hook 的事件名和标准输入转换为门禁请求；Request.Root 为从代理的当前目录向上
	// 最近的含 harness.json 的目录，其次最近的 git 仓库根，都没有时为当前目录（AC-058-1）。
	Decode(event string, stdin []byte) (gate.Request, error)
	// Encode 把门禁判定转换为代理期望的标准输出和退出码。
	Encode(event string, d gate.Decision) (stdout []byte, exit int)
	// HookConfig 返回写入项目的 hook 配置文件路径与内容。
	HookConfig(binary string) (path string, content []byte)
	// SkillDir 返回该代理读取 skill 的仓库相对目录（ADR-027）。
	SkillDir() string
}
// Register 注册适配器，并以 HookConfig 的路径与 SkillDir 登记代理文件（IF-052）。
func Register(a Adapter)
func Get(name string) (Adapter, bool)
```

## claudecode 适配器

| 事件 | 请求 | 输出 |
|---|---|---|
| SessionStart | session_start | `additionalContext` 注入 |
| PreToolUse（Read/Edit/Write/MultiEdit/NotebookEdit/Bash） | read / write / command | 拒绝时 `permissionDecision: "deny"` |
| PostToolUse（Edit/Write/MultiEdit/Bash） | post_write | 反馈检查结果；Bash 后执行 IF-018 After |
| Stop | stop | 拒绝时 `decision: "block"` |

Decode 失败时判定为拒绝（AC-012-5/E1），hook 配置设置 `onFailure: "block"`。

Decode 填写 Request.Root 与 Cwd：Cwd 取 hook 输入中的 cwd（缺失时为进程当前目录），Root 从 Cwd 向上查找含 `harness.json`、`docs/PRD.md` 或 `.git` 的目录。`harness gate` 以 Root 为根加载快照、保存命令前快照与会话状态，与 hook 进程的当前目录无关；代理的 shell 停在子目录时，判定仍覆盖整个仓库。

## codex 适配器

hook 配置 `.codex/hooks.json`，skill 目录 `.agents/skills`。

| 事件 | 请求 | 输出 |
|---|---|---|
| SessionStart | session_start | `hookSpecificOutput.additionalContext` 注入 |
| PreToolUse（apply_patch） | write：解析补丁头 `*** Add File:`、`*** Update File:`、`*** Delete File:`、`*** Move to:` 得到全部路径，内容取新增行 | 拒绝时 `permissionDecision: "deny"` |
| PreToolUse（Bash） | command | 同上 |
| PostToolUse（apply_patch、Bash） | post_write；Bash 后执行 IF-018 After | `additionalContext` 反馈 |
| Stop | stop | 拒绝时 `decision: "block"`，reason 作为下一轮提示 |

codex 是 EXT-02 的一次扩展：适配器只新增 `internal/adapter/codex/**` 与 `internal/adapter/registry.go` 的一行，配置模板在 `internal/scaffold/templates/agents/codex/**`（AC-N007-1）。不支持 Cursor（ADR-028）。

## agy 适配器

Antigravity（`agy`）的 hook 配置为 `.agents/hooks.json`（顶层按具名 hook 组织，使用 `"harness"` 键；`SessionStart` 与 `Stop` 为扁平处理器数组，`PreToolUse` 与 `PostToolUse` 为带 `matcher` 与 `hooks` 的分组数组），skill 目录为 `.agents/skills`（与 Codex 共用目录，不冲突）。输入与输出使用 camelCase protojson，退出码恒为 0（ADR-038）。

| 事件 | 请求 | 输出 |
|---|---|---|
| SessionStart | session_start | `injectSteps` 注入 `systemMessage`；无反馈时 `{}` |
| PreToolUse（`read_file`/`view_file`、`write_file`/`write_to_file`、`edit_file`/`replace_file_content`/`multi_replace_file_content`、`run_command`） | read / write / command；编辑工具读取当前文件计算写入后内容，读取失败退回新增片段 | 放行输出 `{"decision":"allow"}`；拒绝输出 `{"decision":"deny","reason":...}` |
| PostToolUse（写入工具与 `run_command`） | post_write；`run_command` 后执行 IF-018 After（含工具失败时的错误场景） | 有门禁反馈或拒绝原因时通过 `overwriteResult` 输出；无反馈时 `{}` |
| Stop | stop | 拒绝时 `{"decision":"continue","reason":...}`；放行时 `{}` |

Decode 按 `conversationId` 填 `SessionID`，`cwd` 缺失时回退到 `workspacePaths[0]` 再回退进程当前目录，`Root` 按 AC-058-1 向上查找。输入无法解析或缺少必填参数时返回错误，cli 按拒绝编码输出（`PreToolUse` 输出 `deny` 退出码 0）。hook 命令找不到 `harness` 时，`PreToolUse` 输出 `{"decision":"deny","reason":...}` 退出码 0，`SessionStart` 输出 `injectSteps` 提示，`PostToolUse` 与 `Stop` 输出 `{}`。

agy 遵循 EXT-02 开闭约束：只新增 `internal/adapter/agy/**`、`internal/scaffold/templates/agents/agy/**` 与 `internal/adapter/registry.go` 的一行，不改动 MOD-11。
