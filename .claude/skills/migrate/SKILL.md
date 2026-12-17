---
name: migrate
description: 老工程渐进式迁移引导：四阶段可控纳管，先只读存量盘点与人抉择绞杀切片或基线冻结，再增量逆向与单向收缩基线。
check: harness check cfg arch
---

# 老工程渐进式迁移引导

## 结果契约

- **产出**：Phase 0 只读《纳管评估报告》、经人确认的迁移模式方案（绞杀切片 Mode A 或全仓基线冻结 Mode B）、增量逆向补齐的 PRD 与架构产物，以及持续单向收敛的违规基线。
- **完成判据**：代理全程不直写受保护文件（.harness/baseline.json 与 `harness.json`）；仅允许冻结 10 条存量噪音规则且核心红线永不豁免；每次改动的新增修改行零违规，清理旧债后基线条目数单向减少。

## Phase 0：只读存量盘点（自动执行，不修改文件）

1. 自动运行 harness migrate scan --format json（或默认 Markdown），量化当前仓库语言分布、源文件规模以及按规则拆解的存量违规数（明确区分可冻结噪音规则与不可冻结红线规则）。
2. 向人输出《纳管评估报告》，列出语言栈、目录结构、存量可冻结噪音数与必须优先整改的核心红线项，等待人确认进入下一阶段。

## Phase 1：人工抉择迁移策略（Mode A vs Mode B）

结合《纳管评估报告》与团队改造成本，引导人在以下两种模式中选择其一：

- **Mode A（绞杀切片 / Strangler Fig）**：仅将当前拟改造的业务域目录写入 `harness.json` 的 `sourcePaths`，老目录暂不纳入检查，优先保证新改造域 100% 洁净纳管，再逐域扩张。
- **Mode B（全仓基线冻结 / Baseline Ratchet）**：全仓纳入 `sourcePaths`，由人在交互终端运行 harness baseline freeze 将 10 条允许冻结的存量噪音规则（`lint.01`、`deps.03`~`deps.06`、`supp.01`、`ui.01`~`ui.03`、`unit.03`）冻结至 .harness/baseline.json；核心红线规则（`approve.*`、`commit.*`、`if.05`、`prd.*`、`task.*`、`gate.*`）永不冻结。

### 严守写保护红线（`gate.protect`）

- **禁止代理直写受保护文件**：代理严禁直接编辑 .harness/baseline.json、`harness.json` 或锁文件，亦严禁擅自调用 harness baseline freeze 冻结违规；配置调整给出最小 JSON 片段与精确命令由人在终端执行。

## Phase 2：按改造域增量逆向产物

1. 针对本轮拟改造的模块与业务域，先经 `clarify` 逆向整理核心功能需求与验收用例至 `docs/PRD.md`，再经 `architect` 划定模块边界、依赖与 `IF-n` 契约至 `docs/architecture/overview.md` 及模块详细设计。
2. 严格按治理顺序逐阶段经 `harness preflight`、`harness preview --open` 交由人在终端批准并提交（先 PRD、再架构、再任务），不跨阶段混改。

## Phase 3：日常改动与单向基线收缩（Clean-as-You-Code）

1. **先补刻画测试再改旧代码**：修改存量逻辑前先为受影响行为补充刻画测试，防止回归。
2. **新增修改行零豁免**：凡落在当前 `git diff` 新增或修改行号范围内的违规，即使同文件存在已冻结旧债，也必须当场修复，绝不新增基线条目（受单向棘轮规则 `base.01` 硬拦截）。
3. **单向收敛旧债**：每消除一批存量噪音违规后，运行 harness baseline shrink 从 .harness/baseline.json 移除已消除条目（只减不增），并执行 `harness check cfg arch` 与全量 `harness check` 验证 0 违规。
