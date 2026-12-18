# 进度记录

- Status: Draft
- Updated: 2026-11-26

任务变为 Done 时追加一条记录（AC-024-2）：标题为 `### <日期> T-n`，正文写结论与遗留问题。会话结束检查未通过的项也记在这里。

## 记录

### 2026-12-17 T-290
- 结论：Done。在 `internal/approval/plan.go` 实现 `IF-085`（`// harness:IF-085`）`Plan(s, byUnit)`：全量扫描未批准与失效单位（沿用 `approve.01` 过滤历史 `Done` 任务级联失效）、全局 Kahn 拓扑排序与成环检测、默认按 `(拓扑层, 文件)` 聚类并自动拆分跨文件依赖交错、`--by-unit` 单单位分批、`IF-072` 批次校验码与 `DependsOn` 计算；新增 `internal/approval/plan_test.go`（覆盖率 85.3%），刷新 `docs/architecture/interfaces.txt`。
- 遗留：无。


### 2026-12-17 T-291
- 结论：Done。在 `internal/workspace/workspace.go` 的 `Config` 追加可选字段 `OnApproveComplete`（`json:"onApproveComplete,omitempty"`），保持未配置项目默认空串兼容；在 `internal/workspace/workspace_test.go` 补充解析与默认行为单元测试，`go test -race ./internal/workspace/...` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-292
- 结论：Done。在 `internal/metrics/metrics.go` 的 `Event` 非破坏追加可选字段 `Approved`、`Skipped`、`Remaining`（`omitempty`），支持 `approve_complete` 事件与完成钩子失败记录；在 `internal/metrics/events_test.go` 新增 `TestAppend_ApproveComplete_IF_044` 往返测试，`go test -race ./internal/metrics/...` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-293
- 结论：Done。在 `internal/gate/command.go` 完善 `humanOnlyReason` 说明与单命令解析 `singleHarnessArgs`、新增 `IsReadOnlyWait` 识别独立只读 `wait-approve` 命令；在 `internal/gate/command_test.go` 新增 `TestGateGuidedApproveAndWaitApprove_IF_017` 验证无参 `harness approve`（含 `--by-unit`/`--no-view`）均被 `gate.protect` 拦截且无参 `preflight`、`approve --dry-run` 与只读 `wait-approve` 均放行，`go test -race ./internal/gate/...` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-294
- 结论：Done。在 `internal/app/guided.go` 实现 `IF-086`（`// harness:IF-086`）`PreflightAll`、`FormatGuidedPreflightText`、`NewGuidedSession`、`GuidedSession`（`ApproveCurrent` 现场重载+TOCTOU 校验码复核+即时落盘锁文件 v3、`SkipCurrent` 沿 `DependsOn` 级联跳过下游、`Summary`）及终端 `ApproveGuided`（`ChoiceTerminal` `y`/`s`/`q`）；刷新 `docs/architecture/interfaces.txt` 并新增 `internal/app/guided_integration_test.go`（`TestGuided_IF_086`），分两笔 ≤ 400 行提交，`go test -race ./internal/app -run TestGuided_IF_086` 与 `harness check lint`/`unit`/`if`/`deps` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-295
- 结论：Done。在 `internal/app/wait_approve.go` 实现只读等待唤醒 `WaitApprove(ctx, root, timeout)` 与 `FormatWaitApproveText`（启动已清零立即返回、存在待批按轮询间隔监听至清零、超时返回 `ErrWaitTimeout` 且永不写盘）；在 `internal/app/determinism_integration_test.go` 按 `NFR-001` 与 `ADR-050` 仅追加放行 `internal/preview` 网络库并新增 `assertPreviewLoopbackOnly` 静态断言禁止外发客户端调用且要求 `127.0.0.1:` 监听；新增 `internal/app/wait_approve_integration_test.go` 覆盖即刻返回、异步落盘唤醒与超时，`go test -race` 与 `harness check lint`/`if`/`deps`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-296
- 结论：Done。在 `internal/preview/server.go` 实现 `IF-087`（`// harness:IF-087`）`ServeApproval(root, ctrl, opt)`：严格绑定本机 `127.0.0.1:0`（零外发网络调用，通过 `NFR-001` 静态检查）、内存 `crypto/rand` 生成 256 位随机令牌与 4 位一次性 PIN（绝不落盘或写入 HTML）、经 `ApprovalController` 依赖倒置委托落盘与跳过、提供 `/api/state`/`/api/unlock`/`/api/approve`/`/api/skip`（令牌校验 403、PIN 5 次错锁 `ErrPinLocked`、顺序锁与校验码漂移 409、15 分钟空闲超时 `ErrSessionTimeout`、浏览器打开失败立即关停返回 `ErrOpenBrowser`）；刷新 `docs/architecture/interfaces.txt` 并新增 `internal/preview/server_test.go`（`TestServeApproval_IF_087`，`internal/preview` 覆盖率 86.0%），分两笔 ≤ 400 行提交，`harness check lint`/`if`/`deps`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-297
- 结论：Done。在 `internal/preview/template.html` 与 `internal/preview/preview.js` 集成回环顺序审批面板与 4 位 PIN 解锁弹窗（全部样式 100% 引用 `design/tokens.json` 语义 token，`harness check ui` 0 违规）：静态 `harness preview`（`data-loopback="false"`）保持严格只读零写操作控件；回环模式（`data-loopback="true"`）从 `location.hash` 读取内存令牌并清理地址栏，经相对路径 `/api/state`/`/api/unlock`/`/api/approve`/`/api/skip` 实现 4 位 PIN 解锁、拓扑队列与差异展示、首位批次顺序锁定、校验码核验与跳过级联同步；在 `internal/preview/server_test.go` 补充页面零凭证泄露与静态只读隔离断言，`go test -race ./internal/preview/...` 与 `harness check ui`/`lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-298
- 结论：Done。更新 `internal/scaffold/templates/skills/` 下 `clarify`、`change`、`architect`、`plan` 四个产物阶段 skill 模板的验证与交接步骤：引导代理先运行无参 `harness preflight` 确认全量拓扑 0 阻断违规并附 8 位批次校验码，提示人在终端运行无参 `harness approve`（自动打开本机回环评审页并用终端 4 位 PIN 按拓扑顺序逐批确认），并引导代理在后台启动只读等待命令等待批完自动唤醒（保留 `AC-070-5`、`AC-074-4`、`AC-075-5` 全部兼容）；在 `internal/scaffold/skills_integration_test.go` 新增 `TestSkills_AC_083_3_WakeupGuidance`，`go test -race ./internal/scaffold/...` 与 `harness check doc`/`lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-299
- 结论：Done。在 `internal/cli/` 新增 `approve_guided.go` 并更新 `cli.go`、`preflight.go`、`preview.go`、`terminal.go`：（1）无参 `harness preflight [--by-unit] [--json]` 路由至 `IF-086 PreflightAll`（无参搭配 `--cascade` 返回退出码 2），完整保留单目标与 `--cascade` 兼容；（2）`harness preview` 在交互终端且非 `CI=true`/`HEADLESS=true` 下默认打开浏览器，新增 `--no-open` 与 `--open` 互斥校验；（3）无参 `harness approve [--by-unit] [--no-view] [--dry-run] [--json]` 经 `IF-086 NewGuidedSession` 全量预检后默认通过 DIP 适配器启动 `IF-087 ServeApproval` 回环 4 位 PIN 审批页，`--no-view` 或 `ErrOpenBrowser` 时自动回退终端 `IF-086 ApproveGuided`（支持 `stdTerminal.Choose` 的 `y`/`s`/`q`）；（4）任意批准写锁后经 `IF-044` 记 `approve_complete` 事件，全部清零且配置了 `onApproveComplete` 时经 `IF-061 shell.Command` 以 30s 超时传入摘要 JSON 执行完成钩子（失败仅告警并记事件日志，绝不回滚 `harness.lock`）；（5）将 `wait-approve` 注册至 `usage`、`commands` 与主分发；`go test -race ./internal/cli/...` 与 `harness check deps`/`if`/`lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-300
- 结论：Done。新增 `internal/cli/release20_integration_test.go`（399 行）端到端覆盖 Release 20 `FR-082`、`FR-083` 全部 25 条验收用例及 `TestRelease20_AllAcceptanceCasesCovered` 静态守卫（全量拓扑分批、`--by-unit`、成环阻断、去假阳性全局预检、终端 `y`/`s`/`q` 与跳过级联、非交互与门禁拦截、`preview` TTY 默认打开与 `--no-open`/非 TTY 静默、回环 4 位 PIN 顺序确认/跳过级联/5 次错锁/漂移拒绝/空闲超时/浏览器回退、只读 `wait-approve` 唤醒与超时、`onApproveComplete` 成功与失败不回滚）；刷新全量测试报告 `.harness/reports/go.jsonl` 与接口快照 `docs/architecture/interfaces.txt`，同步本仓库 `.agents/skills` 与 `.claude/skills`，安装最新 `harness` 二进制并切换 `docs/PRD.md` 的 `Current-Release: 20`，`harness check lint`/`unit`/`smoke`/`ui`/`test` 均 0 违规通过。
- 遗留：无（`Current-Release: 20` PRD 头部改动交由人在终端运行无参 `harness approve` 完成批准）。


### 2026-12-17 T-301
- 结论：Done。清理技术债 `DEBT-028`：在 `internal/lang/rust/analyzer.go` 扩展 `inlineModRe` 与 `inlineMods` 记录外层内联模块名，`Imports` 提取内联模块内的 `mod x;` 时按外层到内层拼接 `mod:<外层>/.../<x>` 路径前缀，使 `Resolve` 准确解析 `<子模块目录>/<外层>/.../<x>.rs` 或 `mod.rs` 且不误匹配文件模块同级同名文件；在 `internal/lang/rust/analyzer_test.go` 新增 `TestImportsAndResolve_InlineModDecl` 覆盖单层/嵌套内联模块与防误匹配用例，在 `docs/debt.md` 将 `DEBT-028` 标为 `Resolved`（全库 `Open` 技术债归零）；`go test -race ./internal/lang/rust/...` 与 `harness check lint`/`debt`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-302
- 结论：Done。在 `internal/metrics/prune.go` 的 `buildRemovedCases` 严格按 `AC-078-1` 仅对 `- Status: Removed` 需求与 `workspace.CaseRemoved(c.Text)` 用例判定死测试，消除对正文以 `"Removed"` 开头的活跃 `AC-n`（如 `AC-003-3`）以及被 `Replaces` 补充豁免但仍保留常规回归的活跃旧 `AC-n` 的 13 条误报（全仓库 `harness prune` 误报由 15 项降至仅 2 项已在锁文件登记 `removed:` 的历史文案用例）；在 `internal/metrics/prune_integration_test.go` 新增 `TestPrune_DeadTestIgnoresActiveRemovedPrefixACAndReplaces` 回归测试，`go test -race ./internal/metrics/...` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-303
- 结论：Done。在 `internal/lang/rust/inspector.go` 实现 `IF-041 Inspector`（`Tests` 方法）与 `InspectsInlineTests() bool`：复用 Rust 自带扫描器剥离注释与字面量，独立测试文件全文件扫描 `#[test]` / `#[*::test]` 函数，普通 `.rs` 源文件仅扫描内联 `#[cfg(test)]` 修饰的 `mod` 块；识别宏断言（`assert*`、`debug_assert*`、`assert_matches!`）与 `#[should_panic]`、恒真断言、`#[ignore]` 跳过标记及仓库内 mock `use` 路径；新增 `internal/lang/rust/inspector_test.go`（`internal/lang/rust` 覆盖率 88.8%），`go test -race ./internal/lang/rust/...` 与 `harness check lint`/`unit`/`deps`/`if` 均 0 违规通过。
- 遗留：无（既有 `internal/app/rust_integration_test.go` 中的空测试体夹具 `rustInitTest` 将在集成测试阶段同步补上断言）。


### 2026-12-17 T-304
- 结论：Done。在 `internal/rules/builtin/util.go` 的 `inspectTests` 通过局部窄接口 `inlineTestInspector`（`InspectsInlineTests() bool`）动态识别声明支持源文件内联测试的语言，在 `Kind == lang.NotTest` 时调用 `IF-041 Inspector.Tests` 并按 `lang.Unit` 参与 `test.04`/`test.05` 检查（零语言名硬编码，其余语言保持仅扫描测试文件）；新增 `internal/rules/builtin/test_inline_test.go` 覆盖 Rust 内联 `#[cfg(test)]` 有效断言、缺断言、恒真断言、mock 本模块及非内联语言（TS 业务代码 `regex.test(...)`）隔离，`go test -race ./internal/rules/builtin/...` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-305
- 结论：Done。在 `internal/lang/swift/inspector.go` 实现 `IF-041 Inspector`（`Tests` 方法）：复用 Swift 扫描器剥离注释、多行与原始字符串，识别 XCTest（`func test...`）与 Swift Testing（`@Test` 含 `package`/`override`/泛型），排除无函数体协议声明，识别 `XCTAssert*`/`XCTFail`/`XCTUnwrap`/`#expect`/`#require`/`Issue.record` 断言（排除含插值字符串、按 `&&`/`||` 优先拆解恒真比较）、`XCTSkip*` 与 `@Test` 顶层 `.disabled` 跳过标记及 `Mock*` 目标导入；新增 `internal/lang/swift/inspector_test.go`（`internal/lang/swift` 覆盖率 83.7%），分两笔 ≤ 400 行提交，`go test -race ./internal/lang/swift/...`、`go test ./internal/app -run TestSwift` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-306
- 结论：Done。在 `internal/lang/typescript/cover.go` 实现 `IF-040 Coverer`（`Coverage` 方法）：采用 `tsRunner` 分派结构，在语言工作目录读取 `package.json` 与 `node_modules/.bin`（含祖先目录 hoisted 查找）自动探测运行器（优先 Vitest，其次 Jest），临时目录隔离输出覆盖率（优先 Istanbul JSON、回退 LCOV）与 JUnit XML 绝不污染 `.harness/reports/`（Vitest 仅传 `--coverage.enabled=true` + `--coverage.*` 避免 `cac/mri` 冲突，Jest 显式覆写 `JEST_JUNIT_OUTPUT_FILE`/`DIR`/`NAME`），路径规范化相对 `root` 并过滤 `node_modules/` 与根外路径，缺报告时再判定缺插件错误并附安装命令与输出末尾；新增 `internal/lang/typescript/cover_test.go`（`internal/lang/typescript` 覆盖率 81.8%）并同步更新 `internal/lang/lang_test.go` 的 `TestCovererFor_IF_040`，分两笔 ≤ 400 行提交，`go test -race ./internal/lang/...` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-309
- 结论：Done。修复 `T-303` 独立只读评审发现的 `internal/lang/rust/inspector.go` 边界缺陷：移除 `rustLitRe` 贪婪 raw string 正则，改为复用 `rawPrefix` 校验首尾 `#` 配对且闭合符恰落于串尾；`isTrivialCond` 与 `isTrivialMacro` 统一 `trimParens`、先拆解顶层 `&&`/`||` 并借助 `code` 抹去字符串与追踪 turbofish `::<...>` 切分比较运算符；在 `internal/lang/rust/inspector_test.go` 补充 raw string 组合断言、含 `<` 字符串、turbofish 比较、裸 `#[ignore]`/`#[should_panic]` 与 `#![cfg(test)]` 回归测试（`internal/lang/rust` 覆盖率 90.4%），`go test -race ./internal/lang/rust/...` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-307
- 结论：Done。同步更新 `internal/scaffold/templates/langs/` 下 `rust.md`、`swift.md`、`typescript.md` 三份语言约定模板文档，补充 Rust 独立/内联测试有效性检查、Swift XCTest/Swift Testing 断言跳过与 mock 识别、以及 TypeScript/JavaScript `harness check unit` 自动探测 Vitest/Jest 与前置插件（`@vitest/coverage-v8`、`jest-junit`）说明；`go test ./internal/scaffold/...` 与 `harness check lint`/`doc` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-310
- 结论：Done。去掉 `internal/scaffold/templates/langs/typescript/files/docs/lang/typescript.md` 第 14 行对示意路径 package.json 与 node_modules 目录的反引号，修复空目录 `harness init --lang typescript` 触发 `doc.02` 的回归（`TestInit_AC_001_1_B1` 通过）；同步在 `docs/debt.md` 登记本轮发现的 Stage 3 纯任务文档提交与 `task.08` 门禁死锁问题为 `DEBT-033`。
- 遗留：无。


### 2026-12-17 T-308
- 结论：Done。新增 `internal/app/release21_integration_test.go`（373 行）完整覆盖 Release 21 `FR-084`（`AC-084-1/N1,E1,E2,E3,B1`、`AC-084-2/N1,E1,E2,E3,B1`）与 `FR-085`（`AC-085-1/N1,N2,E1,E2,B1,B2`）全部 16 条端到端验收用例并验证零跳过告警；同步为 `internal/app/rust_integration_test.go` 中的既有 `rustInitTest` 空测试体夹具补齐有效断言使 `TestCheck_AC_059_4_N1` 通过 `test.04`；安装最新 `harness` 二进制并切换 `docs/PRD.md` 的 `Current-Release: 21`，全量 `go test -count=1 -json ./... > .harness/reports/go.jsonl`、`harness check lint`/`unit`/`smoke`/`ui` 与全量 `harness check` 均 0 违规通过。
- 遗留：无（本轮发现的阶段提交门禁与 `task.08` 环状死锁已按规范登记为 `DEBT-033` 留待后续版本修复）。


### 2026-12-17 T-311
- 结论：Done。清理 `DEBT-033`（上）：在 `internal/app/check.go` 为纯 Stage 3 任务文档提交（仅暂存 `docs/tasks.md`、`docs/debt.md`、`harness.lock`、`.harness/approved-texts.json.gz` 及上游 PRD/架构/ADR 文档，且相对 `HEAD` 无论暂存区或工作区均无新标 `Done` 的任务）新增排除 `task.08` 的 `preCommitStage3Rules`（完整保留 `task.01`–`task.07`、`task.09`、`task.10` 与全部上游文档规则）；按独立只读评审意见加固 `hasNewlyDoneTask`（双查暂存区 `:docs/tasks.md` 与工作区，封堵暂存区新标 `Done` 后工作区改回 `Todo` 的绕过）与 `parseDoneTaskIDs`（严格对齐 `model.ParseMarkdown` 的 2–4 级标题、字段区 `inFields` 边界与缩进围栏代码块处理）；在 `internal/app/stage_gate_integration_test.go` 新增 `TestPreCommitStage3FixTask_AC_067_1` 回归集成测试，`go test -race` 与 `harness check lint`/`unit`/`test` 均 0 违规通过。
- 遗留：无（`DEBT-033` 下半部分 `gate.stop` 阶段感知与清偿由 `T-312` 接续完成）。


### 2026-12-17 T-312
- 结论：Done。清理 `DEBT-033`（下）：完善 `internal/gate/stage.go` 的 `stopSelector`：（1）无 `InProgress` 任务且非 `.harness/` 改动仅涉及 Stage 1/2/3 文档（含 `docs/tasks.md`、`docs/debt.md`、`harness.lock`）且相对 `HEAD`（工作区与暂存区）均无新标 `Done` 任务时，裁剪为与 `preCommitStage3Rules` 1:1 对齐的 `任务规划阶段检查`（排除 `task.08`）；（2）在单位锁（`s.Lock.ByUnit() && len(s.Lock.Units) > 0`）且无新标 `Done` 任务的前提下，即便存在 `InProgress` 任务，若工作区含未提交且尚有未批准或失效单位的 Stage 1（PRD）或 Stage 2（架构/ADR）改动，停止检查优先按对应上游阶段文档规则执行，消除等待人工审批上游文档期间连续阻止并向 `docs/progress.md` 写入未完成段的问题（按独立评审加固 v1/空 `units` 锁文件防绕过与新标 `Done` 优先拦截）；在 `internal/gate/stage_test.go` 补齐全部边界单测，并在 `docs/debt.md` 将 `DEBT-033` 标为 `Resolved`（全库 `Open` 技术债归零）；`go test -race ./internal/gate/...` 与 `harness check lint`/`debt`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-17 T-313
- 结论：Done。修复 `MOD-04 ↔ ADR-022`、`MOD-12 ↔ ADR-022` 等豁免 ADR 双向引用导致的全局拓扑审批伪循环：在 `internal/approval/approval.go` 抽取 `exemptADRs(e)`，在 `Units(s)` 中仅对 `Design` 实体（`MOD-n` / `EVT-n`）收集其 `Exempt-Stability` / `Exempt-Cycle` 指向的 `ADR-k` 集合，并在生成 `ADR-k` 的 `Upstream` 时跳过回指已被该 `ADR-k` 豁免实体的反向边；严格保留 `被豁免实体 → ADR-k` 的单向上游授权边（`AC-068-6`）且不破坏既有 `harness.lock` 记录或真实循环检测（`AC-082-1/E1`）；在 `internal/approval/plan_test.go` 新增 `TestPlan_IF_085_ExemptionADRNoPseudoCycle` 覆盖 `Exempt-Stability`、`Exempt-Cycle` 无环拓扑序及非豁免双向 `Relates` 真环阻断；独立只读评审双轴通过，安装最新 `harness` 二进制并刷新全量 `.harness/reports/go.jsonl` 与 `.harness/reports/unit.json`，`harness check` 99 条规则 0 违规通过。
- 遗留：无。
