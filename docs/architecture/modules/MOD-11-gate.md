# MOD-11 gate 详细设计

- Status: Approved

## 职责与边界

- **职责范围（In-Scope）**：判定代理读写、命令、会话开始、写后与会话结束请求（`IF-017`）；核验只读等待例外；维护命令执行前快照与执行后未授权改动回滚（`IF-018`）；处理项目无法加载时的降级判定（`IF-059`）。
- **非职责边界（Out-of-Scope）**：不解析特定代理的原始 Hook 协议 JSON（归 `MOD-12`）；不持有跨进程工作区互斥锁（归 `MOD-02`）；不直接读写批准锁文件或追加事件日志（分别归 `MOD-06` 与 `MOD-01` / `MOD-19`）。

## 接口

### IF-017 Decide
- Module: MOD-11
- Covers: FR-012, FR-024, FR-025, FR-037, FR-047, FR-048, FR-057, FR-044, FR-099, FR-113, FR-117, FR-118

按 FLOW-50 使用作出决定时的请求对象、任务范围和批准状态，在 `Decision` 上携带仅限仓库内部日志链路读取的私有拒绝诊断指针 `*denialDetail`（不导出新公开类型，不扩大 `MOD-11.Public` 导出面，标记 `json:"-"` 不改变代理编码输出）。对已确认的请求路径、未匹配目标、上游批准不可核实、无活动任务分别归类；对非路径命令参数或无法静态确认的目标保留 `Target` 为空（未知），不因补充诊断放宽原有判定。

```go
// IF-017
type Kind string // read / write / command / session_start / post_write / stop
type Request struct {
	Kind      Kind
	Root      string   // 项目根（绝对路径），由适配器从代理执行工具时的目录向上查找；快照、会话状态与判定都以它为根
	Cwd       string   // 代理执行工具时的目录（绝对路径）；command 中的相对路径从这里开始解析
	Paths     []string // 已解析为仓库相对路径
	Content   string   // write 时的新内容或补丁
	Command   string   // command 时的原始命令
	SessionID string
	CallID    string   // 宿主可选调用编号，缺失时仅允许唯一匹配
}
type denialDetail struct {
	Cause, Task, Target, ScopeMatch, Approval string
}
type Decision struct {
	Detail   *denialDetail `json:"-"` // 包内私有结构指针，仅在拒绝时供内部事件记录读取字段，见 formats.md 第 12 节
	Allow    bool
	Rule     string // 拒绝时的门禁规则编号，如 gate.write
	Reason   string
	Feedback string // 反馈给代理的文字（检查结果、会话注入内容）
}
func Decide(s *workspace.Snapshot, req Request) Decision
```

IsReadOnlyWait 只筛选语法。授予例外还须验证 IF-019 提供的目录、原始调用和程序身份。按实际执行环境解析后的文件须与受信 Harness 程序为同一文件。源码形式还须验证 Go 工具、规范化工作目录及源码与受信自举构建的对应关系。仅项目名、模块名、同名路径或仓库自报的标识均不够。无法证明时仍走普通门禁。

### IF-018 Snapshot
- Module: MOD-11
- Covers: FR-012, FR-056, FR-098, FR-099

```go
// IF-018
type Change struct {
	Path     string
	Action   string // created / modified / deleted
	Restored bool   // 已恢复为命令前状态
	Reason   string // 未恢复的原因（被允许或文件过大）
	Saved    string // 恢复前另存的位置（仓库相对路径），没有另存时为空
}
// Before 在命令执行前记录仓库文件的 (路径, 大小, mtime) 与小文件内容副本，存于 .harness/snap/<会话>。
func Before(root, sessionID string) error
// After 比对命令前后状态；不被 allowed 允许的改动恢复为命令前内容，新建文件删除。
// 恢复或删除前把文件当前内容另存到 .harness/session/restored/<时间>/<路径>（AC-056-2）。
func After(root, sessionID string, allowed func(path string) bool) ([]Change, error)
// Running 报告是否有代理命令正在执行（存在未被 After 清除的命令前快照），since 为其中最早的快照时间（AC-056-1）。
func Running(root string) (since time.Time, ok bool)
```

IF-025 在工作区互斥内登记与消费快照，按宿主调用标识关联前后事件。同一会话有多条命令且无调用编号时，用原始命令、目录及会话匹配唯一活动项。匹配不唯一则保留快照并报告原因。成功、失败和重复后置事件均不得清理别的调用。过期快照经人工确认退出保护后，迟到的后置事件不得恢复旧批准。

### IF-059 Unloaded
- Module: MOD-11
- Covers: FR-012, FR-025

```go
// IF-059
// Unloaded 在项目无法加载（如锁文件无法解析）时判定（ADR-030）：read 只按默认敏感路径拒绝；
// stop 计入连续阻止次数，达到默认上限 3 次后放行并把加载错误写入进度文件"未完成"段；其余请求拒绝（gate.error）。
func Unloaded(root string, req Request, loadErr error) Decision
```

## 判定顺序

1. `gate.protect` 与版本漂移守卫：
   - 若项目快照加载了 .harness/manifest.json 且经 `IF-090` 判定当前运行二进制版本低于 `minHarnessVersion` 或不支持 `schemaVersion`，对写与命令请求立即 Fail-Closed 拒绝（`gate.version`）并提示先升级本机 harness 二进制（AC-089-4，ADR-054）；
   - 写入锁文件、锁文件正文快照（`.harness/approved-texts.json.gz`，ADR-047）、违规基线（.harness/baseline.json，ADR-049）、升级清单（.harness/manifest.json，ADR-054）、`harness.json`、hook 配置，或产物状态行改为 Approved，或执行不带 `--dry-run` 的 `harness approve`（含无参引导模式）、基线冻结命令、不带 `--dry-run` 的 harness upgrade 命令 → 拒绝（并提示由人在终端执行或改用只读命令，ADR-046、ADR-049、ADR-050、ADR-054）。执行 harness preflight、`harness approve --dry-run`、只读 harness wait-approve、只读迁移扫描与只读 harness upgrade --dry-run 放行。
2. `gate.sensitive`：读写敏感路径 → 拒绝（`sensitiveAllow` 除外）。
3. `gate.secret`：写入内容命中密钥规则 → 拒绝。高熵 token 去掉开头的 `变量名=` 后，按 `/` 分出的每一段都是单词形状或十六进制串时视为路径，不按熵判定（AC-025-2）。
4. `gate.command`：危险命令 → 拒绝；命令中解析出的写入目标按第 5、6 步判定。
5. `gate.write`：按 FLOW-35 在开工与源码写入前检查 IF-095 的前置条件。源码写入须有 InProgress 任务、路径在其范围内，且该任务的批准链（IF-028 Chain）全部有效；失效时拒绝并列出失效单位与原因（AC-047-4）。
6. 放行。`docs/` 下的产物任何时候都可写（AC-048-2），Release 1 的 `gate.artifact` 删除。

## Bash 命令解析

用 `mvdan.cc/sh/v3/syntax` 解析命令（ADR-003、ADR-061）：重定向目标（含 `>`、`>>`、`>|` 等输出覆盖重定向）、`tee`、`cp`、`mv`、`rm`、`touch`、`mkdir`、`sed -i`、`git checkout -- <path>`、`git restore` 的真实文件操作数作为写入目标。`sed -i` 须跳过备份后缀（含 BSD `sed -i ''` 的独立后缀参数）、选项与第一个替换脚本（或 `-e`/`-f` 参数），仅将后续已确认的文件参数作为目标，绝不把替换表达式写入 `denialDetail.Target`（AC-117-1）。`cp`、`mv`、`install`、`ln` 的最后一个操作数是目标，它含变量时目标无法判定，不以前面的操作数代替（AC-012-2）。无法静态判定的命令（脚本、解释器）与无法判定的目标在拒绝明细中保持目标未知；获放行执行时由 IF-018 事后比对。

## 结束检查

连续阻止达到上限后，未通过项写入进度文件的"未完成"段（`## 未完成` 到下一个任意级别的标题或文件末尾）；段正文只有列表、不含标题，替换与清除不改动段外的进度记录（AC-057-1）。

`session_start` 注入 IF-028 Summarize 的批准状态摘要与建议的 skill（AC-048-3），取代当前阶段。

`stop` 请求运行全量检查；同一会话连续拒绝次数存于 `.harness/session/<会话>.json`，达到 `stopMaxBlocks` 后放行，并把未通过项写入 `docs/progress.md` 的"未完成"段。项目无法加载时由 IF-059 判定：读不到配置，上限取默认值，计数与正常结束检查共用同一个会话状态文件（AC-012-4/E2）。

Release 8：会话开始的冒烟命令经 IF-061 在项目根运行，Windows 上没有 sh 时用 cmd /C（AC-061-5，ADR-033）。
