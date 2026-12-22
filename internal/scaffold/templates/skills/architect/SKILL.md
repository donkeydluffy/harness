---
name: architect
description: 把已批准的 Harness 需求落到模块边界、接口契约、调用流程和 ADR。诊断现有架构的演进热点用 evolve。
check: harness check arch trace adr term
---

# 架构设计

## 结果契约

在现有架构文档中补齐目标需求到模块、接口和流程的追溯，给出关键取舍、可测试的契约和未覆盖项。只请求方案比较时说明推荐与代价，到此结束，不运行会记录事件或写入产物的命令。

## 从场景确定边界

用 `harness index`、`harness context <实体编号>` 和 `harness trace --format md` 对照当前 Release 的覆盖缺口。用 `harness check approve` 核实目标需求的批准链，另查 Git 中未提交的 PRD。上游仍在变动时先处理阻断。

沿一条关键场景追踪调用方、状态归属、失败恢复和外部依赖。比较沿用现有模块与新增边界的代价。优先让窄接口封装完整行为，能从调用方测试它。若移除某层只少了一次转发，重新审视该层的职责。

## C4 视角与依赖层级

- C4-1（L1 System Context）在 `docs/architecture/overview.md` 说明用户、系统边界和外部系统。
- C4-2（L2 Container）标出进程、服务和存储。单进程应用说明运行边界即可。
- C4-3（L3 Component）以模块和场景时序图核对职责、依赖方向与扩展点。
- C4-4（L4 Code）将设计签名与实现阶段的 `// harness:IF-n` 锚点对应。

Tier 描述内部依赖方向。沿用项目分层并写出可检查的准入条件。例如 Tier 4 入口层 Fan-In = 0，Tier 3 编排用例，Tier 2 封装业务能力，Tier 1 加载输入，Tier 0 基础层 Fan-Out = 0。按实际边界裁剪，核对依赖无环、稳定方向和 `stability.maxFanOut`。

## 用 SOLID 复核契约

- 单一职责与接口隔离。模块围绕同一变化原因，按调用方角色限定公开面。
- 开闭原则。已确认的 Scenario NFR 才建立扩展点，写清允许路径与封闭模块。
- 里氏替换。共享接口的实现应遵守相同的前置条件、结果、错误与适用的幂等或并发约束。
- 依赖倒置。高层策略通过契约使用外部适配器。确需放宽稳定性约束时在 `Exempt-Stability` 引用 `MOD-n (ADR-n)`。

## 产物格式

- `docs/architecture/overview.md`：
  - 模块 `### MOD-n 名称`，必填字段 `Status`、`Paths`、`Public`、`Depends`、`Interfaces`、`Covers`、`Core`、`Coverage`；按需填 `Owner`（`@user` / `@org/team`）、`Exempt-Stability`、`Domain`（领域代码名，须登记在 PRD 统一语言表格）。
  - 扩展点 `### EXT-01 名称`，必填字段 `Status`、`Interface`、`Paths`、`Closed`、`Relates`（指向 `Scenario` 类 NFR）。
- `docs/architecture/modules/*.md`：
  - 开头须明确写出**职责范围**与**非职责边界**（说明本模块只负责什么、明确不负责什么以及归哪一模块负责），便于在 C4-3 模块聚焦视图直接审查边界是否越界。
  - 接口 `### IF-n 名称`，字段 `Module`、`Covers`（可选 `Domain`），先用一句话说明接口语义与调用场景，再附首行为 `// IF-n` 的签名代码块，并写明错误语义与替换契约；当本模块依赖下游模块时，写清调用了下游哪些 `IF-n` 及原因。
- docs/architecture/flows.md：流程 `### FLOW-n 名称`，字段 `Covers`、`Steps`，步骤写作 `<调用方模块> -> <接口>, <调用方模块> -> <接口>`（如 `MOD-n -> IF-n`），被调用接口须属于调用方自身或其 `Depends` 中的模块。**凡在 PRD 中带场景脉络或涉及跨模块协作的关键 `FR-n`，均须编写对应 `FLOW-n` 并在 `Covers` 中关联该需求**，供 `harness preview` 自动渲染 UML 垂直生命线时序图。
- `docs/adr/ADR-<n>-<标题>.md`：一文件一条决策，字段 `Status`（`Proposed` / `Accepted` / `Superseded`）、`Relates`，正文含 `## 背景`、`## 决策`（须包含被否决的方案与原因）、`## 后果`。

## 验证与交接

模块增删、允许依赖或扩展点变化要有同一提交中关联的 ADR。变更 Owner 时运行 `harness codeowners`。新增第三方依赖先查白名单，在 docs/dependencies.md 登记并关联 ADR，具备联网授权时运行 `harness audit deps`。

运行 `harness check arch trace adr term`，再用 `harness trace --format md` 核对当前 Release 覆盖，报告遗留阻断。检查通过后运行 `harness preflight` 检查全局队列。遇阻列出单位和原因，未通过不得交批。通过后自动运行 `harness preview docs/architecture/overview.md --open`，打不开浏览器时提供生成路径。按实际批次给出 8 位批次校验码和人工命令 `harness approve`（终端显示 4 位 PIN）。仅批架构概览时改用 `harness preflight docs/architecture/overview.md` 和 `harness approve docs/architecture/overview.md`，勿混用校验码。

代理不得代批或手改批准状态。需接续工作且宿主支持时，后台运行只读的 `harness wait-approve` 等待全队列清零。超时或仍有待批项时报告状态，唤醒后复核批准链和本次授权范围。
