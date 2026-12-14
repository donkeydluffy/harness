# MOD-19 metrics 详细设计

- Status: Proposed

## 职责

- **职责范围（In-Scope）**：事件日志 `.harness/events.jsonl` 的追加与读取（`IF-044`）；规则统计与模块健康报告（`IF-045`）；基于 Git 滑动窗口与任务历史的模块演进事实与变更共现观测（`IF-071`，FR-028、FR-032、FR-073，ADR-024、ADR-045）。所有报告严格只列客观事实，不输出黑盒综合分。
- **非职责边界（Out-of-Scope）**：不直接执行底层 `git` 命令（委托 `MOD-07` `IF-070`）；不负责 CLI 参数解析与命令行表格/JSON 序列化（归 `MOD-01`）；不负责 HTML 渲染（归 `MOD-24`）；不决定检查退出码（归 `MOD-04`/`MOD-05`）。

## 接口

### IF-044 Events
- Module: MOD-19
- Covers: FR-028

```go
// IF-044
const EventsFile = ".harness/events.jsonl"

type Event struct {
	At      time.Time
	Trigger string   // gate:<事件> / check / pre-commit
	Blocked bool     // 有不是告警的违规，或门禁拒绝
	Rules   []string // 报告违规的规则编号（不含告警）
	Files   []string // 违规所在文件，供按模块统计
	Millis  int64
	Tasks   []string // 当时 InProgress 的任务
}

// Append 把事件追加为一行 JSON；文件超过 10 MB 时先轮转为 events.1.jsonl（只保留一份旧文件）。
// Tasks 为空时读取 docs/tasks.md 填入 InProgress 的任务。调用方忽略返回的错误，只输出警告（AC-028-2/E1）。
func Append(root string, e Event) error

// Read 按时间顺序返回 since 之后的事件，含轮转的旧文件；文件不存在时返回空列表。
func Read(root string, since time.Time) ([]Event, error)
```

### IF-045 Stats
- Module: MOD-19
- Covers: FR-028, FR-032

```go
// IF-045
type RuleStat struct {
	Rule   string
	Blocks int
}
type Stats struct {
	Rules     []RuleStat // 全部已注册的内置规则与项目自定义规则，按编号排序
	FirstPass *float64   // 任务首次提交前检查通过率（0-100）；没有数据时为 nil
	Silent    []string   // days 天内从未触发的规则
}
// Summarize 读取事件日志，统计 days 天内各规则的拦截次数、首次通过率与从未触发的规则（AC-028-3）。
func Summarize(root string, days int, now time.Time) (Stats, error)

type ModuleHealth struct {
	Module           string
	Coverage         *float64 // 行覆盖率；没有 unit 报告时为 nil
	Threshold        float64
	DepViolations    int // deps.* 的违规
	IneffectiveTests int // test.04、test.05 的违规
	OpenDebts        int
	FailingCases     int // 模块覆盖的需求下没有通过的集成测试的验收用例
	Blocks           int // 近 30 天事件日志中文件属于该模块的拦截
}
// Modules 按模块编号返回健康报告（AC-032-1）。
func Modules(root string, now time.Time) ([]ModuleHealth, error)
```

### IF-071 Evolution
- Module: MOD-19
- Covers: FR-073

计算滑动窗口内的模块演进事实与模块间变更共现对，供 `harness stats --evolution`（`MOD-01`）、演进诊断规则 `evo.01`/`evo.02`（`MOD-05`）与架构评审页演进叠加层（`MOD-24`）统一复用（ADR-045）。

```go
// IF-071
type EvolutionOptions struct {
	Commits int       // 滑动窗口提交数；<= 0 时取配置 evolution.windowCommits（默认 200）
	By      string    // 聚合维度："task"（默认，按 Task: T-n 聚合，无尾注回退单提交）或 "commit"
	Now     time.Time // 用于计算近 30 天拦截次数 blocks30d；零值取当前时间
}

type ModuleEvolution struct {
	Module       string   `json:"module"`
	Commits      int      `json:"commits"`      // 窗口内有效逻辑变更次数（按 By 聚合）
	Tasks        int      `json:"tasks"`        // 窗口内触达的不同 Task 数
	LinesChanged int      `json:"linesChanged"` // 窗口内增删总行数
	NonTestFiles int      `json:"nonTestFiles"` // 非测试源文件数
	LOC          int      `json:"loc"`          // 非测试代码行数
	Interfaces   int      `json:"interfaces"`   // 对外 Active 接口数
	FanIn        int      `json:"fanIn"`        // 静态入度
	FanOut       int      `json:"fanOut"`       // 静态出度
	Instability  float64  `json:"instability"`  // 不稳定度 I = FanOut / (FanIn + FanOut)
	Owners       []string `json:"owners"`       // 模块 Owner 列表
	Authors      int      `json:"authors"`      // 窗口内不同提交作者数
	Blocks30d    int      `json:"blocks30d"`    // 近 30 天事件日志拦截次数
}

type CoChangePair struct {
	ModuleA    string  `json:"moduleA"`
	ModuleB    string  `json:"moduleB"`
	CoChanges  int     `json:"coChanges"`  // 共现次数 C_AB
	Coupling   float64 `json:"coupling"`   // 耦合度 C_AB / min(C_A, C_B)
	Implicit   bool    `json:"implicit"`   // 两模块间不存在静态 Depends 边时为 true
	CrossOwner bool    `json:"crossOwner"` // 两模块 Owner 集合不同（含一方有 Owner 另一方不同）时为 true
}

type EvolutionReport struct {
	WindowCommits      int               `json:"windowCommits"`
	By                 string            `json:"by"`
	Samples            int               `json:"samples"`            // 过滤后的有效逻辑变更样本数
	InsufficientReason string            `json:"insufficientReason,omitempty"` // 非 git、无提交或样本不足 minSamples 时的明确说明
	Modules            []ModuleEvolution `json:"modules"`
	Couplings          []CoChangePair    `json:"couplings"`
}

// AnalyzeEvolution 基于已加载快照计算模块演进事实与变更共现对（不重复加载快照，供 evo.01/evo.02 与 preview 复用）。
// 前置条件：s 非 nil，opt.By 为空、"task" 或 "commit"（否则返回参数错误）。
// 后置条件：非 git 仓库、无提交或有效样本低于 evolution.minSamples 时返回 nil error 与非空 InsufficientReason 及空列表；
// 相同快照、历史与事件日志输入下结果确定性排序，不修改任何文件。
func AnalyzeEvolution(s *workspace.Snapshot, opt EvolutionOptions) (EvolutionReport, error)

// Evolution 加载快照（含源码）并调用 AnalyzeEvolution，供 CLI harness stats --evolution 使用。
func Evolution(root string, opt EvolutionOptions) (EvolutionReport, error)
```

## 内部设计

- 首次通过率：按任务取 Trigger 为 pre-commit 且 Tasks 含该任务的第一条事件，Blocked 为 false 记为首次通过。
- 规则统计与模块报告经 IF-009 加载快照、经 IF-012 运行规则；内置规则的注册由调用方（cli 经 app）完成，本模块不依赖 MOD-05，避免依赖比自己更不稳定的模块（deps.05）。
- 演进耦合计算（IF-071）：
  - 调用下游接口：经 `IF-009`（`MOD-09`）获取模块路径、依赖、任务表、源码列表与 `evolution` 阈值；经 `IF-070`（`MOD-07`）单次批量读取最近 `WindowCommits` 条提交；经 `IF-003`/`lang.NotTest`（`MOD-14`）区分非测试源文件统计文件数与行数；经本模块 `IF-044 Read` 统计各模块近 30 天拦截次数 `Blocks30d`。
  - 过滤规则：自动排除 `Task: T-n` 对应任务声明 `Kind: mechanical` 的提交，以及单次触达活跃模块数超过 `evolution.maxModulesPerCommit`（默认 5）的大范围提交；过滤后按 `By` 维度聚合（`"task"` 时将同一 `Task: T-n` 的多次提交合并为一次逻辑变更，无 `Task:` 尾注时保留为单提交；`"commit"` 时逐提交计）。
  - 共现对筛选：仅输出 `CoChanges >= evolution.minCoChanges`（默认 5）且 `Coupling >= evolution.couplingThreshold`（默认 0.50）的有序模块对 `(ModuleA < ModuleB)`，按 `Coupling` 降序、`CoChanges` 降序、模块编号升序确定性排序。
- 事件文件与违规文件按模块 Paths 归属；不属于任何模块的文件不计入模块报告与演进报告。
- Markdown 与 JSON 的输出由 cli 负责，两者取自同一份结构体（AC-032-2、AC-073-1）。
