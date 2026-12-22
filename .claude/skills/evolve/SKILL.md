---
name: evolve
description: 用 Harness 的 Git 变更历史、共现和质量证据诊断架构热点，判断是否值得拆分、合并或调整边界。
check: harness check evo arch trace
---

# 架构演进诊断

## 结果契约

默认只读，给出“保持现状”或可验证的演进建议。每条附窗口、模块、频次、共现文件、反例和可复查指标。冷模块或样本不足时明确建议不动。只请求诊断时不写 ADR、改代码或启动审批。

## 五类证据

1. 用 `harness stats --evolution --format json` 读取模块变更频次、隐性与跨 Owner 共现对及 `blocksByRule`。区分提交窗口与近 30 天的规则拦截。
2. 对热点候选运行 `harness stats --evolution --xray <MOD-n>`，回查代表性提交，排除机械搬迁或一次批量格式化带来的假关联。
3. 核对 `harness check evo` 的 `evo.01`、`evo.02` 告警。诊断时使用与当前快照匹配的已有输出，或在保留 Git 历史和事件的隔离副本中运行会记录事件的检查。
4. 从 `docs/debt.md` 汇总相关 Open 债务，判断是否反复出现相同的变更原因。
5. 用 `harness trace --quality` 检查质量目标与适应度函数。缺少历史或 `insufficientReason` 非空时列明缺口，不把样本不足解读为稳定。

## 从共现提出可证伪的建议

共现只能提示需要调查的边界。对照保持原状的代价，说明哪个后续变化应变得更局部。

| 诊断证据 | 推荐演进动作 |
|---|---|
| 两个无静态依赖模块持续隐性共现（`implicit: true`） | 抽取显式 `IF-n` 契约或 `EVT-n` 领域事件，消除隐性耦合 |
| 细碎模块长期高耦合且共同变更 | 评估合并为单一内聚模块，减少跨模块样板与扇出 |
| 跨 `Owner` 共现（`crossOwner: true`）频繁触发协同摩擦 | 重新对齐模块边界与 `Owner` 归属并同步 CODEOWNERS |
| 热点模块在 `--xray` 中呈现多个独立文件共现簇 | 沿行为接缝拆分为多个高内聚模块，收敛 `Fan-Out` 与接口数 |
| 冷模块或样本不足 | **明确建议不动**：严禁缺乏演进证据的预防性重写或形式化拆分 |

## 确认演进方向后

经人确认再写 `ADR-n`，记录备选方案、代价、回退方式与验证指标，在受影响 NFR 绑定适应度规则。按 architect、plan、implement 的阶段边界推进。大范围纯路径或导入搬迁单列 `Kind: mechanical` 任务，声明 `Rewrite` 和 `Relates: ADR-n`，与行为修改分开。

运行 `harness check evo arch trace`，分列告警与阻断。产物检查通过后运行 `harness preflight`，确认无阻断再运行 `harness preview docs/architecture/overview.md --open`。交付实际批次校验码与人工命令 `harness approve`，代理不得代批。
