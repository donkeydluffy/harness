---
name: plan
description: 把已批准的 Harness 需求和设计拆成可独立验证的任务，维护 docs/tasks.md 的范围、覆盖和前置依赖。
check: harness check task
---

# 任务规划

## 结果契约

交付可按依赖顺序开工的任务。每项写明对应验收行为、允许改动的路径、验证方法和前置任务。若只要求讨论拆法，在对话中给出切片与取舍后停止，不运行会写入事件日志的检查。

## 先找缺口

- 从 `harness index` 和 `harness context <实体编号>` 找到目标条目，用 `harness trace --format md` 核实设计覆盖。用 `harness check approve` 和 Git 核对相关需求、设计已获批并已提交。
- **需求或设计不清时登记待澄清项并停止规划**。指出会改变验收结果的具体分歧，按需求阶段登记 `Status: Open` 的 `OQ-n` 与 `Relates`。未授权改 PRD 时给出待登记内容，不替人决定。
- 查 `docs/tasks.md` 和归档中的已有编号与覆盖关系。保留 Done 历史，继续编号，避免重复安排已有任务。

## 按行为切片

先找能从公开入口验证的最小完整行为，把实现与对应测试放在同一任务。只为真实阻塞关系设置依赖。若一次改动超出提交行数上限（默认 400 行，不计产物与生成文件），按下一条可独立验收的行为拆开。

`Scope` 要覆盖实现和测试，并落在关联模块的 Paths 内。跨模块协作写 `Flow: FLOW-n` 并核实流程覆盖这些模块。扩展已有扩展点写 `Extends: EXT-n`，避开封闭模块。

## 任务格式

```markdown
### T-003 离线同步队列
- Status: Todo
- Covers: AC-003-1
- Design: MOD-02, IF-004
- Scope: internal/sync/**
- Depends: T-002

以两个连续入队的修改验证恢复联网后按入队顺序提交。第二条失败时保留该条，再次重试不重复提交第一条。
```

### 特殊任务类型

- **修复已完成需求的缺陷**：在任务中声明 `- Kind: fix`并描述已复现的行为偏差，`Covers` 指向对应需求/验收标准。
- **清理技术债**：在任务说明或字段中引用 `docs/debt.md` 中 `Open` 状态的 `DEBT-n`。
- **跨模块机械改动**：声明 `- Kind: mechanical`、`- Rewrite: <旧前缀> -> <新前缀>`、`- Relates: ADR-n`（此时 `Design` 可为空）。

## 验证与交接

检查当前 Release 的需求覆盖、前置依赖无环且排在前面、范围重叠的未完成任务已显式排序。运行 `harness check task`。修正本轮问题，遇到上游缺口列出受阻任务。通过后汇报首个可开工候选、依赖和文件范围。

运行 `harness preflight` 检查全局队列。遇阻列出单位和原因，未通过不得交批。通过后自动运行 `harness preview docs/tasks.md --open`，打不开浏览器时提供生成路径。按实际批次给出 8 位批次校验码和人工命令 `harness approve`（终端显示 4 位 PIN）。仅批任务列表时改用 `harness preflight docs/tasks.md` 和 `harness approve docs/tasks.md`，勿混用校验码。

代理不得代批或手改批准状态。需接续工作且宿主支持时，后台运行只读的 `harness wait-approve` 等待全队列清零。超时或仍有待批项时报告状态，唤醒后复核批准链和本次授权范围。
