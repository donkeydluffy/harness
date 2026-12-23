# MOD-08 testreport 详细设计

- Status: Approved

## 职责与边界

将原始报告解码为测试结果并检查结构完整性。报告来源与摘要由 MOD-09 核对，用例覆盖与计划状态由 MOD-05 判定。

## 接口

### IF-008 Parse
- Module: MOD-08
- Covers: FR-020, FR-039, FR-100

```go
// IF-008
type Status string // passed / failed / skipped
type TestCase struct{ Name, Suite, File string; Status Status }

// 严格入口只用于集成证据，历史解析接口继续供其他报告消费者使用。
func ParseIntegration(path string, r io.Reader) ([]TestCase, error)
func ParseJUnit(r io.Reader) ([]TestCase, error)
func ParseGoJSON(r io.Reader) ([]TestCase, error) // go test -json 输出，子测试名含父测试前缀
func ParseFile(path string) ([]TestCase, error)  // 按扩展名分派：.xml / .jsonl / .json
```

JUnit 自叶向根累加实际 testcase，每个节点单独核对已声明的 tests、failures、errors、skipped，拒绝负值、矛盾或截断，未声明的计数不当作零。Go JSONL 分包及完整测试名跟踪 start、run、pause、cont 与终态，允许无测试的包和合法跳过，拒绝孤立终态、未结束的运行及掩盖先前失败的汇总。错误定位至文件、套件或包与测试名。

### IF-033 Reports
- Module: MOD-08
- Covers: FR-014, FR-021, FR-023, FR-027, FR-061

```go
// IF-033
type LintIssue struct{ File string; Line int; Tool, Msg string }
type LintReport struct {
	SourceHash string
	Issues     []LintIssue
}
type IFCoverage struct {
	Tests    []string // 测试名含该接口编号的单元测试
	Passed   bool
	EntryHit bool     // 锚点所在函数的入口行被执行
}
type UnitReport struct {
	SourceHash string
	Interfaces map[string]IFCoverage // 接口编号 -> 结果
	Modules    map[string]float64    // 模块编号 -> 行覆盖率（0-100）
	Lines      map[string]LineCount  // 模块编号 -> 命中与总行数，合并报告时按行数加权（ADR-033）
	Skipped    []string              // 不支持覆盖率采集的语言
}
type MutationResult struct {
	Language string
	Files    []string // 送入工具的改动文件
	Exit     int
	Output   []string // 工具输出的最后 50 行
}
type MutationReport struct {
	SourceHash string
	Base       string           // 基线合并基点
	Results    []MutationResult
	Skipped    []string         // "<语言>: <原因>"：没有工具或工具未安装（AC-023-2）
}
type PerfResult struct {
	NFR       string
	Measure   string    // 运行的测量命令
	Values    []float64 // 3 次的数值
	Median    float64
	Error     string    // 命令失败或输出最后一行不是数值时的说明与输出末尾
}
type PerfReport struct {
	SourceHash string
	Results    []PerfResult
}
// ReadLint、ReadUnit、ReadMutation、ReadPerf 读取 .harness/reports/ 下的报告；文件不存在时返回 nil 与 nil 错误。
func ReadLint(path string) (*LintReport, error)
func ReadUnit(path string) (*UnitReport, error)
func ReadMutation(path string) (*MutationReport, error)
func ReadPerf(path string) (*PerfReport, error)
func (r *LintReport) Write(path string) error // 问题按文件、行号排序
func (r *UnitReport) Write(path string) error
func (r *MutationReport) Write(path string) error
func (r *PerfReport) Write(path string) error
type LineCount struct{ Hit, Total int }
// LintPath、UnitPath 返回报告路径：lang 为空时为 lint.json、unit.json，否则为 lint-<lang>.json、unit-<lang>.json（AC-061-3）。
func LintPath(root, lang string) string
func UnitPath(root, lang string) string
// MergeLint 合并问题列表；MergeUnit 合并接口结果（同一接口出现在多份报告时取任一份通过且入口行已执行的结果）、
// 按 Lines 重算模块覆盖率、合并 Skipped。SourceHash 置空：合并后的报告只供规则读取，不写回。
func MergeLint(reps ...*LintReport) *LintReport
func MergeUnit(reps ...*UnitReport) *UnitReport
```
