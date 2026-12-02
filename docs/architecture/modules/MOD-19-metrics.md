# MOD-19 metrics 详细设计

- Status: Proposed

## 职责

事件日志的追加与读取，以及在事件日志、快照与规则结果之上计算规则统计和模块健康报告（FR-028、FR-032）。只列事实，不打分。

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

## 内部设计

- 首次通过率：按任务取 Trigger 为 pre-commit 且 Tasks 含该任务的第一条事件，Blocked 为 false 记为首次通过。
- 规则统计与模块报告经 IF-009 加载快照、经 IF-012 运行规则；内置规则的注册由调用方（cli 经 app）完成，本模块不依赖 MOD-05，测试中导入 builtin 注册规则。
- 事件文件与违规文件按模块 Paths 归属；不属于任何模块的文件不计入模块报告。
- Markdown 与 JSON 的输出由 cli 负责，两者取自同一份 ModuleHealth（AC-032-2）。
