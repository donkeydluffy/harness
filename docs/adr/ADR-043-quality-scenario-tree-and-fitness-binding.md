# ADR-043 质量场景树与架构适应度函数绑定设计

- Status: Proposed
- Date: 2026-12-14
- Relates: FR-071, MOD-01, MOD-02, MOD-05, MOD-09, MOD-17, MOD-24, IF-069, FLOW-19

## 背景

在 Release 15 及之前，`docs/PRD.md` 中的非功能需求（NFR）仅区分 `Quantitative`、`Constraint` 与 `Scenario` 类型，缺少结构化的质量场景四元组（质量属性、刺激源、环境、响应）与自动化规则绑定字段。架构评审者难以在 `harness trace` 或离线评审页中直观识别每项质量目标究竟由哪条适应度函数持续守护、当前是否通过或仅靠人工豁免。同时，`harness trace --format md` 已被 `AC-007-4` 集成测试锁定精确行结构，且 `.harness/events.jsonl`（`IF-044`）仅记录阻塞规则而不记录 `Warn` 告警和通过规则集合。

## 决策

1. **向后兼容的 NFR 质量场景字段与配置扩展**：
   - 在 `docs/architecture/formats.md` 中为 NFR 增加可选字段 `Attribute`、`Stimulus`、`Environment`、`Response`、`Fitness`，存量未声明这些字段的 NFR 保持 100% 兼容。
   - `Attribute` 内置 7 项默认枚举（`Performance`、`Reliability`、`Security`、`Modifiability`、`Maintainability`、`Usability`、`Portability`），并通过 `harness.json` 的 `quality.attributes` 支持项目追加自定义属性；`quality.requireFitness` 默认 `false`，按项目成熟度渐进开启。
   - 由 `MOD-09 workspace` 统一提供质量场景与隐式适应度绑定（`Measure`+`Threshold` → `perf.01`，`Type: Scenario` → `arch.04`、`arch.05`）及默认分类归组（无 `Attribute` 时 `Scenario` 归 `Modifiability`）的纯解析函数，避免 `MOD-05`、`MOD-02`、`MOD-24` 口径漂移。
2. **三条零外部输入文档规则**：
   - 在 `MOD-05 builtin` 新增 `prd.13`（质量场景四元组完整性与 `Attribute` 枚举）、`qual.01`（`Fitness` 绑定内置规则/前缀/已登记自定义规则/`manual (<原因>)` 有效性）与 `qual.02`（开启 `quality.requireFitness` 时的覆盖校验）；三者均只读产物与配置（`Needs() == 0`），自动纳入 `pre-commit` 与 `harness lock`。
3. **新增窄接口 `IF-069 QualityTree` 与独立 CLI 标志**：
   - 在 `MOD-02 app` 新增 `IF-069 QualityTree(root, format string) ([]byte, error)` 对应 `harness trace --quality [--format md|json]`，保持不带 `--quality` 的 `harness trace` 输出逐字节向后兼容 `AC-007-4`，同时不破坏已锁定的 `IF-022` 签名（零 Breaking CHG）。
4. **基于确定性规则子集执行计算守护状态**：
   - `IF-069` 与 `MOD-24 preview` 均仅对 NFR 显式/隐式绑定的规则子集运行 `engine.Run`（`IF-012`）及对应已登记自定义规则（`MOD-17` `IF-036`），不执行外部工具命令（性能指标直接读取 `.harness/reports/perf.json`），从而在任意仓库确定性得出五类状态（`pass` / `warn` / `fail` / `manual` / `unbound`），满足 `NFR-001`。
   - `MOD-24 preview` 为此新增对 `MOD-04` 与 `MOD-17` 的依赖，`MOD-24` 不稳定度 `I = 0.88` 高于 `MOD-04`（`I = 0.11`）与 `MOD-17`（`I = 0.67`），满足 `deps.05` 稳定方向约束且无环。
5. **被否决的方案**：
   - 直接在 `harness trace --format md` 末尾追加质量场景树：破坏 `AC-007-4/N1` 与 `AC-007-4/N2` 对矩阵行数和 JSON/Markdown 一致性的既有集成测试契约。
   - 从 `.harness/events.jsonl` 推断质量场景最近检查状态：事件日志不记录通过规则与 `Warn` 告警，且新克隆或未跑过全量检查的仓库无事件日志，违背 `NFR-001` 确定性要求。
   - 为质量场景引入代码级扩展点或数值打分：违背 PRD Release 16 不预留代码扩展点及只列客观状态不打分原则。

## 后果

- 存量项目零迁移成本，新旧 NFR 无缝共存；团队可先补齐质量场景与 `Fitness` 绑定，再视成熟度开启 `quality.requireFitness: true`。
- `MOD-02 app` 扇出维持在 `11` 不变；全图无新增 `Exempt-Stability` 豁免。
- `harness trace --quality` 与 `harness preview` 共享同一套解析与规则子集评估口径，线下评审与 CI 检查结论完全一致。
