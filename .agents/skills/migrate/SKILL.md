---
name: migrate
description: 将已有代码库逐步纳入 Harness，盘点存量违规、选择纳管范围并收缩历史基线。更新托管模板用 harness upgrade。
check: harness check cfg arch
---

# 老工程渐进式迁移引导

## 结果契约

先给出只读《纳管评估报告》，再按已确认的范围推进。交付时区分已纳管目录、未覆盖目录、仍需修复的违规，以及实际消除的基线条目。

## Phase 0 · 只读盘点

运行 `harness migrate scan --format json`，按语言和规则报告源文件规模、可冻结噪音与不可豁免项。结合目录和构建入口指出首个可独立验证的改造域。仅要求评估时在此结束，未能扫描的范围标明原因。

## Phase 1 · 选择纳管方式

- **绞杀切片**适合能独立构建和验收的业务域。建议由人将目标目录纳入 `sourcePaths`，写明暂时未覆盖的调用方和下一步扩展条件。
- **全仓基线**适合必须立刻保护所有新增改动的项目。先解决不可冻结的阻断。由人在交互终端执行 `harness baseline freeze`，只冻结扫描标明的白名单存量违规。批准、提交、需求、任务和写入门禁等红线不可豁免。

由人确认策略。禁止代理直写 `.harness/baseline.json`、`harness.json` 或锁文件，也不得代为冻结。给出最小配置差异。尚未初始化时先按选定范围完成工程接入。

## Phase 2 · 按域补齐事实

从现有调用方、测试和实际运行结果还原行为，标明未知项，避免把偶然行为写成承诺。依次通过 clarify 或 change 补齐需求，architect 记录边界与接口，plan 拆分任务。各阶段检查后运行 `harness preflight` 和 `harness preview --open`，交由人批准，遵循阶段提交门禁。

## Phase 3 · 消除存量违规

在批准的任务内先写刻画测试再改行为。新增或修改行不得借用旧基线。启用基线且确实消除旧项后运行 `harness baseline shrink`，比较前后指纹，确认只减不增。执行 `harness check cfg arch` 和 `harness check`，报告残余违规及覆盖范围。
