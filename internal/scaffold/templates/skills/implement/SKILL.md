---
name: implement
description: 实现任务：按任务列表逐个实现已批准的任务，直到任务满足完成定义。
check: harness check
---

# 编码实现

## 结果契约

- **产出**：在当前任务 `Scope` 内完成的可运行实现、通过的集成/单元测试与报告（`.harness/reports/`）、同步更新的接口快照与 `docs/progress.md`。
- **完成判据**：任务 `Covers` 涉及的全部验收用例均有通过的集成测试，本轮实跑 `harness check`（含适用的 `lint`/`unit`/`smoke`）0 违规，进度记录已写入 `docs/progress.md`。

## 前置检查（自动执行）

1. 读取 `docs/tasks.md`，确认上一个已完成任务已提交、工作区无该任务范围外的未提交源码改动（遵守任务提交门禁），且同一时间最多只有一个 `InProgress` 任务。
2. 选依赖都已 `Done` 且批准链有效的第一个 `Todo` 任务，把 `Status` 改为 `InProgress`（门禁只允许写入 `InProgress` 任务 `Scope` 内的源码）。
3. 优先运行 `harness index` 与 `harness context <T-n>` 按需提取该任务的最小依赖锥上下文（含直接覆盖的需求、验收用例、关联模块/接口/流程/ADR 与命中术语），替代通读全量 `docs/PRD.md`、`docs/tasks.md` 与 `docs/progress.md`，并结合对应语言的 `docs/lang/<语言>.md`（了解测试报告与格式化/检查命令）。

## 工作流（红-绿-重构）

1. **红灯（Red）**：按 `test` skill 逐条验收用例先写集成测试（走公开入口/真实边界），运行确认因功能未实现而失败；涉及接口或扩展点时同步写 `IF-n` / `EXT-n` 单元测试。
2. **绿灯（Green）**：在 `Scope` 内编写最小清晰实现使测试通过：
   - 对外接口入口函数标注 `// harness:IF-n` 锚点（每接口主入口唯一）。
   - 需要改 `Scope` 外文件时，先停下来更新 `docs/tasks.md` 中该任务的 `Scope` 并说明原因（注意修改任务内容会使该任务批准失效，需人重新执行 `harness approve <T-n>`）。
   - 暂时不修的问题登记到 `docs/debt.md`，代码中 `TODO`、`FIXME` 注释必须在同一行引用 `Open` 的 `DEBT-n` 或未完成的 `T-n`。
3. **重构（Refactor）**：保持绿灯的前提下消除重复、收敛接口边界，确保不引入循环依赖或越权跨模块调用。
4. **遇错排查纪律（先定因再改 + 举一反三）**：
   - 测试或门禁失败时，先用复现步骤和证据定位根因，再动代码；禁止盲试补丁或削弱断言掩盖症状。
   - 修完结构性缺陷后，快速扫一遍同模块同类路径，确认不存在相同隐患。
5. **自动同步确定性产物**：
   - 修改了带 `// harness:IF-n` 锚点的接口签名时，自动运行 `harness snapshot` 更新接口快照。
   - 新增了外部依赖白名单条目时，自动运行 `harness audit deps`。
   - 修改了设计 token 时，自动运行 `harness ui build`。

## 硬规则

- **提交粒度**：每次提交不超过 400 行（不含 `docs/` 与生成文件），只涉及当前任务，提交信息带 `Task: T-n` 尾注；禁止使用 `--no-verify` 绕过 git hook。
- **反空心绿灯**：不靠跳过测试、mock 掉核心逻辑或空断言换取通过。
- **无实跑不宣称**：未在本轮看到测试与 `harness check` 真实输出，不得声称"测试通过"或"检查已过"。

## 完成定义与验证（自动执行）

任务改为 `Done` 前，按序自动执行：

1. 运行测试并把报告写到 `.harness/reports/`（格式见 `docs/lang/<语言>.md`），确认任务 `Covers` 涉及的验收用例全部通过。
2. 自动运行 `harness check lint`、`harness check unit`（如项目启用）、`harness check smoke`（如配置了冒烟命令）与全量 `harness check`，修复全部违规直到 0 违规。
3. 在 `docs/progress.md` 追加记录：
   ```markdown
   ### 2026-02-03 T-003
   - 结论：Done。……
   - 遗留：无。
   ```
   做不到时保持 `InProgress`，在进度记录中写明卡在哪里与已尝试的排查证据。

标为 Done 前建议用 review skill 在新上下文中评审一次改动，按问题清单修改后再标为 Done；不运行评审也可以标为 Done。
