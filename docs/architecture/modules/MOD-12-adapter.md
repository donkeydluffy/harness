# MOD-12 adapter 详细设计

- Status: Approved

## 接口

### IF-019 Adapter
- Module: MOD-12
- Covers: FR-012, FR-044, FR-058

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

## cursor 适配器

hook 配置 `.cursor/hooks.json`（`"version": 1`，能阻断的 hook 设 `failClosed: true`），skill 目录 `.agents/skills`。

| 事件 | 请求 | 输出 |
|---|---|---|
| sessionStart | session_start | `additional_context` 注入 |
| preToolUse（Write、Delete） | write；解码不出路径时 Verify | 拒绝时 `permission: "deny"` 与 `agent_message` |
| beforeReadFile | read | 同上 |
| beforeShellExecution | command | 同上 |
| afterShellExecution | post_write，执行 IF-018 After | 不能阻断，恢复清单写入标准错误 |
| afterFileEdit | post_write（Verify 时执行 IF-018 After） | 同上 |
| stop | stop | 拒绝时 `followup_message`，受 `loop_limit` 限制 |

cursor 是 EXT-02 的一次扩展：只新增 `internal/adapter/cursor/**`、`internal/scaffold/templates/agents/cursor/**` 与 `internal/adapter/registry.go` 的一行（AC-N007-1）。
