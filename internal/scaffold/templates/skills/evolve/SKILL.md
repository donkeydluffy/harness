---
name: evolve
description: 架构演进：基于 Git 演进事实、文件共现剖析、演进告警、技术债与质量场景树进行只读诊断，产出受保护的演进处方与 ADR。
check: harness check evo arch trace
---

# 架构演进诊断

## 结果契约

- **产出**：基于五源客观事实的《架构演进诊断结论》，以及经人确认后的架构演进提案（`ADR-n`、受影响模块/接口/流程设计与适应度绑定）。
- **完成判据**：每条演进建议均对应可核查的客观事实数值与文件共现证据；对冷模块与样本不足模块明确建议不动；架构改动均经 `harness check evo arch trace` 0 违规、`harness preflight` 0 阻断与 `harness preview --open` 交人工审批。

## 第一步：五源只读诊断（自动执行，不修改文件）

在提出任何重构或拆分建议前，依次采集五类确定性只读事实：

1. **模块演进与规则拦截分布**：运行 `harness stats --evolution --format json`（查看窗口变更频次、隐性/跨 Owner 共现对、`blocksByRule` 按规则编号拆解的近 30 天拦截分布）。
2. **热点模块文件共现剖析（X-Ray）**：对热点候选模块运行 `harness stats --evolution --xray <MOD-n>`，下钻查看文件级变更频次与文件共现簇，定位行为拆分接缝。
3. **演进告警**：运行 `harness check evo`，核对 `evo.01`（隐性/跨 Owner 共现）与 `evo.02`（高认知负载热点）的非阻断告警事实。
4. **技术债分布**：读取 `docs/debt.md` 中 `Open` 状态的 `DEBT-n`，定位按模块集中的结构债务。
5. **质量场景树**：运行 `harness trace --quality`，检查质量属性与适应度函数守护薄弱点。

## 第二步：证据到演进动作的决策矩阵

严格按客观证据选择最小必要演进动作，不输出黑盒综合分：

| 诊断证据 | 推荐演进动作 |
|---|---|
| 两个无静态依赖模块持续隐性共现（`implicit: true`） | 抽取显式 `IF-n` 契约或 `EVT-n` 领域事件，消除隐性耦合 |
| 细碎模块长期高耦合且共同变更 | 评估合并为单一内聚模块，减少跨模块样板与扇出 |
| 跨 `Owner` 共现（`crossOwner: true`）频繁触发协同摩擦 | 重新对齐模块边界与 `Owner` 归属并同步 CODEOWNERS |
| 热点模块在 `--xray` 中呈现多个独立文件共现簇 | 沿行为接缝拆分为多个高内聚模块，收敛 `Fan-Out` 与接口数 |
| **冷模块（低频变更）或有效变更样本不足** | **明确建议不动**：严禁缺乏演进证据的预防性重写或形式化拆分 |

## 第三步：受控演进落地与硬规则

- **防过度重构红线**：冷模块或样本不足（`insufficientReason` 非空）时必须明确建议保持现状、不动架构。
- **大面积文件/import 搬迁**：必须规划为 `Kind: mechanical` 任务（声明 `Rewrite:` 与 `Relates: ADR-n`），避免污染演进统计与触发 400 行提交限制。
- **ADR 与适应度绑定**：每项获人认可的结构演进必须先撰写 `ADR-n`（写清取舍与被否决方案），在受影响 NFR 绑定对应适应度规则，再按 `architect` → `plan` → `implement` 流程推进。
- **人机红线**：代理不得执行 `harness approve`。

## 验证与交接（自动执行）

1. 自动运行 `harness check evo arch trace`，修复全部违规直到 0 违规。
2. 自动运行 `harness preflight docs/architecture/overview.md` 确认 0 阻断违规并记录 8 位批次校验码。
3. 自动运行 `harness preview docs/architecture/overview.md --open` 生成并展示架构与演进叠加图文评审页。
4. 向人汇报五源事实、冷模块不动项、演进 ADR 摘要、8 位批次校验码及精准人工 `harness approve` 命令。
