# MOD-02 app 详细设计

- Status: Approved

## 职责与边界

应用层编排检查、人工会话和维护操作，负责把同一快照交给下游。批准图与记录计算归 MOD-15，互斥及恢复归 MOD-06，命令身份与快照归 MOD-11，通知投递归 MOD-01。

## 升级指引语义核查与测试隔离边界（Release 26.4 核对）

经核对 `T-440`、`T-451`、`T-455` 生产与集成测试改动，MOD-02 保持既有 21 个对外接口签名与 11 条下游依赖边不变，内部落地两项边界收紧：

1. **多语言分片指引深层语义核查（`internal/app/upgrade_guidance.go`）**：
   - 双变量角色判定按子句切分并识别同子句前置/后置定语边界（`splitDualVarSegments`），准确区分 `HARNESS_SHARD_ID`（流水线标识）与 `HARNESS_SHARD_ROOT`（暂存根目录）的同义合法改写与用途互换，消除“使用流水线标识 HARNESS_SHARD_ID 和暂存根目录 HARNESS_SHARD_ROOT”等前置定语误报。
   - 步骤顺序校验聚焦 `### 多语言 CI 汇总` 章节并结合围栏代码块逐段偏序扫描（`checkFencedStepOrder`），强制分片产出（`check integration/lint/unit --lang`）→ 汇总（`check collect`）→ 冒烟（`check smoke`）→ 独立全量 `harness check` 的先后偏序，阻断代码块内及 `smoke` 之前的步骤倒置与正文/示例矛盾。
2. **默认 10 分钟耗时预算与并行测试隔离**：
   - 集成测试按同快照复用编译产物（源码或参数变化即重编、编译失败立即报错不回退旧二进制）并采用同目录独立临时输出路径（`os.CreateTemp`）消除并发冷构建竞争；缓存初始化与夹具准备的互斥区均以 `defer Unlock()` 收口。
   - 涉及进程级全局变量或 `flock` 继承的批准恢复测试保持串行执行，避免与并行用例产生假性锁竞争；跨进程就绪等待使用充裕超时余量确保默认 `unset GOFLAGS` 稳定通过。

## 接口

### IF-022 Check
- Module: MOD-02
- Covers: FR-007, FR-017, FR-079, FR-080, FR-113

按 FLOW-50 保留 IF-012 返回的逐条违规及其诊断。违规与告警仍分离，不能用一次检查的规则与文件集合推导每条违规的来源。

```go
// IF-022
type CheckOptions struct {
	Rules       []string // 规则编号或前缀；空表示全部
	Commits     string   // 提交范围；为空时检查暂存区
	MessageFile string   // commit-msg hook 传入的提交信息文件
	JSON        bool
	Commands    []string // cli 的全部子命令名（AC-030-2）
}
// Check 注册内置规则与项目自定义规则（IF-036），先用样本验证自定义规则（IF-013），再运行引擎。
// 产品模式（mode == "product"）在未显式指定规则列表时自动仅运行产品层适用规则（AC-080-1）；
// 存在 .harness/baseline.json 时仅豁免命中 10 条允许冻结存量噪音规则且未落在当前 git diff 变更行号范围内的已冻结违规，核心红线规则永不豁免（AC-079-1、AC-079-2）。
// 返回的 error 只表示内部错误（产物不可读、选择器没有匹配的规则），与"有违规"区分。
func Check(root string, opt CheckOptions) (engine.Report, error)

// TraceRow 是覆盖矩阵的一行：一条纳入范围的需求及覆盖它的有效设计元素。
type TraceRow struct {
	Requirement string   `json:"requirement"`
	Title       string   `json:"title"`
	Elements    []string `json:"elements"`
}
var TraceFormats = []string{"md", "json"}
func Trace(root, format string) ([]byte, error)
```

### IF-023 Lock
- Module: MOD-02
- Covers: FR-004, FR-047, FR-048, FR-098

```go
// IF-023
// ViolationsError 表示命令因检查未通过而没有执行（Lock、Approve 返回），cli 据此输出违规并以退出码 1 结束。
type ViolationsError struct{ Report engine.Report }

// Lock 在产物文档规则（不需要源码、测试报告、git 的规则）通过后重算哈希写入锁文件；保留批准记录。
// 依赖白名单的规则 pkg.* 不参与：审计结果由 audit deps 写入锁文件，不阻止锁定需求与设计（AC-004-3）。
// v1 按文件批准迁移到单位，丢弃旧 phase。已有 v3、有单位记录或有归档时写 v3 与正文，空单位新基线可保留 v2。
func Lock(root string) error
```

文档检查后经 IF-098 重载，核对产物未漂移再替换 Items。IF-075 只裁剪本次已归档正文，IF-083 合入已核验的规格，IF-084 只更新对应契约。IF-092 迁移和回滚使用同一写入口，旧备份不能覆盖其后成功的批准。IF-049 将联网查询交给 IF-047。

### IF-024 Approve
- Module: MOD-02
- Covers: FR-037, FR-047, FR-046, FR-056, FR-098, FR-101

```go
// IF-024
type Terminal interface{ IsInteractive() bool; Confirm(prompt string) bool; Notify(msg string); Identity() string }
var ErrNotInteractive, ErrDeclined, ErrNothingPending error // 不在交互式终端中；批准人在确认提示处拒绝；范围内没有待批准单位
// Approve 列出 target（产物路径、prd 或单位编号）范围内待批准的单位与差异（IF-029），
// 运行批准前检查（MOD-15 内部设计、AC-046-7），人确认后把批准记录写入锁文件；没有待批准单位时返回 ErrNothingPending，cli 提示后以 0 退出（AC-047-2/B1）。
// 锁文件仍有第 1 版的按文件批准时返回错误，提示先运行 harness lock；检查未通过时返回 *ViolationsError。
// 代理命令正在执行（IF-018 Running）时先用 Notify 提示并等待其结束，再加载快照；快照早于 10 分钟前时改为 Confirm 询问是否继续。
// 写入前在工作区互斥内再查一次，有命令开始执行则释放互斥，等待后重新列出待批准单位并再次确认（AC-056-1）。
func Approve(root, target string, t Terminal) error
func ApproveCascade(root, target string, t Terminal) error
// 指定目标与级联的 CLI 入口。原两个调用保留错误返回契约。
func ApproveTarget(root, target string, cascade bool, t Terminal) (ApproveSessionSummary, error)
```

由 IF-099 取得所见版本，IF-029 选取目标。approval_update 中的 reviewBatch 保存内容、前值和上游集合。确认后同 IF-086 共用一次复核提交，经 IF-098 在最新状态中检查原集合、门禁与 IF-018 活动命令，漂移报 ErrDigestDrift，遇忙释放后重试。重复确认返回新增零，首次即无目标仍为 ErrNothingPending。

### IF-025 Gate
- Module: MOD-02
- Covers: FR-012, FR-024, FR-025, FR-098, FR-099, FR-113, FR-117

按 FLOW-50 原样透传 IF-017 在同一快照得到的私有拒绝诊断字段（原因、任务、已确认目标、范围匹配与批准状态）。对无法静态确认的命令目标或快照加载失败项保持目标未知，不事后读取新状态填补，也不回显命令参数原文。记录由 MOD-01 调用 IF-044。

```go
// IF-025
// Gate 加载快照并调用门禁判定；cli 负责用 adapter 解码代理输入、编码判定结果。
// 快照无法加载时改调 gate.Unloaded（IF-059）。
func Gate(root string, req gate.Request) gate.Decision
```

IF-017 放行后再核实等待例外。普通命令经 IF-098 的快照互斥入口执行 IF-018 登记或恢复，先取互斥再采集受保护基线，退出互斥才执行外部命令。失败事件同样按原调用归属处理。互斥或快照失败返回 gate.error，禁止静默放行。

### IF-026 Init
- Module: MOD-02
- Covers: FR-001, FR-043

```go
// IF-026
func Init(root string, opt scaffold.InitOptions) (scaffold.Result, error)
```

### IF-057 UIBuild
- Module: MOD-02
- Covers: FR-015

```go
// IF-057
// UIBuild 由 design/tokens.json 生成全部 token 输出格式的文件（IF-056 Build），返回写入的路径（AC-015-1）。
// skeleton 为真且 token 文件不存在时先写入 scaffold.TokenSkeleton（harness init --ui，AC-015-4）。
// token 文件不存在或解析失败时返回错误并列出出错的 token 路径，不写任何文件（AC-015-1/E1）。
func UIBuild(root string, skeleton bool) ([]string, error)
```

### IF-038 Run
- Module: MOD-02
- Covers: FR-014, FR-021, FR-023, FR-027, FR-061, FR-093, FR-103, FR-104, FR-105, FR-106, FR-107, FR-108, FR-109, FR-110, FR-111, FR-112, FR-114, FR-115, FR-116, FR-120

FLOW-47、FLOW-48 沿用 IF-097 的语言锁和工作目录。执行失败原样保留受影响语言、原因类别及重跑指引。汇总只核对、还原本轮分片，遇到文件与父目录冲突、大小写输入别名冲突或 `scripts-v2` 跨版本失配时在落盘前整组零写入拒绝。缺少 `scripts-v2` 脚本选择证据的旧记录在读、汇总和全量验收中一律失效。跨进程恢复测试与默认集成测试复用进程内受控构建辅助，使默认入口在标准 10 分钟预算内完成（ADR-061）。FLOW-49 使用真实命令和工具调用哨兵验证上述边界。FLOW-52 经同包配套入口 `RunPlatform(root, kind, lang, platform string)` 透传可选 `--platform`（仅允许与 `kind == "integration"` 及非空 `--lang` 组合，拒绝 `collect` 或其他检查种类传 `--platform`）至 `toolrun.IntegrationPlatform`（ADR-062）。

按检查种类选择本地执行、分语言产出或整体汇总。IF-009 为 integration 和 collect 加载当前源码与配置，避免旧报告阻止重跑。

```go
// IF-038
// MissingTool 是工具未安装时 Run 返回的错误，cli 据此给出安装提示（AC-014-2）。
type MissingTool = toolrun.MissingTool
var ToolKinds = []string{"lint", "unit", "smoke", "mutation", "perf", "integration", "collect"}
// 常规工具调用 IF-030 ~ IF-032、IF-043、IF-048，随后重载并运行同名规则。
// lang 非空只允许 lint、unit 和 integration。lint 与 unit 按 IF-063 选择报告（AC-061-3）。
// integration 调用 IF-097，collect 只调用 toolrun.Collect 还原已核对的产物。
func Run(root, kind, lang string) (engine.Report, error)
```

integration 按 FLOW-40、FLOW-45、FLOW-46 校验本轮输出。指定语言时只返回本片结果，未指定时重载全部报告并报告快照诊断。collect 按 FLOW-44 对所有配置语言一次汇总，成功返回空违规列表，不执行测试或代替 IF-022 全量验收。

替换实现须保持分支的副作用和错误通道。非法参数在调用工具前返回错误，工具缺失保留 MissingTool 约定。集成或汇总校验失败返回对应种类的违规及恢复指引，文本和 JSON 均以非零退出。例行验收不调用 Run。

### IF-039 Snapshot
- Module: MOD-02
- Covers: FR-018, FR-072

```go
// IF-039
// Snapshot 从源码锚点提取接口签名（IF-035），写入接口快照文件 docs/architecture/interfaces.txt（AC-018-1）；
// 当项目存在 docs/architecture/events.md 或源码中含 harness:EVT-n 锚点时，同步按事件编号排序写入
// docs/architecture/events.txt（AC-072-4，ADR-044）；不使用领域事件的项目不生成该文件。
func Snapshot(root string) error
```

### IF-042 Codeowners
- Module: MOD-02
- Covers: FR-009

```go
// IF-042
// Codeowners 按模块的 Owner 生成 .github/CODEOWNERS：每个模块的 Paths 归其 Owner；接口锚点所在文件的 owner
// 再加上依赖该接口所属模块的全部下游模块的 Owner（AC-009-6）。已有文件第一行不是生成标记时不覆盖并返回错误。
func Codeowners(root string) (path string, err error)
```

另导出 RegisterRules：把内置规则注册到 engine（只注册一次），供不经 Check 运行规则的调用方使用，如 cli 在调用 metrics 统计前注册（ADR-024）。它不是跨模块契约，不设接口编号。

### IF-049 AuditDeps
- Module: MOD-02
- Covers: FR-026

```go
// IF-049
// AuditDeps 加载快照，经 IF-047 用 fetch 审计依赖白名单并写入锁文件，返回各包的结果（AC-026-3）。
// fetch 由 cli 传入 IF-051，app 不引入网络包（NFR-001）；参数写作函数类型，与 IF-046 的 Fetch 底层类型相同，app 不必依赖 MOD-14。
func AuditDeps(root string, fetch func(ctx context.Context, url string) (body []byte, found bool, err error)) (map[string]lock.DepAudit, error)
```

### IF-069 QualityTree
- Module: MOD-02
- Covers: FR-071

用于 `harness trace --quality [--format md|json]` 输出按质量属性分组的质量场景树与适应度函数守护状态（ADR-043）。

```go
// IF-069
// QualityTree 加载项目快照（含 NFR 质量场景四元组、显式与隐式 Fitness 绑定），注册内置规则与项目自定义规则，
// 仅针对被 NFR 绑定的规则子集运行确定性检查（不执行外部工具命令，性能阈值直接读 perf 报告），
// 按 Attribute 分组输出 Markdown 或 JSON 格式的质量场景树及每条 NFR 的守护状态（pass / warn / fail / manual / unbound）。
// 前置条件：format 必须为 "md" 或 "json"（否则返回参数错误）；root 为合法仓库目录。
// 后置条件：相同快照与报告输入产生逐字节一致的输出（NFR-001）；不修改任何仓库文件。
func QualityTree(root, format string) ([]byte, error)
```

调用下游接口：经 `IF-009`（`MOD-09`）加载快照并提取质量场景与隐式绑定，经 `IF-014`（`MOD-05`）注册内置规则，经 `IF-036`（`MOD-17`）加载已登记的自定义规则，经 `IF-012`（`MOD-04`）评估已绑定规则状态。`Trace`（无 `--quality`）保持原格式与行数不变（AC-007-4），并将有效 `EVT-n` 纳入设计元素覆盖列（AC-072-1）。

## 审批前检查（Release 9）

`Approve`（IF-024）的批准前检查（`unitViolations`）在运行文档规则之外，还对本次待批准的 `Status` 为 `Active` 的需求单位检查：凡已编写至少一条未 Removed 用例的验收标准，即使 `Release > Current-Release`，也必须同时具备至少一个未 Removed 的 N 用例和一个未 Removed 的 B 或 E 用例，缺失时按 `prd.07` 拒绝批准；0 条用例的未来版本占位验收标准不拒绝（FR-065，AC-065-3，ADR-036）。

## 原生 UI token 生成（Release 10）

`UIBuild`（IF-057）加载 `harness.json` 读取 `uiFormats`（缺省或为空时按 `tokenfmt.DefaultFormats` 生成 `css`、`tailwind`），调用 `tokenfmt.BuildFor` 只生成声明的格式（支持 Swift 资源目录等多文件格式），未声明的格式不生成（FR-064，AC-064-1，ADR-037）。

### IF-073 Preflight
- Module: MOD-02
- Covers: FR-074

用于 harness preflight [--cascade] [--json] <target> 与只读别名 `harness approve --dry-run`，在不接收 `Terminal`、不等待 `.harness/snap/` 且永不写锁文件的前提下，复用与真实批准一致的校验管线返回预检报告与 8 位批次校验码（ADR-046）。

```go
// IF-073
type PreflightUnit struct {
	ID     string   `json:"id"`
	Kind   string   `json:"kind"`
	File   string   `json:"file"`
	Line   int      `json:"line"`
	Status string   `json:"status"` // added / modified / stale
	Cause  []string `json:"cause,omitempty"`
}

type PreflightSummary struct {
	Total    int `json:"total"`
	Added    int `json:"added"`
	Modified int `json:"modified"`
	Stale    int `json:"stale"`
	Cascade  int `json:"cascade"`
}

type PreflightReport struct {
	Target     string              `json:"target"`
	Cascade    bool                `json:"cascade"`
	Digest     string              `json:"digest"`
	Nothing    bool                `json:"nothing"`
	Disclaimer string              `json:"disclaimer"`
	Command    string              `json:"command"`
	Summary    PreflightSummary    `json:"summary"`
	Pending    []PreflightUnit     `json:"pending"`
	Violations []engine.Violation  `json:"violations,omitempty"`
	Hints      []string            `json:"hints,omitempty"`
}

// Preflight 加载快照，计算目标范围内（可选级联）待批单位、8 位批次校验码（IF-072）与全部批准前校验结果（文档规则、未来版本用例完整性、上游硬阻断、批准前自定义规则及复用提示）。
// 前置条件：root 为合法仓库目录；target 为 prd、产物路径或单位编号。
// 后置条件：严格只读，永不修改 harness.lock 或任何工作区文件，不检查交互终端，不等待 .harness/snap/；若存在阻断违规，报告中 Violations 非空且由调用方以退出码 1 返回。
func Preflight(root, target string, cascade bool) (PreflightReport, error)
```

调用下游接口：经 `IF-009` 加载快照，经 `IF-029` 获取待批/级联单位，经 `IF-072` 计算 8 位批次校验码，经 `IF-014`/`IF-036`/`IF-012` 运行批准前校验。`Approve`（IF-024）确认提示同步展示 `IF-072` 计算的 8 位批次校验码。

### IF-075 Archive
- Module: MOD-02
- Covers: FR-075

用于 harness archive --release <R> [--only-done] [--dry-run] 将已完成 Release 的历史任务与进度迁移至只读归档目录，并经 `IF-074` 裁剪锁文件正文快照（ADR-047）。

```go
// IF-075
type ArchiveOptions struct {
	Release  int
	OnlyDone bool
	DryRun   bool
}

type ArchiveResult struct {
	Release             int
	Tasks               []string
	ProgressCount       int
	TaskArchiveFile     string
	ProgressArchiveFile string
}

// Archive 筛选目标 Release 范围内已 Done 且覆盖需求版本不大于 Release 的任务及其进度条目，迁入 docs/tasks/archive/release-<R>.md 与 docs/progress/archive/release-<R>.md，并升级写出 version: 3 锁文件与裁剪后的正文快照（IF-074）。
// 前置条件：opt.Release > 0；若范围内存在未完成任务且 !opt.OnlyDone，返回错误列出未完成任务编号且不改写磁盘。
// 后置条件：无匹配已完成任务时返回空 Tasks 且不改写任何文件；DryRun 为真时不写磁盘。
func Archive(root string, opt ArchiveOptions) (ArchiveResult, error)
```

### IF-076 ShardPRD
- Module: MOD-02
- Covers: FR-075

用于 harness shard prd [--by release|group] [--dry-run] [--force] 将单体 `docs/PRD.md` 的功能需求按原文安全拆分为 `docs/prd/*.md` 一级分片，保持已批准 `FR-n` 规范化哈希不变（ADR-047）。

```go
// IF-076
type ShardOptions struct {
	By     string // release（默认）或 group
	DryRun bool
	Force  bool
}

type ShardPlan struct {
	Files map[string][]string // 分片相对路径 -> 按序迁移的 FR 编号
}

// ShardPRD 按维度拆分 docs/PRD.md 中的 FR 条目至 docs/prd/<分片名>.md，并在 docs/PRD.md 写入分片索引表。
// 前置条件：By 必须为 ""、"release" 或 "group"；若目标分片文件已存在且 !opt.Force，返回错误不覆盖。
// 后置条件：每个被迁移的 ### FR-nnn 原文段落规范化哈希不变；DryRun 为真时不写磁盘。
func ShardPRD(root string, opt ShardOptions) (ShardPlan, error)
```

### IF-077 Context
- Module: MOD-02
- Covers: FR-075

用于 harness index [--format md|json] 与 harness context <实体编号> [--format md|json] 按追溯图向代理提供轻量实体摘要与最小依赖锥正文（ADR-047）。

```go
// IF-077
// Index 输出全项目全部活跃实体的紧凑摘要表（编号、类型、标题、状态、版本、覆盖与依赖边），支持 md 与 json。
// 前置条件：format 必须为 "md" 或 "json"。
// 后置条件：严格只读，相同快照产生逐字节一致的输出（NFR-001）。
func Index(root, format string) ([]byte, error)

// Context 按追溯图提取目标实体的最小上下游依赖锥正文及正文中命中的术语定义，过滤无关历史条目，支持 md 与 json。
// 前置条件：format 必须为 "md" 或 "json"；id 必须存在于当前活跃项目实体中，否则返回错误。
// 后置条件：严格只读，输出仅含目标实体、直接关联上下游实体与命中术语。
func Context(root, id, format string) ([]byte, error)
```

### IF-079 Doctor
- Module: MOD-02
- Covers: FR-077

用于只读诊断新工程的 Git 仓库与本地钩子、`harness.json` 配置与子工程目录、目标语言工具链可执行性、代理钩子一致性及启动/冒烟配置状态（ADR-048）。

```go
// IF-079
type DoctorItem struct {
	Name   string `json:"name"`
	Status string `json:"status"` // pass / warn / fail
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

type DoctorReport struct {
	Items  []DoctorItem `json:"items"`
	Passed int          `json:"passed"`
	Warned int          `json:"warned"`
	Failed int          `json:"failed"`
}

// Doctor 对项目目录执行只读环境与配置诊断，逐项返回 pass/warn/fail 状态与修复命令。
// 前置条件：root 为待检查目录路径（允许为空目录或未初始化 harness.json 的目录）。
// 后置条件：严格只读不写任何文件；Items 顺序确定，Passed/Warned/Failed 之和等于 len(Items)。
func Doctor(root string) (DoctorReport, error)
```

调用下游接口：经 `IF-009`/`IF-010`/`IF-062`（`MOD-09`）加载快照与合并后的语言工具设置，经 `IF-021`（`MOD-13`）比对已启用代理钩子配置一致性，经标准库 `os.Stat` 与 `exec.LookPath` 检测 Git 钩子与工具链可执行性。

### IF-082 MigrateBaseline
- Module: MOD-02
- Covers: FR-079

用于老工程渐进式迁移的只读存量盘点、白名单噪音规则违规基线冻结与单向收缩（ADR-049）。

```go
// IF-082
type RuleCount struct {
	Rule      string `json:"rule"`
	Count     int    `json:"count"`
	Freezable bool   `json:"freezable"`
}

type MigrateScanReport struct {
	Languages       []string    `json:"languages"`
	SourceCount     int         `json:"sourceCount"`
	TotalViolations int         `json:"totalViolations"`
	FreezableCount  int         `json:"freezableCount"`
	RedlineCount    int         `json:"redlineCount"`
	Rules           []RuleCount `json:"rules"`
}

type BaselineResult struct {
	File    string `json:"file"`
	Before  int    `json:"before"`
	After   int    `json:"after"`
	Removed int    `json:"removed"`
}

// MigrateScan 对目标仓库执行只读存量盘点，输出语言分布、源文件数及按规则区分可冻结噪音与不可冻结红线的违规统计。
// 前置条件：root 为合法目录路径。
// 后置条件：严格只读不修改任何文件，相同输入输出确定（NFR-001）。
func MigrateScan(root string) (MigrateScanReport, error)

// BaselineFreeze 仅将 10 条允许冻结噪音规则的当前违规指纹确定性写入 .harness/baseline.json（IF-081），绝不写入核心红线规则。
func BaselineFreeze(root string) (BaselineResult, error)

// BaselineShrink 对照当前全量检查结果从 .harness/baseline.json 单向移除已消除条目，绝不新增条目。
func BaselineShrink(root string) (BaselineResult, error)
```

调用下游接口：经 `IF-009`（`MOD-09`）加载快照，经 `IF-014`/`IF-036`/`IF-012`（`MOD-05`/`MOD-17`/`MOD-04`）运行未经过滤的原始规则结果，经 `IF-081`（`MOD-06`）计算白名单、指纹并确定性读写违规基线。

### IF-083 SpecBundle
- Module: MOD-02
- Covers: FR-080

用于产品模式工作区导出离线规格包及代码仓校验完整性后增量同步上游需求与产品层批准出处（ADR-049）。

```go
// IF-083
type SpecUnit struct {
	Hash     string            `json:"hash"`
	Text     string            `json:"text,omitempty"`
	By       string            `json:"by"`
	At       time.Time         `json:"at"`
	Upstream map[string]string `json:"upstream,omitempty"`
}

type SpecManifest struct {
	Version int                 `json:"version"`
	Source  string              `json:"source"`
	Files   map[string]string   `json:"files"` // 仓库相对路径 -> "sha256:<hex>"
	Units   map[string]SpecUnit `json:"units"` // 已批准的产品层单位
}

type SpecSyncResult struct {
	Source        string   `json:"source"`
	DryRun        bool     `json:"dryRun"`
	ChangedFiles  []string `json:"changedFiles"`
	SyncedUnits   []string `json:"syncedUnits"`
	AffectedUnits []string `json:"affectedUnits"`
}

// ExportSpec 校验产品层规则通过且无 Open 待澄清项后，将 PRD/UI 产物与确定性清单 spec-manifest.json 写出至 outDir。
// 前置条件：root 为有效项目目录，outDir 非空；存在产品层规则违规或 Open OQ-n 时返回错误且不写出不完整清单。
// 后置条件：相同输入重复执行产生完全一致的 spec-manifest.json 文件与单位哈希集合（NFR-001）。
func ExportSpec(root, outDir string) (SpecManifest, error)

// SyncSpec 校验规格包清单与全部文件 SHA-256 完整性后，将规格文件同步至本地并合并产品层批准单位（附带 source 出处），保留本地工程层批准，报告受上游变更波及的下游单位。
// 前置条件：bundleDir 包含有效 spec-manifest.json 且全部导出文件哈希匹配；否则返回错误且不修改本地文件与锁文件。
// 后置条件：dryRun 为真时不修改任何磁盘文件。
func SyncSpec(root, bundleDir string, dryRun bool) (SpecSyncResult, error)
```

调用下游接口：经 `IF-009`（`MOD-09`）加载快照，经 `IF-012`/`IF-014` 校验产品层规则，经 `IF-029`（`MOD-15`）识别产品层批准单位与同步后受波及的下游单位，经 `IF-006`/`IF-074`（`MOD-06`）读写锁文件与压缩正文快照。

### IF-084 Federation
- Module: MOD-02
- Covers: FR-081

用于多仓库契约包导出、消费方离线契约锁定及跨仓工作区只读追溯与兼容性审计（ADR-049）。

```go
// IF-084
type ContractInterface struct {
	ID        string `json:"id"`
	Module    string `json:"module"`
	Signature string `json:"signature"`
	Owner     string `json:"owner,omitempty"`
}

type ContractEvent struct {
	ID          string   `json:"id"`
	Publisher   []string `json:"publisher"`
	Subscribers []string `json:"subscribers"`
	Signature   string   `json:"signature"`
}

type ContractBundle struct {
	Version    int                 `json:"version"`
	Repo       string              `json:"repo"`
	Commit     string              `json:"commit"`
	Interfaces []ContractInterface `json:"interfaces"`
	Events     []ContractEvent     `json:"events"`
}

type ContractDiff struct {
	Alias    string `json:"alias"`
	ID       string `json:"id"`
	Kind     string `json:"kind"` // removed / modified
	Breaking bool   `json:"breaking"`
	Before   string `json:"before,omitempty"`
	After    string `json:"after,omitempty"`
}

type ContractSyncResult struct {
	Aliases  []string       `json:"aliases"`
	Breaking []ContractDiff `json:"breaking,omitempty"`
}

type WorkspaceIssue struct {
	Consumer string `json:"consumer"`
	Provider string `json:"provider"`
	ID       string `json:"id"`
	Message  string `json:"message"`
}

type WorkspaceCheckReport struct {
	Repos  []string         `json:"repos"`
	Issues []WorkspaceIssue `json:"issues,omitempty"`
}

// ExportContracts 确定性导出当前仓库全部 Active 接口与领域事件快照至 outFile（空时默认 harness-contracts.json）。
// 后置条件：相同输入两次运行逐字节一致（NFR-001）；非 Git 仓库 Commit 记为 "none"，无事件时 Events 为空数组。
func ExportContracts(root, outFile string) (ContractBundle, error)

// SyncContracts 校验 harness.json 声明的全部 upstreamContracts 契约包并锁入本地 harness.lock 的 contracts 段，输出相对已锁版本的破坏性变更清单。
func SyncContracts(root string) (ContractSyncResult, error)

// WorkspaceTrace 读取顶层 harness.work.json 汇总各成员仓需求到 <repo>:<MOD-n> 的跨仓覆盖矩阵，支持 md 与 json。
func WorkspaceTrace(root, format string) ([]byte, error)

// WorkspaceCheck 读取顶层 harness.work.json 校验全部消费方成员仓已锁定契约与提供方当前 Active 快照的一致性。
func WorkspaceCheck(root string) (WorkspaceCheckReport, error)
```

调用下游接口：经 `IF-009`（`MOD-09`）加载各仓库快照、接口/事件快照与 HEAD 哈希，经 `IF-006`/`IF-074`（`MOD-06`）读写本地锁文件的 `contracts` 段。

### IF-086 GuidedApprove
- Module: MOD-02
- Covers: FR-082, FR-083, FR-098, FR-101

用于无参 `harness preflight` 全局试算预检、无参 `harness approve` 全量拓扑引导批准（含终端与回环网页共享的有状态批次会话控制器），以及只读等待唤醒命令 harness wait-approve（ADR-050）。

```go
// IF-086
type GuidedBatchSummary struct {
	ID         string          `json:"id"`
	Layer      string          `json:"layer"`
	File       string          `json:"file"`
	Title      string          `json:"title"`
	Digest     string          `json:"digest"`
	DependsOn  []string        `json:"dependsOn,omitempty"`
	Status     string          `json:"status"` // pending / approved / skipped
	SkipReason string          `json:"skipReason,omitempty"`
	Units      []PreflightUnit `json:"units"`
	Diffs      map[string][]string `json:"diffs,omitempty"`
	Hints      []string        `json:"hints,omitempty"`
}

type GuidedPreflightReport struct {
	ByUnit     bool                 `json:"byUnit"`
	Nothing    bool                 `json:"nothing"`
	Disclaimer string               `json:"disclaimer"`
	Cycle      []string             `json:"cycle,omitempty"`
	Summary    PreflightSummary     `json:"summary"`
	Batches    []GuidedBatchSummary `json:"batches"`
	Violations []engine.Violation   `json:"violations,omitempty"`
	Hints      []string             `json:"hints,omitempty"`
}

type ApproveSessionSummary struct {
	ApprovedUnits int              `json:"approvedUnits"`
	SkippedUnits  int              `json:"skippedUnits"`
	Remaining     int              `json:"remaining"`
	Ready         []string         `json:"ready"`
	InProgress    []string         `json:"inProgress"`
	NextSkill     string           `json:"nextSkill"`
	HookCmd       string           `json:"-"` // harness.json 中可选的 onApproveComplete 命令
}

type WaitApproveReport struct {
	Completed  bool     `json:"completed"`
	Remaining  int      `json:"remaining"`
	Ready      []string `json:"ready"`
	InProgress []string `json:"inProgress"`
	NextSkill  string   `json:"nextSkill"`
	PendingIDs []string `json:"pendingIds,omitempty"`
}

// GuidedSession 封装全量拓扑引导批准的有状态批次控制器，供终端引导与 MOD-24 回环审批会话共同复用。
type GuidedSession struct { /* 内部维护 root、identity、批次状态与依赖跳过传播 */ }

// PreflightAll 扫描全项目全部待批与失效单位，经 IF-085 生成全局拓扑批次，并将全部队列写入临时快照试算批准前规则，
// 消除前置未批上游引发的假性 approve.01 报错，一次性暴露全部真实阻断违规与成环引用。
// 前置条件：root 为合法仓库目录。
// 后置条件：严格只读，不接收 Terminal，不等待 .harness/snap/，永不修改 harness.lock。
func PreflightAll(root string, byUnit bool) (GuidedPreflightReport, error)

// NewGuidedSession 运行全量预检并在 0 违规且无环时构造有状态引导会话；存在阻断违规或引用环时返回 *ViolationsError，
// 无待批项时返回 ErrNothingPending。
func NewGuidedSession(root string, byUnit bool, identity string) (*GuidedSession, error)

// ApproveGuided 在交互式终端按拓扑批次依次提示 y/s/q 确认并逐批持久化 harness.lock，跳过上游时自动级联跳过下游依赖批次。
func ApproveGuided(root string, byUnit bool, t Terminal) (ApproveSessionSummary, error)

// WaitApprove 严格只读地等待项目全部待批准与失效单位清零：启动时已清零则立即返回；超时返回错误并附剩余待批摘要。
func WaitApprove(ctx context.Context, root string, timeout time.Duration) (WaitApproveReport, error)
```

每次成功提交以同一互斥区内队列的前后差异计算新增数与剩余数。仅完成非空到空转换的会话取得 HookCmd。会话累加已持久化的实际新增数，跳过、失败和重复确认不增加计数。终端与回环页共享该结果，CLI 在互斥外记录一次会话事件并按 HookCmd 调用钩子。等待与预检经 IF-099 有界读取，事件只触发复查。

调用下游接口：经 `IF-009`（`MOD-09`）加载快照，经 `IF-085`/`IF-072`/`IF-028`（`MOD-15`）规划全局拓扑批次、计算校验码与汇总下一步建议 skill，经 `IF-014`/`IF-036`/`IF-012` 运行全局试算预检，由 IF-098 在写入互斥内复核 IF-018 并逐批发布。

### IF-092 Upgrade
- Module: MOD-02
- Covers: FR-089, FR-090, FR-091, FR-112, FR-118

FLOW-49 中 `PlanUpgrade`（只读预演）和 `Upgrade`（正式升级）基于同一次 `IF-091` 托管规划在非 `HooksOnly`、非 `product` 且启用至少两门语言时计算可选 `guidance` 字段，逐项返回 `docs/lang/<语言>.md` 相对路径、缺失或语义矛盾的主题以及可查阅的新版受管技能路径（优先选取通过语义自检的新版/三方合并 `implement` 或 `test` 技能，存在冲突未覆盖时回退指向 `.harness-new` 旁路参考路径）。语义校验除检查必要主题外，还须识别 `HARNESS_SHARD_ID` 与 `HARNESS_SHARD_ROOT` 用途互换、分片产出与 `check collect` / `check smoke` / `check` 步骤顺序倒置、正文描述与代码块命令示例矛盾，并接受同义表述改写（AC-118-1，ADR-061）。不能把项目语言文档纳入托管覆盖，也不能将合并后仍缺失契约语义的冲突技能宣称为最新。单语言与产品模式不产生多语言分片指引提示。只读预演、备份回滚和既有批准不变量保护不变。

用于项目内离线平滑升级的只读预演、事务化托管资产与三方合并落盘、串行幂等状态迁移（`harness.lock` v1/v2 → v3 与 `.harness/.gitignore` 同步）、审批不变量守卫、备份快照回滚，以及升级通过后自动生成符合 `commit-msg` 规范的独立升级提交（ADR-054、ADR-055、ADR-056）。

```go
// IF-092
type UpgradeOptions struct {
	DryRun           bool
	Diff             bool
	ForceManaged     bool
	AllowDirty       bool
	HooksOnly        bool
	Commit           bool   // 升级后检全部通过时自动暂存入库升级文件并生成带 Upgrade 尾注的独立提交（AC-091-1）
	Binary           string // harness 命令名，空时默认 "harness"
	Version          string // 当前二进制版本（IF-037）
	CIVersion        string // 可选覆盖 CI 固定版本
	ConflictStrategy string // "" / "merge"（默认离线三方合并）或 "sidecar"（回退旁路模式，AC-090-2）
}

type MigrationItem struct {
	ID     string `json:"id"`
	Target string `json:"target"`
	Action string `json:"action"` // needed / applied / noop
	Detail string `json:"detail"`
}

type GuidanceItem struct {
	Path  string `json:"path"`
	Topic string `json:"topic"`
	Skill string `json:"skill"`
}

type UpgradeResult struct {
	Bootstrap   bool                     `json:"bootstrap"`
	DryRun      bool                     `json:"dryRun"`
	Applied     bool                     `json:"applied"`
	RolledBack  bool                     `json:"rolledBack,omitempty"`
	BackupDir   string                   `json:"backupDir,omitempty"`
	CommitHash  string                   `json:"commitHash,omitempty"` // Commit 为真且创建提交成功时返回新提交哈希（AC-091-1/N2）
	FromVersion string                   `json:"fromVersion,omitempty"`
	ToVersion   string                   `json:"toVersion"`
	Actions     []scaffold.ManagedAction `json:"actions"`
	Migrations  []MigrationItem          `json:"migrations"`
	Conflicts   []string                 `json:"conflicts,omitempty"`
	Guidance    []GuidanceItem           `json:"guidance,omitempty"` // 路径、主题及新版技能位置，见 FLOW-49
	StaleDelta  []string                 `json:"staleDelta,omitempty"`
}

// PlanUpgrade 严格只读规划升级内容：先经 IF-090 拦截旧二进制版本漂移，再经 IF-091 规划托管资产动作（含代理 hook 键控合并与离线三方合并），
// 并探测待执行的幂等状态迁移（lock v1/v2→v3 与 .harness/.gitignore 补齐），永不写入磁盘。
func PlanUpgrade(root string, opt UpgradeOptions) (UpgradeResult, error)

// Upgrade 执行项目平滑升级事务：
// 1) 经 IF-090 校验版本兼容（B < P 立即 Fail-Closed）；
// 2) 非 DryRun 且非 HooksOnly 时要求 Git 工作区干净（Commit 为真时始终要求工作区干净，绝不夹带无关未提交改动，AC-091-1/E1）；
// 3) 若 DryRun 为真则仅返回 PlanUpgrade 结果；
// 4) 落盘前在内存完成 JSON/YAML 语法预检并经 IF-028 记录升级前已批/失效单位基线；
// 5) 存在未自动消解的托管文件冲突（含三方合并行级重叠冲突或 sidecar 回退）且未传 ForceManaged 时，绝不覆盖冲突原文件，写出旁路参考文件（.harness-new）并附冲突行提示返回冲突错误；
// 6) 若仓库无任何实质升级变更（noop）直接返回，Commit 为真时绝不创建空提交（AC-091-1/B1）；
// 7) 将全部受影响旧文件备份至 .harness/backups/<timestamp>/ 并附带回滚回执，随后原子写入新内容（含 ActionCreate/ActionUpdate/ActionMerge）、执行状态迁移并写出新 .harness/manifest.json；
// 8) 落盘后重载快照校验审批不变量（零新增 Stale 单位），任一写步骤或后检失败立即从快照全量自动回滚且不创建提交；
// 9) 当 Commit 为真且升级后检通过时，仅暂存本次升级涉及的入库文件（不含 .git/hooks/ 与 .harness/backups/），按真实 git 钩子创建带 "Upgrade: <to>" 尾注的独立提交（AC-091-1/N2）；若提交钩子拒绝则自动全量回滚保持原有提交历史不变（AC-091-1/E1）。
func Upgrade(root string, opt UpgradeOptions) (UpgradeResult, error)

// RollbackUpgrade 从 .harness/backups/ 中指定时间戳（空时取最新快照）的回滚回执全量恢复升级前状态，
// 还原被修改或删除的旧文件并清理该次升级新建的文件。
func RollbackUpgrade(root, timestamp string) (string, error)
```

调用下游接口：经 `IF-009`/`IF-090`（`MOD-09`）加载快照、执行版本漂移守卫与生成 `B > P` 温和提示，经 `IF-091`（`MOD-13`）规划托管资产动作、代理 hook 键控合并与离线三方合并差异，经 `IF-028`（`MOD-15`）执行升级前后审批不变量校验，经 `IF-006`/`IF-074`/`IF-088`（`MOD-06`）执行锁文件 v3 幂等迁移与升级清单确定性落盘；同时在 `app.Check`、`app.Lock`、`app.Approve`、`app.Preflight`、`app.PreflightAll`、`app.NewGuidedSession` 入口统一调用 `IF-090` 守卫旧二进制版本漂移，并在 `IF-079 Doctor` 中复用 `MOD-13` 代理 hook 切片语义校验（`VerifyHookFile`）与 `IF-090 UpgradeHint` 输出 `harness.version` 温和提示（`B == P` 时零冗余输出）。
