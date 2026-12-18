# 归档任务 Release 20

- Status: Approved

### T-290 实现 MOD-15 全量拓扑引导批准队列规划与成环检测（IF-085 PlanPending）
- Status: Done
- Covers: AC-082-1
- Design: MOD-15, IF-085, IF-072, FLOW-30, ADR-050
- Scope: internal/approval/plan.go, internal/approval/plan_test.go
- Depends:

在 `internal/approval/` 新增 plan.go 实现纯只读 `IF-085`（`// harness:IF-085`）`Plan(s *workspace.Snapshot, byUnit bool) (ApprovalPlan, error)`：扫描全项目未批准与批准失效单位（沿用 `approve.01` 约定忽略历史 `Done` 任务因上游演进引起的级联失效），执行全局 Kahn 拓扑排序并检测上游引用环（成环时返回确定性成环单位列表 `Cycle` 且 `Batches` 为空）；默认按 `(拓扑层, 文件)` 聚类为有序 `PlanBatch`（遇跨文件依赖交错时自动拆分为前后批次确保批内及批间零上游缺口），`byUnit` 为真时按拓扑序逐单位独立成批；每批经 `IF-072 BatchDigest` 计算 8 位防漂移校验码、记录前置批次依赖 `DependsOn` 并经 `HydratePending` 按需回填旧正文；新增 plan_test.go 覆盖多文件拓扑、跨文件交错拆分、`--by-unit`、历史 `Done` 任务过滤与引用环检测单元测试。

### T-291 扩展 MOD-09 配置支持可选 onApproveComplete 完成钩子（IF-010）
- Status: Done
- Covers: AC-083-3
- Design: MOD-09, IF-010, ADR-050
- Scope: internal/workspace/workspace.go, internal/workspace/workspace_test.go
- Depends:

在 `internal/workspace/workspace.go` 的 `Config` 结构体追加可选字段 `OnApproveComplete string`（`json:"onApproveComplete,omitempty"`），保持未声明该字段的既有 `harness.json` 默认空字符串且完全兼容；在 `internal/workspace/workspace_test.go` 补充配置解析与默认值单元测试。

### T-292 扩展 MOD-19 事件日志结构支持 approve_complete 计数（IF-044）
- Status: Done
- Covers: AC-083-3
- Design: MOD-19, IF-044, FLOW-31, ADR-050
- Scope: internal/metrics/metrics.go, internal/metrics/events_test.go
- Depends:

在 `internal/metrics/metrics.go` 的 `Event` 结构体非破坏追加可选 JSON 字段 `Approved`、`Skipped`、`Remaining`（均带 `omitempty`），供 `approve_complete` 事件与完成钩子失败告警记录；在 `internal/metrics/events_test.go` 补充 `approve_complete` 事件追加与读取往返测试，确认不破坏既有事件日志字段与轮转行为。

### T-293 更新 MOD-11 门禁命令判定（拦截无参 approve、放行只读 wait-approve）
- Status: Done
- Covers: AC-082-3, AC-083-3
- Design: MOD-11, IF-017, ADR-050
- Scope: internal/gate/command.go, internal/gate/command_test.go
- Depends:

在 `internal/gate/command.go` 核验并完善 `harness approve` 拦截判定：无目标参数的 `harness approve`（含 `--by-unit`、`--no-view` 等参数且不含 `--dry-run`）一律拒绝并提示改用只读 `harness preflight` 或交由人在终端执行，同时显式放行只读等待命令 harness wait-approve（允许代理后台挂起等待批准完成）；在 `internal/gate/command_test.go` 补充无参 `approve` 拦截与只读 wait-approve 放行单元测试。

### T-294 实现 MOD-02 全局试算预检与有状态引导批准会话（IF-086）
- Status: Done
- Covers: AC-082-1, AC-082-2, AC-082-3
- Design: MOD-02, IF-086, IF-085, IF-072, FLOW-30, ADR-050
- Scope: internal/app/guided.go, internal/app/guided_integration_test.go
- Depends: T-290, T-291

在 `internal/app/` 新增 guided.go 实现 `IF-086`（`// harness:IF-086`）的 `PreflightAll(root, byUnit)`、`FormatGuidedPreflightText`、`NewGuidedSession(root, byUnit, identity)` 与 `ApproveGuided(root, byUnit, t)`：全局预检将完整拓扑待批队列一次性写入 `provisionalSnapshot` 试算全部批准前规则（文档规则、`AC-065-3`、`AC-046-7` 与复用提示），消除前置未批上游引发的假性 `approve.01` 报错并一次性暴露全部真实阻断违规与成环引用；`GuidedSession` 暴露 `Batches()`、`CurrentIndex()`、`ApproveCurrent(expectedDigest)`（现场重载快照、按 `AC-056-1` 等待活跃代理命令、核验 `BatchDigest` 防 TOCTOU 漂移并立即写锁文件 v3 与正文快照）、`SkipCurrent()`（沿 `DependsOn` 级联跳过下游依赖批次并写明上游编号）及 `Summary()`；`ApproveGuided` 通过可选 `ChoiceTerminal` 支持终端 `y`/`s`/`q` 交互（向后兼容原 `Terminal`）；新增 guided_integration_test.go 覆盖全局去假阳性预检、违规前置阻断、逐批落盘、`q` 中断保留与跳过级联传播。

### T-295 实现 MOD-02 只读等待唤醒（WaitApprove）并更新 NFR-001 回环静态检查
- Status: Done
- Covers: AC-083-3
- Design: MOD-02, IF-086, FLOW-31, ADR-050
- Scope: internal/app/wait_approve.go, internal/app/wait_approve_integration_test.go, internal/app/determinism_integration_test.go
- Depends: T-294

在 `internal/app/` 新增 wait_approve.go 实现严格只读的 `WaitApprove(ctx, root, timeout)` 与 `FormatWaitApproveText`：调用 `IF-085 Plan` 与 `IF-028 Summarize`，启动时已无待批项则立即返回 `Completed: true` 及可开工任务与下一步建议 skill；存在待批项时按可配置轮询间隔监听直至全部待批清零后返回，超时返回 `ErrWaitTimeout` 并附剩余待批摘要，绝不写任何文件；同步按 `NFR-001` 与 `ADR-050` 更新 `internal/app/determinism_integration_test.go` 的 `TestCheck_AC_N001_1_E1`，除 `internal/audit` 外仅放行 `internal/preview` 引入网络标准库且静态断言 `internal/preview` 严禁包含任何外发客户端调用（`http.Get`/`http.Post`/`http.DefaultClient`/`http.Client`/`net.Dial`）；新增 wait_approve_integration_test.go 覆盖即刻返回、异步落盘唤醒与超时场景。

### T-296 实现 MOD-24 本机 127.0.0.1 回环 4 位 PIN 审批会话服务端（IF-087）
- Status: Done
- Covers: AC-083-2
- Design: MOD-24, IF-087, IF-072, FLOW-31, ADR-050
- Scope: internal/preview/server.go, internal/preview/server_test.go
- Depends: T-295

在 `internal/preview/` 新增 server.go 实现 `IF-087`（`// harness:IF-087`）`ServeApproval(root, ctrl, opt)`：仅监听本机回环 `127.0.0.1:0`（零外发网络调用），使用 `crypto/rand` 在内存生成 256 位十六进制访问令牌与 4 位数字一次性 PIN 码（PIN 仅通过 `opt.Notify` 打印到人工交互终端，绝不落盘或写入 HTML）；若 `opt.OpenBrowser` 为真则打开带 `#token=<令牌>` 的回环地址，打开失败立即关闭监听并返回 `ErrOpenBrowser`；提供 `/api/state`、`/api/unlock`（校验令牌与 4 位 PIN，连续输错 5 次立即锁定并终止服务返回错误）、`/api/approve`（校验令牌、已解锁状态、仅限首位批次且携带当前 `BatchDigest`，漂移返回 409、未授权返回 403）与 `/api/skip`（仅限首位批次，调用 `ctrl.SkipCurrent()`）；支持空闲超时（默认 15 分钟）自动关闭与全部处理完毕自动退出；新增 server_test.go 覆盖令牌校验、PIN 5 次错锁、顺序锁、漂移拒绝、跳过传播、空闲超时与浏览器打开失败回退。

### T-297 在 MOD-24 图文评审页模板集成回环顺序审批面板与 4 位 PIN 解锁界面
- Status: Done
- Covers: AC-083-2
- Design: MOD-24, IF-087, IF-068, ADR-050
- Scope: internal/preview/template.html, internal/preview/preview.js, internal/preview/server.go, internal/preview/server_test.go
- Depends: T-296

在 `internal/preview/template.html` 与 `internal/preview/preview.js` 增加回环审批面板与 4 位 PIN 解锁弹窗（样式 100% 引用 `design/tokens.json` 语义 token，保障 `harness check ui` 0 违规）：纯静态 `harness preview` 生成的 HTML 保持只读模式不渲染交互按钮；由 `ServeApproval` 提供的回环页读取 URL `location.hash` 中的 `#token=`，展示全局拓扑批次队列、当前批次差异与 8 位校验码，经 4 位 PIN 解锁后仅激活当前首位批次的「批准」与「跳过」操作并实时同步服务端状态与跳过标记；补充 server_test.go 断言回环页面 HTML 不含内存令牌与 PIN 明文且静态预览页无写操作控件。

### T-298 更新 MOD-13 产物阶段 skill 模板衔接全局预检与后台等待唤醒
- Status: Done
- Covers: AC-083-3
- Design: MOD-13, IF-020, ADR-050
- Scope: internal/scaffold/templates/skills/**, internal/scaffold/skills_integration_test.go
- Depends: T-293

更新 `internal/scaffold/templates/skills/` 下的 `clarify`、`change`、`architect`、`plan` 四个产物阶段 skill 模板：在验证与交接步骤中引导代理先运行无参 `harness preflight` 确认全量 0 违规，提示人直接在终端执行无参 `harness approve`（自动打开本机回环评审页并用终端 4 位 PIN 按序确认），并引导代理在后台启动只读等待命令等待人工批完自动续跑（避免在未注册子命令前使用反引号引发 `doc.03`）；在 `internal/scaffold/skills_integration_test.go` 补充 `AC-083-3` 静态测试验证四份模板均包含全局预检与等待唤醒指引。

### T-299 接入 MOD-01 引导批准、preview TTY 默认打开、回环 PIN 会话、wait-approve 与完成钩子
- Status: Done
- Covers: AC-082-1, AC-082-2, AC-082-3, AC-083-1, AC-083-2, AC-083-3
- Design: MOD-01, IF-068, IF-086, IF-087, IF-044, IF-061, FLOW-30, FLOW-31, ADR-050
- Scope: internal/cli/cli.go, internal/cli/preflight.go, internal/cli/preview.go, internal/cli/terminal.go, internal/cli/approve_guided.go
- Depends: T-292, T-295, T-297, T-298

在 `internal/cli/` 新增 approve_guided.go 并更新 cli.go、preflight.go、preview.go、terminal.go：（1）无参 `harness preflight [--by-unit] [--json]` 路由至 `app.PreflightAll`（无参搭配 `--cascade` 返回退出码 2），保留单目标与 `--cascade` 兼容；（2）`harness preview` 在交互终端且非 `CI=true` 环境下默认设置 `Open: true`，新增 `--no-open`（与 `--open` 互斥返回退出码 2）；（3）无参 `harness approve [--by-unit] [--no-view] [--dry-run] [--json]` 路由至引导批准流程（默认经 `IF-087 ServeApproval` 注入 `IF-086 GuidedSession` 适配器，传入 `--no-view` 或 `ErrOpenBrowser` 时自动回退终端 `IF-086 ApproveGuided` 并支持 `terminal.Choose` 的 `y`/`s`/`q`）；（4）任意批准会话写入锁文件后经 `IF-044 Append` 记录 `approve_complete` 事件，若剩余待批清零且配置了 `onApproveComplete` 则经 `IF-061 shell.Command` 以 30 秒超时与摘要 JSON 标准输入执行完成钩子（失败或超时仅打印告警并记事件日志，绝不回滚锁文件）；（5）注册子命令 wait-approve（`--timeout` 默认 `30m`、`--json`）至 `usage`、`commands` 与主分发。

### T-300 完成 Release 20 端到端验收测试、同步快照与技能并切换 Current-Release
- Status: Done
- Covers: FR-082, FR-083
- Design: MOD-01, IF-085, IF-086, IF-087, FLOW-30, FLOW-31, ADR-050
- Scope: internal/cli/release20_integration_test.go
- Depends: T-299

新增 release20_integration_test.go 端到端集成测试完整覆盖 `FR-082` 与 `FR-083` 全部验收用例（全量拓扑分批、`--by-unit`、成环阻断、去假阳性全局预检、终端 `y`/`s`/`q` 与跳过级联传播、非交互与门禁拦截、`preview` TTY 默认打开与 `--no-open`/非 TTY 静默、回环 4 位 PIN 顺序确认/5 次错锁/漂移拒绝/空闲超时/浏览器回退、只读 wait-approve 唤醒与超时、`onApproveComplete` 成功与失败不回滚）；验证通过后刷新 `docs/architecture/interfaces.txt`、同步更新本仓库 `.agents/skills` 与 `.claude/skills`、将 `docs/PRD.md` 的 `Current-Release` 切换为 20 并跑通全量 `harness check`（含 `lint`、`unit`、`smoke`、`ui`）。

### T-301 修复 MOD-14 Rust 内联模块 mod x; 路径解析偏差（DEBT-028）
- Status: Done
- Kind: fix
- Covers: FR-059
- Design: MOD-14, IF-034, IF-035, ADR-031
- Scope: internal/lang/rust/analyzer.go, internal/lang/rust/analyzer_test.go
- Depends:

清理技术债 `DEBT-028`：在 `internal/lang/rust/analyzer.go` 中扩展 `inlineModRe` 与 `inlineMods` 同步记录外层内联模块名，`Imports` 提取内联模块体内的 `mod x;` 时在 `mod:` 路径前按外层到内层拼接内联模块目录前缀（如 `mod tests { mod helper; }` 记为 `mod:tests/helper`，嵌套内联模块依次拼接，文件顶层 `mod x;` 保持 `mod:x` 不变），使 `Resolve` 准确在 `src/store/tests/helper.rs` 与 `src/store/tests/helper/mod.rs` 查找而不误匹配同级 `src/store/helper.rs`；在 `internal/lang/rust/analyzer_test.go` 补充单层与嵌套内联模块 `mod x;` 解析及防误匹配单元测试，完成后在 `docs/debt.md` 将 `DEBT-028` 标为 `Resolved`。

### T-302 修复 MOD-19 prune dead-test 对活跃 AC 与 Replaces 条目的误报
- Status: Done
- Kind: fix
- Covers: AC-078-1
- Design: MOD-19, IF-080, ADR-048
- Scope: internal/metrics/prune.go, internal/metrics/prune_integration_test.go
- Depends:

在 `internal/metrics/prune.go` 的 `buildRemovedCases` 中修正两处 `dead-test` 误判：严格遵循 `AC-078-1`（仅将明确 `Removed` 的需求或验收用例计入死测试），（1）不再把描述正文碰巧以 `"Removed"` 开头的活跃 `AC-n` 行误判为已删除验收标准（如 `AC-003-3` 描述对已删需求编号的保留要求），仅对需求 `- Status: Removed` 与用例 `workspace.CaseRemoved(c.Text)` 判定；（2）不再把被 `Replaces` 引用的活跃旧验收标准误判为已 `Removed`（避免把由 `FR-050` 补充机械改动豁免、但仍承担常规规则回归的旧验收用例测试误列为死测试）；在 `internal/metrics/prune_integration_test.go` 补充回归测试覆盖以 `"Removed"` 开头的活跃 AC 文案与 `Replaces` 取代场景，验证真实 `Status: Removed` 仍准确检出且本仓库误报清零。

### T-311 修复 MOD-02 Stage 3 纯任务规划提交被 task.08 阻断（DEBT-033）
- Status: Done
- Kind: fix
- Covers: AC-067-1
- Design: MOD-02, IF-022, ADR-039
- Scope: internal/app/check.go, internal/app/stage_gate_integration_test.go
- Depends:

清理 `DEBT-033`（上）：在 `internal/app/check.go` 为纯 Stage 3 任务文档提交（仅暂存 `docs/tasks.md`、`docs/debt.md`、`harness.lock` 及上游文档，且相对 `HEAD` 不存在新标为 `Done` 的任务）新增排除 `task.08` 的 `preCommitStage3Rules`（保留 `task.01`–`task.07`、`task.09`、`task.10` 与全部上游文档规则），消除工作区存在回归失败测试或过期 `unit.json` 时无法先提交 `Kind: fix` 修复任务的死锁；若存在相对 `HEAD` 新标 `Done` 的任务或暂存了源码，仍回退 `preCommitAllRules` 严格校验 `task.08`；在 `internal/app/stage_gate_integration_test.go` 补充纯 Stage 3 修复任务提交豁免 `task.08` 与新标 `Done` 仍拦 `task.08` 回归集成测试。

### T-312 完善 MOD-11 gate.stop 阶段感知与待批上游豁免（DEBT-033）
- Status: Done
- Kind: fix
- Covers: AC-067-1
- Design: MOD-11, IF-017, ADR-039
- Scope: internal/gate/stage.go, internal/gate/stage_test.go
- Depends: T-311

清理 `DEBT-033`（下）：完善 `internal/gate/stage.go` 的 `stopSelector` 阶段感知：（1）无 `InProgress` 任务且非 `.harness/` 改动仅涉及 Stage 1/2/3 文档（含 `docs/tasks.md`、`docs/debt.md`、`harness.lock`）且无相对 `HEAD` 新标 `Done` 任务时，裁剪为 Stage 3 文档规则（排除 `task.08`）；（2）即便存在 `InProgress` 任务，若工作区存在未提交且尚有未批准或失效单位的 Stage 1（PRD）或 Stage 2（架构/ADR）改动，停止检查优先按对应上游阶段文档规则执行，避免等待人工审批上游文档期间连续 3 次被下游报告阻断并向 `docs/progress.md` 写入未完成段；在 `internal/gate/stage_test.go` 补充回归单元测试，完成后在 `docs/debt.md` 将 `DEBT-033` 标为 `Resolved`。

### T-313 消除 MOD-15 豁免 ADR 双向引用导致的审批拓扑伪循环
- Status: Done
- Kind: fix
- Covers: AC-082-1
- Design: MOD-15, IF-027, IF-085, ADR-050
- Scope: internal/approval/approval.go, internal/approval/plan_test.go
- Depends:

修复 `MOD-04 ↔ ADR-022`、`MOD-12 ↔ ADR-022` 等豁免 ADR 双向引用阻断全局拓扑审批的问题：在 `internal/approval/approval.go` 的 `Units` 中记录各 `ADR-k` 通过 `Exempt-Stability` 或 `Exempt-Cycle` 豁免的实体集合，当 `ADR-k` 的 `Relates` 回指已被该 `ADR-k` 豁免的实体（`MOD-n` / `EVT-n`）时，仅保留 `被豁免实体 → ADR-k` 的单向上游授权边（严格满足 `AC-068-6`），去除 `ADR-k → 被豁免实体` 的反向边；真实循环引用（如 `ADR-A ↔ ADR-B`）仍由 `IF-085 Plan` 确定性检出并阻断（`AC-082-1/E1`）；在 `internal/approval/plan_test.go` 补充豁免 ADR 双向引用无环拓扑排序与真实环阻断单元测试。
