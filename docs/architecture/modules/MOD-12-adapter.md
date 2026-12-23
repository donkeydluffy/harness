# MOD-12 adapter 详细设计

- Status: Approved

## 职责与边界

- **职责范围（In-Scope）**：`MOD-12` 属于 `Tier 2 能力层`，负责各编程代理适配器注册表、hook 输入输出协议编解码（`IF-019`）以及代理 hook 配置文件的键控 JSON 共建合并与切片语义校验（`IF-093`，ADR-055）。
- **非职责边界（Out-of-Scope）**：不执行与代理无关的门禁规则判定（归 `MOD-11 gate`）；不编排项目升级事务、备份回滚或托管资产全量规划（归 `MOD-02 app` 与 `MOD-13 scaffold`）。

## 接口

### IF-019 Adapter
- Module: MOD-12
- Covers: FR-012, FR-044, FR-058, FR-066, FR-099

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

Claude Code、Codex、Antigravity 的命令前、成功与失败事件保留原命令、实际工作目录、会话和宿主提供的调用编号。无法取得的事实保持未知，不用仓库根或当前进程目录伪造执行目录，统一交 IF-017 判定。

### IF-093 HookMerger
- Module: MOD-12
- Covers: FR-090

面向代理 hook 配置文件（`.claude/settings.json`、.codex/hooks.json、`.agents/hooks.json`）的统一键控 JSON 共建合并与切片语义校验契约（ADR-055）。核心纯 JSON 合并与切片校验算法封装在内部子包 internal/adapter/hookjson 中，经 `internal/adapter` 类型别名再导出（遵循 `MOD-14` 的 `lang/spec` 模式避免包循环依赖），由 `claudecode`、`codex`、`agy` 三个内置适配器统一实现。

```go
// IF-093
// HookIssue 描述代理 hook 配置文件切片语义校验发现的单条漂移或缺失问题（AC-090-1/E1）。
type HookIssue struct {
	Event  string // 缺失或漂移的事件名（如 PreToolUse、SessionStart）或 "<json>"
	Detail string // 人类可读问题说明
}

// HookMerger 定义代理适配器对 hook 配置文件的键控 JSON 合并与切片语义校验接口（AC-090-1）。
// 替换契约（LSP）：全部内置适配器（claudecode、codex、agy）均实现本接口；
// 前置条件：existing 为磁盘原始字节（为空或全空白时按 "{}" 处理），binary 为 harness 命令名（空时默认 "harness"），
// prevOwned 为升级清单上次登记的本文件 harness 拥有 hook 键列表（形如 "<adapter>:<event>"）。
// 后置条件：
// 1) MergeHookConfig 仅依据稳定所有权标识（"<binary> gate <adapter> " / "harness gate <adapter> "）与 prevOwned，
//    原地更新、新增或移除 harness 拥有的条目，完整保留全部用户顶层字段（permissions/env/model/MCP/其他具名 hook）与用户 hook 条目顺序；
//    existing 为非法 JSON 时返回错误且不返回降级结果；两次对相同输入调用产出逐字节一致的 2 空格缩进按键排序 JSON（NFR-001）。
// 2) VerifyHookConfig 仅校验全部期望的 harness 门禁 hook（事件、matcher 与命令）完整存在且未被弱化，
//    允许用户额外顶层字段与其他工具 hook 条目；缺失或漂移时返回精确到事件的非空列表。
type HookMerger interface {
	MergeHookConfig(existing []byte, binary string, prevOwned []string) (merged []byte, owned []string, err error)
	VerifyHookConfig(existing []byte, binary string) []HookIssue
}

// MergeHookConfig 分派至适配器的 HookMerger 实现；未实现时安全回退至 HookConfig 全量输出。
func MergeHookConfig(a Adapter, existing []byte, binary string, prevOwned []string) (merged []byte, owned []string, err error)

// VerifyHookConfig 分派至适配器的 HookMerger 实现执行切片语义校验；未实现时回退全文件比对。
func VerifyHookConfig(a Adapter, existing []byte, binary string) []HookIssue
```

调用下游接口：纯 JSON 结构化合并与切片语义校验不引入任何外部依赖或新增模块依赖，保持 `MOD-12` 仅依赖 `MOD-09`、`MOD-11` 且严守 `EXT-02` 封闭边界（不改动 `MOD-11`）。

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
