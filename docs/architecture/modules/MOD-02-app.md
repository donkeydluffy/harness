# MOD-02 app 详细设计

- Status: Approved

## 接口

### IF-022 Check
- Module: MOD-02
- Covers: FR-007, FR-017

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
- Covers: FR-004, FR-047, FR-048

```go
// IF-023
// ViolationsError 表示命令因检查未通过而没有执行（Lock、Approve 返回），cli 据此输出违规并以退出码 1 结束。
type ViolationsError struct{ Report engine.Report }

// Lock 在产物文档规则（不需要源码、测试报告、git 的规则）通过后重算哈希写入锁文件；保留批准记录。
// 依赖白名单的规则 pkg.* 不参与：审计结果由 audit deps 写入锁文件，不阻止锁定需求与设计（AC-004-3）。
// 写出的锁文件总是第 2 版：第 1 版的按文件批准经 IF-029 Migrate 迁移，读到的 phase 字段丢弃（AC-048-1）。
func Lock(root string) error
```

### IF-024 Approve
- Module: MOD-02
- Covers: FR-037, FR-047, FR-046, FR-056

```go
// IF-024
type Terminal interface{ IsInteractive() bool; Confirm(prompt string) bool; Notify(msg string); Identity() string }
var ErrNotInteractive, ErrDeclined, ErrNothingPending error // 不在交互式终端中；批准人在确认提示处拒绝；范围内没有待批准单位
// Approve 列出 target（产物路径、prd 或单位编号）范围内待批准的单位与差异（IF-029），
// 运行批准前检查（MOD-15 内部设计、AC-046-7），人确认后把批准记录写入锁文件；没有待批准单位时返回 ErrNothingPending，cli 提示后以 0 退出（AC-047-2/B1）。
// 锁文件仍有第 1 版的按文件批准时返回错误，提示先运行 harness lock；检查未通过时返回 *ViolationsError。
// 代理命令正在执行（IF-018 Running）时先用 Notify 提示并等待其结束，再加载快照；快照早于 10 分钟前时改为 Confirm 询问是否继续。
// 写入锁文件前再查一次，有命令开始执行则等待后重新列出待批准单位并再次确认（AC-056-1）。
func Approve(root, target string, t Terminal) error
```

### IF-025 Gate
- Module: MOD-02
- Covers: FR-012, FR-024, FR-025

```go
// IF-025
// Gate 加载快照并调用门禁判定；cli 负责用 adapter 解码代理输入、编码判定结果。
// 快照无法加载时改调 gate.Unloaded（IF-059）。
func Gate(root string, req gate.Request) gate.Decision
```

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
- Covers: FR-014, FR-021, FR-023, FR-027, FR-061

```go
// IF-038
// MissingTool 是工具未安装时 Run 返回的错误，cli 据此给出安装提示（AC-014-2）。
type MissingTool = toolrun.MissingTool
var ToolKinds = []string{"lint", "unit", "smoke", "mutation", "perf"}
// Run 运行外部工具并写报告（kind 取 ToolKinds，调用 IF-030 ~ IF-032、IF-043、IF-048），
// 然后重新加载快照、运行同名区域的规则（lint.*、unit.*、smoke.*、mutation.*、perf.*）并返回结果。
// lang 非空时只对该语言运行（只对 lint、unit 有效，其他 kind 给出 lang 时返回错误），规则按 IF-063 只检查该语言（AC-061-3）。
func Run(root, kind, lang string) (engine.Report, error)
```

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
