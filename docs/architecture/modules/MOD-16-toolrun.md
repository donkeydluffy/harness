# MOD-16 toolrun 详细设计

- Status: Approved

## 职责

运行外部工具（格式化与静态检查、按接口的单元测试与覆盖率、冒烟测试、变异测试、性能测量），把结果写成报告；联网审计依赖白名单，结果写入锁文件。全量检查不调用本模块，只读取报告与锁文件（ADR-011、ADR-025、ADR-026）。

## 接口

### IF-030 Lint
- Module: MOD-16
- Covers: FR-014, FR-059

```go
// IF-030
// MissingTool 是工具未安装时的错误；Hint 为安装命令，项目覆盖的命令没有内置提示时给出命令名（AC-014-2）。
type MissingTool struct{ Language, Command, Hint string }

// Lint 对项目声明且存在源文件的每种语言，运行格式化检查与静态检查（项目配置的 tools 优先，否则用语言配置包的默认值），
// 把问题与源码哈希写入 .harness/reports/lint.json（AC-014-3、AC-014-4）。工具输出项目根下的绝对路径时转为仓库相对路径（AC-059-2）。
func Lint(s *workspace.Snapshot) (*testreport.LintReport, error)
```

### IF-031 Unit
- Module: MOD-16
- Covers: FR-021

```go
// IF-031
// Unit 对每个带锚点的 Active 接口单独运行测试名含其编号的单元测试，记录锚点所在函数入口行是否执行；
// 再全量运行一次测试（含集成测试与其子进程，ADR-014）统计各模块行覆盖率；结果与源码哈希写入 .harness/reports/unit.json（AC-021-2、AC-021-3）。
// 项目没有支持覆盖率的语言时返回 Skipped 不为空的报告。
func Unit(s *workspace.Snapshot) (*testreport.UnitReport, error)
```

### IF-032 Smoke
- Module: MOD-16
- Covers: FR-027

```go
// IF-032
// Smoke 运行项目配置的冒烟测试命令，返回退出码与输出的最后 50 行（AC-027-4）。
func Smoke(s *workspace.Snapshot) (exit int, tail []string, err error)
```

### IF-043 Mutation
- Module: MOD-16
- Covers: FR-023

```go
// IF-043
// Mutation 取 HEAD 与项目配置 baseline 的合并基点，对其后改动的非测试源文件按语言运行变异测试工具（IF-034 的 Mutation），
// 结果写入 .harness/reports/mutation.json（AC-023-1）；语言没有工具或工具未安装时记入 Skipped，不返回错误（AC-023-2）。
func Mutation(s *workspace.Snapshot) (*testreport.MutationReport, error)
```

### IF-047 AuditDeps
- Module: MOD-16
- Covers: FR-026

```go
// IF-047
// AuditDeps 对依赖白名单中的每个包经 IF-046 的 Lookup 查询包仓库，按冷却期（项目配置 cooldownDays，默认 30）判定，
// 结果写入锁文件的 Deps 并返回（AC-026-3）。任一查询出现网络错误时返回错误，锁文件不变（AC-026-3/E4）。
func AuditDeps(ctx context.Context, s *workspace.Snapshot, fetch lang.Fetch, now time.Time) (map[string]lock.DepAudit, error)
```

### IF-048 Perf
- Module: MOD-16
- Covers: FR-027

```go
// IF-048
// Perf 对每条声明了 Measure 的 Active 非功能需求运行测量命令 3 次，取标准输出最后一行的数值，
// 计算中位数，与源码哈希一起写入 .harness/reports/perf.json（AC-027-2）。
func Perf(s *workspace.Snapshot) (*testreport.PerfReport, error)
```

## 内部设计

- 工具输出解析由语言配置包声明（IF-034 的 `Tool.Output`）：`files` 每行一个文件名（如 `gofmt -l`），`lines` 为 `文件:行[:列]: 消息`。项目覆盖的命令按 `lines` 解析；命令退出码非 0 而没有解析出问题时，记一条不带文件的问题，消息为输出的最后 20 行。
- 工具输出中 `.harness/` 下的文件（门禁快照等运行时副本）丢弃，不进入报告（AC-014-4）。
- 命令通过 `sh -c` 在项目根运行；命令的第一个词在 PATH 中找不到时返回 MissingTool，不写报告。
- 源码哈希由 IF-009 的 `SourceHash` 计算，报告与当前源码的哈希不同即过期。
- Mutation 经 IF-007 的 MergeBase、DiffFiles 取改动文件；没有改动的源文件时写入结果为空的报告。`{files}` 替换为按空格分隔、经 shell 转义的路径。
- AuditDeps 只查询白名单中尚未审计、或审计结果早于白名单行改动的包；访问包仓库的 Fetch 由调用方传入（生产中为 IF-051），测试中替换为本地数据，本模块不引入网络包（NFR-001）。审计写锁文件，代理执行时被门禁的命令后比对恢复，因此实际由人执行（ADR-025）。
- Perf 的命令与 Lint 一样在项目根以 `sh -c` 运行；单次失败记入 Error，不再运行余下的次数。
