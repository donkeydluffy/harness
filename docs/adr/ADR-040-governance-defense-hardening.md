# ADR-040 治理流程防线加固

- Status: Proposed
- Relates: FR-068, FR-011, FR-012, FR-013, FR-025, FR-047, MOD-01, MOD-02, MOD-05, MOD-09, MOD-11, MOD-14, MOD-15, IF-014, IF-017, IF-024, IF-027, IF-029, IF-064

## 背景

在全流程审计中发现 7 处可绕过或削弱治理防线的薄弱点：

1. **跳过设计直接扩充模块公开导出面**：现有 `if.01`~`if.04` 只校验已有 `IF-n` 锚点，若某任务在 `MOD.Public` 路径下新增不带 `harness:IF-n` 锚点的公开导出，`if.*` 不会阻断。
2. **复用已满足需求搭便车**：新建普通任务只需在 `Covers` 填上历史已由 `Done` 任务满足的需求编号，即可绕过“改需求 → 审设计 → 拆任务”的流程。
3. **重开已提交的 `Done` 任务**：把 `HEAD` 中已为 `Done` 的任务改回 `InProgress` 即可复用旧任务范围继续写代码。
4. **`planned()` 豁免过宽**：新建 `Todo` 任务只要引用已有 `IF-n` 或已由 `Done` 任务覆盖的用例，就可能让原本受保护的接口或用例重新进入 `planned` 跳过列表。
5. **绕过本地 git 钩子**：`gate.command` 默认危险命令未拦截 `git commit --no-verify` / `-n` / `git -c core.hooksPath=...`。
6. **ADR 审批与豁免脱节**：任务 `Relates` 与模块 `Exempt-Stability` 引用的 ADR 未纳入上游批准链，且 `pkg.01`、`deps.05`、`if.04`、`cfg.01`、`adr.03`、`task.09` 仅检查 ADR 是否存在而未校验其是否已有效批准。
7. **`Change: CHG-n` 可复用历史编号修改 PRD**：修改 `docs/PRD.md` 时只需在提交尾注写上历史已提交的 `Change: CHG-001`，即可绕过变更日志联动校验。

## 决策

- **H-1 公开导出面守卫（MOD-14 `IF-064 Exporter` + MOD-05 `if.05`）**：
  - 将各语言识别公开导出与锚点的语法细节完全封装在 `MOD-14` 的可选接口 `IF-064 Exporter` 中，不向 `MOD-05` 扩散。
  - `if.05` 在 git 仓库中对比 `HEAD` 增量检查模块 `Public` 路径下新增的导出（存量导出不受影响）：当前 `InProgress` 或本次提交任务为 `Kind: fix` 时禁止新增任何公开导出；普通任务新增公开导出必须带有效 `harness:IF-n` 锚点。
- **H-2 防搭便车（MOD-05 `task.10` + MOD-02 `approve` 提示）**：
  - `task.10` 对非 `Done` 且未声明 `Kind: fix` / `Kind: mechanical`、未引用 `Open` 技术债的任务，检查其 `Covers` 是否全部已被现有 `Done` 任务覆盖且需求内容哈希相对覆盖它的 `Done` 任务批准时未变化；全部重复且未变更时拒绝。
  - `harness approve` 展示待批准任务时，对已被 `Done` 任务覆盖的 `Covers` 项输出显式提示。
- **H-3 禁止重开 `HEAD` `Done` 任务（MOD-11 `gate.write` + MOD-05 `task.07` / `commit.06`）**：
  - 对照 `HEAD` 中的 `docs/tasks.md`，凡在 `HEAD` 已为 `Done` 的任务在工作区被改为非 `Done`（`InProgress` 或 `Todo`），分别在写入门禁、静态规则与提交门禁三层拦截。
- **H-4 收窄 `planned()`（MOD-05 `util.go`）**：
  - 已被已有 `Done` 任务覆盖的用例不再因新 `Todo` 任务引用而计入计划中豁免；在 `HEAD` 源码中已存在锚点的接口同样不再因新 `Todo` 任务引用而跳过 `if.01`。
- **H-5 拦截绕过 git 钩子（MOD-09 默认配置 + MOD-11 `gate.command`）**：
  - `DefaultConfig().DangerousCommands` 增加拦截项，同时 `gate.command` 通过 shell AST 参数词法解析（`mvdan.cc/sh`）识别 `git commit` 的 `--no-verify`、`-n`（含合并短选项如 `-an`）及 `git -c core.hooksPath=...`，跳过 `-m` 等提交消息参数值以避免误报。
- **M-1 ADR 批准纳入上游链与豁免前提（MOD-15 `approval` + MOD-05 规则）**：
  - `approval.Units` 将 `Task.Relates` 中的 ADR 与 `MOD.Exempt-Stability` 中的 ADR 纳入对应单位的 `Upstream`。
  - 第 2 版锁文件启用时，`pkg.01`、`deps.05`、`if.04`、`cfg.01`、`adr.03`、`task.09` 通过统一辅助函数校验豁免引用的 ADR 处于有效批准状态；第 1 版锁文件或无锁文件项目保持向后兼容。
- **M-2 `Change: CHG-n` 变更日志联动（MOD-05 `commit.01`）**：
  - 当提交存在父提交且本次提交修改了 `docs/PRD.md` 或 `docs/prd/**` 时，`commit.01` 校验 `Change: CHG-n` 对应条目在本次提交相对父提交的 PRD 变更日志中实际新增或修改；仅修改架构、任务或 `harness.lock` 的提交沿用对应 `Change: CHG-n` 时放行。
- **告警收敛与级联批准（AC-068-8、AC-068-9，MOD-01 / MOD-02 / MOD-05 / MOD-15）**：
  - `approve.01`（实现 `Needs() InputGit`）在第 2 版锁文件下与 `task.07`（AC-065-2/B1）对齐：对状态为 `Done`（在 git 仓库中且 `HEAD` 已为 `Done`）、曾获批准且自身内容未变化（`!contains(st.Cause, id)`）的历史任务，不再输出上游演进导致的级联失效告警；未批准、自身变化及非 `Done` 任务照常告警。
  - `MOD-15` 新增 `CascadePendingIn(s, target)`：从 `target` 出发反向遍历 `Unit.Upstream` 依赖图，收集 `target` 自身（若非 Approved）及所有直接或传递依赖它的非 Approved 下游单位，按先上游后下游的拓扑顺序返回；`MOD-02` 新增 `ApproveCascade(root, target, t)` 复用 `unitViolations` 与单次终端确认完成批量批准；`MOD-01` 的 `harness approve` 支持 `--cascade` 标志。

被否决的方案：

- 在 `MOD-05` 用正则直接扫描各语言的导出声明：违背语言能力收敛到 `MOD-14` 的原则（EXT-01）。
- 对所有 `Change: CHG-n` 提交一律要求修改 `docs/PRD.md`：会与分阶段提交冲突（架构阶段与任务规划阶段提交只改架构/任务而不改 PRD，需沿用同一 `CHG-n`）。

## 后果

- 新增接口 `IF-064 Exporter` 与两条内置规则 `if.05`、`task.10`，不新增模块间依赖。
- 存量代码与第 1 版锁文件项目完全向后兼容。
