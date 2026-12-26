# MOD-05 builtin 详细设计

- Status: Approved

## 职责与边界

注册和执行内置规则，向 IF-012 返回违规与修复建议。版本读取、依赖图与报告解析分别由 MOD-07、MOD-15、MOD-08 提供，规则不启动测试或改写证据。

## 接口

### IF-014 Rules
- Module: MOD-05
- Covers: FR-003, FR-007, FR-011, FR-096, FR-097, FR-100, FR-113, FR-117

FLOW-50 在 lint.01 判定缺失、过期、损坏或实际违规时标注相应类别；多份分语言 lint 报告同时缺失、过期或损坏时，逐份按该语言的实际报告路径生成独立违规与拒绝明细，不合并为单一错误目标（AC-117-2，ADR-061）。task.08 区分任务自身缺证、进度缺项与其他规则失败引起的联动。由分支直接填写 IF-011 的诊断，只在可知时关联具体任务，不复制工具输出。

```go
// IF-014
// Rules 返回全部内置规则；registry.go 中每条规则一行，供 app 在启动时注册。
func Rules() []engine.Rule
```

task.07 与提交规则按 FLOW-39 校验活跃和归档差异，锁版本仅选择批准链，不影响依赖检查。test.02 和 task.08 共用 IF-009 的证据诊断，test.03 仍报告真实失败与跳过。损坏的文件不能贡献通过用例。

## 规则目录（Release 1）

每条规则一个文件 `internal/rules/builtin/<area>_<nn>.go`，样本在 `testdata/<规则编号>/{violation,ok}/`。

| 规则 | 检查 | 覆盖的验收标准 |
|---|---|---|
| prd.01 | 编号格式合法、全局唯一（含拆分文件） | AC-003-1, AC-003-4 |
| prd.02 | 需求必填字段与取值（Status/Release/Priority/Type），Current-Release 存在 | AC-003-2, AC-003-5, AC-040-2 |
| prd.03 | 锁文件中的需求与用例编号不得消失；Removed 编号不得复用 | AC-003-3, AC-019-3 |
| prd.04 | 功能需求、非功能需求、统一语言三章齐全且非空 | AC-002-3 |
| prd.05 | 有 Open 的待澄清项时 PRD 不得为 Approved；Closed 必须有 Resolution | AC-002-2 |
| prd.06 | 澄清记录按轮次标题组织、每轮不超过 5 问 | AC-002-1 |
| prd.07 | 用例编号格式、前缀一致，每条验收标准至少 N 加 B 或 E | AC-019-1, AC-019-2 |
| prd.08 | 哈希变化的需求必须有新 CHG，且动作与差异一致 | AC-004-1, AC-004-2 |
| prd.09 | 模糊词 | AC-040-1 |
| prd.10 | Quantitative 类 NFR 验收标准含数值与单位 | AC-040-2 |
| prd.11 | Scenario 类 NFR 字段齐全；无 Scenario 时须声明"不预留扩展" | AC-033-1, AC-033-5 |
| prd.12 | 需求取代关系：Replaces 与 Replaced-By 互相对应、引用存在、被取代者的 Release 小于取代者 | AC-003-6 |
| term.01 | 禁用别名 | AC-005-1 |
| term.02 | 标注为领域概念的名称在术语表中 | AC-005-2 |
| arch.01 | 模块、接口、流程、扩展点的必填字段；模块路径不重叠 | AC-006-1, AC-006-2, AC-006-3, AC-033-2, AC-007-5 |
| arch.02 | 声明依赖无环 | AC-006-4 |
| arch.03 | 流程步骤与依赖声明一致 | AC-006-5 |
| arch.04 | 扩展点必须关联 Scenario 类 NFR | AC-033-3 |
| arch.05 | 扩展点有通过的示例扩展测试 | AC-033-4 |
| trace.01 | 纳入范围的 Active FR 被设计元素覆盖 | AC-007-1 |
| trace.02 | 设计元素不是孤儿；Removed 的元素不检查 | AC-007-2, AC-007-5 |
| trace.03 | 引用指向存在且有效的编号；Removed 的元素与 Superseded 的 ADR 自身的引用不检查 | AC-007-3, AC-003-6, AC-007-5 |
| adr.01 | ADR 必填字段与正文章节 | AC-010-1 |
| adr.02 | Superseded 链有效且无环 | AC-010-2 |
| adr.03 | 架构声明的结构变化必须由同一提交中的 ADR 引用 | AC-010-3 |
| task.01 | 任务必填字段与取值 | AC-011-1 |
| task.02 | 纳入范围的 Active FR 被任务覆盖 | AC-011-2 |
| task.03 | 任务范围落在关联模块内（含 Removed 模块的路径）；机械改动任务与 Done 的任务豁免 | AC-050-2, AC-007-5 |
| task.04 | 至多一个 InProgress；未完成任务范围重叠须有前置关系 | AC-011-4 |
| task.05 | 单模块或引用覆盖所有涉及模块的流程；机械改动任务与 Done 的任务豁免 | AC-050-2, AC-007-5 |
| task.06 | 扩展任务范围不含封闭模块 | AC-034-2 |
| task.07 | InProgress 任务的前置条件：自身与整条上游批准链有效（IF-028 Chain）。关联需求无 Open 待澄清项 | AC-011-5, AC-047-4 |
| task.08 | Done 任务的完成定义 | AC-039-1, AC-039-2, AC-024-2 |
| commit.01 | Task 尾注唯一且有效；只改 `docs/` 与锁文件的提交可改用一个引用变更日志中 CHG 的 Change 尾注 | AC-013-1, AC-013-5 |
| commit.02 | 改动文件在任务范围内 | AC-013-2 |
| commit.03 | 提交行数上限；机械改动任务的提交豁免 | AC-050-2 |
| commit.04 | 扩展任务提交不改封闭模块 | AC-034-1 |
| test.01 | 测试名引用的编号存在 | AC-020-1 |
| test.02 | 用例被通过的集成测试覆盖；skipped 不计；静态声明须出现在报告中 | AC-020-2, AC-020-3, AC-020-4 |
| debt.01 | 技术债必填字段 | AC-031-1 |
| debt.02 | TODO/FIXME/HACK/XXX 引用 Open 的 DEBT 或未完成的 T | AC-031-2 |
| debt.03 | Resolved 的 DEBT 不被引用 | AC-031-3 |
| cfg.01 | 门禁配置哈希变化须有 CHG 或 ADR | AC-041-1 |
| ci.01 | CI 配置包含 `harness check` | AC-043-2 |
| approve.01 | 列出未批准与批准失效的单位及原因，作为告警 | AC-047-1, AC-047-3 |


## 规则目录（Release 2 新增）

| 规则 | 检查 | 覆盖的验收标准 |
|---|---|---|
| cfg.03 | 项目配置 tools 中的语言都在 languages 中；Release 8 起 tools.<语言>.cwd 须为项目根下存在的目录，不含 `..` 段、不是绝对路径 | AC-014-3, AC-061-1 |
| lint.01 | 经 IF-063 LintView 取各语言未过期的报告（全量或分语言），缺失或过期的语言按 gap 报告并提示对应的 harness check lint [--lang]；合并后没有问题 | AC-014-5, AC-061-3 |
| unit.01 | 每个 Active 接口有测试名含其编号且通过的单元测试 | AC-021-1 |
| unit.02 | 经 IF-063 UnitView 取各语言未过期的 unit 报告，缺失或过期的语言按 gap 报告；每个接口的测试执行了锚点函数入口行；不支持的语言在输出中说明 | AC-021-2, AC-061-3 |
| unit.03 | 模块行覆盖率不低于 Coverage；Core 为 true 的模块必须设置 Coverage | AC-021-3 |
| doc.02 | 受检 Markdown 行内代码中的仓库相对路径存在 | AC-030-1 |
| doc.03 | 受检 Markdown 行内代码中的 `harness <子命令>` 存在 | AC-030-2 |
| doc.04 | 受检 Markdown 引用的编号存在、未 Removed、未被已生效的需求取代；ADR 与 Done 的任务只检查存在 | AC-030-3 |
| doc.05 | 模块代码在其详细设计最后修改后的提交次数超过 staleCommits 时告警 | AC-030-4 |
| deps.01 | 非测试代码的跨模块 import 在 Depends 中 | AC-008-1 |
| deps.02 | sourcePaths 内不属于任何模块的源文件 | AC-008-2 |
| deps.03 | Depends 中声明的模块在非测试代码中被 import | AC-008-4 |
| deps.04 | 跨模块 import 的目标在被引用模块的 Public 内 | AC-035-2 |
| if.01 | 设计中的接口在代码中恰有一个锚点，且在所属模块路径内 | AC-009-5 |
| if.02 | 接口快照与当前源码重新提取的结果一致（提示运行 `harness snapshot`） | AC-018-2 |
| if.03 | 详细设计的签名与快照中的签名规范化后一致 | AC-009-4 |
| if.04 | 快照签名与锁文件不同时须有引用该接口的 CHG 或 ADR：修改签名与删除接口须是锁定之后新增的，新增接口（锁文件中没有其快照）任一引用它的 CHG 或未被取代的 ADR 即可；删除或修改签名的 CHG 标注 Breaking；列出下游模块 | AC-009-1、AC-009-2、AC-009-3 |
| supp.01 | 抑制注释同一行引用 Open 的 DEBT | AC-042-1 |
| task.09 | 机械改动任务声明 Rewrite 并引用 ADR | AC-050-1 |
| commit.05 | 机械改动任务的提交只改 import 路径与模块声明行，且符合 Rewrite；不增删源文件 | AC-050-3 |
| smoke.01 | 已有 Done 任务时项目配置声明启动与冒烟测试命令；`none` 须带原因 | AC-027-1 |

## 规则目录（Release 3 新增与扩展）

| 规则 | 检查 | 覆盖的验收标准 |
|---|---|---|
| deps.01 ~ deps.04 | 扩展到所有实现 IF-035 的语言（Go、TypeScript/JavaScript、Python、Java/Kotlin、C/C++、protobuf） | AC-008-1 ~ AC-008-4 |
| deps.05 | 按实际 import 图计算不稳定度 I = 出 /（出 + 入），没有依赖关系的模块 I = 0；模块依赖了 I 比自己高出 `stability.tolerance` 的模块时失败，模块的 `Exempt-Stability` 中登记且引用 ADR 的除外 | AC-036-1、AC-036-2 |
| deps.06 | 模块在代码中直接依赖的模块数超过 `stability.maxFanOut` 时失败 | AC-036-3 |
| if.01 ~ if.04 | 扩展到所有实现 IF-035 的语言与契约文件；if.04 的失败信息为每个下游模块附上 Owner | AC-009-1 ~ AC-009-5、AC-018-1 |
| test.04 | 被追溯的测试函数（测试名引用 AC 用例或 IF）至少有一个断言，且不全是恒真断言 | AC-022-1 |
| test.05 | 测试名引用 IF-n 的单元测试中，mock 目标解析到 IF-n 所属模块的路径时失败 | AC-022-2 |
| test.06 | 相对基线合并基点，被追溯测试的断言数减少、被删除、新增跳过标记时，须有合并基点版本的 PRD 中没有的、说明或对象中引用对应用例或接口编号的 CHG | AC-022-3 |
| mutation.01 | mutation 报告中工具退出码非 0 的结果与 Skipped 输出为告警，不影响退出码；报告不存在时不报告 | AC-023-1、AC-023-2 |

if.03 按接口签名代码块的语言选择规范化方式（AC-009-4）：`go` 或未标注语言时取与快照同名的顶层声明，用 Go 分析器规范化；`ts`、`typescript`、`js`、`javascript`、`py`、`python`、`java`、`kotlin`、`kt`、`c`、`cpp`、`proto` 时去掉首行 `// IF-n`，在代码块前加该语言的锚点注释，用对应语言的分析器（IF-035）取第一个锚点的签名；OpenAPI 契约本身就是接口定义，`yaml`、`json` 代码块及不认识的语言不比较。

计划中的元素（AC-011-7，ADR-021）：`util.go` 由任务列表算出 Status 不是 Done 的任务在 Design 中引用的接口与模块（接口同时带上所属模块）、在 Covers 中引用的需求与验收标准。`if.01`、`if.03`、`unit.01` 跳过计划中的接口，`deps.03` 跳过计划中的模块，也不报告指向计划中模块的依赖声明（被依赖的模块尚未实现），`test.02` 与 `task.08` 的用例部分跳过计划中的需求与验收标准下的用例。任务列表不存在时没有计划中的元素。

`test.04`、`test.05` 通过 IF-041 解析测试文件；`test.06` 还经 IF-007 读取基线版本的测试文件。语言没有 Inspector 时这三条规则跳过并在输出中说明。

`lint.01`、`unit.*` 读 IF-033 的报告，`deps.*`、`if.*`、`commit.05` 通过 IF-035 解析 Go 源码，都不运行外部程序（ADR-011）。`approve.01`、`task.07` 通过 IF-028 判定批准状态，builtin 因此依赖 MOD-15。项目自定义规则由 MOD-17 构造，不在本目录。

另有一条规则由所属模块自行注册，以免 builtin 依赖上层模块：`cfg.02`（生成文件与期望内容一致，AC-041-2、AC-017-2）在 MOD-13。

规则 `prd.03`、`prd.08`、`cfg.01` 需要锁文件（不存在时视为空基线）；`adr.03`、`commit.*` 需要 git：指定了提交范围时检查范围内的每个提交，未指定时检查暂存区；`arch.05`、`test.*`、`task.08` 需要测试报告。指定了提交范围却不是 git 仓库、或需要测试报告却没有任何报告文件时，规则报告"输入缺失"违规而不是静默通过。需要源码、测试报告或 git 的规则实现 `Needer` 声明输入；`harness lock` 只运行其余规则，需求阶段就能锁定 PRD。

## 规则目录（Release 4）

| 规则 | 检查 | 覆盖的验收标准 |
|---|---|---|
| pkg.01 | 依赖清单中相对基线合并基点新增的直接依赖在依赖白名单中，且该行引用的 ADR 存在 | AC-026-1 |
| pkg.02 | 依赖白名单每行填写 license；项目配置有 licenses 时 license 在其中 | AC-026-2 |
| pkg.03 | 依赖白名单中的包在锁文件中有审计结果且通过；不联网 | AC-026-3 |
| perf.01 | perf 报告未过期，且每条声明了 Measure 的 NFR 的中位数满足 Threshold；报告缺失或过期时提示运行 `harness check perf` | AC-027-2 |
| perf.02 | NFR 的 Measure 与 Threshold 成对出现，Threshold 形如 `<= 数值`、`< 数值`、`>= 数值`、`> 数值` | AC-027-2 |

规则样本机制（每条内置规则须有违规与合规样本，registry 的自身测试逐条运行）同时满足 AC-028-1。

## 规则目录（Release 6）

`design/tokens.json` 不存在时 ui.* 都不报告（AC-015-1/B1，ADR-029）。

| 规则 | 检查 | 覆盖的验收标准 |
|---|---|---|
| ui.01 | token 文件符合 DTCG：经 IF-053 Parse，报告每处错误的 token 路径 | AC-015-1 |
| ui.02 | 每种输出格式（IF-056 All）的生成文件存在且与重新生成的内容一致，否则提示运行 harness ui build | AC-015-1 |
| ui.03 | sourcePaths 内 StyleExts 文件（跳过生成文件）经 IF-055 Scan 的规范外样式值；同一行引用 Open 技术债的 harness:ignore-ui 豁免 | AC-015-2 |
| ui.04 | 对比度组合经 IF-054 CheckContrast 不满足 AA 时报告组合与实际对比度 | AC-015-3 |

Release 8：

- pkg.01、test.06 调用 MergeBase 得到 vcs.ErrNoCommits 时输出一条告警（Warn），说明仓库还没有提交、跳过相对基线的比较，不再报告违规；其他错误照旧报告（AC-060-1，ADR-032）。会话结束检查只因违规阻止，告警不阻止。
- lint.01、unit.01 ~ unit.03 不再直接读 Snapshot 的 Lint、Unit，统一经 IF-063 的视图读取，单语言项目只有全量报告时结果与之前相同（ADR-033）。
- Run 带 lang 时（IF-038），app 只把该语言交给视图：其余语言的缺口不报告。

Release 9（ADR-034、ADR-035）：

- `if.03` 的 `blockLangs` 加入 `swift`（`.swift`）与 `csharp`、`cs`、`c#`（`.cs`），按对应语言分析器比对设计签名。
- 测试名对应（`moduleBase`）在 `::` 之外另剥离 `.` 分隔的模块/命名空间与类前缀（以及尾部 `(...)` 参数），让 Swift 的 `模块.类.方法` 与 C# 的 `命名空间.类.方法` 对应到源码测试方法名（AC-062-4、AC-063-4）。

Release 9 批准链门禁强化（FR-065，ADR-036）：

- 新增 `commit.06`：仓库存在第 2 版锁文件或 PRD 时，带 `Task: T-n` 尾注的提交要求 `T-n` 及其整条上游批准链（IF-028 Chain）均为有效批准状态，任一单位未批准或已失效时报告违规；`Change: CHG-n` 提交不检查（AC-065-1）。随 `commit-msg` 钩子与 `harness check commits` 自动生效。
- 扩展 `task.07`：声明 `InputGit`；除 `InProgress` 任务外，在 git 仓库中还检查工作区为 `Done` 但在 `HEAD` 中尚未为 `Done` 的任务，阻止把批准失效的任务直接标为 `Done` 绕过门禁；`HEAD` 中已是 `Done` 的历史任务不检查（AC-065-2）。

Release 10 原生 UI token（FR-064，ADR-037）：

- `ui.02`：按项目配置 `uiFormats`（缺省 `["css", "tailwind"]`）经 `tokenfmt.Select` 与 `tokenfmt.Files` 检查声明格式的全部生成文件（含多文件格式），未声明的格式不检查（AC-064-1）。
- `ui.03`：自动覆盖 `design.StyleExts` 中登记的全部扩展名（新增 `.swift`、`.xaml`、`.cs`、`.kt`），并跳过已启用格式生成的全部文件路径（含多文件格式）以及所有已登记格式的默认输出路径，确保生成的 token 文件本身不扫描（AC-064-3）。
- `ui.04`：`ContrastFailure.Mode` 为 `"light"` 或 `"dark"` 时在违规信息中注明“浅色”或“深色”外观（AC-064-2）。
- `cfg.03`：校验 `uiFormats` 中每个格式名称均已在 `tokenfmt` 登记。

Release 12（FR-067，ADR-039）：

- `if.01`、`unit.01`：当接口 `Covers` 指向的需求全部属于未来版本（`Release > Current-Release`）时跳过检查，使架构阶段可在拆分任务前独立通过 `harness check` 并提交。

Release 13（FR-068，ADR-040）：

- 新增 `if.05`：对比 `HEAD` 检查模块 `Public` 路径下新增的公开导出（经 `IF-064 Exporter`）；`Kind: fix` 任务禁止新增公开导出，普通任务新增公开导出须带有效 `harness:IF-n` 锚点（AC-068-1）。
- 新增 `task.10`：拒绝非 `Done` 且未声明 `Kind: fix`/`mechanical`、未引用 `Open` 技术债却仅覆盖已被 `Done` 任务覆盖且内容未变更需求的任务（已在 `harness.lock` 中批准且哈希未变的同批拆分任务豁免，AC-068-2）。
- 扩展 `task.07`、`commit.06`：禁止将 `HEAD`/父提交中已为 `Done` 的任务改回 `InProgress`/`Todo`（AC-068-3）。
- 收窄 `planned`：已被 `HEAD` 中 `Done` 任务覆盖的用例及 `HEAD` 源码中已有锚点的接口不再因新 `Todo` 任务获得 `test.02`/`if.01` 豁免（AC-068-4）。
- 扩展 `pkg.01`、`deps.05`、`if.04`、`cfg.01`、`adr.03`、`task.09`：第 2 版锁文件启用单位批准后，豁免引用的 ADR 须处于有效批准状态（AC-068-6）。
- 扩展 `commit.01`：修改 PRD 文件时，提交尾注 `Change: CHG-n` 须在本提交的变更日志中新增或修改（AC-068-7）。
- 扩展 `approve.01`：第 2 版锁文件下，历史已提交为 `Done` 且自身内容未变化的任务因上游演进级联失效时不再输出告警（AC-068-8）。

Release 14（FR-069，ADR-041）：

- `ui.03`、`pkg.01`：改用 `s.Ignore.Ignored`（`IF-067`）全局忽略 `.gitignore`、语言构建/依赖缓存目录与工具元数据目录，移除分散的硬编码目录表（AC-069-1）。
- `test.01`、`test.02`：报告测试名归一化与集成测试归类统一委托 `lang.ReportMatcherFor`（`IF-066`），支持 Vitest `<suite> > <testName>` 含 `/` 与 Swift Testing 顶层 `@Test` 目标名匹配并保持 Go/Rust 兼容（AC-069-3）。
- `commit.03`：统计 400 行提交上限时自动豁免 `lang.IsLockfile`（`IF-065`）匹配的依赖锁文件与首行含 `@generated`/`DO NOT EDIT`/`Code generated` 的自动生成文件（AC-069-4）。

## 规则目录（Release 16 新增与扩展）

| 规则 | 检查 | 覆盖的验收标准 |
|---|---|---|
| prd.13 | NFR 可选质量场景字段完整性（`Stimulus`/`Environment`/`Response` 声明任一项时三者须齐全）与 `Attribute` 枚举校验（默认 7 项 ∪ `harness.json` `quality.attributes`）；存量未声明字段的 NFR 兼容通过 | AC-071-1 |
| qual.01 | NFR `Fitness` 绑定有效性：指向已注册内置规则、至少匹配一条已注册规则的前缀、`harness.json` 已登记自定义规则编号，或带括号内非空原因的 `manual (<原因>)`；隐式绑定（`Measure`+`Threshold` → `perf.01`、`Type: Scenario` → `arch.04`、`arch.05`）免于显式重复声明 | AC-071-2 |
| qual.02 | 当 `harness.json` 开启 `quality.requireFitness: true` 时，当前 Release 范围内每条 Active NFR 须具备显式或隐式适应度函数绑定（或 `manual (<原因>)`）；`Release > Current-Release` 或 `Status: Removed` 的 NFR 豁免 | AC-071-3 |
| evt.01 | 领域事件 `EVT-n`（docs/architecture/events.md）编号格式、必填字段（`Status`/`Publisher`/`Subscribers`/`Covers`）、`// EVT-n` Payload 签名代码块与模块引用有效性；`Subscribers` 为空且未标 `External` 时输出 `Warn: true` 孤儿事件告警；无事件文档且无异步流时静默通过 | AC-072-1 |
| evt.02 | 校验 `FLOW-n` 异步步骤 `MOD-a => EVT-n`（`MOD-a` ∈ `EVT-n.Publisher`）与 `EVT-n => MOD-b`（`MOD-b` ∈ `EVT-n.Subscribers`），支持一对多扇出且不要求发布方静态 `Depends` 订阅方 | AC-072-2 |
| evt.03 | 静态检测跨事件异步逻辑环（发布方 → `EVT-n` → 订阅方构成的模块有向图）；存在闭环且环上无任一事件声明指向有效已批准 ADR（IF-028）的 `Exempt-Cycle` 时失败并输出完整环路路径 | AC-072-3 |
| evt.04 | 源码 `harness:EVT-n` 锚点（复用 `IF-035 Analyzer.Anchors`，覆盖全部 8 种编程语言）、独立事件快照 docs/architecture/events.txt 与 docs/architecture/events.md Payload 签名一致性校验；沿用既有未来版本与计划中（`Todo` 任务）豁免策略 | AC-072-4 |
| evt.05 | 对比锁文件 `snapshot:EVT-n`：修改或删除已锁定事件 Payload 签名时要求 PRD 变更日志登记 `Breaking:` CHG 或有效已批准 ADR，并列出受影响的订阅方模块及其 `Owner` | AC-072-4 |
| evo.01 | 经 `IF-071 AnalyzeEvolution`（`MOD-19`）读取变更共现对，对无静态 `Depends` 边的隐性变更共现与跨 `Owner` 共现输出非阻断告警（`Warn: true`）；非 git 仓库或有效样本低于 `minSamples` 时静默跳过 | AC-073-3 |
| evo.02 | 经 `IF-071 AnalyzeEvolution`（`MOD-19`）识别模块热点与高认知负载事实：窗口变更提交数 `>= minCommits`（默认 8）且满足非测试源文件数 `>= 15`、对外接口数 `>= 8`、`Fan-Out >= maxFanOut - 1` 或近 30 天拦截次数 `blocks30d >= 5` 之一时输出 `Warn: true` 告警，仅列客观事实数值与操作建议 | AC-073-3 |

Release 16 既有规则扩展：

- `arch.01`、`arch.03`：识别 `FLOW-n` 中的同步 `->` 与异步 `=>` 混合步骤，`arch.03` 仅校验同步步骤的静态 `Depends` 关系，异步步骤交由 `evt.02` 校验（ADR-044）。
- `trace.01` ~ `trace.03`、`term.02`、`doc.04`：将 `EVT-n` 纳入有效设计元素与追溯编号集合，支持 `EVT-n` 的 `Domain` 字段统一语言校验（ADR-044）。
- `pre-commit` 与 `harness lock`：`prd.13`、`qual.01`、`qual.02`、`evt.01` ~ `evt.03` 均只读产物文档与配置（`Needs() == 0`），自动纳入 `harness lock` 与 `pre-commit`；`evt.04` 声明 `InputSources`，`evo.01`/`evo.02` 声明 `InputGit | InputSources` 且默认 `Warn: true`（不阻断提交与任务完成）。

## 规则目录（Release 19 新增）

| 规则 | 检查 | 覆盖的验收标准 |
|---|---|---|
| base.01 | 违规基线单向棘轮：当 Git 仓库存在 .harness/baseline.json 时，对比 `HEAD`（检查提交范围时对比父提交）校验不得在无有效已批准 ADR（IF-028）引用 .harness/baseline.json 的情况下新增违规指纹；仅删除旧条目（单向收缩）或首次不存在基线时通过 | AC-079-2 |
| ctr.01 | 离线跨仓契约引用校验：当项目配置 `upstreamContracts` 或锁文件 `contracts` 段存在时，100% 离线扫描架构文档与流程步骤中的命名空间引用 `<alias>:IF-n`、`<alias>:EVT-n`，校验目标别名及对应接口/事件在本地 `harness.lock` 的 `contracts` 段中存在，绝不访问网络或上游目录；未配置多仓契约的项目静默通过 | AC-081-2 |

Release 21（FR-084，ADR-051）：

- `test.04`、`test.05` 的辅助扫描函数 `inspectTests` 通过局部可选接口断言 `InspectsInlineTests() bool`，对声明支持源文件内联测试的语言（如 Rust `src/**/*.rs` 内联 `#[cfg(test)]` 块）在 `Kind == NotTest` 时亦调用 `IF-041 Inspector.Tests` 并按单元测试（`lang.Unit`）归类；其他语言保持仅扫描 `Kind != NotTest` 的测试文件，避免非测试业务代码误报。
