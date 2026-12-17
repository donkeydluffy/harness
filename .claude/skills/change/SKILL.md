---
name: change
description: 需求变更：修改已有需求、新增或删除需求时使用，保证每处变化都登记在变更日志中。
check: harness check prd
---

# 需求变更

## 结果契约

- **产出**：更新后的 `docs/PRD.md`（含完整 `## 变更日志`）、同步更新的下游设计/任务，以及最新锁文件。
- **完成判据**：每处需求/配置/接口变化均有对应 `CHG-n` 登记且动作与差异一致，本轮实跑 `harness check prd` 0 违规并已自动执行 `harness lock`，并给出清晰的影响面与人工重批命令。

## 前置检查（自动执行）

修改需求前，先执行只读影响扫描：
1. 优先运行 `harness index` 浏览活跃实体摘要，并用 `harness context <实体编号>` 按需提取拟变更需求的最小依赖锥上下文，替代通读全量 `docs/PRD.md`、`docs/tasks.md` 与 `docs/progress.md`。
2. 自动运行 `harness trace --format md`，查出拟变更需求关联的全部模块（`MOD-n`）、接口（`IF-n`）、调用流程（`FLOW-n`）与架构决策（`ADR-n`）。
2. 检查 `docs/tasks.md` 中关联该需求的 `Todo` / `InProgress` / `Done` 任务。
3. 若本次变更影响多个下游模块或涉及破坏性接口修改，先向人汇报影响范围与推荐处理方式，确认后再动笔。

## 工作流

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
3. **检查下游同步需求**：对照第 1 步的 `harness trace --format md` 输出，明确列出受影响的架构产物与任务；若当前阶段允许同步，配合 `architect` / `plan` skill 更新下游（注意阶段提交门禁：PRD 存在未提交改动时需先批准并提交 PRD 再改下游）。

## 硬规则

- **禁止静默修改**：PRD 已锁定后的任何实质改动都必须有 `CHG-n` 记录，否则 `harness check prd` 会对比锁文件拦截。
- **禁止代理批准**：改完 PRD 后原批准自动失效，代理不得执行 `harness approve`。
- **无实跑不宣称**：未在本轮看到 `harness check prd` 与 `harness lock` 退出码为 0，不得宣称变更已完成。

## 验证与交接（自动执行）

1. 自动运行 `harness check prd`，修复全部违规。
2. 检查通过后，**自动运行 `harness lock`** 更新锁文件基线。
3. 自动运行 `harness check approve`，列出本次变更导致失效的全部上游与下游单位。
4. 自动运行无参 `harness preflight`（或单目标 `harness preflight prd` / `--cascade`）确认全量拓扑队列 0 阻断违规并记录 8 位批次校验码。
5. 自动运行 `harness preview prd --open` 生成并展示变更影响面图文评审页（浏览器不可用时给出生成的本地路径）。
6. 告诉人核对 8 位批次校验码并在终端直接执行无参 `harness approve`（自动打开本机回环评审页并用终端 4 位 PIN 按序逐批确认，亦可按需使用 `harness approve prd`、`harness approve <FR-n>` 或 `harness approve --cascade <FR-n>`）。
7. 如宿主支持后台任务，在后台启动只读命令 harness wait-approve 等待人工批完后自动唤醒继续同步下游（绝不执行 `harness approve`）。
