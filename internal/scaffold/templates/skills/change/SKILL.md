---
name: change
description: 在已有 Harness PRD 基线上新增、替换、修改或移除需求，登记 CHG 并定位失效的下游批准。
check: harness check prd
---

# 需求变更

## 结果契约

交付可追溯的 PRD 差异、对应 `CHG-n`、受影响单位和重批范围。仅询问影响时止于分析，不改文件、不更新锁。

## 先核实影响

用 `harness index` 和 `harness context <实体编号>` 找到原条目、分片与相关术语。对照 `harness trace --format md`、关联设计和任务，区分哪些行为改变、哪些调用方需兼容、哪些已完成用例要回归。产品模式没有工程任务时只列规格影响。涉及破坏性修改或多个模块且范围未明确时，汇总取舍一次确认。

## 让日志能还原差异

1. **修改需求、验收标准或验收用例**：
   - 保持编号只增不删：删除需求把 `Status` 改为 `Removed`；删除验收用例在文字前加 `Removed`；被删除编号不得复用。
   - 若新需求取代旧需求，双向填写 `- Replaces:` 与 `- Replaced-By:` 字段，保证互相对应。
2. **登记变更日志**：在 `## 变更日志` 表格追加记录，同一次变更的多行共用同一个 `CHG-n` 编号：
   ```markdown
   | CHG-004 | 2026-02-01 | 修改 | FR-003 | 同步时限从 60 秒改为 30 秒 |
   ```
   - 动作取值：`新增`、`修改`、`删除`，必须与实际差异一致（`Status` 改为 `Removed` 记"删除"，新编号记"新增"）。
   - **破坏性接口变更**：删除接口或修改接口签名时，说明列必须以 `Breaking:` 开头。
   - **配置变更**：若人修改了 `harness.json`，需在变更日志新增对象为 `harness.json` 的 `CHG-n`（或新增 `Relates` 含 `harness.json` 的 `ADR-n`）。

先核对原文、变更后行为、对象编号和日志动作。已锁定条目不得静默修改。保留既有日志与历史编号。PRD 获批并提交后，再按需同步设计和任务，不跨阶段混改。

## 验证与交接

运行 `harness check prd`。仅在检查通过、确认本轮差异及日志完整后运行 `harness lock` 更新基线，失败保留错误并停止。用 `harness check approve` 列出新增或失效单位。更新基线不代表批准。

运行 `harness preflight` 检查全局队列。遇阻列出单位和原因，未通过不得交批。通过后自动运行 `harness preview prd --open`，打不开浏览器时提供生成路径。按实际批次给出 8 位批次校验码和人工命令 `harness approve`（终端显示 4 位 PIN）。仅批需求时改用 `harness preflight prd` 和 `harness approve prd`，勿混用校验码。

代理不得代批或手改批准状态。需接续工作且宿主支持时，后台运行只读的 `harness wait-approve` 等待全队列清零。超时或仍有待批项时报告状态，唤醒后复核批准链和本次授权范围。
