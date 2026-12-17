---
name: plan
description: 任务规划：把已批准的需求与设计拆成可独立验证的垂直切片任务，写入 docs/tasks.md。
check: harness check task
---

# 任务规划

## 结果契约

- **产出**：更新后的 `docs/tasks.md`，把已批准的当前 Release 需求与设计拆解为粒度适中、依赖无环、范围清晰的任务列表。
- **完成判据**：当前 Release 每条需求均有任务覆盖，每个任务均可拆成单次不超过 400 行的提交且完成后系统保持可用，无模糊占位，且本轮实跑 `harness check task` 0 违规。

## 前置检查（自动执行）

1. 自动运行 `harness check approve`，确认相关 PRD 需求与架构产物均已由人批准。
2. 优先运行 `harness index` 与 `harness context <实体编号>` 按需获取拟拆分需求与模块的最小依赖锥上下文，替代通读全量历史产物。
3. 自动运行 `harness trace --format md`，掌握需求到模块/接口/流程的精确映射。
3. 读取 `docs/tasks.md` 末尾已有任务编号与依赖关系，确认当前无未提交的上游架构改动。

## 硬停条件：需求或设计不清时

**需求或设计不清时登记待澄清项并停止规划**：在 `docs/PRD.md` 中新增 `Status: Open` 的 `OQ-n`，用 `Relates` 写明关联的需求，告诉人需要先澄清需求或修改设计，并重新批准。不要为不清楚的需求生成任务，也不要自行假设答案。

## 拆解原则

- **垂直切片（Tracer Bullets）**：优先按可端到端验证的验收标准/验收用例纵切任务，而非按技术层横切（避免"任务 1 写全部空结构体、任务 2 写全部逻辑、任务 3 补全部测试"）。
- **独立可合入**：每个任务完成后，仓库应处于可编译、测试与检查通过的可用状态，不留下半成品断链。
- **单提交友好**：每个任务的源码改动应控制在单次提交不超过 400 行（不含 `docs/` 与生成文件）；超出时继续拆小并声明 `Depends`。
- **范围收敛**：`Scope` 默认落在单个模块的 `Paths` 内；确需跨模块协作时必须写 `- Flow: FLOW-n` 且涉及模块都在该流程中；扩展已有扩展点时写 `- Extends: EXT-n` 且 `Scope` 不得包含封闭模块。

## 任务格式

```markdown
### T-003 离线同步队列
- Status: Todo
- Covers: AC-003-1
- Design: MOD-02, IF-004
- Scope: internal/sync/**
- Depends: T-002

清晰说明本任务要实现的行为、边界与验证方式（不留 TBD/TODO）。
```

### 特殊任务类型

- **修复已完成需求的缺陷**：在任务中声明 `- Kind: fix`（避免触发 `task.10` 搭便车拦截），`Covers` 指向对应需求/验收标准。
- **清理技术债**：在任务说明或字段中引用 `docs/debt.md` 中 `Open` 状态的 `DEBT-n`。
- **跨模块机械改动**：声明 `- Kind: mechanical`、`- Rewrite: <旧前缀> -> <新前缀>`、`- Relates: ADR-n`（此时 `Design` 可为空）。

## 硬规则

- **覆盖完整**：当前 Release 每条需求（`FR-n` / `NFR-n`）都必须被任务覆盖。
- **依赖无环且有序**：`Depends` 无环，被依赖任务排在前面；两个未完成任务若 `Scope` 重叠，必须在 `Depends` 中显式声明先后。
- **禁止占位符**：任务描述中不得出现 `TBD`、`TODO`、"同上""稍后细化"。
- **人机红线**：代理不得执行 `harness approve` 批准任务。

## 验证与交接（自动执行）

1. 自动运行 `harness check task`，修复全部违规直到 0 违规。
2. 自动运行无参 `harness preflight`（或单目标 `harness preflight docs/tasks.md`）确认全量拓扑队列 0 阻断违规并记录 8 位批次校验码。
3. 自动运行 `harness preview docs/tasks.md --open` 生成并展示任务依赖 DAG 图文评审页（浏览器不可用时给出本地路径）。
4. 汇总新增任务的依赖拓扑顺序、每个任务的 `Covers` 与 `Scope`，附上 8 位批次校验码，推荐人在终端直接执行无参 `harness approve`（自动打开本机回环评审页并用终端 4 位 PIN 按拓扑顺序逐批确认，亦可按需使用 `harness approve docs/tasks.md` 或 `harness approve <T-n>`）。
5. 如宿主支持后台任务，在后台启动只读命令 harness wait-approve 等待人工批完后自动唤醒开始实现（绝不执行 `harness approve`）。
