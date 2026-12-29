# MOD-16 toolrun 详细设计

- Status: Approved

## 职责

运行外部工具（格式化与静态检查、按接口的单元测试与覆盖率、冒烟测试、变异测试、性能测量），把结果写成报告；在写锁外联网审计依赖白名单，经 MOD-06 合并结果。测试结果的最终验收由 MOD-05 负责。全量检查不调用本模块，只读取报告与锁文件（ADR-011、ADR-025、ADR-026）。

## 接口

### IF-030 Lint
- Module: MOD-16
- Covers: FR-014, FR-059, FR-061, FR-063

```go
// IF-030
// MissingTool 是工具未安装时的错误；Hint 为安装命令，项目覆盖的命令没有内置提示时给出命令名（AC-014-2）。
type MissingTool struct{ Language, Command, Hint string }

// Lint 对项目声明且存在源文件的每种语言（only 非空时只对该语言），在该语言的 cwd（IF-062）下运行格式化检查与静态检查
// （项目配置的 tools 优先，否则用语言配置包的默认值），把问题与源码哈希写入 lint.json；only 非空时写入 lint-<only>.json，
// 源码哈希为该语言的 LangSourceHash（AC-014-3、AC-014-4、AC-061-2、AC-061-3）。
// 工具输出的相对路径按 cwd、绝对路径按项目根转为仓库相对路径（AC-059-2）。only 不是声明的语言时返回错误。
func Lint(s *workspace.Snapshot, only string) (*testreport.LintReport, error)
```

### IF-031 Unit
- Module: MOD-16
- Covers: FR-021, FR-061

```go
// IF-031
// Unit 对每个带锚点的 Active 接口单独运行测试名含其编号的单元测试，记录锚点所在函数入口行是否执行；
// 再全量运行一次测试（含集成测试与其子进程，ADR-014）统计各模块行覆盖率；结果与源码哈希写入 .harness/reports/unit.json（AC-021-2、AC-021-3）。
// 每种语言的 Coverer 以该语言的 cwd 为 root 运行，返回的路径加上 cwd 前缀（AC-061-2）。only 非空时只处理该语言、写入 unit-<only>.json，
// 源码哈希为 LangSourceHash（AC-061-3）。项目没有支持覆盖率的语言时返回 Skipped 不为空的报告。
func Unit(s *workspace.Snapshot, only string) (*testreport.UnitReport, error)
```

### IF-032 Smoke
- Module: MOD-16
- Covers: FR-027, FR-069

```go
// IF-032
// Smoke 运行项目配置的冒烟测试命令，返回退出码与输出的最后 50 行（AC-027-4）。
// 当 harness.json 的 start 非空且不以 none: 开头时，在独立进程组中后台启动 start，
// 按重试间隔循环执行 smoke 直到成功或超时（默认 15s），退出前可靠终止整个 start 进程组（AC-069-5，ADR-041）。
func Smoke(s *workspace.Snapshot) (exit int, tail []string, err error)
```

### IF-043 Mutation
- Module: MOD-16
- Covers: FR-023

```go
// IF-043
// Mutation 取 HEAD 与项目配置 baseline 的合并基点，对其后改动的非测试源文件按语言运行变异测试工具（IF-034 的 Mutation），
// 结果写入 .harness/reports/mutation.json（AC-023-1）；语言没有工具或工具未安装时记入 Skipped，不返回错误（AC-023-2）。
// 工具在该语言的 cwd 下运行，{files} 为相对 cwd 的路径（AC-061-2）；仓库还没有提交（vcs.ErrNoCommits）时按没有改动处理（ADR-032）。
func Mutation(s *workspace.Snapshot) (*testreport.MutationReport, error)
```

### IF-047 AuditDeps
- Module: MOD-16
- Covers: FR-026, FR-098

```go
// IF-047
// AuditDeps 对依赖白名单中的每个包经 IF-046 的 Lookup 查询包仓库，按冷却期（项目配置 cooldownDays，默认 30）判定，
// 结果写入锁文件的 Deps 并返回（AC-026-3）。任一查询出现网络错误时返回错误，锁文件不变（AC-026-3/E4）。
func AuditDeps(ctx context.Context, s *workspace.Snapshot, fetch lang.Fetch, now time.Time) (map[string]lock.DepAudit, error)
```

先在互斥外查询，随后经 IF-098 重核白名单、冷却期和相关依赖旧值，仅合并 Deps 变更。同键冲突报错，禁止将查询前的整份锁写回。

### IF-048 Perf
- Module: MOD-16
- Covers: FR-027

```go
// IF-048
// Perf 对每条声明了 Measure 的 Active 非功能需求运行测量命令 3 次，取标准输出最后一行的数值，
// 计算中位数，与源码哈希一起写入 .harness/reports/perf.json（AC-027-2）。
func Perf(s *workspace.Snapshot) (*testreport.PerfReport, error)
```

### IF-097 Integration
- Module: MOD-16
- Covers: FR-093, FR-097, FR-100, FR-102, FR-103, FR-104, FR-105, FR-106, FR-107, FR-108, FR-109, FR-110, FR-111, FR-114, FR-115, FR-116, FR-120

FLOW-52（ADR-062）提供配套入口 `IntegrationPlatform(s *workspace.Snapshot, only, platform string) error`：当 `platform == ""` 时退化为原有 `Integration(s, only)`；当 `platform != ""` 时要求 `only != ""`、平台标识合法、`platform == runtime.GOOS`（禁止在非目标操作系统伪造平台证据）且已配置对应 `platformTests[platform]` 命令，使用独立平台锁与活动标记（`<语言>--<平台>`），隔离旧输出时仅移动本平台先前记录或本平台命令输出路径、不误删同语言主平台或其他平台的有效报告，且拒绝产出与其他平台记录重叠的报告路径。启用 `HARNESS_SHARD_ID` 时，平台补充运行暂存至 `.harness/session/shards/harness-reports-<语言>--<平台>/` 并写出带 `Platform` 字段的 `integration.manifest`（不要求重复上传 `lint`/`unit`）；`Collect` 同步核验主语言分片与全部平台补充分片的流水线标识、跨片唯一 `RunID`、输入摘要与目标/祖先路径无冲突后一次性原子落盘。

FLOW-47 在语言锁内调用 IF-096 完成全量候选与新建输出预检（覆盖 `>|` 强制覆盖重定向、缺失前缀折叠、跨语言大小写输入别名与 `scripts-v2` 摘要域），核对实际对象后再隔离。执行结束重新核对，发布、暂存与 Collect 验证相同的输入、报告、平台约束及来源。汇总须在内存中对所有分片的目标路径、祖先目录和内部记录完成等价及文件—父目录冲突预检后再排他创建，末片冲突亦保证目标工作区零写入（AC-115-3，ADR-061）。失败保留用户文件和可追溯的隔离副本。

FLOW-48 中先持久化运行与环境身份，再允许进程写入。Windows 作业查询仅适用于已验证的原环境。缺少身份、旧格式、等待失败或作业查询不确定时保留标记并提示核查，作业关联、等待与状态查询使用各自独立的错误路径供恢复测试分项注入验证（AC-116-1）。禁止将本环境查无进程直接解释为其他环境已经退出。

由 IF-038 显式调用，在 IF-062 指定的目录执行已配置的测试命令并发布本轮报告及记录。普通检查只读，不触发执行。

```go
// IF-097
func Integration(s *workspace.Snapshot, only string) error
```

在工作区内按语言取得跨进程独占权，按 FLOW-40 锁定至发布结束。输出清单由明确的输出选项、语言约定和报告匹配范围共同确定。识别 GoogleTest 的 xml: 前缀，禁止从任意 XML、JSON 参数推断输出。一次性校验所有候选与输入、其他语言及实际文件路径的交集，歧义时不移动文件。旧记录清理须验证受管路径、语言与结构，取得对应互斥后再核实语言确已移除，保留用户原件及找回指引。

only 为空时按配置顺序执行全部有源码的语言，非空时仅执行该语言。未配置命令、非法目录、工具缺失、退出非零、输入变化或没有本轮完整报告均返回带语言和重跑指引的错误。通过 IF-061 构造命令，由本模块按平台启动并管理进程树，IF-096 在前后两份独立快照上取值。按 FLOW-36 隔离旧输出并先使旧成功记录失效，禁止为已有文件补录成功。执行失败时保留诊断，不覆盖其他语言的记录。

Windows 按 FLOW-46 将测试树限制在本次专用的 Job Object 中。运行锁、活动标记与运行编号关联，标记先于可能写报告的进程落盘。平台实现须能在用户命令执行前约束其后代，禁止逃离作业或继承控制句柄。取得根进程结果并证实整个作业无活动进程后才能交还路径。替换实现仍须保持同语言互斥和不同工作区、无冲突语言的并行性。

IF-038 的汇总分支调用同模块的 `Collect(s *workspace.Snapshot) error`。它与 Integration 共用 IF-096 的当前输入、路径和归属校验及 IF-008 的报告解析。按 FLOW-44 先验证所有分片再排他创建目标。失败不覆盖已有文件，写入途中出错时保留诊断，换干净检出重试。汇总不启动 IF-061，不签发新的成功记录。

## 内部设计

- 工具输出解析由语言配置包声明（IF-034 的 `Tool.Output`）：`files` 每行一个文件名（如 `gofmt -l`），`lines` 为 `文件:行[:列]: 消息`。项目覆盖的命令按 `lines` 解析；命令退出码非 0 而没有解析出问题时，记一条不带文件的问题，消息为输出的最后 20 行。
- 工具输出中 `.harness/` 下的文件（门禁快照等运行时副本）丢弃，不进入报告（AC-014-4）。
- 命令经 IF-061 在该语言的 cwd 下运行（Release 8 前为项目根的 `sh -c`）；命令的第一个词在 PATH 中找不到时返回 MissingTool，不写报告。
- 源码哈希由 IF-009 的 `SourceHash` 计算，报告与当前源码的哈希不同即过期。
- Mutation 经 IF-007 的 MergeBase、DiffFiles 取改动文件；没有改动的源文件时写入结果为空的报告。`{files}` 替换为按空格分隔、经 shell 转义的路径。
- AuditDeps 只查询白名单中尚未审计、或审计结果早于白名单行改动的包；访问包仓库的 Fetch 由调用方传入（生产中为 IF-051），测试中替换为本地数据，本模块不引入网络包（NFR-001）。审计写锁文件，代理执行时被门禁的命令后比对恢复，因此实际由人执行（ADR-025）。
- Perf 的命令经 IF-061 在项目根运行；单次失败记入 Error，不再运行余下的次数。
- Release 8（ADR-033）：每种语言的工具设置取自 IF-062；cwd 下没有该语言源文件的语言不运行（AC-061-2/B1）。Unit 的模块覆盖率同时写入 Lines，供分语言报告合并。
- Release 9（ADR-035）：`lines` 输出解析在 `文件:行[:列]: 消息` 之外另识别 MSBuild 的 `文件(行,列): 消息` 格式（AC-063-2）。
