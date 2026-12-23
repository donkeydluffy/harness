# MOD-15 approval 详细设计

- Status: Approved

## 职责

按批准单位（TERM-027）计算内容哈希、批准链与批准状态，生成批准记录（ADR-009）。批准单位来自 PRD、架构、ADR、任务列表与依赖白名单；依赖白名单只有正文单位，归设计层（ADR-025）。只读快照，不写文件；写锁文件由 app 完成。

## 接口

### IF-027 Units
- Module: MOD-15
- Covers: FR-047, FR-072

```go
// IF-027
type UnitKind string // requirement / term / question / design / adr / task / body

type Unit struct {
	ID       string   // 如 FR-002、MOD-02、ADR-009、T-040、docs/PRD.md#正文
	Kind     UnitKind
	File     string
	Line     int
	Hash     string   // 规范化内容哈希（IF-005），不含 Status 字段；PRD 正文不含变更日志
	Text     string   // 规范化内容，批准时记入锁文件，用于显示下次批准的差异
	Upstream []string // 批准链上游的单位编号：设计元素取 Covers、Relates，任务取 Covers、Design、Flow；AC 归到所属需求
}

// Units 返回快照中的全部批准单位，按文件、行号排序。
func Units(s *workspace.Snapshot) []Unit
```

### IF-028 Evaluate
- Module: MOD-15
- Covers: FR-047, FR-048

```go
// IF-028
type State string // approved / unapproved / stale

type Status struct {
	Unit  Unit
	State State
	Cause []string // stale 时引起失效的单位编号：内容变化时含自身，上游变化或失效时为上游编号
}

// Evaluate 返回每个单位的批准状态。批准记录存在且自身哈希、记录的上游哈希都与当前一致，
// 且每个上游本身为 approved 时为 approved；没有记录为 unapproved；其余为 stale。
func Evaluate(s *workspace.Snapshot) map[string]Status

// Chain 返回单位及其全部上游（递归）的状态，按编号排序；任务开工与源码写入时使用（AC-047-4）。
func Chain(s *workspace.Snapshot, id string) []Status

// Summary 是会话开始注入的批准状态摘要（AC-048-3）。
type Summary struct {
	Unapproved, Stale int
	Ready, InProgress []string // 可开工的任务、进行中的任务
	OpenQuestions     []string
	Skill             string   // clarify / architect / plan / implement
}
func Summarize(s *workspace.Snapshot) Summary
```

### IF-029 Pending
- Module: MOD-15
- Covers: FR-047, FR-101

```go
// IF-029
type Pending struct {
	Unit   Unit
	Before string // 上次批准时的内容；新增单位为空
}

// PendingIn 返回 target 范围内新增、修改、批准失效的单位。target 为产物路径、"prd" 或单位编号；
// 无法识别时返回错误。
func PendingIn(s *workspace.Snapshot, target string) ([]Pending, error)

// Record 为确认批准的单位生成批准记录，记录各上游单位当前的哈希；不写文件。
func Record(s *workspace.Snapshot, units []Unit, by string, at time.Time) map[string]lock.UnitApproval

// Migrate 把 Release 1 的按文件批准换算为按单位批准（AC-047-6）：仍有效的文件批准换算为文件内全部单位，
// 已失效的文件中的单位不记录；返回写入审计记录的说明。
func Migrate(s *workspace.Snapshot) (map[string]lock.UnitApproval, json.RawMessage)
```

在 IF-099 同版视图上计算 Pending、Before、上游集合与 IF-072。旧版正文缺失可带提示展示，版本不一致则整批重读。禁止用新正文填旧队列。

### IF-072 BatchDigest
- Module: MOD-15
- Covers: FR-074

计算待批准批次的确定性 8 位十六进制防漂移校验码，供 `MOD-02`（`IF-073 Preflight` 与 `IF-024 Approve` 终端确认提示）和 `MOD-24`（`IF-068 Build` 评审页底栏）共享单一真源（ADR-046）。

```go
// IF-072
// BatchDigest 对 pending 按单位编号字典序排序，拼接每个单位的 (ID, Hash, 排序后的上游哈希集合)
// 取 SHA-256 摘要的前 8 位小写十六进制；pending 为空时返回空字符串。
// 后置条件：纯函数，相同待批集合与快照产生逐字节一致结果（NFR-001）；不读写磁盘。
func BatchDigest(s *workspace.Snapshot, pending []Pending) string
```

### IF-085 PlanPending
- Module: MOD-15
- Covers: FR-082

扫描全项目全部未批准与批准失效单位（忽略历史 `Done` 任务的级联失效），经全局 Kahn 拓扑排序与成环检测生成有序引导批准批次计划，供 `MOD-02`（`IF-086`）执行全局试算预检与按序批准（ADR-050）。

```go
// IF-085
type PlanBatch struct {
	ID        string    // 批次编号，如 B1、B2
	Layer     string    // requirement / design / task
	File      string    // 所属产物文件（按文件聚类时）
	Title     string    // 批次可读标题
	Units     []Pending // 已按需回填旧正文的待批单位
	Digest    string    // 本批次 8 位防漂移校验码（IF-072）
	DependsOn []string  // 本计划内直接依赖的前置批次 ID 列表
}

type ApprovalPlan struct {
	Batches  []PlanBatch // 严格先上游后下游的有序批次
	All      []Pending   // 全部待批单位（按拓扑序）
	Cycle    []string    // 检测到上游引用环时的成环单位编号（为空表示无环）
	Degraded bool        // 旧文本基线缺失或损坏导致差异降级时为 true
}

// Plan 汇总快照中全部待批与失效单位（忽略历史 Done 任务因上游演进引起的级联失效），
// 按全局上游依赖拓扑排序并生成有序批次（byUnit 为假时按拓扑层与文件聚类且遇到跨文件依赖交错时自动拆分，
// byUnit 为真时逐单位独立成批）。
// 前置条件：s 非 nil。
// 后置条件：严格只读不写磁盘；若存在上游引用环，Cycle 非空且 Batches 为空；相同快照产生确定性批次顺序与校验码（NFR-001）。
func Plan(s *workspace.Snapshot, byUnit bool) (ApprovalPlan, error)
```

### IF-095 TaskDependencies
- Module: MOD-15
- Covers: FR-092, FR-096

对一个候选任务检查依赖图。IF-028、IF-017 和 IF-014 共用此计算，调用方提供所检查版本的任务与已完成基线。

```go
// IF-095
type TaskNode struct {
    Status  string
    Depends []string
}
type DependencyIssue struct {
    Path []string
    Reason string
}
func TaskDependencies(id string, tasks map[string]TaskNode, committedDone map[string]bool) []DependencyIssue
```

按编号稳定遍历可达子图，区分缺失、环、未完成和完成尚未提交。Path 从目标指向阻断项，成环时以重复编号闭合。仅基准版本中已经 Done 的归档项可作为已完成叶节点。新增归档目标保留 Depends，按 FLOW-39 检查来源和前置。仅非 Git 项目用 nil 跳过提交条件，已有仓库无父提交时传空集合，读取失败由调用方阻断。规划阶段只报告缺失和环。空结果仅说明依赖满足，批准链、Open 待澄清项和工作区门禁仍由原调用方检查。

## 内部设计

- 单位的范围：需求为 FR、NFR 实体（含其验收标准与用例）；术语为统一语言表格的一行；待澄清项、设计元素（MOD、IF、EVT、FLOW、EXT）、ADR、任务为各自的实体；每个产物文件中实体之外的文字为 `<文件路径>#正文`（含可选产物 docs/architecture/events.md 的正文与 `EVT-n` 实体，归 `design` 类型，上游取 `Covers`，ADR-044）。归档目录 `docs/tasks/archive/release-*.md` 中的历史任务不进入活跃批准单位列表（ADR-047）。
- 锁文件 v3 正文快照按需回填（FR-075，ADR-047）：`PendingIn` 与 `CascadePendingIn` 在 `s.Lock.Version >= 3` 且存在待批单位时，通过 IF-099 按需读取一致的主锁与正文视图，重算并回填 `Pending.Before`，供 `approve`、`preflight`、`preview` 展示逐行差异；仅历史正文降级时保留空 `Before` 并显式提示。
- 批准前检查（IF-024、IF-073 共用）：只运行待批准单位自身所在文件的结构规则、上游必须 approved（AC-047-3），以及项目登记在该单位类型上的自定义规则（AC-046-7）；不运行覆盖类规则，也不运行 if.03（设计签名与代码一致，属于下游）和 task.07（任务批准有效，正是这次批准要解决的）。
- 状态由 Evaluate 一次算出并缓存于调用方，门禁路径只为当前 InProgress 任务调用 Chain，保持 NFR-003 的耗时要求。
