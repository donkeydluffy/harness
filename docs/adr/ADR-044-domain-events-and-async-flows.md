# ADR-044 领域事件建模、异步流语法与独立事件快照边界

- Status: Proposed
- Date: 2026-12-14
- Relates: FR-072, MOD-02, MOD-03, MOD-05, MOD-09, MOD-14, MOD-15, MOD-24, IF-035, IF-039, FLOW-12, FLOW-20

## 背景

在事件驱动架构或模块化单体项目中，模块之间常通过发布/订阅领域事件解耦，发布方并不在代码层面静态 `Depends` 订阅方。现有 `FLOW-n` 仅支持同步调用 `MOD-a -> IF-n`（要求静态 `Depends`），无法刻画异步流、孤儿事件、跨事件异步死循环与事件 Payload 契约漂移。同时，不使用事件驱动的仓库（包括 `harness` 自身）不应受到任何多余文件或告警干扰。

## 决策

1. **可选产物 docs/architecture/events.md 与按需独立快照 docs/architecture/events.txt**：
   - 将领域事件定义为可选架构实体 `EVT-n`（编号格式 `EVT-\d{2,}`），存放于可选产物 docs/architecture/events.md，由 `MOD-03 model`（`IF-001`/`IF-002`）解析、`MOD-09 workspace` 自动加载、`MOD-15 approval` 纳入设计层单位批准与 `harness.lock`。
   - `harness snapshot`（`MOD-02` `IF-039`）仅在项目存在 docs/architecture/events.md 或源码存在 `harness:EVT-n` 锚点时，按事件编号排序写出独立快照文件 docs/architecture/events.txt，并在 `harness.lock` 中以 `snapshot:EVT-n` 记录其哈希；不使用领域事件的项目不生成该文件，也不改动 `docs/architecture/interfaces.txt`。
2. **复用 `IF-035 Analyzer.Anchors` 覆盖 8 种编程语言（零 Breaking CHG）**：
   - 保持 `MOD-14` `IF-035 Analyzer` 接口签名不变，在全部 8 种已注册编程语言（Go、TypeScript/JavaScript、Python、Java/Kotlin、C/C++、Rust、Swift、C#）的 `Anchors` 实现中统一扩展识别 `harness:EVT-n` 锚点。
   - 保持 `IF-n` 锚点既有签名截取行为完全不变；对 `EVT-n` 锚点提取包含完整 Payload 字段定义的规范化类型签名（配对 `{ ... }` 结构体/接口/类/记录/枚举体或 Python 缩进类体），确保修改任意 Payload 字段均能触发 `evt.04` 漂移检测与 `evt.05` `Breaking:` CHG 保护。未来新增语言的事件锚点随 `NFR-006`（`EXT-01`）演进，不新增扩展点。
3. **同步/异步混合 `FLOW-n` 与五条 `evt.*` 静态规则**：
   - 扩展 `FLOW-n` 步骤语法支持 `MOD-a => EVT-n`（发布）与 `EVT-n => MOD-b`（订阅），同步步骤 `->` 继续由 `arch.03` 校验静态 `Depends`，异步步骤 `=>` 由 `evt.02` 校验发布/订阅声明且不要求静态 `Depends`。
   - 在 `MOD-05 builtin` 新增 `evt.01`（结构/模块引用校验与空订阅者孤儿告警）、`evt.02`（异步流发布/订阅一致性）、`evt.03`（基于发布→订阅有向图的跨事件异步逻辑环检测，支持指向有效已批准 ADR 的 `Exempt-Cycle` 豁免）、`evt.04`（源码锚点与快照/设计签名一致，沿用未来版本与计划中豁免）与 `evt.05`（Payload 变更 `Breaking:` CHG 保护与订阅方 `Owner` 通知）。
4. **评审页按需渲染异步视图**：
   - `MOD-24 preview` 仅在项目存在 docs/architecture/events.md 时启用领域事件通道叠加开关与模块发布/订阅清单，并在 `FLOW-n` 垂直生命线时序图中以虚线开放箭头区分异步步骤；无事件文档的项目静默隐藏相关控件。
5. **被否决的方案**：
   - 将 `EVT-n` 快照混排写入 `docs/architecture/interfaces.txt`：概念混杂，增加 `if.*` 与 `evt.*` 规则耦合，并影响现有基于 `interfaces.txt` 的行定位与测试。
   - 在 `MOD-14` 为事件锚点新增独立的 `EventAnalyzer` 接口：需同时修改 8 个语言包接口定义与调用链，而复用 `IF-035 Analyzer.Anchors`（`Decl.ID` 天然区分 `IF-`/`EVT-` 前缀）更符合深模块与最小接口原则。
   - 在 `IF-035` 中对 `EVT-n` 沿用截断至 `{` 的签名规则：会导致 TypeScript `interface`、Rust `struct`、Swift `struct`、C#/Java `record` 等语言修改 Payload 字段时签名不变，无法满足 `AC-072-4/E1`。

## 后果

- 不使用领域事件的仓库零侵入、零多余文件、零告警。
- 8 种语言共享同一套 `IF-035` 契约与 `harness snapshot` 流程，既有接口签名零 Breaking CHG。
- 跨事件异步循环与事件契约破坏性演进可在提交前与 CI 中确定性拦截。
