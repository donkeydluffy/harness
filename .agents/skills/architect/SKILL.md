---
name: architect
description: 架构设计：依据已批准的需求，遵循 C4 分层与 SOLID 原则设计模块、接口、调用流程、扩展点与架构决策。
check: harness check arch trace adr term
---

# 架构设计

## 结果契约

- **产出**：决策完备的架构产物（`docs/architecture/overview.md`、模块接口文档、调用流程文档、架构决策 `ADR-n`），以及同步生成的辅助文件（如 CODEOWNERS、依赖审计记录）。
- **完成判据**：当前 Release 每条需求均有设计覆盖，模块依赖无环且符合 C4 分层与 SOLID 原则，所有有取舍的决定已成文为 ADR，无 `TBD`/`TODO` 占位符，且本轮实跑 `harness check arch trace adr term` 0 违规。

## 前置检查（自动执行）

1. 自动运行 `harness check approve`，确认待设计的 PRD 需求已由人批准且无上游未提交阻断。
2. 读取 `docs/PRD.md`（当前 Release 的全部 `FR-n`、`NFR-n`，特别是 `Scenario` 类 NFR 与统一语言表格）。
3. 自动运行 `harness trace --format md`，识别当前尚未被设计覆盖的需求缺口。
4. 若涉及新增第三方依赖，先检查 docs/dependencies.md 现有白名单。

## 设计规范：C4 分层映射

以 C4 模型组织设计，不造额外冗余文档，直接映射到 `harness` 产物：

- **L1 System Context（系统上下文）**：在 `docs/architecture/overview.md` 顶部简述系统边界、外部用户/调用方与外部依赖系统。
- **L2 Container（容器/运行时边界）**：说明进程、服务、存储或单二进制内部运行边界（单二进制 CLI 简述入口与存储边界即可，不为形式主义强拆）。
- **L3 Component（模块层，即 `MOD-n`）**：核心受检层，通过 `MOD-n`、`IF-n`、`FLOW-n`、`EXT-n` 完整刻画模块职责、依赖方向、对外契约、跨模块协作与扩展边界。
- **L4 Code（代码层）**：不手画冗余类图，通过 `IF-n` 首行 `// IF-n` 签名代码块与源码中的 `// harness:IF-n` 锚点保持设计与代码一致。

## 设计原则：深模块 + SOLID 可核查清单

设计每个模块与接口时，逐项自检：

- **深模块（Deep Modules）**：用少量窄接口封装复杂实现，避免只做一层转发的浅包装模块；把接缝放在便于按接口边界测试的位置。
- **S（单一职责 SRP）**：每个 `MOD-n` 只围绕单一变化原因收敛职责；`Covers` 跨越多个无关领域或扇出逼近 `harness.json` 的 `maxFanOut` 时，拆分模块或写 ADR 说明原因。
- **O（开闭原则 OCP）**：每条 `Scenario` 类 NFR 必须落为一个 `EXT-n` 扩展点 + 明确的 `Closed` 封闭模块，新增扩展场景只加允许路径下的实现、不改封闭核心；没有对应扩展场景的扩展点是过度设计。
- **L（里氏替换 LSP）**：凡由多实现共享的 `IF-n` / `EXT-n`，在接口文档中写清前置条件、后置条件、错误语义与幂等/并发契约，确保任意实现可无感替换。
- **I（接口隔离 ISP）**：`IF-n` 按调用方角色保持窄接口、高内聚；`Public` 仅暴露最小稳定面，不把无关方法塞进同一胖接口。
- **D（依赖倒置 DIP）**：高层策略模块不直接依赖低层 IO/存储/外部适配细节，通过 `IF-n` 接口抽象反转依赖；依赖图必须无环，并遵循稳定方向（确需反向依赖时在 `Exempt-Stability` 标注 `MOD-n (ADR-n)` 并写明取舍）。

## 产物格式

- `docs/architecture/overview.md`：
  - 模块 `### MOD-n 名称`，必填字段 `Status`、`Paths`、`Public`、`Depends`、`Interfaces`、`Covers`、`Core`、`Coverage`；按需填 `Owner`（`@user` / `@org/team`）、`Exempt-Stability`、`Domain`（领域代码名，须登记在 PRD 统一语言表格）。
  - 扩展点 `### EXT-01 名称`，必填字段 `Status`、`Interface`、`Paths`、`Closed`、`Relates`（指向 `Scenario` 类 NFR）。
- `docs/architecture/modules/*.md`：接口 `### IF-n 名称`，字段 `Module`、`Covers`（可选 `Domain`），加一个首行为 `// IF-n` 的签名代码块，并写明错误语义与替换契约。
- docs/architecture/flows.md：流程 `### FLOW-n 名称`，字段 `Covers`、`Steps`，步骤写作 `<调用方模块> -> <接口>, <调用方模块> -> <接口>`（如 `MOD-n -> IF-n`），被调用接口须属于调用方自身或其 `Depends` 中的模块。
- `docs/adr/ADR-<n>-<标题>.md`：一文件一条决策，字段 `Status`（`Proposed` / `Accepted` / `Superseded`）、`Relates`，正文含 `## 背景`、`## 决策`（须包含被否决的方案与原因）、`## 后果`。

## 硬规则

- **决策完备，禁止占位**：架构文档与 ADR 中不得留下 `TBD`、`TODO`、"待定""稍后补充"。
- **无孤儿元素**：当前 Release 每条需求至少被一个模块、接口或流程覆盖；未覆盖任何需求的设计元素删掉或补上 `Covers`。
- **取舍必入 ADR**：涉及架构边界、技术选型、依赖豁免或折中的决定必须写成 ADR，写清被否决方案。
- **外部依赖先审计**：引入新第三方依赖时登记到 docs/dependencies.md 并引用对应 ADR。
- **人机红线**：代理不得自行将产物改为 `Approved`，也不得执行 `harness approve`。

## 验证与交接（自动执行）

1. 若修改了模块的 `Owner`，自动运行 `harness codeowners` 同步 CODEOWNERS。
2. 若新增了外部依赖白名单条目，自动运行 `harness audit deps` 完成依赖审计。
3. 自动运行 `harness check arch trace adr term`，修复全部违规直到 0 违规。
4. 自动运行 `harness trace --format md` 核对覆盖矩阵无遗漏。
5. 自动运行 `harness preview docs/architecture/overview.md --open` 生成并展示架构图文评审页（含 C4 分层、模块依赖拓扑、接口、流程、扩展点与 ADR；浏览器不可用时给出本地路径）。
6. 向人汇报模块划分、依赖方向、新增/变更接口与 ADR 要点，并给出精准的人工批准命令（如 `harness approve docs/architecture/overview.md` 或按单位 `harness approve <MOD-n>`，也可加 `--view` 再次打开评审页）。
