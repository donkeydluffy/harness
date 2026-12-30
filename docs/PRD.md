# PRD: harness

- Status: Approved
- Version: 1.0-rc3
- Current-Release: 31
- Updated: 2026-12-30

> 本文件是 harness 的唯一需求来源，同时也是 harness 自举的第一个受检产物。格式即规范：harness 的 `check prd` 会按本文件的结构解析。

## 1. 背景与目标

AI 编程代理（Claude Code 等）在没有约束时会"想到什么做什么"：需求没澄清就写代码，设计和需求对不上，改动范围随意扩散，UI 随手写颜色。现有的 Spec-Driven 框架（spec-kit、Kiro、OpenSpec、BMAD）把需求→设计→任务的对应关系交给大模型判断，没有确定性校验，也没有模块依赖和接口变更约束（见 `docs/research/2026-11-25-landscape.md`）。

harness 的目标：用一套 skill 引导流程，用一个确定性的检查工具和 hook 强制执行流程，让"需求 → 架构 → 任务 → 代码 → UI"每一步都有可机器校验的对应关系。

## 2. 统一语言（Glossary）

代码、文档、命令输出中只使用"术语"列的名称；"禁用别名"列出现在受检文档中视为违规。

| ID | 术语 | 代码名 | 定义 | 禁用别名 |
|---|---|---|---|---|
| TERM-001 | 产物 | Artifact | harness 管理的结构化文档：PRD、架构声明、详细设计、ADR、任务列表、设计 token | 交付物 |
| TERM-002 | 需求 | Requirement | PRD 中带编号的条目，分功能需求（FR）和非功能需求（NFR） | |
| TERM-003 | 验收标准 | AcceptanceCriterion | 需求下可判定通过与否的条目，编号 `AC-<需求号>-<序号>` | |
| TERM-004 | 待澄清项 | OpenQuestion | 尚未确认的需求问题，编号 OQ-n；存在未关闭的待澄清项时 PRD 不能进入 Approved | |
| TERM-005 | 变更记录 | ChangeEntry | PRD 变更日志中的一条，编号 CHG-n，声明新增/修改/删除了哪些需求或接口及原因 | |
| TERM-006 | 模块 | Module | 架构中的代码单元，编号 MOD-n，声明路径范围、允许依赖的模块、对外接口、覆盖的需求 | 组件 |
| TERM-007 | 接口 | Interface | 模块对外暴露的契约，编号 IF-n，带签名定义 | |
| TERM-008 | 调用流程 | Flow | 跨模块的调用序列，编号 FLOW-n | |
| TERM-009 | 架构决策 | Decision | 一条 ADR，编号 ADR-n | |
| TERM-010 | 任务 | Task | 任务列表中的一项，编号 T-n，必须关联需求和设计元素并声明文件范围 | 工单 |
| TERM-011 | 设计元素 | DesignElement | 模块、接口、调用流程、架构决策的统称 | |
| TERM-012 | 追溯链接 | TraceLink | 两个带编号条目之间的显式引用 | |
| TERM-013 | 锁文件 | Lockfile | `harness.lock`，记录每条需求和每个接口的内容哈希，用于检测未登记的变更 | |
| TERM-014 | 门禁 | Gate | 在代理操作前后或会话结束时执行的确定性检查，不通过即阻断 | |
| TERM-015 | 语言配置包 | Profile | 某种编程语言的格式化、静态检查、编码规范、依赖检查配置集合 | |
| TERM-016 | 设计 token | DesignToken | UI 设计规范中可被引用的颜色、字号、间距、圆角、阴影等命名值，遵循 W3C DTCG 格式 | |
| TERM-017 | 阶段 | Phase | 流程中的一个步骤，声明进入规则、退出规则、可写产物路径；内置需求、架构、规划、实现，项目可新增 | |
| TERM-018 | 验收用例 | AcceptanceCase | 验收标准下的一个具体测试情形，分正常（N）、边界（B）、错误（E） | 测试点 |
| TERM-019 | 测试报告 | TestReport | 测试运行生成的 JUnit XML 或 `go test -json` 输出，是"测试已通过"的唯一证据 | |
| TERM-020 | 核心模块 | CoreModule | 架构声明中标记为核心、必须设置覆盖率阈值的模块 | |
| TERM-021 | 技术债 | DebtItem | 已知但暂不处理的问题，编号 DEBT-n，登记在技术债清单中 | |
| TERM-022 | 扩展点 | ExtensionPoint | 架构中为某个扩展场景预留的位置，编号 EXT-n，声明承载接口、扩展路径、封闭模块 | 插槽 |
| TERM-023 | 扩展场景 | ExtensionScenario | 以非功能需求形式写出的"未来会新增什么、允许改动哪里"的变更场景 | |
| TERM-024 | 封闭模块 | ClosedModule | 实现某扩展场景时不得修改的模块 | |
| TERM-025 | 规则 | Rule | 一条确定性检查，有唯一编号、违规样本和合规样本；分内置规则和项目自定义规则 | 校验项 |
| TERM-026 | 生成文件 | GeneratedFile | 由 `harness init` 或其他 harness 命令写入项目的配置文件：项目配置、hook 配置、CI 配置、git hook、CODEOWNERS、skill | |
| TERM-027 | 批准单位 | ApprovalUnit | 单独批准、单独失效的内容：一条需求、术语、待澄清项、设计元素、ADR、任务（不含 Status 字段），以及每个产物文件中条目之外的文字（编号为 `<文件路径>#正文`） | |
| TERM-028 | 依赖白名单 | DependencyAllowlist | docs/dependencies.md 中允许引入的第三方依赖表格，每行记录包、生态、license 与引用的 ADR | |
| TERM-029 | 事件日志 | EventLog | `.harness/events.jsonl`，门禁与检查每次执行的结果记录，不提交到仓库 | |
| TERM-030 | 代理文件 | AgentFiles | 一种编程代理写入项目的 hook 配置与 skill 目录，由适配器登记；全部已登记代理的 hook 配置都是保护文件 | |
| TERM-031 | 对比度组合 | ContrastPair | 设计 token 文件中声明的一组前景 token 与背景 token，标明是否大字号，按 WCAG 2.2 AA 检查对比度 | |
| TERM-032 | token 输出格式 | TokenFormat | 由设计 token 生成的一种主题文件格式，如 CSS 变量、Tailwind 主题；每种格式一个生成器 | |
| TERM-033 | 质量场景 | QualityScenario | 以刺激源、环境、响应与度量刻画的可验证非功能需求场景 | 质量描述、非功能文字 |
| TERM-034 | 适应度函数 | FitnessFunction | 对架构质量特征执行持续客观评估的自动化规则或测量命令 | 架构打分、健康分 |
| TERM-035 | 领域事件 | DomainEvent | 由发布方模块发出、供零或多个订阅方异步响应的业务事实，编号 EVT-n | 消息队列项、回调通知 |
| TERM-036 | 变更共现 | TemporalCoupling | 两个模块在 Git 提交或任务历史中频繁同时修改的演进耦合事实 | 隐藏依赖分、代码味道 |
| TERM-037 | 批准预检 | ApprovalPreflight | 在不写入锁文件且不要求交互终端的前提下，按真实批准校验管线试算待批单位、上游链、违规项与批次校验码的只读检查 | |
| TERM-038 | 产物归档 | ArtifactArchive | 将已完成版本的历史任务与进度迁移至只读归档目录，保留编号唯一性追溯同时保持活跃产物紧凑的机制 | |
| TERM-039 | 环境诊断 | DoctorCheck | 对项目 Git 钩子、配置文件、工具链可执行性与代理钩子一致性的只读就绪检查 | |
| TERM-040 | 无用代码审计 | PruneAudit | 依据需求、架构与接口追溯关系对孤儿源码、失效锚点、死测试与幽灵依赖的只读候选扫描 | |
| TERM-041 | 文件共现剖析 | ModuleXRay | 针对单个热点模块在提交历史滑动窗口内下钻分析文件级变更频次与文件共现簇的方法 | |
| TERM-042 | 违规基线 | ViolationBaseline | 老工程接入时冻结在受保护基线文件中的只减不增既有违规清单，用于单向棘轮收敛 | |
| TERM-043 | 规格包 | SpecBundle | 从产品工作区导出的离线可移植需求目录包（含需求、UI 规范与已批准产品层单位出处清单），供代码仓导入与同步 | |
| TERM-044 | 契约联邦 | ContractFederation | 多个独立代码仓库通过离线不可变契约快照与可选工作区清单开展跨仓接口事件兼容校验与需求追溯的协作机制 | |
| TERM-045 | 引导批准 | GuidedApproval | 自动扫描全部待批准与失效单位，经全局试算预检消除顺序假阳性后，按拓扑序分批引导人工确认并逐批落盘锁文件的批准方式 | 自动审批、批量免确认 |
| TERM-046 | 回环审批会话 | LoopbackApprovalSession | 由人在交互终端启动、仅监听本机回环地址并受内存随机令牌与终端 4 位一次性 PIN 保护的临时本地网页按序确认会话 | 网页后台服务、免登审批 |
| TERM-047 | 升级清单 | UpgradeManifest | 入库追踪并受写保护的项目资产元数据文件（.harness/manifest.json），记录当前 harness 版本、最低兼容版本与托管文件规范化哈希，用于离线四态升级协调 | 版本缓存 |
| TERM-048 | 平滑升级 | ProjectUpgrade | 在不破坏用户定制与既有批准的前提下，经预演、四态托管资产协调、结构化配置合并、串行幂等状态迁移与事务回滚将已有项目对齐到新版 harness 的离线机制 | 强制重装 |

## 3. 功能需求

### FR-001 项目初始化
- Status: Active
- Release: 1
- Priority: P0

在目标项目中一条命令生成 harness 所需的全部骨架：产物模板、hook 配置、skill、rule、所选语言的语言配置包。

- AC-001-1: `harness init --lang <语言列表>` 在空目录执行后，`harness check` 全部通过（骨架本身合法）。
  - AC-001-1/N1: 空目录执行 `harness init --lang go`，随后 `harness check` 退出码 0
  - AC-001-1/B1: `--lang` 同时指定 5 种语言，生成 5 套语言配置包，`harness check` 退出码 0
  - AC-001-1/E1: `--lang` 含不支持的语言名，退出码非 0，输出支持的语言列表，目录中不留下任何文件
- AC-001-2: 在已有 harness 骨架的目录重复执行时不覆盖用户已修改的文件，并列出跳过的文件。
  - AC-001-2/N1: 已 init 的目录中修改了 PRD.md，再次 init，PRD.md 内容不变，输出中列出 PRD.md 为跳过
  - AC-001-2/B1: 已 init 的目录中删除了一个模板文件，再次 init，只补回被删除的文件
  - AC-001-2/E1: 目标目录不可写时，退出码非 0，报告不可写的路径

### FR-002 需求澄清
- Status: Active
- Release: 1
- Priority: P0

提供需求澄清 skill，与开发或产品人员多轮对话直到需求清晰，结果写入 PRD。

- AC-002-1: 每轮最多提出 5 个问题，问题与答案追加到 PRD 的"澄清记录"章节，每轮一个标题（日期 + 轮次）。
  - AC-002-1/N1: 澄清记录中某一轮下有 5 条问答，`harness check prd` 通过
  - AC-002-1/B1: 某一轮下有 6 条问答，失败并指出该轮标题
  - AC-002-1/E1: 澄清记录中的问答不在任何轮次标题下，或标题缺少日期，失败
- AC-002-2: 无法当场确认的问题登记为待澄清项（OQ-n）。存在 Open 状态的待澄清项时，`harness check prd` 拒绝 PRD 状态为 Approved。
  - AC-002-2/N1: 全部待澄清项为 Closed 且带 Resolution，PRD 为 Approved，检查通过
  - AC-002-2/B1: 最后一个 Open 的待澄清项改为 Closed 后，同一 PRD 的 Approved 状态由失败变为通过
  - AC-002-2/E1: 存在 1 个 Open 的待澄清项且 PRD 为 Approved，失败并列出该 OQ
  - AC-002-2/E2: 待澄清项为 Closed 但没有 Resolution 字段，失败
- AC-002-3: PRD 必须包含功能需求、非功能需求、统一语言三个章节，缺一则检查失败。
  - AC-002-3/N1: 三个章节齐全，检查通过
  - AC-002-3/E1: 缺少统一语言章节，失败并指出缺失的章节名
  - AC-002-3/B1: 非功能需求章节存在但没有任何 NFR 条目，失败

### FR-003 PRD 结构校验
- Status: Active
- Release: 1
- Priority: P0

`harness check prd` 确定性校验 PRD 结构。

- AC-003-1: FR/NFR/TERM/OQ/CHG 编号唯一、格式合法。
  - AC-003-1/N1: 全部编号唯一且格式合法，通过
  - AC-003-1/E1: 两条需求都使用 FR-003，失败并给出两处行号
  - AC-003-1/E2: 编号写成 FR-3 或 FR003，失败并给出合法格式
  - AC-003-1/B1: 编号到达 FR-999 后新增 FR-1000，格式仍判为合法
- AC-003-2: 每条需求有 Status（Active / Removed）和 Priority（P0/P1/P2）字段，Active 需求至少有一条验收标准。
  - AC-003-2/N1: 需求有 Status、Priority 和 1 条验收标准，通过
  - AC-003-2/E1: 缺少 Priority 字段，失败
  - AC-003-2/E2: Status 取值为 Done，失败并列出合法取值
  - AC-003-2/B1: Removed 需求没有验收标准，通过
  - AC-003-2/E3: Active 需求没有验收标准，失败
- AC-003-3: Removed 的需求编号保留在文档中，不允许被新需求复用。
  - AC-003-3/N1: FR-005 标记 Removed 后仍保留在文档中，通过
  - AC-003-3/E1: 锁文件中存在的 FR-005 从文档中消失，失败
  - AC-003-3/E2: FR-005 已 Removed，又新增一条编号 FR-005 的 Active 需求，失败
- AC-003-4: PRD 可拆分：`docs/PRD.md` 为索引，包含背景、统一语言、非功能需求、待澄清项、澄清记录、变更日志；功能需求可分散在 `docs/prd/<领域>.md`。所有文件中的编号全局唯一。
  - AC-003-4/N1: FR 分布在 `docs/prd/a.md` 和 `docs/prd/b.md`，编号不重复，通过
  - AC-003-4/B1: 没有 `docs/prd/` 目录，全部 FR 在 PRD.md 中，通过
  - AC-003-4/E1: `docs/prd/a.md` 与 PRD.md 中都定义 FR-010，失败并给出两个文件位置
  - AC-003-4/E2: `docs/prd/a.md` 中定义了统一语言章节，失败（统一语言只能在索引中）
- AC-003-5: 每条需求有 Release 字段（正整数）；PRD 头部声明 Current-Release。追溯、任务、测试类的覆盖检查只针对 Release 不大于 Current-Release 的需求。
  - AC-003-5/N1: Current-Release 为 1，Release 2 的 FR 没有设计覆盖，追溯检查通过
  - AC-003-5/B1: Current-Release 由 1 改为 2 后，同一份产物中 Release 2 的未覆盖 FR 开始报告失败
  - AC-003-5/E1: 需求缺少 Release 字段，失败
  - AC-003-5/E2: PRD 头部缺少 Current-Release，失败
- AC-003-6: 新需求可用 `Replaces` 字段声明它取代的需求或验收标准，被取代的需求用 `Replaced-By` 字段指回取代者。取代者的 Release 不大于 Current-Release 时，被取代的条目按 Removed 判定（不再要求覆盖，引用它的设计与任务由 trace.03 报告）；在此之前被取代的条目照常有效，取代者不在覆盖检查范围内。
  - AC-003-6/N1: FR-048 为 Release 2 且 `Replaces: FR-045`，FR-045 有 `Replaced-By: FR-048`，Current-Release 为 1 时 FR-045 照常要求覆盖，检查通过
  - AC-003-6/B1: Current-Release 改为 2 后，FR-045 不再要求覆盖，覆盖它的模块被 trace.03 报告引用了已取代的需求
  - AC-003-6/N2: `Replaces` 引用一条验收标准 AC-037-3，Current-Release 达到取代者的 Release 后，AC-037-3 的用例不再要求测试覆盖
  - AC-003-6/E1: FR-045 有 `Replaced-By: FR-048`，但 FR-048 的 `Replaces` 不含 FR-045，失败
  - AC-003-6/E2: 被取代需求的 Release 不小于取代者的 Release，失败
  - AC-003-6/E3: `Replaces` 引用不存在的编号，失败


### FR-004 需求变更追踪
- Status: Active
- Release: 1
- Priority: P0

需求的新增、修改、删除都必须在 PRD 变更日志中登记，由锁文件做确定性比对。

- AC-004-1: 某条需求的内容哈希与锁文件不一致，且变更日志中没有引用该需求的新 CHG 条目时，检查失败。
  - AC-004-1/N1: 修改 FR-002 描述并新增引用 FR-002 的 CHG 条目，执行 `harness lock` 前检查通过
  - AC-004-1/E1: 修改 FR-002 描述但没有新 CHG 条目，失败并指出 FR-002
  - AC-004-1/B1: 只修改需求标题后的空白字符，哈希不变（规范化后计算），检查通过
  - AC-004-1/E2: 新 CHG 条目引用的是 FR-003 而改动的是 FR-002，失败
- AC-004-2: CHG 条目声明的动作（新增/修改/删除）必须与实际差异一致，例如声明"修改 FR-n"但 FR-n 实际被删除时失败。
  - AC-004-2/N1: CHG 声明新增 FR-020，FR-020 是锁文件中不存在的新需求，通过
  - AC-004-2/E1: CHG 声明修改 FR-003，FR-003 实际被改为 Removed，失败并提示应为删除
  - AC-004-2/E2: CHG 声明删除 FR-004，FR-004 内容未变，失败
  - AC-004-2/B1: 一个 CHG 编号下多行分别声明新增和修改不同需求，各自与差异一致，通过
- AC-004-3: `harness lock` 在检查通过后更新锁文件；锁文件纳入版本控制。依赖白名单的规则（pkg.01 ~ pkg.03）不参与 lock 的检查，只在 `harness check` 中运行。
  - AC-004-3/N1: 检查通过后执行 `harness lock`，锁文件更新为当前哈希
  - AC-004-3/E1: 检查未通过时执行 `harness lock`，退出码非 0，锁文件不变
  - AC-004-3/B1: 没有锁文件的新项目首次执行 `harness lock`，生成锁文件
  - AC-004-3/B2: 依赖白名单新增一行后尚未运行 `harness audit deps`，执行 `harness lock` 照常更新锁文件，`harness check` 仍报告该包未审计

### FR-005 统一语言一致性
- Status: Active
- Release: 1
- Priority: P1

- AC-005-1: 受检产物（PRD、架构声明、详细设计、任务列表）中出现术语表"禁用别名"列的词时报告违规，给出文件和行号。
  - AC-005-1/N1: 受检产物中没有禁用别名，通过
  - AC-005-1/E1: 任务列表第 12 行出现禁用别名 `工单`，失败并给出文件和行号
  - AC-005-1/B1: 禁用别名只出现在代码格式中，不报告
  - AC-005-1/B2: 禁用别名出现在统一语言表格本身的"禁用别名"列，不报告
- AC-005-2: 架构声明中标注为领域概念的名称必须能在术语表"代码名"列中找到。
  - AC-005-2/N1: 架构声明中标注为领域概念的 `Order` 在术语表代码名列中存在，通过
  - AC-005-2/E1: 标注为领域概念的 `Ticket` 不在术语表中，失败
  - AC-005-2/B1: 未标注为领域概念的技术名称（如 `HttpServer`）不在术语表中，不报告

### FR-006 架构设计产物
- Status: Active
- Release: 1
- Priority: P0

提供架构设计 skill，产出宏观到微观三层设计：模块划分与依赖（概要）、模块接口定义（接口）、跨模块调用流程与模块内部设计（详细）。

- AC-006-1: 架构声明文件中每个模块有编号、名称、代码路径范围、允许依赖的模块列表、对外接口列表、覆盖的需求列表。
  - AC-006-1/N1: 模块含全部必填字段，通过
  - AC-006-1/E1: 模块缺少代码路径范围，失败并指出模块编号和字段
  - AC-006-1/B1: 允许依赖列表为空列表，通过（叶子模块）
  - AC-006-1/E2: 两个模块的代码路径范围重叠，失败
- AC-006-2: 每个接口有编号、所属模块、签名定义。
  - AC-006-2/N1: 接口含编号、所属模块、签名，通过
  - AC-006-2/E1: 接口的所属模块不存在，失败
  - AC-006-2/E2: 接口缺少签名，失败
- AC-006-3: 每个调用流程有编号、参与的接口序列、覆盖的需求。
  - AC-006-3/N1: 调用流程含编号、2 步接口序列、覆盖需求，通过
  - AC-006-3/B1: 调用流程只有 1 步，通过
  - AC-006-3/E1: 调用流程的接口序列为空，失败
- AC-006-4: 声明的模块依赖图中存在环时检查失败。
  - AC-006-4/N1: 依赖图无环，通过
  - AC-006-4/E1: A→B→C→A 三模块环，失败并输出环路径
  - AC-006-4/B1: 模块声明依赖自己，判为环并失败
- AC-006-5: 调用流程中每一步从模块 A 调用接口 IF-n 时，IF-n 必须存在，且其所属模块必须在 A 的允许依赖列表中，否则失败。
  - AC-006-5/N1: FLOW 中 MOD-1 调用 IF-2，IF-2 属于 MOD-2，MOD-2 在 MOD-1 允许依赖中，通过
  - AC-006-5/E1: 调用的 IF-9 不存在，失败
  - AC-006-5/E2: IF-2 所属模块不在调用方允许依赖中，失败并给出流程编号和步骤序号
  - AC-006-5/B1: 模块调用自身的接口，不要求自身在允许依赖中，通过

### FR-007 需求到设计的追溯
- Status: Active
- Release: 1
- Priority: P0

`harness check trace` 确定性检查需求与设计元素的对应关系，不使用大模型。

- AC-007-1: 每条 Active 的 FR 至少被一个设计元素覆盖，否则失败并列出未覆盖的 FR。
  - AC-007-1/N1: 每条 Release≤当前的 Active FR 都被至少一个设计元素覆盖，通过
  - AC-007-1/E1: FR-003 未被任何设计元素覆盖，失败并列出 FR-003
  - AC-007-1/B1: FR-003 只被一个状态为 Superseded 的 ADR 覆盖，判为未覆盖并失败
  - AC-007-1/B2: Removed 的 FR 未被覆盖，不报告
- AC-007-2: 每个设计元素至少引用一条需求或一条 ADR，否则报告为孤儿。
  - AC-007-2/N1: 每个设计元素引用至少一条需求或 ADR，通过
  - AC-007-2/E1: 模块 MOD-4 不引用任何需求或 ADR，报告孤儿并失败
- AC-007-3: 任何引用指向不存在或已 Removed 的编号时失败。
  - AC-007-3/N1: 全部引用指向存在且 Active 的编号，通过
  - AC-007-3/E1: 设计元素引用不存在的 FR-099，失败
  - AC-007-3/E2: 设计元素引用已 Removed 的 FR-005，失败
  - AC-007-3/B1: 引用 Superseded 的 ADR，失败并提示改为引用取代它的 ADR
- AC-007-4: 可输出覆盖矩阵（需求 × 设计元素），支持 Markdown 和 JSON。
  - AC-007-4/N1: `harness trace --format md` 输出需求 × 设计元素矩阵，行数等于纳入范围的需求数
  - AC-007-4/N2: `--format json` 输出可被 JSON 解析，内容与 Markdown 一致
  - AC-007-4/B1: 没有任何设计元素时输出空矩阵且不报错
  - AC-007-4/E1: `--format xml` 退出码非 0 并列出支持的格式
- AC-007-5: Status 为 Removed 的设计元素与 Superseded 的 ADR 是历史记录：不检查它们自身的必填字段与引用，也不要求它们覆盖需求；仍有效的设计元素引用它们时按 AC-007-3 失败，ADR 除外：ADR 记录当时的决定，其 Relates 中的编号只要求存在（与 AC-030-3 一致）；任务的文件范围落在 Removed 模块的 Paths 内时，视为落在该模块内。Done 的任务同样是历史记录，其文件范围与调用流程不随设计的后续修改重新检查。
  - AC-007-5/N1: 状态为 Removed 的模块 Covers 为空、Depends 引用已被取代的需求，不报告
  - AC-007-5/E1: Active 的模块在 Depends 中引用 Removed 的模块，失败
  - AC-007-5/B1: 删除 Removed 模块代码的任务，文件范围是该模块的 Paths，通过
  - AC-007-5/B2: Done 的任务引用的流程后来去掉了它涉及的模块，不报告；同样的 Todo 任务失败
  - AC-007-5/B3: Proposed 的 ADR 在 Relates 中引用它决定删除的扩展点（Status 为 Removed），通过；引用不存在的编号，失败

### FR-008 模块依赖约束
- Status: Active
- Release: 3
- Priority: P0
- Replaces: FR-053

`harness check deps` 校验代码的实际依赖是否符合架构声明。

- AC-008-1: 代码中从模块 A 到模块 B 的引用，若 B 不在 A 的允许依赖列表中，报告违规，给出文件和行号。
  - AC-008-1/N1: Go、TypeScript、Python、Java、C++ 各有一个从 MOD-02 到 MOD-01 的引用，MOD-01 在 MOD-02 的 Depends 中，通过
  - AC-008-1/E1: TypeScript 文件 `import { a } from "../mod1/a"` 从 MOD-02 引用 MOD-01，MOD-01 不在 Depends 中，失败并给出文件与行号
  - AC-008-1/E2: Python 文件 `from mod1.a import f` 从 MOD-02 引用 MOD-01，MOD-01 不在 Depends 中，失败并给出文件与行号
  - AC-008-1/E3: Java 文件 `import com.acme.mod1.A;` 与 C++ 文件 `#include "mod1/a.h"` 跨模块引用未声明的模块，各报告一处违规
  - AC-008-1/B1: 模块内部引用、标准库与第三方包（`import React from "react"`、`import os`、`#include <vector>`），通过
  - AC-008-1/B2: 测试文件中跨模块的引用，通过
  - AC-008-1/B3: TypeScript 的 `paths` 别名 `@app/x`、Python 的动态 `importlib.import_module(name)`，按第三方处理，通过
- AC-008-2: 不属于任何模块路径范围的源文件报告为未归属文件。
  - AC-008-2/N1: 全部源文件都属于某个模块，通过
  - AC-008-2/E1: sourcePaths 内的 `src/x/y.py` 不在任何模块的路径内，失败并列出该文件
  - AC-008-2/B1: sourcePaths 之外的 `scripts/a.ts` 不属于任何模块，通过
  - AC-008-2/B2: 名为 `ci.yaml` 的 YAML 文件不属于任何模块，不算源文件，通过
- AC-008-3: 支持 TypeScript/JavaScript、Python、Go、Java/Kotlin、C/C++。
  - AC-008-3/N1: 同一项目中五种语言的源文件，`harness check deps` 对每种语言都报告依赖违规
  - AC-008-3/B1: `.kt` 与 `.java`、`.js` 与 `.ts`、`.h` 与 `.cpp` 按同一种语言的规则解析
- AC-008-4: 声明的允许依赖在代码中从未被使用时，报告为过时声明并失败。
  - AC-008-4/N1: 声明的依赖都被使用，通过
  - AC-008-4/E1: MOD-02 声明依赖 MOD-03，其 Python 代码从未引用 MOD-03，失败
  - AC-008-4/B1: 对 MOD-03 的引用只出现在测试文件中，仍报告为过时声明

### FR-009 接口变更通知
- Status: Active
- Release: 3
- Priority: P0
- Replaces: FR-052

接口变更必须被显式登记，并告知受影响的模块。

- AC-009-1: 接口签名的哈希与锁文件不一致，且没有引用该接口的 CHG 条目或 ADR 时，检查失败。
  - AC-009-1/N1: 修改 IF-001 的签名并登记引用 IF-001 的新 CHG，通过
  - AC-009-1/E1: 修改 IF-001 的签名且没有 CHG 或 ADR，失败
  - AC-009-1/B1: 新增一条 Relates 含 IF-001 的 ADR 而没有 CHG，通过
- AC-009-2: 检查输出依赖该接口所属模块的全部模块及其负责人，作为通知清单。
  - AC-009-2/N1: 修改 IF-001 的签名且没有 CHG，失败信息列出依赖 MOD-01 的模块及其 Owner
  - AC-009-2/B1: 下游模块没有 Owner，失败信息中该模块标注"无负责人"
- AC-009-3: 破坏性变更（删除接口、修改签名）在 CHG 条目中必须标注 Breaking。
  - AC-009-3/N1: 修改签名的 CHG 标注 Breaking，通过
  - AC-009-3/E1: 修改签名的 CHG 没有标注 Breaking，失败
  - AC-009-3/E2: 删除接口的 CHG 没有标注 Breaking，失败
  - AC-009-3/B1: 新增接口 IF-009 并登记未标注 Breaking 的 CHG，通过
- AC-009-4: 接口签名有两个来源：详细设计中手写的签名（意图），以及从代码或契约文件提取的快照（事实）。两者不一致时检查失败。
  - AC-009-4/N1: 设计签名与快照签名一致，通过
  - AC-009-4/E1: TypeScript 函数多了一个参数，失败并给出设计签名与代码签名
  - AC-009-4/B1: 两边只有空白与注释不同，通过
- AC-009-5: 代码中用 `harness:IF-n` 注释标记接口实现处；锚点缺失、重复或不在所属模块路径范围内时检查失败。
  - AC-009-5/N1: IF-001 属于 MOD-01，其 Python 实现位于 MOD-01 路径内并带 `# harness:IF-001`，通过
  - AC-009-5/E1: 设计中有 IF-002，代码中没有它的锚点，失败并列出 IF-002
  - AC-009-5/E2: IF-001 在 Go 与 TypeScript 文件中各有一个锚点，失败并给出两处位置
  - AC-009-5/E3: IF-001 的锚点位于 MOD-02 的路径内，失败
- AC-009-6: `harness codeowners` 根据架构声明中模块的负责人生成 CODEOWNERS；接口所在文件的 owner 包含该接口所有下游模块的负责人，配合代码托管平台的分支保护强制审批。
  - AC-009-6/N1: MOD-01 的 Owner 为 `@a`，MOD-02 的 Owner 为 `@b` 且依赖 MOD-01；`harness codeowners` 生成的文件中 MOD-01 的路径归 `@a`，IF-001 锚点所在文件归 `@a @b`
  - AC-009-6/E1: 已有的 CODEOWNERS 不是 harness 生成的，不覆盖并失败
  - AC-009-6/B1: 没有任何模块声明 Owner，生成的文件只有生成标记行并输出提示
  - AC-009-6/B2: 连续生成两次，文件逐字节一致

### FR-018 接口快照提取
- Status: Active
- Release: 3
- Priority: P1
- Replaces: FR-052

从代码或契约文件提取接口签名快照，提交到仓库，作为 FR-009 的"事实"来源。

- AC-018-1: 支持 OpenAPI、protobuf 契约文件，以及 TypeScript/JavaScript、Python、Go、Java/Kotlin、C/C++ 源码中带 `harness:IF-n` 锚点的声明。
  - AC-018-1/N1: TypeScript、Python、Java、C++ 各有一个带锚点的函数，`harness snapshot` 写入四个接口的签名
  - AC-018-1/N2: `.proto` 文件中带锚点的 rpc 与 `openapi.yaml` 中带 `x-harness-interface` 的 operation 写入快照
  - AC-018-1/E1: 锚点后不是声明（空行后接语句），失败并给出锚点位置
  - AC-018-1/B1: 名为 `config.yaml` 的文件中出现 `x-harness-interface`，不是契约文件，不提取
- AC-018-2: 快照为规范化文本，同一份代码多次提取结果逐字节一致。
  - AC-018-2/N1: 连续提取两次，快照逐字节一致
  - AC-018-2/B1: 只改函数体、注释与 OpenAPI operation 的注释，快照不变

### FR-010 架构决策记录
- Status: Active
- Release: 1
- Priority: P1

- AC-010-1: 每条 ADR 有编号、标题、状态（Proposed / Accepted / Superseded）、背景、决策、后果、关联的需求或设计元素。
  - AC-010-1/N1: ADR 含全部必填字段，通过
  - AC-010-1/E1: 缺少后果字段，失败
  - AC-010-1/E2: 状态取值为 Done，失败
- AC-010-2: Superseded 的 ADR 必须指向取代它的 ADR，被指向的 ADR 必须存在。
  - AC-010-2/N1: ADR-2 为 Superseded 且指向存在的 ADR-5，通过
  - AC-010-2/E1: ADR-2 为 Superseded 但没有指向，失败
  - AC-010-2/E2: 指向不存在的 ADR-9，失败
  - AC-010-2/B1: ADR-2 与 ADR-5 互相指向对方为取代者，判为环并失败
- AC-010-3: 架构声明中模块的增删、允许依赖的变化、扩展点的变化，都必须在同一提交中由一条 ADR 引用，否则失败。
  - AC-010-3/N1: 提交新增一个模块，同一提交新增或修改了引用该模块的 ADR，通过
  - AC-010-3/E1: 提交给 MOD-1 增加允许依赖 MOD-3，同一提交没有 ADR 引用，失败
  - AC-010-3/B1: 提交只修改模块描述文字，不要求 ADR，通过

### FR-011 任务规划
- Status: Active
- Release: 1
- Priority: P0

提供任务规划 skill，根据需求和设计系统性生成任务列表；`harness check tasks` 校验任务与需求、设计的对应关系。

- AC-011-1: 每个任务有编号、标题、状态（Todo / InProgress / Done / Blocked）、关联需求（≥1，可以是 FR、NFR 或验收标准 AC）、关联设计元素（≥1）、文件范围、前置任务。
  - AC-011-1/N1: 任务含全部必填字段，通过
  - AC-011-1/N2: 任务关联需求为 `FR-002, AC-011-5`，通过
  - AC-011-1/E1: 任务没有关联设计元素，失败
  - AC-011-1/E2: 任务状态为 Doing，失败并列出合法状态
  - AC-011-1/B1: 前置任务列表为空，通过
  - AC-011-1/E3: 任务关联 `AC-011-9`，该验收标准不存在，失败
- AC-011-2: 每条 Active 的 FR 被任务覆盖：有任务直接关联该 FR，或该 FR 的每条 Active 验收标准都被某个任务关联（项目处于规划及之后阶段时）。
  - AC-011-2/N1: 每条纳入范围的 Active FR 至少被一个任务关联，通过
  - AC-011-2/E1: FR-007 未被任何任务关联，失败
  - AC-011-2/B1: 项目处于架构阶段（任务列表不存在），不检查此项
  - AC-011-2/B2: FR-011 未被直接关联，但 AC-011-1 ~ AC-011-6 分别被不同任务关联，通过
  - AC-011-2/E2: FR-011 未被直接关联，只有 AC-011-1 ~ AC-011-5 被任务关联，失败并指出 AC-011-6
- AC-011-3: 任务的文件范围必须落在其关联模块的路径范围内。
  - AC-011-3/N1: 任务文件范围 `internal/prd/**` 落在其关联模块路径内，通过
  - AC-011-3/E1: 任务文件范围包含其关联模块之外的 `internal/gate/x.go`，失败
  - AC-011-3/B1: 文件范围与模块路径完全相同，通过
- AC-011-4: 同一时间最多一个 InProgress 任务；两个未完成任务的文件范围重叠且彼此之间没有声明前置依赖时失败。
  - AC-011-4/N1: 只有一个 InProgress 任务，通过
  - AC-011-4/E1: 两个 InProgress 任务，失败
  - AC-011-4/E2: 两个 Todo 任务文件范围重叠且无前置关系，失败并列出重叠的路径
  - AC-011-4/B1: 两个任务范围重叠，但 T-2 声明前置任务 T-1，通过
  - AC-011-4/B2: 重叠的两个任务中一个为 Done，通过
- AC-011-5: 规划 skill 发现需求或设计不清时，先登记待澄清项并回到需求或架构阶段，不生成相应任务。
  - AC-011-5/N1: 规划 skill 文件包含"需求或设计不清时登记待澄清项并停止规划"的指令，静态测试通过
  - AC-011-5/E1: 任务关联的需求存在 Open 的待澄清项时，`harness check tasks` 失败（与 AC-038-3 共用判定）
- AC-011-6: 一个任务的文件范围默认只能落在 1 个模块内；跨模块任务必须引用一个调用流程（FLOW-n），且涉及的模块都在该流程中。
  - AC-011-6/N1: 任务文件范围全部在 1 个模块内，通过
  - AC-011-6/E1: 任务文件范围跨 2 个模块且没有引用 FLOW，失败
  - AC-011-6/B1: 任务跨 2 个模块并引用 FLOW-1，两个模块都在 FLOW-1 中，通过
  - AC-011-6/E2: 任务引用 FLOW-1，但其中一个模块不在 FLOW-1 中，失败
- AC-011-7: 被 Status 不是 Done 的任务引用的元素视为计划中，实现类检查暂不报告：任务 Design 中的接口不报告缺少锚点、签名与快照不一致、缺少单元测试（if.01、if.03、unit.01）；任务 Design 中的模块或其接口所属模块不报告过时的依赖声明（deps.03）；任务 Covers 中的需求或验收标准下的用例不报告缺少通过的集成测试（test.02 与 task.08 的用例部分）。引用它的任务全部 Done 后照常检查。设计先于代码写完并批准时，提交不被尚未实现的部分阻止。
  - AC-011-7/N1: 设计中新增 IF-009，只被 Todo 的 T-5 的 Design 引用，代码中没有锚点与单元测试，通过
  - AC-011-7/E1: T-5 改为 Done 后 IF-009 仍没有锚点，失败
  - AC-011-7/N2: AC-001-1 新增用例 B3，T-5 的 Covers 含 AC-001-1 且为 Todo，Done 的 T-1 也覆盖 AC-001-1；B3 没有集成测试，test.02 与 task.08 都不报告
  - AC-011-7/B1: 设计中 IF-001 的签名已改为新签名，代码未改，IF-001 被 InProgress 的 T-5 引用，if.03 不报告；T-5 改为 Done 后报告
  - AC-011-7/B2: MOD-2 新声明依赖 MOD-3 但代码未 import，Todo 的 T-5 的 Design 含 MOD-2 的接口 IF-004，deps.03 不报告
  - AC-011-7/E2: 没有任何任务引用的 IF-010 缺少锚点，照常失败

### FR-012 编码门禁
- Status: Active
- Release: 1
- Priority: P0

通过 Claude Code hook 硬拦截不符合流程的代码修改。

- AC-012-1: 没有 InProgress 任务时，对源代码路径的写操作（Edit、Write、Bash 写文件）被拒绝，并告知原因。
  - AC-012-1/N1: 存在 InProgress 任务，写入其范围内的源文件，门禁放行
  - AC-012-1/E1: 没有 InProgress 任务时 Edit 源文件，门禁拒绝并说明原因
  - AC-012-1/E2: 没有 InProgress 任务时 Bash 执行 `echo x > src/a.go`，门禁拒绝
  - AC-012-1/B1: 没有 InProgress 任务时写入产物文件 `docs/PRD.md`，门禁放行
- AC-012-2: 写入路径不在当前 InProgress 任务的文件范围内时被拒绝。Bash 命令的写入目标含变量、无法静态判定时，不以其他操作数代替，由命令后比对按实际改动判定。
  - AC-012-2/N1: 写入路径在 InProgress 任务文件范围内，放行
  - AC-012-2/E1: 写入路径在范围外，拒绝并给出任务的文件范围
  - AC-012-2/B1: 写入路径通过 `..` 或符号链接解析后落在范围外，拒绝
  - AC-012-2/E2: Bash 命令 `sed -i` 修改范围外文件，拒绝
  - AC-012-2/B2: Bash 命令 `cp harness.json "$D"/` 的目标含变量，不把来源 `harness.json` 当作写入目标，执行前放行
- AC-012-3: 写入产物文件后自动运行对应的检查，并把结果反馈给代理。
  - AC-012-3/N1: 代理写入 PRD.md 后，门禁运行 `harness check prd` 并把结果反馈给代理
  - AC-012-3/B1: 代理写入非产物文件，不运行产物检查
  - AC-012-3/E1: 写入后检查失败，反馈内容包含规则编号和行号
- AC-012-4: 会话结束前运行全量检查，不通过则阻止结束。
  - AC-012-4/N1: 会话结束时全量检查通过，允许结束
  - AC-012-4/E1: 全量检查失败，阻止结束并反馈失败项
  - AC-012-4/B1: 同一会话连续阻止 3 次（可配置）后第 4 次放行结束，未通过项写入进度文件，下次会话开始时优先注入；任务仍不能标 Done
  - AC-012-4/B2: 连续阻止 2 次后检查通过，正常放行，计数清零
  - AC-012-4/E2: 项目无法加载（如 harness.lock 含合并冲突标记无法解析）时，会话结束同样被阻止并计入连续阻止次数，上限取默认的 3 次；达到上限后放行，加载错误写入进度文件"未完成"段
- AC-012-5: 门禁判定逻辑与代理无关，通过代理适配器接入；本 Release 提供 Claude Code 适配器。
  - AC-012-5/N1: Claude Code 适配器把 PreToolUse 输入转换为门禁请求，门禁判定结果转换为 deny 输出
  - AC-012-5/E1: 适配器收到无法解析的输入时，判定为拒绝（失败即阻断）

### FR-013 提交粒度
- Status: Active
- Release: 1
- Priority: P1

两个不相关的改动必须拆开提交。

- AC-013-1: 每个提交信息带 `Task: T-n` 尾注；一个提交只能对应一个任务。
  - AC-013-1/N1: 提交信息含 `Task: T-3`，通过
  - AC-013-1/E1: 提交信息没有 Task 尾注，commit-msg hook 拒绝
  - AC-013-1/E2: 提交信息含两个 Task 尾注，拒绝
  - AC-013-1/E3: Task 尾注引用不存在的 T-99，拒绝
- AC-013-2: 提交中改动的文件必须都在该任务的文件范围内（产物文件和生成文件除外）。
  - AC-013-2/N1: 提交改动文件都在 T-3 文件范围内，通过
  - AC-013-2/B1: 提交同时改动范围内源文件和 `docs/tasks.md`，通过（产物文件除外）
  - AC-013-2/B2: 提交同时改动范围内源文件和 `harness.json`，通过（生成文件除外）
  - AC-013-2/E1: 提交含范围外的源文件，失败并列出该文件
- AC-013-3: `harness init` 安装本地 commit-msg 和 pre-commit git hook；`harness check commits <范围>` 供 CI 兜底，防止 `--no-verify` 绕过。钩子只调用不带规则列表的子命令（pre-commit 调用 `harness check pre-commit`，所查规则由当前 harness 决定），harness 升级后钩子不必更新。`harness init` 遇到 harness 生成的旧版钩子（第二行以 `# 由 harness init 生成` 开头、内容与当前不同）时替换；去掉了这一标记的钩子视为人改过，跳过。
  - AC-013-3/N1: `harness init` 后 `.git/hooks/commit-msg` 与 `pre-commit` 存在并调用 harness
  - AC-013-3/N2: `harness check commits origin/main..HEAD` 对每个提交执行 AC-013-1/2/4 的检查
  - AC-013-3/E1: 用 `--no-verify` 提交的违规提交，被 `harness check commits` 发现并失败
  - AC-013-3/B1: 非 git 仓库中执行 init，跳过 git hook 安装并输出提示
  - AC-013-3/N3: `harness check pre-commit` 运行提交前适用的产物规则（prd、term、arch.01 ~ arch.04、trace、adr、debt、task、approve），产物有违规时失败
  - AC-013-3/B2: `.git/hooks/pre-commit` 是旧版生成的钩子（调用带规则列表的 `harness check`），init 后替换为调用 `harness check pre-commit` 的钩子
  - AC-013-3/B3: 去掉了生成标记的 pre-commit 钩子，init 不覆盖并列为跳过
- AC-013-4: 单个提交改动的行数（新增加删除，不含产物文件和生成文件）超过配置上限（默认 400）时失败。
  - AC-013-4/N1: 提交改动 400 行，通过
  - AC-013-4/E1: 提交改动 401 行，失败并给出行数和上限
  - AC-013-4/B1: 提交改动 1000 行，其中 900 行在产物文件和生成文件中，通过
- AC-013-5: 只改动产物文件（`docs/` 下）与锁文件的提交，可以用一个 `Change: CHG-n` 尾注代替 Task 尾注，引用变更日志中存在的变更；用于尚未拆出任务的需求澄清与变更。
  - AC-013-5/N1: 提交只改 `docs/PRD.md` 与 `harness.lock`，提交信息含 `Change: CHG-018` 且变更日志中有 CHG-018，通过
  - AC-013-5/E1: 带 Change 尾注的提交改动了 `internal/core/core.go`，拒绝并列出该文件
  - AC-013-5/E2: Change 尾注引用变更日志中不存在的 CHG-099，拒绝
  - AC-013-5/E3: 提交信息同时含 Task 与 Change 尾注，拒绝
  - AC-013-5/B1: 提交信息含两个 Change 尾注，拒绝

### FR-014 语言配置包
- Status: Active
- Release: 2
- Priority: P0

为每种支持的语言提供格式化、静态检查、编码规范配置，`harness check lint` 统一调用。默认工具：

| 语言 | 格式化检查 | 静态检查 |
|---|---|---|
| Go | `gofmt -l` | `go vet ./...` |
| TypeScript/JavaScript | `prettier --check` | `eslint` |
| Python | `ruff format --check` | `ruff check` |
| Java | `google-java-format --dry-run --set-exit-if-changed` | `pmd check` |
| Kotlin | `ktlint` | `ktlint` |
| C/C++ | `clang-format --dry-run -Werror` | `clang-tidy` |
| Rust（Release 7） | `cargo fmt --check` | `cargo clippy` |
| Swift（Release 9） | `swift format lint --strict` | `swiftlint lint --strict` |
| C#（Release 9） | `dotnet format --verify-no-changes` | `dotnet build -warnaserror` |

- AC-014-1: 支持 TypeScript/JavaScript、Python、Go、Java/Kotlin、C/C++，Release 7 起支持 Rust（FR-059），Release 9 起支持 Swift（FR-062）与 C#（FR-063）。每种语言的配置包声明源码路径、测试命令、格式化检查与静态检查命令；各语言另提供 import 语句的识别，供 FR-050、FR-008 使用。
  - AC-014-1/N1: `harness init --lang go,python` 生成的项目配置包含两种语言的格式化与静态检查命令
  - AC-014-1/E1: `harness init --lang cobol`，退出码非 0 并列出支持的语言
- AC-014-2: 语言工具缺失时给出安装提示并失败，不静默跳过。
  - AC-014-2/N1: 工具齐全且代码合规，`harness check lint` 通过
  - AC-014-2/E1: Python 项目未安装 ruff，`harness check lint` 失败并给出 ruff 的安装命令
  - AC-014-2/B1: 项目把 Python 的静态检查改为 `flake8` 且未安装，提示安装的是 flake8 而不是 ruff
- AC-014-3: 项目配置可按语言覆盖格式化检查与静态检查命令，Release 8 起还可设置测试命令、工作目录与 CI runner（AC-061-1）；未覆盖的使用默认工具。
  - AC-014-3/N1: Go 项目未覆盖时，`harness check lint` 运行 `gofmt -l` 与 `go vet ./...`
  - AC-014-3/N2: 项目把 Go 的静态检查改为 `staticcheck ./...`，lint 运行 staticcheck 而不运行 go vet
  - AC-014-3/E1: 覆盖配置中出现项目未声明的语言，`harness check` 失败
- AC-014-4: `harness check lint` 运行各语言的格式化检查与静态检查，把发现的问题（文件、行号、工具、消息）与生成时源码的内容哈希写入 `.harness/reports/lint.json`；有问题时退出码非 0。`.harness/` 下的文件（门禁的命令前快照等运行时副本）不检查、不报告。
  - AC-014-4/N1: 一个未格式化的 Go 文件，报告中列出该文件与工具 gofmt
  - AC-014-4/N2: `go vet` 发现的问题带文件与行号写入报告
  - AC-014-4/B1: 项目声明了 Python 但没有 Python 源文件，不运行 Python 工具，通过
  - AC-014-4/B2: `.harness/snap/s1/files/` 中有一个未格式化的 Go 文件副本，其余源文件已格式化，通过且报告中没有该副本
- AC-014-5: 全量检查（任务完成定义、会话结束检查）读取 lint 报告，不运行外部工具：报告缺失、报告中的源码哈希与当前源码不一致（报告过期）、或报告含问题时失败。
  - AC-014-5/N1: 报告与当前源码一致且没有问题，通过
  - AC-014-5/E1: 报告含问题，失败并给出文件与行号
  - AC-014-5/E2: 没有 lint 报告，失败并提示运行 `harness check lint`
  - AC-014-5/B1: 生成报告后又改动了源码，报告过期，失败
- AC-014-6: `harness init` 在缺失时生成各工具的配置文件（如 `.prettierrc`、`ruff.toml`、`.clang-format`），已有的不覆盖；这些文件归项目所有，不是生成文件，不受 cfg.02 校验。
  - AC-014-6/N1: 空目录中 `harness init --lang python` 生成 `ruff.toml`
  - AC-014-6/B1: 已有 `ruff.toml` 时 init 不改动它，内容逐字节不变
  - AC-014-6/B2: 修改生成的 `ruff.toml` 后 `harness check` 不报告 cfg.02
- AC-014-7: `harness init` 生成的 CI 配置在 `harness check` 之前运行 `harness check lint`。
  - AC-014-7/N1: 生成的 GitHub Actions 配置中 lint 步骤位于 `harness check` 之前
  - AC-014-7/B1: 生成的 GitLab CI 配置同样包含 lint 步骤

### FR-015 UI 设计规范
- Status: Active
- Release: 6
- Priority: P1

提供 UI 规范 skill，产出设计规范和设计 token；`harness ui build` 由设计 token 生成 CSS 变量与 Tailwind 主题；`harness check ui` 禁止使用规范外的颜色和样式。项目中存在 `design/tokens.json` 时 ui 检查才运行，没有界面的项目不受影响。

- AC-015-1: 设计 token 以 W3C DTCG 格式存放于 `design/tokens.json`。`harness ui build` 由它生成 CSS 变量文件 `design/tokens.css` 与 Tailwind 主题文件 `design/tailwind.theme.js`，别名 token 解析为被引用 token 的值；这两个文件是生成文件，内容与重新生成的不一致时 `harness check ui` 失败。token 文件不符合 DTCG（缺少 `$value`、`$type` 不受支持、别名引用不存在的 token）时失败并给出 token 路径。
  - AC-015-1/N1: token 文件含颜色、字号、间距、圆角、阴影，`harness ui build` 生成两个文件，`harness check ui` 通过
  - AC-015-1/E1: 别名 `{color.missing}` 引用不存在的 token，失败并给出 token 路径
  - AC-015-1/E2: 手改生成的 `design/tokens.css`，`harness check ui` 报告它与重新生成的内容不一致
  - AC-015-1/B1: 项目没有 `design/tokens.json`，ui 检查不运行，不报告任何违规
  - AC-015-1/B2: 别名 token 的 CSS 变量与 Tailwind 主题取被引用 token 的值
- AC-015-2: 扫描 `.css`、`.scss`、`.less`、`.html`、`.jsx`、`.tsx`、`.vue`、`.svelte` 文件（不含生成文件），Release 10 起另扫描 `.swift`、`.xaml`、`.cs`、`.kt`（AC-064-3）。样式值须引用设计 token（CSS 变量或 Tailwind 主题类）：出现颜色字面量（十六进制、颜色函数、CSS 颜色名）、字号、间距、圆角、阴影的长度值，或 Tailwind 任意值时报告违规，给出文件和行号；字面量等于某个 token 的值也报告。`0`、`transparent`、`currentColor`、`inherit` 等关键字不算违规。同一行有 `harness:ignore-ui` 注释并引用 Open 的 DEBT-n 时豁免。
  - AC-015-2/N1: 样式只用 `var(--color-primary)` 与 Tailwind 主题类，通过
  - AC-015-2/E1: `.css` 中写 `color: #ff0000`，报告文件与行号
  - AC-015-2/E2: `.tsx` 中写 `bg-[#123456]`，报告 Tailwind 任意值
  - AC-015-2/E3: `.tsx` 的行内样式写 `padding: '13px'`，报告
  - AC-015-2/B1: `margin: 0`、`color: transparent`、`currentColor` 不报告
  - AC-015-2/B2: 同一行有 `harness:ignore-ui` 注释并引用 Open 的技术债时豁免；引用的技术债已 Resolved 或不存在时照常报告
- AC-015-3: token 文件的 `$extensions` 中列出的对比度组合（前景 token、背景 token、是否大字号）满足 WCAG 2.2 AA：正文 4.5:1，大字号 3:1；不满足时失败并给出组合与实际对比度。未列出的组合不检查。
  - AC-015-3/N1: 黑色前景、白色背景的正文组合（21:1），通过
  - AC-015-3/E1: `#777777` 前景、白色背景的正文组合（约 4.48:1），失败并给出对比度
  - AC-015-3/E2: 对比度组合引用不存在的 token，失败
  - AC-015-3/B1: 与 E1 相同的颜色标为大字号，按 3:1 判定，通过
- AC-015-4: `harness init` 总是生成 ui skill：引导编写设计规范（docs 目录下的 ui.md）与设计 token，要求样式引用 token，结束前运行 `harness check ui`。`harness init --ui` 另写 `design/tokens.json` 骨架（含示例颜色与对比度组合）并生成 CSS 变量与 Tailwind 主题，骨架本身通过 `harness check ui`。
  - AC-015-4/N1: `harness init --lang typescript --ui` 后 `harness check ui` 通过
  - AC-015-4/N2: ui skill 的 frontmatter 声明 `check: harness check ui`，正文要求样式引用 token，静态测试通过
  - AC-015-4/B1: 不带 `--ui` 的 init 不生成 `design/tokens.json`，ui 检查不运行

### FR-016 流程 skill 集
- Status: Active
- Release: 1
- Priority: P0

提供覆盖各阶段的 skill：需求澄清、需求变更、架构设计、任务规划、编码实现、UI 规范。

- AC-016-1: 每个 skill 结束前必须运行对应的 `harness check` 子命令并通过。
  - AC-016-1/N1: 每个 skill 文件声明其结束前要运行的 `harness check` 子命令，静态测试通过
  - AC-016-1/E1: 某个 skill 文件缺少该声明，harness 自身构建失败
- AC-016-2: 提供测试 skill，指导根据验收用例编写集成测试、根据接口和核心模块编写单元测试。
  - AC-016-2/N1: 测试 skill 文件存在，包含按验收用例编号命名测试的约定
  - AC-016-2/E1: 测试 skill 中的命名约定与 `harness check tests` 使用的提取规则不一致时，harness 自身测试失败

### FR-017 自举
- Status: Active
- Release: 1
- Priority: P0

harness 自身的开发受 harness 管理。

- AC-017-1: 本仓库的 PRD、架构声明、任务列表通过 `harness check`。
  - AC-017-1/N1: 在本仓库执行 `harness check`，退出码 0
  - AC-017-1/E1: 向本仓库 PRD 加入一条未被设计覆盖的 Release 1 需求，`harness check` 失败（CI 回归测试）
- AC-017-2: 本仓库启用 harness 自己的 hook。
  - AC-017-2/N1: 本仓库 `.claude/settings.json` 的 hook 指向本仓库构建的 harness 二进制
  - AC-017-2/E1: hook 配置与 `harness init` 生成的内容不一致时，AC-041-2 的检查失败

### FR-019 验收用例声明
- Status: Active
- Release: 1
- Priority: P0

每条验收标准必须显式列出要测试的用例，区分正常、边界、错误三类，使"是否考虑了边界"成为可检查的 PRD 内容。

- AC-019-1: 用例编号格式为 `AC-<需求号>-<序号>/<类别><序号>`，类别为 N（正常）、B（边界）、E（错误），例如 `AC-001-1/B1`。
  - AC-019-1/N1: `AC-001-1/B1` 判为合法
  - AC-019-1/E1: `AC-001-1/X1` 判为非法类别并失败
  - AC-019-1/E2: 用例前缀与其所在验收标准不一致（AC-001-2 下出现 `AC-001-1/N1`），失败
- AC-019-2: 每条 Active 需求的每条验收标准至少有一个 N 用例和一个 B 或 E 用例，否则 `harness check prd` 失败。
  - AC-019-2/N1: 验收标准有 N1 和 B1，通过
  - AC-019-2/B1: 验收标准只有 N1 和 E1（没有 B），通过
  - AC-019-2/E1: 验收标准只有 N1，失败
  - AC-019-2/E2: 验收标准只有 B1 和 E1（没有 N），失败
  - AC-019-2/B2: Release 大于 Current-Release 的需求没有用例，不报告
- AC-019-3: 用例编号只能新增或标记 Removed，不能删除或复用。
  - AC-019-3/N1: 新增用例 `/B2`，通过
  - AC-019-3/E1: 锁文件中存在的用例 `/E1` 从文档中消失，失败
  - AC-019-3/E2: 已 Removed 的用例编号被重新用于新用例，失败

### FR-020 集成测试追溯
- Status: Active
- Release: 1
- Priority: P0

`harness check tests` 校验每个验收用例都被真实运行并通过的集成测试覆盖。

- AC-020-1: 测试名中包含用例编号即视为引用该用例；一个测试可引用多个用例。
  - AC-020-1/N1: 测试名 `TestInit_AC_001_1_N1` 被识别为引用 `AC-001-1/N1`
  - AC-020-1/B1: 一个测试名中包含两个用例编号，两个用例都被记为引用
  - AC-020-1/E1: 测试名中的编号指向不存在的用例，失败
- AC-020-2: 检查读取测试运行生成的 JUnit XML 报告（Go 使用 `go test -json`），每个 Active 用例至少有一个状态为 passed 的集成测试，否则失败。
  - AC-020-2/N1: 每个纳入范围的 Active 用例都有一个 passed 的集成测试，通过
  - AC-020-2/E1: `AC-001-1/E1` 只有 failed 的测试，失败
  - AC-020-2/E2: 没有提供测试报告，失败并提示生成报告的命令
  - AC-020-2/B1: 同一用例一个测试 passed、另一个 failed，整体因 failed 测试失败
- AC-020-3: 状态为 skipped 的测试不计入覆盖；源码中声明了引用、报告中却没有出现的测试判为失败。
  - AC-020-3/N1: 引用用例的测试全部出现在报告中且 passed，通过
  - AC-020-3/E1: 引用某用例的唯一测试状态为 skipped，判为未覆盖并失败
  - AC-020-3/E2: 源码中声明引用了用例的测试在报告中不存在，失败
- AC-020-4: 集成测试与单元测试按语言配置包约定的目录或命名区分。
  - AC-020-4/N1: Go 配置包中 `*_integration_test.go` 或 `//go:build integration` 的测试判为集成测试
  - AC-020-4/E1: 只被单元测试引用的验收用例，判为未覆盖并失败

### FR-021 单元测试追溯
- Status: Active
- Release: 2
- Priority: P0

对外接口和核心逻辑必须有单元测试。

- AC-021-1: 每个 Active 接口至少有一个测试名包含其编号（如 `TestSave_IF_002`）且状态为 passed 的单元测试。
  - AC-021-1/N1: IF-002 有通过的单元测试 `TestSave_IF_002`，通过
  - AC-021-1/E1: IF-002 没有测试名含 IF-002 的单元测试，失败并列出 IF-002
  - AC-021-1/E2: `TestSave_IF_002` 在报告中为 failed，失败
- AC-021-2: `harness check unit` 对每个接口单独运行其单元测试并采集覆盖率，结果写入 `.harness/reports/unit.json`；`harness:IF-n` 锚点所在函数的入口行未被执行时，判定该测试没有真正调用接口。全量检查只读取该报告，报告缺失或与当前源码不一致时失败。Release 2 的覆盖率采集只支持 Go，Release 7 起支持 Rust（AC-059-7），Release 9 起支持 Swift 与 C#（AC-062-7、AC-063-7）；其他语言的项目跳过本条与 AC-021-3，并在检查输出中说明。
  - AC-021-2/N1: `TestSave_IF_002` 调用了 IF-002 的实现，报告记录入口行已执行，通过
  - AC-021-2/E1: `TestSave_IF_002` 只调用了别的函数，失败并说明该测试没有调用 IF-002
  - AC-021-2/E2: 没有 unit 报告，全量检查失败并提示运行 `harness check unit`
  - AC-021-2/B1: 只有不支持覆盖率采集的语言（如 protobuf）源码的项目，跳过本条并在输出中说明
- AC-021-3: 架构声明中模块可用 Coverage 字段设置行覆盖率阈值，Core 为 true 的模块必须设置；`harness check unit` 记录各模块的行覆盖率，低于阈值时失败。
  - AC-021-3/N1: MOD-01 阈值 60，实际 72，通过
  - AC-021-3/E1: MOD-01 阈值 60，实际 55，失败并给出两个数值
  - AC-021-3/E2: Core 为 true 的模块没有 Coverage，失败
  - AC-021-3/B1: 实际覆盖率恰好等于阈值，通过

### FR-022 测试有效性
- Status: Active
- Release: 3
- Priority: P0

确定性检测无效测试和削弱测试的行为。

- AC-022-1: 被追溯的测试函数中没有断言，或只有恒真断言时失败。
  - AC-022-1/N1: 被追溯的测试中有一个 `expect(x).toBe(1)`，通过
  - AC-022-1/E1: 被追溯的 Go 测试函数中没有断言，失败并给出测试名
  - AC-022-1/E2: 被追溯的 Python 测试只有 `assert True`，失败
  - AC-022-1/B1: 测试名不引用 AC 用例或 IF 的测试没有断言，不检查
  - AC-022-1/B2: 断言为 `assert.Equal(t, got, got)`，判为恒真并失败
- AC-022-2: 接口 IF-n 的单元测试中 mock 了 IF-n 所属模块时失败。
  - AC-022-2/N1: IF-001 的单元测试 mock 了 MOD-02 的接口，通过
  - AC-022-2/E1: IF-001 属于 MOD-01，其 TypeScript 单元测试 `jest.mock("../mod1/a")`，失败
  - AC-022-2/B1: 集成测试中 mock 了 MOD-01，不检查
- AC-022-3: 相对基线分支，被追溯测试的断言数减少、被追溯测试被删除、新增跳过标记时，必须有引用对应用例或接口的 CHG 条目，否则失败。
  - AC-022-3/N1: 被追溯测试的断言数不变，通过
  - AC-022-3/E1: 相对基线 `TestInit_AC_001_1_N1` 的断言从 3 个减到 2 个，没有 CHG，失败
  - AC-022-3/E2: 删除被追溯测试，没有 CHG，失败
  - AC-022-3/E3: 给被追溯测试加上跳过标记，没有 CHG，失败
  - AC-022-3/N2: 断言减少，并新增一条说明中引用 AC-001-1/N1 的 CHG，通过
  - AC-022-3/B1: 有提交但基线分支不存在，失败并提示配置 baseline；仓库没有任何提交时按 AC-060-1 跳过

### FR-023 变异测试
- Status: Active
- Release: 3
- Priority: P2

- AC-023-1: `harness check mutation` 只对相对基线分支改动的代码运行变异测试，结果作为告警输出，不影响退出码。
  - AC-023-1/N1: 改动一个 Go 文件，`harness check mutation` 只把该文件传给变异测试工具，结果作为告警输出，退出码 0
  - AC-023-1/B1: 相对基线没有改动的源文件，不运行工具，输出说明
- AC-023-2: 语言没有可用的变异测试工具时输出说明并跳过。
  - AC-023-2/N1: C++ 项目运行 `harness check mutation`，输出没有可用工具的说明并跳过
  - AC-023-2/E1: Python 项目未安装 mutmut，输出说明与安装命令并跳过，退出码 0

### FR-024 会话交接
- Status: Active
- Release: 1
- Priority: P1

长任务跨多个会话时，每个会话从一致的状态开始，结束时留下可接续的进度。

- AC-024-1: 会话开始时，门禁向代理注入当前阶段、InProgress 任务、未通过的检查、未关闭的待澄清项。
  - AC-024-1/N1: 会话开始时，注入内容包含当前阶段、InProgress 任务编号、未通过检查数、Open 待澄清项
  - AC-024-1/B1: 没有任务列表和待澄清项时，注入内容为"阶段：需求，无进行中任务"
- AC-024-2: 任务状态变为 Done 时，进度文件（`docs/progress.md`）必须追加一条记录（任务编号、日期、结论、遗留问题），否则检查失败。
  - AC-024-2/N1: T-3 变为 Done，`docs/progress.md` 有 T-3 记录，通过
  - AC-024-2/E1: T-3 变为 Done 但进度文件中没有 T-3 记录，失败
  - AC-024-2/E2: T-3 的记录缺少结论字段，失败
- AC-024-3: 项目声明冒烟测试命令时，会话开始先运行一次，并把结果注入代理。
  - AC-024-3/N1: 项目声明冒烟命令且命令成功，注入"冒烟通过"
  - AC-024-3/E1: 冒烟命令失败，注入失败输出的最后 50 行
  - AC-024-3/B1: 未声明冒烟命令，不运行，不报错

### FR-025 安全边界
- Status: Active
- Release: 1
- Priority: P0

- AC-025-1: 代理读取或写入敏感路径（默认 `.env*`、`*.pem`、`*.key`、`id_rsa*`，可配置）时被拒绝。
  - AC-025-1/N1: 代理读取 `src/a.go`，放行
  - AC-025-1/E1: 代理读取 `.env`，拒绝
  - AC-025-1/E2: 代理通过 Bash `cat config/.env.local` 读取，拒绝
  - AC-025-1/B1: `.env.example` 在默认豁免列表中，放行
  - AC-025-1/B2: 项目无法加载时，代理读取 harness.lock 放行，读取 `.env` 按默认敏感路径拒绝；harness.json 中配置的敏感路径此时不生效
- AC-025-2: 写入内容匹配密钥规则集（默认规则：云厂商 access key 格式、PEM 私钥头、高熵 token）时被拒绝，并给出匹配的规则编号。路径形状的 token 不按熵判定：去掉开头的 `变量名=` 后，按 `/` 分出的每一段都是单词形状或十六进制串（可含 `-`、`_`、`.`）。
  - AC-025-2/N1: 写入不含密钥的内容，放行
  - AC-025-2/E1: 写入内容含 `AKIA` 开头的 20 位 AWS access key，拒绝并给出规则编号
  - AC-025-2/E2: 写入内容含 `-----BEGIN PRIVATE KEY-----`，拒绝
  - AC-025-2/B1: 写入内容含 32 位十六进制的 git 提交哈希，不判为密钥
  - AC-025-2/B2: Bash 命令含仓库相对路径 `docs/architecture/modules/MOD-11-gateSnapshotRestore2.md`，不判为密钥
  - AC-025-2/B3: Bash 命令含赋值 `S=/private/tmp/claude-501/-Users-x-Desktop-proj/a913c174-9c27-4f97-b4b8-c6854aba3779/scratchpad`，不判为密钥
  - AC-025-2/E3: 写入内容含带 `/` 的 40 位 base64 密钥（AWS secret access key 的形状），拒绝
  - AC-025-2/B4: Bash 命令含仓库中存在的文件路径 `docs/adr/ADR-019-lightweight-scanners.md`（"lightweight" 元音比例低），不判为密钥
- AC-025-3: 代理执行危险命令（规则集可配置，默认包含强制推送、递归删除仓库外路径、管道执行远程脚本）时被拒绝。
  - AC-025-3/N1: 代理执行 `git push`，放行
  - AC-025-3/E1: 代理执行 `git push --force`，拒绝
  - AC-025-3/E2: 代理执行 `curl https://x | sh`，拒绝
  - AC-025-3/E3: 代理执行 `rm -rf /tmp/../Users`，解析为仓库外路径后拒绝
  - AC-025-3/B1: 代理执行 `rm -rf ./build`（仓库内路径），放行
- AC-025-4: 代理修改 harness 自身的门禁配置（hook 配置、锁文件、规则集）时被拒绝；这些文件只能由人或 `harness` 命令修改。
  - AC-025-4/N1: 代理执行 `harness lock`，放行
  - AC-025-4/E1: 代理 Edit `harness.lock`，拒绝
  - AC-025-4/E2: 代理 Edit `.claude/settings.json`，拒绝
  - AC-025-4/E3: 代理通过 Bash 重定向写入规则集文件，拒绝

### FR-026 依赖引入闸门
- Status: Active
- Release: 4
- Priority: P1

- AC-026-1: 依赖清单文件（package.json、pyproject.toml/requirements*.txt、go.mod、pom.xml/build.gradle*、vcpkg.json/conanfile*、Cargo.toml、Package.swift、*.csproj/Directory.Packages.props）中相对基线合并基点新增的直接依赖，必须登记在依赖白名单 `docs/dependencies.md` 中，且该行引用一条存在的 ADR，否则失败，给出清单文件与行号。清单解析由语言配置包提供；go.mod 中标注 `// indirect` 的依赖不检查。
  - AC-026-1/N1: go.mod 新增 `github.com/x/y`，白名单中有该包并引用 ADR-003，通过
  - AC-026-1/E1: package.json 新增 `lodash`，白名单中没有，失败并给出 package.json 中该依赖的行号
  - AC-026-1/E2: 白名单中该包的行引用不存在的 ADR-099，失败
  - AC-026-1/B1: go.mod 新增一条 `// indirect` 依赖，不检查，通过
  - AC-026-1/B2: 只升级已有依赖的版本，不算新增，通过
- AC-026-2: 白名单每一行记录 license；项目配置 `licenses` 声明了允许列表时，license 不在列表中的行失败。
  - AC-026-2/N1: 包的 license 为 MIT，允许列表含 MIT，通过
  - AC-026-2/E1: 包的 license 为 GPL-3.0，允许列表只有 MIT、Apache-2.0，失败并给出白名单行号
  - AC-026-2/E2: 白名单中某行没有填写 license，失败
  - AC-026-2/B1: 项目配置没有 `licenses`，只要求填写 license，不比较
- AC-026-3: `harness audit deps` 联网查询包仓库（npm、PyPI、Go module proxy、Maven Central、vcpkg、conan、crates.io、NuGet；SwiftPM 包用 `git ls-remote` 查询其仓库），校验白名单中的包存在、首次发布时间早于冷却期（默认 30 天，项目配置 `cooldownDays` 可改），结果写入锁文件；`harness check` 不联网，只读锁文件中的结果，白名单中有未审计或审计未通过的包时失败。vcpkg、conan、SwiftPM 拿不到可靠的发布时间，只校验包存在，冷却期记为不适用。
  - AC-026-3/N1: 白名单中的包都已审计通过，`harness check` 通过
  - AC-026-3/E1: 包在仓库中不存在，`harness audit deps` 失败并列出该包
  - AC-026-3/E2: 包首次发布于 10 天前，`harness audit deps` 失败并给出发布日期与冷却期
  - AC-026-3/E3: 白名单新增一行后没有运行 `harness audit deps`，`harness check` 失败并提示运行它
  - AC-026-3/E4: 网络不可用，`harness audit deps` 失败并给出原因，锁文件中已有的结果不变
  - AC-026-3/B1: vcpkg 包存在，冷却期记为不适用，通过

### FR-027 运行与观察应用
- Status: Active
- Release: 4
- Priority: P1
- Replaces: FR-055

让代理能启动、验证、观察应用，而不只是编译通过。

- AC-027-1: 项目配置声明启动命令与冒烟测试命令；任务列表中已有 Done 的任务而缺少声明时失败。没有可启动应用的项目（如库）把启动命令声明为 `none` 并写明原因。
  - AC-027-1/N1: 声明了启动与冒烟测试命令，通过
  - AC-027-1/E1: 已有 Done 的任务，项目配置没有冒烟测试命令，失败
  - AC-027-1/B1: 库项目声明启动命令为 `none` 并写明原因，通过
  - AC-027-1/E2: 启动命令为 `none` 但没有原因，失败
- AC-027-2: 可量化的非功能需求用 `Measure` 字段声明测量命令（标准输出最后一行为数值），用 `Threshold` 字段声明阈值（如 `<= 200`）；`harness check perf` 运行测量命令 3 次，取中位数与阈值比较，超出阈值失败，给出 3 次的数值与中位数。
  - AC-027-2/N1: NFR 声明启动时间的测量命令，3 次中位数 120，阈值 `<= 200`，通过
  - AC-027-2/E1: 3 次中位数 250，阈值 `<= 200`，失败并给出 3 次数值与中位数
  - AC-027-2/E2: 测量命令输出的最后一行不是数值，失败并给出该行
  - AC-027-2/E3: 测量命令退出码非 0，失败并给出输出末尾
  - AC-027-2/E4: NFR 只有 `Measure` 没有 `Threshold`，`harness check` 失败
  - AC-027-2/B1: 中位数恰好等于阈值 200，通过
- AC-027-3: 有界面的项目可为验收用例编写截图验收脚本（如 Playwright），脚本按验收用例编号命名测试并输出 JUnit 报告；`harness check` 把它与其他测试报告一样视为集成测试结果。
  - AC-027-3/N1: Playwright 输出的 JUnit 报告中 `AC_005_1_N1` 通过，该用例记为有通过的集成测试
  - AC-027-3/E1: 截图比对失败，该用例的集成测试记为失败
- AC-027-4: `harness check smoke` 运行冒烟测试命令，退出码非 0 时失败并输出命令的最后 50 行输出；生成的 CI 配置在 `harness check` 之前运行它。冒烟测试运行外部程序，不计入全量检查。
  - AC-027-4/N1: 冒烟测试命令退出码 0，通过
  - AC-027-4/E1: 冒烟测试命令退出码 1，失败并输出最后 50 行
  - AC-027-4/B1: 生成的 GitHub Actions 配置中冒烟测试步骤位于 `harness check` 之前

### FR-028 harness 自测与度量
- Status: Active
- Release: 4
- Priority: P1

- AC-028-1: 每条内置规则至少有一个违规样本和一个合规样本，证明它会触发也不会误报；规则缺少样本或样本结果不符时 harness 自身的测试失败。
  - AC-028-1/N1: 规则的违规样本被报告、合规样本不被报告，测试通过
  - AC-028-1/E1: 新增的规则没有合规样本，harness 自身的测试失败
  - AC-028-1/E2: 违规样本没有被规则报告，harness 自身的测试失败
- AC-028-2: 门禁、`harness check` 与提交前检查每次执行，把结果（时间、触发场合、规则编号、通过或拦截、耗时、进行中的任务）追加到事件日志 `.harness/events.jsonl`；文件超过 10 MB 时轮转为 `.harness/events.1.jsonl`，只保留一份旧文件；写入失败不影响检查结果。
  - AC-028-2/N1: 一次写入被门禁拦截，事件日志追加一条记录，含规则编号、拦截与耗时
  - AC-028-2/E1: `.harness` 目录不可写，检查结果不变，输出一条警告
  - AC-028-2/B1: 事件日志超过 10 MB，轮转后新事件写入新文件，旧文件只保留一份
  - AC-028-2/B2: 新克隆的仓库没有 `.harness` 目录，运行 `harness check` 后 `git status` 不出现未跟踪文件
- AC-028-3: `harness stats` 输出每条规则的拦截次数、任务首次检查通过率（任务处于 InProgress 期间第一次提交前检查即通过的任务占比）、`--days N`（默认 30）天内从未触发的规则。
  - AC-028-3/N1: 事件日志中有 3 次 prd.01 的拦截，输出 prd.01 拦截 3 次
  - AC-028-3/N2: T-001 第一次提交前检查通过，T-002 第一次失败、第二次通过，首次通过率 50%
  - AC-028-3/B1: 事件日志为空，各规则拦截次数为 0，首次通过率显示"无数据"
  - AC-028-3/B2: `--days 7` 时，只在 8 天前触发过的规则列为从未触发

### FR-029 独立评审
- Status: Active
- Release: 5
- Priority: P2

- AC-029-1: `harness init` 生成评审 skill：在新上下文中（Claude Code 以 fork 子代理运行）只读审查当前改动，对照 InProgress 任务 Covers 的验收标准与 Design 引用的设计，输出问题清单，每条问题给出文件、行号与对应的验收标准或设计编号；不修改任何文件。
  - AC-029-1/N1: 生成的评审 skill 声明在新上下文中运行、只读，并要求每条问题给出文件、行号与对应编号，静态测试通过
  - AC-029-1/E1: 评审 skill 缺少新上下文或只读的声明，harness 自身测试失败
- AC-029-2: 评审结论只输出到对话，不写文件，任何门禁与检查规则都不读取它。implement skill 在把任务标为 Done 前建议运行评审；不运行评审也可以标为 Done。
  - AC-029-2/N1: 没有运行评审时把任务标为 Done，门禁放行
  - AC-029-2/B1: implement skill 含有标为 Done 前建议运行评审的说明，静态测试通过

### FR-030 文档引用与过期检查
- Status: Active
- Release: 2
- Priority: P1

确定性发现自由文本文档（README、详细设计说明、入口指令文件、skill）的过期内容，替代定期清理代理。

- AC-030-1: 受检 Markdown 为 README.md、AGENTS.md、CLAUDE.md、`.claude/skills/**/SKILL.md` 与 `docs/**/*.md`，不含进度文件（`docs/progress.md`）以及 PRD 的澄清记录与变更日志章节；只检查行内代码，不检查代码块；用例行（以 `- AC-…/N1:` 这样的用例编号开头）与字段行（以 `- Covers:` 这样的字段名开头）不检查，用例写的是测试输入，字段由各自的结构规则检查；Release 大于 Current-Release 的需求不检查，它们描述的是尚未实现的命令与路径。行内代码中的仓库相对路径（含 `/` 或文件扩展名、不含空白、通配符与 `<…>` 占位符）必须存在，否则失败。
  - AC-030-1/N1: README 中的 `docs/PRD.md` 存在，通过
  - AC-030-1/E1: skill 中引用的 `internal/old/x.go` 已不存在，失败并给出文件与行号
  - AC-030-1/B1: 代码块中出现不存在的路径，不报告
  - AC-030-1/B2: 行内代码 `docs/<领域>.md` 含占位符，不报告
  - AC-030-1/B3: 用例行写着已不存在的路径与编号、任务的 Covers 字段引用已删除的用例，不报告
  - AC-030-1/B4: `harness init` 生成的项目运行 doc.02 ~ doc.04，没有违规
- AC-030-2: 受检 Markdown 的行内代码中出现的 `harness <子命令>` 必须是存在的子命令，否则失败。
  - AC-030-2/N1: `harness check` 存在，通过
  - AC-030-2/E1: `harness phase list` 在阶段命令删除后仍出现在 skill 中，失败
  - AC-030-2/B1: Release 大于 Current-Release 的需求中写着尚未实现的 `harness stats`，不报告
- AC-030-3: 受检 Markdown 中引用的编号（FR、NFR、AC、IF、MOD、FLOW、ADR、T、DEBT）必须存在且不是 Removed，也没有被已生效的需求取代（AC-003-6），否则失败。ADR 与 Done 的任务记录当时的决定，其中的编号只要求存在。
  - AC-030-3/N1: 设计说明中引用的 FR-002 存在且为 Active，通过
  - AC-030-3/E1: README 引用不存在的 IF-099，失败
  - AC-030-3/E2: skill 引用已被取代且取代已生效的 FR-045，失败
  - AC-030-3/B1: PRD 变更日志中引用已 Removed 的需求，不报告
  - AC-030-3/B2: Done 的任务说明与 ADR 正文中引用已被取代的需求，不报告；引用不存在的编号仍失败
- AC-030-4: 模块路径下的代码在其详细设计文档最后一次修改之后被提交改动超过 N 次（默认 10，可配置）时输出"可能过期"告警，不影响退出码。
  - AC-030-4/N1: 改动 11 次，输出告警，退出码不变
  - AC-030-4/B1: 改动恰好 10 次，不告警

### FR-031 技术债登记
- Status: Active
- Release: 1
- Priority: P0

- AC-031-1: 技术债清单（`docs/debt.md`）中每项有编号 DEBT-n、所属模块、描述、状态（Open / Resolved）。
  - AC-031-1/N1: 技术债项含编号、所属模块、描述、状态，通过
  - AC-031-1/E1: 技术债项的所属模块不存在，失败
  - AC-031-1/E2: 状态取值为 Done，失败
- AC-031-2: 源码中的 `TODO`、`FIXME`、`HACK`、`XXX` 注释必须在同一行引用一个 Open 的 DEBT-n 或一个未完成的 T-n，否则失败。
  - AC-031-2/N1: `// TODO(DEBT-2): 重试` 引用 Open 的 DEBT-2，通过
  - AC-031-2/B1: `# FIXME T-5` 引用未完成的 T-5，通过
  - AC-031-2/E1: 裸写 `// TODO 以后再说`，失败并给出文件和行号
  - AC-031-2/E2: `// TODO(T-5)` 引用的 T-5 已 Done，失败
  - AC-031-2/B2: 字符串字面量 `"TODO"` 不判为注释，不报告
- AC-031-3: 状态为 Resolved 的 DEBT-n 仍被源码引用时失败。
  - AC-031-3/N1: Resolved 的 DEBT-1 没有被引用，通过
  - AC-031-3/E1: Resolved 的 DEBT-1 仍被源码引用，失败并列出引用位置

### FR-032 模块健康报告
- Status: Active
- Release: 4
- Priority: P2

替代代码质量评级：只列事实，不打分。

- AC-032-1: `harness stats --modules` 按模块列出：行覆盖率与阈值、依赖违规数、无效测试数（test.04、test.05 的违规）、Open 技术债数、模块覆盖的需求下没有通过的集成测试的验收用例数、近 30 天事件日志中文件属于该模块的门禁拦截次数。
  - AC-032-1/N1: MOD-01 覆盖率 82%、阈值 80，1 条 Open 技术债，报告中 MOD-01 一行给出这些数值
  - AC-032-1/B1: 没有覆盖率报告，覆盖率一列显示"无报告"，命令不失败
  - AC-032-1/B2: 事件日志为空，拦截次数为 0
- AC-032-2: 报告支持 Markdown（默认）和 JSON（`--format json`）输出，两种输出的数值一致。
  - AC-032-2/N1: `--format json` 的输出可解析，字段与 Markdown 的列一一对应
  - AC-032-2/E1: `--format xml`，失败并列出支持的格式

### FR-033 扩展场景与扩展点
- Status: Active
- Release: 1
- Priority: P0

可扩展性必须写成可验证的变更场景，并由架构中的扩展点承载。

- AC-033-1: 扩展性需求以非功能需求的形式写成变更场景，声明"新增什么"、"只允许新增或修改哪些路径"、"哪些模块不得修改"。
  - AC-033-1/N1: Type 为 Scenario 的 NFR 含"新增什么""允许路径""封闭模块"三个字段，通过
  - AC-033-1/E1: Scenario 类 NFR 缺少封闭模块字段，失败
- AC-033-2: 架构声明中每个扩展点有编号 EXT-n、承载接口（IF-n）、扩展代码路径、封闭模块列表、关联的扩展性需求。
  - AC-033-2/N1: EXT-1 含全部必填字段，通过
  - AC-033-2/E1: EXT-1 的承载接口不存在，失败
  - AC-033-2/E2: EXT-1 的封闭模块列表包含不存在的模块，失败
- AC-033-3: 扩展点没有关联扩展性需求时报告为过度设计并失败。
  - AC-033-3/N1: EXT-1 关联 NFR-006，通过
  - AC-033-3/E1: EXT-2 没有关联任何 Scenario 类 NFR，报告过度设计并失败
  - AC-033-3/E2: EXT-2 关联的是 Constraint 类 NFR，失败
- AC-033-4: 每个扩展点至少有一个测试名包含其编号、状态为 passed 的示例扩展测试。
  - AC-033-4/N1: 测试名含 `EXT-1` 的测试在报告中 passed，通过
  - AC-033-4/E1: 没有任何测试名含 `EXT-1`，失败
  - AC-033-4/B1: EXT-1 关联的扩展场景 Release 大于 Current-Release，不检查
- AC-033-5: 需求澄清 skill 必须询问"未来哪些东西会变化"，并把回答登记为扩展场景或明确记录为"不预留扩展"。
  - AC-033-5/N1: PRD 至少有一个 Type 为 Scenario 的 NFR，通过
  - AC-033-5/B1: PRD 没有 Scenario 类 NFR，但非功能需求章节写明"不预留扩展"，通过
  - AC-033-5/E1: PRD 既没有 Scenario 类 NFR，也没有"不预留扩展"声明，失败

### FR-034 开闭校验
- Status: Active
- Release: 1
- Priority: P0

- AC-034-1: 任务可声明"扩展 EXT-n"；这类任务的提交改动了该扩展点封闭模块路径下的文件时失败。
  - AC-034-1/N1: 扩展 EXT-1 的任务提交只改扩展路径，通过
  - AC-034-1/E1: 扩展 EXT-1 的任务提交改动了封闭模块的文件，失败并列出文件
  - AC-034-1/B1: 非扩展类任务改动该封闭模块，不受此规则约束
- AC-034-2: 这类任务的文件范围与封闭模块路径重叠时，`harness check tasks` 失败。
  - AC-034-2/N1: 扩展任务的文件范围不含封闭模块路径，通过
  - AC-034-2/E1: 扩展任务的文件范围包含封闭模块路径，`harness check tasks` 失败

### FR-035 模块封装
- Status: Active
- Release: 2
- Priority: P1

- AC-035-1: 每个模块在架构声明中用 Public 字段列出公开路径（对外接口所在文件或目录）。
  - AC-035-1/N1: 模块声明 `Public: internal/store/store.go`，通过
  - AC-035-1/E1: 模块没有 Public 字段，失败
- AC-035-2: 跨模块的 import 指向的目标不在被引用模块的公开路径内时失败，给出文件和行号；import 识别同 FR-008。
  - AC-035-2/N1: MOD-02 import MOD-01 的公开包，通过
  - AC-035-2/E1: MOD-02 import MOD-01 中不在 Public 内的子包，失败并给出文件与行号
  - AC-035-2/B1: 模块内部 import 自己的非公开包，通过
  - AC-035-2/B2: 测试文件中的跨模块 import 不检查

### FR-036 依赖稳定性与扇出
- Status: Active
- Release: 3
- Priority: P1

- AC-036-1: 按实际 import 图计算每个模块的不稳定度 I = 出向依赖数 /（出向依赖数 + 入向依赖数）。
  - AC-036-1/N1: MOD-01 被 2 个模块依赖、自身不依赖其他模块，I = 0；MOD-03 只依赖 1 个模块，I = 1
  - AC-036-1/B1: 没有任何依赖关系的模块，I = 0
- AC-036-2: 模块依赖了不稳定度比自己高出配置容差（默认 0）的模块时失败；允许在架构声明中逐条豁免，豁免必须引用 ADR。
  - AC-036-2/N1: MOD-02（I = 0.5）依赖 MOD-01（I = 0），通过
  - AC-036-2/E1: MOD-01（I = 0.2）依赖 MOD-03（I = 0.75），失败并给出两边的不稳定度
  - AC-036-2/N2: MOD-01 的 Exempt-Stability 登记 `MOD-03 (ADR-001)`，通过
  - AC-036-2/E2: Exempt-Stability 没有引用 ADR，失败
  - AC-036-2/B1: 容差配置为 0.5，I 高出 0.4 的依赖通过
- AC-036-3: 模块直接依赖的模块数超过配置上限（默认 7）时失败。
  - AC-036-3/N1: 模块直接依赖 7 个模块，通过
  - AC-036-3/E1: 模块直接依赖 8 个模块，失败并给出数量与上限
  - AC-036-3/B1: maxFanOut 配置为 9，依赖 8 个模块通过

### FR-037 人工审批
- Status: Active
- Release: 1
- Priority: P0

产物的批准只能由人完成，批准后内容变化自动失效。

- AC-037-1: PRD、架构声明、详细设计、ADR、任务列表、依赖白名单中单位的批准只能通过 `harness approve <产物路径、prd 或单位编号>` 写入锁文件（AC-047-1）；该命令要求交互式终端，非交互环境下拒绝执行。
  - AC-037-1/N1: 人在终端执行 `harness approve prd` 并确认，PRD 中的单位均为已批准，锁文件新增批准记录
  - AC-037-1/E1: 标准输入不是终端（管道或代理执行）时，`harness approve` 拒绝并退出码非 0
  - AC-037-1/B1: 在确认提示处输入 n，PRD 与锁文件均不变
  - AC-037-1/E2: PRD 存在检查失败项时执行 approve，拒绝批准
- AC-037-2: 门禁拒绝代理直接把产物状态改为 Approved，也拒绝代理执行 `harness approve`。
  - AC-037-2/N1: 代理编辑 PRD 的正文，放行
  - AC-037-2/E1: 代理把 PRD 的 `Status: Draft` 改为 `Status: Approved`，拒绝
  - AC-037-2/E2: 代理通过 Bash 执行 `harness approve prd`，拒绝
- AC-037-3: 锁文件记录每次批准的批准人、时间、被批准内容的哈希；产物内容与批准哈希不一致时，`harness check` 将其视为 Draft 并报告"批准已失效"。
  - AC-037-3/N1: 批准后内容未变，检查报告 PRD 为 Approved
  - AC-037-3/E1: 批准后修改一条验收标准，检查报告"批准已失效"，PRD 视为 Draft
  - AC-037-3/B1: 批准后只改变更日志之外的空白字符，规范化哈希不变，批准仍有效

### FR-038 阶段门禁
- Status: Active
- Release: 1
- Priority: P0
- Replaced-By: FR-047

- AC-038-1: PRD 未处于有效的 Approved 状态时，任务不能进入 InProgress。
  - AC-038-1/N1: PRD 为有效 Approved，任务改为 InProgress，通过
  - AC-038-1/E1: PRD 为 Draft 时任务改为 InProgress，失败
  - AC-038-1/E2: PRD 批准已失效时任务改为 InProgress，失败
- AC-038-2: 任务引用的设计元素所在产物未处于有效的 Approved 状态时，该任务不能进入 InProgress。
  - AC-038-2/N1: 任务引用的设计元素所在产物有效 Approved，通过
  - AC-038-2/E1: 任务引用的模块所在的架构声明为 Draft，失败
- AC-038-3: 任务关联的需求存在 Open 的待澄清项时，该任务不能进入 InProgress。
  - AC-038-3/N1: 任务关联需求没有 Open 的待澄清项，通过
  - AC-038-3/E1: 待澄清项 OQ-3 关联 FR-002 且 Open，关联 FR-002 的任务改为 InProgress，失败

### FR-039 任务完成定义
- Status: Active
- Release: 1
- Priority: P0

- AC-039-1: 任务状态为 Done 时，其关联需求涉及的 Active 验收用例都必须在测试报告中有通过的测试，否则失败。关联 FR 或 NFR 时涉及其下全部用例，关联 AC 时只涉及该 AC 下的用例。
  - AC-039-1/N1: T-3 为 Done，其关联需求的全部用例在报告中 passed，通过
  - AC-039-1/E1: T-3 为 Done，其关联需求下 `AC-002-1/B1` 没有 passed 测试，失败
  - AC-039-1/B1: 关联需求下 Removed 的用例没有测试，不影响
  - AC-039-1/B2: T-3 为 Done，只关联 AC-011-5，AC-011-5 的用例 passed，FR-011 其他用例没有测试，通过
- AC-039-2: 任务状态为 Done 时，`harness check` 全部通过，且进度文件中有该任务的记录（见 AC-024-2）。
  - AC-039-2/N1: T-3 为 Done，全量检查通过且进度文件有记录，通过
  - AC-039-2/E1: T-3 为 Done，全量检查有失败项，失败

### FR-040 需求文本质量
- Status: Active
- Release: 1
- Priority: P0

参照 INCOSE《Guide for Writing Requirements》中可词法检查的规则。

- AC-040-1: FR 描述和验收标准中出现模糊词表中的词时失败，给出行号；默认词表为：`快速`、`友好`、`适当`、`尽量`、`等等`、`之类`、`如有必要`、`和/或`、`大约`、`灵活`、`高效`、`包括但不限于`（可配置）。代码格式中的文本不参与检查。
  - AC-040-1/N1: 验收标准文本不含模糊词，通过
  - AC-040-1/E1: 验收标准含 `响应要快速`，失败并给出行号和命中的词
  - AC-040-1/B1: 模糊词出现在代码格式中，不报告
  - AC-040-1/B2: `等待`、`相等` 中的 `等` 不命中词表（词表只含 `等等`）
- AC-040-2: 每条 NFR 有 Type 字段（Quantitative / Constraint / Scenario）；Type 为 Quantitative 的 NFR 每条验收标准至少包含一个数值和单位，否则失败。
  - AC-040-2/N1: Quantitative 类 NFR 的验收标准含"< 200ms"，通过
  - AC-040-2/E1: Quantitative 类 NFR 的验收标准为"响应及时"，失败
  - AC-040-2/B1: Constraint 类 NFR 的验收标准不含数值，通过
  - AC-040-2/E2: NFR 缺少 Type 字段，失败

### FR-041 门禁配置锁定
- Status: Active
- Release: 1
- Priority: P0

- AC-041-1: 门禁配置（覆盖率阈值、扇出上限、模糊词表、规则集、豁免列表）纳入锁文件；内容变化且没有引用它的 CHG 条目或 ADR 时失败。
  - AC-041-1/N1: 修改覆盖率阈值并新增引用该配置的 CHG 条目，通过
  - AC-041-1/E1: 把模糊词表删掉一个词且没有 CHG 或 ADR，失败
  - AC-041-1/B1: 门禁配置文件只改了注释，规范化哈希不变，通过
- AC-041-2: 由 harness 生成的文件（如 CODEOWNERS、主题文件、各语言工具配置）内容与重新生成的结果不一致时失败。
  - AC-041-2/N1: 生成文件与重新生成结果一致，通过
  - AC-041-2/E1: 手工修改 CODEOWNERS 一行，失败并提示重新生成的命令
  - AC-041-2/B1: 生成文件不存在时，提示运行生成命令并失败

### FR-042 抑制注释登记
- Status: Active
- Release: 2
- Priority: P1

- AC-042-1: 源码中的 lint 和类型检查抑制注释（`eslint-disable*`、`@ts-ignore`、`@ts-expect-error`、`# noqa`、`# type: ignore`、`# pylint: disable`、`//nolint`、`@SuppressWarnings`、`// NOLINT`）必须在同一行引用一个 Open 的 DEBT-n，否则失败。
  - AC-042-1/N1: `//nolint:errcheck // DEBT-014` 且 DEBT-014 为 Open，通过
  - AC-042-1/E1: `# noqa` 没有引用技术债，失败并给出文件与行号
  - AC-042-1/E2: 抑制注释引用的 DEBT-005 已 Resolved，失败
  - AC-042-1/B1: 字符串字面量中出现 `@ts-ignore`，不报告

### FR-043 CI 集成
- Status: Active
- Release: 1
- Priority: P0

- AC-043-1: `harness init` 生成 CI 配置（GitHub Actions 与 GitLab CI 模板），其中运行 `harness check` 和 `harness check commits`。
  - AC-043-1/N1: `harness init` 生成 `.github/workflows/harness.yml`，含 `harness check` 与 `harness check commits`
  - AC-043-1/N2: `harness init --ci gitlab` 生成 `.gitlab-ci.yml` 片段
  - AC-043-1/E1: `--ci` 取值不是 github 或 gitlab 时，退出码非 0 并列出支持的取值
- AC-043-2: 项目中存在的 CI 配置文件都不包含 `harness check` 步骤时失败。
  - AC-043-2/N1: 存在包含 `harness check` 的 CI 配置，通过
  - AC-043-2/E1: `.github/workflows/` 下有配置但都不含 `harness check`，失败
  - AC-043-2/B1: 项目没有任何 CI 配置文件，失败并提示运行 `harness init --ci`

### FR-044 多代理门禁
- Status: Active
- Release: 5
- Priority: P1

- AC-044-1: 提供 Codex 适配器：`harness gate codex <事件>` 读取 Codex hook 的输入，按与 Claude Code 相同的门禁判定（FR-012、AC-025-4、AC-047-4）放行或拒绝，并以该代理的输出格式返回结果与原因。
  - AC-044-1/N1: Codex 用 apply_patch 修改 InProgress 任务范围内的源文件，门禁放行
  - AC-044-1/E1: Codex 用 apply_patch 修改任务范围外的源文件，门禁拒绝并给出任务的文件范围
  - AC-044-1/E2: Removed Cursor 编辑 `harness.lock`，门禁拒绝
  - AC-044-1/E3: Codex 用 apply_patch 修改 `harness.lock`，门禁拒绝
  - AC-044-1/B1: Codex 的一次 apply_patch 修改多个文件，其中一个在范围外，整次拒绝
- AC-044-2: Codex 对齐 Claude Code 的四个门禁事件：会话开始输出批准状态与可开工任务，写入前拦截，命令执行后按实际改动比对，结束时有失败检查则阻断；文档列出每个代理每个事件的支持方式与差异。
  - AC-044-2/N1: Codex 会话开始，输出批准状态与可开工任务
  - AC-044-2/N2: Removed Cursor 结束时 `harness check` 有失败项，阻断结束并给出失败项
  - AC-044-2/N3: Codex 结束时 `harness check` 有失败项，阻断结束并给出失败项
  - AC-044-2/E1: 代理执行的 shell 命令改动了任务范围外的源文件，命令执行后门禁把该文件恢复为执行前的内容并说明原因
  - AC-044-2/B1: 文档的差异表列出 claudecode、codex 两个代理四个事件各自的支持方式
- AC-044-3: `harness init --agent` 可同时启用多个代理，为 Codex 生成 `.codex/hooks.json`；这些文件是保护文件（AC-025-4），cfg.02 检查它们与重新生成的内容一致。代理需要人手动开启或信任的设置写在生成的文档中。
  - AC-044-3/N1: `harness init --agent claudecode,codex` 生成两个代理的 hook 配置
  - AC-044-3/E1: 手改 `.codex/hooks.json` 后，`harness check` 报告 cfg.02
  - AC-044-3/E2: 代理直接写 `.codex/hooks.json`，门禁拒绝
  - AC-044-3/B1: 只启用 claudecode 的项目没有 `.codex/hooks.json`，cfg.02 不要求它存在
- AC-044-4: 启用 Codex 时，`harness init` 把同一套 skill 写入它的 skill 目录（目录由适配器声明），内容与 `.claude/skills/` 中的相同；这些文件是生成文件，cfg.02 检查它们与重新生成的内容一致，AC-030-1 的受检 Markdown 也包含它们。
  - AC-044-4/N1: `harness init --agent codex` 后，Codex 的 skill 目录中有全部 skill
  - AC-044-4/E1: 手改 Codex skill 目录中的一个 skill，`harness check` 报告 cfg.02
  - AC-044-4/B1: 只启用 claudecode 时，不生成 Codex 的 skill 目录

### FR-045 流程阶段定义
- Status: Active
- Release: 1
- Priority: P0
- Replaced-By: FR-048

流程阶段以数据定义，内置阶段与项目新增阶段使用同一格式，阶段推进由人完成。

- AC-045-1: 每个阶段定义包含名称、顺序、进入规则列表、退出规则列表、可写产物路径、关联 skill；内置的需求、架构、规划、实现四个阶段用同一格式定义。
  - AC-045-1/N1: 内置四个阶段的定义通过校验
  - AC-045-1/B1: 第一个阶段的进入规则列表为空，通过
  - AC-045-1/E1: 阶段定义缺少退出规则字段，失败
  - AC-045-1/E2: 阶段定义引用不存在的规则编号，失败
- AC-045-2: 项目配置可新增阶段，或在已有阶段的进入、退出规则列表中追加规则；移除内置规则必须引用一条 ADR。
  - AC-045-2/N1: 项目配置新增"发布"阶段，顺序排在实现之后，`harness check` 通过，`harness phase list` 中出现该阶段
  - AC-045-2/N2: 项目配置给架构阶段的退出规则追加一条项目规则，推进时该规则被执行
  - AC-045-2/E1: 项目配置移除内置规则且没有引用 ADR，失败
  - AC-045-2/E2: 新增阶段与已有阶段同名，失败
- AC-045-3: 当前阶段记录在项目状态文件中，只能通过 `harness phase next` 推进；推进要求当前阶段全部退出规则和下一阶段全部进入规则通过，并要求交互式终端。
  - AC-045-3/N1: 规则全部通过，人在终端执行 `harness phase next`，当前阶段前进一步
  - AC-045-3/E1: 当前阶段有退出规则未通过，拒绝推进并列出未通过的规则
  - AC-045-3/E2: 非交互环境执行 `harness phase next`，拒绝
  - AC-045-3/E3: 代理编辑项目状态文件中的当前阶段，门禁拒绝
  - AC-045-3/B1: 已处于最后一个阶段时执行 `harness phase next`，提示已是最后阶段，退出码非 0
- AC-045-4: 门禁按当前阶段的可写产物路径判定产物写入；源码写入仍按 FR-012 判定。
  - AC-045-4/N1: 规划阶段写入 `docs/tasks.md`，放行
  - AC-045-4/E1: 需求阶段写入 `docs/tasks.md`，拒绝并给出当前阶段的可写路径
  - AC-045-4/B1: 实现阶段写入 `docs/PRD.md`，放行（实现阶段的可写路径包含 PRD，需求变更走 CHG）

### FR-046 项目自定义规则
- Status: Active
- Release: 4
- Priority: P1
- Replaces: FR-054

使用 harness 的项目不重新编译即可增加硬检测规则。

- AC-046-1: 支持声明式规则：必填字段、枚举取值、引用存在、禁用正则，作用于指定产物类型或路径 glob。
  - AC-046-1/N1: 声明"所有 FR 必须有 Owner 字段"，缺少该字段的 FR 被报告
  - AC-046-1/N2: 声明对 `internal/**` 禁用正则 `fmt\.Println`，命中的文件与行号被报告
  - AC-046-1/E1: 规则声明了不支持的类型，`harness check` 失败
- AC-046-2: 支持外部命令规则：harness 通过标准输入传入项目模型 JSON，命令通过标准输出返回违规 JSON 数组（文件、行号、消息、修复建议）。外部命令规则在全量检查与批准前检查中运行，写入门禁不运行；超时默认 30 秒；命令退出码非 0、超时或输出不合法时检查失败。
  - AC-046-2/N1: 外部命令返回一条违规，`harness check` 以该规则编号报告这条违规及其文件与行号
  - AC-046-2/N2: 外部命令返回空数组，通过
  - AC-046-2/E1: 命令输出不是合法的违规 JSON，失败并给出输出开头
  - AC-046-2/E2: 命令退出码为 2，失败并给出标准错误末尾
  - AC-046-2/E3: 命令运行超过 30 秒，失败并提示超时
  - AC-046-2/B1: 代理写入文档时，写入门禁不运行外部命令规则
- AC-046-3: 自定义规则必须在项目配置中登记，纳入锁文件（见 FR-041）；外部命令规则引用的脚本文件内容一并纳入。
  - AC-046-3/N1: 登记后的规则在 `harness check` 中运行
  - AC-046-3/E1: 修改规则定义后没有执行 `harness lock`，检查报告锁文件不一致
  - AC-046-3/E2: 修改外部命令规则的脚本后没有执行 `harness lock`，检查报告锁文件不一致
- AC-046-4: 每条自定义规则必须提供至少一个违规样本和一个合规样本；`harness check` 先运行样本，违规样本未被报告或合规样本被报告时，判定该规则失效并失败。
  - AC-046-4/N1: 样本符合预期，规则正常运行
  - AC-046-4/E1: 违规样本未被报告，判定规则失效并失败
  - AC-046-4/E2: 规则没有合规样本，失败
  - AC-046-4/B1: 外部命令规则同样先运行样本，违规样本未被报告时失效
- AC-046-5: 自定义规则编号使用项目前缀，与内置规则编号冲突或没有前缀时失败。
  - AC-046-5/N1: 规则编号 `acme.01`，通过
  - AC-046-5/E1: 规则编号 `prd.01` 与内置规则冲突，失败
  - AC-046-5/E2: 规则编号 `01` 没有前缀，失败
- AC-046-6: 外部命令规则不得联网，由文档约定，harness 不强制。
  - AC-046-6/N1: 自定义规则的文档写明外部命令规则不得联网
  - AC-046-6/B1: 外部命令规则的脚本访问网络，harness 不检测也不拦截，照常按命令输出判定
- AC-046-7: 自定义规则可登记为某类批准单位（需求、设计元素、ADR、任务、文件正文）的批准前检查；批准该类单位时与内置规则一起运行，未通过时拒绝批准。取代 Release 1 中"在阶段的进入、退出规则中追加规则"的扩展方式。
  - AC-046-7/N1: 项目登记一条设计元素的批准前检查，批准一个违反它的模块时被拒绝并给出该规则编号
  - AC-046-7/N2: 同一条规则不影响需求的批准
  - AC-046-7/E1: 登记的批准单位类型不存在，`harness check` 失败

### FR-047 按条目批准
- Status: Active
- Release: 2
- Priority: P0
- Replaces: FR-038, AC-037-3, AC-024-1

批准的单位从整个产物文件改为条目（TERM-027），下游只能建立在已批准的上游之上。改动一条需求只让这一条及依赖它的设计、任务失效，其余工作不受影响；代理可以随时起草，但草稿上建立不了任何东西。

- AC-047-1: 锁文件按批准单位记录批准：单位编号、批准时的规范化内容哈希、批准人、时间，以及批准时所依赖上游单位的哈希。Status 字段与变更日志不计入哈希。
  - AC-047-1/N1: 批准后修改 FR-002 的一条验收标准，只有 FR-002 的批准失效，PRD 中其他需求仍为已批准
  - AC-047-1/N2: 修改 PRD 的背景段落，`docs/PRD.md#正文` 的批准失效，各需求仍为已批准
  - AC-047-1/N3: 批准后在依赖白名单 `docs/dependencies.md` 新增一行，`docs/dependencies.md#正文` 的批准失效
  - AC-047-1/B1: 批准后只改空白字符，批准仍有效
  - AC-047-1/E1: 新增的 FR 在批准前为未批准，`harness check` 列出它
- AC-047-2: `harness approve <产物路径、prd 或单位编号>` 列出范围内新增、修改、批准失效的单位并显示自上次批准以来的差异，一次确认批准全部列出的单位；只运行这些单位自身及其上游的检查，不要求下游已覆盖（需求未被设计覆盖不阻止批准需求）。沿用 AC-037-1 的交互式终端要求。
  - AC-047-2/N1: `harness approve prd` 列出新增的 FR-047 与修改的 FR-037 及差异，确认后两条都记为已批准
  - AC-047-2/N2: `harness approve FR-047` 只批准这一条
  - AC-047-2/E1: 列出的单位中有一条检查失败，拒绝批准并列出失败项，锁文件不变
  - AC-047-2/B1: 范围内没有待批准的单位时提示无可批准内容，退出码 0，锁文件不变
- AC-047-3: 批准链：设计元素只有在其 Covers、Relates 引用的单位都已批准时才能批准；任务只有在其 Covers、Design、Flow 引用的单位都已批准时才能批准。下游批准后上游内容变化或批准失效，下游视为批准失效，并报告是哪个上游单位引起的。
  - AC-047-3/N1: FR-002 已批准，覆盖它的 MOD-02 批准成功
  - AC-047-3/E1: MOD-02 覆盖未批准的 FR-050，拒绝批准 MOD-02 并列出 FR-050
  - AC-047-3/E2: MOD-02 批准后 FR-002 被修改，检查报告 MOD-02 批准失效，原因为 FR-002 已变化
  - AC-047-3/B1: MOD-02 批准后 FR-002 只改空白字符，MOD-02 仍有效
- AC-047-4: 任务只有在自身及整条上游链都处于有效批准状态、关联需求没有 Open 的待澄清项时才能进入 InProgress；门禁在源码写入时检查当前 InProgress 任务的批准链，失效时拒绝写入并给出失效的单位。
  - AC-047-4/N1: 任务与上游全部有效批准，改为 InProgress 并写入范围内源码，通过
  - AC-047-4/E1: 任务未批准时改为 InProgress，失败
  - AC-047-4/E2: 任务进行中，其引用的 MOD-02 覆盖的 FR-002 被修改，写入任务范围内源码被门禁拒绝并说明 FR-002 已变化
  - AC-047-4/E3: 待澄清项 OQ-3 关联 FR-002 且 Open，关联 FR-002 的任务改为 InProgress，失败
- AC-047-5: 代理可以随时新增或修改未批准的单位；修改已批准的单位使其批准失效。批准仍只能由人完成（AC-037-2）。
  - AC-047-5/N1: 实现过程中代理在 PRD 新增一条 FR 草稿，门禁放行；覆盖它的任务不能进入 InProgress
  - AC-047-5/E1: 代理修改已批准任务的 Scope，该任务批准失效，门禁拒绝写入该任务范围内的源码
- AC-047-6: Release 1 格式的锁文件由 `harness lock` 一次性迁移：仍有效的按文件批准换算为该文件内全部单位的批准，已失效的文件中的单位均为未批准；迁移结果写入锁文件的审计记录。
  - AC-047-6/N1: PRD 与架构按文件批准有效，迁移后其中每条需求、设计元素都为已批准
  - AC-047-6/E1: 架构声明的按文件批准已失效，迁移后其中的设计元素均为未批准
  - AC-047-6/B1: 已是新格式的锁文件再次执行 `harness lock`，批准记录不变

### FR-048 取消流程阶段
- Status: Active
- Release: 2
- Priority: P0
- Replaces: FR-045, NFR-008

去掉"当前阶段"：什么时候能写什么、能不能开工，都由批准状态决定（FR-047）。

- AC-048-1: 删除阶段定义与 `harness phase` 命令；锁文件中的当前阶段字段被忽略，`harness lock` 时删除。
  - AC-048-1/N1: 执行 `harness phase list`，提示命令已删除并说明改由批准状态判定，退出码非 0
  - AC-048-1/B1: 锁文件含 `phase` 字段时 `harness check` 通过，`harness lock` 后该字段消失
- AC-048-2: 门禁不再按阶段判定产物写入：`docs/` 下的产物任何时候都可写，保护文件仍按 AC-025-4、AC-037-2 判定；源码写入按 FR-012 与 AC-047-4 判定。
  - AC-048-2/N1: 项目尚无已批准的需求时写入 `docs/tasks.md`，放行；其中的任务不能进入 InProgress
  - AC-048-2/E1: 代理把 PRD 的 Status 改为 Approved，仍被拒绝
- AC-048-3: 会话开始时注入批准状态摘要，取代当前阶段：未批准与批准失效的单位数、可以开工的任务、InProgress 任务、未通过的检查、Open 的待澄清项；并给出建议使用的 skill（有未批准需求时为 clarify，需求已批准而设计未覆盖时为 architect，设计已批准而任务未覆盖时为 plan，有可开工任务时为 implement）。
  - AC-048-3/N1: 有 2 条未批准需求、1 个可开工任务时，注入内容包含这两项数量并建议 clarify
  - AC-048-3/B1: 空项目注入"无已批准的需求，建议 clarify"

### FR-049 版本信息
- Status: Active
- Release: 2
- Priority: P2

能确认当前使用的 harness 版本，判断 hook 调用的是不是预期的二进制。

- AC-049-1: `harness version` 与 `harness --version` 输出 `harness <版本>` 并以退出码 0 退出。发布构建输出发布版本号；从源码 `go install` 构建时输出模块版本，没有模块版本时输出提交哈希前 12 位，构建时工作区有未提交改动则附加 `-dirty`；都取不到时输出 `dev`。
  - AC-049-1/N1: 发布流程构建的 v0.1.4 二进制输出 `harness 0.1.4`
  - AC-049-1/N2: 在仓库中执行 `go install ./cmd/harness` 后，输出包含当前提交哈希的前 12 位
  - AC-049-1/B1: 构建时工作区有未提交改动，输出以 `-dirty` 结尾
  - AC-049-1/E1: `harness version extra` 带多余参数，退出码非 0 并提示用法
- AC-049-2: `harness help` 与未知命令的用法提示中列出 version 命令。
  - AC-049-2/N1: `harness help` 的输出包含 version
  - AC-049-2/E1: 执行未知命令，错误输出的用法提示包含 version

### FR-050 机械改动任务
- Status: Active
- Release: 2
- Priority: P1
- Replaces: AC-011-3, AC-011-6, AC-013-4

模块改名这类机械改动会改到全部模块、几百行 import，却不对应任何调用流程。给它一个受约束的通道：免于模块范围与行数限制，但提交只能做声明过的路径替换，由规则逐行校验。

- AC-050-1: 任务可声明 `Kind: mechanical` 与一条或多条 `Rewrite: <旧路径前缀> -> <新路径前缀>`，并在 Relates 中引用说明改动原因的 ADR；Design 字段可为空。缺少 Rewrite 或 ADR 时失败。
  - AC-050-1/N1: 任务声明 `Kind: mechanical`、`Rewrite: harness -> github.com/donkeydluffy/harness` 并引用 ADR-009，通过
  - AC-050-1/E1: 机械改动任务没有 Rewrite，失败
  - AC-050-1/E2: 机械改动任务没有引用 ADR，失败
- AC-050-2: 非机械改动任务的约束不变：文件范围须落在关联模块的路径内；跨模块的任务须引用一个调用流程，且涉及的模块都在该流程中；单个提交改动的行数（不含产物文件和生成文件）不超过配置上限（默认 400）。机械改动任务免于这三项。
  - AC-050-2/N1: 普通任务的文件范围全部在关联模块内，通过
  - AC-050-2/E1: 普通任务的文件范围包含关联模块之外的文件，失败
  - AC-050-2/E2: 普通任务跨 2 个模块且没有引用调用流程，失败
  - AC-050-2/E3: 普通任务的提交改动 401 行，失败并给出行数和上限
  - AC-050-2/B1: 机械改动任务的文件范围跨 14 个模块且没有引用调用流程，通过
  - AC-050-2/B2: 机械改动任务的提交改动 900 行 import，通过
- AC-050-3: 机械改动任务的提交只能改动 import 语句中的路径与模块声明行（如 go.mod 的 module 行），且每处改动都是把某条 Rewrite 的旧前缀替换为新前缀；改动其他行、新增或删除源文件时失败，产物文件与生成文件仍豁免。import 语句的识别由语言配置包提供（FR-014），Release 2 内置 Go。
  - AC-050-3/N1: 提交把 40 个文件中的 `"harness/internal/` 改为 `"github.com/donkeydluffy/harness/internal/`，并改 go.mod 的 module 行，通过
  - AC-050-3/E1: 提交在改 import 之外改动了一行函数体，失败并给出文件与行号
  - AC-050-3/E2: 提交中的 import 改动不符合任何 Rewrite（替换成了别的前缀），失败
  - AC-050-3/E3: 提交新增了一个源文件，失败
  - AC-050-3/B1: 提交同时改动了 `docs/` 下的产物文件，通过

### FR-051 CI 固定 harness 版本
- Status: Active
- Release: 2
- Priority: P1

用户项目的 CI 使用与生成文件一致的 harness 版本，不随 `@latest` 漂移，也不要求安装 Go 工具链。

- AC-051-1: `harness init` 生成的 CI 配置下载生成时所用 harness 版本的发布包（按 CI 运行平台选择归档），用发布附带的 checksums.txt 校验后使用；CI 中不需要 Go 工具链。
  - AC-051-1/N1: 用 0.2.0 版本生成 GitHub Actions 配置，其中下载 `harness_0.2.0_linux_amd64.tar.gz` 并校验
  - AC-051-1/N2: 用 0.2.0 版本生成 GitLab CI 配置，同样固定为 0.2.0 并校验
  - AC-051-1/E1: 下载的归档与 checksums.txt 不符，CI 中安装步骤失败，后续检查不运行
- AC-051-2: 生成时 harness 没有发布版本号（`dev` 或带 `-dirty`）且项目不是 harness 自身仓库时，`harness init` 退出码非 0、不写入任何文件，并提示改用发布版或用 `--ci-version <版本>` 指定；harness 自身仓库仍在 CI 中从当前提交的源码构建；构建前给当前提交打一个临时的发布版本 tag（只在 CI 的工作区中，不推送），未打 tag 的提交也按发布构建的版本运行测试。
  - AC-051-2/N1: 从源码构建的 harness 执行 `harness init --lang go --ci-version 0.2.0`，CI 配置固定为 0.2.0
  - AC-051-2/E1: 从源码构建的 harness 执行 `harness init --lang go`，退出码非 0，目录中没有新文件，提示中包含 `--ci-version`
  - AC-051-2/B1: 在 harness 自身仓库中用从源码构建的 harness 执行 init，照常生成从源码构建的 CI 配置
  - AC-051-2/B2: harness 自身仓库生成的 CI 配置中，构建 harness 与运行测试之前给当前提交打临时的发布版本 tag
- AC-051-3: cfg.02 校验 CI 配置时，以配置中固定的版本为准生成期望内容；本地 harness 是发布版且版本与 CI 固定版本不同时，cfg.02 报告两个版本并提示重新运行 `harness init` 生成 CI 配置；本地 harness 没有发布版本号时不比较版本。
  - AC-051-3/N1: 本地 0.2.0，CI 固定 0.2.0，内容一致，通过
  - AC-051-3/E1: 本地升级到 0.3.0，CI 仍固定 0.2.0，cfg.02 报告"CI 固定 0.2.0，本地 0.3.0"并提示重新生成
  - AC-051-3/B1: 本地为从源码构建的 harness，CI 固定 0.2.0 且其余内容一致，通过

### FR-052 Go 接口签名与设计一致
- Status: Active
- Release: 2
- Priority: P0
- Replaced-By: FR-009, FR-018

代码中的接口必须与详细设计中的签名一致，接口变化必须登记。Release 2 只支持 Go 源码；其他语言、契约文件与模块负责人通知在 Release 3 由 FR-009、FR-018 完成。

- AC-052-1: Go 代码用紧邻声明之前的 `// harness:IF-n` 注释标记接口实现处。设计中的接口在代码里没有锚点、同一接口有多个锚点、或锚点位于接口所属模块的路径之外时失败。
  - AC-052-1/N1: IF-001 属于 MOD-01，其实现位于 MOD-01 路径内并带锚点，通过
  - AC-052-1/E1: 设计中有 IF-002，代码中没有它的锚点，失败并列出 IF-002
  - AC-052-1/E2: IF-001 有两个锚点，失败并给出两处位置
  - AC-052-1/E3: IF-001 的锚点位于 MOD-02 的路径内，失败
- AC-052-2: `harness snapshot` 从锚点处提取 Go 声明的签名（函数、方法、类型、接口；去掉注释与函数体，空白规范化），写入提交到仓库的接口快照文件；同一份代码多次提取结果逐字节一致。
  - AC-052-2/N1: 提取 IF-001 的函数签名写入快照
  - AC-052-2/B1: 连续提取两次，快照逐字节一致
  - AC-052-2/B2: 只改函数体与注释，快照不变
- AC-052-3: 详细设计中接口代码块的签名与快照中同一接口的签名规范化后不一致时失败，并给出两边的签名。
  - AC-052-3/N1: 两边签名一致，通过
  - AC-052-3/E1: 代码中的函数多了一个参数，失败并给出设计签名与代码签名
  - AC-052-3/B1: 两边只有空白与注释不同，通过
- AC-052-4: 快照中的接口签名与锁文件不一致，且变更日志中没有引用该接口的新 CHG 条目或 ADR 时失败；删除接口或修改签名的 CHG 条目须标注 Breaking。失败信息列出依赖该接口所属模块的下游模块。
  - AC-052-4/N1: 修改 IF-001 的签名并登记标注 Breaking 的 CHG，通过
  - AC-052-4/E1: 修改 IF-001 的签名且没有 CHG，失败并列出依赖 MOD-01 的模块
  - AC-052-4/E2: 修改签名的 CHG 没有标注 Breaking，失败
  - AC-052-4/B1: 新增接口 IF-009 并登记未标注 Breaking 的 CHG，通过

### FR-053 Go 模块依赖约束
- Status: Active
- Release: 2
- Priority: P0
- Replaced-By: FR-008

`harness check deps` 校验 Go 代码的实际依赖与架构声明一致，规则计入全量检查。其他语言在 Release 3 由 FR-008 完成。

- AC-053-1: 非测试的 Go 文件中，从模块 A 到模块 B 的 import，若 B 既不是 A 也不在 A 的 Depends 中，失败并给出文件与行号。标准库与第三方包不检查；测试文件（`_test.go`）中的 import 不受约束。
  - AC-053-1/N1: MOD-02 import MOD-01，且 MOD-01 在 MOD-02 的 Depends 中，通过
  - AC-053-1/E1: MOD-01 import MOD-02，而 MOD-02 不在 MOD-01 的 Depends 中，失败并给出文件与行号
  - AC-053-1/B1: 模块内部的 import 与标准库、第三方包的 import，通过
  - AC-053-1/B2: 测试文件中跨模块的 import，通过
- AC-053-2: 项目配置 sourcePaths 范围内不属于任何模块路径的源文件报告为未归属文件并失败；sourcePaths 之外的文件不检查。
  - AC-053-2/N1: 全部源文件都属于某个模块，通过
  - AC-053-2/E1: `internal/x/y.go` 不在任何模块的路径内，失败并列出该文件
  - AC-053-2/B1: sourcePaths 之外的 `scripts/a.go` 不属于任何模块，通过
- AC-053-3: 模块 Depends 中声明的依赖在该模块的非测试代码中从未被 import 时，报告为过时声明并失败。
  - AC-053-3/N1: 声明的依赖都被使用，通过
  - AC-053-3/E1: MOD-02 声明依赖 MOD-03 但从未 import，失败
  - AC-053-3/B1: 对 MOD-03 的 import 只出现在测试文件中，仍报告为过时声明

### FR-054 声明式自定义规则
- Status: Active
- Release: 2
- Priority: P1
- Replaced-By: FR-046

项目不重新编译即可增加声明式硬检测规则，并可把规则登记为批准前检查。外部命令规则在 Release 3 由 FR-046 完成，全量检查在 Release 2 不运行外部程序。

- AC-054-1: 支持声明式规则：必填字段、枚举取值、引用存在、禁用正则，作用于指定产物类型或路径 glob。
  - AC-054-1/N1: 声明"所有 FR 必须有 Owner 字段"，缺少该字段的 FR 被报告
  - AC-054-1/N2: 声明对 `internal/**` 禁用正则 `fmt\.Println`，命中的文件与行号被报告
  - AC-054-1/E1: 规则声明了不支持的类型，`harness check` 失败
- AC-054-2: 自定义规则必须在项目配置中登记，纳入锁文件（FR-041）。
  - AC-054-2/N1: 登记后的规则在 `harness check` 中运行
  - AC-054-2/E1: 修改规则定义后没有执行 `harness lock`，检查报告锁文件不一致
- AC-054-3: 每条自定义规则必须提供至少一个违规样本和一个合规样本；`harness check` 先运行样本，违规样本未被报告或合规样本被报告时，判定该规则失效并失败。
  - AC-054-3/N1: 样本符合预期，规则正常运行
  - AC-054-3/E1: 违规样本未被报告，判定规则失效并失败
  - AC-054-3/E2: 规则没有合规样本，失败
- AC-054-4: 自定义规则编号使用项目前缀，与内置规则编号冲突或没有前缀时失败。
  - AC-054-4/N1: 规则编号 `acme.01`，通过
  - AC-054-4/E1: 规则编号 `prd.01` 与内置规则冲突，失败
  - AC-054-4/E2: 规则编号 `01` 没有前缀，失败
- AC-054-5: 自定义规则可登记为某类批准单位（需求、设计元素、ADR、任务、文件正文）的批准前检查；批准该类单位时与内置规则一起运行，未通过时拒绝批准。
  - AC-054-5/N1: 项目登记一条设计元素的批准前检查，批准一个违反它的模块时被拒绝并给出该规则编号
  - AC-054-5/N2: 同一条规则不影响需求的批准
  - AC-054-5/E1: 登记的批准单位类型不存在，`harness check` 失败

### FR-055 启动与冒烟测试命令
- Status: Active
- Release: 2
- Priority: P1
- Replaced-By: FR-027

让代理能启动并验证应用，而不只是编译通过。性能阈值与截图验收在 Release 3 由 FR-027 完成。

- AC-055-1: 项目配置声明启动命令与冒烟测试命令；任务列表中已有 Done 的任务而缺少声明时失败。没有可启动应用的项目（如库）把启动命令声明为 `none` 并写明原因。
  - AC-055-1/N1: 声明了启动与冒烟测试命令，通过
  - AC-055-1/E1: 已有 Done 的任务，项目配置没有冒烟测试命令，失败
  - AC-055-1/B1: 库项目声明启动命令为 `none` 并写明原因，通过
  - AC-055-1/E2: 启动命令为 `none` 但没有原因，失败
- AC-055-2: `harness check smoke` 运行冒烟测试命令，退出码非 0 时失败并输出命令的最后 50 行输出；生成的 CI 配置在 `harness check` 之前运行它。冒烟测试运行外部程序，不计入全量检查。
  - AC-055-2/N1: 冒烟测试命令退出码 0，通过
  - AC-055-2/E1: 冒烟测试命令退出码 1，失败并输出最后 50 行
  - AC-055-2/B1: 生成的 GitHub Actions 配置中冒烟测试步骤位于 `harness check` 之前

### FR-056 批准与命令后恢复互不覆盖
- Status: Active
- Release: 2
- Priority: P0

人在终端批准时，代理可能正在执行命令；命令结束后门禁把范围外与受保护文件恢复为命令前的内容，人同时写入的锁文件会被覆盖（DEBT-021）。批准要避开正在执行的代理命令，被恢复的内容要能找回。

- AC-056-1: 代理的命令正在执行（门禁已记录命令前快照、尚未完成命令后比对）时，`harness approve` 提示人等待并在命令结束后继续；写入锁文件前再确认一次没有正在执行的命令。命令前快照早于 10 分钟前时不再等待，询问人是否继续（快照可能是代理异常退出后留下的）。
  - AC-056-1/N1: 没有正在执行的代理命令，`harness approve` 不等待，直接列出待批准单位
  - AC-056-1/E1: 代理命令正在执行时执行 `harness approve`，提示等待；命令结束后列出待批准单位并照常确认
  - AC-056-1/B1: 命令前快照早于 10 分钟前，询问人是否继续；输入 y 照常批准，输入 n 退出且锁文件不变
  - AC-056-1/B2: 代理的 Bash 命令以非 0 退出（Claude Code 触发 PostToolUseFailure），门禁照常做命令后比对并清除命令前快照，随后执行 `harness approve` 不等待
- AC-056-2: 命令后比对把文件恢复为命令前状态或删除命令新建的文件之前，把文件当前的内容另存到 `.harness/session/restored/<时间>/<仓库相对路径>`（门禁运行时目录，代理不能写入）；反馈给代理的恢复报告列出另存的位置。另存的文件只用于找回，门禁不会把它写回仓库。
  - AC-056-2/N1: 代理命令改动了范围外的源文件，恢复后另存目录中有改动后的内容，恢复报告列出另存路径
  - AC-056-2/B1: 代理命令新建的范围外文件被删除前另存
  - AC-056-2/E1: 命令执行期间锁文件被改动，恢复后另存的副本保留改动后的内容，恢复报告提示由人在终端把它复制回去

### FR-057 进度文件"未完成"段的边界
- Status: Active
- Release: 2
- Priority: P1

会话结束检查写入、清除"未完成"段时，不能改动段外的进度记录（DEBT-020）。

- AC-057-1: 进度文件的"未完成"段从 `## 未完成` 标题行开始，到下一个任意级别的标题或文件末尾结束；门禁写入的段正文不含标题。替换或清除该段时，段外的内容保持不变。
  - AC-057-1/N1: 段后追加了 `### 2026-11-28 T-3` 的进度记录，检查通过后清除该段，T-3 的记录保留
  - AC-057-1/N2: 段后有进度记录时再次阻止结束，只替换段正文，段后的记录保留
  - AC-057-1/B1: 段位于文件末尾，清除后段前的内容不变

### FR-058 门禁的项目根
- Status: Active
- Release: 2
- Priority: P1

门禁从代理的当前目录向上查找项目根；仓库中含 `docs/PRD.md` 的子目录（如脚手架模板）不能被当作项目根（DEBT-019）。

- AC-058-1: 项目根是从代理的当前目录向上最近的含 `harness.json` 的目录；没有时为最近的 git 仓库根；都没有时为当前目录。
  - AC-058-1/N1: 代理停在含 `docs/PRD.md` 的模板子目录中执行命令，项目根为其上级含 `harness.json` 的仓库根，命令前快照建在仓库根的 `.harness/` 下
  - AC-058-1/B1: git 仓库的子目录含 `harness.json`，项目根为该子目录
  - AC-058-1/B2: git 仓库中没有 `harness.json`，项目根为 git 仓库根

### FR-059 Rust 语言支持
- Status: Active
- Release: 7
- Priority: P1

经扩展点 EXT-01 新增 Rust：语言识别、语言配置包、import 与接口提取、依赖清单、覆盖率采集，`harness init --lang rust` 可用。只新增 Rust 语言包目录、Rust 模板目录并在语言注册表中登记一行（NFR-006）。

- AC-059-1: `harness init --lang rust` 生成的项目配置含 Rust 的源码路径与各工具命令，缺失时生成 rustfmt.toml、nextest 配置（.config 目录下的 nextest.toml，ci 配置输出 JUnit 报告）与 Rust 约定文档；已有的文件不覆盖。生成的 CI 测试步骤准备 Rust 工具：环境中没有 cargo 时用 rustup 安装 stable 最小工具链（含 clippy、rustfmt、llvm-tools-preview）并在同一 shell 中生效，已有 rustup 时补装 llvm-tools-preview；再安装 cargo-nextest 与 cargo-llvm-cov 的预编译包，然后运行 `cargo nextest run --profile ci`，JUnit 报告复制到 testReports 路径下。之后的 lint、unit 步骤使用这些工具。
  - AC-059-1/N1: 空目录中 `harness init --lang rust` 生成 rustfmt.toml、nextest 配置与 Rust 约定文档，项目配置的 languages 含 rust
  - AC-059-1/N2: 生成的 GitHub Actions 配置中，测试步骤先安装 cargo-nextest 再运行 `cargo nextest run --profile ci`
  - AC-059-1/B1: 已有 rustfmt.toml 时 init 不改动它，内容逐字节不变
  - AC-059-1/N3: 生成的 GitLab CI 配置中，测试步骤在没有 cargo 时用 rustup 安装含 llvm-tools-preview 的工具链，并在运行测试前安装 cargo-llvm-cov 的预编译包
- AC-059-2: `harness check lint` 对 Rust 运行 `cargo fmt --check`（列出未格式化的文件）与 `cargo clippy --message-format=short -- -D warnings`（文件:行:列: 消息），问题写入 lint 报告；cargo 未安装时给出 rustup 的安装提示并失败。
  - AC-059-2/N1: 一个未格式化的 .rs 文件，lint 报告列出该文件与工具 cargo fmt
  - AC-059-2/N2: clippy 报告的警告带文件与行号写入 lint 报告
  - AC-059-2/E1: 未安装 cargo，`harness check lint` 失败并给出 rustup 的安装命令
- AC-059-3: Rust 源文件（.rs）的注释识别 `//`、`///`、`//!` 与可嵌套的块注释；字符串字面量（含 raw string，如 r#"…"#）中的内容不算注释；生命周期（如 'a）不被当成字符字面量的开头。
  - AC-059-3/N1: `///` 文档注释与嵌套块注释中的 TODO 未引用技术债，debt.02 报告该行
  - AC-059-3/B1: 字符串 "// TODO" 与 raw string r#"/* TODO"# 中的内容不算注释，不报告
  - AC-059-3/B2: 同一行先出现生命周期 'a，后出现 `// TODO` 注释，注释仍被识别并报告
- AC-059-4: tests 目录下的 .rs 文件为集成测试；src 目录下首个条目为 `#![cfg(test)]`（整个文件只在测试时编译）、或文件名为 tests.rs、以 _test.rs 或 _tests.rs 结尾的文件为单元测试。源文件中内联的 `#[cfg(test)] mod tests { … }` 不改变文件的分类：文件仍按源文件参与依赖、锚点与变异测试检查，其中的测试从测试报告追溯。带 `#[test]` 或 `#[tokio::test]` 等测试属性的函数名为测试名。引用用例的测试函数加 `#[allow(non_snake_case)]`，nextest JUnit 报告中 mod::path::函数名 形式的测试名按函数名中的用例编号追溯。
  - AC-059-4/N1: tests 目录下的 `fn init_AC_001_1_N1` 带 `#[test]`，报告中测试名为 init::init_AC_001_1_N1 且通过，AC-001-1/N1 视为已覆盖
  - AC-059-4/N2: src 目录下的 store/tests.rs 识别为单元测试，其中 `#[tokio::test]` 的函数名被识别为测试名
  - AC-059-4/B1: tests 目录下的辅助模块文件不含测试属性，不产生测试名
  - AC-059-4/B2: src 目录下的 store.rs 含锚点与内联的 `#[cfg(test)] mod tests`，按源文件处理，锚点被提取，`use` 参与依赖检查
- AC-059-5: Rust 的 import 提取识别 `use` 与 `mod` 声明：crate::、self::、super:: 与 `mod x;` 解析为同一 crate 内的源文件或目录；Cargo.toml 中以 path 引入的 workspace 内其他 crate 解析为该 crate 的源码目录；标准库与第三方 crate 不解析。Cargo.toml 的 [package] name 为模块声明；harness:IF-n 锚点后的 pub fn、pub trait、pub struct、pub enum 声明到 `{` 或 `;` 为止作为接口签名。
  - AC-059-5/N1: src/api.rs 中 `use crate::store::Db;` 解析为 src/store.rs，api 所在模块依赖 store 所在模块
  - AC-059-5/N2: workspace 中 api crate 的 Cargo.toml 以 path 依赖 core crate，`use core_lib::X;` 解析为 core crate 的源码目录
  - AC-059-5/E1: 依赖方向违反架构声明（未在 Depends 中声明的模块），deps.01 报告该 use 所在行
  - AC-059-5/B1: `use std::fmt;` 与 `use serde::Serialize;` 不解析为仓库路径，不产生模块依赖
  - AC-059-5/N3: 锚点后的 `pub fn save(&self, item: Item) -> Result<(), Error> {` 记录签名 `pub fn save(&self, item: Item) -> Result<(), Error>`，签名变化时接口快照报告变更
- AC-059-6: Cargo.toml 的 dependencies、dev-dependencies、build-dependencies 与 workspace.dependencies 中新增的 crates.io 依赖按 AC-026-1 检查白名单；`harness audit deps` 查询 crates.io（请求带 User-Agent），首次发布时间取 crate 的 created_at。path、git 依赖与 `workspace = true` 的引用不检查。
  - AC-059-6/N1: Cargo.toml 新增 serde，白名单中有该包并引用 ADR，通过
  - AC-059-6/E1: Cargo.toml 新增 anyhow，白名单中没有，失败并给出 Cargo.toml 中该依赖的行号
  - AC-059-6/E2: crate 在 crates.io 不存在，`harness audit deps` 失败并列出该包
  - AC-059-6/B1: 新增 `core_lib = { path = "../core" }` 与 `tokio = { workspace = true }`，不检查，通过
- AC-059-7: `harness check unit` 对 Rust 用 cargo-llvm-cov 配合 nextest 按接口运行单元测试并采集行覆盖率，判定锚点函数的入口行是否执行、计算模块行覆盖率（AC-021-2、AC-021-3）。cargo-llvm-cov 未安装时失败并给出安装命令。
  - AC-059-7/N1: `save_IF_002` 测试调用了锚点函数，unit 报告记录入口行已执行
  - AC-059-7/E1: `save_IF_002` 只调用了别的函数，失败并说明该测试没有调用 IF-002
  - AC-059-7/E2: 未安装 cargo-llvm-cov，`harness check unit` 失败并给出安装命令
  - AC-059-7/B1: Rust 与 Go 混合的项目，两种语言的覆盖率都计入各自模块
- AC-059-8: `harness check mutation` 对 Rust 改动的源文件运行 cargo-mutants；未安装时按 AC-023-2 输出说明与安装命令并跳过。
  - AC-059-8/N1: 改动一个 .rs 文件，mutation 只对该文件运行 cargo-mutants
  - AC-059-8/E1: 未安装 cargo-mutants，输出说明与安装命令并跳过，退出码 0

### FR-060 新仓库的基线
- Status: Active
- Release: 8
- Priority: P0

刚 `git init` 的仓库还没有任何提交，基线分支无从配置；pkg.01 与 test.06 在这种仓库里不应阻断流程。

- AC-060-1: 仓库还没有任何提交（HEAD 无法解析）时，pkg.01 与 test.06 跳过，检查输出说明"仓库还没有提交，跳过相对基线的比较"，不计为失败，会话结束检查不因它们阻止结束。有提交但基线分支不存在时仍按 AC-022-3/B1 失败。
  - AC-060-1/N1: 刚 `git init` 并运行 `harness init` 的仓库，`harness check` 中 pkg.01 与 test.06 显示跳过及原因，退出码不受这两条影响
  - AC-060-1/E1: 有一个提交、baseline 为不存在的 `origin/main`，pkg.01 失败并提示配置 baseline
  - AC-060-1/B1: 没有提交的仓库，会话结束检查不因 pkg.01、test.06 阻止结束
- AC-060-2: `harness init` 生成项目配置时按仓库状态写入 baseline：有名为 origin 的远端时取 `origin/<远端默认分支>`（取不到默认分支时用 `origin/main`）；没有远端时取本地当前分支名（尚无提交时取 git 配置的默认分支名，未配置时为 main）。项目配置中已有 baseline 时不改动。
  - AC-060-2/N1: 有 origin 远端且默认分支为 main 的仓库，生成的 baseline 为 `origin/main`
  - AC-060-2/N2: 没有远端、当前分支为 main 且已有提交的仓库，生成的 baseline 为 `main`，pkg.01 能求出合并基点
  - AC-060-2/B1: 项目配置中 baseline 已是 `origin/develop`，重新运行 init 后不变

### FR-061 多语言项目与子工程
- Status: Active
- Release: 8
- Priority: P0

支持"一个仓库多种语言、每种语言在自己的子目录"的项目，如 Rust 核心在 crates/、Swift 应用在 apps/apple/、C# 应用在 apps/windows/。

- AC-061-1: 项目配置的 `tools.<语言>` 在 format、lint 之外增加 test（CI 中生成 JUnit 报告的测试命令）、cwd（相对项目根的工作目录）与 runner（CI 运行该语言任务的机器）；未设置的字段取语言配置包的默认值，cwd 默认为项目根，runner 默认 `ubuntu-latest`（语言配置包可声明自己的默认值）。cwd 指向不存在的目录、或含 `..` 越出项目根时 `harness check` 失败。
  - AC-061-1/N1: `tools.rust.cwd` 为 `crates`，`harness check lint` 在 crates 目录运行 `cargo fmt --check`
  - AC-061-1/N2: 项目设置 `tools.go.test`，生成的 CI 测试步骤运行该命令而不是默认命令
  - AC-061-1/E1: `tools.swift.cwd` 为 `apps/missing`，`harness check` 失败并给出该字段
  - AC-061-1/E2: `tools.rust.cwd` 为 `../core`，`harness check` 失败
- AC-061-2: `harness check lint`、`harness check unit`、`harness check mutation` 与 CI 测试步骤对每种声明的语言分别在其 cwd 下运行该语言的工具；工具输出中的文件路径换算为相对项目根的路径后写入报告。`harness check unit` 使用语言配置包的覆盖率采集（需要按测试名过滤与固定的覆盖率格式），不使用 test 字段。
  - AC-061-2/N1: Rust（cwd crates）与 Go（项目根）混合的项目，lint 报告中 crates 下未格式化文件的路径以 `crates/` 开头
  - AC-061-2/N2: 同一项目的 unit 报告中，两种语言的接口入口行与模块覆盖率都被记录
  - AC-061-2/B1: 声明了 Rust 但 cwd 下没有 .rs 源文件，不运行 Rust 工具，通过
- AC-061-3: `harness check lint` 与 `harness check unit` 接受 `--lang <语言>`，只运行该语言并把报告写入 `.harness/reports/lint-<语言>.json` 与 `.harness/reports/unit-<语言>.json`；不带 `--lang` 时行为与报告路径不变。全量检查对每种有源文件的语言，接受覆盖它的全量报告或该语言的报告，二者都缺失或过期时失败（AC-014-5、AC-021-2）。
  - AC-061-3/N1: CI 中 Swift 任务运行 `harness check lint --lang swift`，生成 lint-swift.json，只含 Swift 的问题
  - AC-061-3/N2: 只有 lint-rust.json 与 lint-swift.json、没有 lint.json 的 Rust+Swift 项目，两份报告都最新且无问题，全量检查通过
  - AC-061-3/E1: 缺少 lint-swift.json 也没有 lint.json，全量检查失败并提示运行 `harness check lint --lang swift`
- AC-061-4: `harness init` 生成的 CI 配置按语言生成任务：每种语言一个任务，在该语言的 runner 上准备工具、运行测试、运行 `harness check lint --lang` 与 `harness check unit --lang`，并上传 `.harness/reports/`；最后一个任务在 `ubuntu-latest` 上汇总各语言任务的报告后运行 `harness check smoke`、`harness check` 与 `harness check commits`。只声明一种语言时保持单任务。GitHub Actions 用 runner 作为 runs-on；GitLab CI 同样按语言生成任务，runner 只用于 GitHub Actions。
  - AC-061-4/N1: 声明 rust、swift、csharp 的项目，生成的 GitHub Actions 配置有 4 个任务，Swift 任务 runs-on 为 macos-latest，C# 任务为 windows-latest，汇总任务依赖前三个任务
  - AC-061-4/N2: 生成的 GitLab CI 配置每种语言一个任务，汇总任务在其后运行 `harness check`
  - AC-061-4/B1: 只声明 go 的项目，生成的 CI 配置仍为单个任务
- AC-061-5: harness 运行项目配置中的命令（工具命令、冒烟与启动命令、自定义规则命令）时，Windows 上 PATH 中有 sh 则用 `sh -c`，没有则用 `cmd /C`；其他平台用 `sh -c`。工作目录通过进程的工作目录设置，不拼接 `cd`。
  - AC-061-5/N1: Windows 上 PATH 中有 Git for Windows 的 sh，lint 用 `sh -c` 运行工具命令
  - AC-061-5/B1: Windows 上 PATH 中没有 sh，lint 用 `cmd /C` 运行，不因找不到 sh 失败

### FR-062 Swift 语言支持
- Status: Active
- Release: 9
- Priority: P1

经扩展点 EXT-01 新增 Swift（macOS、iOS、watchOS），以 SwiftPM 包为准。Xcode 工程用 `tools.swift.test` 覆盖为 xcodebuild 命令，只要它产出 JUnit 报告；不内置 xcresult 的转换。只新增 Swift 语言包目录、Swift 模板目录并在语言注册表中登记一行（NFR-006）。

- AC-062-1: `harness init --lang swift` 生成的项目配置含 Swift 的源码路径（Sources、Tests 下的 .swift）与各工具命令，runner 默认 `macos-latest`；缺失时生成 `.swift-format`、`.swiftlint.yml` 与 Swift 约定文档，已有的不覆盖。生成的 CI 测试步骤运行 `swift test --xunit-output <testReports 下的路径>`。
  - AC-062-1/N1: 空目录中 `harness init --lang swift` 生成 `.swift-format`、`.swiftlint.yml` 与约定文档，项目配置的 languages 含 swift
  - AC-062-1/N2: 生成的 GitHub Actions 配置中 Swift 任务 runs-on 为 macos-latest，测试步骤运行 `swift test --xunit-output`
  - AC-062-1/B1: 已有 `.swiftlint.yml` 时 init 不改动它
- AC-062-2: `harness check lint` 对 Swift 运行 `swift format lint --strict --recursive`（格式化检查）与 `swiftlint lint --strict`（静态检查），问题带文件、行号写入 lint 报告；工具未安装时给出安装提示并失败。
  - AC-062-2/N1: 一个未格式化的 .swift 文件，lint 报告列出该文件与工具 swift format
  - AC-062-2/E1: 未安装 swiftlint，失败并给出安装命令
- AC-062-3: .swift 的注释识别 `//`、`///`、可嵌套的块注释；字符串（含 `"""` 多行字符串与 `#"…"#` 原始字符串）中的内容不算注释。
  - AC-062-3/N1: 嵌套块注释中的 TODO 未引用技术债，debt.02 报告该行
  - AC-062-3/B1: 多行字符串与原始字符串中的 "// TODO" 不报告
- AC-062-4: Tests 目录下名称以 IntegrationTests 结尾的测试目标为集成测试，其余测试目标为单元测试。XCTestCase 子类中以 test 开头的方法与带 `@Test` 的函数为测试；JUnit 报告中 模块.类.方法 形式的测试名按方法名中的用例或接口编号追溯。
  - AC-062-4/N1: Tests/AppIntegrationTests 中的 `func test_AC_001_1_N1()` 通过，AC-001-1/N1 视为已覆盖
  - AC-062-4/N2: Tests/CoreTests 中带 `@Test` 的 `save_IF_002()` 被识别为 IF-002 的单元测试
  - AC-062-4/B1: Tests/CoreTests（非 IntegrationTests 目标）中含用例编号的测试通过，不计为该用例的集成测试覆盖
- AC-062-5: import 提取识别 `import X`（含 `@testable import`）：X 为同一包内的 target 时解析为该 target 的源码目录（默认 Sources/X），为 Package.swift 中以 path 引入的本地包的 product 时解析为该包的源码目录；系统框架与远程包不解析。Package.swift 的 name 为模块声明；harness:IF-n 锚点后的 public 或 open 的 func、protocol、struct、class、enum 声明到 `{` 为止作为接口签名。
  - AC-062-5/N1: Sources/App/View.swift 中 `import Core` 解析为 Sources/Core，App 所在模块依赖 Core 所在模块
  - AC-062-5/E1: 依赖方向违反架构声明，deps.01 报告该 import 所在行
  - AC-062-5/B1: `import SwiftUI` 与远程包不产生模块依赖
- AC-062-6: Package.swift 中新增的 `.package(url:)` 依赖按 AC-026-1 检查白名单，包名为去掉协议与 .git 后缀的 URL（如 github.com/apple/swift-argument-parser）。`harness audit deps` 用 `git ls-remote` 校验仓库存在，冷却期记为不适用；`.package(path:)` 不检查。
  - AC-062-6/E1: Package.swift 新增白名单中没有的包，失败并给出行号
  - AC-062-6/B1: 新增 `.package(path: "../core")`，不检查
  - AC-062-6/N1: 白名单中的 SwiftPM 包仓库存在，审计通过，冷却期为不适用
- AC-062-7: `harness check unit` 对 Swift 用 `swift test --enable-code-coverage --filter` 按接口运行单元测试，从覆盖率导出（llvm-cov JSON）判定锚点入口行是否执行并计算模块行覆盖率。Swift 没有内置的变异测试工具，`harness check mutation` 按 AC-023-2 说明并跳过。
  - AC-062-7/N1: `save_IF_002` 调用了锚点函数，unit 报告记录入口行已执行
  - AC-062-7/B1: `harness check mutation` 对 Swift 输出没有可用工具的说明，退出码 0

### FR-063 C# 语言支持
- Status: Active
- Release: 9
- Priority: P1

经扩展点 EXT-01 新增 C#（含 WinUI 3 的 .xaml）。只新增 C# 语言包目录、C# 模板目录并在语言注册表中登记一行（NFR-006）。

- AC-063-1: `harness init --lang csharp` 生成的项目配置含 .cs 与 .xaml 源码路径与各工具命令，runner 默认 `windows-latest`；缺失时生成 `.editorconfig` 与 C# 约定文档（写明测试项目需引用 JunitXml.TestLogger 与 coverlet.collector），已有的不覆盖。生成的 CI 测试步骤运行 `dotnet test --logger "junit;LogFilePath=<testReports 下的路径>"`。
  - AC-063-1/N1: 空目录中 `harness init --lang csharp` 生成 `.editorconfig` 与约定文档，languages 含 csharp
  - AC-063-1/N2: 生成的 GitHub Actions 配置中 C# 任务 runs-on 为 windows-latest，测试步骤带 junit logger
  - AC-063-1/B1: 已有 .editorconfig 时 init 不改动它
- AC-063-2: `harness check lint` 对 C# 运行 `dotnet format --verify-no-changes`（格式化检查）与 `dotnet build -warnaserror`（静态检查，分析器警告），`文件(行,列): 级别 代码: 消息` 形式的输出带文件、行号写入 lint 报告；未安装 dotnet 时给出安装提示并失败。
  - AC-063-2/N1: 分析器警告带文件与行号写入 lint 报告
  - AC-063-2/E1: 未安装 dotnet，失败并给出安装说明
- AC-063-3: .cs 的注释识别 `//`、`///` 与块注释，普通、逐字（`@"…"`）、插值与原始（`"""…"""`）字符串中的内容不算注释；.xaml 的注释识别 `<!-- -->`。
  - AC-063-3/N1: .xaml 注释中的 TODO 未引用技术债，debt.02 报告该行
  - AC-063-3/B1: 逐字字符串 `@"// TODO"` 不报告
- AC-063-4: 项目名以 IntegrationTests 结尾的测试项目为集成测试，其他引用测试 SDK 的项目为单元测试。带 `[Fact]`、`[Theory]`（xUnit）或 `[TestMethod]`（MSTest）的方法为测试；JUnit 报告中 命名空间.类.方法 形式的测试名按方法名中的编号追溯。
  - AC-063-4/N1: App.IntegrationTests 中 `[Fact]` 的 `Init_AC_001_1_N1` 通过，AC-001-1/N1 视为已覆盖
  - AC-063-4/N2: Core.Tests 中 `[TestMethod]` 的 `Save_IF_002` 被识别为 IF-002 的单元测试
  - AC-063-4/B1: Core.Tests（非 IntegrationTests 项目）中含用例编号的测试通过，不计为该用例的集成测试覆盖
- AC-063-5: import 提取识别 `using` 指令：命名空间按各 .csproj 的 RootNamespace（未设置时取项目名）解析到项目目录；.csproj 的 ProjectReference 产生项目间依赖；系统与 NuGet 命名空间不解析。.csproj 为模块声明；harness:IF-n 锚点后的 public 类型或成员声明到 `{`、`=>` 或 `;` 为止作为接口签名。
  - AC-063-5/N1: App 项目中 `using Core.Storage;` 解析为 Core 项目目录，App 所在模块依赖 Core 所在模块
  - AC-063-5/E1: 依赖方向违反架构声明，deps.01 报告该 using 所在行
  - AC-063-5/B1: `using System.Linq;` 不产生模块依赖
- AC-063-6: .csproj（及 Directory.Packages.props）中新增的 PackageReference 按 AC-026-1 检查白名单；`harness audit deps` 查询 NuGet API，首次发布时间取最早版本的发布时间。
  - AC-063-6/E1: .csproj 新增白名单中没有的 PackageReference，失败并给出行号
  - AC-063-6/E2: 包在 NuGet 不存在，`harness audit deps` 失败并列出该包
  - AC-063-6/N1: 白名单中的 NuGet 包存在且首次发布早于冷却期，audit deps 通过
- AC-063-7: `harness check unit` 对 C# 用 `dotnet test --filter` 配合 coverlet（Cobertura 格式）按接口运行单元测试，判定锚点入口行并计算模块行覆盖率；`harness check mutation` 对改动的文件运行 Stryker.NET，未安装时按 AC-023-2 说明并跳过。
  - AC-063-7/N1: `Save_IF_002` 调用了锚点方法，unit 报告记录入口行已执行
  - AC-063-7/E1: 未安装 dotnet-stryker，mutation 输出说明与安装命令，退出码 0

### FR-064 原生 UI 的设计 token
- Status: Active
- Release: 10
- Priority: P2

把 FR-015 扩展到原生界面：token 生成 Swift、XAML、Compose 可用的文件，ui 检查扫描原生界面的源文件。

- AC-064-1: 颜色 token 可在 `$extensions` 中声明深色值（字面量或别名）。经 EXT-05 新增三种输出格式：Swift 资源目录（每个颜色一个 colorset，带深色外观变体）与尺寸常量的 Swift 文件、XAML ResourceDictionary（ThemeDictionaries 含 Light 与 Dark）、Compose 的 Kotlin 文件（浅色与深色两套颜色及尺寸常量）。项目配置声明要生成的格式，未声明的格式不生成；生成文件与重新生成的不一致时 ui.02 失败。
  - AC-064-1/N1: 一个带深色值的颜色 token，Swift 资源目录中该 colorset 有浅色与深色两个外观
  - AC-064-1/N2: XAML 输出的 ThemeDictionaries 中 Light 与 Dark 各有该颜色
  - AC-064-1/E1: 手改生成的 Compose 文件，`harness check ui` 报告它不一致
  - AC-064-1/B1: 没有深色值的 token，深色主题取浅色值
- AC-064-2: 对比度组合在任一 token 有深色值时，分别按浅色与深色判定，失败时注明是哪种外观。
  - AC-064-2/N1: 浅色与深色对比度均满足 4.5:1，通过
  - AC-064-2/E1: 浅色达标、深色不足 4.5:1，失败并注明深色
- AC-064-3: 样式扫描按文件扩展名登记扫描器，新增文件类型只新增扫描器并在登记表中加一行。新增 .swift、.xaml、.cs、.kt 的扫描器：报告写死的颜色（如 `Color(red:)`、`UIColor(…)`、XAML 属性中的 `#RRGGBB` 与颜色名、`Color.FromArgb`、`Color(0xFF…)`）与写死的间距、字号、圆角（如 `.padding(12)`、`Margin="12"`、`new Thickness(12)`、`12.dp`、`14.sp`）；引用生成的 token（资源目录颜色名、`{ThemeResource}`/`{StaticResource}`、生成的 Kotlin 常量）不报告。豁免规则同 AC-015-2。
  - AC-064-3/N1: .swift、.xaml、.cs、.kt 均只引用生成的 token（颜色名、ThemeResource、Kotlin 常量），ui.03 通过
  - AC-064-3/E1: .swift 中 `.foregroundColor(Color(red: 1, green: 0, blue: 0))`，报告文件与行号
  - AC-064-3/E2: .xaml 中 `Margin="12"`，报告
  - AC-064-3/E3: .kt 中 `Color(0xFF123456)`，报告
  - AC-064-3/E4: .cs 中 `new Thickness(12)` 与 `Color.FromArgb(255, 255, 0, 0)`，报告文件与行号
  - AC-064-3/B1: .xaml 中 `Background="{ThemeResource AccentBrush}"`、`Margin="0"` 不报告
  - AC-064-3/B2: 生成的 token 文件本身不扫描

### FR-065 批准链提交门禁与审批前用例校验
- Status: Active
- Release: 9
- Priority: P0

阻止在需求或上游产物未批准（或批准已失效）时继续提交任务代码或把任务标为 Done；在批准 Active 需求时提前校验验收用例完整性，避免留到版本切换 `Current-Release` 时才暴露。

- AC-065-1: 仓库存在第 2 版锁文件或 PRD 时，带 `Task: T-n` 尾注的提交由 `commit.06` 校验该任务自身与整条上游批准链（FR、设计、ADR、任务）均处于有效批准状态，任一单位未批准或已失效时拒绝提交并列出失效单位（本地由 `commit-msg` 钩子调用 `harness check commit` 拦截，CI 由 `harness check commits` 兜底）；带 `Change: CHG-n` 尾注的文档提交不检查任务批准链。
  - AC-065-1/N1: 任务与上游全部有效批准，带 `Task: T-001` 的提交通过 `commit.06` 检查
  - AC-065-1/E1: 上游需求修改使 `T-001` 批准失效，即使同时把 `T-001` 改为 Done，带 `Task: T-001` 的提交仍被 `commit.06` 拒绝并列出失效的需求编号
  - AC-065-1/E2: 任务未批准时带 `Task: T-001` 提交源码，被 `commit.06` 拒绝
  - AC-065-1/B1: 只改动 PRD 并带 `Change: CHG-001` 尾注的提交，不受 `commit.06` 阻断
- AC-065-2: git 仓库中，`task.07` 除检查 `InProgress` 任务外，还检查工作区为 `Done` 但在 `HEAD` 中尚未为 `Done` 的任务；其自身或上游批准链未批准、已失效或关联需求有 `Open` 待澄清项时，`harness check` 与 `pre-commit` 钩子失败。`HEAD` 中已是 `Done` 的历史任务不受后续上游改动影响。
  - AC-065-2/N1: 任务批准链有效，从 `InProgress` 改为 `Done`，`task.07` 通过
  - AC-065-2/E1: 上游需求修改使任务批准失效后把任务从 `InProgress` 改为 `Done`，`task.07` 失败并列出失效单位
  - AC-065-2/B1: `HEAD` 中已是 `Done` 的历史任务，后续修改上游需求使批准失效，`task.07` 不报告该历史任务
- AC-065-3: `harness approve` 批准 `Release` 大于 `Current-Release` 的 `Active` 需求时，对已编写至少一条未 Removed 用例的验收标准，要求同时具备至少一个 N 用例和一个 B 或 E 用例，缺失时拒绝批准并列出缺失的验收标准；尚未编写任何用例的未来版本验收标准沿用 AC-019-2/B2 不拒绝，常规 `harness check prd` 也不报告。
  - AC-065-3/N1: `Release` 大于 `Current-Release` 的 `Active` 需求某条验收标准同时有 N 与 E 用例，`harness approve` 通过
  - AC-065-3/E1: `Release` 大于 `Current-Release` 的 `Active` 需求某条验收标准已列出 E 用例但缺少 N 用例，`harness approve` 拒绝批准并列出该验收标准
  - AC-065-3/B1: `Release` 大于 `Current-Release` 的 `Active` 需求某条验收标准尚未编写任何用例（0 条用例），`harness approve` 不因此拒绝

### FR-066 Antigravity（agy）代理门禁
- Status: Active
- Release: 11
- Priority: P1

经 EXT-02 新增 Antigravity（`agy`）代理适配器与模板，支持 `agy` 的生命周期 hook 与 skill 目录。

- AC-066-1: 提供 `agy` 适配器：`harness gate agy <事件>` 读取 Antigravity camelCase hook 输入，识别当前 CLI/App 工具名（`read_file`、`write_file`、`edit_file`、`run_command`）与 IDE/旧版工具名（`view_file`、`write_to_file`、`replace_file_content`、`multi_replace_file_content`），按与 Claude Code 相同的门禁判定放行或拒绝；`PreToolUse` 放行输出 `{"decision":"allow"}`（`decision` 为必填字段，省略会导致代理拒绝），拒绝输出 `{"decision":"deny","reason":...}` 且退出码 0；输入无法解析时判定为拒绝。
  - AC-066-1/N1: `agy` 用 `write_file` 或 `edit_file` 修改 InProgress 任务范围内的源文件，门禁放行并输出 `decision: "allow"`
  - AC-066-1/N2: `agy` 用旧版工具 `replace_file_content` 修改任务范围内的源文件，门禁放行并输出 `decision: "allow"`
  - AC-066-1/E1: `agy` 用 `edit_file` 修改任务范围外的源文件，门禁返回 `decision: "deny"` 并给出任务文件范围
  - AC-066-1/E2: `agy` 用 `write_file` 修改 `harness.lock` 或 `.agents/hooks.json`，门禁返回 `decision: "deny"`（`gate.protect`）
  - AC-066-1/E3: `agy` 用 `read_file` 或 `view_file` 读取敏感路径，门禁返回 `decision: "deny"`（`gate.sensitive`）
  - AC-066-1/B1: `agy` 的 `PreToolUse` 输入不是合法 JSON，退出码 0 且输出 `decision: "deny"`（失败即阻断）
- AC-066-2: `agy` 对齐四个门禁事件：`SessionStart` 通过 `injectSteps` 的 `systemMessage` 注入批准状态与可开工任务；`PreToolUse` 拦截不合规读写并在 `run_command` 放行前记录命令前快照；`PostToolUse` 在有门禁反馈（产物写后检查结果或命令改动恢复报告）时通过 `overwriteResult` 返回，无反馈时输出 `{}`；`Stop` 在全量检查失败时输出 `{"decision":"continue","reason":...}` 阻断结束，检查通过时输出 `{}`。
  - AC-066-2/N1: `agy` 会话开始，`injectSteps` 中包含批准状态与可开工任务的 `systemMessage`
  - AC-066-2/N2: `agy` 结束时 `harness check` 有失败项，输出 `decision: "continue"` 并在 `reason` 中列出失败项
  - AC-066-2/E1: `agy` 的 `run_command` 改动了任务范围外的源文件，`PostToolUse` 恢复该文件并通过 `overwriteResult` 说明原因
  - AC-066-2/B1: `agy` 的 `run_command` 未改动范围外文件，`PostToolUse` 输出 `{}` 不覆盖命令原始结果
- AC-066-3: `harness init --agent agy` 生成 `.agents/hooks.json`（含 `SessionStart`、`PreToolUse`、`PostToolUse`、`Stop` 与找不到 `harness` 时的失败即阻断回退命令）、`.agents/skills/` 下全部 skill 与 `docs/agents/agy.md`（事件映射表与差异说明）；`.agents/hooks.json` 列为保护文件并由 `cfg.02` 检查；可与 `claudecode`、`codex` 同时启用而不冲突。
  - AC-066-3/N1: `harness init --agent claudecode,codex,agy` 生成三个代理各自的 hook 配置与说明文档，共用 `.agents/skills` 且 `cfg.02` 通过
  - AC-066-3/E1: 手改 `.agents/hooks.json` 后，`harness check` 报告 `cfg.02`
  - AC-066-3/B1: PATH 中找不到 `harness` 时，执行 `.agents/hooks.json` 中 `PreToolUse` 的 hook 命令退出码 0 且输出 `decision: "deny"`
- AC-066-4: 遵循 EXT-02 开闭约束：新增 `agy` 适配器与模板的提交只涉及 `internal/adapter/agy/**`、`internal/scaffold/templates/agents/agy/**` 与 `internal/adapter/registry.go`，不修改门禁判定模块（MOD-11）。
  - AC-066-4/N1: 新增 `agy` 的扩展提交只改动允许路径，`commit.04` 检查通过
  - AC-066-4/E1: 新增 `agy` 的扩展提交同时改动 `internal/gate/gate.go`，`commit.04` 失败

### FR-067 阶段提交与任务提交门禁
- Status: Active
- Release: 12
- Priority: P0

强制每个治理阶段（PRD → 架构 → 任务 → 实现）在上游阶段批准并提交后才可进入下一阶段，且每个任务完成并提交后才可启动下一任务，防止一次性跨阶段连做或多任务改动混杂在同一工作区。

- AC-067-1: 阶段提交门禁（`gate.write` 与 `if.01`）：在 git 仓库中，上游阶段产物相对 `HEAD` 存在未提交改动时，阻断下游阶段写入——`docs/PRD.md` 或 `docs/prd/**` 有未提交改动时拒绝写入 `docs/architecture/**`、`docs/adr/**`、`docs/tasks.md` 与源码；`docs/architecture/**/*.md` 或 `docs/adr/**/*.md` 有未提交改动时拒绝写入 `docs/tasks.md` 与源码（`docs/architecture/` 与 `docs/adr/` 同属架构阶段可同批提交，`docs/architecture/interfaces.txt` 属快照产物不触发阻断）。同时 `if.01` 对 `Covers` 全部属于未来版本（`Release > Current-Release`）的接口跳过锚点检查，使架构阶段可在拆分任务前独立通过检查并提交。
  - AC-067-1/N1: PRD 修改批准并提交后，写入 `docs/architecture/overview.md` 与 `docs/adr/` 均放行；架构提交后再写入 `docs/tasks.md` 放行
  - AC-067-1/E1: `docs/PRD.md` 存在未提交改动时，写入 `docs/architecture/overview.md` 或 `docs/tasks.md` 被 `gate.write` 拒绝
  - AC-067-1/E2: `docs/architecture/overview.md` 存在未提交改动时，写入 `docs/tasks.md` 被 `gate.write` 拒绝
  - AC-067-1/B1: 非 git 仓库或仅有 `docs/architecture/interfaces.txt` 变动时不阻断；未来版本新接口在尚未拆任务时 `if.01` 跳过
- AC-067-2: 任务提交门禁（`gate.write`）：在 git 仓库中，把新任务设为 `InProgress` 或写入该任务范围源码前校验工作区：若工作区存在相对 `HEAD` 新标为 Done 但尚未提交的任务，或存在不属于该新任务文件范围的未提交源码改动（排除 `docs/`、`.harness/`、锁文件与生成文件），`gate.write` 拒绝并要求先提交上一任务的改动。
  - AC-067-2/N1: 上一任务改动已提交且工作区干净，把下一任务改为 `InProgress` 并写入其范围源码，门禁放行
  - AC-067-2/E1: 工作区存在上一任务未提交的范围外源码改动，把下一任务改为 `InProgress` 时被 `gate.write` 拒绝
  - AC-067-2/E2: 工作区存在相对 `HEAD` 新标为 Done 的任务尚未提交，把另一任务改为 `InProgress` 时被 `gate.write` 拒绝
  - AC-067-2/B1: 非 git 仓库或工作区仅有当前 `InProgress` 任务自身范围内的改动时正常放行

### FR-068 治理流程防线加固
- Status: Active
- Release: 13
- Priority: P0

补齐需求、架构、任务与提交全链路上的 7 处治理防线，防止跳过设计新增公开导出、复用已满足需求搭便车、重开已完成任务、滥用计划中豁免、绕过本地 git 钩子、使用未批准 ADR 豁免以及复用旧变更编号修改 PRD。

- AC-068-1: 模块对外导出面守卫（`if.05`）：语言包通过可选导出提取能力识别源文件中的公开导出声明（未实现的语言跳过）；在 git 仓库中，`if.05` 对比 `HEAD` 检查模块 `Public` 路径下新增的公开导出：`Kind: fix` 任务禁止向 `MOD.Public` 新增公开导出；普通任务向 `MOD.Public` 新增公开导出时必须带 `harness:IF-n` 锚点且 `IF-n` 在架构设计中存在；`HEAD` 中已存在的存量导出不受影响。
  - AC-068-1/N1: 普通任务向 `MOD.Public` 路径新增带有效 `harness:IF-n` 锚点的公开导出，`if.05` 通过
  - AC-068-1/E1: 普通任务向 `MOD.Public` 路径新增无锚点的公开导出，`if.05` 失败并给出文件与行号
  - AC-068-1/E2: `Kind: fix` 任务向 `MOD.Public` 路径新增公开导出（即使带锚点），`if.05` 失败
  - AC-068-1/B1: `HEAD` 中已存在的存量无锚点导出或非 `MOD.Public` 路径下的公开导出，`if.05` 不报告
- AC-068-2: 禁止复用已满足需求搭便车（`task.10`）：对非 `Done` 任务，若其 `Covers` 列表中全部需求或验收标准均已被现有 `Done` 任务覆盖、且任务未声明 `Kind: fix` 或 `Kind: mechanical` 且未引用 `Open` 技术债，同时这些需求的当前内容哈希与覆盖它们的 `Done` 任务批准时一致（需求未变更），`task.10` 拒绝该任务并提示先经需求变更更新 PRD 或标注 `Kind: fix`；`harness approve` 展示待批准任务时同步提示被 `Done` 任务已覆盖的 `Covers` 项。
  - AC-068-2/N1: 新建任务覆盖尚未被 `Done` 任务覆盖的需求，或覆盖内容已变更的需求，`task.10` 通过
  - AC-068-2/E1: 新建普通任务只覆盖已被 `Done` 任务覆盖且内容未变更的需求，`task.10` 失败并列出重复覆盖的需求
  - AC-068-2/B1: 新建任务覆盖已满足需求但声明 `Kind: fix` 或引用 `Open` 技术债，`task.10` 放行
- AC-068-3: 禁止重开已提交的 `Done` 任务：在 git 仓库中，`HEAD` 中状态已是 `Done` 的任务禁止改回 `InProgress` 或 `Todo`；`gate.write` 在写入 `docs/tasks.md` 时拦截该修改，`task.07` 与 `commit.06` 在静态检查与提交门禁中同样拦截并提示新建任务处理后续修正。
  - AC-068-3/N1: 新建任务按 `Todo` → `InProgress` → `Done` 推进，`gate.write`、`task.07` 与 `commit.06` 均放行
  - AC-068-3/E1: 将 `HEAD` 中已为 `Done` 的任务改回 `InProgress`，`gate.write` 拒绝；绕过写入后 `task.07` 与 `commit.06` 均失败
  - AC-068-3/B1: 仅补充 `HEAD` 中已为 `Done` 任务的说明文本而不改变其状态，不触发重开拦截
- AC-068-4: 收窄 `planned` 规则豁免范围：`Todo` 任务引用的接口、模块或用例仅在目标尚未在源码中实现或尚未被已有 `Done` 任务覆盖时才计入计划中豁免；已被现有 `Done` 任务覆盖的用例或已在 `HEAD` 源码中存在锚点的接口，不再因新 `Todo` 任务引用而跳过 `if.01` 或 `test.02` 检查。
  - AC-068-4/N1: 尚未实现的新接口被 `Todo` 任务引用时，`if.01` 按计划中跳过
  - AC-068-4/E1: 已被 `Done` 任务覆盖的用例再次被新 `Todo` 任务引用且对应集成测试被删除，`test.02` 仍报告缺失
  - AC-068-4/B1: `HEAD` 源码中已有锚点的接口被新 `Todo` 任务引用且锚点被删除，`if.01` 仍报告缺失
- AC-068-5: 拦截绕过 git 钩子的命令：默认危险命令列表与 `gate.command` 拒绝执行 `git commit --no-verify`、`git commit -n`（含短选项合并如 `-an`）与 `git -c core.hooksPath=...` 等绕过本地 git 钩子的命令；仅在提交消息参数中出现 `--no-verify` 字样时不误拦。
  - AC-068-5/N1: 正常执行 `git commit -m "feat: add rule"`，`gate.command` 放行
  - AC-068-5/E1: 执行 `git commit --no-verify -m "x"`、`git commit -n -m "x"`、`git commit -anm "x"` 或 `git -c core.hooksPath=/tmp commit -m "x"`，`gate.command` 均拒绝
  - AC-068-5/B1: 执行 `git commit -m "docs: explain --no-verify guard"`，`gate.command` 放行
- AC-068-6: ADR 批准纳入上游链与豁免生效前提：任务的 `Relates` 与模块 `Exempt-Stability` 引用的 ADR 纳入对应批准单位的上游批准链；启用第 2 版锁文件时，依赖 ADR 作为豁免依据的规则（`pkg.01`、`deps.05`、`if.04`、`cfg.01`、`adr.03`、`task.09`）要求该 ADR 处于有效批准状态，未批准或已失效的 ADR 不产生豁免效果；第 1 版锁文件或无锁文件项目保持向后兼容。
  - AC-068-6/N1: 任务 `Relates` 与 `pkg.01` 白名单引用的 ADR 均已有效批准，批准链与 `pkg.01` 均通过
  - AC-068-6/E1: 第 2 版锁文件下，`pkg.01` 白名单或 `cfg.01` 引用的 ADR 未批准或批准已失效，规则拒绝豁免并提示先批准该 ADR
  - AC-068-6/B1: 第 1 版锁文件或无锁文件项目中，豁免规则保持向后兼容不因缺少单位批准而失败
- AC-068-7: `Change: CHG-n` 变更日志联动校验（`commit.01`）：存在父提交且本次提交修改了 `docs/PRD.md` 或 `docs/prd/**` 时，`commit.01` 要求提交尾注引用的 `Change: CHG-n` 必须在本提交的 PRD 变更日志中新增或修改，禁止复用历史 `CHG-n` 修改 PRD；未修改 PRD 文件的架构、任务或 `harness.lock` 提交沿用对应 `Change: CHG-n` 时不受此限。
  - AC-068-7/N1: 本次提交修改 `docs/PRD.md` 并在变更日志新增 `CHG-070`，带 `Change: CHG-070` 尾注，`commit.01` 通过
  - AC-068-7/E1: 本次提交修改 `docs/PRD.md` 却复用历史已提交的 `CHG-001` 且未在本次变更日志改动该条目，`commit.01` 失败
  - AC-068-7/B1: 本次提交仅修改 `docs/architecture/overview.md` 或 `harness.lock`（未改动 PRD）并沿用已存在的 `Change: CHG-070` 尾注，`commit.01` 放行
- AC-068-8: 忽略历史 `Done` 任务的级联失效告警（`approve.01`）：第 2 版锁文件下，当任务状态为 `Done`（在 git 仓库中须在 `HEAD` 也已为 `Done`）且该任务自身内容相对批准记录未发生变化、仅因上游后续演进而级联失效时，`approve.01` 不输出该历史任务的告警；从未批准、自身内容变化或非 `Done` 的任务仍正常告警。
  - AC-068-8/N1: 已批准并提交为 `Done` 的历史任务，因上游模块后续修改而级联失效但任务自身内容未变，`approve.01` 不输出该任务告警
  - AC-068-8/E1: `Done` 任务自身内容在批准后被修改或从未批准过，`approve.01` 仍输出告警
  - AC-068-8/B1: `Todo` 或 `InProgress` 任务因上游变化而级联失效，`approve.01` 仍输出告警
- AC-068-9: 级联批准（`harness approve --cascade <单位>`）：第 2 版锁文件下，`harness approve --cascade <单位>` 收集目标单位（若待批准或已失效）及批准链上直接或传递依赖该目标的全部待批准/失效下游单位（按先上游后下游顺序），一次性列出全部受影响单位与差异，经人在交互终端一次确认后完成全部批准记录写入；任一单位自身校验失败或依赖集合外未批准/失效上游时拒绝批准且不写锁文件。
  - AC-068-9/N1: 修改上游模块导致多个下游 ADR 与任务失效，执行 `harness approve --cascade <模块>` 一次列出全部受影响单位并在一次确认后全部批准
  - AC-068-9/N2: 目标单位自身已有效批准但下游仍存在失效单位时，`harness approve --cascade <单位>` 收集全部失效下游并在一次确认后完成批准
  - AC-068-9/E1: 级联集合内某下游单位存在自身规则违规或依赖集合外未批准上游，`harness approve --cascade` 拒绝批准并说明原因，锁文件不变
  - AC-068-9/B1: 目标单位及其全部下游均已处于有效批准状态时，返回“没有待批准的内容”

### FR-069 多语言工程治理能力通用化与体验优化
- Status: Active
- Release: 14
- Priority: P0

将文件忽略、测试报告解析、依赖锁文件识别、覆盖率隔离、冒烟服务生命周期与高熵密钥上下文识别抽象为通用工程治理能力；全部语言特有规则（构建缓存目录、依赖锁文件、测试报告命名与集成测试归类、覆盖率采集隔离）收口于语言配置包内，不向通用规则层或门禁层扩散，不引入特定操作系统或包管理器路径假设，并保持对既有 `harness.json` 的完全向后兼容。

- AC-069-1: 统一文件忽略机制：仓库文件发现（源码、依赖、UI 样式、测试与清单扫描）与门禁（`gate.write` 静态路径校验及命令前后快照对比/回滚）共用同一套忽略机制，统一跳过仓库 `.gitignore`（含嵌套 `.gitignore`）忽略的路径、语言配置包声明的构建/依赖缓存目录以及工具元数据目录（`.git/`、`.harness/`），消除分散在各处的硬编码目录表；非忽略路径且在任务范围外的源码写入仍正常拦截与回滚。
  - AC-069-1/N1: 命令执行期间在任务范围外的构建缓存目录或 `.gitignore` 忽略目录中写入、新增文件时，`gate.write` 与命令后快照均跳过，不拦截、不回滚
  - AC-069-1/N2: 子工程或仓库任意层级存在语言声明的构建/依赖缓存目录或 `.gitignore` 忽略目录时，源码扫描与 `deps.02`、`ui.03`、`pkg.01`、`test.02` 均全局忽略这些目录
  - AC-069-1/E1: 非 `.gitignore` 且非构建/缓存目录的源码文件在任务范围外被修改，`gate.write` 仍拦截或命令后回滚
  - AC-069-1/B1: 仓库不含 `.gitignore` 文件时，仍跳过工具元数据目录与语言配置包声明的构建/依赖缓存目录
- AC-069-2: 覆盖率采集与正式测试报告隔离：`harness check unit` 采集单测覆盖率时不得覆盖、截断或删除 `testReports` 声明的正式测试报告文件；各语言配置包自行隔离覆盖率采集的临时输出，确保执行后既有正式测试报告（含全量集成测试与扩展点记录）保持完整。
  - AC-069-2/N1: 已存在含完整集成测试记录的正式测试报告文件，执行 `harness check unit` 后原有正式报告内容保持完整不被覆盖或清空
  - AC-069-2/B1: 尚无正式测试报告文件或未配置 `testReports` 时，`harness check unit` 正常采集覆盖率并生成 `unit-<lang>.json`
- AC-069-3: 语言封装的测试报告名称匹配与集成测试归类（`test.02`）：将测试报告名称归一化（层级分隔符、套件/模块前缀、参数列表裁剪）与集成测试归类逻辑从通用规则层下沉至各语言配置包，通用规则层不再硬编码特定语言的切分或路径启发式；各语言按自身测试框架语义完成匹配（例如 Go 子测试 `/` 切分仅在 Go 语言包生效、TypeScript/JavaScript 支持 `describe > test` 层级名且不因测试名中的 `/` 误切分、Swift 支持顶层目标名与套件名两类集成测试识别）。
  - AC-069-3/N1: TypeScript 报告中测试名含套件分隔符与 `/`（如 `suite > AC_001_1_N1 manifest/sw`）时，`test.02` 正确匹配源码用例且不误切分
  - AC-069-3/N2: Swift 报告中顶层 `@Test` 的 `classname` 仅为集成测试目标名（不含套件后缀）时，`test.02` 识别为集成测试并匹配对应 `AC` 用例
  - AC-069-3/E1: 报告中缺少对应通过记录或仅存在非集成测试目标的记录时，`test.02` 仍报告缺失
  - AC-069-3/B1: Go 子测试名（如 `TestFoo/AC_001_1_N1`）及 Rust `mod::fn` 等既有语言的报告匹配保持向后兼容
- AC-069-4: `commit.03` 豁免依赖锁文件与自动生成文件：`commit.03` 统计单次提交变更行数上限（400 行）时，自动排除语言配置包声明的依赖锁文件以及文件头部（首行）含标准生成标记（`@generated`、`DO NOT EDIT`、`Code generated`）的自动生成文件，不计入 400 行提交上限。
  - AC-069-4/N1: 提交包含超过 400 行变更的语言依赖锁文件或文件头含 `@generated` / `DO NOT EDIT` / `Code generated` 的生成文件，且手写代码变更不超过 400 行，`commit.03` 通过
  - AC-069-4/E1: 提交中非锁文件、非生成文件的手写代码变更超过 400 行，`commit.03` 仍失败
  - AC-069-4/B1: 仅在文件正文非首行出现 `DO NOT EDIT` 字样的普通源文件不获豁免
- AC-069-5: `harness check smoke` 自动管理常驻 `start` 进程组生命周期：当 `harness.json` 中 `start` 非空且不以 `none:` 开头时，`harness check smoke` 在独立进程组中后台启动 `start`，按重试间隔循环执行 `smoke` 直到成功或达到超时（默认 15s），退出前（无论成功、失败或超时）可靠终止整个 `start` 进程组及其子进程；`start` 为 `none: ...` 或为空时直接执行 `smoke`。
  - AC-069-5/N1: 配置后台常驻服务 `start` 与探测命令 `smoke`，`harness check smoke` 自动启动服务、重试至 `smoke` 成功并在退出前终止 `start` 进程组
  - AC-069-5/E1: `smoke` 在超时时间内始终失败，`harness check smoke` 返回失败并在退出前终止 `start` 进程组
  - AC-069-5/B1: `start` 为 `none: ...` 时直接执行 `smoke` 且不启动后台进程
- AC-069-6: `secret.entropy` 区分代码标识符与值上下文：`secret.entropy` 聚焦可能承载密钥的值上下文（字符串字面量、配置与键值赋值、含凭据 URL 等），跳过纯源码声明标识符（如函数/方法/类型声明名）与含 `_AC_`、`_IF_`、`_EXT_` 的追溯标识符，跨语言避免长函数名与测试名误报，同时保持对源码及测试文件中字符串字面量真实密钥的检出灵敏度。
  - AC-069-6/N1: 源码中存在含高熵字符组合的长函数/方法声明或含 `_AC_`/`_IF_`/`_EXT_` 的测试标识符，`secret.entropy` 不误报
  - AC-069-6/E1: 源码字符串字面量或配置赋值中存在真实高熵密钥，`secret.entropy` 仍检出并报错
  - AC-069-6/B1: 测试文件中在字符串字面量内硬编码真实高熵密钥（非函数声明或测试标识符），`secret.entropy` 仍检出

### FR-070 批准网页图文评审
- Status: Active
- Release: 15
- Priority: P0

提供确定性、离线单文件 HTML 图文评审页，让批准人在终端执行 `harness approve` 前以可视化方式审阅架构设计（C4 分层、模块依赖拓扑、接口契约、调用流程、扩展点、架构决策）、任务依赖 DAG、需求变更影响面与 UI 设计 token；网页仅作只读展示，批准确认仍严格保留在人的交互终端。

- AC-070-1: 预览命令生成离线单文件 HTML：执行 harness preview（可选 `<target>` 与 `--open`）按当前工作区快照与批准状态生成单文件自包含 HTML 至 `.harness/preview/<目标归一化名>.html`（未传目标时为 `all`）并在标准输出打印生成路径；HTML 不引用任何外部 CDN 或远端脚本/样式；带 `--open` 时尝试调用系统默认浏览器打开，浏览器不可用时在标准错误提示路径且退出码仍为 0；传入不存在的目标编号或路径时退出码非 0 且不写入文件（Release 20 起交互终端默认尝试打开浏览器并提供 `--no-open`，详见 FR-083）。
  - AC-070-1/N1: 在合法项目执行 preview 子命令，在 `.harness/preview/all.html` 生成包含完整内嵌样式、脚本与 SVG 的自包含 HTML（不含 `http://` 或 `https://` 外链资源）并输出路径，退出码 0
  - AC-070-1/E1: 传入不存在的单位编号或产物路径执行 preview 子命令，退出码非 0，报错指出目标不存在且不生成预览文件
  - AC-070-1/B1: 带 `--open` 执行且系统打开浏览器失败（如无图形环境）时，预览文件已正常写出，标准错误提示手动打开路径，退出码仍为 0
- AC-070-2: 架构图文视图（主视图）：基于 `docs/architecture/overview.md`、模块接口文档、调用流程文档、架构决策与批准差异渲染交互式架构视图，包含：C4 分层摘要（系统上下文、容器边界与模块层）、自绘 SVG 模块依赖拓扑图（节点显示模块名、`Core`、覆盖率阈值、`Owner`、批准状态徽章与扇出/稳定性方向提示，依赖边区分既有/新增/删除状态）、按模块分组的接口签名面板（含 `IF-n` 签名代码块与变更对比及 Breaking 标识）、调用流程链路图（`FLOW-n`）、扩展点与封闭模块视图（`EXT-n`）及架构决策卡片（`ADR-n`）；支持点击节点展开右侧详情抽屉及按批准状态筛选（全部 / 仅待批准与失效）。
  - AC-070-2/N1: 项目包含多个模块、依赖边、接口签名、调用流程、扩展点与 ADR 且存在待批准修改时，生成的架构视图包含全部模块的 SVG 节点与依赖连线、新增/修改批准状态徽章、接口签名代码块、详情抽屉数据与筛选控件
  - AC-070-2/B1: 架构目录尚无接口文档、调用流程或 ADR（仅含骨架 `overview.md`）时，预览页正常渲染空状态占位而不崩溃
  - AC-070-2/E1: 模块存在未批准变更或因上游变化而批准失效时，对应模块节点与变更列表准确标注待批准或失效原因，而非显示为已批准
- AC-070-3: 任务 DAG、需求变更影响面与 UI Token 视图：同一评审页提供标签页切换并按传入目标自动聚焦对应主视图——任务视图以自绘 SVG 渲染 `docs/tasks.md` 的任务依赖 DAG（含状态、`Kind`、`Scope`、`Covers`）；需求视图基于追溯矩阵渲染变更需求到下游模块/接口/流程/任务的关联影响面图；项目存在 `design/tokens.json` 时启用 UI Token 视图，渲染色板卡片、字号/间距/圆角阶梯及对比度组合预览卡片。
  - AC-070-3/N1: 传入 `docs/tasks.md` 或任务编号生成预览页时默认聚焦任务 DAG 标签页，SVG 中包含全部任务节点与 `Depends` 有向边；传入 `prd` 时默认聚焦需求影响面标签页并包含需求到下游设计元素的连线
  - AC-070-3/N2: 项目存在 `design/tokens.json` 时启用 UI Token 标签页，包含色板与 `$extensions.harness.contrast` 组合的实时预览卡片
  - AC-070-3/B1: 项目不存在 `design/tokens.json` 时隐藏或禁用 UI Token 标签页且其余视图正常渲染
- AC-070-4: 网页纯只读与 `harness approve --view` 联动：评审页底部固定操作栏列出本次待批准单位清单与可复制的精确 `harness approve` 命令，不包含任何提交批准或写文件的服务端请求；执行 `harness approve --view <target>`（支持与 `--cascade` 组合）在交互终端列出待批准单位前自动生成并尝试打开评审页，批准写入仍必须经人在交互终端输入 `y` 确认（Release 20 起交互终端无参 `harness approve` 支持受 4 位终端 PIN 与内存令牌保护的本机回环网页按序确认，详见 FR-083）。
  - AC-070-4/N1: 在交互终端执行 `harness approve --view <target>` 并输入 `y` 确认，先生成对应预览 HTML 并触发打开动作，确认后写入 `harness.lock`；网页底部包含本次待批准单位对应的精确 `harness approve` 命令
  - AC-070-4/E1: 在非交互终端执行 `harness approve --view <target>` 或用户在确认提示处输入 `n` 拒绝时，拒绝批准且 `harness.lock` 不变
  - AC-070-4/B1: `harness approve --cascade --view <单位>` 组合执行时，预览页覆盖本次级联集合内全部待批准与失效下游单位
- AC-070-5: 流程 skill 衔接：`clarify`、`change`、`architect`、`plan` 四个产物阶段 skill 在验证通过、交由人批准前明确引导自动运行 preview 子命令（带 `--open`）生成并展示图文评审页，再给出精确的人工 `harness approve` 命令。
  - AC-070-5/N1: `clarify`、`change`、`architect`、`plan` 四个 skill 模板均包含在人工批准前自动运行 preview 子命令的指引，静态测试通过
  - AC-070-5/E1: 任一产物阶段 skill 模板缺少 preview 联动指引时，静态测试失败

### FR-071 质量场景树与架构适应度函数绑定
- Status: Active
- Release: 16
- Priority: P1

> 场景：作为架构评审者与项目负责人，希望非功能需求不仅写清可验证的质量场景（刺激源、环境、响应、度量），还能显式绑定到持续运行的内置规则、自定义规则或性能测量上，并在评审页以质量效用树形式一眼看清哪些质量目标有自动化守护、哪些仍停留在人工确认。关键步骤：编写 NFR 质量场景与 `Fitness` 绑定 → `harness check` 校验绑定有效性 → `harness trace` 与 `harness preview` 渲染质量场景树与守护状态。

- AC-071-1: 非功能需求（NFR）支持可选的结构化质量场景字段 `Attribute`、`Stimulus`、`Environment`、`Response` 与 `Fitness`（逗号分隔的规则编号/前缀、已登记自定义规则编号，或 `manual (<原因>)`）。`Attribute` 内置 7 项默认枚举（`Performance`、`Reliability`、`Security`、`Modifiability`、`Maintainability`、`Usability`、`Portability`），并允许项目在 `harness.json` 的 `quality.attributes` 中追加自定义属性；不声明这些字段的存量 NFR 保持完全兼容。
  - AC-071-1/N1: `Quantitative` 或 `Constraint` 类 NFR 声明 `Attribute: Performance`、`Stimulus`、`Environment`、`Response` 与 `Fitness: perf.01, deps.05`，`harness check prd` 通过
  - AC-071-1/N2: 存量未声明上述字段的 NFR 照常通过，无破坏性报错
  - AC-071-1/N3: `harness.json` 的 `quality.attributes` 追加自定义属性 `Compliance` 后，NFR 声明 `Attribute: Compliance` 通过
  - AC-071-1/E1: NFR 声明了 `Stimulus`、`Environment`、`Response` 中的部分字段但缺少其余字段，`harness check` 失败并指明缺失字段
  - AC-071-1/B1: `Attribute` 为空或不在默认 7 项枚举与 `quality.attributes` 合并集合内时，报告具体 NFR 与可选属性列表
- AC-071-2: 新增规则校验 NFR 的 `Fitness` 绑定有效性：引用不存在的内置规则或自定义规则时失败；声明 `manual` 但缺少括号内原因说明时失败；声明了 `Measure` 与 `Threshold` 的 NFR 自动视为绑定 `perf.01`，`Type: Scenario` 的 NFR 自动视为绑定 `arch.04`、`arch.05`。
  - AC-071-2/N1: `Fitness: deps.05, acme.01`（`acme.01` 已在 `harness.json` 登记）通过
  - AC-071-2/N2: `Fitness: manual (依赖人工渗透测试，暂不适合单测自动执行)` 通过
  - AC-071-2/E1: `Fitness: nosuch.99`（既非内置规则也非已登记自定义规则），失败并提示可用规则来源
  - AC-071-2/E2: `Fitness: manual` 缺少括号内原因说明，失败
  - AC-071-2/B1: `Fitness` 指向规则前缀（如 `ui`）且该前缀至少匹配一条已注册规则，通过
- AC-071-3: 当 `harness.json` 开启 `quality.requireFitness: true`（默认 `false`）时，当前 Release 范围内所有 Active NFR 必须具备自动化 `Fitness` 绑定（含隐式 `perf.01`、`arch.04`、`arch.05`）或显式 `manual (<原因>)`，否则报告违规。
  - AC-071-3/N1: `requireFitness: true` 且全部纳入范围的 Active NFR 均已绑定规则或显式声明 `manual (<原因>)`，通过
  - AC-071-3/E1: `requireFitness: true` 时某纳入范围的 Active NFR 既无 `Fitness` 也无 `Measure` 且非 `Scenario`，失败并提示补充 `Fitness`
  - AC-071-3/B1: `Release` 大于 `Current-Release` 或 `Status: Removed` 的 NFR 不受 `requireFitness` 约束
- AC-071-4: `harness trace` 与 `harness preview` 新增质量场景树展示：按 `Attribute` 分组列出每条 NFR 的优先级、质量场景四元组、绑定的适应度函数及最近检查状态（通过/告警/失败/人工豁免）；评审页保持离线单文件自包含且遵循 UI 设计规范。
  - AC-071-4/N1: 生成的评审页与 `harness trace` 输出包含按质量属性分组的质量场景树，展示各 NFR 绑定的规则编号与守护状态
  - AC-071-4/B1: 项目没有任何声明 `Attribute` 的 NFR 时，质量场景树按默认分类归组（如 `Type: Scenario` 归入 `Modifiability`）并清晰标示未绑定自动适应度函数的条目

### FR-072 领域事件与异步流建模及静态治理
- Status: Active
- Release: 16
- Priority: P2

> 场景：作为事件驱动或模块化单体项目的架构师，希望以轻量方式声明领域事件（`EVT-n`）、事件 Payload 契约以及发布/订阅关系，在不要求发布方静态 `Depends` 订阅方的前提下，用 `FLOW-n` 串联同步与异步混合流程，并由静态规则拦截孤儿事件、契约漂移和跨事件异步循环，同时在评审页自动渲染异步时序图。关键步骤：在 docs/architecture/events.md 定义 `EVT-n` → 在 `FLOW-n` 中使用 `=>` 描述发布与订阅 → 在源码标注 `harness:EVT-n` 锚点并生成快照 → `harness check` 校验一致性与异步逻辑环 → `harness preview` 渲染异步时序与事件通道。

- AC-072-1: 支持可选产物 docs/architecture/events.md 定义领域事件实体 `EVT-n`（编号格式 `EVT-\d{2,}`），必填字段 `Status`（`Active`/`Removed`）、`Publisher`（单个或逗号分隔 `MOD-n`）、`Subscribers`（逗号分隔 `MOD-n` 或 `External`）、`Covers`（需求编号），可选字段 `Domain`（须在 PRD 统一语言表格登记）、`Channel`、`Delivery`、`Exempt-Cycle`，以及首行为 `// EVT-n` 的 Payload 签名代码块；产物纳入 `harness.lock` 单位级批准与 `trace.01`~`trace.03` 追溯体系。
  - AC-072-1/N1: docs/architecture/events.md 定义合法 `EVT-01`（含 `Publisher`、`Subscribers`、`Covers` 与 `// EVT-01` 代码块），`harness check arch trace` 通过
  - AC-072-1/N2: 未使用异步事件的项目不含 docs/architecture/events.md 且 `FLOW-n` 无异步步骤时，全部事件规则静默通过（0 违规、0 告警）
  - AC-072-1/E1: `EVT-01` 的 `Publisher` 或 `Subscribers` 引用不存在的模块编号，失败并指出具体字段
  - AC-072-1/E2: `EVT-01` 缺少 `// EVT-01` 签名代码块或 `Covers` 为空，失败
  - AC-072-1/B1: `EVT-01` 的 `Subscribers` 为空（且未标 `External`）时发出告警（孤儿事件），退出码仍为 0
- AC-072-2: 扩展 `docs/architecture/flows.md` 的 `FLOW-n` 步骤语法：在原有同步调用 `MOD-a -> IF-n` 之外，支持异步发布 `MOD-a => EVT-n` 与异步订阅 `EVT-n => MOD-b`；静态校验 `MOD-a` 必须属于 `EVT-n` 的 `Publisher`、`MOD-b` 必须属于 `EVT-n` 的 `Subscribers`，且不要求 `MOD-a` 静态 `Depends` `MOD-b`。
  - AC-072-2/N1: 同一条 `FLOW-n` 混合同步步骤 `MOD-a -> IF-n` 与异步步骤 `MOD-a => EVT-01, EVT-01 => MOD-b`（`MOD-a` 不依赖 `MOD-b`），检查通过
  - AC-072-2/E1: `FLOW-n` 中 `MOD-c => EVT-01` 但 `MOD-c` 不在 `EVT-01` 的 `Publisher` 中，失败并给出流程编号与步骤序号
  - AC-072-2/E2: `FLOW-n` 中 `EVT-01 => MOD-d` 但 `MOD-d` 不在 `EVT-01` 的 `Subscribers` 中，失败并给出流程编号与步骤序号
  - AC-072-2/B1: 同一 `EVT-01` 在 `FLOW-n` 中扇出至多个订阅者（`EVT-01 => MOD-b, EVT-01 => MOD-c`），检查通过
- AC-072-3: 静态检测跨事件异步逻辑环：当模块间通过发布/订阅链形成闭环（如 `MOD-a => EVT-01 => MOD-b => EVT-02 => MOD-a`）且闭环上无事件显式声明指向有效已批准 ADR 的 `Exempt-Cycle: <ADR-n>` 说明终止条件时，报告失败并输出完整环路路径。
  - AC-072-3/N1: 模块间事件发布/订阅有向图无环，检查通过
  - AC-072-3/E1: `MOD-a => EVT-01 => MOD-b => EVT-02 => MOD-a` 构成闭环且无 `Exempt-Cycle` 豁免，失败并列出完整环路路径
  - AC-072-3/B1: 闭环中任一事件声明指向有效已批准 ADR 的 `Exempt-Cycle` 说明幂等与终止条件，检查通过
- AC-072-4: 多语言源码锚点与 Payload 契约演进保护：复用语言分析器（`MOD-14`）在全部已注册编程语言（Go、TypeScript、Python、Java、C++、Rust、Swift、C#）中支持 `harness:EVT-n` 锚点（按各语言注释语法如 `// harness:EVT-n` 或 `# harness:EVT-n`）提取事件类型签名并纳入契约快照与签名一致性校验；修改或删除已锁定 `EVT-n` 的 Payload 签名时，要求 PRD 变更日志登记 `Breaking:` 变更（复用 `if.01`、`if.04` 机制与计划中/未来版本豁免策略）。
  - AC-072-4/N1: 源码事件类型带 `harness:EVT-01` 锚点且提取签名与 docs/architecture/events.md 一致，检查通过
  - AC-072-4/E1: 修改已批准 `EVT-01` 的 Payload 字段但未在 PRD 变更日志登记 `Breaking:` 变更，失败
  - AC-072-4/E2: 纳入范围且非计划中的 `EVT-01` 在源码中缺失 `harness:EVT-01` 锚点或签名漂移，失败
  - AC-072-4/B1: `Covers` 全部属于未来版本（`Release > Current-Release`）或仅被尚未实现的 `Todo` 任务引用的 `EVT-n`，按既有计划中策略跳过源码锚点检查
- AC-072-5: `harness preview` 集成异步事件视图：在架构视图提供可选领域事件通道叠加开关；模块详情抽屉展示本模块发布与订阅的 `EVT-n` 清单；`FLOW-n` 垂直生命线时序图以虚线开放箭头与独立事件标签区分异步发布/订阅步骤；无 docs/architecture/events.md 的项目不展示事件空控件。
  - AC-072-5/N1: 含 `EVT-01` 与异步 `FLOW-n` 的项目生成的评审页包含领域事件通道开关、模块发布/订阅清单与异步时序虚线箭头
  - AC-072-5/B1: 无 docs/architecture/events.md 的项目生成的评审页不显示多余的事件空控件

### FR-073 演进耦合与模块认知负载观测
- Status: Active
- Release: 16
- Priority: P1

> 场景：作为架构师或模块负责人，希望结合 Git 演进历史与模块结构信息，客观查看哪些模块处于高频变更且结构承重大的热点、哪些模块之间存在无静态依赖的隐性变更共现、以及哪些共现跨越不同 `Owner` 导致协同摩擦，并能在架构评审页按需叠加查看，从而基于确定性事实决定拆分或合并模块。关键步骤：扫描滑动窗口内的 Git 提交与任务归属 → 计算模块演进事实与变更共现对 → `harness stats --evolution` 输出事实报告、`evo.*` 输出非阻断告警、`harness preview` 在架构拓扑图按需叠加演进热力与隐性共现边。

- AC-073-1: 新增 `harness stats --evolution [--commits <N>] [--by task|commit] [--format md|json]`（延续 `FR-032` 只列事实、不打分原则）：扫描最近 `N` 次提交（默认取 `harness.json` 的 `evolution.windowCommits`，缺省 `200`），默认按 `task` 维度聚合（含 `Task: T-n` 尾注的多次提交合并为一次逻辑变更，无 `Task:` 尾注时按单个提交计算），并支持 `--by commit` 切换为按单次提交统计；自动排除 `Kind: mechanical` 任务提交以及单次触达模块数超过上限（默认 `evolution.maxModulesPerCommit: 5`）的大范围变更；按模块输出变更提交数、触达任务数、增删行数、非测试源文件数、代码行数、对外接口数、`Fan-In`/`Fan-Out`、不稳定度 `I`、`Owner` 与窗口内不同提交作者数。
  - AC-073-1/N1: 在有提交历史的 git 仓库执行 `harness stats --evolution`，输出每个模块的演进与结构事实表，Markdown 与 `--format json` 数值完全一致
  - AC-073-1/N2: 带 `Kind: mechanical` 任务的提交被自动排除，不计入模块变更次数与变更共现统计
  - AC-073-1/B1: 目录非 git 仓库、无提交或历史提交少于最小样本数（默认 `evolution.minSamples: 10`）时，输出明确原因说明与空列表，退出码为 0
  - AC-073-1/E1: 传入非法参数（如 `--format xml`、`--by author` 或 `--commits 0`），返回明确参数错误与非 0 退出码
- AC-073-2: 在同一观测结果中计算并输出模块间变更共现事实列表：统计满足最小共现次数（默认 `evolution.minCoChanges: 5`）且耦合度 `C_AB / min(C_A, C_B)` 不低于阈值（默认 `evolution.couplingThreshold: 0.50`）的模块对 `(MOD-a, MOD-b)`，明确输出共现次数、耦合度、是否存在静态 `Depends` 边（`implicit: true/false`）以及两模块 `Owner` 是否存在差异（`crossOwner: true/false`）。
  - AC-073-2/N1: 两个无静态依赖的模块在窗口内共现 8 次且耦合度为 0.80，报告输出该模块对并标记 `implicit: true`
  - AC-073-2/N2: 两个分别声明不同 `Owner` 的模块达到共现阈值，报告标记 `crossOwner: true`
  - AC-073-2/B1: 某对模块仅共现 2 次（即使耦合度为 1.00），因低于 `minCoChanges`（默认 5）不进入共现报告
  - AC-073-2/B2: 默认 `--by task` 模式下，同一 `Task: T-n` 下的多个拆分提交合并为一次逻辑变更计算共现；切换 `--by commit` 时按单个提交独立计算
- AC-073-3: 新增演进诊断规则 `evo.01`（无静态依赖的隐性变更共现与跨 `Owner` 变更共现）与 `evo.02`（模块热点与高认知负载事实：窗口内变更提交数达到 `minCommits`（默认 `8`）且同时满足任一结构承载阈值——非测试源文件数 `>= 15`、对外接口数 `>= 8`、`Fan-Out >= maxFanOut - 1` 或近 30 天拦截次数 `blocks30d >= 5`，全部阈值可在 `harness.json` 的 `evolution` 段配置）。两条规则默认级别为告警（`Warn: true`，不阻断 `pre-commit` 与任务完成），且只输出客观事实数值与操作建议，不输出黑盒综合分。
  - AC-073-3/N1: 某对无静态依赖模块超过共现阈值，`evo.01` 输出 `Warn: true` 告警且 `harness check` 退出码仍为 0
  - AC-073-3/N2: 某模块在窗口内变更提交数达到 `8` 且非测试源文件数达到 `15`，`evo.02` 输出 `Warn: true` 告警并列出具体触发的客观事实数值
  - AC-073-3/B1: 历史提交不足最小样本数或非 git 仓库时，`evo.01` 与 `evo.02` 静默跳过不产生误报
- AC-073-4: `harness preview` 在架构模块依赖拓扑图增加可选的演进热力与隐性耦合叠加开关（默认关闭）：开启后在模块节点上以非纯色编码（角标数值与边框阶梯样式）展示窗口变更频次与热点事实，并以独立虚线弧绘制隐性变更共现边（标注共现次数、耦合度、无静态依赖或跨 `Owner` 标签），点击节点或共现边可在右侧详情抽屉查看完整演进事实。
  - AC-073-4/N1: 含有效 Git 历史且达到最小样本数的仓库生成的评审页包含演进叠加数据与开关，开启后展示模块变更频次角标与隐性共现边
  - AC-073-4/B1: 非 git 仓库或提交样本不足时，演进叠加开关显示禁用与原因提示，不影响正常架构拓扑浏览

### FR-074 批准前只读预检
- Status: Active
- Release: 17
- Priority: P0

> 场景：作为使用 AI 编程代理推进需求、架构或任务规划的开发者，希望在切换终端执行 `harness approve` 之前，先由代理通过只读批准预检命令复现与真实批准完全一致的校验管线（涵盖未来版本 Active 需求的验收用例完整性、上游批准链硬阻断、批准前自定义规则与复用提示），避免人工往返打回，同时坚守代理永不写锁文件且人机确认零漂移的安全边界。关键步骤：代理运行 `harness preflight <target>`（或只读别名 `harness approve --dry-run <target>`）确认 0 阻断并获取 8 位批次校验码 → 生成 `harness preview --open` → 人在交互终端核对批次校验码并确认 `harness approve <target>`。

- AC-074-1: 提供独立只读批准预检命令 `harness preflight [--cascade] [--json] <产物或单位>` 与直觉别名 `harness approve --dry-run [--cascade] [--json] <产物或单位>`，两者在非交互终端下均可正常运行、跳过代理命令等待（不检查 `.harness/snap/`）且绝不写入 `harness.lock`；其校验管线与真实 `harness approve` 一致，覆盖待批单位范围过滤、临时快照试算、未来版本 Active 需求验收用例完整性校验（`AC-065-3`）、上游未批或失效硬阻断、批准前自定义规则（`AC-046-7`）与 `reusedCoversHint` 复用提示。
  - AC-074-1/N1: 在非交互终端执行 `harness preflight prd` 或 `harness approve --dry-run prd`，全部规则与上游链通过时退出码为 0、`harness.lock` 内容不变，并输出待批准单位清单、变更类型与精确人工批准命令
  - AC-074-1/N2: 传入 `--json` 时输出结构化预检报告（含目标、批次校验码、待批单位列表、违规列表、提示列表与建议命令），与文本模式结论一致
  - AC-074-1/E1: 目标包含上游未批准单位、缺失边界用例的未来版本 Active 需求或未通过的批准前自定义规则时，退出码为 1 并输出全部阻断违规与修复命令，`harness.lock` 不变
  - AC-074-1/B1: 目标没有待批准内容时，输出“没有待批准的内容”并退出码为 0；存在活跃 `.harness/snap/` 会话快照时预检不阻塞等待
- AC-074-2: 批次校验码防漂移机制：批准预检输出（文本与 `--json`）、`harness preview` 页面与交互终端 `harness approve` 确认提示均输出同一算法计算的 8 位十六进制批次校验码（对排序后的待批单位编号、规范化正文哈希与上游哈希集合取 SHA-256 前 8 位）；预检后若待批内容或上游状态发生任意变动，真实 `harness approve` 现场重算并产生不同校验码，且严禁提供跳过人工确认或从预检文件直接批准的参数。
  - AC-074-2/N1: 产物未改动时，`harness preflight <target>`、`harness preview <target>` 与交互终端 `harness approve <target>` 展示的 8 位批次校验码一致
  - AC-074-2/E1: 预检后修改目标产物任一字符，真实 `harness approve` 展示的新校验码与预检输出不同
  - AC-074-2/B1: 组合 `--cascade` 时，批次校验码覆盖本次级联集合内全部待批与失效下游单位
- AC-074-3: 安全边界与防误判输出：代理命令门禁（`gate.command`）直接拦截代理执行不带 `--dry-run` 的 `harness approve` 命令并提示改用 `harness preflight`；预检文本输出显式声明“仅校验规则与上游链，未写入 harness.lock；需求与设计语义仍须人工评审”，并汇总新增、修改、失效单位数与级联影响数。
  - AC-074-3/N1: 代理通过门禁执行 `harness preflight prd` 或 `harness approve --dry-run prd` 被放行，输出包含只读声明与影响面摘要
  - AC-074-3/E1: 代理通过门禁执行 `harness approve prd` 或 `harness approve --cascade FR-001` 被 `gate.command` 直接拒绝，提示改用 `harness preflight`
  - AC-074-3/B1: `harness approve` 同时传入 `--dry-run` 与 `--view` 时返回参数错误（退出码 2），不触发打开浏览器或写文件操作
- AC-074-4: 流程 skill 衔接：`clarify`、`change`、`architect`、`plan` 四个产物阶段 skill 模板在生成评审页与交由人批准前，明确引导先运行 `harness preflight <目标>` 确认 0 阻断，再展示 `harness preview --open` 并把批次校验码与精确 `harness approve` 命令一并交给用户。
  - AC-074-4/N1: `clarify`、`change`、`architect`、`plan` 四个 skill 模板均包含先运行 `harness preflight` 的指引，静态测试通过
  - AC-074-4/E1: 任一产物阶段 skill 模板缺少 `harness preflight` 指引时，静态测试失败

### FR-075 长产物归档、锁文件瘦身与按需上下文提取
- Status: Active
- Release: 17
- Priority: P0

> 场景：项目经历多轮 Release 迭代后，`docs/PRD.md`、`docs/tasks.md`、`docs/progress.md` 与 `harness.lock` 会持续膨胀，既拖慢门禁加载，也让 AI 编程代理通读完整文档时消耗大量上下文窗口。关键步骤：通过 `harness archive` 将已完成 Release 的历史任务与进度迁移至只读归档目录 → 将 `harness.lock` 升级为 `version: 3`（主锁文件剥离已批正文至按需加载的 gzip 压缩快照 `.harness/approved-texts.json.gz`，并裁剪已归档任务正文） → 通过 `harness shard prd` 将单体 PRD 拆分为 `docs/prd/*.md` 分片 → 通过 `harness index` 与 `harness context <实体编号>` 按需提取最小依赖锥上下文。

- AC-075-1: 历史任务与进度产物归档：扩展工作区支持归档路径 `docs/tasks/archive/release-*.md` 与 `docs/progress/archive/*.md`，并提供 `harness archive --release <R>` 命令，将目标 Release 范围内已 `Done`（且其 `Covers` 对应需求归属版本不大于 `R`）的任务从 `docs/tasks.md` 迁移至 `docs/tasks/archive/release-<R>.md`，同时将其在 `docs/progress.md` 中的对应条目迁移至 `docs/progress/archive/release-<R>.md`，使活跃 `docs/tasks.md` 与 `docs/progress.md` 仅保留当前与未完成项。已归档任务继续参与编号唯一性校验（禁止复用已归档 `T-n`），但不被重复要求重新批准或阻塞热路径门禁。
  - AC-075-1/N1: 执行 `harness archive --release 16` 后，对应已完成任务与进度记录移入 `docs/tasks/archive/release-16.md` 与 `docs/progress/archive/release-16.md`，`docs/tasks.md` 仅保留其余任务，全量 `harness check` 通过
  - AC-075-1/E1: 在活跃 `docs/tasks.md` 中复用已归档任务编号（如已归档 `T-001`），`harness check` 报告编号重复错误
  - AC-075-1/E2: 目标 Release 存在未完成（`Todo`、`InProgress` 或 `Blocked`）任务且未指定 `--only-done` 时，拒绝归档并列出未完成任务编号
  - AC-075-1/B1: 目标 Release 没有可归档的已完成任务时，输出提示且不改写任何文件，退出码为 0
- AC-075-2: 锁文件 v3 瘦身与按需正文快照：升级 `harness.lock` 支持 `version: 3`，主锁文件 `harness.lock` 的 `units` 仅保存轻量校验元数据（`hash`、`upstream`、`by`、`at`），不再内嵌完整已批正文 `text`；活跃批准单位的已批正文写入独立 gzip 压缩快照 `.harness/approved-texts.json.gz`（列入受保护文件，随仓库提交且不依赖 Git 对象库），已归档 `Done` 任务的正文从压缩快照中裁剪释放。普通检查与门禁热路径不解压 `.harness/approved-texts.json.gz`，仅在 `harness approve`、`harness preflight`、`harness preview` 需要计算逐行差异时按需加载；同时向后兼容读取 `version: 2` 锁文件，并在执行 `harness lock` 或 `harness archive` 时自动升级为 `version: 3`。
  - AC-075-2/N1: 含 `version: 2` 锁文件的项目执行 `harness lock` 或 `harness archive` 后，`harness.lock` 升级为 `version: 3` 且不含 `units.*.text` 字段，`.harness/approved-texts.json.gz` 生成，交互式 `harness approve` 与 `harness preview` 仍准确展示逐行差异
  - AC-075-2/N2: 归档已完成任务后，`.harness/approved-texts.json.gz` 不再包含已归档 `T-n` 的正文，主锁文件与正文快照总大小较原 `version: 2` 锁文件缩减超过 50%
  - AC-075-2/B1: `.harness/approved-texts.json.gz` 缺失或损坏时，`harness check` 与门禁仍依据主 `harness.lock` 的哈希正常校验，仅在 `approve` 或 `preview` 展示差异时降级提示缺少旧文本基线而不崩溃
  - AC-075-2/B2: 在无 Git 目录中，`version: 3` 锁文件与 `.harness/approved-texts.json.gz` 的读写与差异展示正常工作
- AC-075-3: 单体 PRD 分片辅助命令 `harness shard prd`：基于已支持的 `docs/prd/*.md` 一级分片机制，提供 `harness shard prd [--by release|group] [--dry-run] [--force]` 命令，将 `docs/PRD.md` 中的功能需求条目按选定维度安全拆分至 `docs/prd/<分片名>.md`（保留 `docs/PRD.md` 承载背景、统一语言、不做清单、待澄清项、澄清记录、变更日志与分片索引）；拆分前后每条 `FR-n` 批准单位的规范化内容哈希保持不变，已批准 `FR-n` 的批准状态不失效。
  - AC-075-3/N1: 对含多条 FR 的单体 `docs/PRD.md` 执行 `harness shard prd --by release`，生成对应 `docs/prd/*.md` 文件，`harness check prd` 0 违规且既有已批准 `FR-n` 的批准状态不失效
  - AC-075-3/B1: 传入 `--dry-run` 时仅输出拟生成的分片映射清单而不修改磁盘文件
  - AC-075-3/E1: `docs/prd/` 已存在同名目标文件且未指定 `--force` 时，拒绝覆盖并返回非 0 退出码
- AC-075-4: 按需上下文提取与实体索引：新增只读命令 `harness index [--format md|json]`（输出全项目全部活跃实体的紧凑摘要表：编号、标题、状态、版本、覆盖与依赖边）与 `harness context <实体编号> [--format md|json]`（按追溯图仅提取目标实体的最小依赖锥正文——例如传入 `T-n` 时仅输出该任务、其直接覆盖的 `FR`/`NFR`/验收标准/验收用例、关联的 `MOD`/`IF`/`EVT`/`FLOW`/`ADR` 及正文中命中的 `TERM` 定义，过滤无关历史条目）。
  - AC-075-4/N1: 执行 `harness context <T-n>` 输出的 Markdown 与 JSON 均包含目标任务、其直接覆盖需求与设计元素正文，且不包含无关任务与无关需求正文
  - AC-075-4/N2: 执行 `harness index` 输出全项目活跃实体摘要，JSON 与 Markdown 实体数量完全一致
  - AC-075-4/E1: `harness context` 传入不存在的实体编号时，返回明确错误与非 0 退出码
  - AC-075-4/B1: 传入 `FR-n` 或 `MOD-n` 时，自动按该实体视角提取上下游直接关联的最小依赖锥（含双向追溯邻居与命中术语）
- AC-075-5: 流程 skill 衔接：`implement`、`review`、`plan`、`architect`、`change` 五个 skill 模板更新指引，优先通过 `harness index` 与 `harness context <实体编号>` 按需获取最小上下文，替代通读全量 `docs/PRD.md`、`docs/tasks.md` 与 `docs/progress.md`。
  - AC-075-5/N1: `implement`、`review`、`plan`、`architect`、`change` 五个 skill 模板均包含使用 `harness index` 或 `harness context` 的指引，静态测试通过
  - AC-075-5/E1: 任一模板缺少该按需上下文指引时，静态测试失败

### FR-076 架构演进诊断与 evolve 流程引导
- Status: Active
- Release: 18
- Priority: P1

> 场景：作为架构师或模块负责人，希望在 `harness stats --evolution` 既有的模块演进事实基础上，进一步看到每个模块近 30 天拦截按规则编号的精确分布，并能对热点模块下钻到文件级共现剖析（X-Ray）以定位行为拆分接缝，同时通过内置 `evolve` skill 将五源事实转化为可验证的演进处方与 ADR，防止盲目重构。关键步骤：运行 `harness stats --evolution --format json` 与 `--xray <MOD-n>` 采集五源事实 → 按证据矩阵诊断根因与拆分接缝 → 过滤冷模块与样本不足项 → 产出 ADR 并经 `harness preflight` 与 `harness preview --open` 交人工审批。

- AC-076-1: 扩展 `harness stats --evolution` 输出按规则拆解的拦截分布与单模块文件级共现剖析（`--xray <MOD-n>`）：`ModuleEvolution` 新增 `blocksByRule`（近 30 天事件日志中命中该模块的各规则拦截次数映射，Markdown 与 JSON 数值一致）；传入 `--xray <MOD-n>` 时，仅扫描落在该模块 `Paths` 内的滑动窗口提交历史（沿用排除 `Kind: mechanical` 与超广跨模块提交的口径），输出该模块的高频变更文件事实表（变更次数、增删行数、作者数）与满足最小共现阈值的文件级共现对（共现次数与耦合度），只列事实、不输出黑盒综合分。
  - AC-076-1/N1: 在有提交历史与事件日志的仓库执行 `harness stats --evolution --format json` 与 Markdown 模式，输出包含 `blocksByRule` 按规则拆解且两格式数值完全一致
  - AC-076-1/N2: 执行 `harness stats --evolution --xray MOD-01`，输出 `MOD-01` 的文件热点事实表与文件级变更共现对，Markdown 与 `--format json` 数值一致
  - AC-076-1/E1: `--xray` 传入不存在的模块编号，或未搭配 `--evolution` 单独使用 `--xray` 时，返回明确参数错误与非 0 退出码
  - AC-076-1/B1: 目录非 git 仓库或目标模块有效变更样本不足最小样本数时，`--xray` 输出明确原因说明与空列表，退出码为 0
- AC-076-2: 新增内置 `evolve` skill 模板（`internal/scaffold/templates/skills/evolve/SKILL.md`）并随 `harness init` 分发：声明 frontmatter `name: evolve` 与 `check: harness check evo arch trace`；规定五源只读诊断流程（`harness stats --evolution`、`--xray <MOD-n>`、`harness check evo`、`docs/debt.md`、`harness trace --quality`）、证据到演进动作的决策矩阵（隐性共现抽接口或事件、碎模块高耦合合并、跨 Owner 边界对齐、多簇热点沿行为接缝拆分、冷模块或样本不足明确建议不动）、大面积搬迁标 `Kind: mechanical` 及产出 ADR 绑定适应度函数后经 `harness preflight` 与 `harness preview --open` 交人工审批的红线。
  - AC-076-2/N1: `evolve` skill 模板存在且包含五源诊断、`--xray`、冷模块不动红线与 `harness preflight`/`preview` 交接指引，静态测试通过
  - AC-076-2/E1: `evolve` skill 模板缺少五源诊断、`--xray` 或冷模块防过度重构红线时，静态测试失败

### FR-077 新工程环境诊断与 init 引导 skill
- Status: Active
- Release: 18
- Priority: P1

> 场景：作为首次在新项目接入 `harness` 的开发者，希望有一条只读环境诊断命令一次性排查 Git 仓库、本地钩子、配置文件、目标语言工具链可执行性与代理钩子状态，并配有一套交互式 `init` skill 向导在严守 `harness.json` 写保护红线的前提下引导完成骨架初始化与就绪验收，平滑进入需求澄清。关键步骤：运行 `harness doctor` 体检环境 → `init` skill 探测项目语言清单并与人确认语言/子工程 `cwd`/代理/CI/`--ui`/`start`/`smoke` → 执行精确 `harness init` 与人工补齐配置片段 → 复跑 `harness doctor` 全部通过并衔接 `clarify` skill。

- AC-077-1: 新增只读环境与配置诊断命令 `harness doctor [--json]`：确定性检查（1）Git 仓库与本地 `pre-commit`/`commit-msg` 钩子就绪性；（2）`harness.json` 存在性与解析有效性、声明的 `languages`/`sourcePaths` 与 `tools.<lang>.cwd` 路径有效性；（3）按声明语言检查 `format`/`lint`/`test` 工具命令首词在 `PATH` 中的可执行性；（4）已启用代理的 hook 配置一致性及 `start`/`smoke` 配置状态（`start` 未配置时输出 `warn`）。每项输出 `pass`、`warn` 或 `fail` 状态与具体修复命令；支持 `--json` 且与文本输出项数与状态完全一致；存在任一 `fail` 项时退出码为 1，无 `fail` 时退出码为 0；严格只读不修改任何文件。
  - AC-077-1/N1: 环境、Git 钩子、配置与语言工具链齐全的项目执行 `harness doctor` 与 `harness doctor --json`，全部关键项为 `pass`、退出码为 0 且文本与 JSON 项数和结论一致
  - AC-077-1/E1: 缺少 `.git`、缺少本地 git 钩子或配置了不存在的 `lint` 工具命令时，输出对应 `fail` 项与可操作修复建议，退出码为 1 且不改写任何文件
  - AC-077-1/B1: 尚未运行 `harness init`（缺少 `harness.json`）的空目录执行 `harness doctor`，输出明确初始化提示与 `harness init` 命令且不崩溃
- AC-077-2: 新增内置 `init` skill 模板（`internal/scaffold/templates/skills/init/SKILL.md`）并随 `harness init` 分发：声明 frontmatter `name: init` 与 `check: harness check cfg ci`；引导代理先只读探测语言清单文件并运行 `harness doctor`，与人确认语言栈、多子工程目录、代理、CI、`--ui` 及 `start`/`smoke` 命令，严守 `gate.protect` 红线（明确禁止代理直接编辑 `harness.json`，给出精确 `harness init` 命令与人工补写片段），最终复跑 `harness doctor` 与 `harness check` 验证就绪并衔接 `clarify` skill。
  - AC-077-2/N1: `init` skill 模板存在且包含 `harness doctor` 体检、禁止代理直写 `harness.json` 红线及衔接 `clarify` 指引，静态测试通过
  - AC-077-2/E1: `init` skill 模板缺少 `harness doctor` 或缺少禁止代理直写 `harness.json` 红线时，静态测试失败

### FR-078 需求与架构驱动的无用代码候选审计与 prune 清理引导
- Status: Active
- Release: 18
- Priority: P1

> 场景：作为持续演进项目的维护者，当部分需求、模块或接口标为 `Removed` 或架构收敛后，希望通过零外部依赖的确定性只读审计找出残留的孤儿源文件、失效锚点、未引用接口、孤儿事件、死测试、幽灵模块依赖与废弃白名单依赖，并由 `prune` skill 严守“先出候选清单经人确认、再走合规变更与小切片删除”的安全边界，避免误删有效入口或破坏契约保护。关键步骤：运行 `harness prune --format json` 扫描 7 类确定性孤儿候选 → `prune` skill 结合 `harness context` 补充语义残留并输出分级《清理候选清单》 → 人确认后先补合规 `CHG`/ADR → 按小切片任务删除并运行 `harness snapshot`、`harness check` 与测试验证。

- AC-078-1: 新增只读确定性无用代码候选审计命令 `harness prune [--format md|json]`（基于项目快照与语言分析器，零外部网络与第三方工具调用，严格不修改任何文件）：按以下 7 类扫描输出带类别、文件、行号、关联编号、原因与建议动作的候选清单——（1）`orphan-source`：位于 `sourcePaths` 内但不属于任何 `Active` 模块 `Paths` 的非测试源文件；（2）`stale-anchor`：源码中指向 `Removed` 或不存在的 `IF-n`/`EVT-n` 的锚点；（3）`unused-interface`：未被任何 `FLOW-n` 步骤引用且无跨模块 `Imports` 引用的非入口模块 `IF-n`（自动排除 `EXT-n` 扩展点接口与入口模块）；（4）`orphan-event`：`Subscribers` 为空（且未标 `External`）或状态为 `Removed` 却仍有步骤/锚点引用的 `EVT-n`；（5）`dead-test`：集成测试中仅引用已 `Removed` 验收用例的测试函数；（6）`ghost-dep`：`MOD.Depends` 声明了某下游模块但本模块全部源码无任何实际 `Imports` 指向该下游模块的幽灵依赖边（排除尚无源文件的计划中模块）；（7）`unused-dep`：docs/dependencies.md 白名单登记了某包但对应生态清单文件已无该直接依赖。Markdown 与 `--format json` 候选总数与条目完全一致，相同快照输出逐字节一致（`NFR-001`）；有或无候选时退出码均为 0（只列事实候选），非法 `--format` 返回退出码 2。
  - AC-078-1/N1: 含未归属源文件、失效 `IF-n` 锚点、幽灵 `MOD.Depends` 边与仅引用 `Removed` 用例的死测试的项目执行 `harness prune`，准确检出全部对应类别候选，Markdown 与 `--format json` 候选数一致，退出码为 0 且不修改任何文件
  - AC-078-1/N2: 无孤儿源码、失效锚点、死测试与冗余依赖的洁净项目执行 `harness prune`，输出 0 条候选且退出码为 0
  - AC-078-1/B1: 声明为 `EXT-n` 扩展点接口的 `IF-n` 与尚无源文件的计划中模块不误报为 `unused-interface` 或 `ghost-dep`
  - AC-078-1/E1: 传入非法格式参数（如 `--format xml`）时返回明确参数错误与退出码 2
- AC-078-2: 新增内置 `prune` skill 模板（`internal/scaffold/templates/skills/prune/SKILL.md`）并随 `harness init` 分发：声明 frontmatter `name: prune` 与 `check: harness check trace deps test`；强制两阶段安全清理——第一阶段运行 `harness prune` 与 `harness context` 输出分级《清理候选清单》（标明证据与风险）且严禁未经人确认直接批量删代码；第二阶段删除前先核对受追溯测试/锁定接口是否已有对应 `CHG`（破契约须 `Breaking:`）或已批准 ADR，保护动态注册入口与 `EXT-n` 扩展点，按单任务小切片删除并跑通 `harness snapshot`、`harness check` 与测试。
  - AC-078-2/N1: `prune` skill 模板存在且包含 `harness prune` 审计、禁止未经确认直接批量删除及先合规变更再切片清理红线，静态测试通过
  - AC-078-2/E1: `prune` skill 模板缺少 `harness prune` 或缺少禁止直接批量删除红线时，静态测试失败

### FR-079 现有工程渐进式迁移与基线棘轮门禁
- Status: Active
- Release: 19
- Priority: P1

> 场景：作为需要将已有大量历史代码的老工程接入 `harness` 的架构师与维护者，希望先通过只读扫描量化存量违规与语言目录规模，再通过受门禁保护、只减不增的违规基线（.harness/baseline.json）冻结允许豁免的存量噪音规则，同时严守核心安全与批准红线绝不冻结、新增修改行零豁免，并由四阶段 `migrate` skill 引导绞杀切片或全仓纳管。关键步骤：运行 migrate scan 输出存量盘点 → 人工执行 baseline freeze 冻结可豁免存量违规 → 新增代码严格拦截且修复旧债后运行 baseline shrink 单向收缩基线。

- AC-079-1: 提供只读存量扫描命令 harness migrate scan [--format md|json]（输出语言分布、源文件数、按规则统计的当前违规数，明确区分可冻结噪音规则与不可冻结红线规则，严格不修改磁盘）以及受保护违规基线命令 harness baseline freeze 与 harness baseline shrink：baseline freeze 仅将允许冻结的存量噪音规则（`lint.01`、`deps.03`、`deps.04`、`deps.05`、`deps.06`、`supp.01`、`ui.01`、`ui.02`、`ui.03`、`unit.03`）当前违规指纹确定性写入 .harness/baseline.json（按规则、文件、指纹排序）；核心红线规则（`approve.*`、`commit.*`、`if.05`、`prd.*`、`task.*`、`gate.*`）严禁冻结且即使手动写入也不豁免；baseline shrink 对照当前检查结果自动删除已消除的旧条目且绝不新增条目；.harness/baseline.json 列入门禁受保护文件（`gate.protect`），代理严禁直接写入。
  - AC-079-1/N1: 对含存量可冻结违规（如 `supp.01`、`deps.03`）的仓库执行 baseline freeze 生成 .harness/baseline.json 后，再次运行 `harness check` 跳过已冻结存量违规并返回退出码 0，新引入的未冻结同类违规仍失败（退出码 1）
  - AC-079-1/N2: 修复一条已冻结存量违规后执行 baseline shrink，该条目从 .harness/baseline.json 移除且总条目数严格减少，不新增任何条目
  - AC-079-1/E1: 红线规则（如 `prd.01`、`task.01`、`if.05`）的违规即使出现在 .harness/baseline.json 中也不获豁免，`harness check` 仍报告失败；代理通过门禁直接写入 .harness/baseline.json 被 `gate.protect` 拒绝
  - AC-079-1/B1: 无 .harness/baseline.json 的既有项目行为完全不变；执行 migrate scan（Markdown 与 `--format json` 数值一致）严格只读且退出码为 0
- AC-079-2: 单向棘轮校验与新增变更行不豁免（Clean-as-You-Code）：当 Git 仓库存在 .harness/baseline.json 时，新增内置基线棘轮规则校验相对父提交或 `HEAD` 不得在无有效已批准 ADR 引用 .harness/baseline.json 的情况下新增违规指纹（仅允许删除收缩）；同时当某条可冻结规则违规落在当前工作区 `git diff` 新增或修改的行号范围内时，该违规不享受基线豁免，强制当场修复。
  - AC-079-2/N1: 在已有 .harness/baseline.json 的 Git 仓库中修改旧文件并在新增修改行引入一条违规，即使同文件存在已冻结旧违规，该新增修改行违规仍被 `harness check` 拦截
  - AC-079-2/E1: 相对 `HEAD` 向 .harness/baseline.json 追加新违规指纹且无有效已批准 ADR 支撑，基线棘轮规则报告失败
  - AC-079-2/B1: 相对 `HEAD` 仅从 .harness/baseline.json 删除已消除的违规指纹（单向收缩），基线棘轮规则通过
- AC-079-3: 新增内置 `migrate` skill 模板（internal/scaffold/templates/skills/migrate/SKILL.md）并随 `harness init` 分发：声明 frontmatter `name: migrate` 与 `check: harness check cfg arch`；规范四阶段老工程迁移流程（Phase 0 运行 migrate scan 输出《纳管评估报告》 → Phase 1 引导人工选择绞杀切片 Mode A 或全仓基线冻结 Mode B → Phase 2 按改造域增量逆向编写 PRD 与架构并分阶段提交批准 → Phase 3 日常改动先补刻画测试、消解旧债后运行 baseline shrink 单向收敛），并明确禁止代理直接编辑 .harness/baseline.json 与 `harness.json` 的红线。
  - AC-079-3/N1: `migrate` skill 模板存在且包含四阶段流程、migrate scan、baseline freeze/shrink、绞杀切片与禁止代理直写受保护文件红线，静态测试通过
  - AC-079-3/E1: `migrate` skill 模板缺少四阶段流程或缺少禁止代理直写 .harness/baseline.json 红线时，静态测试失败

### FR-080 多阶段产物协同（独立产品模式、规格包导出与下游同步）
- Status: Active
- Release: 19
- Priority: P1

> 场景：作为先用 `harness` 澄清需求的产品经理与后续另开代码仓设计开发的研发团队，希望产品经理可在无编程语言、无源码目录的产品模式工作区中完成需求与 UI 规范评审批准，并导出带批准出处的离线规格包；研发代码仓导入并持续同步规格包时，保留上游产品层批准出处，同时借由锁文件上游哈希图精准失效受改动需求波及的下游设计与任务。关键步骤：产品仓执行 `harness init --mode product` → 澄清批准并运行 export spec → 研发仓运行 sync spec 导入与持续增量同步。

- AC-080-1: 扩展 `harness init` 支持 `--mode product`（缺省为标准代码模式）：生成带 `"mode": "product"` 的轻量 `harness.json`（不要求声明 `languages`、`sourcePaths`、`start`、`smoke`），仅分发 `clarify`、`change`、`ui` 三个产品期 skill 与产品期 CI 模板（仅运行 `prd`、`term`、`ui`、`approve` 检查）；产品模式项目在无 Git 目录与无源代码时执行 `harness check` 仅运行产品层适用规则（自动跳过源码、工具、测试、架构与任务类规则）且通过。
  - AC-080-1/N1: 空目录执行 `harness init --mode product` 生成 `"mode": "product"` 的 `harness.json` 与 `clarify`/`change`/`ui` 三个 skill（不含 `implement`/`architect`/`plan`），执行 `harness check` 退出码为 0
  - AC-080-1/E1: `--mode` 传入非法取值（如 `--mode unknown`）时返回明确参数错误与非 0 退出码，且不写入任何文件
  - AC-080-1/B1: 未指定 `--mode` 的 `harness init --lang go` 行为与生成文件列表保持完全向后兼容
- AC-080-2: 提供产品工作区离线规格包导出命令 harness export spec --out <目录>：校验当前产品层规则通过且无 `Open` 状态待澄清项后，将 `docs/PRD.md`（及存在的 `docs/prd/*.md`、`docs/ui.md`、`design/tokens.json`）连同确定性清单 spec-manifest.json（记录规格包版本、源标识、每个导出文件的 SHA-256 哈希，以及全部产品层批准单位的规范化哈希、批准人与时间）写出至 `<目录>`；不导出任何源码或工程层任务。
  - AC-080-2/N1: 在已批准 PRD 的产品模式工作区执行 export spec --out <目录>，输出包含 spec-manifest.json、PRD 文档与产品层批准出处的离线规格包，退出码为 0
  - AC-080-2/E1: PRD 存在 `Open` 待澄清项或 `prd.*` 规则违规时，export spec 拒绝导出并返回非 0 退出码，不写出不完整清单
  - AC-080-2/B1: 无 Git 目录下对同一产品工作区重复执行 export spec，导出的 spec-manifest.json 文件与单位哈希集合完全一致
- AC-080-3: 提供代码仓上游规格同步命令 harness sync spec <规格包目录> [--dry-run]：校验 spec-manifest.json 格式与全部导出文件的 SHA-256 完整性（哈希不匹配即拒绝且不改写磁盘），将规格文件同步至本地工作区，并将规格包中已批准的产品层单位（附带 `source` 出处标记）合并写入本地锁文件，同时保留本地既有的工程层批准记录（`MOD`/`IF`/`FLOW`/`ADR`/`T`）；当上游某需求内容变化时，本地锁文件的 `upstream` 哈希图自动使依赖该需求的下游设计或任务批准失效，未变化需求对应的下游批准保持有效；`--dry-run` 仅输出拟变更文件与受影响下游单位列表而不改写磁盘。
  - AC-080-3/N1: 研发仓首次执行 sync spec 导入规格包后，产品层已批准单位直接生效（无需重复批准 PRD），本地锁文件记录出处 `source`
  - AC-080-3/N2: 上游规格包修改 `FR-001` 而保持 `FR-002` 不变后再次执行 sync spec，依赖 `FR-001` 的下游 `MOD-01` 批准自动失效，依赖 `FR-002` 的 `MOD-02` 批准保持有效
  - AC-080-3/E1: 规格包缺少 spec-manifest.json 或其中任一文件被篡改导致哈希不匹配时，sync spec 拒绝同步并返回非 0 退出码，本地文件与锁文件不变
  - AC-080-3/B1: 传入 `--dry-run` 时输出同步计划与受影响下游清单且不修改任何本地文件

### FR-081 多仓库契约导出与跨仓工作区协调
- Status: Active
- Release: 19
- Priority: P2

> 场景：作为维护多个独立代码仓库（如后端服务仓、Web 仓与客户端仓）的团队，希望在不把所有仓库合为单仓且保持本地门禁 100% 离线毫秒级响应的前提下，由提供方导出不可变离线契约包、消费方将其锁入本地锁文件并在升级时自动检出破坏性签名差异，并按需通过顶层工作区清单（harness.work.json）执行跨仓需求覆盖追溯与跨仓契约兼容性审计。关键步骤：提供方运行 export --contracts → 消费方配置 `upstreamContracts` 并运行 sync contracts 离线锁定 → 跨仓工作区运行 workspace trace 与 workspace check。

- AC-081-1: 提供只读契约包导出命令 harness export --contracts [--out <文件>]（默认写出 harness-contracts.json）：提取仓库名称、当前 Git HEAD（无 Git 时标 `none`）、全部 Active 接口（`IF-n` 编号、所属模块、规范化签名快照、Owner）与 Active 领域事件（`EVT-n` 编号、Publisher、Subscribers、Payload 签名快照），按编号确定性排序写出轻量 JSON 契约包，相同输入重复执行逐字节一致。
  - AC-081-1/N1: 在含 Active `IF-n` 与 `EVT-n` 的仓库执行 export --contracts --out <文件>，写出含全部 Active 接口与事件签名的确定性 JSON 契约包，两次运行逐字节一致
  - AC-081-1/B1: 无 Git 仓库或不含 `EVT-n` 的仓库执行 export --contracts，正常写出有效契约包（`events` 为空数组、`commit` 为 `none`），退出码为 0
  - AC-081-1/E1: 输出路径不可写或传入未知参数时返回明确错误与非 0 退出码
- AC-081-2: 消费方上游契约锁定与离线跨仓校验：扩展 `harness.json` 支持可选字段 `upstreamContracts`（数组，含 `alias` 与离线契约包路径 `path`）；新增 harness sync contracts 校验全部声明的契约包并把每个上游别名的接口/事件签名快照锁入本地 `harness.lock` 的 `contracts` 段，若相对本地已锁版本存在接口/事件被删除或签名变化，输出明确 `Breaking` 变更清单；消费方日常 `harness check` 新增离线契约引用校验规则，对文档或流程步骤中出现的命名空间引用 `<alias>:IF-n`、`<alias>:EVT-n` 100% 离线查本地锁文件校验存在性，绝不访问网络或上游目录。
  - AC-081-2/N1: 消费方配置 `upstreamContracts` 并执行 sync contracts 锁入本地 `harness.lock` 后，即使删除上游契约包源文件，离线运行 `harness check` 对合法 `<alias>:IF-n` 引用仍通过
  - AC-081-2/E1: 上游契约包修改或删除某接口签名后再次执行 sync contracts，输出明确 `Breaking` 差异项；本地文档引用上游不存在的 `<alias>:IF-999` 时，离线 `harness check` 报告违规
  - AC-081-2/B1: 未配置 `upstreamContracts` 的既有项目行为完全不变，0 额外告警与 0 违规
- AC-081-3: 可选跨仓工作区清单 harness.work.json 与联邦只读审计命令：支持在顶层工作区声明 harness.work.json（含 `repos` 列表，每项含 `name`、`path` 与可选 `role`），并提供两个只读命令——harness workspace trace [--format md|json]（汇总全部成员仓的需求到 `<repo>:<MOD-n>` 跨仓覆盖矩阵，Markdown 与 JSON 实体数一致）与 harness workspace check [--json]（校验各消费方成员仓已锁定的 `<alias>:IF-n`/`<alias>:EVT-n` 与对应提供方成员仓当前 Active 签名快照的一致性，存在缺失或签名漂移时输出具体仓库与接口并退出码 1，全部兼容退出码 0）。
  - AC-081-3/N1: harness.work.json 声明提供方仓与消费方仓且契约签名一致时，workspace trace 输出跨仓覆盖矩阵（Markdown 与 `--format json` 数量一致），workspace check 退出码为 0
  - AC-081-3/E1: 提供方仓修改某接口签名而消费方仓仍锁定旧签名，或清单指向不存在的成员仓路径时，workspace check 报告具体跨仓漂移或路径错误并返回退出码 1
  - AC-081-3/B1: 目录不存在 harness.work.json 时，workspace 子命令返回明确提示与非 0 退出码且不崩溃

### FR-082 全量拓扑引导批准与全局预检
- Status: Active
- Release: 20
- Priority: P0

> 场景：作为人工评审者与项目开发者，希望无需手动猜测上游批准起点、也不会批准到一半才因规则或顺序报错被打断，直接运行无参 `harness approve` 或 `harness preflight` 即可自动识别全部待批准与失效单位、在交互前一次性检出全部阻断违规，并按拓扑顺序分批确认落盘。关键步骤：全量扫描待批准与失效单位 → 全局拓扑排序并按层级与文件分批 → 临时快照全局预检去假阳性 → 按序逐批确认与跳过传播。

- AC-082-1: 全量待批队列规划与全局拓扑分批：在无目标参数执行 `harness preflight` 或 `harness approve` 时，自动扫描项目全部未批准与批准失效的单位（遵循 `approve.01` 规则，忽略历史 `Done` 任务的级联失效），按全局上游依赖拓扑排序后默认按拓扑层与所属文件聚类为有序批次（严格满足先上游后下游；若存在跨文件依赖交错则自动拆分为前后批次，确保批内及批间无上游缺口）；传入 `--by-unit` 时按拓扑序逐单位拆分；若存在引用环则明确报出成环单位列表并阻断批准。
  - AC-082-1/N1: 项目同时存在未批准或失效的 PRD、ADR、架构模块与任务单位时，无参 `harness preflight` 输出按 PRD → ADR → 架构 → 任务拓扑顺序排列的有序批次清单，每批附带 8 位批次校验码、单位列表与变更类型计数
  - AC-082-1/N2: 传入 `--by-unit` 执行无参 `harness preflight --by-unit`，按拓扑序将每个待批单位独立拆分为单单位批次
  - AC-082-1/B1: 项目中全部单位均已有效批准（或仅含历史 `Done` 任务因上游演进而产生的级联失效）时，无参 `harness preflight` 与 `harness approve` 输出无待批准内容并返回退出码 0，锁文件不改变
  - AC-082-1/E1: 待批单位间存在循环上游引用时，退出码为 1 并输出成环单位编号与修复建议，拒绝生成可执行批准批次
- AC-082-2: 交互前全局试算预检（去顺序假阳性）：无参 `harness preflight`（支持 `--json`、`--by-unit`）以及无参 `harness approve` 启动交互前，均先将全部待批队列写入临时锁快照试算全部批准前规则（文档规则、`AC-065-3` 未来版本用例完整性、`AC-046-7` 批准前自定义规则与复用提示），消除因上游排在同队列前置批次而产生的假性 `approve.01` 顺序报错，一次性列出所有真正会阻断批准的违规项及修复建议；若全局预检存在任意阻断违规，无参 `harness approve` 在任何人工确认前直接退出码 1 且不修改 `harness.lock`；显式传入单个 `<产物或单位>` 与 `--cascade` 的原有 `harness preflight` / `harness approve` 行为保持完全兼容。
  - AC-082-2/N1: 下游架构与任务均依赖尚未批准的上游 PRD 且所有文档内容合规时，无参 `harness preflight` 0 违规通过，不因下游引用前置未批 PRD 产生 `approve.01` 假阳性
  - AC-082-2/E1: 队列末尾的任务或中游架构存在真实内容违规（如 `prd.07` 用例不全或批准前自定义规则失败）时，无参 `harness approve` 在展示第一批确认前直接一次性报告全部违规并退出码 1，`harness.lock` 不变
  - AC-082-2/B1: 无参 `harness preflight --json` 输出合法 JSON，包含完整拓扑批次数组、每批 8 位校验码、全局违规列表与只读免责声明，永不写入 `harness.lock`
- AC-082-3: 终端按序逐批确认、逐批落盘与跳过级联传播：无参 `harness approve`（配合 `--no-view` 或在无法打开浏览器时回退终端交互）按拓扑批次依次展示差异、复用提示与 8 位批次校验码，支持输入 `y`（批准当前批并立即写入 `harness.lock` 与正文快照）、`s`（跳过当前批）或 `q`（退出剩余批次，已批准批次保持生效）；当用户跳过某上游批次时，后续直接或传递依赖该批次的下游批次自动标记为跳过并说明被跳过的上游编号，不产生顺序违规；写入每批前均遵守 `AC-056-1` 检测活跃代理命令，代理通过 `gate.command` 仍不得执行不带 `--dry-run` 的无参 `harness approve`。
  - AC-082-3/N1: 在交互终端执行无参 `harness approve --no-view` 并对全部拓扑批次依次输入 `y`，每批确认后立即落盘 `harness.lock`，全部完成后各单位批准状态均为 `approved`
  - AC-082-3/N2: 在第 1 批（上游需求）输入 `s` 跳过、对不依赖它的独立批次输入 `y` 批准时，依赖第 1 批的下游架构与任务批次自动跳过并给出上游原因，独立批次正常落盘，退出码为 0
  - AC-082-3/B1: 在多批队列中批准第 1 批后于第 2 批输入 `q` 退出，第 1 批批准记录已持久化至 `harness.lock`，第 2 批及后续保持未批准状态
  - AC-082-3/E1: 在非交互终端或代理 `gate.command` 下执行无参 `harness approve`（不带 `--dry-run`），一律拒绝且 `harness.lock` 不变

### FR-083 评审页默认打开、回环 PIN 顺序确认与批准完成自动唤醒
- Status: Active
- Release: 20
- Priority: P0

> 场景：作为人工评审者，希望运行 `harness preview` 在交互终端自动打开浏览器，并在执行 `harness approve` 时直接在图文评审页内经终端 4 位一次性 PIN 解锁后按拓扑顺序逐批点选批准或跳过，全部批准完成后由只读等待命令自动唤醒后台等待中的编程代理继续下一阶段工作，无需人工回到对话中再次说明。关键步骤：交互终端启动 `harness approve` 生成内存随机令牌与 4 位 PIN 并自动打开本机回环页 → 页面输入 PIN 解锁并按序逐批提交（校验批次校验码） → 全部批完写完成事件并触发可选完成钩子 → 只读 harness wait-approve 捕获完成信号退出并向代理输出最新状态与下一步指引。

- AC-083-1: `harness preview` 交互终端默认打开与 `--no-open` 开关：在交互终端（TTY 且非 `CI=true` 无头环境）执行 `harness preview` 时默认尝试用系统浏览器打开生成的 HTML 评审页，新增 `--no-open` 参数可显式关闭打开（原有 `--open` 参数继续兼容并强制尝试打开）；在非 TTY 或 `CI=true` 环境下默认不打开浏览器仅写出 HTML 并输出路径；浏览器打开失败时标准错误给出手动打开路径且退出码仍为 0。
  - AC-083-1/N1: 在交互终端执行 `harness preview`（不传 `--open`）时，写出评审 HTML 并自动触发浏览器打开动作，退出码为 0
  - AC-083-1/N2: 在交互终端执行 `harness preview --no-open` 时，写出评审 HTML 并打印路径但不触发浏览器打开，退出码为 0
  - AC-083-1/B1: 在非交互终端或 `CI=true` 环境下执行 `harness preview`（未传 `--open`）时，不触发浏览器打开，既有自动化脚本与测试行为不受影响
  - AC-083-1/E1: 传入未知参数或不存在的目标时退出码非 0 且不生成文件、不打开浏览器
- AC-083-2: 受 4 位终端 PIN 保护的本机回环审批会话：在交互终端执行无参 `harness approve`（默认启用回环审批页，可用 `--no-view` 关闭；若浏览器无法打开则自动回退终端按序确认）通过全量预检后，仅监听本机回环地址 `127.0.0.1:<随机空闲端口>`（零外发网络请求），在内存中生成 256 位随机访问令牌与 4 位数字一次性 PIN 码（PIN 仅输出到人工终端，不写入磁盘与 HTML 文件），通过 URL fragment（`#token=<令牌>`）打开系统浏览器进入回环审批页；页面展示全局拓扑批次队列、差异与图文视图，用户输入正确 4 位 PIN 解锁后仅开放当前队列首位批次的「批准」与「跳过」操作；每次提交须携带有效令牌、已解锁会话状态及当前 8 位批次校验码，服务端落盘前现场重算快照与校验码，校验通过即刻写入 `harness.lock` 并解锁下一批，跳过某上游批时自动标记下游依赖批为跳过；连续输错 PIN 达 5 次立即锁定并终止会话（退出码 1），会话空闲超过 15 分钟自动关闭服务并退出（退出码 1），全部批次处理完毕后自动关闭回环服务。
  - AC-083-2/N1: 交互终端启动回环审批会话后，使用 URL 内存令牌与正确 4 位 PIN 解锁，按拓扑序逐批提交带当前批次校验码的批准请求，每批即时落盘 `harness.lock`，全部完成后服务自动关闭且退出码为 0
  - AC-083-2/N2: 跳过上游批次时，网页与服务端同步将依赖它的下游批次标记为跳过，仅允许继续处理无依赖冲突的后续批次
  - AC-083-2/E1: 未携带有效内存令牌、未解锁 PIN、跳序提交非当前首位批次，或提交前磁盘文件被改动导致批次校验码漂移时，服务端均返回 403 或 409 拒绝写入且 `harness.lock` 不变
  - AC-083-2/E2: 连续输错 4 位 PIN 达 5 次时，服务端立即锁定会话并退出码 1，`harness.lock` 不变
  - AC-083-2/B1: 浏览器打开失败或传入 `--no-view` 时，自动不启动或关闭回环服务并回退终端按 AC-082-3 顺序交互完成批准；会话空闲达到超时上限时自动关闭回环监听并返回非 0
- AC-083-3: 批准完成事件、只读等待唤醒命令 harness wait-approve 与可选完成钩子：当 `harness approve` 完成一次批准会话后，向 `.harness/events.jsonl` 追加一条 `approve_complete` 事件记录（含本次批准单位数、跳过数、剩余待批数与时间戳）；新增严格只读命令 harness wait-approve [--timeout <时长>] [--json]（默认超时 `30m`，绝不修改 `harness.lock`、允许代理在后台运行），启动时若项目已无待批准与失效单位则立即返回退出码 0，否则轮询监听批准状态与事件直至全部待批项清零（或收到全部完成的 `approve_complete` 事件）后退出码 0，并在标准输出打印批准完成摘要、当前可开工任务列表与下一步建议 skill；支持在 `harness.json` 中配置可选 `onApproveComplete` 命令钩子（单次默认超时 `30s`，经标准输入传入批准完成摘要 JSON），全部批准完成时由 `harness approve` 触发，钩子失败或超时仅向标准错误输出告警并记录事件日志，绝不回滚已写入的 `harness.lock`；`gate.command` 放行只读命令 harness wait-approve，同时更新 `clarify`、`change`、`architect`、`plan` 四个产物阶段 skill 模板，引导代理在完成无参 `harness preflight` 后后台启动 harness wait-approve 等待人工在浏览器或终端批完自动续跑。
  - AC-083-3/N1: 项目存在待批单位时在后台启动 harness wait-approve，随后人工完成全部批准写入 `harness.lock`，harness wait-approve 自动检测完成并退出码 0，输出最新可开工任务与下一步建议 skill
  - AC-083-3/N2: 在 `harness.json` 配置合法 `onApproveComplete` 命令，全部批准完成后该命令收到包含已批单位与下一步摘要的标准输入 JSON 并执行成功
  - AC-083-3/B1: 项目已无任何待批单位时执行 harness wait-approve（支持 `--json`），立即返回退出码 0 并输出当前状态摘要，不阻塞等待
  - AC-083-3/E1: harness wait-approve 在 `--timeout` 时间内仍有未批单位时，返回非 0 退出码并列出剩余待批摘要
  - AC-083-3/E2: `onApproveComplete` 钩子命令返回非 0 或超时时，`harness.lock` 中的批准记录仍保持已写入状态，标准错误输出告警并在事件日志记录钩子失败

### FR-084 Rust 与 Swift 测试有效性检查器
- Status: Active
- Release: 21
- Priority: P1

为 Rust 与 Swift 补齐测试有效性检查器（IF-041），消除 `test.04`、`test.05` 对两门语言的固有跳过提示，并使基线测试防削弱规则（`test.06`）同时覆盖 Rust 与 Swift。

- AC-084-1: Rust 语言包实现测试检查器（IF-041），同时扫描独立测试文件（`tests/**`、`*_test.rs`、`*_tests.rs`、`tests.rs`、`#![cfg(test)]`）与 `src/**/*.rs` 源文件中内联 `#[cfg(test)]` 块内的测试函数（`#[test]` 或路径以 `::test` 结尾的属性，如 `#[tokio::test]`）；`test.04`、`test.05` 与 `test.06` 对 Rust 生效且不再输出没有测试检查器的告警。断言识别 `assert!`、`assert_eq!`、`assert_ne!`、`debug_assert!`、`debug_assert_eq!`、`debug_assert_ne!`、`assert_matches!` 及带 `#[should_panic]` 属性（含 `expected` 参数）的测试函数；参数全为字面量（如 `assert!(true)`、`assert_eq!(1, 1)`）或比较两侧表达式相同时（如 `assert_eq!(got, got)`）判为恒真断言；`#[ignore]` 与 `#[ignore = "..."]` 判为跳过标记；`use` 路径末段或导入符号含 `mock`（不区分大小写）的仓库内路径记为 mock 目标供 `test.05` 检查（内联 `#[cfg(test)]` 中的测试按单元测试处理）。
  - AC-084-1/N1: Rust 独立测试文件与 `src/*.rs` 内联 `#[cfg(test)]` 块中被追溯测试均包含有效断言（如 `assert_eq!(got, 1)` 或 `#[should_panic]`），`test.04` 通过且不输出跳过告警
  - AC-084-1/E1: Rust 被追溯测试（含内联 `#[cfg(test)]` 块内测试）没有断言或只有恒真断言（如 `assert!(true)`、`assert_eq!(got, got)`），`test.04` 失败并给出测试名与行号
  - AC-084-1/E2: Rust 接口单元测试 `save_IF_002` 导入解析到 `IF-002` 所属模块的 mock 路径（如 `use crate::store::mock`），`test.05` 失败并列出模块编号与路径
  - AC-084-1/E3: 相对基线分支，Rust 被追溯测试的断言数减少、被删除或新增 `#[ignore]` 跳过标记且没有引用对应编号的新 CHG，`test.06` 失败
  - AC-084-1/B1: Rust 集成测试（`tests/` 目录下）导入 mock 路径不触发 `test.05`；未引用用例或接口编号的普通测试没有断言不触发 `test.04`；内联 `#[cfg(test)]` 之外的普通函数与注释、字符串中的伪断言不计入
- AC-084-2: Swift 语言包实现测试检查器（IF-041），识别 XCTest（`func test...`）与 Swift Testing（`@Test` 函数），`test.04`、`test.05` 与 `test.06` 对 Swift 生效且不再输出没有测试检查器的告警。断言识别 `XCTAssert*`、`XCTFail`、`XCTUnwrap` 以及 Swift Testing 的 `#expect(...)`、`#require(...)`、`Issue.record(...)`；参数全为字面量（如 `XCTAssertTrue(true)`、`#expect(1 == 1)`）或比较两侧表达式相同时（如 `XCTAssertEqual(got, got)`、`#expect(got == got)`）判为恒真断言；函数体内调用 `XCTSkip`、`XCTSkipIf`、`XCTSkipUnless` 或带 `@Test(.disabled(...))` 判为跳过标记；测试文件导入目标名以 `Mock` 开头或结尾（不区分大小写）的 `import` / `@testable import` 记为 mock 目标供 `test.05` 检查。
  - AC-084-2/N1: Swift XCTest 与 `@Test` 被追溯测试分别包含有效断言（如 `XCTAssertEqual(got, 1)`、`#expect(got == 1)`、`XCTUnwrap(val)`），`test.04` 通过且不输出跳过告警
  - AC-084-2/E1: Swift 被追溯测试没有断言或只有恒真断言（如 `XCTAssertTrue(true)`、`#expect(got == got)`），`test.04` 失败并给出测试名与行号
  - AC-084-2/E2: Swift 接口单元测试导入解析到 `IF-n` 所属模块的 `Mock*` 目标，`test.05` 失败并列出模块编号与目标名
  - AC-084-2/E3: 相对基线分支，Swift 被追溯测试的断言数减少、被删除或新增 `XCTSkip` / `@Test(.disabled(...))` 且没有引用对应编号的新 CHG，`test.06` 失败
  - AC-084-2/B1: `Tests/*IntegrationTests` 集成测试导入 `Mock*` 目标不触发 `test.05`；注释与字符串（含多行与原始字符串）中的伪断言与伪跳过不计入

### FR-085 TypeScript/JavaScript 单元测试覆盖率采集
- Status: Active
- Release: 21
- Priority: P1

为 TypeScript/JavaScript 补齐覆盖率采集器（IF-040），使 `harness check unit`（含 `--lang typescript`）、`unit.02` 与 `unit.03` 对 TypeScript/JavaScript 项目生效，消除不支持覆盖率采集的固有提示。

- AC-085-1: TypeScript 语言包实现覆盖率采集器（IF-040），在语言工作目录（`tools.typescript.cwd`，默认项目根）下自动读取 package.json（及项目 node_modules 目录下的可执行文件）探测测试运行器：优先 Vitest，其次 Jest；按接口运行时传入名称过滤正则，全量运行时执行全部测试，从输出至临时目录的标准覆盖率报告（Istanbul coverage-final.json 或 LCOV）提取源码文件的已执行行与语句行（路径换算为相对语言工作目录，忽略工作目录外与 `node_modules` 文件），从同一次运行输出至临时目录的 JUnit XML 读取测试名与通过状态，绝不覆盖项目 `.harness/reports/` 下的正式测试报告；`unit.02` 与 `unit.03` 对 TypeScript/JavaScript 生效且不再输出不支持覆盖率采集的告警。未探测到受支持的测试运行器，或运行器/覆盖率插件（如 `@vitest/coverage-v8`、`@vitest/coverage-istanbul`）缺失、工具执行失败时，`harness check unit` 返回非 0 并给出安装提示与错误输出末尾。
  - AC-085-1/N1: 配置了 Vitest 的 TypeScript 项目中，接口单元测试调用了 `harness:IF-002` 锚点函数，`harness check unit` 记录入口行已执行与模块行覆盖率，`unit.02` 与 `unit.03` 通过且不输出跳过告警
  - AC-085-1/N2: 配置了 Jest 的 TypeScript/JavaScript 项目，`harness check unit` 自动探测 Jest 并采集覆盖率与 JUnit 结果，`unit.02` 与 `unit.03` 通过
  - AC-085-1/E1: TypeScript 接口单元测试 `IF_002` 未调用 `IF-002` 锚点函数入口行，`unit.02` 失败并说明该测试没有调用 `IF-002`
  - AC-085-1/E2: `package.json` 未配置 Vitest/Jest 或缺少对应覆盖率插件（如 `@vitest/coverage-v8`），`harness check unit` 退出码非 0 并给出安装命令与错误输出末尾
  - AC-085-1/B1: TypeScript 与 Go（或 Rust）混合项目运行 `harness check unit` 时，两种语言的覆盖率各自计入所属模块，且采集前后 `.harness/reports/*.xml` 正式测试报告内容不变
  - AC-085-1/B2: `tools.typescript.cwd` 指向子目录（如 `apps/web`）时，在子目录中探测 `package.json` 并运行覆盖率采集，输出报告中的文件路径以 `apps/web/` 为前缀

### FR-086 C# 测试有效性检查器
- Status: Active
- Release: 22
- Priority: P1

为 C# 补齐测试有效性检查器（IF-041），同时完整识别 xUnit、MSTest 与 NUnit 三套测试框架，消除 `test.04`、`test.05` 对 C# 的固有跳过提示，并使基线测试防削弱规则（`test.06`）覆盖 C#。

- AC-086-1: C# 语言包实现测试检查器（IF-041），同时在测试函数识别上覆盖 xUnit（`[Fact]`、`[Theory]`）、MSTest（`[TestMethod]`、`[DataTestMethod]`）与 NUnit（`[Test]`、`[TestCase]`、`[TestCaseSource]`）三套测试框架，支持块体与表达式体测试方法并忽略非 `.cs` 文件；`test.04`、`test.05` 与 `test.06` 对 C# 生效且不再输出没有测试检查器的告警。断言识别 `Assert.*`、`StringAssert.*`、`CollectionAssert.*`、`Should.*`、`.Should()`（FluentAssertions / Shouldly）以及 MSTest `[ExpectedException]` 属性；参数全为字面量（如 `Assert.True(true)`、`Assert.Equal(1, 1)`）或比较两侧表达式相同时（如 `Assert.Equal(got, got)`）判为恒真断言；`[Fact(Skip = ...)]`、`[Theory(Skip = ...)]`、`[Ignore]`、`[Explicit]` 及函数体内调用 `Assert.Skip`、`Assert.Ignore`、`Assert.Inconclusive` 判为跳过标记；`new Mock<T>(...)`（Moq）、`Substitute.For<T>(...)`（NSubstitute）、`A.Fake<T>(...)`（FakeItEasy）及含 `Mock` 或 `Mocks` 命名空间段的 `using` 导入映射为仓库内可解析的命名空间或项目引用路径供 `test.05` 检查。
  - AC-086-1/N1: xUnit、MSTest 与 NUnit 的被追溯测试分别包含有效断言（如 `Assert.Equal(1, got)`、`got.Should().Be(1)` 或 `[ExpectedException]`），`test.04` 通过且不输出跳过告警
  - AC-086-1/E1: C# 被追溯测试没有断言或只有恒真断言（如 `Assert.True(true)`、`Assert.Equal(got, got)`），`test.04` 失败并给出测试名与行号
  - AC-086-1/E2: C# 接口单元测试 `Save_IF_002` 通过 Moq、NSubstitute、FakeItEasy 或 `using` Mock 命名空间 mock 了归属于 `IF-002` 所属模块的类型，`test.05` 失败并列出模块编号与路径
  - AC-086-1/E3: 相对基线分支，C# 被追溯测试的断言数减少、被删除或新增 `Skip`/`[Ignore]` 跳过标记且没有引用对应编号的新 CHG，`test.06` 失败
  - AC-086-1/B1: 目录或名称以 `IntegrationTests` 结尾的 C# 集成测试使用 mock 不触发 `test.05`；注释及各类字符串字面量（普通、逐字、插值与原始字符串）中的伪断言与伪跳过不计入，非 `.cs` 文件返回空列表

### FR-087 Python、Java/Kotlin 与 C/C++ 单元测试覆盖率采集
- Status: Active
- Release: 22
- Priority: P1

为 Python、Java/Kotlin 与 C/C++ 补齐覆盖率采集器（IF-040），使全部 8 门编程语言均支持 `harness check unit`、`unit.02` 与 `unit.03`，消除编程语言维度不支持覆盖率采集的固有提示。

- AC-087-1: Python 语言包实现覆盖率采集器（IF-040），在语言工作目录（`tools.python.cwd`，默认项目根）下按顺序自动探测 pytest 运行入口：优先项目虚拟环境（.venv、venv），其次锁文件对应的环境管理器（uv 或 poetry），最后回退系统 PATH（pytest 或 python -m pytest）；调用 pytest 配合 pytest-cov 执行测试，将 Cobertura XML 覆盖率报告、JUnit XML 测试报告与覆盖率数据文件全部输出至独立临时目录（通过 `COVERAGE_FILE` 环境变量隔离，绝不污染项目工作区与 `.harness/reports/` 正式测试报告）；按接口运行时传入 `-k` 过滤词并在解析 JUnit XML 时按传入正则二次精确过滤测试名，全量运行时执行全部测试；从 Cobertura XML 提取相对语言工作目录的已执行行与语句行（忽略工作目录外与虚拟环境目录文件）；`unit.02` 与 `unit.03` 对 Python 生效且不再输出不支持覆盖率采集的告警。未安装 pytest、缺少 pytest-cov 插件或执行失败且未产出有效报告时，`harness check unit` 返回非 0 并给出安装命令与错误输出末尾。
  - AC-087-1/N1: 配置了 pytest 与 pytest-cov 的 Python 项目中，接口单元测试调用了 `harness:IF-002` 锚点函数，`harness check unit` 记录入口行已执行与模块行覆盖率，`unit.02` 与 `unit.03` 通过且不输出跳过告警
  - AC-087-1/E1: Python 接口单元测试 `test_IF_002` 未调用 `IF-002` 锚点函数入口行，`unit.02` 失败并说明该测试没有调用 `IF-002`
  - AC-087-1/E2: 未安装 pytest 或缺少 pytest-cov 插件时，`harness check unit` 退出码非 0 并给出安装命令与错误输出末尾
  - AC-087-1/B1: `tools.python.cwd` 指向子目录或项目使用本地虚拟环境时，在对应目录与虚拟环境中运行采集，输出报告的文件路径以子目录为前缀，且采集前后工作区覆盖率数据文件与 `.harness/reports/` 正式测试报告内容不变
- AC-087-2: Java/Kotlin 语言包实现覆盖率采集器（IF-040），在语言工作目录（`tools.java.cwd`，默认项目根）下自动探测构建工具：存在 pom.xml 时使用 Maven（优先项目包装脚本 mvnw，其次系统 mvn），存在 build.gradle 或 build.gradle.kts 时使用 Gradle（优先项目包装脚本 gradlew，其次系统 gradle）；按接口运行时传入对应测试过滤参数并在解析 JUnit XML 时按传入正则二次精确过滤测试名，全量运行时执行全部测试；运行测试并生成 JaCoCo XML 覆盖率报告，绝不覆写 `.harness/reports/` 正式测试报告，从 JaCoCo XML 解析单模块与多模块子工程的源码相对路径（匹配标准源码目录如 src/main/java、src/main/kotlin）及已执行行与语句行，从同次运行产出的 Surefire 或 Gradle JUnit XML 读取测试名与通过状态；`unit.02` 与 `unit.03` 对 Java/Kotlin 生效且不再输出不支持覆盖率采集的告警。未检测到 Maven/Gradle 构建文件、缺少构建工具可执行文件、未配置 JaCoCo XML 报告输出或构建失败时，`harness check unit` 返回非 0 并给出安装或插件配置提示与错误输出末尾。
  - AC-087-2/N1: Maven 或 Gradle 的 Java/Kotlin 项目中，接口单元测试调用了 `harness:IF-002` 锚点方法，`harness check unit` 解析 JaCoCo XML 与 JUnit XML 记录入口行已执行与模块行覆盖率，`unit.02` 与 `unit.03` 通过且不输出跳过告警
  - AC-087-2/E1: Java 接口单元测试 `save_IF_002` 未调用 `IF-002` 锚点方法入口行，`unit.02` 失败并说明该测试没有调用 `IF-002`
  - AC-087-2/E2: 缺少构建工具可执行文件或未启用 JaCoCo XML 报告插件时，`harness check unit` 退出码非 0 并给出安装或插件配置提示与错误输出末尾
  - AC-087-2/B1: 项目存在 mvnw 或 gradlew 包装脚本时优先于系统命令执行；多模块子工程与 `tools.java.cwd` 子目录路径正确换算为相对项目根路径且 `.harness/reports/` 正式测试报告内容不变
- AC-087-3: C/C++ 语言包实现覆盖率采集器（IF-040），在语言工作目录（`tools.cpp.cwd`，默认项目根）下基于 CMake 与 CTest 采集覆盖率：在独立临时构建目录中附加 `--coverage` 标志执行 cmake 配置与构建（绝不修改项目已有构建目录与 `.harness/reports/` 正式测试报告），调用 ctest 输出 JUnit XML 至临时目录（按接口运行时传 `-R` 正则过滤，全量运行时执行全部测试），随后从临时构建目录采集行覆盖率（优先 gcovr 生成 Cobertura XML，其次回退 lcov 生成 LCOV 报告），将文件路径换算为相对语言工作目录并忽略工作目录外文件，采集完成后清理临时构建目录；`unit.02` 与 `unit.03` 对 C/C++ 生效且不再输出不支持覆盖率采集的告警。缺少 CMakeLists.txt、cmake、ctest、或 gcovr 与 lcov 均缺失，或配置、编译、采集失败时，`harness check unit` 返回非 0 并给出安装提示与错误输出末尾。
  - AC-087-3/N1: CMake 与 CTest 构建的 C/C++ 项目中，接口单元测试调用了 `harness:IF-002` 锚点函数，`harness check unit` 经 gcovr（或回退 lcov）与 CTest JUnit XML 记录入口行已执行与模块行覆盖率，`unit.02` 与 `unit.03` 通过且不输出跳过告警
  - AC-087-3/E1: C/C++ 接口单元测试 `IF_002` 未调用 `IF-002` 锚点函数入口行，`unit.02` 失败并说明该测试没有调用 `IF-002`
  - AC-087-3/E2: 缺少 CMakeLists.txt、cmake、ctest 或 gcovr 与 lcov 均未安装时，`harness check unit` 退出码非 0 并给出安装命令与错误输出末尾
  - AC-087-3/B1: C/C++ 与 Go 混合项目或 `tools.cpp.cwd` 指向子目录时，覆盖率按各自模块正确统计，临时构建目录在采集后清理且项目工作区已有构建目录与 `.harness/reports/` 正式测试报告内容不变

### FR-088 TypeScript/JavaScript 覆盖率采集扩展：Bun 与 node --test
- Status: Active
- Release: 22
- Priority: P1

扩展 TypeScript/JavaScript 覆盖率采集器（IF-040）的测试运行器分派，在既有 Vitest 与 Jest 基础上支持 Bun（`bun test`）与 Node 内置测试运行器（`node --test`）。

- AC-088-1: TypeScript 语言包覆盖率采集器（IF-040）的自动探测优先级扩展为：Vitest、Jest、Bun（`bun test`）、`node --test`。未探测到 Vitest 与 Jest 时，若 package.json 的 `scripts.test` 包含 `bun test` 或语言工作目录存在 Bun 锁文件/配置文件，则探测为 Bun；若 `scripts.test` 包含 `node` 与 `--test`，则探测为 `node --test`。两者均将 LCOV 覆盖率报告与 JUnit XML 测试报告输出至独立临时目录（Bun 按接口传 `-t`，`node --test` 按接口传 `--test-name-pattern`），绝不覆写 `.harness/reports/` 正式测试报告，路径换算为相对语言工作目录并忽略工作目录外与 `node_modules` 文件。当可执行文件缺失、Node 版本不支持内置覆盖率或 JUnit 报告器，或运行失败未生成有效报告时，`harness check unit` 返回非 0 并给出安装或版本升级提示与错误输出末尾。
  - AC-088-1/N1: 使用 `bun test` 的 TypeScript 项目，`harness check unit` 自动探测 Bun 并经 LCOV 与 JUnit XML 记录接口入口行已执行与模块覆盖率，`unit.02` 与 `unit.03` 通过
  - AC-088-1/N2: 使用 `node --test` 的 TypeScript/JavaScript 项目，`harness check unit` 自动探测 Node 内置运行器并经 LCOV 与 JUnit XML 采集覆盖率与测试结果，`unit.02` 与 `unit.03` 通过
  - AC-088-1/E1: 项目配置了 `bun test` 或 `node --test`，但对应可执行文件缺失或未产出有效 LCOV/JUnit 报告时，`harness check unit` 退出码非 0 并给出安装或版本升级提示与错误输出末尾
  - AC-088-1/B1: 项目同时存在 Bun 锁文件与 Vitest 或 Jest 依赖时，仍严格按 Vitest、Jest、Bun、`node --test` 顺序选择运行器，不改变既有 Vitest 与 Jest 行为

### FR-089 项目平滑升级与托管资产四态协调
- Status: Active
- Release: 23
- Priority: P0

> 场景：作为已接入 harness 的项目维护者，希望在更新本机 harness 二进制后通过一条离线命令预览并安全升级项目内的托管资产与状态文件，以便补齐新增 skill、同步 CI 版本固定、清理废弃模板且不丢失本地修改与既有批准。关键步骤：版本方向守卫 → 只读预演计划 → 内存校验与快照备份 → 四态托管协调与串行状态迁移 → 审批不变量核验（异常自动回滚）。

为已接入 harness 的项目提供 `harness upgrade` 命令与独立受保护升级清单（.harness/manifest.json），彻底取代手动删除漂移生成文件再重跑 `harness init` 的升级流程，并在不触动 `harness.json` 配置锁（`cfg.01`）与既有批准单位的前提下完成离线升级与旧二进制版本漂移拦截。

- AC-089-1: 引入入库追踪且受 `gate.protect` 写保护的独立升级清单文件（.harness/manifest.json），记录 `schemaVersion`、`harnessVersion`、`minHarnessVersion`、`mode`、`agents`、`ci`、`lockVersion`、`lastUpgradeCommit` 与全部托管文件的 LF 规范化 SHA-256 哈希；`harness init` 初始化新项目时同步生成初始升级清单；对尚未存在升级清单的存量老项目，首次执行 `harness upgrade` 自动从 `harness.json`、已存在的代理 hook 配置与 CI 配置冷启动推断清单上下文；常规升级不修改 `harness.json`（零 `cfg.01` 误触），不污染 `harness.lock` 审批信任锚。
  - AC-089-1/N1: 新项目运行 `harness init --lang go` 后生成 .harness/manifest.json，其中包含全部已写入托管文件的规范化 SHA-256 与当前版本号，且 `harness check` 退出码 0
  - AC-089-1/N2: 无 .harness/manifest.json 的老项目首次执行 `harness upgrade`，自动推断语言、代理与 CI 类型，升级托管文件并建立首个升级清单，且 `harness.json` 内容不变、`cfg.01` 通过
  - AC-089-1/E1: AI 代理通过文件写入或 Bash 重定向尝试修改或删除 .harness/manifest.json 时，`gate.protect` 拦截并拒绝
  - AC-089-1/B1: 同一托管文件在 CRLF 与 LF 换行符环境下计算的清单哈希一致，不因跨平台换行符差异触发假阳性冲突
- AC-089-2: 提供 `harness upgrade` 的只读预演与四态托管资产协调：支持 `--dry-run`、`--diff` 与 `--json`（严格只读不落盘，无待升级项退出码 0，存在待升级项在 `--dry-run` 下返回明确计划摘要）；对四级所有权中的托管资产（已启用代理的 skill、代理说明、CI 配置与带生成标记的 git hook）依据清单基线哈希、磁盘当前内容与新版内嵌模板计算动作：自动新增缺失的新版 skill（CREATE）、自动更新未改动的托管文件（UPDATE）、收敛已一致文件（SYNC）、自动删除未改动且新版已废弃的托管文件（PRUNE）；对 `docs/PRD.md`、`docs/tasks.md`、语言配置文件与 `design/tokens.json` 等用户所有脚手架永不覆写；对被用户手动改动过的托管文件（双方均改 CONFLICT）绝不静默覆盖，默认中止覆盖并输出差异及旁路参考文件（后缀 .harness-new），不开放 `cfg.02` 豁免，需人工核对后显式传入 `--force-managed` 方可覆盖收敛；支持 `--hooks-only` 仅刷新本机未入库的 git hooks。
  - AC-089-2/N1: 升级二进制后新增 1 个 skill、修改 1 个已有 skill、废弃 1 个旧 skill 且 CI 版本号升级，执行 `harness upgrade` 自动补写新 skill、更新未改动的已有 skill 与 CI 版本固定、删除未改动的旧 skill，并更新升级清单
  - AC-089-2/N2: 执行 `harness upgrade --dry-run --diff --json` 完整输出分类动作计划与统一差异，仓库工作区与升级清单零字节变动
  - AC-089-2/E1: 某已托管 skill 被用户手动改动且新版模板同时变更，不带 `--force-managed` 执行 `harness upgrade` 时不覆盖原文件，生成旁路参考文件并退出码非 0 提示冲突与处理命令；显式传入 `--force-managed` 后备份原文件并覆盖收敛
  - AC-089-2/B1: 老项目已编辑过的 `docs/PRD.md`、`docs/tasks.md`、`harness.json` 及自定义非托管 skill 在执行 `harness upgrade --force-managed` 后均保持逐字节不变；带 `--hooks-only` 时仅刷新带生成标记的 `.git/hooks/pre-commit` 与 `.git/hooks/commit-msg`
- AC-089-3: 提供串行幂等状态迁移管线、事务备份回滚与审批不变量守卫：升级默认要求 Git 工作区无未提交改动（除非显式传入 `--allow-dirty`）；内置幂等迁移器自动将旧版 `harness.lock`（v1/v2）升级为 v3 与 `.harness/approved-texts.json.gz` 并补齐 `.harness/.gitignore` 缺失项（追加 backups/ 等本地运行目录且保留用户行）；落盘前先在内存完成全部渲染与 JSON/YAML 语法预校验，并将全部受影响旧文件备份至本地忽略目录 .harness/backups/<timestamp>/，再经临时文件原子替换写入；支持 `harness upgrade --rollback` 从备份快照恢复；落盘后自动运行审批不变量守卫比对升级前后的待批准与失效单位集合——若产生升级前不存在的新增失效批准单位，或任一落盘/后检步骤失败，立即从快照全量自动回滚并返回非 0。
  - AC-089-3/N1: 含 v2 格式 `harness.lock` 且已有已批准需求的项目执行 `harness upgrade`，锁文件幂等升至 v3 与 `.harness/approved-texts.json.gz`，既有全部已批准单位保持 Approved，零新增失效单位
  - AC-089-3/N2: 升级完成后执行 `harness upgrade --rollback`，受影响托管文件与升级清单完整恢复至升级前快照状态
  - AC-089-3/E1: Git 工作区存在未提交改动且未传 `--allow-dirty` 时，`harness upgrade` 拒绝执行并提示先提交或暂存；落盘中途遇不可写路径或后检发现新增意外失效批准单位时，自动全量回滚全部已写文件并返回非 0
  - AC-089-3/B1: 连续两次对同一版本项目执行 `harness upgrade`，第二次识别全部资产已收敛，零文件写入且退出码 0
- AC-089-4: 实施旧二进制版本漂移 Fail-Closed 拦截与门禁边界：`harness gate`、`harness check`、`harness lock`、`harness approve` 与 `harness upgrade` 读取 .harness/manifest.json 后，若当前运行二进制版本低于清单声明的 `minHarnessVersion`（开发自托管版本按既有规则处理）或不支持清单 `schemaVersion`，立即 Fail-Closed 拒绝执行并给出明确升级二进制命令提示；`gate.command` 将不带 `--dry-run` 的 `harness upgrade` 列为人工终端专属命令拦截 AI 代理直接执行，放行只读的 `harness upgrade --dry-run`；`cfg.02` 与 `harness doctor` 在检测到生成文件版本漂移时统一引导使用 `harness upgrade --dry-run` 与 `harness upgrade` 修复。
  - AC-089-4/N1: `cfg.02` 与 `harness doctor` 检测到 CI 固定版本或托管 skill 与当前二进制不一致时，修复建议包含 `harness upgrade --dry-run` 与 `harness upgrade`
  - AC-089-4/E1: 项目 .harness/manifest.json 声明 `minHarnessVersion` 高于当前 `harness` 二进制版本时，执行 `harness check`、`harness lock`、`harness approve`、`harness upgrade` 与写门禁均返回非 0 或拒绝，并提示先升级本机二进制
  - AC-089-4/E2: AI 代理在 Bash 中执行 `harness upgrade` 或 `harness upgrade --force-managed` 时被 `gate.command` 拒绝，提示须由人在终端执行
  - AC-089-4/B1: AI 代理在 Bash 中执行 `harness upgrade --dry-run` 或 `harness upgrade --dry-run --json` 时门禁放行，可只读查看升级影响面

### FR-090 代理 Hook 配置键控合并与托管冲突三方合并
- Status: Active
- Release: 24
- Priority: P1

> 场景：作为同时使用自定义 Claude Code 权限/MCP 配置与 harness 门禁的团队成员，希望升级 harness hook 配置时不覆盖自身项目级配置，且在托管文件偶发冲突时可自动尝试离线三方合并。关键步骤：解析现有 Hook JSON → 按稳定标识键局部增删改 harness hook 项 → 保留全部用户配置 → 切片语义校验 `cfg.02`。

将已注册编程代理的 hook 配置文件从全文件字节覆写升级为键控结构化共建合并，同时为托管资产冲突提供基于本地 Git 历史基线的离线三方合并能力。

- AC-090-1: `claudecode`（`.claude/settings.json`）、`codex`（.codex/hooks.json）与 `agy`（`.agents/hooks.json`）适配器通过统一接口实现键控 JSON 合并与切片语义校验：升级时按 `harness gate <adapter> ` 稳定所有权标识及升级清单记录的 `ownedHooks`，对各事件列表仅新增、原地更新或移除 harness 拥有的 hook 条目，完整保留用户自定义的顶层字段（如 `permissions`、`env`、`model`、MCP 配置）及其他工具的 hook 条目与原有顺序；`cfg.02` 对代理 hook 配置文件改为切片语义校验——用户追加自定义顶层字段或其他 hook 条目时通过，删改、降级或缺失任一条 harness 门禁 hook 时立即拦截；全部代理 hook 配置文件继续受 `gate.protect` 写保护。
  - AC-090-1/N1: `.claude/settings.json` 包含用户自定义 `permissions`、`env` 与额外自定义 PreToolUse hook，执行 `harness upgrade` 更新 harness hook 命令后，用户配置与自定义 hook 逐项保留且 `cfg.02` 与 `harness doctor` 全部通过
  - AC-090-1/N2: 新版 harness 废弃某条旧事件 hook 并新增一条新事件 hook，执行 `harness upgrade` 精确清理清单登记的旧 harness hook 并插入新 hook，不影响同事件下的用户 hook
  - AC-090-1/E1: 用户删改或弱化 `.claude/settings.json` 或 `.agents/hooks.json` 中任一条 harness 门禁 hook 命令或 matcher 时，`cfg.02` 失败并精确报告缺失或漂移的 hook 事件
  - AC-090-1/B1: `.claude/settings.json` 原本不存在或为空对象 `{}` 时，`harness upgrade` 正常写入完整 harness hooks 且格式按键稳定缩进
- AC-090-2: 托管资产双方修改冲突（CONFLICT）支持离线三方合并：`harness upgrade` 默认 `--conflict=merge`，当升级清单记录了有效 `lastUpgradeCommit` 且当前仓库存在对应 Git 历史对象时，从本地 Git 对象库取回基线原文（无需联网）与磁盘当前版、新版模板执行三方合并——无行级重叠冲突时自动合并并输出合并摘要，存在行级冲突时不静默破坏原文件，按策略写出旁路参考文件（.harness-new）与冲突行提示；当仓库为浅克隆/无基线对象或显式指定 `--conflict=sidecar` 时安全回退至旁路模式。
  - AC-090-2/N1: 某托管文件相对 `lastUpgradeCommit` 在文件尾部新增用户注释、新版模板修改了文件头部，执行 `harness upgrade --conflict=merge` 离线三方合并成功保留双方非重叠修改
  - AC-090-2/E1: 用户与新版模板修改了同一行区域产生行级冲突时，`harness upgrade --conflict=merge` 不写入破坏性标记覆写原文件，生成旁路参考文件并返回非 0 提示人工处理
  - AC-090-2/B1: 浅克隆仓库缺少 `lastUpgradeCommit` 对象或显式传入 `--conflict=sidecar` 时，跳过 Git 对象提取并直接回退旁路参考文件模式，不报内部异常

### FR-091 版本漂移温和提示、规范升级提交与历史迁移回归夹具
- Status: Active
- Release: 25
- Priority: P2

完善团队多成员协作下的升级体验与跨版本演进回归保障：本机新二进制运行旧版本项目时提供非侵入式提示，支持一键生成符合提交规范的独立升级提交，并以历史版本夹具验证跨版本升级回归零退化。

- AC-091-1: 当本机运行二进制版本高于项目 .harness/manifest.json 记录的 `harnessVersion` 且满足兼容约束时，`SessionStart` 门禁上下文与 `harness doctor` 输出单行版本差异与 `harness upgrade --dry-run` 引导提示（不阻断日常只读与兼容操作）；`harness upgrade --commit` 在升级后检全部通过时自动暂存本次升级涉及的入库文件并生成符合 `commit-msg` 规范的独立升级提交，便于团队其他成员拉取后仅运行 `harness upgrade --hooks-only` 同步本机 git hooks。
  - AC-091-1/N1: 本机二进制版本高于项目升级清单记录版本时，`SessionStart` 输出与 `harness doctor` 均包含当前版本、项目版本及 `harness upgrade --dry-run` 提示
  - AC-091-1/N2: 在干净 Git 仓库执行 `harness upgrade --commit`，升级通过后自动创建包含升级清单、托管资产与状态迁移改动的独立提交，且通过 `commit-msg` 与 `pre-commit` 检查
  - AC-091-1/E1: 工作区存在无关未提交改动或升级后检未通过时，`harness upgrade --commit` 拒绝创建提交并保持原有提交历史不变
  - AC-091-1/B1: 本机二进制版本与项目升级清单版本一致时，`SessionStart` 与 `harness doctor` 不输出冗余升级提示；仓库无变更时 `harness upgrade --commit` 不创建空提交
- AC-091-2: 仓库内置覆盖多个历史版本项目布局与锁文件版本（含无清单老项目、v2 锁文件、旧版 CI 版本固定与旧版 skill 集）的升级回归夹具测试集，每次构建测试自动验证从历史夹具仓库执行 `harness upgrade` 后：既有全部已批准单位零新增失效、托管资产与清单完全对齐、`harness check` 与 `harness doctor` 全部通过。
  - AC-091-2/N1: 运行 `go test` 时历史版本升级回归夹具测试集全部通过，验证跨版本升级零审批失效且升级后 `harness check` 退出码 0
  - AC-091-2/E1: 故意破坏某历史夹具的迁移逻辑导致升级后产生意外失效批准单位或 `cfg.02` 违规时，回归夹具测试失败并报告对应历史夹具名称
  - AC-091-2/B1: 历史夹具同时覆盖标准模式与 `--mode product` 产品模式工作区，升级后均不误写另一模式专属资产

### FR-092 按任务依赖统一判定开工与提交资格
- Status: Active
- Release: 26
- Priority: P0

任务获批后，开发者从会话摘要或批准完成通知选取下一项工作。前置任务尚未完成时，各入口须指出阻断原因。沿用单任务执行、批准链、待澄清项、Scope 和阶段提交门禁。

- AC-092-1: 在原有开工条件上，要求任务的 Depends 可解析、无环且所有前置任务均为 Done。SessionStart 与 `harness wait-approve --json` 的 ready 使用同一依赖判定。任务规划时允许引用未完成的前置任务。
  - AC-092-1/N1: 两个前置任务均已完成且其他条件满足，两个入口都将下游 Todo 列为可开工
  - AC-092-1/E1: 前置任务分别为 Todo、InProgress 或 Blocked 时，下游任务即使获批也不进入 ready
  - AC-092-1/E2: 缺失引用、自依赖或多任务成环时，任务检查报出缺失编号或环路径，受影响任务不可开工
  - AC-092-1/B1: 空 Depends 不增加限制，已归档的 Done 前置任务仍可解析且无需重开
- AC-092-2: 进入 InProgress、写入范围内源码、检查 InProgress 或新标 Done、提交任务时均校验前置任务。Git 项目要求前置完成已提交，本地按 HEAD、CI 按被检提交的父版本核对完成状态。阻断时列出目标、前置编号和原因。
  - AC-092-2/N1: 前置完成已单独提交，后续任务的写门禁、任务检查、本地提交和提交范围检查均通过依赖校验
  - AC-092-2/E1: 前置 Blocked 时拒绝下游转为 InProgress，直接修改任务状态后仍拒绝源码写入，任务检查也拒绝直接标 Done
  - AC-092-2/E2: 同一提交才完成前置任务并开始下游开发，本地与 CI 均拒绝，后续补交前置完成记录不能使早先违规提交通过
  - AC-092-2/B1: 仅修改规划文档且使用 Change 尾注时不要求依赖已完成，历史 Done 不因后续归档被判为新开工

### FR-093 集成测试报告与本次验证输入绑定
- Status: Active
- Release: 26
- Priority: P0

开发者修改实现或测试后，即使测试名和用例编号保持不变，也必须重跑受影响的测试才能据此验收。JUnit XML 和 Go JSONL 继续承载测试结果。

- AC-093-1: 在执行测试时记录源码、测试代码和相关配置的内容摘要，关联本次命令、退出状态以及本次产出的报告路径和内容摘要。只有执行成功、输入在执行前后相同且报告完整时才允许该次结果用于验收。禁止把已有报告事后绑定到新输入。
  - AC-093-1/N1: 分别运行产出 JUnit XML 和 Go JSONL 的测试，输入和报告未变时均可按原用例规则验收
  - AC-093-1/E1: 初次测试通过后保留旧报告并把同名测试改为实际失败，test.02 和 task.08 均拒绝旧结果并给出重跑指引
  - AC-093-1/E2: 仅修改被测源码、相关测试配置或报告内容中的任一项，原结果失效，重跑成功且输入匹配后恢复
  - AC-093-1/E3: 执行失败、中断、执行期间输入变化或命令未产生新报告时，本次验收失败，不能用上次成功结果代替
  - AC-093-1/B1: 只更新任务状态或进度记录、未改变验证输入时，无需重跑测试
- AC-093-2: 新旧项目统一严格校验。需要集成测试证据时，本地与 CI 对缺失、损坏、过期或与报告不匹配的记录返回非零，指出报告和重跑方法。同步更新 GitHub Actions、GitLab CI 模板及本地测试指引。保留原有失败、跳过、用例缺失和计划中用例的判定。
  - AC-093-2/N1: 两种 CI 模板和本地指引均在验收前运行测试并生成可校验记录，同一组输入得到一致结论
  - AC-093-2/E1: 存量项目只有裸报告或关联记录损坏时拒绝验收，按提示重跑即可恢复，无需重新批准需求
  - AC-093-2/E2: 多份报告中混入一份过期报告时指出该文件，不能用另一份通过结果掩盖
  - AC-093-2/B1: 无需集成测试的纯需求检查和批准预检不因缺少报告受阻

### FR-094 并发批准保留已确认记录与中断恢复
- Status: Active
- Release: 26
- Priority: P0

多人在同一工作区通过指定目标、级联、终端引导或回环审批会话批准时，每次确认仅作用于所见批次，已成功的其他批次必须保留。

- AC-094-1: 人工确认后、写入前基于最新状态复核批次内容、上游批准链和门禁。互不冲突的确认可依次生效，冲突时拒绝旧确认并提示重新预检。人阅读和等待确认期间不独占写入权。
  - AC-094-1/N1: 两个进程先后读到同一基线，第二个先批准独立任务并返回成功，第一个再确认，重载后两条批准及各自批准人、时间、正文均保留
  - AC-094-1/E1: 确认期间目标内容或上游批准条件变化，旧确认被拒绝，最新已批准批次保持不变
  - AC-094-1/B1: 同一内容已被其他会话批准时，重复确认不改写首条成功记录的批准人和时间，不重复计为新增批准
- AC-094-2: 主锁文件与批准正文快照按批次一致生效。写入失败时保留上一完整版本，异常退出后在继续批准前恢复到完整的旧版或已成功提交的新版，禁止把半写入状态报告为成功。诊断给出批次、失败步骤与恢复结果。
  - AC-094-2/N1: 成功后从新进程读取主锁并查看批准差异，批准元数据与正文对应同一批次
  - AC-094-2/E1: 注入第二份文件写入失败，命令报错，重载后两份文件与之前成功的版本一致，重试可完成批准
  - AC-094-2/B1: 两次写入之间终止进程，重启后恢复一致状态，再次恢复不重复生效，已完成的其他批次不丢失

### FR-095 后台只读等待与人工批准互不阻塞
- Status: Active
- Release: 26
- Priority: P0

代理在批准预检通过后等待人工决定。即使宿主直到等待进程退出才派发命令后事件，人也应能在等待期间完成批准并唤醒代理。

- AC-095-1: 单独调用只读的 `harness wait-approve`（含合法超时和 JSON 参数）时，命令前事件不创建阻塞批准的快照，成功和失败的命令后事件均不执行文件恢复，也不清除其他命令快照。等待本身不得修改批准状态。
  - AC-095-1/N1: 通过真实命令前门禁启动等待，分别从终端和回环审批会话完成批准，等待进程在命令后事件到达前返回成功并列出最新可开工任务
  - AC-095-1/E1: 尚有待批单位时等待超时，返回非零并列出待批编号，失败事件后无等待快照残留，批准记录不变
  - AC-095-1/B1: 另一条普通命令已有快照时，只读等待的开始和结束均保留该快照，原命令结束前仍按 AC-056-1 保护批准
- AC-095-2: 只读例外仅适用于可确认的独立等待调用。重定向、管道、命令串联、命令替换及无法确认只读的形式仍走原命令门禁，禁止代理代批。
  - AC-095-2/N1: 普通命令继续执行命令前快照和命令后比对，越界改动按原规则恢复并保留找回副本
  - AC-095-2/E1: 等待与写入串联、重定向、管道或命令替换均不获得只读例外，混入代理批准操作时拒绝执行
  - AC-095-2/B1: 支持命令前后事件的各代理适配器对等价输入给出相同的只读判定，待批队列为空时等待立即成功

### FR-096 按提交历史判定任务完成与归档资格
- Status: Active
- Release: 27
- Priority: P0

开发者归档或重排任务文件时，FR-092 的前置完成条件继续生效。归档文件的位置不能证明任务已经完成。

- AC-096-1: 本地以 HEAD、提交范围检查以被检提交的第一父版本为基准，分别枚举各版本的活跃任务与归档，按编号比对。只有基准中已为 Done 的任务可迁入归档并作为已完成前置。新完成的目标仍须校验 Depends。
  - AC-096-1/N1: 前置任务已单独提交为 Done，再归档并使用该前置时，任务检查、本地提交和提交范围检查通过
  - AC-096-1/E1: 前置为 Blocked，手改下游 Todo 为 Done、移入归档并提交源码，任务检查、暂存区门禁、Task 尾注检查与 CI 均拒绝并指出目标和前置编号
  - AC-096-1/E2: 新增任务直接写入归档或同次完成并归档，缺少已提交的完成记录时拒绝，后续提交不能改变此前结论
  - AC-096-1/B1: 仅将历史归档从 release-1.md 改名为 release-2.md，内容与编号不变，下游仍可开工且历史任务无需重批
- AC-096-2: 仅在确认处于非 Git 项目后按工作区状态判断。Git 项目无法取得所需版本时，摘要不给出依赖该版本的 ready，状态转换、源码写入、任务及提交检查报告原因和修复指引。
  - AC-096-2/N1: 从仓库子目录执行，能依据仓库 HEAD 识别已完成前置，恢复 Git 后各入口结论一致
  - AC-096-2/E1: HEAD 中前置为 Blocked、本地改为 Done，分别令 Git 命令缺失、版本读取失败或所需父提交不可读，各入口均不放行
  - AC-096-2/B1: 无锁、v1 锁和按单位批准的锁下，task.07 均拒绝依赖未完成的新 Done，历史 Done 不重开
  - AC-096-2/B2: 非 Git 项目沿用工作区依赖校验，仓库尚无首个提交时不得把未提交的前置当作已提交

### FR-097 集成测试输入覆盖与并发运行隔离
- Status: Active
- Release: 27
- Priority: P0

开发者在本地或 CI 重跑某一语言的集成测试时，FR-093 的证据须同时对应被测输入与实际产出报告的那次运行。

- AC-097-1: 按语言识别构建、测试及运行器读取的项目输入，支持显式声明额外输入。执行前后及验收时按同一规则核对路径集合和内容。无法确定必需输入、声明缺失或文件不可读时拒绝使用结果，指出需补充的声明或重跑命令。
  - AC-097-1/N1: 首次通过后输入不变，JUnit 与 Go JSONL 均可验收。仅改无关语言、任务状态、进度或运行时文件不使本语言结果过期
  - AC-097-1/E1: 仅改 Go 嵌入的 CI、技能或语言模板、文本资源或测试夹具，使同名测试重跑失败，test.02、task.08 及全量检查均拒绝旧报告
  - AC-097-1/E2: 分别变更 Go overlay 清单或替代文件、Rust nextest 配置、执行脚本、额外输入匹配集合或文件内容，受影响记录失效
  - AC-097-1/B1: 执行中输入变化或必需文件消失，禁止发布成功记录。修复并重跑后恢复，禁止将裸报告补绑到当前输入
- AC-097-2: 同一工作区同一语言从旧结果失效、输出准备、运行、校验至发布均须隔离。只有本次运行成功且能确认来自本次的新报告可以发布。冲突时隔离执行、等待或明确报忙。
  - AC-097-2/N1: 两个进程分别运行互不重叠的语言，或在不同工作区运行同一语言，各自成功发布且互不清理
  - AC-097-2/E1: 进程甲启动后改动输入，乙申请重跑。甲留下通过的 XML 后以 7 退出，乙未生成报告即以 0 退出，均不得生成可验收的成功结果
  - AC-097-2/B1: 在输出准备、写报告或发布期间终止进程，下一进程可恢复并重跑，残留文件不能充当本轮报告

### FR-098 所有批准状态写入与命令快照协调
- Status: Active
- Release: 27
- Priority: P0

同一工作区内，维护命令、人工批准与代理命令交错执行时，FR-094 的主锁与正文一致性适用于每个可能替换或恢复批准状态的入口。

- AC-098-1: 所有写入方在落盘前基于最新完整版本复核，保留无冲突更新，冲突则拒绝并指出批次、步骤和恢复办法。锁定基线、归档、依赖审计、规格同步、联邦操作、升级及其回滚与各批准入口遵守同一规则。等待人工或网络时不得独占写入权。
  - AC-098-1/N1: 依赖审计读取基线后暂停网络响应，另一进程批准成功，审计继续后依赖记录和批准人、时间、正文均保留
  - AC-098-1/E1: 维护命令或回滚持有旧副本，期间发生冲突写入或未知外部修改，操作失败且不覆盖新内容，保留找回依据
  - AC-098-1/B1: 分别在主锁、正文发布及恢复之间注入失败或退出，由下一合法写入者恢复，重复恢复不损失已完成批次
- AC-098-2: 普通命令的快照登记、恢复与批准发布必须互斥。批准复核通过后至发布结束，禁止新命令取得可回滚这次批准的旧快照。
  - AC-098-2/N1: 在批准最后一次忙碌检查与发布之间启动 pwd，批准先完成时命令只取得新基线，命令结束后主锁与正文仍对应新批准
  - AC-098-2/E1: 普通命令先登记时批准报忙或等待，命令前后事件仍保护受控文件，不能误清其他命令的快照
  - AC-098-2/B1: 命令失败或批准中断后按所属操作恢复并释放占用，再次确认可成功，保留既有越界修改找回机制

### FR-099 只读等待的程序与执行目录核验
- Status: Active
- Release: 27
- Priority: P0

代理使用 FR-095 的等待例外时，命令门禁须能确认宿主实际运行的程序及工作目录。

- AC-099-1: 仅为可核实的受信 Harness 命令及本仓受信源码入口的独立 wait-approve 调用免除快照。仅凭同名文件、参数或命令语法无法确认时走普通门禁。命令前后事件与各适配器判定一致。
  - AC-099-1/N1: 从受信安装入口及本仓受信源码入口独立等待，三种适配器均不登记等待快照，终端与回环人工批准均可在命令后事件前唤醒等待
  - AC-099-1/E1: 其他项目的 go run ./cmd/harness wait-approve 实际运行同名程序并改动受保护文件，触发普通快照、恢复及找回流程
  - AC-099-1/E2: 同名程序遮蔽受信命令、工作目录不明或前后无法确认身份时不授予例外。命令串联、重定向、管道、替换及代理代批沿用原限制
  - AC-099-1/B1: 合法超时和 JSON 参数不影响例外，失败后事件不消费其他命令快照

### FR-100 报告完整性、输出归属与本地工具边界
- Status: Active
- Release: 27
- Priority: P1

开发者配置多语言报告路径或切换语言时，集成命令须保护项目输入和其他语言产物，只有完整的测试结果才能参与验收。

- AC-100-1: JUnit 逐层核对声明的测试、失败、错误和跳过数与实际子树，不重复计数。Go JSONL 按包与测试核对开始和终态，保留 test.03 对失败、跳过和计划中用例的判定。
  - AC-100-1/N1: 多层套件计数一致、未声明可选计数或多包 JSONL 正常结束，均按实际用例结果校验
  - AC-100-1/E1: 根层计数吻合但内层声明三个测试和一个失败、实际只有两个通过，或内层错误数、跳过数不符，拒绝并定位报告与套件
  - AC-100-1/E2: JSONL 截断、包或测试缺少终态、失败后仅追加通过摘要，均不得作为完整成功证据
- AC-100-2: 移动文件前先校验整份报告清单、输出参数和语言归属。文件扩展名不能单独证明输出身份。输入与输出重叠、归属冲突或越界须在改动前拒绝，标明路径与修正方法，执行失败时保留旧文件找回路径。
  - AC-100-2/N1: Go 与 C++ 共存时识别 --gtest_output=xml:.harness/reports/gtest.xml 的实际路径，只将 gtest.xml 归入 C++ 本次结果
  - AC-100-2/E1: Java 使用 mvn -f pom.xml 且报告匹配 *.xml，或命令读取 JSON 配置，不移动输入文件，歧义未消除前不启动测试
  - AC-100-2/B1: 清单末项才发现跨语言冲突，前面各项仍在原位，其他语言可继续验收
- AC-100-3: 语言移除后，重跑能识别并清理已退出语言的受管记录，列出处理结果。来源未知或当前仍需的记录不得静默丢弃。
  - AC-100-3/N1: Go 与 Python 项目移除 Python 后按提示重跑，旧 integration-python.json 不再阻塞 Go 验收，用户文件保持原样
  - AC-100-3/E1: 当前语言的失效记录或归属不明的冲突文件仍阻断验收，明确列出处理路径
- AC-100-4: 本地默认 Rust 集成命令只运行已安装的 cargo nextest run --profile ci，禁止隐式下载或安装工具。CI 工具准备与测试分开，按运行平台选择安装步骤。
  - AC-100-4/N1: 用记录调用的替身在本地验证只执行测试，用户工具目录不变，CI 独立准备匹配平台的工具
  - AC-100-4/E1: 本地缺少 nextest 时非零退出并给出安装和重跑指引，不启动下载器或覆盖用户程序

### FR-101 只读批准视图与完成通知
- Status: Active
- Release: 27
- Priority: P1

多人重复确认或并发查看批准差异时，读者只观察一致状态，完成通知只反映实际发生的批准。

- AC-101-1: 指定目标、级联、引导及回环批准均按实际新增单位数生成摘要与会话事件。仅本次批准使待批队列由非空转为空时触发一次 onApproveComplete。
  - AC-101-1/N1: 一次级联新增多个单位并清空队列，命令输出、approve_complete 事件与钩子输入计数相同，钩子仅执行一次
  - AC-101-1/E1: 两进程重复确认相同内容，后完成者新增数为零，不改写首次批准人、时间或正文，不重复触发钩子
  - AC-101-1/B1: 仅批准部分单位时报告剩余数，不提前通知。钩子失败仍保留批准并按 AC-083-3 记录告警
- AC-101-2: 等待、预检及状态查询遇到未完成事务只能限时重试或明确报忙，不得恢复、写批准文件、删除事务日志或产生批准完成事件。恢复由下次合法写入负责。
  - AC-101-2/N1: 写入进程中断后，读者报告待恢复状态，合法写入者完成恢复并批准后等待方读取一致结果并退出
  - AC-101-2/E1: 存在半写入事务时执行 preflight 与带超时的 wait-approve，未恢复则非零退出，主锁、正文、备份与事务日志字节不变
  - AC-101-2/B1: 历史完成事件不能使当前未完成队列提前返回成功，等待遵守用户给定的超时
- AC-101-3: 差异、预检、预览与人工确认所见的批准元数据及旧正文必须来自同一版本。版本变化则重读或报忙，禁止用于确认混合批次。
  - AC-101-3/N1: 在读取元数据与正文之间完成一次批准，重读后展示同一版本的差异与批次校验码
  - AC-101-3/E1: 旧元数据配上新正文会使待批差异为空时拒绝该视图，不能据此确认，连续写入时限时返回
  - AC-101-3/B1: 无在途事务且 v3 历史正文缺失或损坏时沿用 AC-075-2 的降级提示，普通门禁仍按主锁校验

### FR-102 CI 分片产物与固定版本的执行能力
- Status: Active
- Release: 27
- Priority: P1

生成或升级 GitHub Actions 与 GitLab CI 后，汇总作业应能在干净检出中用固定版本完成与本地相同的验收。

- AC-102-1: 各语言作业只上传本次生成且归本分片的原始报告、运行记录及所需 lint 和单元测试产物，覆盖自定义目录与匹配模式。汇总时验证完整性和归属，禁止用下载顺序解决冲突。
  - AC-102-1/N1: 在独立目录执行两种 CI 的分片命令，按生成配置打包、传输并按两种顺序合并，使用自定义嵌套路径的项目均通过验收
  - AC-102-1/E1: 检出中含其他语言的陈旧报告或受版本控制的旧记录时不得上传，缺少本次结果、记录错配或路径冲突时汇总拒绝
  - AC-102-1/B1: 单语言与多语言生成、升级后的模板均通过 cfg.02，同一输入与报告在本地和 CI 的验收结果一致
- AC-102-2: 生成和升级前校验目标固定版本能执行模板所需命令。含 check integration 的模板要求支持该入口，无法确认支持时拒绝写入，指出版本、缺少的能力和选择兼容版本的方法。继续校验发布包，禁止回退到裸报告或自动改用 latest。
  - AC-102-2/N1: 使用已验证支持集成入口的固定版本生成并实际运行模板命令，升级旧项目后保留原批准与用户修改
  - AC-102-2/E1: 集成模板指定 --ci-version 0.25.2 或其他缺少该入口的目标版本，初始化及升级预检均报告不兼容，不留下部分改动
  - AC-102-2/B1: 不生成集成步骤的产品模式不附加此限制，自举项目仍从当前提交构建，离线预演不下载工具

### FR-103 包装命令的脚本输入与旧证据失效
- Status: Active
- Release: 28
- Priority: P0

开发者通过 shell 或 env 启动项目脚本时，验收结果必须对应实际运行的脚本。补充 FR-097 的输入识别边界，沿用 FR-093 的严格验收。

- AC-103-1: 对能静态确定脚本路径的命令，直接调用、经 env 转发或嵌入 sh、bash 的命令字符串，均按实际工作目录识别项目脚本。执行前、发布前和读取报告时核对相同的输入集合。解析命令不得执行脚本或命令替换。
  - AC-103-1/N1: 在子工程目录中分别用 sh run.sh、sh -c 'sh run.sh'、env sh run.sh 和 env bash -c 'sh "test dir/run.sh"' 运行成功，输入不变时新进程可验收，其他目录的同名脚本不影响结果
  - AC-103-1/E1: 仅将内层脚本从退出 0 改为退出 7，保留同名通过报告，test.02、task.08 和全量检查均拒绝旧结果，指出受影响语言及重跑命令。重跑返回真实失败，修复后重跑才恢复
  - AC-103-1/E2: 脚本在执行期间变化、消失或指向项目外时，不发布成功记录。只读验收不执行命令字符串中的写文件操作
  - AC-103-1/B1: 嵌套包装和多条命令中每个可识别的脚本都参与核对。改变任一输入即失效，重复引用同一路径不产生重复记录
- AC-103-2: 对 env sh "$SCRIPT" 等运行时选择脚本的命令，必须核对实际选择的项目路径与本语言 integrationInputs 声明。不能确定输入或声明未覆盖时阻断发布和验收，指出语言、需补充的声明和重跑方法，不输出环境变量值或命令中的凭据。
  - AC-103-2/N1: 声明覆盖所选脚本时可运行并验收。脚本改为失败后旧结果失效，修复并重跑后本地与 CI 结论一致
  - AC-103-2/E1: 分别省略声明、只声明无关文件、取消变量或选择越界路径，均不能用旧报告通过。显式声明其他语言的输入不能补足本语言缺项
  - AC-103-2/E2: 两个脚本均被同一模式覆盖，只改变变量选择且文件字节不变，原记录失效。若无法安全判定选择，提示改用可确定的调用方式
  - AC-103-2/B1: 不能证明覆盖包装脚本的历史记录即使带有运行编号也须重跑。无关环境变量变化不影响验收，未使用包装命令的项目沿用原有输入规则

### FR-104 Windows 集成测试的子进程与输出隔离
- Status: Active
- Release: 28
- Priority: P1

补充 FR-097 的跨平台运行隔离。在 Windows 上，命令解释器退出时，其后代进程仍可能写入报告，必须防止该输出被下一次运行采信。

- AC-104-1: 从启动测试到发布报告，须确认可能写入本次报告的进程均已结束，或能证明后续写入无法影响已发布结果和其他运行。仅收到父进程退出码不能证明满足条件。
  - AC-104-1/N1: Windows 原生环境中父进程与子进程正常结束，报告完整时可验收。同一语言随后重跑产生不同运行编号
  - AC-104-1/E1: 子进程等待同步信号后再写通过报告，父进程先以 0 或 7 退出。另一进程立即对同一工作区同一语言执行不产出报告的成功命令，迟到输出不得使第二次运行通过，第一次非零退出也不得通过
  - AC-104-1/B1: 孙进程仍能写入时受到同等保护。不同工作区或输出互不重叠的其他语言仍可独立运行
- AC-104-2: 遇到中断或无法确认进程状态时，禁止将旧输出位置直接交给下一次运行。无法隔离时非零退出并提供核查、恢复和重跑指引。不得终止无关进程或静默删除用户文件。
  - AC-104-2/N1: 原进程树已退出或输出已安全隔离后可恢复运行，原报告可追溯，只有恢复后的本轮报告可用于新的验收
  - AC-104-2/E1: 分别中止 Harness 和测试父进程，后代仍持有输出位置。无法证明安全时保留现场，后续运行明确报忙或使用独立位置，不采信残留文件
  - AC-104-2/B1: 重复恢复不误清活动运行。保留现有非 Windows 平台同语言互斥、进程中断和并行语言回归

### FR-105 递归报告模式的本地与 CI 一致性
- Status: Active
- Release: 28
- Priority: P1

开发者使用 testReports 配置嵌套报告目录时，本地发现、隔离、发布、验收和 CI 分片汇总须采用同一套路径规则。补充 FR-100 的归属约束和 FR-102 的传输要求。

- AC-105-1: 独立路径段 ** 匹配零层或多层目录，单星号仅匹配一个路径段内的字符。保留现有项目根目录与语言工作目录约定。对规范化的仓库相对路径去重并排序，逐个核对归属和内容。
  - AC-105-1/N1: 用 out/**/*.jsonl 和 out/**/*.xml 分别发现根下、下一层和至少两层子目录中的 Go 与 JUnit 报告。每份运行记录完整列出本语言报告，重新加载后验收通过
  - AC-105-1/E1: 仅删除、修改或令最深层报告失败，其他报告仍通过时验收必须拒绝并定位到该路径。重跑未生成任何匹配报告时不能复用旧输出
  - AC-105-1/B1: 显式路径、单星号和递归模式重叠时同一文件只计一次。仅配置单星号时不得扩大到更深目录，子工程默认报告路径仍可使用
- AC-105-2: 递归发现不得把批准数据、运行记录、隔离备份或分片暂存目录当作原始报告。处理前核对所有候选，拒绝越界、链接绕行、输入冲突与语言间归属冲突。
  - AC-105-2/N1: 在独立检出中按 GitHub Actions 和 GitLab CI 生成的步骤运行，按两种顺序还原分片。路径集合、文件摘要和验收结论一致，单语言项目也覆盖递归输出
  - AC-105-2/E1: 让深层候选与输入或其他语言输出冲突，或通过链接指向项目外，报告移动和汇总写入前即拒绝。已存在的用户文件及其他语言记录保持原样
  - AC-105-2/B1: 匹配范围包含历史备份、受版本控制的旧报告或分片副本时，不将其作为本次新结果上传。重复运行不得嵌套收集已暂存的文件

### FR-106 分片汇总命令的帮助与使用契约
- Status: Active
- Release: 28
- Priority: P1

维护 CI 的开发者应能从命令帮助和项目指引了解 FR-102 的分片汇总步骤、前提、错误处理及其与最终验收的区别。

- AC-106-1: CLI 帮助明确列出 harness check collect、JSON 输出方式、所需流水线标识、分片目录、干净检出条件及后续验收命令。区分分语言运行与整体汇总，说明汇总不重新执行测试。
  - AC-106-1/N1: 用构建出的 CLI 读取帮助，按示例在干净检出汇总两份有效分片，核对路径与文件字节，再运行全量检查。汇总过程不调用语言工具
  - AC-106-1/E1: 缺少流水线标识、缺片、编号不符或目标已存在时，汇总非零退出，提示原因与恢复步骤，已有文件不被覆盖
  - AC-106-1/B1: 汇总支持 --json，拒绝 --lang。原有 integration、lint、unit 的分语言用法仍可用，产品模式的 CI 不增加集成或汇总步骤
- AC-106-2: 命令帮助、接口说明、报告格式、工作流与项目生成指引对支持的命令、适用模式、输入来源和失败后重跑步骤表述一致。区分 HARNESS_SHARD_ID 的流水线标识和 HARNESS_SHARD_ROOT 的检出范围。
  - AC-106-2/N1: 对照 CLI 实际可运行的检查种类与参数、两种 CI 模板及初始化和升级后的项目指引，确认汇总位于多语言作业完成后、最终验收前，单语言保持单作业
  - AC-106-2/E1: 在隔离样本中删去汇总入口说明或错误标注可按语言汇总，一致性回归须能定位缺项或不支持的参数
  - AC-106-2/B1: 未配置分片的本地项目保留原有测试和验收流程，不要求流水线环境变量。旧证据缺少必要输入时仍提示重跑

### FR-107 脚本实际输入与跨版本验收
- Status: Active
- Release: 29
- Priority: P0

开发者在脚本变更后复用报告时，验收必须能证明生成报告时读取的项目脚本和当前脚本一致。补充 FR-093、FR-097 与 FR-103。无法确认实际输入时，执行前、发布前、只读验收和分片汇总都应拒绝，提示受影响语言、修正声明或明确调用的方法及重跑命令。解析不执行命令，不泄露环境值和凭据。

- AC-107-1: 按解释器和实际工作目录识别标准输入、脚本参数及带值选项。可确定的调用必须正常运行并绑定实际脚本。只改脚本从退出 0 到退出 7，原报告即失效。
  - AC-107-1/N1: 在子工程分别运行 env sh -s < run.sh、env sh -c 'sh < run.sh'、sh -c 'sh < scripts/a.sh' 和 env python3 -s run.py，输入不变可验收，其他目录同名文件不影响结果
  - AC-107-1/N2: 分别验证 sh -o errexit run.sh、env bash -o errexit run.sh、env bash -O extglob run.sh 及嵌套调用，工作目录有无名为 errexit 或 extglob 的普通文件均只绑定实际脚本
  - AC-107-1/E1: 对上述每个入口仅修改实际脚本，保留报告，在新进程运行 test.02、task.08 和全量检查均被拒绝。重跑显示退出码 7，修复后重跑才可通过
  - AC-107-1/B1: 执行中通过同步信号修改或移走重定向脚本，不得发布成功。无法判定输入的重定向和选项组合在运行前阻断，不尝试执行以推断文件名
- AC-107-2: 变量选择须反映到达解释器时的有效值。仅声明外层变量原指向的文件不能覆盖内层改选。无法证明最终选择时不得退回外层值或只核对通配集合。
  - AC-107-2/N1: 外层 SCRIPT 指向 declared.sh，内层明确改选 run.sh，声明覆盖实际选择且能唯一确定时可验收。两脚本均被声明且字节相同，仅改变实际选择也使旧证据失效
  - AC-107-2/E1: 仅声明 declared.sh，执行 bash -c 'printf -v SCRIPT %s run.sh; env sh "$SCRIPT"'，禁止以 declared.sh 证明 run.sh。保留旧报告也不能验收或还原分片
  - AC-107-2/B1: 分支、循环、读入或命令替换使脚本选择不确定时拒绝，未影响选择的环境变化不使证据失效。只读检查不得创建命令中的哨兵文件
- AC-107-3: 用真实旧版生成且有运行编号、完整非空摘要的记录做跨版本回归。对无法证明实际选择的历史证据要求重新执行，不能靠补写摘要恢复。
  - AC-107-3/N1: 记录旧版来源、命令、输入与报告，升级后对未改变取证规则的普通命令保留有效证据。受影响命令用新版重跑，在独立检出汇总并全量通过
  - AC-107-3/E1: 用 Release 26.1、26.2 实际生成的标准输入和 Python -s 旧记录及对应分片验证，新版在首次验收时即拒绝缺少绑定的记录，即使脚本字节尚未变化
  - AC-107-3/B1: 历史样本离线可复验，原始记录与报告字节保持不变。缺少基线来源或仅清空摘要不能计为跨版本验证通过

### FR-108 输入与报告路径的实际访问边界
- Status: Active
- Release: 29
- Priority: P0

补充 FR-100、FR-103 和 FR-105。开发者指定相对路径时，验收所核对的对象必须与工具实际访问的对象相同。路径中途经过链接再返回上级目录时，不得依赖消去目录段后的字符串判定安全。

- AC-108-1: 从实际工作目录逐段核对项目脚本、输入声明和输出位置。直接调用、变量选择、内层命令和重定向均须阻断链接绕行、越界和无法判定的路径。
  - AC-108-1/N1: 普通子目录通过 .. 引用仓内脚本或报告，未经过链接且能证明对象相同，可按实际相对路径核对并去重
  - AC-108-1/E1: 仓内 link 指向 nested/sub，仅声明根目录 run.sh。分别直接调用 env sh link/../run.sh 和通过 SCRIPT 选择同一路径，不能用根文件证明 nested/run.sh，修改后者不得通过旧验收
  - AC-108-1/B1: 工作目录或中间目录指向项目外、链接失效或执行期间被替换时，无法确认原对象即停止执行或拒绝发布。只读检查不跟随链接读取项目外内容
- AC-108-2: 候选文件和声明的输出目标须在执行工具、移动原报告或写入汇总目标前全部核对。任一冲突均保留现有文件和其他语言记录，拒绝部分还原，失败轮次不可验收。
  - AC-108-2/N1: 同一组安全的显式、单层和递归目标可在本地生成，并在两种 CI 的新检出中按正反顺序还原，路径和字节一致
  - AC-108-2/E1: 在隔离样本中令 link 指向仓外子目录，仓内外各保留一份 out/nest/x.xml。直接或经 env sh -c 重定向到 link/../out/nest/x.xml，执行前即拒绝，启动哨兵不存在，原件未移动且两份内容不变
  - AC-108-2/B1: 最后一片才出现绕行路径、目标父目录链接或路径冲突时，两种下载顺序均拒绝。先前各片不得落盘到目标，原文件、备份和分片副本保持原样

### FR-109 分语言执行前保护其他语言的测试输入
- Status: Active
- Release: 29
- Priority: P1

多语言项目只运行一种语言时，其报告也不能占用其他语言自动发现或显式声明的输入。补充 FR-097、FR-100、FR-105 的跨语言归属约束。

- AC-109-1: 全量、分语言执行、分片暂存与汇总均须检查所有启用语言的输入与候选输出冲突，覆盖默认测试夹具、嵌入资源、替代文件、脚本和配置。无法证明无冲突时在改动原件前拒绝，指出涉及的语言与修正方法。
  - AC-109-1/N1: Go 与 Python 有独立输出和项目输入时，单独、交换顺序和并行执行均可通过，不要求额外执行其他语言工具
  - AC-109-1/E1: Go 根包已有 testdata/a/in.xml，配置 testdata/**/*.xml，Python 直接或经 env sh -c 写同名 JUnit。单跑 Python 也须在启动前阻断，夹具不移动，原始字节、其他语言记录不变
  - AC-109-1/E2: 对 Go 嵌入资源、overlay 替代文件及其他语言脚本、显式输入分别构造末项冲突，本地、暂存和独立检出汇总结论一致，不发布冲突片
  - AC-109-1/B1: 不同工作目录下同名但实际互不重叠的输入和输出可正常使用。未启用语言不产生额外归属要求

### FR-110 跨执行环境的中断恢复与 Windows 原生证明
- Status: Active
- Release: 29
- Priority: P1

补充 FR-104。同一检出可能由不同主机、Windows 与 WSL 或不同进程命名空间使用。上一轮状态不明时，下一轮不得接管仍可能被写入的位置。

- AC-110-1: 恢复时核实工作区、语言、运行编号、执行环境和旧进程树身份。仅在持有互斥且能证明旧树退出或输出已安全隔离时交接。当前环境查不到同名作业或 PID 不能单独证明其他环境的运行已退出。
  - AC-110-1/N1: 同一环境可证明旧树已退出，复核标记未换代后恢复，保留原报告找回位置，新运行使用新编号，重复恢复不影响活动轮次
  - AC-110-1/E1: 共享检出在 WSL 中断 Harness，旧子进程仍等待写入，从原生 Windows 立即重跑。不能因本机没有同名作业而放行旧输出。跨主机及进程命名空间不一致也须拒绝不安全交接
  - AC-110-1/E2: 注入启动中断、作业关联失败、等待或查询失败、身份缺失和标记换代，禁止错误发布、误清活动标记或终止无关进程。保留现场并给出核查和独立检出重跑方法
  - AC-110-1/B1: 无法核验身份的历史标记保持阻断。无冲突语言及独立工作区仍可并行，非 Windows 的互斥、退出码与中断恢复不退化
- AC-110-2: 原生 Windows 必须用可区分的新旧报告和同步信号实测迟到写入。允许恢复时证明旧写入者已退出或无法影响新输出。仅凭下一轮编号不同或报告内容相同不能判定通过。
  - AC-110-2/N1: 父、子、孙进程正常完成后，用不同内容连续运行两轮，核对各自进程退出、运行编号、报告字节和验收结果
  - AC-110-2/E1: 分别终止 Harness 和测试父进程，并覆盖父进程退出 0、7。在第二轮不产出报告的命令尝试接管期间释放旧叶进程，验证报忙、已退出或隔离的证据，第二轮绝不能借用旧输出
  - AC-110-2/B1: 重复恢复后才允许新写入者产生独有内容。保留原生系统、执行环境、信号顺序、进程状态及报告来源。跳过、模拟、交叉编译和缺少原生环境均不得解除原生验收阻断

### FR-111 普通命令与递归报告的兼容性
- Status: Active
- Release: 29
- Priority: P2

沿用 FR-103、FR-105。严格检查脚本选择和报告归属时，普通环境赋值、合法转义以及与报告无关的文件链接不应阻断项目。

- AC-111-1: 区分空赋值、无关变量展开和实际选择脚本的变量。按解释器处理静态路径中的转义空格，保留原有普通测试命令能力。
  - AC-111-1/N1: GOFLAGS= go test -count=1 -json ./... 重定向到默认报告，以及 env FOO="$CI" true 后运行测试均可成功，CI 变量为空或非空均不误拒
  - AC-111-1/E1: 同一赋值实际使脚本选择为空、未声明或不可判定时仍须阻断，错误不回显变量内容
  - AC-111-1/B1: sh -c 'sh run\ test.sh' 和带引号的同一路径均绑定含空格的实际文件，修改文件后两种旧结果均失效。普通 export、exec 和 command 的既有场景保持通过
- AC-111-2: 区分无关普通文件链接与可能引入报告的链接。统一本地、分片暂存与还原的路径适用条件，在不支持目标名称的平台上提前说明原因。
  - AC-111-2/N1: 模式 **/*.xml 下存在 NOTICE 指向仓内普通文件 README.md，正常生成和汇总 out/x.xml，不把 NOTICE 当作候选或潜在目录
  - AC-111-2/E1: 命中模式的链接文件、可引入候选的目录链接和无法确认安全的候选仍须在移动前拒绝
  - AC-111-2/B1: 对 out/x:1.xml 比对 POSIX 本地和同平台分片传输，支持该普通文件名时应可一致使用。目标平台不支持或存在特殊路径语义时，在写入前明确拒绝并提示可移植名称

### FR-112 分片指引的语义与真实跨版本升级
- Status: Active
- Release: 29
- Priority: P2

补充 FR-091、FR-106。项目维护者能从升级结果找到有效的汇总指引，错误的参数说明或测试副作用说明必须被回归检查识别。

- AC-112-1: 以 CLI 实际参数、分片还原和工具调用记录为依据，对照帮助、接口说明、报告格式、流程、受管技能、语言指引和两种 CI。对各入口应说明的行为分别检查，不能仅凭关键词判定一致。
  - AC-112-1/N1: 文本和 JSON 汇总均还原原始字节，不调用语言工具，拒绝按语言汇总。两种 CI 在全部语言作业完成后汇总，再执行 smoke 和全量检查
  - AC-112-1/E1: 每次只在一处将“不支持 --lang”改成“支持 --lang”，或将“不重跑测试”改成“会重跑测试”，其他正确说明保持不变。每份错误样本均须报告具体来源和矛盾行为
  - AC-112-1/B1: 错误参数位于命令前后、示例与正文互相矛盾、汇总步骤缺失或移位都能定位。等义改写、单语言单作业和产品模式无汇总不误报
- AC-112-2: 用真实旧版初始化项目后以新版预演和升级，更新受管技能，保留项目维护的语言文档。旧指引未覆盖当前汇总契约时，明确提示差异、保留路径和新版指引位置。
  - AC-112-2/N1: 覆盖 Release 26.1 到新版的实际升级，核对 GitHub、GitLab 标准项目的单语言与多语言模式，以及两类代理的受管技能，执行 cfg.02 并依升级后指引验证汇总
  - AC-112-2/E1: 旧语言文档缺少变量、目录或恢复步骤且含用户修改，预演只读并提示，升级保留原字节和既有批准。只有新版 CLI 自行初始化再升级不能算通过
  - AC-112-2/B1: 重复升级保持幂等，产品模式不新增测试或汇总要求。历史样本可离线复验，保留用户定制及原有升级回退能力

### FR-113 门禁拒绝原因的可复核记录
- Status: Active
- Release: 29
- Priority: P2

补充 FR-028 与 FR-076。维护者复核拦截时，能区分规则自身失败、其他检查导致的联动拒绝、范围不符、批准失效和证据不足，不依赖事后任务状态猜测当时原因。

- AC-113-1: 对 gate.write、lint.01、task.08 的拒绝事件保留可区分的原因类别和关联对象。写入拒绝还须能复核当时任务、目标与范围的匹配结果和批准状态摘要。未取得的信息明确标为未知，不采集原始命令、文件内容、环境值、凭据或批准正文。
  - AC-113-1/N1: 分别触发无进行中任务、路径越界、批准链失效和有效范围内写入。事后更改任务范围或批准状态，不影响对原拦截的复核，正常放行不计为拦截
  - AC-113-1/E1: 区分 lint 报告缺失、过期及实际违规，区分 task.08 直接失败与联动失败。一个事件涉及多条规则和多个文件时不得把所有原因归给每个文件，敏感哨兵值不进入日志
  - AC-113-1/B1: 旧事件和缺少现场信息的记录仍可读取，无法确认的原因单列。保持既有统计口径、轮转和写入失败处理，记录失败不改变门禁判定

### FR-114 脚本选择确定性、解释器兼容与跨版本证据隔离
- Status: Active
- Release: 30
- Priority: P0

补充 FR-093、FR-103、FR-107 与 FR-111。对受脚本选择、重绑与解释器选项影响的测试命令统一隔离跨版本证据摘要域，封闭环境变量展开、只读变量失败与文件描述符重定向导致的脚本改选盲区，并兼容主流解释器长选项与附着警告选项。

- AC-114-1: 受脚本选择与重绑规则影响的命令统一使用 scripts-v2 摘要域，与旧版 scripts-v1 严格区分。旧版错误绑定的历史记录与分片在首次本地验收及独立检出汇总时均被拒绝，未改变取证规则的普通测试命令继续沿用既有有效证据。
  - AC-114-1/N1: 普通测试命令的有效历史记录在升级后可直接验收，重跑受影响脚本命令后生成 scripts-v2 绑定并在独立检出完成分片汇总与全量验收
  - AC-114-1/E1: 对旧版实际生成的 scripts-v1 重绑历史记录与分片样本，即使脚本字节未变，首次本地 test.02、task.08、全量检查及 check collect 均拒绝并提示按语言重跑
  - AC-114-1/B1: 历史样本保持原始字节离线复验，清空或手工改写摘要均不能绕过跨版本 scripts-v2 校验
- AC-114-2: 逐条核对未加引号的环境展开、只读变量重赋值失败以及文件描述符重定向对实际执行脚本的影响。无法唯一证明最终脚本选择时提前阻断，可唯一证明选择时仅修改实际脚本即令旧证据失效。
  - AC-114-2/N1: 可唯一确定实际脚本的文件描述符重定向与环境展开调用在声明覆盖时正常运行并绑定真实脚本，仅将实际脚本从退出 0 改为退出 7 即令旧报告失效，重跑可见退出 7，修复后重跑恢复通过
  - AC-114-2/E1: 未加引号的环境展开产生分词或通配歧义、只读变量重赋值失败改变控制流或后续脚本选择、不确定文件描述符重定向导致输入不可判定时，执行前、发布前与只读验收均阻断且不回显环境值
  - AC-114-2/B1: 未影响脚本选择的无关只读变量或普通输出文件描述符操作不误拒，修改任一实际参与执行的脚本均使旧证据失效
- AC-114-3: 解释器选项解析兼容 Bash 无参数长选项与 Python 附着警告选项并绑定真实脚本，同时保留对不确定或动态执行选项组合的阻断。
  - AC-114-3/N1: bash --noprofile --norc 与 python3 -Wignore::DeprecationWarning（含 env 及内层 sh -c 转发）均绑定真实脚本并通过验收，修改脚本后旧证据失效
  - AC-114-3/E1: 解释器长选项或附着选项后接未知带参选项、动态代码执行参数或缺失脚本路径时仍在运行前阻断
  - AC-114-3/B1: 工作目录存在与选项片段同名的普通文件时仍只绑定真实脚本，不将选项文本误判为输入文件

### FR-115 输出重定向、跨语言输入别名与分片整组原子还原
- Status: Active
- Release: 30
- Priority: P0

补充 FR-100、FR-105、FR-108、FR-109 与 FR-111。统一覆盖强制覆盖重定向、缺失目录前缀折叠、跨语言大小写输入别名、新建未来输出冲突与分片父子路径冲突，确保任何冲突在启动工具、移动旧报告或落盘分片前被整组拒绝且现场零副作用。

- AC-115-1: 输出与脚本路径预检覆盖强制覆盖重定向符号及嵌套命令重定向，并按真实目录访问顺序逐段核查。经符号链接加父目录引用绕行，或包含尚不存在的中间目录前缀后再用父目录引用消去的路径，均在工具启动前拒绝。
  - AC-115-1/N1: 已确认存在的仓内普通子目录通过父目录引用指向合法报告路径，或使用强制覆盖重定向写入合法仓内报告目标时，正常生成并通过验收
  - AC-115-1/E1: 直接调用或经 env sh -c 内层使用强制覆盖重定向写入符号链接加父目录引用绕行或越界目标时，启动前即拒绝，启动哨兵不存在，仓内外原件与备份字节不变
  - AC-115-1/B1: 相对路径中含不存在的目录前缀并紧跟父目录引用消去该前缀时按真实访问顺序拒绝，不因字符串折叠后仍在仓内而放行
- AC-115-2: 按文件系统实际大小写等价语义与资源目录范围保护其他启用语言的测试夹具、嵌入资源与声明输入，同时覆盖已存在文件和尚不存在的新建输出目标，并保留大小写敏感卷上独立路径的合法使用。
  - AC-115-2/N1: 多语言项目中各语言输出与他语言夹具、嵌入资源互不重叠（含大小写敏感卷上确认为不同对象的独立路径）时，单跑、交换顺序与并行执行均通过
  - AC-115-2/E1: 他语言输出通过大小写别名命中 Go 已有 testdata 夹具，或声明尚不存在的未来输出目标落入 Go testdata 及 go:embed 资源范围时，在启动工具与移动旧报告前拒绝，原件与他语言记录不变
  - AC-115-2/B1: 本地分语言运行、分片暂存与独立检出 check collect 对大小写别名冲突与新建输出越界给出一致拒绝结论
- AC-115-3: check collect 在创建或写入任何目标文件与运行记录前，完整核对全部目标路径、祖先目录与内部记录之间的等价关系及文件与父目录冲突；任一分片（含末片）冲突时保持目标工作区零写入。
  - AC-115-3/N1: 多语言分片目标路径、祖先目录与内部记录均无冲突时，按正反两种下载顺序汇总均完整写入且字节一致
  - AC-115-3/E1: 一分片的目标文件路径与另一分片目标的父目录路径等价（含大小写或平台路径等价），按正反顺序排在首片或末片均非零退出，先前分片零文件、零记录落盘
  - AC-115-3/B1: 汇总冲突拒绝后，目标检出中的既有文件、备份与分片暂存目录副本字节保持原样

### FR-116 跨进程恢复测试时序有效性与默认验证耗时预算
- Status: Active
- Release: 30
- Priority: P1

补充 FR-097、FR-104 与 FR-110。修正跨进程与 Windows 进程树恢复测试的同步证明与分项故障注入有效性，同时收敛仓库集成测试的重复构建与初始化开销，使默认验证入口在标准超时预算内完成。

- AC-116-1: 跨进程与 Windows 进程树恢复测试须使用独立同步信号证明旧写入已完成或旧进程树已退出后再判定恢复结果，禁止释放旧叶进程后未经同步直接空跑放行；关联失败、等待失败与查询失败须使用独立故障注入并能识别混入的旧结果。
  - AC-116-1/N1: 通过独立完成信号确认旧树退出或输出隔离后执行恢复，两轮写入使用不同内容，运行编号、报告字节与验收结论一一对应
  - AC-116-1/E1: 分别独立注入作业关联失败、等待失败与状态查询失败，各自沿对应分支阻断并保留现场；向恢复轮故意混入旧写入者结果时测试必须失败
  - AC-116-1/B1: 本机可移植进程与信号对照实跑通过，Windows 目标交叉编译通过，同时保留原生 Windows 与 WSL 共享检出实测前置阻断
- AC-116-2: 收敛集成测试中的重复二进制构建与冗余初始化成本，明确仓库测试时间预算，使干净检出在不依赖本机额外 GOFLAGS 超时参数的前提下，按默认本地及 CI 入口稳定跑完并记录耗时。
  - AC-116-2/N1: 在干净检出未设置外部 GOFLAGS 延长超时的默认条件下，本地测试与 check integration 入口在默认 10 分钟预算内通过并记录实际耗时
  - AC-116-2/E1: 测试构建复用辅助在源码编译失败时不得静默回退陈旧二进制，编译错误必须立即令对应测试失败
  - AC-116-2/B1: 单包定向运行、相关包竞态检测与全量默认入口结论一致，CI 模板不依赖隐含的本机超时覆盖参数

### FR-117 拒绝日志目标隐私、分语言诊断归属与大事件容量一致性
- Status: Active
- Release: 30
- Priority: P1

补充 FR-028、FR-076 与 FR-113。防止命令非路径参数被误记为拒绝目标而泄漏敏感文本，补齐多份分语言 lint 报告损坏时的逐份语言路径归属，并统一大规模路径事件在写入、读取与轮转全链路的容量上限。

- AC-117-1: 门禁拒绝事件只记录经静态确认为项目路径或实体编号的 target；对 BSD sed 替换表达式等非路径参数或无法确认归属的命令参数保留目标未知，严禁把替换内容或敏感哨兵写入原始日志与轮转日志。
  - AC-117-1/N1: 命令指向可确认的受保护文件或越界项目路径时记录规范化相对路径，统计与历史回查正常
  - AC-117-1/E1: 执行含敏感哨兵文本的 BSD sed 原地替换等被拒命令时，拒绝明细不得将替换表达式记作 target，当前事件日志与轮转日志均不含敏感哨兵
  - AC-117-1/B1: 无法静态确认写入目标的命令在拒绝明细中保持目标未知，保留审计依据且不改变门禁拦截结论与退出码
- AC-117-2: 多份分语言 lint 报告同时缺失、过期或损坏时，违规输出与拒绝明细须逐份保留各自语言与实际报告路径，不得合并为单一错误目标，并支持分别回查直接失败与 task.08 联动阻断。
  - AC-117-2/N1: 单语言与多语言 lint 报告有效时正常通过，单份报告损坏或过期时准确定位对应语言与实际报告路径
  - AC-117-2/E1: 两门及以上已启用语言的分语言 lint 报告同时损坏或缺失时，逐份输出并记录各语言与报告路径，联动触发 task.08 时分别保留各 lint.01 明细与任务联动明细
  - AC-117-2/B1: 外层事件仍按单次检查事件计数 1 次，既有违规计数、聚合统计口径与退出码不变
- AC-117-3: 事件日志在写入、流式读取与超过 10 MB 轮转全链路使用一致的单事件容量约束，包含 10,000 条路径的大拒绝事件在写入与轮转后均可完整读取与统计。
  - AC-117-3/N1: 写入含 10,000 条路径的单次拒绝事件并触发轮转后，stats 与历史事件读取均完整解析新旧日志且将该次拒绝计为 1 次拦截
  - AC-117-3/E1: 日志包含达 10,000 条路径的大事件与历史无明细旧事件混合记录时，读取与演进统计不因默认行缓冲限制而报错中断
  - AC-117-3/B1: 极端超出容量硬上限或磁盘不可写导致日志落盘失败时，不改变门禁本身的放行或阻断判定

### FR-118 升级指引深层语义核对与设计契约对齐
- Status: Active
- Release: 30
- Priority: P2

补充 FR-030、FR-091、FR-106 与 FR-112。加强升级预演与汇总指引对变量用途交换、步骤倒置及正文矛盾的语义识别，接受等义表述，并同步模块详细设计与调用流程中的私有诊断载体和升级契约描述。

- AC-118-1: 升级预演、正式升级提示与汇总指引语义校验须检出 HARNESS_SHARD_ID 与 HARNESS_SHARD_ROOT 用途互换、分片上传与汇总验收步骤倒置、正文与命令示例相互矛盾，同时对不改变契约行为的等义改写不误报。
  - AC-118-1/N1: 采用等义改写的合规多语言指引、单语言单作业项目与产品模式项目在升级预演、正式升级及一致性测试中均不误报
  - AC-118-1/E1: 在隔离样本中分别注入两变量用途互换、汇总置于分片完成前或全量检查后、正文与示例矛盾，预演、升级结果与语义回归均定位到来源路径与差异主题
  - AC-118-1/B1: 真实旧版项目升级保留用户定制文档字节、既有批准与回退能力，重复升级保持幂等
- AC-118-2: 架构模块详细设计与调用流程如实对齐内部私有拒绝明细载体及升级指引契约，不为对齐文档而扩大模块公开导出面或放宽演进告警阈值。
  - AC-118-2/N1: 同步 MOD-11 私有拒绝明细描述、MOD-02 的 IF-092 契约以及 FLOW-49、FLOW-50 步骤后，arch、if、trace、doc 检查全部通过且 MOD-02 的 doc.05 过期告警消除
  - AC-118-2/E1: 若未登记契约变更即将私有诊断类型暴露出模块 Public 导出面，if.05 与接口快照检查必须阻断
  - AC-118-2/B1: 按相同 200 次提交窗口复评八条 evo.02 热点告警并记录复查依据，不调高阈值或清空事件日志

### FR-119 底座模块等价精简与跨平台契约保持
- Status: Active
- Release: 30
- Priority: P2

补充 FR-008、FR-013、FR-018、FR-021 与 NFR-005。将底座能力代码精简纳入任务与提交粒度治理，在削减冗余实现的同时保持对外接口契约、锚点、锁文件确定性、跨平台编译与核心覆盖率不退化。

- AC-119-1: 对产物模型、锁与批准事务、版本控制与版本号、跨平台 shell、设计 token 解析与输出、自定义规则及依赖审计六个底座能力实施等价代码精简时，保持公开接口签名、接口锚点、锁文件同态字节确定性、跨平台构建与核心模块覆盖率阈值不变，并按不超过 400 行的任务提交分批合入。
  - AC-119-1/N1: 精简切片合入后接口快照无未登记漂移，macOS 与 Windows 交叉构建、模块单元测试覆盖率及自举静态规则检查全部通过
  - AC-119-1/E1: 任一切片丢失接口锚点、破坏锁文件同态确定性、使核心模块覆盖率低于声明阈值或超出单次提交 400 行上限时，对应检查与提交门禁阻断
  - AC-119-1/B1: 全部精简提交均附有效 Task 尾注且落在对应任务 Scope 内，既有四批 147 例基线与非原生回归结果不退化

### FR-120 同语言跨平台集成测试证据分片与汇总
- Status: Active
- Release: 31
- Priority: P1

补充 FR-093、FR-102、FR-104 与 FR-110。同一门语言同时包含不同操作系统的原生集成用例时，单一平台无法在单份报告中使全部用例通过，需要支持同语言按平台分别产出受控集成证据并在只读验收与分片汇总中按用例安全合并，同时保持输入一致性、失败阻断与反跳过的严格语义。

- AC-120-1: 支持按语言配置可选的平台补充测试命令，并通过 `harness check integration --lang <语言> --platform <平台>` 在匹配的目标操作系统上产出独立的平台运行记录与报告；主记录与平台补充记录共同绑定当前源码、测试与配置输入摘要，互不覆盖或误删其他平台的旧报告，只读验收按用例合并通过结果。
  - AC-120-1/N1: 同一语言分别在主平台与目标补充平台产出有效运行记录且报告路径不重叠时，仅在一侧通过、另一侧跳过的用例在只读验收中视为已覆盖，test.02 与 task.08 均通过
  - AC-120-1/E1: 在非目标操作系统执行 `--platform`、两份记录声明同一报告路径、任一平台测试失败，或修改任一源码、测试或配置后只重跑单个平台时，对应命令与只读验收均拒绝并定位冲突或过期来源
  - AC-120-1/B1: 未配置平台补充命令的项目与默认单平台执行保持原有行为与记录格式不变；任一用例在全部平台上均为 skipped 时仍被拒绝
- AC-120-2: 启用 HARNESS_SHARD_ID 时，按平台执行的集成测试独立暂存至对应平台分片目录并写入带平台标识的清单，不要求补充平台分片重复上传 lint 与 unit 报告；`harness check collect` 一次性校验主语言分片与全部平台补充分片的流水线标识、运行编号唯一性、输入摘要及路径冲突后原子还原。
  - AC-120-2/N1: 在干净检出分别按正序与逆序还原主语言分片与平台补充分片，执行 `harness check collect` 与全量 `harness check`，还原文件集合、摘要与 0 违规结论一致
  - AC-120-2/E1: 平台分片的 HARNESS_SHARD_ID 不符、运行编号与主分片重复、输入摘要过期、报告路径与主分片重叠或平台标识非法时，`harness check collect` 整组拒绝且目标检出零写入
  - AC-120-2/B1: 平台补充命令缺失、对 `harness check collect` 传入 `--platform` 或缺少 `--lang` 时在执行前明确报错退出；不破坏既有多语言分片、单语言无分片与产品模式行为

## 4. 非功能需求

Release 4 不预留扩展：外部命令规则的输入输出格式、事件日志格式与性能测量方式固定；依赖清单解析与包仓库查询属于语言配置包，新增依赖生态按 NFR-006 新增语言的方式扩展。

Release 15 不预留扩展：批准网页图文评审的视图集合与 `harness` 固定产物模型绑定，自绘 SVG 渲染内置于单一模块中，不引入插件化渲染器或外部图表运行时。

Release 16 不预留扩展：质量场景字段与质量场景树归组、领域事件文档格式、演进统计与预览叠加层均与 `harness` 固定产物模型绑定；自定义质量属性与演进阈值通过 `harness.json` 配置，新语言的领域事件源码锚点提取随 NFR-006（EXT-01）扩展，新增内置检查规则随 NFR-009 扩展。

Release 17 不预留扩展：批准预检管线、产物归档目录约定、锁文件 v3 压缩正文快照、PRD 分片命令与上下文提取均与 `harness` 固定产物模型及锁文件格式绑定，不新增代码扩展点。

Release 18 不预留扩展：演进规则分布与文件共现剖析、环境诊断项清单、7 类无用代码候选审计规则及 `evolve`/`init`/`prune` 三个内置 skill 均与 `harness` 固定产物模型和现有语言包契约绑定，不新增代码扩展点。

Release 19 不预留扩展：违规基线格式与单向棘轮规则、产品模式工作区、离线规格包清单与同步机制、多仓离线契约包格式及跨仓工作区清单均与 `harness` 固定产物模型和锁文件格式绑定，不新增代码扩展点。

Release 20 不预留扩展：引导批准队列算法、回环审批会话与只读等待唤醒命令均与 `harness` 固定产物模型和锁文件格式绑定，不新增代码扩展点；外部完成钩子或特定代理续跑集成统一通过 `harness.json` 声明式配置 `onApproveComplete` 命令承接。

Release 21 不预留扩展：Rust 与 Swift 的测试有效性检查器及 TypeScript/JavaScript 的单元测试覆盖率采集均复用现有语言扩展点 NFR-006（EXT-01）与固定接口 IF-040、IF-041；TypeScript/JavaScript 覆盖率采集内部按测试运行器分派组织以便后续接入更多运行器，不新增代码扩展点。

Release 22 不预留扩展：C# 测试有效性检查器、Python/Java/C++ 单元测试覆盖率采集以及 TypeScript 的 Bun 与 `node --test` 运行器扩展均复用现有语言扩展点 NFR-006（EXT-01）与固定接口 IF-040、IF-041，不新增代码扩展点。

Release 23–25 不预留扩展：项目升级清单格式、托管资产四态协调器、串行状态迁移链与版本漂移守卫均与 `harness` 固定产物模型和锁文件格式绑定，代理 Hook 键控合并随既有编程代理扩展点 NFR-007（EXT-02）扩展，不新增代码扩展点。

### NFR-001 确定性
- Status: Active
- Release: 1
- Type: Constraint
- Priority: P0
- Attribute: Reliability
- Stimulus: 断网或离线环境连续执行全部内置检查与门禁
- Environment: 本地无外网访问的单二进制运行环境
- Response: 相同仓库快照产生逐字节一致输出，除依赖审计与隔离的本机回环审批外不引入网络依赖
- Fitness: test.02, test.03

所有检查不调用大模型，相同输入产生相同输出。

- AC-N001-1: 除依赖审计命令（FR-026）外，检查工具不发起任何网络请求（Release 20 起允许隔离的本机 `127.0.0.1` 回环审批包引入网络标准库，仍严格禁止任何外发网络请求，详见 FR-083）。
  - AC-N001-1/N1: 在断网环境运行全部检查子命令，结果与联网时一致
  - AC-N001-1/E1: 源码静态测试：除 audit 包外引入 `net/http` 等网络包时 harness 自身构建失败

### NFR-002 单二进制分发
- Status: Active
- Release: 1
- Type: Constraint
- Priority: P0
- Attribute: Portability
- Stimulus: 在仅安装单二进制的跨平台主机执行初始化与交叉编译发布
- Environment: macOS、Linux 与 Windows 六平台无外部运行时环境
- Response: 全部模板、规则与语言包经 go:embed 自包含于单二进制且跨平台构建校验通过
- Fitness: test.02, test.03, smoke.01

检查工具用 Go 实现，编译为无运行时依赖的单个二进制。

- AC-N002-1: 提供 macOS（arm64/amd64）、Linux（amd64/arm64）、Windows（amd64/arm64）构建。
  - AC-N002-1/N1: 发布构建产出 6 个平台的二进制
  - AC-N002-1/E1: 任一平台交叉编译失败时，发布流程失败
- AC-N002-2: skill、hook 配置、rule、产物模板、语言配置包通过 go:embed 打包进二进制，`harness init` 写入项目；项目自包含，团队成员 clone 后只需安装二进制。
  - AC-N002-2/N1: 在只安装了 harness 二进制的机器上，`harness init` 生成全部模板
  - AC-N002-2/E1: 内嵌模板缺失（构建时被排除）时，harness 自身测试失败
- AC-N002-3: 二进制通过 GitHub Releases 和 Homebrew tap 分发。
  - AC-N002-3/N1: 打 tag 后，GitHub Release 包含 6 个平台的二进制和校验和
  - AC-N002-3/N2: Homebrew tap 的 formula 版本与 tag 一致
  - AC-N002-3/E1: Release 中某个二进制的校验和与文件不一致时，发布流程失败

### NFR-003 性能
- Status: Active
- Release: 1
- Type: Quantitative
- Priority: P1
- Attribute: Performance
- Stimulus: 在 5000 源文件与 200 任务规模仓库运行写门禁与全量检查
- Environment: 本地开发机工作区与 50000 行 PRD 文本输入
- Response: PreToolUse 写门禁 p95 < 200ms、全量检查 < 10s、大 PRD 检查 < 2s
- Fitness: test.02, test.03

- AC-N003-1: 写操作门禁（PreToolUse）单次耗时 < 200ms。
  - AC-N003-1/N1: 5000 个源文件、200 个任务的样例仓库上，PreToolUse 门禁 p95 < 200ms
  - AC-N003-1/E1: 超过 200ms 时性能基准测试失败
- AC-N003-2: 5000 个源文件的仓库全量检查 < 10s。
  - AC-N003-2/N1: 5000 个源文件的样例仓库全量检查 < 10s
  - AC-N003-2/B1: 50000 行的 PRD 上 `harness check prd` < 2s

### NFR-004 可操作的报错
- Status: Active
- Release: 1
- Type: Constraint
- Priority: P0
- Attribute: Usability
- Stimulus: 任意内置检查规则检出违规或遭遇不可读文件等内部错误
- Environment: 终端可读文本输出与 `--json` 机器解析模式
- Response: 每条违规必含规则编号、文件、行号与修复建议，退出码严格区分 0、1 与 2
- Fitness: test.02, test.03, unit.02

- AC-N004-1: 每条违规包含规则编号、文件、行号、修复建议。
  - AC-N004-1/N1: 每条违规输出含规则编号、文件、行号、修复建议
  - AC-N004-1/E1: harness 自身测试：任一规则的违规输出缺少修复建议时失败
- AC-N004-2: 支持 `--json` 输出；有违规时退出码非 0。
  - AC-N004-2/N1: `--json` 输出可被 JSON 解析，字段与文本输出一致；有违规时退出码 1，无违规时 0
  - AC-N004-2/E1: PRD 文件不可读等内部错误时退出码为 2，与"有违规"区分

### NFR-005 产物可读可 diff
- Status: Active
- Release: 1
- Type: Constraint
- Priority: P1
- Attribute: Maintainability
- Stimulus: 初始化或更新工程产物文档与锁文件
- Environment: Git 版本控制、人工代码审阅与离线检查环境
- Response: 全部产物保持 Markdown、YAML 或 JSON 纯文本格式，锁文件按键排序且同态逐字节一致
- Fitness: test.02, test.03, doc.01, doc.02

- AC-N005-1: 所有产物为 Markdown 或 YAML/JSON 文本，人可直接编辑，git diff 可读。
  - AC-N005-1/N1: `harness init` 生成的全部产物扩展名为 .md、.yaml 或 .json
  - AC-N005-1/E1: 锁文件为 JSON 并按键排序，同一状态两次生成逐字节一致

### NFR-006 扩展场景：新增一种编程语言
- Status: Active
- Release: 3
- Type: Scenario
- Priority: P1
- Adds: 一种项目语言的支持
- Allowed-Paths: 该语言的语言配置包、提取器文件、语言注册表文件
- Closed-Modules: 需求、追溯、任务、门禁

新增一种项目语言的支持时，只新增该语言的语言配置包和 import/接口提取器文件，并在语言注册表中登记一行；不修改需求、追溯、任务、门禁模块。

- AC-N006-1: 以示例语言实现一次扩展，提交只涉及语言配置包目录、提取器目录和注册表文件。
  - AC-N006-1/N1: 新增 protobuf 语言的提交只改动 `internal/lang/protobuf/**` 与 `internal/lang/registry.go`，扩展点范围检查通过
  - AC-N006-1/E1: 新增语言的提交同时改动 `internal/rules/builtin/deps_01.go`，扩展点范围检查失败

### NFR-007 扩展场景：新增一种编程代理
- Status: Active
- Release: 5
- Type: Scenario
- Priority: P1
- Adds: 一种编程代理的门禁支持
- Allowed-Paths: 该代理的 hook 适配器、配置模板、代理注册表文件
- Closed-Modules: 门禁判定

新增一种编程代理（如 Codex 之外的代理）的门禁支持时，只新增该代理的 hook 适配器和配置模板，并在代理注册表中登记一行；不修改门禁判定逻辑。

- AC-N007-1: 以 Codex 作为示例代理实现一次扩展：Codex 适配器的提交只涉及适配器目录和注册表文件，配置模板随 init 的提交加入模板目录。
  - AC-N007-1/N1: 新增代理的提交只改动该代理的适配器目录、配置模板与代理注册表文件，扩展点范围检查通过
  - AC-N007-1/E1: 新增代理的提交同时改动门禁判定模块，扩展点范围检查失败

### NFR-008 扩展场景：新增一个流程阶段
- Status: Active
- Type: Scenario
- Release: 1
- Priority: P1
- Replaced-By: FR-048
- Adds: 一个内置流程阶段
- Allowed-Paths: 阶段定义文件、该阶段的 skill 模板、阶段注册表文件
- Closed-Modules: 门禁判定、规则引擎、产物解析

- AC-N008-1: 以示例阶段实现一次扩展，提交只涉及阶段定义文件、skill 模板和阶段注册表文件。
  - AC-N008-1/N1: 示例阶段的扩展提交通过 FR-034 开闭校验
  - AC-N008-1/E1: 示例阶段的提交改动门禁判定模块时，开闭校验失败（回归测试）

### NFR-009 扩展场景：新增一条内置硬检测规则
- Status: Active
- Type: Scenario
- Release: 1
- Priority: P1
- Adds: 一条内置规则
- Allowed-Paths: 规则实现文件、规则样本目录、规则注册表文件
- Closed-Modules: 规则引擎、门禁判定、产物解析、阶段

- AC-N009-1: 以示例规则实现一次扩展，提交只涉及规则实现文件、规则样本目录和规则注册表文件。
  - AC-N009-1/N1: 示例规则的扩展提交通过 FR-034 开闭校验
  - AC-N009-1/E1: 示例规则的提交改动规则引擎模块时，开闭校验失败（回归测试）

### NFR-010 扩展场景：新增一种 token 输出格式
- Status: Active
- Release: 6
- Type: Scenario
- Priority: P2
- Adds: 一种设计 token 输出格式
- Allowed-Paths: 该格式的生成器、生成器注册表文件
- Closed-Modules: token 解析、UI 检查规则

新增一种设计 token 输出格式（如 iOS、Android 或其他 CSS 框架的主题）时，只新增该格式的生成器，并在生成器注册表中登记一行；不修改 token 解析与 UI 检查规则。Release 10 起被扫描的文件类型按扫描器登记（AC-064-3），新增文件类型只新增扫描器并登记一行。

- AC-N010-1: 以 Tailwind 主题作为示例输出格式实现一次扩展：先实现 CSS 变量确定生成器接口，Tailwind 生成器的提交只涉及生成器文件与生成器注册表文件。
  - AC-N010-1/N1: 新增输出格式的提交只改动该格式的生成器与生成器注册表文件，扩展点范围检查通过
  - AC-N010-1/E1: 新增输出格式的提交同时改动 UI 检查规则，扩展点范围检查失败

## 5. 不做的事

- 不用大模型判断需求与设计的语义是否匹配；只校验显式声明的引用关系。
- 不替代各语言的编译器和测试框架。
- 不做需求管理 Web 界面。
- 不做大模型驱动的定期文档清理代理和代码质量打分（由 FR-030、FR-031、FR-032 的确定性检查替代）。
- 不做代理成本上限控制。
- 不支持 Cursor（Release 5 曾接入，人决定不再支持后删除）。

## 6. 待澄清项

### OQ-001 是否需要 Windows 支持
- Status: Closed
- Resolution: 支持 Windows（见 NFR-002）。

### OQ-002 第一版是否需要支持 Claude Code 以外的代理（Codex、Cursor 等）
- Status: Closed
- Resolution: 第一版支持 Claude Code、Codex、Cursor（见 AC-012-5）。

### OQ-003 接口的唯一来源
- Status: Closed
- Resolution: 两者都要：设计手写签名为意图，代码提取快照为事实，不一致即失败（见 AC-009-4、FR-018）。

接口签名是手写在架构声明里（与代码可能漂移），还是从代码或契约文件（OpenAPI、proto、TS 声明）提取？

### OQ-004 PRD 规模
- Status: Closed
- Resolution: 允许按领域拆分，PRD.md 为索引（见 AC-003-4）。

大项目是单个 PRD.md，还是允许按领域拆成多个文件（PRD 为索引）？

### OQ-005 "开发人员知情"的形式
- Status: Closed
- Resolution: 生成 CODEOWNERS，下游模块负责人成为接口文件 owner（见 AC-009-6）。

接口变更时，除了检查输出的通知清单，是否需要 CODEOWNERS 审批、PR 标签或其他通知渠道？

### OQ-006 提交粒度的执行位置
- Status: Closed
- Resolution: 本地 git hook + CI 兜底（见 AC-013-3）。

FR-013 通过本地 git hook、CI，还是两者都要？

### OQ-007 分发方式
- Status: Closed
- Resolution: 二进制内嵌全部模板，GitHub Releases + Homebrew tap（见 NFR-002）。

二进制通过 GitHub Releases、Homebrew，还是 `go install`？skill 和 hook 是否打包为 Claude Code 插件？

## 7. 澄清记录

每轮一个标题（日期 + 轮次），每轮最多 5 个问题（AC-002-1）。

### 2026-11-25 第 1 轮
- Q: 检查工具用什么语言实现？ A: Go 单二进制。
- Q: 需求变更怎么记录？ A: 直接改 PRD，并在变更日志登记；锁文件比对哈希。
- Q: 第一版支持哪些项目语言？ A: TypeScript/JavaScript、Python、Go、Java/Kotlin、C/C++。
- Q: 编码阶段拦截强度？ A: 硬拦截，无逃生开关。

### 2026-11-25 第 2 轮
- Q: 接口签名的唯一来源（OQ-003）？ A: 设计手写和代码提取两者都要。
- Q: 大项目 PRD 怎么组织（OQ-004）？ A: 允许按领域拆分，PRD.md 为索引。
- Q: 平台和代理范围（OQ-001、OQ-002）？ A: macOS/Linux/Windows；Claude Code、Codex、Cursor。
- Q: 分发方式（OQ-007）？ A: 二进制内嵌全部模板。

### 2026-11-25 第 3 轮
- Q: 接口变更的知情方式（OQ-005）？ A: 生成 CODEOWNERS。
- Q: 提交粒度检查位置（OQ-006）？ A: 本地 git hook + CI。

### 2026-11-25 第 4 轮
- 用户补充：增加测试 harness，集成测试覆盖所有需求的正常与边界情况，单元测试覆盖对外接口和核心逻辑，尽量用规则保证。
- Q: 补充哪些维度？ A: 会话交接、安全边界、依赖引入闸门、运行与观察应用、度量与自测、独立评审。
- Q: 自举 PRD 的验收用例何时补？ A: 先定范围和分期，再按期补。

### 2026-11-25 第 5 轮
- Q: 文档清理和质量评级？ A: 改为文档引用与过期检查、技术债登记、模块健康报告，不做大模型清理代理和打分。

### 2026-11-25 第 6 轮
- Q: 可扩展性要不要硬检测？ A: 要：扩展场景 + 扩展点 + 开闭校验、模块封装、依赖稳定性与扇出。

### 2026-11-25 第 7 轮
- Q: 各期还有哪些升为硬约束？ A: 人工审批防伪造与失效、阶段门禁、任务完成定义、需求文本质量、任务重叠与粒度、架构变更引用 ADR、流程与依赖一致、配置与阈值锁定、抑制注释登记、双向依赖一致、WCAG 对比度、CI 必须运行检查。

### 2026-11-25 第 8 轮
- 用户批准 v0.8 需求内容和三期分期方案。用例补齐后需重新批准（FR-037）。

### 2026-11-25 第 9 轮
- Q: 会话结束检查反复失败如何防死循环？ A: 连续阻止 3 次后放行，未通过项写入进度文件。
- Q: 是否 git init 并初始提交？ A: 是。

### 2026-11-25 第 10 轮
- 用户批准 PRD 1.0-rc1。`harness approve` 实现后由用户在终端补录批准哈希。

### 2026-11-25 第 11 轮
- 用户补充：架构需增加两个扩展点：新增流程阶段、在阶段中新增硬检测规则。
- Q: 由谁扩展？ A: harness 开发者（内置）和使用项目（不重新编译）都要。
- Q: 外部命令规则无法保证确定性怎么办？ A: 允许，但必须登记入锁文件并提供违规/合规样本自检。
- Q: 架构产物格式？ A: Markdown 字段格式 + JSON 配置，零第三方依赖。
- Q: Bash 写入判定？ A: 事前 shell 解析 + 事后快照比对回滚。
### 2026-11-26 第 12 轮
- 用户批准 PRD 1.0-rc2 与架构设计（总览、格式规范、14 个模块详细设计、调用流程、ADR-001 ~ ADR-007）。`harness approve` 实现后由用户在终端补录批准哈希。
### 2026-11-26 第 13 轮
- Q: 规划时发现，AC-039-1 要求任务完成时关联 FR 的全部用例通过，AC-011-6 又要求跨模块任务引用一个调用流程；跨多个流程的 FR 无法拆成多个任务。怎么处理？ A: 任务可关联到验收标准，完成定义只检查所关联 FR 或 AC 下的用例；FR 的每条 AC 都被关联也算覆盖。
- Q: go.mod、发布配置和 `harness init` 写入的配置文件不在任何模块路径内，归到哪里？ A: go.mod、go.sum、发布配置归 MOD-01；`harness init` 写入的文件定义为生成文件，提交范围检查与产物文件一样豁免。
### 2026-11-26 第 14 轮
- 用户批准 PRD 1.0-rc3、架构修订（ADR-008、MOD-01 路径、FLOW-01 步骤）与 Release 1 任务列表，进入实现阶段。`harness approve` 实现后由用户在终端补录批准哈希。
### 2026-11-26 第 15 轮
- Q: 本仓库启用 hook 时，hook 调用哪个 harness 二进制？ A: 在本仓库执行 `go install ./cmd/harness` 安装到 PATH，hook 调用 `harness`，与 `harness init` 生成的内容一致。
- Q: `harness init` 写入的 skill 不属于生成文件，提交时违反范围检查，怎么处理？ A: 把 skill 纳入生成文件（TERM-026），提交范围与行数检查豁免。
### 2026-11-26 第 16 轮
- Q: 实现阶段可以写 PRD、架构与任务，代理可能在没有退回需求的情况下随意加需求或改设计。怎么约束？ A: 取消阶段，改为按条目批准：下游只能建立在已批准的上游之上，改动上游让依赖它的下游失效（FR-047、FR-048）。
- Q: 条目之外的文字（PRD 背景、架构说明段落）是否也要批准？ A: 要，每个产物文件的正文作为一个批准单位（TERM-027）。
- Q: 项目自定义阶段的扩展点怎么处理？ A: 删除，改为项目可登记批准前检查规则，并入 FR-046（AC-046-7）。
- Q: 澄清需求的提交还没有任务可引用，commit.01 要求 Task 尾注，怎么提交？ A: 只改产物与锁文件的提交可用 `Change: CHG-n` 尾注（AC-013-5），作为 Release 1 范围内的改动由 T-037 实现。
### 2026-11-26 第 17 轮
- Q: 新增的 FR-047、FR-048 与仍有效的 FR-038、FR-045 冲突，旧需求怎么处理？ A: 不直接改为 Removed（代码、架构仍在实现它们）；新需求用 `Replaces` 声明取代、旧需求用 `Replaced-By` 指回，Current-Release 达到新需求的 Release 时旧条目自动按 Removed 判定（AC-003-6，由 T-038 实现）。
- Q: 何时把 Current-Release 改为 2？ A: Release 2 的全部需求澄清完毕后再改；批准 PRD 时会运行追溯检查，提前改会使尚无设计的 Release 2 需求阻止 PRD 批准。
### 2026-11-26 第 18 轮
- Q: 怎么确认当前使用的 harness 版本？ A: 新增 `harness version` 与 `--version`（FR-049，Release 2）。
- Q: 代码对应不到设计或需求时怎么处理？ A: 已有 AC-008-2（不属于任何模块的源文件报告为未归属）与 AC-009-4、AC-009-5、FR-018（代码中的接口须与设计签名一致、锚点有效），均为 Release 2，澄清时补用例，不另加需求。删除阶段时 MOD-10 只覆盖已被取代的需求而被 trace.03 报告，删去 MOD-10 后 `internal/phase` 成为未归属文件，由 AC-008-2 要求删除代码。
### 2026-11-26 第 19 轮
- Q: 跨全部模块的机械改动（如模块改名）给什么合规通道？ A: 任务声明 `Kind: mechanical` 与 Rewrite，免于模块范围、调用流程与行数限制（FR-050，取代 AC-011-3、AC-011-6、AC-013-4 并重述其余约束）。
- Q: 机械改动的提交允许改哪些行？ A: 只限 import 路径与模块声明行，且须符合声明的 Rewrite；import 语法由语言配置包提供，新语言随 NFR-006 的扩展场景加入，不另预留扩展。
- Q: 用户项目的 CI 怎么安装 harness？ A: 下载生成时版本的发布包并用 checksums.txt 校验，不需要 Go 工具链（FR-051）。
- Q: 生成 CI 的 harness 没有发布版本号时怎么办？ A: init 拒绝并提示改用发布版或 `--ci-version`；harness 自身仓库照旧从源码构建。
### 2026-11-26 第 20 轮
- Q: 各语言默认用哪些格式化与静态检查工具？ A: 每种语言一套主流默认（见 FR-014 表格），项目配置可按语言覆盖（AC-014-3）。
- Q: init 是否生成这些工具的配置文件？ A: 只在缺失时生成，已有的不动；归项目所有，不是生成文件（AC-014-6）。
- Q: lint 是否计入任务完成定义与会话结束检查？ A: 计入，与测试一样读报告：`harness check lint` 运行工具写报告，全量检查只读报告，报告用源码内容哈希判断是否过期（AC-014-4、AC-014-5）。
- Q: 未来会增加哪些语言？ A: 新语言随 NFR-006 的扩展场景加入，不另预留扩展。FR-015（UI 设计规范）为 Release 3，本轮不澄清。
### 2026-11-26 第 21 轮
- Q: 代码解析类功能（依赖与未归属文件、接口签名、机械改动的 import 识别）在 Release 2 覆盖哪些语言？ A: 只做 Go；其他语言与 OpenAPI、protobuf 契约放 Release 3。FR-008、FR-018 改为 Release 3，由 Release 2 的 FR-053、FR-052 先实现 Go 部分，Release 3 时用 Replaces 取代。
- Q: 模块负责人通知与 CODEOWNERS（AC-009-2、AC-009-6）需要模块负责人字段，怎么处理？ A: 放 Release 3，不改模块格式；Release 2 的通知清单只列下游模块（AC-052-4）。FR-009 改为 Release 3。
- Q: 外部命令规则是否在会话结束检查中运行？ A: 外部命令规则放 Release 3（FR-046），Release 2 只做声明式规则与批准前检查（FR-054），全量检查不运行外部程序。
### 2026-11-26 第 22 轮
- Q: Release 2 中尚未澄清的 11 条需求怎么分？ A: 保留 FR-021、FR-030、FR-035、FR-042 与 FR-027 的启动、冒烟测试命令（拆为 FR-055）；FR-022、FR-026、FR-028、FR-032、FR-036、NFR-006 与 FR-027 的性能阈值、截图验收改为 Release 3。
- Q: 按接口运行测试并采集覆盖率要运行外部程序，放在哪里？ A: 与 lint 一致，由 `harness check unit` 运行并写报告，全量检查只读报告；Release 2 只支持 Go（AC-021-2）。
- Q: 文档引用检查哪些文件？ A: README、AGENTS.md、CLAUDE.md、skill 与 `docs/` 下的 Markdown，只查行内代码；进度文件与 PRD 的澄清记录、变更日志是历史记录，不检查（AC-030-1、AC-030-3）。
- Q: 没有可启动应用的项目怎么声明？ A: 启动命令写 `none` 并写明原因；冒烟测试不计入全量检查（FR-055）。

### 2026-11-28 第 23 轮
- Q: 人批准时代理的命令正在执行，命令后恢复覆盖了锁文件，怎么处理？ A: `harness approve` 发现正在执行的代理命令时等待其结束；门禁恢复任何文件前另存被覆盖的内容。不按批准记录的时间放行锁文件的改动，否则代理可以伪造批准（FR-056）。
- Q: "未完成"段到哪里结束？ A: 到下一个任意级别的标题；门禁写入的正文不含标题（FR-057）。
- Q: 项目根怎么判定？ A: 最近的 `harness.json`，其次 git 仓库根，不再看 `docs/PRD.md`（FR-058）。
- Q: 这三项登记在哪个 Release？ A: Release 2。Release 3 已有 16 条需求，Current-Release 改为 3 会把它们一并纳入范围；这三项修正的是 Release 2 已有的行为。

### 2026-12-02 第 24 轮
- Q: Release 4 的 9 条需求怎么分？ A: 保留 FR-046、FR-028、FR-032 与 FR-027、FR-026；FR-015、FR-029、FR-044、NFR-007 改为 Release 5。harness 没有界面，FR-015 无法自举验证；多代理需要先调研 Codex、Cursor 当前的 hook 接口。
- Q: 外部命令规则在哪些场合运行？ A: 全量检查与批准前检查；写入门禁不运行，避免外部程序拖慢代理；超时默认 30 秒（AC-046-2）。
- Q: 依赖白名单放在哪里？C/C++ 拿不到可靠的发布时间怎么办？ A: `docs/dependencies.md` 的表格，与其他产物一样可评审、可批准；允许的 license 列表放项目配置；vcpkg、conan 只校验包存在，冷却期记为不适用；只检查直接依赖（AC-026-1 ~ AC-026-3）。
- Q: 性能阈值怎么声明和测量？ A: NFR 的 `Measure` 与 `Threshold` 字段；运行 3 次取中位数比较。截图验收脚本输出 JUnit 报告，按已有的测试报告读取（AC-027-2、AC-027-3）。
- Q: 任务首次检查通过率怎么算？ A: 任务处于 InProgress 期间第一次提交前检查即通过的任务占比；事件日志放 `.harness/events.jsonl`，不提交，超过 10 MB 轮转一次（AC-028-2、AC-028-3）。

### 2026-12-02 第 25 轮
- Q: 未来哪些东西会变化？ A: 依赖清单解析与包仓库查询归入语言配置包，新增依赖生态按 NFR-006 扩展；其余不预留扩展。

### 2026-12-03 第 26 轮
- Q: Release 5 包含哪些需求？ A: FR-044、NFR-007、FR-029；FR-015 工作量最大且与门禁无关，移到 Release 6。
- Q: Codex、Cursor 的门禁做到什么程度？ A: 对齐 Claude Code 的四个事件；缺少的事件用写入后恢复或结束时阻断代替，文档列出差异表（AC-044-2）。
- Q: `harness init` 是否生成 Codex、Cursor 的 hook 配置？ A: 生成，列为保护文件并由 cfg.02 检查；可同时启用多个代理（AC-044-3）。
- Q: NFR-007 的示例代理用什么？ A: 用 Cursor：先做 Codex 确定接口，Cursor 作为一次扩展验证开闭（AC-N007-1）。

### 2026-12-03 第 27 轮
- Q: 评审的问题清单放在哪里？ A: 只输出到对话，不写文件，规则不读取（AC-029-2）。
- Q: 评审由谁触发？ A: 人随时可调用；implement skill 在标为 Done 前建议运行，不强制（AC-029-2）。
- Q: 启用 Codex、Cursor 时是否分发 skill？ A: 分发到各代理的 skill 目录，内容相同，作为生成文件由 cfg.02 检查（AC-044-4）。
- Q: 未来哪些东西会变化？ A: 新增编程代理按 NFR-007 扩展；评审 skill 不预留扩展。

### 2026-12-04 第 28 轮
- Q: Cursor 是否继续支持？ A: 不支持，Cursor 可能下线；删除 Cursor 适配器与模板，FR-044 只保留 Codex，NFR-007 的示例代理改为 Codex。
- Q: 只为 Cursor 引入的写入后比对（拿不到写入路径时先放行、写入后恢复）是否保留？ A: 删除；Codex 的 apply_patch 能在写入前取得全部路径，shell 写入仍由命令执行后比对处理。

### 2026-12-04 第 29 轮
- Q: ui 检查对哪些项目生效？init 怎么配合？ A: 项目中存在 `design/tokens.json` 时才运行，没有界面的项目（包括 harness 自身）不受影响（AC-015-1/B1）；ui skill 总是生成，`harness init --ui` 才写 token 骨架（AC-015-4）。
- Q: CSS 变量与 Tailwind 主题由谁生成？ A: `harness ui build` 生成，两者是生成文件，与重新生成的内容不一致时 `harness check ui` 失败（AC-015-1）。
- Q: 规范外样式扫描哪些文件、怎么处理例外？ A: 样式文件与常见界面代码文件；`0`、`transparent` 等关键字不算违规；同一行 `harness:ignore-ui` 注释引用 Open 的技术债时豁免（AC-015-2）。
- Q: 对比度组合在哪里声明？ A: token 文件的 `$extensions` 中显式列出，只检查列出的组合（AC-015-3）。
- Q: 未来哪些东西会变化？ A: 新增 token 输出格式，登记为 NFR-010；新增扫描的文件类型不预留扩展。

### 2026-12-05 第 30 轮
- Q: 项目无法加载（如 harness.lock 冲突）时，会话结束怎么处理？ A: 同样计入连续阻止次数，上限取默认 3 次，达到后放行并把加载错误写入进度文件（AC-012-4/E2，DEBT-026）。
- Q: 此时代理的读取怎么处理？ A: 只按默认敏感路径拒绝，其余放行；harness.json 中自定义的敏感路径此时不生效（AC-025-1/B2）。

### 2026-12-05 第 31 轮
- Q: Rust 要不要实现覆盖率采集？目前只有 Go 实现。 A: 实现，用 cargo-llvm-cov 配合 nextest（AC-059-7）。
- Q: 用例编号按大写 AC_001_1_N1 识别，Rust 函数名带大写会触发 non_snake_case 警告，clippy 以 -D warnings 运行时失败，怎么处理？ A: 约定引用用例的测试函数加 `#[allow(non_snake_case)]`，不改用例编号的识别（AC-059-4）。
- Q: CI 中的 Rust 工具链怎么安装？ A: 只改语言包：测试命令先安装 cargo-nextest 的预编译包，工具链用 CI 环境预装的版本；stable 版 cargo test 不能输出 JSON，测试报告用 nextest 的 JUnit 输出（AC-059-1）。
- Q: Cargo workspace 有多个 crate 时 use 解析到什么程度？ A: 包括 Cargo.toml 中以 path 引入的 workspace 内其他 crate（AC-059-5）。
- Q: 未来哪些东西会变化？ A: 手机与手表端若走原生开发，可能还要支持 Swift（Kotlin 已支持），经已有的 EXT-01 新增，不另立扩展场景。

### 2026-12-07 第 32 轮
- Q: 生成的 CI 中，GitHub 的 runner 没有 cargo-llvm-cov，`harness check unit` 失败；GitLab 的镜像没有 cargo（DEBT-027）。怎么处理？ A: 仍只改语言包：测试命令在没有 cargo 时用 rustup 安装最小工具链，补装 llvm-tools-preview，并安装 cargo-llvm-cov 的预编译包；GitLab 一个任务的各行脚本在同一 shell 中运行，后续步骤可用（AC-059-1）。

### 2026-12-09 第 33 轮
- Q: 本仓库当前已到 v0.10.0（Current-Release: 10），新增 `agy` 代理按哪种流程与版本推进？ A: 走自举流程，新增 `FR-066`（`Release: 11`）、`ADR-038` 与任务，待人工终端 `harness approve` 后再编码。
- Q: `agy` 适配器需要覆盖哪些工具名？ A: 同时支持当前 CLI/App 工具名（`read_file`、`write_file`、`edit_file`、`run_command`）与 IDE/旧版工具名（`view_file`、`write_to_file`、`replace_file_content`、`multi_replace_file_content`）。
- Q: `agy` hook 协议的放行、写后反馈与结束阻断输出如何处理？ A: `PreToolUse` 放行输出 `{}`（保留 `agy` 自身权限询问）、拒绝输出 `deny`；`PostToolUse` 仅在有门禁反馈时通过 `overwriteResult` 输出，正常输出 `{}`；`Stop` 阻断输出 `continue`；`SessionStart` 通过 `injectSteps` 注入 `systemMessage`。
- Q: 完成后是否为本仓库自身启用 `agy` 门禁？ A: 是，实现完成后为本仓库生成 `.agents/hooks.json`、`.agents/skills` 与 `docs/agents/agy.md`（保留 `claudecode`）。

### 2026-12-10 第 34 轮
- Q: 本仓库真实 `agy` 会话实测发现 `PreToolUse` 放行输出 `{}`（省略 `decision`）会被 `agy` 直接判为拒绝（空原因），如何处理？ A: `PreToolUse` 的 `decision` 为必填字段，放行改为显式输出 `{"decision":"allow"}`（AC-066-1、ADR-038）。

### 2026-12-12 第 35 轮
- Q: 批准网页图文评审（FR-070）归入哪个 Release？ A: 归入 Release 15，全部实现验证通过后再切换 Current-Release。
- Q: 评审页默认覆盖哪些视图？ A: 同时提供架构（C4 分层、模块依赖拓扑、接口、流程、扩展点、ADR）、任务 DAG、需求变更影响面、UI Token 四类视图，按传入目标自动聚焦主视图。
- Q: 产物路径与打开方式如何设计？ A: 默认落盘 `.harness/preview/<目标归一化名>.html` 并输出路径，支持 `--open` 自动调系统浏览器打开，同时支持 `harness approve --view` 在终端确认前联动打开。
- Q: 网页采用什么技术形态与交互边界？ A: Go 单二进制零外部 CDN 依赖，自绘交互式 SVG（支持节点点击详情抽屉、批准状态筛选与一键复制批准命令），网页严格只读不写锁文件。
- Q: 未来哪些东西会变化？ A: 本需求不预留扩展，视图与 harness 固定产物模型绑定，自绘 SVG 内置于单一模块。

### 2026-12-14 第 36 轮
- Q: FR-071、FR-072、FR-073 如何规划 Release 节奏？ A: 合并规划为 Release 16（保持 `Current-Release: 15` 直到实现就绪，后续按 FR-071 → FR-073 → FR-072 顺序拆任务落地）。
- Q: FR-071 质量属性词表是否允许配置扩展？Release 16 未来哪些东西会变化？ A: 内置 ISO/IEC 25010 精简 7 项默认枚举，并允许 `harness.json` 的 `quality.attributes` 追加自定义属性；Release 16 不新增代码扩展点，新语言事件锚点提取随 NFR-006 扩展，新增内置规则随 NFR-009 扩展。
- Q: FR-072 首期是否同步支持全部 8 种已注册语言的 `harness:EVT-n` 源码锚点与契约快照？ A: 是，首期直接复用 MOD-14 现有语言分析器支持全部 8 种语言（Go、TypeScript、Python、Java、C++、Rust、Swift、C#）的 `harness:EVT-n` 锚点与契约演进保护（AC-072-4）。
- Q: FR-073 变更共现默认按任务还是按提交聚合？ A: 默认按 `task` 聚合（同 `Task: T-n` 尾注合并为一次逻辑变更，无尾注时回退为单 commit），并保留 `--by commit` 显式切换。
- Q: FR-073 热点规则（`evo.02`）阈值与四个新术语如何确定？ A: `evo.02` 采用 `minCommits >= 8` 且满足任一结构承载事实（`files >= 15`、`interfaces >= 8`、`fanOut >= maxFanOut - 1` 或 `blocks30d >= 5`，均可配置）；同步登记 TERM-033~TERM-036（质量场景、适应度函数、领域事件、变更共现）。

### 2026-12-16 第 37 轮
- Q: 本次 8 项演进方向调研后按什么节奏落地？第一批纳入哪个 Release？ A: 按三批滚动推进；第一批（底座止痛）规划为 Release 17，包含 `FR-074`（批准前只读预检）与 `FR-075`（长产物归档、锁文件 v3 瘦身、PRD 分片辅助与按需上下文提取），保持 `Current-Release: 16` 直到实现就绪。
- Q: 批准预检为什么不直接复用 `harness check approve <target>`？ A: `harness check approve` 已被 `approve.*` 规则前缀占用（且 `harness check approve prd` 会被解析为多规则前缀）。改为独立顶层只读命令 `harness preflight <target>`（与 `harness preview` 对称），并保留 `harness approve --dry-run` 作为直觉只读别名，同时由 `gate.command` 一刀切拦截代理执行不带 `--dry-run` 的 `harness approve`。
- Q: `harness.lock` v3 剥离 `units.*.text` 后正文快照存在哪里？为什么不选 Git Blob OID？ A: 存入独立 gzip 压缩快照 `.harness/approved-texts.json.gz`（列入受保护文件，随仓库提交，普通门禁热路径不解压，仅在 `approve`/`preflight`/`preview` 需要差异展示时按需加载）；不依赖 Git 对象库以兼容无 Git 目录（为后续纯产品模式铺路）与浅克隆 CI。
- Q: Release 17 是否预留代码扩展点？新增哪些术语？ A: 不预留代码扩展点，均与固定产物模型和锁文件格式绑定；同步登记 `TERM-037`（批准预检）与 `TERM-038`（产物归档）。

### 2026-12-16 第 38 轮
- Q: 第二批能力纳入哪个 Release？包含哪些核心需求？ A: 规划为 Release 18（保持 `Current-Release: 17` 直到实现就绪），包含 `FR-076`（架构演进诊断按规则分布、单模块文件共现剖析 `--xray` 与 `evolve` skill）、`FR-077`（只读环境诊断 harness doctor 与 `init` 引导 skill）及 `FR-078`（零外部依赖的 7 类无用代码候选只读审计 harness prune 与 `prune` 安全清理 skill）。
- Q: `init` skill 如何在不削弱 `gate.protect` 对 `harness.json` 写保护的前提下引导配置？ A: 严守红线不放宽 `harness.json` 写保护；由只读命令 harness doctor 诊断 Git 钩子、配置与工具链可执行性，再由 `init` skill 探测项目语言清单并输出精确 `harness init` 命令与人工补齐 `harness.json` 片段，由人确认落地。
- Q: 代码清理能力（`FR-078`）是否允许直接自动删除文件？ A: 严禁自动删除。harness prune 为严格只读的确定性候选扫描（退出码 0，只列事实），`prune` skill 强制两阶段纪律——先出分级《清理候选清单》经人确认，再按现有 `CHG`/ADR 保护与小切片任务删除。
- Q: Release 18 是否预留代码扩展点？新增哪些术语？ A: 不预留代码扩展点，均复用现有固定产物模型、语言分析器与事件日志底座；同步登记 `TERM-039`（环境诊断）、`TERM-040`（无用代码审计）与 `TERM-041`（文件共现剖析）。

### 2026-12-17 第 39 轮
- Q: 第三批能力纳入哪个 Release？包含哪些核心需求？ A: 规划为 Release 19（保持 `Current-Release: 18` 直到实现就绪），包含 `FR-079`（现有工程渐进式迁移、只减不增违规基线与单向棘轮门禁及 `migrate` skill）、`FR-080`（独立产品模式 `--mode product`、离线规格包导出与下游代码仓增量同步）及 `FR-081`（多仓库离线契约包导出、消费方契约锁定离线校验与可选跨仓工作区联邦审计）。
- Q: 违规基线机制如何避免削弱既有核心防线？ A: 仅白名单式允许冻结 10 条存量噪音规则（`lint.01`、`deps.03`–`06`、`supp.01`、`ui.01`–`03`、`unit.03`），红线规则（`approve.*`、`commit.*`、`if.05`、`prd.*`、`task.*`、`gate.*`）永不可冻结；基线文件列入 `gate.protect` 且由单向棘轮校验阻止无批准 ADR 的基线膨胀，落在 `git diff` 新增修改行上的违规不享受基线豁免。
- Q: 多阶段产品→研发协同与多仓库契约协调为何都采用离线包与锁文件机制？ A: 坚持零常驻服务、零外网依赖与本地门禁毫秒级离线校验底线；产品规格包与上游契约包均带确定性 SHA-256 校验与版本出处写入本地 `harness.lock`，日常检查 100% 离线运行，仅在显式执行同步或顶层工作区审计时比对跨仓状态。
- Q: Release 19 是否预留代码扩展点？新增哪些术语？ A: 不预留代码扩展点，均与固定产物模型和锁文件格式绑定；同步登记 `TERM-042`（违规基线）、`TERM-043`（规格包）与 `TERM-044`（契约联邦）。

### 2026-12-17 第 40 轮
- Q: 引导批准、评审页默认打开与自动唤醒如何规划 Release 与既有约束修订？ A: 归入 Release 20（保持 `Current-Release: 19` 直到实现就绪），拆为 `FR-082`（无参 `harness approve` / `harness preflight` 全局拓扑引导批准与去假阳性全局预检，默认按拓扑层级与文件分批、支持 `--by-unit`）与 `FR-083`（`preview` TTY 默认打开与 `--no-open`、本机回环网页 4 位终端 PIN 顺序确认、只读 harness wait-approve 自动唤醒与 `onApproveComplete` 钩子）；同步经 `CHG-078` 修订 `FR-070` 与 `NFR-001`（允许隔离的本机 `127.0.0.1` 回环审批包引入网络标准库，仍严格禁止外发网络请求）。
- Q: 4 位终端 PIN 与本机回环审批会话的失败与边界策略如何设定？ A: PIN 仅打印在人工交互终端且不落盘，连续输错 5 次立即锁定并退出码 1；服务空闲 15 分钟自动退出；网页审阅期间若磁盘文件改动致批次校验码漂移则服务端拒绝写入并提示刷新重审；传入 `--no-view` 或无法打开浏览器时自动回退终端按序分批交互（`y`/`s`/`q`）。
- Q: 只读唤醒命令 harness wait-approve 与 `onApproveComplete` 钩子的失败与边界策略如何设定？ A: harness wait-approve 严格只读且放行代理后台执行，默认超时 `30m`（支持 `--timeout`），启动时无待批项立即退出码 0 并输出可开工任务与建议 skill；`onApproveComplete` 默认超时 `30s`，失败或超时绝不回滚已写入的 `harness.lock`，仅告警并写事件日志。
- Q: Release 20 未来哪些东西会变化？新增哪些术语？ A: 不新增代码扩展点，外部集成统一经 `harness.json` 的 `onApproveComplete` 声明式配置命令承接；同步登记 `TERM-045`（引导批准）与 `TERM-046`（回环审批会话）。

### 2026-12-17 第 41 轮
- Q: 本次（Release 21）补齐的范围是哪些语言能力？ A: 仅补齐本次提到的 3 项：Rust 与 Swift 的测试有效性检查器 `Inspector`（`test.04`/`test.05`/`test.06`）以及 TypeScript/JavaScript 的单元测试覆盖率采集 `Coverer`（`unit.02`/`unit.03`），归入 Release 21（`FR-084`、`FR-085`，保持 `Current-Release: 20` 直到实现完成）。
- Q: TypeScript/JavaScript 的覆盖率采集应支持哪些测试框架，失败与边界如何处理？ A: 在语言工作目录自动探测 `package.json`（优先 Vitest，其次 Jest），覆盖率与 JUnit 报告写入临时目录不污染正式报告；支持 `tools.typescript.cwd` 子目录与混合语言项目；未探测到受支持框架、缺覆盖率插件或运行失败时报错并给出安装命令与错误输出末尾。
- Q: Rust 源文件中内联 `#[cfg(test)] mod tests` 内的单元测试是否纳入 `test.04`/`test.05`/`test.06`？ A: 支持，同时扫描独立测试文件与 `src/**/*.rs` 内联 `#[cfg(test)]` 块内的测试函数（需同步扩展 `inspectTests`），内联测试按单元测试处理，`#[cfg(test)]` 之外的普通函数不误识别。
- Q: Rust 与 Swift 的 `Inspector` 断言、跳过与 Mock 识别范围如何界定？ A: 按两语言标准生态识别：Rust 认 `assert*`/`debug_assert*`/`assert_matches!`/`#[should_panic]`、`#[ignore]` 与 mock 导入路径；Swift 认 `XCTAssert*`/`XCTFail`/`XCTUnwrap`/`#expect`/`#require`/`Issue.record`、`XCTSkip*`/`@Test(.disabled)` 与 `Mock*` 目标导入；缺断言、恒真断言与相对基线削弱（`test.06`）均生效。
- Q: 未来可能为更多语言或 JS 测试运行器扩展类似能力，是否新增扩展点 NFR？ A: 复用现有语言扩展点 `NFR-006`（`EXT-01`），不新增扩展点 NFR；TypeScript 覆盖率采集内部采用测试运行器分派结构，便于后续平滑接入 Bun 或 `node --test` 等运行器。

### 2026-12-18 第 42 轮
- Q: C# `IF-041 Inspector`（`FR-086`）支持的测试框架与识别范围如何界定？ A: 完整覆盖 xUnit（`[Fact]`/`[Theory]`）、MSTest（`[TestMethod]`/`[DataTestMethod]`）与 NUnit（`[Test]`/`[TestCase]`/`[TestCaseSource]`）三套框架，识别 `Assert.*`/`StringAssert.*`/`CollectionAssert.*`/`Should.*`/`.Should()`/`[ExpectedException]` 断言、`Skip`/`[Ignore]`/`[Explicit]`/`Assert.Skip`/`Assert.Ignore`/`Assert.Inconclusive` 跳过标记，以及 Moq/NSubstitute/FakeItEasy 与 `Mock`/`Mocks` 命名空间导入供 `test.05` 检查。
- Q: Python、Java/Kotlin 与 C/C++ 三门语言 `IF-040 Coverer`（`FR-087`）的工具链探测与隔离策略如何确定？ A: Python 优先 `.venv`/venv、其次 uv/poetry、再回退 PATH 运行 pytest+pytest-cov 并用 `COVERAGE_FILE` 与临时目录隔离；Java 自动探测 Maven（优先 mvnw）与 Gradle（优先 gradlew）并解析 JaCoCo XML 与 JUnit XML；C++ 基于 CMake+CTest 在临时构建目录加 `--coverage` 编译测试，优先 gcovr 回退 lcov，采集后清理临时目录。
- Q: TypeScript Bun 与 `node --test` 运行器（`FR-088`）优先级及 `AC-021-2/B1` 边界用例如何处理？ A: 探测优先级为 Vitest、Jest、Bun（`bun test`）、`node --test`；全部 8 门编程语言齐平后，经 `CHG-082` 将 `FR-021` 的 `AC-021-2/B1` 边界示例从 Python 改为 `protobuf`。
- Q: Release 22 是否新增扩展点 NFR，失败与边界如何统一约束？ A: 不新增扩展点 NFR（复用 `NFR-006`/`EXT-01`）；缺工具、缺插件或缺失有效报告一律返回非 0 并附安装/配置提示与错误输出末尾，且绝不覆写 `.harness/reports/` 正式测试报告。

### 2026-12-18 第 43 轮
- Q: 项目内平滑升级（`harness upgrade`）如何分阶段规划 Release？首期包含哪些能力？ A: 拆为三个滚动版本规划：Release 23（`FR-089`）作为 Phase 1 MVP，交付独立升级清单（.harness/manifest.json）、托管资产四态协调、锁与本地忽略幂等迁移、事务备份回滚、审批不变量守卫，并提前纳入旧二进制版本漂移 Fail-Closed 拦截；Release 24（`FR-090`）交付代理 Hook 键控 JSON 合并与离线 Git 三方合并；Release 25（`FR-091`）交付新二进制温和提示、`--commit` 独立升级提交与历史版本回归夹具；保持 `Current-Release: 22` 直到实现就绪。
- Q: 升级清单存放在哪里，为何不并入 `harness.json` 或 `harness.lock`？ A: 独立存放于入库追踪且受 `gate.protect` 写保护的 .harness/manifest.json；不放 `harness.json` 以避免常规升级触发 `cfg.01` 配置锁变更要求，不放 `harness.lock` 以保持审批信任锚职责单一、降低 PR 冲突与 diff 噪音。
- Q: 托管资产（skill/CI/代理说明）被手动修改过时如何处理？是否允许豁免 `cfg.02`？ A: 升级时通过基线哈希识别双方修改冲突，绝不静默覆盖，默认生成旁路参考文件（.harness-new）并输出差异提示由人核对后显式 `--force-managed` 收敛；不开放 `cfg.02` 豁免开关以防止长期模板漂移削弱治理底线。
- Q: 代理 Hook 配置文件（如 `.claude/settings.json`）如何兼顾用户自定义配置与门禁防篡改？ A: 在 Release 24（`FR-090`）将各代理适配器升级为键控 JSON 合并与切片语义校验，仅增删改并校验 harness 拥有的 hook 条目，完整保留用户自定义 `permissions`/`env`/其他 hook，且文件继续受 `gate.protect` 写保护。
- Q: Release 23–25 未来哪些东西会变化？新增哪些术语？ A: 不新增代码扩展点，代理 Hook 合并随既有 `NFR-007`（`EXT-02`）扩展；同步登记 `TERM-047`（升级清单）与 `TERM-048`（平滑升级）。

### 2026-12-22 第 44 轮
- Q: Release 26 规划哪些问题？ A: 限于任务依赖准入、集成测试旧报告误放行、并发批准丢失与后台等待阻塞批准四项 P0。沿用逐阶段人工批准与提交，规划期间 Current-Release 保持 25。
- Q: 存量项目缺少报告对应的验证输入记录时如何处理？ A: 新旧项目均严格校验，缺证据时阻断验收并给出重跑指引，同步更新 CI 模板。

### 2026-12-23 第 45 轮
- Q: Release 26.1 如何登记？ A: 按 AC-003-5 使用整数批次 27，规划期间 Current-Release 保持 26。FR-096 至 FR-102 补充 FR-092 至 FR-095 的异常路径及兼容边界，保留原 8 条验收标准和 29 个回归用例。完成开发与独立验证后再单独评审切换。
- Q: 旧 CI 固定版本示例如何适用？ A: 自批次 27 起，FR-051 的版本固定和校验规则继续生效。AC-051-1 至 AC-051-3 中 0.2.0 的成功示例限于该版本支持的模板。需要集成入口的模板按 AC-102-2 选择具备该能力的固定版本，保留旧版本拒绝与迁移测试。
- Q: 如何验收修复？ A: 对每个缺陷保留失败复现和修复后回归，覆盖真实 Git 提交及范围检查、进程交错与故障恢复、终端与回环批准、CI 产物传输和新旧项目升级。并发路径加竞态检测，复核 test.02、task.08 与全量检查。测试替身与实际执行分别记录。
- Q: 如何处置设计与演进告警？ A: 同步 MOD-02 的锁版本、批准、命令快照与引导队列契约，收敛批准编排职责。随修复核查 MOD-11 的快照保护与 MOD-13 的模板边界。MOD-05 按规则域、MOD-01 按参数解析与输出职责后续复评，MOD-14 持续观察。复查 doc.05、evo.02、变更频次、文件共现、扇出与拦截原因，不降低阈值或以告警清零为验收条件。

### 2026-12-24 第 46 轮
- Q: Release 26.2 如何登记？ A: 按 AC-003-5 使用批次 28，新增 FR-103 至 FR-106。保留 Release 26 的 29 例和 Release 26.1 的 50 例，分阶段批准并提交需求、设计、任务。Current-Release 保持 26，独立评审通过后另行审批切换。
- Q: 如何判定本轮修复有效？ A: 保留包装脚本退出 7 仍采信旧报告、递归模式漏报和帮助缺项的修复前复现。逐项验证本轮 26 例与前两轮 79 例，运行全量 Go 测试、相关包竞态检测、integration、lint、unit、smoke、test.02、task.08、cfg.02、全量及提交范围检查。Windows 后代进程场景须在原生环境运行，交叉编译单列。区分本地分片模拟和远端实际执行，缺失证据列为未验证。
- Q: 如何处置 9 条告警？ A: 对两条 doc.05，核对 MOD-02 的 IF-038、CLI 帮助与 FLOW-44，核对 MOD-09 的 IF-096、脚本输入、递归路径和分片验收，实质更新相关设计与报告格式。对七条 evo.02，按近 200 次提交的任务共现、文件热点、扇出及近 30 天拦截复评。优先回查 MOD-02 的 lint.01、task.08 及 MOD-11、MOD-13 的 gate.write，区分预期阻断和误报。随本轮修复复评 MOD-01 的参数帮助、MOD-09 的匹配职责，按规则域观察 MOD-05，按语言工具观察 MOD-14。记录处置依据和后续触发条件，不降低阈值，不以告警清零为目标。

### 2026-12-25 第 47 轮
- Q: Release 26.3 如何登记与放行？ A: 按 AC-003-5 使用批次 29，新增 FR-107 至 FR-113。Current-Release 保持 26。T-401 继续 Blocked，T-410 等待其前置，不重开已完成任务。非原生验证可独立推进，Windows 与 WSL 共享检出和原生进程树实测缺一不可。原生证据、前批收尾、本批验收和独立评审通过后，版本切换另行审批。
- Q: 如何证明修复有效？ A: 保留 Release 26.1 与 26.2 基线、复现命令和修复前后结果，历史记录及升级项目须能追溯到真实旧版。按编号核对前面三批 29、50、26 例和本批 42 例，列出平台、报告来源、通过、失败、跳过和未执行。单列远端流水线与本地两平台模拟。运行全量 Go 测试、相关包竞态检测、integration、lint、unit、smoke、test.02、task.08、cfg.02、全量及提交范围检查。跨批次逐例核对不依赖 Current-Release 自动覆盖。
- Q: 如何处理八条 evo.02？ A: 沿用 ADR-059 的近 200 次提交按任务聚合和近 30 天事件口径，复核共现、文件热点、扇出与拦截。MOD-09 随脚本、路径和跨语言输入修复收敛判定，MOD-16 随进程交接与分片恢复修复复评。MOD-02、MOD-05 已达扇出上限 11，控制新增依赖，回查 MOD-02 的 lint.01 与 task.08。MOD-01 核对参数及帮助，MOD-11、MOD-13 回查 gate.write，MOD-13 补真实升级回归，MOD-14 区分测试与生产适配器热点。按模块记录预期拦截、可复现误报、证据不足及复评条件。仅在出现稳定独立文件簇、隐式耦合或依赖将越限时重审边界，不调高阈值或清空事件，复查 doc.05 不回归。

### 2026-12-26 第 48 轮
- Q: Release 26.4（路线图 14 项评审发现）与底座代码精简如何登记？ A: 按 AC-003-5 使用整数批次 30，新增 FR-114 至 FR-119（共 12 条验收标准、36 个验收用例），保持原四批 147 例基线独立可核对，规划与实施期间 Current-Release 保持 26。T-401 继续保留原生 Windows 阻断，T-410、T-431、T-432 维持前置依赖关系。
- Q: nanolize 结果分支（6 个底座能力净减 1,040 行代码）如何合入主线？ A: 登记为 FR-119 并拆分为已批准重构任务，按单次提交不超过 400 行切片且附有效 Task 尾注合入 main，避免裸合并触发 commit.01 与 commit.03，合入后再依次推进 14 项路线图修复。
- Q: 本批 14 项修复与默认耗时治理如何判定有效？ A: 每项 P0、P1、P2 问题先用修复前反例复现，再以同一反例验证阻断或恢复并保留合法场景对照；修复跨进程测试独立完成信号与分项故障注入；收敛集成测试重复构建使干净检出默认入口在 10 分钟预算内完成，不依赖外部 GOFLAGS 延长超时。
- Q: 设计漂移与九条告警如何同步处置？ A: 同步 MOD-11 私有 denialDetail 描述、MOD-02 的 IF-092 契约以及 FLOW-49、FLOW-50 步骤，消除 MOD-02 的 doc.05 过期告警且不扩大模块 Public 导出面；按同一 200 次提交窗口复核八条 evo.02 热点与近 30 天拦截证据，不放宽阈值或清空事件日志。

## 8. 变更日志

| ID | 日期 | 动作 | 对象 | 说明 |
|---|---|---|---|---|
| CHG-001 | 2026-11-25 | 新增 | FR-001..FR-017, NFR-001..NFR-005 | 初始草稿 |
| CHG-002 | 2026-11-25 | 新增 | FR-018 | 接口快照提取（OQ-003） |
| CHG-002 | 2026-11-25 | 修改 | FR-003, FR-009, FR-012, NFR-002 | PRD 可拆分、接口双来源、多代理门禁、三平台与内嵌分发（OQ-001..004, OQ-007） |
| CHG-003 | 2026-11-25 | 修改 | FR-009, FR-013 | CODEOWNERS 生成、git hook + CI（OQ-005, OQ-006） |
| CHG-004 | 2026-11-25 | 新增 | FR-019, FR-020, FR-021, FR-022, FR-023 | 测试 harness：验收用例、集成/单元测试追溯、测试有效性、变异测试 |
| CHG-004 | 2026-11-25 | 修改 | FR-016 | 新增测试 skill |
| CHG-005 | 2026-11-25 | 新增 | FR-024, FR-025, FR-026, FR-027, FR-028, FR-029 | 会话交接、安全边界、依赖闸门、运行与观察、自测与度量、独立评审 |
| CHG-005 | 2026-11-25 | 修改 | NFR-001 | 允许 `harness audit deps` 联网 |
| CHG-006 | 2026-11-25 | 新增 | FR-030, FR-031, FR-032 | 文档引用与过期检查、技术债登记、模块健康报告，替代文档清理代理和质量评级 |
| CHG-007 | 2026-11-25 | 新增 | FR-033, FR-034, FR-035, FR-036, NFR-006, NFR-007 | 可扩展性硬检测（含 harness 自身的两个扩展场景）：扩展场景与扩展点、开闭校验、模块封装、依赖稳定性与扇出 |
| CHG-008 | 2026-11-25 | 新增 | FR-037, FR-038, FR-039, FR-040, FR-041, FR-042, FR-043 | 硬约束补充：人工审批、阶段门禁、完成定义、需求文本质量、配置锁定、抑制注释、CI 集成 |
| CHG-008 | 2026-11-25 | 修改 | FR-006, FR-008, FR-010, FR-011, FR-013, FR-015, FR-025, NFR-001..NFR-007 | NFR 增加 Type 字段；流程与依赖一致、双向依赖、架构变更引用 ADR、任务重叠失败与粒度上限、提交行数上限、WCAG 对比度 |
| CHG-009 | 2026-11-25 | 新增 | FR-044 | 多代理门禁拆为独立需求（Release 3） |
| CHG-009 | 2026-11-25 | 修改 | FR-003, FR-012, 全部需求 | 增加 Release 字段与 Current-Release；AC-012-5 改为适配器接入 |
| CHG-010 | 2026-11-25 | 修改 | Release 1 全部需求、NFR-006、NFR-007 | 补齐 Release 1 验收用例（FR-019）；扩展场景补充 Adds/Allowed-Paths/Closed-Modules 字段；AC-002-1 澄清记录按轮次组织；AC-012-4 连续阻止 3 次后放行 |
| CHG-011 | 2026-11-25 | 新增 | FR-045, FR-046, NFR-008, NFR-009 | 流程阶段定义、项目自定义规则；新增阶段与新增规则两个扩展场景 |
| CHG-011 | 2026-11-25 | 修改 | TERM-017 | 阶段改为可定义、可扩展 |
| CHG-012 | 2026-11-26 | 新增 | TERM-026 | 生成文件 |
| CHG-012 | 2026-11-26 | 修改 | FR-011, FR-013, FR-039 | 任务可关联验收标准，完成定义按关联范围检查；提交范围检查豁免生成文件（第 13 轮） |
| CHG-013 | 2026-11-26 | 修改 | FR-040 | 词表与示例改为代码格式，避免 prd.09 命中需求自身引用的词表；语义不变 |
| CHG-014 | 2026-11-26 | 修改 | FR-005, FR-015 | 用例中引用的禁用别名改为代码格式；AC-015-2 的 `组件文件` 改为 `界面代码文件`，避免与禁用别名冲突；语义不变 |
| CHG-015 | 2026-11-26 | 修改 | NFR-006, NFR-007 | 补上 CHG-010 遗漏的 Adds、Allowed-Paths、Closed-Modules 字段，取值摘自正文；语义不变 |
| CHG-016 | 2026-11-26 | 修改 | TERM-026 | 生成文件包含 `harness init` 写入的 skill（第 15 轮） |
| CHG-016 | 2026-11-26 | 新增 | harness.json | 本仓库执行 `harness init --lang go` 启用 harness（FR-017） |
| CHG-017 | 2026-11-26 | 新增 | TERM-027 | 批准单位 |
| CHG-017 | 2026-11-26 | 新增 | FR-047, FR-048 | 按条目批准，取消流程阶段（第 16 轮，Release 2） |
| CHG-017 | 2026-11-26 | 修改 | FR-046 | 新增 AC-046-7：项目自定义的批准前检查，取代自定义阶段的扩展方式 |
| CHG-018 | 2026-11-26 | 修改 | FR-013 | 新增 AC-013-5：只改产物与锁文件的提交可用 Change 尾注代替 Task 尾注 |
| CHG-019 | 2026-11-26 | 修改 | FR-003 | 新增 AC-003-6：需求取代关系（Replaces / Replaced-By），按 Release 生效 |
| CHG-019 | 2026-11-26 | 修改 | FR-038, FR-045, NFR-008, FR-047, FR-048 | 标注取代关系：FR-047 取代 FR-038、AC-037-3、AC-024-1，FR-048 取代 FR-045、NFR-008 |
| CHG-020 | 2026-11-26 | 新增 | FR-049 | 版本信息（第 18 轮，Release 2） |
| CHG-021 | 2026-11-26 | 新增 | FR-050, FR-051 | 机械改动任务、CI 固定 harness 版本（第 19 轮，Release 2；DEBT-007、DEBT-010） |
| CHG-022 | 2026-11-26 | 修改 | FR-014 | 默认工具、项目覆盖、lint 报告与过期判断、配置文件生成、CI 步骤（第 20 轮） |
| CHG-023 | 2026-11-26 | 新增 | FR-052, FR-053, FR-054 | Release 2 的 Go 接口签名一致、Go 模块依赖约束、声明式自定义规则（第 21 轮） |
| CHG-023 | 2026-11-26 | 修改 | FR-008, FR-009, FR-018, FR-046 | 改为 Release 3，分别取代 FR-053、FR-052、FR-052、FR-054 |
| CHG-023 | 2026-11-26 | 修改 | FR-014 | 只有 Go 配置包在 Release 2 声明 import 语法 |
| CHG-024 | 2026-11-26 | 新增 | FR-055 | 启动与冒烟测试命令（第 22 轮，Release 2） |
| CHG-024 | 2026-11-26 | 修改 | FR-022, FR-026, FR-027, FR-028, FR-032, FR-036, NFR-006 | 改为 Release 3；FR-027 取代 FR-055 |
| CHG-024 | 2026-11-26 | 修改 | FR-021, FR-030, FR-035, FR-042 | 补充用例与边界；覆盖率由 `harness check unit` 写报告、Release 2 只支持 Go；文档引用检查的范围与豁免 |
| CHG-025 | 2026-11-26 | 修改 | harness.json | 声明本仓库的启动命令与冒烟测试命令（AC-055-1） |
| CHG-026 | 2026-11-27 | 修改 | FR-030 | AC-030-1 不检查用例行、字段行与尚未纳入范围的需求，新增 AC-030-1/B3、B4 与 AC-030-2/B1 |
| CHG-026 | 2026-11-27 | 修改 | NFR-001 | AC-N001-1 中尚未实现的子命令名改为引用 FR-026 |
| CHG-026 | 2026-11-27 | 修改 | FR-004 | AC-004-2 的示例编号改为占位写法 FR-n |
| CHG-027 | 2026-11-27 | 修改 | FR-007 | 新增 AC-007-5：Removed 的设计元素、Superseded 的 ADR 与 Done 的任务是历史记录 |
| CHG-027 | 2026-11-27 | 修改 | FR-030 | AC-030-3 在 ADR 与 Done 的任务中只检查编号存在，新增 AC-030-3/B2 |
| CHG-028 | 2026-11-27 | 删除 | IF-015, IF-016 | Breaking: 阶段接口随阶段模块删除（FR-048） |
| CHG-029 | 2026-11-27 | 修改 | FR-007 | AC-007-5：ADR 的 Relates 可引用 Removed 的元素，只要求编号存在；新增 AC-007-5/B3 |
| CHG-030 | 2026-11-28 | 修改 | FR-037 | AC-037-1：批准写入锁文件的单位批准记录，不再改产物的 Status（与 FR-047 一致），只改措辞 |
| CHG-031 | 2026-11-28 | 新增 | FR-056, FR-057, FR-058 | 批准避开正在执行的代理命令、恢复前另存；"未完成"段的边界；门禁的项目根（第 23 轮，DEBT-021、DEBT-020、DEBT-019） |
| CHG-032 | 2026-11-29 | 修改 | FR-025 | AC-025-2：路径形状的 token 不按熵判定，新增 B2、B3、E3（DEBT-014） |
| CHG-032 | 2026-11-29 | 修改 | FR-014 | AC-014-4：`.harness/` 下的文件不检查，新增 B2（DEBT-022） |
| CHG-032 | 2026-11-29 | 修改 | FR-012 | AC-012-2：写入目标无法静态判定时交给命令后比对，新增 B2（DEBT-016） |
| CHG-032 | 2026-11-29 | 修改 | FR-051 | AC-051-2：harness 自身仓库的 CI 构建前打临时发布版本 tag，新增 B2（DEBT-023） |
| CHG-033 | 2026-11-29 | 修改 | FR-013 | AC-013-3：钩子调用不带规则列表的 `harness check pre-commit`，init 替换旧版生成的钩子；新增 N3、B2、B3（DEBT-018） |
| CHG-034 | 2026-11-30 | 修改 | FR-015 | Release 3 调整范围，移到 Release 4 |
| CHG-034 | 2026-11-30 | 修改 | FR-026 | Release 3 调整范围，移到 Release 4 |
| CHG-034 | 2026-11-30 | 修改 | FR-027 | Release 3 调整范围，移到 Release 4 |
| CHG-034 | 2026-11-30 | 修改 | FR-028 | Release 3 调整范围，移到 Release 4 |
| CHG-034 | 2026-11-30 | 修改 | FR-029 | Release 3 调整范围，移到 Release 4 |
| CHG-034 | 2026-11-30 | 修改 | FR-032 | Release 3 调整范围，移到 Release 4 |
| CHG-034 | 2026-11-30 | 修改 | FR-044 | Release 3 调整范围，移到 Release 4 |
| CHG-034 | 2026-11-30 | 修改 | FR-046 | Release 3 调整范围，移到 Release 4 |
| CHG-034 | 2026-11-30 | 修改 | NFR-007 | Release 3 调整范围，移到 Release 4 |
| CHG-035 | 2026-11-30 | 修改 | FR-008 | 补充 Release 3 验收用例 |
| CHG-035 | 2026-11-30 | 修改 | FR-009 | 补充 Release 3 验收用例 |
| CHG-035 | 2026-11-30 | 修改 | FR-018 | 补充 Release 3 验收用例 |
| CHG-035 | 2026-11-30 | 修改 | FR-022 | 补充 Release 3 验收用例 |
| CHG-035 | 2026-11-30 | 修改 | FR-023 | 补充 Release 3 验收用例 |
| CHG-035 | 2026-11-30 | 修改 | FR-036 | 补充 Release 3 验收用例 |
| CHG-035 | 2026-11-30 | 修改 | NFR-006 | 补充 Release 3 验收用例 |
| CHG-035 | 2026-11-30 | 新增 | FR-056 | AC-056-1：Bash 命令失败时同样清除命令前快照，新增 B2（DEBT-024） |
| CHG-035 | 2026-11-30 | 修改 | FR-025 | AC-025-2：仓库中存在的路径不按熵判定，新增 B4 |
| CHG-036 | 2026-11-30 | 修改 | FR-011 | 新增 AC-011-7：未完成任务引用的元素视为计划中，实现类检查暂不报告 |
| CHG-037 | 2026-11-30 | 修改 | IF-007 | Breaking: vcs.Repo 增加 MergeBase 与 DiffFiles，供 test.06 与变异测试取相对基线的改动（T-086） |
| CHG-038 | 2026-12-01 | 修改 | IF-035, IF-040 | Breaking: lang.Analyzer 的 Coverage 移入新接口 Coverer（CovererFor），Resolve 增加所在文件参数 from（T-087） |
| CHG-039 | 2026-12-01 | 修改 | FR-036 | AC-036-2/E1：被依赖的模块入向依赖至少为 1，不稳定度不可能为 1，改为 0.75 |
| CHG-040 | 2026-12-01 | 新增 | IF-042 | 新增 harness codeowners 命令的入口 Codeowners（AC-009-6） |
| CHG-041 | 2026-12-01 | 新增 | IF-041 | 新增测试检查器 Inspector（AC-022-1、AC-022-2），含追踪测试辅助函数的 Helper 与 Calls |
| CHG-042 | 2026-12-01 | 新增 | IF-043 | 新增变异测试入口 Mutation（AC-023-1、AC-023-2），语言配置包增加 Mutation 工具 |
| CHG-043 | 2026-12-02 | 修改 | FR-035 | AC-035-2 的 import 识别改为引用 FR-008，不再限定 Go 代码 |
| CHG-043 | 2026-12-02 | 修改 | AC-052-1, AC-052-2, AC-052-3, AC-052-4, AC-053-1, AC-053-2, AC-053-3 | Release 3 生效后 Go 部分的测试改用取代者的编号：AC-052-1 → AC-009-5，AC-052-2 → AC-018-1、AC-018-2，AC-052-3 → AC-009-4，AC-052-4 → AC-009-1、AC-009-3，AC-053-1 → AC-008-1，AC-053-2 → AC-008-2，AC-053-3 → AC-008-4 |
| CHG-044 | 2026-12-02 | 修改 | FR-014 | AC-014-1 的 import 识别改为引用 FR-008：Release 3 起各语言都提供 import 识别 |
| CHG-045 | 2026-12-02 | 修改 | FR-015 | Release 4 调整范围，移到 Release 5 |
| CHG-045 | 2026-12-02 | 修改 | FR-029 | Release 4 调整范围，移到 Release 5 |
| CHG-045 | 2026-12-02 | 修改 | FR-044 | Release 4 调整范围，移到 Release 5 |
| CHG-045 | 2026-12-02 | 修改 | NFR-007 | Release 4 调整范围，移到 Release 5 |
| CHG-046 | 2026-12-02 | 修改 | FR-026, FR-027, FR-028, FR-032, FR-046 | 第 24 轮澄清：补全验收用例，写明白名单位置、外部命令规则的运行场合与超时、性能阈值的声明与测量、事件日志与首次检查通过率 |
| CHG-047 | 2026-12-02 | 修改 | FR-027 | 补上 FR-055 已有而 FR-027 漏掉的 AC-055-1/E2 与 AC-055-2（冒烟测试的运行与 CI 顺序），取代时不丢失要求 |
| CHG-048 | 2026-12-02 | 新增 | IF-044, IF-045, IF-046, IF-047, IF-048, IF-049, IF-050 | Release 4 新增接口：事件日志 Events、统计 Stats、依赖清单 Manifester、依赖审计 AuditDeps（toolrun 与 app）、性能测量 Perf、项目模型导出 Export（ADR-023 ~ ADR-026） |
| CHG-049 | 2026-12-03 | 修改 | AC-054-1, AC-054-2, AC-054-3, AC-054-4, AC-054-5, AC-055-1, AC-055-2 | Current-Release 改为 4，FR-054、FR-055 由 FR-046、FR-027 取代，测试改用取代者的编号：AC-054-1 → AC-046-1，AC-054-2 → AC-046-3，AC-054-3 → AC-046-4，AC-054-4 → AC-046-5，AC-054-5 → AC-046-7，AC-055-1 → AC-027-1，AC-055-2 → AC-027-4 |
| CHG-049 | 2026-12-03 | 修改 | FR-028 | AC-028-2 的轮转文件写出完整路径 `.harness/events.1.jsonl` |
| CHG-049 | 2026-12-03 | 修改 | FR-046 | AC-046-6 补充 B1：harness 不检测外部命令规则是否联网 |
| CHG-050 | 2026-12-03 | 修改 | FR-028 | AC-028-2 补充 B2：事件日志与新建的 `.harness/.gitignore` 不让新克隆的仓库出现未跟踪文件（v0.4.0 发布时 goreleaser 因此失败） |
| CHG-051 | 2026-12-03 | 修改 | FR-004 | AC-004-3：依赖白名单的规则不参与 `harness lock` 的检查，补充 B2 |
| CHG-051 | 2026-12-03 | 修改 | FR-037 | AC-037-1 的批准范围加入依赖白名单 |
| CHG-051 | 2026-12-03 | 修改 | FR-047 | AC-047-1 补充 N3：依赖白名单正文是批准单位 |
| CHG-052 | 2026-12-03 | 修改 | FR-015 | 移到 Release 6 |
| CHG-052 | 2026-12-03 | 修改 | FR-044 | 补全验收标准与用例：适配器判定、四个事件对齐与差异表、init 生成配置（AC-044-3） |
| CHG-052 | 2026-12-03 | 修改 | NFR-007 | 示例代理定为 Cursor，补充用例 |
| CHG-052 | 2026-12-03 | 修改 | FR-029 | 补全验收标准与用例：评审 skill 只读、新上下文、只输出到对话，implement 建议评审 |
| CHG-052 | 2026-12-03 | 新增 | AC-044-4 | 启用 Codex、Cursor 时分发 skill |
| CHG-053 | 2026-12-04 | 新增 | IF-052 | 新增代理文件登记表 AgentFiles、RegisterAgent、Agents（ADR-027，T-124） |
| CHG-054 | 2026-12-04 | 修改 | IF-019 | Breaking: Adapter 增加 SkillDir，返回代理读取 skill 的目录；Register 同时登记代理文件（ADR-027，T-125） |
| CHG-055 | 2026-12-04 | 修改 | FR-044 | 不再支持 Cursor，只保留 Codex |
| CHG-055 | 2026-12-04 | 修改 | AC-044-1 | 只提供 Codex 适配器，删除 Cursor |
| CHG-055 | 2026-12-04 | 删除 | AC-044-1/E2 | Cursor 不再支持 |
| CHG-055 | 2026-12-04 | 新增 | AC-044-1/E3 | Codex 用 apply_patch 修改锁文件被拒绝 |
| CHG-055 | 2026-12-04 | 修改 | AC-044-2 | Codex 对齐四个门禁事件；删除拿不到写入路径时写入后恢复的替代手段 |
| CHG-055 | 2026-12-04 | 删除 | AC-044-2/N2 | Cursor 不再支持 |
| CHG-055 | 2026-12-04 | 新增 | AC-044-2/N3 | Codex 结束时有失败项被阻断 |
| CHG-055 | 2026-12-04 | 修改 | AC-044-2/B1 | 差异表只列 claudecode、codex |
| CHG-055 | 2026-12-04 | 修改 | AC-044-3 | 只为 Codex 生成 hook 配置 |
| CHG-055 | 2026-12-04 | 修改 | AC-044-3/N1, AC-044-3/E1 | 用例改为 claudecode、codex |
| CHG-055 | 2026-12-04 | 修改 | AC-044-4 | 只为 Codex 分发 skill |
| CHG-055 | 2026-12-04 | 修改 | AC-044-4/N1, AC-044-4/E1, AC-044-4/B1 | 用例改为 Codex |
| CHG-055 | 2026-12-04 | 修改 | NFR-007 | 示例代理改为 Codex，扩展场景说明去掉 Cursor |
| CHG-055 | 2026-12-04 | 修改 | AC-N007-1, AC-N007-1/N1 | 以 Codex 作为示例扩展 |
| CHG-056 | 2026-12-04 | 删除 | AC-044-1/E2, AC-044-2/N2 | 删除 Cursor 的集成测试（用例已由 CHG-055 删除） |
| CHG-056 | 2026-12-04 | 修改 | AC-044-4/B1 | 测试改为只启用 claudecode 时不生成 Codex 的 skill 目录与说明 |
| CHG-056 | 2026-12-04 | 修改 | IF-019 | 删除 cursor 适配器及其单元测试（ADR-028） |
| CHG-056 | 2026-12-04 | 修改 | AC-044-2 | 删除 Verify 写入后比对的集成测试（ADR-028） |
| CHG-057 | 2026-12-04 | 修改 | FR-015 | 补全验收标准与用例：token 文件路径与生成文件、扫描范围与豁免、对比度组合声明；只在存在 token 文件时运行 |
| CHG-057 | 2026-12-04 | 修改 | AC-015-1, AC-015-2, AC-015-3 | 写明文件路径、生成方式、扫描文件类型、豁免与对比度组合的声明方式，补充用例 |
| CHG-057 | 2026-12-04 | 新增 | AC-015-4 | ui skill 与 harness init --ui |
| CHG-057 | 2026-12-04 | 新增 | NFR-010 | 扩展场景：新增一种 token 输出格式 |
| CHG-058 | 2026-12-04 | 修改 | AC-015-4 | 设计规范路径改为纯文本：它是目标项目中由 ui skill 引导编写的文件，不在本仓库中；语义不变 |
| CHG-058 | 2026-12-04 | 修改 | FR-015 | AC-015-4 的设计规范路径改为纯文本，Current-Release 改为 6 |
| CHG-059 | 2026-12-05 | 新增 | AC-012-4/E2 | 项目无法加载时会话结束检查按默认上限计入连续阻止次数，达到上限后放行（DEBT-026） |
| CHG-059 | 2026-12-05 | 新增 | AC-025-1/B2 | 项目无法加载时读取只按默认敏感路径拦截（DEBT-026） |
| CHG-059 | 2026-12-05 | 修改 | FR-012 | AC-012-4 新增用例 E2 |
| CHG-059 | 2026-12-05 | 修改 | FR-025 | AC-025-1 新增用例 B2 |
| CHG-060 | 2026-12-05 | 新增 | FR-059 | Rust 语言支持（Release 7） |
| CHG-060 | 2026-12-05 | 修改 | FR-014 | 默认工具表加入 Rust；AC-014-1 写明 Release 7 起支持 Rust |
| CHG-060 | 2026-12-05 | 修改 | AC-014-1/E1 | 不支持的语言示例从 rust 改为 cobol |
| CHG-060 | 2026-12-05 | 修改 | FR-021 | AC-021-2 写明 Release 7 起覆盖率采集支持 Rust |
| CHG-061 | 2026-12-05 | 修改 | AC-059-4 | 含内联测试模块的源文件仍按源文件处理，单元测试文件改为按 `#![cfg(test)]` 与文件名识别；N2 随之修改 |
| CHG-061 | 2026-12-05 | 新增 | AC-059-4/B2 | 含内联测试模块的源文件参与锚点与依赖检查 |
| CHG-061 | 2026-12-05 | 修改 | FR-059 | AC-059-4 的单元测试识别改为不把含内联测试的源文件当作测试文件 |
| CHG-062 | 2026-12-07 | 修改 | AC-059-1 | CI 测试步骤在没有 cargo 时用 rustup 安装工具链，补装 llvm-tools-preview 并安装 cargo-llvm-cov 的预编译包，不再依赖 CI 环境预装 |
| CHG-062 | 2026-12-07 | 新增 | AC-059-1/N3 | GitLab CI 的测试步骤安装 Rust 工具链与 cargo-llvm-cov |
| CHG-062 | 2026-12-07 | 修改 | FR-059 | AC-059-1 的 CI 测试步骤改为自行准备 Rust 工具链与 cargo-llvm-cov |
| CHG-063 | 2026-12-07 | 新增 | FR-060 | 新仓库的基线：没有提交时 pkg.01、test.06 跳过，init 按远端情况写入 baseline（Release 8） |
| CHG-063 | 2026-12-07 | 新增 | FR-061 | 多语言项目与子工程：tools 增加 test、cwd、runner，按语言分任务的 CI，--lang 分语言报告，Windows 无 sh 时用 cmd /C（Release 8） |
| CHG-063 | 2026-12-07 | 新增 | FR-062 | Swift 语言支持，以 SwiftPM 为准（Release 9） |
| CHG-063 | 2026-12-07 | 新增 | FR-063 | C# 语言支持，含 WinUI 3 的 .xaml（Release 9） |
| CHG-063 | 2026-12-07 | 新增 | FR-064 | 原生 UI 的设计 token：Swift 资源目录、XAML、Compose 输出与深色值，原生源文件的样式扫描（Release 10） |
| CHG-063 | 2026-12-07 | 修改 | FR-014 | 默认工具表加入 Swift、C#；AC-014-1 写明 Release 9 起支持；AC-014-3 指向 AC-061-1 的新字段 |
| CHG-063 | 2026-12-07 | 修改 | FR-021 | AC-021-2 写明 Release 9 起覆盖率采集支持 Swift 与 C# |
| CHG-063 | 2026-12-07 | 修改 | FR-022 | AC-022-3/B1 改为有提交但基线不存在时失败 |
| CHG-063 | 2026-12-07 | 修改 | AC-022-3/B1 | 限定为有提交但基线分支不存在；没有提交时按 AC-060-1 跳过 |
| CHG-063 | 2026-12-07 | 修改 | FR-026 | AC-026-1 的清单文件加入 Cargo.toml、Package.swift、.csproj；AC-026-3 加入 crates.io、NuGet 与 SwiftPM |
| CHG-063 | 2026-12-07 | 修改 | FR-015 | AC-015-2 写明 Release 10 起另扫描原生界面的源文件 |
| CHG-063 | 2026-12-07 | 修改 | NFR-010 | 取消"新增被扫描的文件类型不预留扩展"，改为扫描器登记（AC-064-3） |
| CHG-063 | 2026-12-09 | 新增 | IF-063 | 新增报告视图接口 LintView 与 UnitView，合并分语言与全量报告（ADR-033） |
| CHG-064 | 2026-12-09 | 新增 | AC-062-4/B1 | 补齐 AC-062-4 的边界用例（prd.07 要求每条验收标准至少一个 N 和一个 B 或 E） |
| CHG-064 | 2026-12-09 | 修改 | FR-062 | AC-062-4 新增用例 B1 |
| CHG-064 | 2026-12-09 | 新增 | AC-063-1/B1, AC-063-4/B1, AC-063-6/N1 | 补齐 AC-063-1、AC-063-4、AC-063-6 缺失的边界/正常用例（prd.07） |
| CHG-064 | 2026-12-09 | 修改 | FR-063 | AC-063-1、AC-063-4、AC-063-6 补齐用例 |
| CHG-065 | 2026-12-09 | 新增 | FR-065 | 新增批准链提交门禁（commit.06、task.07 拦截新标 Done）与审批前未来版本 Active 需求用例校验（Release 9；已写用例的未来验收标准校验 N 与 B/E 齐全，0 条用例占位不拒绝） |
| CHG-066 | 2026-12-09 | 新增 | AC-064-2/N1, AC-064-3/N1, AC-064-3/E4 | 补齐 Release 10 FR-064 的正常用例与 C# 原生扫描用例（满足 prd.07 与 AC-065-3） |
| CHG-066 | 2026-12-09 | 修改 | FR-064 | AC-064-2 与 AC-064-3 补齐用例 |
| CHG-067 | 2026-12-09 | 新增 | FR-066 | 经 EXT-02 新增 Antigravity（agy）代理适配器与模板（Release 11） |
| CHG-068 | 2026-12-10 | 修改 | AC-066-1, AC-066-1/N1, AC-066-1/N2 | 实测确认 Antigravity `PreToolUse` 要求必填 `decision` 字段，放行输出由 `{}` 改为 `{"decision":"allow"}` |
| CHG-068 | 2026-12-10 | 修改 | FR-066 | 同步 `AC-066-1` 放行输出约定 |
| CHG-069 | 2026-12-11 | 新增 | FR-067 | 阶段提交门禁与任务提交门禁（Release 12）：上游文档未提交时阻断下游阶段写入，上一任务未提交时阻断开启下一任务 |
| CHG-070 | 2026-12-12 | 新增 | FR-068 | 治理流程防线加固（Release 13）：MOD.Public 导出面守卫（if.05）、防搭便车（task.10）、禁止重开 Done 任务、收窄 planned 豁免、拦截 git hook 绕过、ADR 批准纳入上游链与豁免前提、Change 尾注变更日志联动 |
| CHG-071 | 2026-12-12 | 新增 | AC-068-8, AC-068-9 | 增补 approve.01 忽略历史 Done 任务级联失效告警与 harness approve --cascade 级联批准 |
| CHG-072 | 2026-12-12 | 新增 | FR-069 | 多语言工程治理能力通用化与体验优化（Release 14）：统一文件忽略机制（.gitignore + 语言构建缓存目录）、覆盖率采集与正式报告隔离、测试报告名匹配与集成测试归类下沉语言能力、commit.03 豁免语言依赖锁文件与标准生成标记、smoke 自动管理常驻 start 进程组、secret.entropy 区分代码标识符与值上下文 |
| CHG-073 | 2026-12-12 | 新增 | FR-070 | 批准网页图文评审（Release 15）：新增离线单文件 HTML 图文评审页（架构 C4/SVG 依赖拓扑/接口/流程/扩展点/ADR、任务 DAG、需求变更影响面、UI Token 预览）、`harness approve --view` 联动及产物阶段 skill 自动展示指引 |
| CHG-074 | 2026-12-14 | 新增 | FR-071, FR-072, FR-073 | 第 36 轮澄清（Release 16）：新增质量场景树与架构适应度函数绑定、领域事件与异步流建模及静态治理、演进耦合与模块认知负载观测 |
| CHG-074 | 2026-12-14 | 新增 | TERM-033, TERM-034, TERM-035, TERM-036 | 新增统一语言术语：质量场景（QualityScenario）、适应度函数（FitnessFunction）、领域事件（DomainEvent）、变更共现（TemporalCoupling） |
| CHG-075 | 2026-12-16 | 新增 | FR-074, FR-075 | 第 37 轮澄清（Release 17）：新增批准前只读预检（`harness preflight` 与 `harness approve --dry-run`、8 位批次校验码、门禁拦截），以及长产物归档、锁文件 v3 瘦身与按需上下文提取（`harness archive`、`.harness/approved-texts.json.gz`、`harness shard prd`、`harness index`、`harness context`） |
| CHG-075 | 2026-12-16 | 新增 | TERM-037, TERM-038 | 新增统一语言术语：批准预检（ApprovalPreflight）、产物归档（ArtifactArchive） |
| CHG-076 | 2026-12-16 | 新增 | FR-076, FR-077, FR-078 | 第 38 轮澄清（Release 18）：新增架构演进按规则拦截分布/文件共现剖析与 evolve skill、新工程环境诊断 harness doctor 与 init skill、以及 7 类需求/架构驱动的无用代码候选只读审计 harness prune 与 prune skill |
| CHG-076 | 2026-12-16 | 新增 | TERM-039, TERM-040, TERM-041 | 新增统一语言术语：环境诊断（DoctorCheck）、无用代码审计（PruneAudit）、文件共现剖析（ModuleXRay） |
| CHG-077 | 2026-12-17 | 新增 | FR-079, FR-080, FR-081 | 第 39 轮澄清（Release 19）：新增现有工程渐进式迁移与基线棘轮门禁（migrate scan、baseline freeze/shrink、Clean-as-You-Code 与 migrate skill）、多阶段产物协同（--mode product、export spec、sync spec）及多仓库离线契约联邦与跨仓工作区协调（export --contracts、sync contracts、harness.work.json） |
| CHG-077 | 2026-12-17 | 新增 | TERM-042, TERM-043, TERM-044 | 新增统一语言术语：违规基线（ViolationBaseline）、规格包（SpecBundle）、契约联邦（ContractFederation） |
| CHG-078 | 2026-12-17 | 新增 | FR-082, FR-083 | 第 40 轮澄清（Release 20）：新增全量拓扑引导批准与全局预检（无参 `harness approve` / `harness preflight`、拓扑分批、`--by-unit`、去假阳性预检与跳过传播），以及评审页 TTY 默认打开、受 4 位终端 PIN 保护的本机回环网页按序确认、只读 harness wait-approve 自动唤醒与 `onApproveComplete` 完成钩子 |
| CHG-078 | 2026-12-17 | 新增 | TERM-045, TERM-046 | 新增统一语言术语：引导批准（GuidedApproval）、回环审批会话（LoopbackApprovalSession） |
| CHG-078 | 2026-12-17 | 修改 | FR-070, NFR-001 | 声明 Release 20 起 `harness preview` 在交互终端默认打开并提供 `--no-open`、无参 `harness approve` 支持本机回环 PIN 审批会话，并允许隔离的本机 `127.0.0.1` 回环审批包引入网络标准库（仍严格禁止外发网络请求） |
| CHG-079 | 2026-12-17 | 新增 | FR-084, FR-085 | 第 41 轮澄清（Release 21）：补齐 Rust 与 Swift 测试有效性检查器（含 Rust 内联 `#[cfg(test)]` 测试扫描），以及 TypeScript/JavaScript 单元测试覆盖率采集（自动探测 Vitest/Jest 与临时目录报告隔离） |
| CHG-079 | 2026-12-17 | 修改 | FR-021 | AC-021-2 补充 Release 21 TypeScript/JavaScript 覆盖率说明 |
| CHG-080 | 2026-12-17 | 修改 | FR-021 | 恢复 AC-021-2 原文，Release 21 的 TypeScript/JavaScript 覆盖率采集由 FR-085 独立承载，避免触发历史 ADR 循环引用级联失效 |
| CHG-081 | 2026-12-17 | 修改 | FR-085 | 去掉 AC-085-1 中示意路径 coverage-final.json、package.json、node_modules/.bin 的反引号，避免切换 Current-Release: 21 后触发 doc.02 路径检查 |
| CHG-082 | 2026-12-18 | 新增 | FR-086, FR-087, FR-088 | 第 42 轮澄清（Release 22）：补齐 C# 测试有效性检查器（xUnit/MSTest/NUnit）、Python/Java/C++ 单元测试覆盖率采集（全 8 门编程语言实现 IF-040 与 IF-041 齐平）以及 TypeScript 的 Bun 与 `node --test` 运行器支持 |
| CHG-082 | 2026-12-18 | 修改 | FR-021 | AC-021-2/B1 不支持覆盖率采集的语言边界示例从 Python 改为 protobuf |
| CHG-083 | 2026-12-18 | 修改 | NFR-001, NFR-002, NFR-003, NFR-004, NFR-005 | Release 22 架构演进五源诊断收敛：补齐 NFR-001..NFR-005 的 ISO/IEC 25010 质量属性、三要素质量场景与适应度函数绑定，消除质量场景树全部 Uncategorized 与 unbound 缺口 |
| CHG-084 | 2026-12-18 | 新增 | FR-089, FR-090, FR-091 | 第 43 轮澄清（Release 23–25）：新增项目平滑升级体系，覆盖独立受保护升级清单与托管资产四态协调、幂等状态迁移与事务回滚、旧二进制 Fail-Closed 拦截（FR-089）、代理 Hook 键控合并与离线三方合并（FR-090），以及新二进制温和提示、`--commit` 与历史版本升级回归夹具（FR-091） |
| CHG-084 | 2026-12-18 | 新增 | TERM-047, TERM-048 | 新增统一语言术语：升级清单（UpgradeManifest）、平滑升级（ProjectUpgrade） |
| CHG-085 | 2026-12-22 | 新增 | FR-092, FR-093, FR-094, FR-095 | Release 26 统一前置任务完成校验，拒绝过期或缺证据的集成测试报告，保证并发批准与中断恢复一致，消除只读等待对人工批准的阻塞 |
| CHG-086 | 2026-12-23 | 修改 | T-361 | 按 AC-003-5 将 PRD 头部 Current-Release 从 25 切换到 26。FR-092 至 FR-095 纳入当前验收范围，需求正文及用例不变 |
| CHG-087 | 2026-12-23 | 新增 | FR-096, FR-097, FR-098, FR-099, FR-100, FR-101, FR-102 | Release 26.1（批次 27）补齐任务归档与版本取证、测试输入与运行隔离、批准读写与命令快照、等待身份核验、报告归属及 CI 兼容性验收 |
| CHG-088 | 2026-12-24 | 新增 | FR-103, FR-104, FR-105, FR-106 | Release 26.2（批次 28）补齐包装脚本输入核对、Windows 子进程输出隔离、递归报告匹配和分片汇总使用说明的验收与回归 |
| CHG-089 | 2026-12-25 | 新增 | FR-107, FR-108, FR-109, FR-110, FR-111, FR-112, FR-113 | Release 26.3（批次 29）补齐实际脚本与跨版本证据、路径安全、跨语言输入保护、Windows 中断恢复、命令兼容性、汇总指引升级和门禁拒绝诊断的验收与回归 |
| CHG-090 | 2026-12-26 | 新增 | FR-114, FR-115, FR-116, FR-117, FR-118, FR-119 | Release 26.4（批次 30）融入工作流路线图 14 项评审发现与底座等价精简：scripts-v2 跨版本隔离、实际脚本三路径与解释器选项兼容、强制覆盖重定向与跨语言大小写输入及整组零写入还原、恢复测试时序与默认 10 分钟耗时预算、拒绝日志隐私与分语言归属及万级路径事件容量、升级指引深层语义与设计对齐、6 项底座能力规范切片合入 |
| CHG-091 | 2026-12-29 | 新增 | FR-120 | Release 26.5（批次 31）新增同语言跨平台集成测试证据分片与汇总（`--platform` 与 `platformTests`），支持在共享检出与跨 OS CI 矩阵中按用例合并多平台通过证据且保持输入一致性、失败阻断与反跳过语义 |
| CHG-092 | 2026-12-29 | 修改 | harness.json | 为本仓库 Go 语言启用 `tools.go.platformTests.windows` 补充测试命令，产出原生 Windows 集成证据 `.harness/reports/go-windows.jsonl` 与主平台报告合并 |
| CHG-093 | 2026-12-30 | 修改 | T-432 | 按 AC-003-5 将 PRD 头部 Current-Release 从 26 切换到 31。FR-096 至 FR-120（Release 26.1–26.5 共 166 例，连同 Release 26 29 例共 195 例）纳入当前强制验收范围，需求正文及用例不变 |
