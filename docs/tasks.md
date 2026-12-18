# 任务列表

- Status: Approved
- Updated: 2026-11-26
- PRD: 1.0-rc3
- Release: 1

Release 1 的任务，按执行顺序编号。字段格式见 `docs/architecture/formats.md` 第 3 节。

约定：
- 集成测试放在 `internal/app/<主题>_integration_test.go`，夹具在 `internal/app/testdata/<主题>/`，测试名包含用例编号（如 `TestCheck_AC_003_1_N1`）。
- 每个提交带 `Task: T-n` 尾注，改动不超过 400 行（不含产物文件和生成文件）。
- 任务的 Covers 可以是 FR、NFR 或 AC（ADR-008）；任务 Done 要求所关联条目涉及的用例全部通过。
- 在对应检查实现之前完成的任务，用 `go test` 与原型脚本验证；检查上线后回溯校验此前全部任务。

## 任务


## Release 2

各任务实现新接口时，在实现处加 `// harness:IF-n` 锚点（formats.md 第 8 节），并为接口写测试名含其编号的单元测试（如 `TestUnits_IF_027`）；任务涉及已有模块时，顺带补齐这些模块中接口的锚点与单元测试。T-048、T-049 的规则依赖这些锚点与测试。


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

## Release 21

### T-303 实现 MOD-14 Rust 测试有效性检查器（IF-041，含内联 #[cfg(test)] 块）
- Status: Done
- Covers: AC-084-1
- Design: MOD-14, IF-041, ADR-051
- Scope: internal/lang/rust/inspector.go, internal/lang/rust/inspector_test.go
- Depends:

在 `internal/lang/rust/` 新增 inspector.go 与 inspector_test.go 实现 `IF-041 Inspector`（`Tests` 方法）及可选行为方法 `InspectsInlineTests() bool { return true }`：复用 `rust` 自带扫描器剥离注释、普通/字节/raw 字符串与生命周期；独立测试文件（`TestKind != NotTest`）扫描全文件 `#[test]` 与 `#[*::test]` 函数，普通 `.rs` 源文件仅扫描 `#[cfg(test)]` 属性修饰的 `mod ... { ... }` 块内测试函数；识别 `assert!`、`assert_eq!`、`assert_ne!`、`debug_assert!`、`debug_assert_eq!`、`debug_assert_ne!`、`assert_matches!` 与 `#[should_panic]` 属性（含 `expected` 参数）、恒真断言（全字面量或两侧相同表达式）、`#[ignore]` 跳过标记以及文件级与内联测试块内含 `mock`（不区分大小写）的仓库内 `use` 路径；补充 inspector_test.go 单元测试覆盖独立测试文件、内联 `#[cfg(test)]` 块、各类断言与恒真、跳过、mock 提取以及非测试函数与注释/字符串隔离。

### T-304 扩展 MOD-05 inspectTests 支持语言可选内联测试扫描
- Status: Done
- Covers: AC-084-1
- Design: MOD-05, IF-014, IF-041, ADR-051
- Scope: internal/rules/builtin/util.go, internal/rules/builtin/test_inline_test.go
- Depends: T-303

在 `internal/rules/builtin/util.go` 的 `inspectTests` 中通过局部窄接口 `type inlineTestInspector interface{ InspectsInlineTests() bool }` 动态识别声明支持源文件内联测试的语言：当 `f.Kind == lang.NotTest` 且所属语言 `Inspector` 实现该接口并返回 `true` 时，调用 `in.Tests(f.Path, src)` 并将返回的测试按 `lang.Unit` 参与 `test.04` 与 `test.05` 检查（不硬编码语言名，其余语言保持仅扫描 `Kind != lang.NotTest` 的测试文件）；在 `internal/rules/builtin/` 新增 test_inline_test.go 覆盖 Rust 源文件内联 `#[cfg(test)]` 块在 `test.04`（有效断言、缺断言、恒真断言）与 `test.05`（mock 本模块）下的判定及非内联语言隔离。

### T-305 实现 MOD-14 Swift 测试有效性检查器（IF-041）
- Status: Done
- Covers: AC-084-2
- Design: MOD-14, IF-041, ADR-051
- Scope: internal/lang/swift/inspector.go, internal/lang/swift/inspector_test.go
- Depends:

在 `internal/lang/swift/` 新增 inspector.go 与 inspector_test.go 实现 `IF-041 Inspector`（`Tests` 方法）：复用 `swift` 自带扫描器剥离行/嵌套块注释、`"""` 多行字符串与 `#"…"#` 原始字符串，识别 XCTest（`func test...`）与 Swift Testing（`@Test` 函数）的函数体范围；识别 `XCTAssert*`、`XCTFail`、`XCTUnwrap`、`#expect(...)`、`#require(...)`、`Issue.record(...)` 断言，判定全字面量参数（含 `#expect(1 == 1)` 等字面量比较）与比较两侧相同表达式（如 `XCTAssertEqual(got, got)`、`#expect(got == got)`）为恒真断言；识别 `XCTSkip`、`XCTSkipIf`、`XCTSkipUnless` 与 `@Test(.disabled(...))` 为跳过标记；提取导入目标名以 `Mock` 开头或结尾（不区分大小写）的 `import` / `@testable import` 作为 mock 目标；补充 inspector_test.go 单元测试覆盖 XCTest、Swift Testing、恒真、跳过、mock 及多行/原始字符串防误报。

### T-306 实现 MOD-14 TypeScript/JavaScript 单元测试覆盖率采集器（IF-040）
- Status: Done
- Covers: AC-085-1
- Design: MOD-14, IF-040, ADR-051
- Scope: internal/lang/typescript/cover.go, internal/lang/typescript/cover_test.go, internal/lang/lang_test.go
- Depends:

在 `internal/lang/typescript/` 新增 cover.go 与 cover_test.go 实现 `IF-040 Coverer`（`Coverage` 方法），并同步更新 `internal/lang/lang_test.go` 的 `TestCovererFor_IF_040` 将 `web/a.ts` 纳入正向覆盖率支持断言：内部采用 `tsRunner` 分派结构，在语言工作目录 `root` 读取 package.json（`devDependencies`、`dependencies`、`scripts.test`）与 `node_modules/.bin`（含祖先目录 hoisted 查找）自动探测测试运行器（优先 Vitest，其次 Jest），优先调用项目本地可执行文件并回退 `PATH`；每次采集在独立临时目录产出覆盖率与 JUnit XML（Vitest 传 `--coverage.enabled=true` 与 `--reporter=junit --outputFile`，Jest 传 `--coverage`、`--reporters=jest-junit` 并显式覆写 `JEST_JUNIT_OUTPUT_FILE`/`DIR`/`NAME`，按接口运行时附加 `-t <pattern>`），绝不覆写 `.harness/reports/` 正式报告；优先解析 Istanbul JSON 覆盖率报告并支持回退 LCOV（`SF:`/`DA:`），路径规范化为相对 `root`（兼容符号链接）并忽略 `root` 外与 `node_modules/` 文件；测试失败但临时 JUnit 与覆盖率报告均有效产出时返回 `passed=false` 与完整数据，运行器、覆盖率插件（如 `@vitest/coverage-v8` / `@vitest/coverage-istanbul`）或 JUnit 报告器缺失、或任一必要报告缺失时返回带安装命令与错误输出末尾的非 0 错误；补充 cover_test.go 单元测试覆盖探测优先级、Istanbul JSON 与 LCOV 解析、路径过滤、临时目录隔离与各类报错路径。

### T-307 同步 MOD-13 Rust/Swift/TypeScript 语言约定模板文档
- Status: Done
- Covers: AC-084-1, AC-084-2, AC-085-1
- Design: MOD-13, ADR-051
- Scope: internal/scaffold/templates/langs/rust/files/docs/lang/rust.md, internal/scaffold/templates/langs/swift/files/docs/lang/swift.md, internal/scaffold/templates/langs/typescript/files/docs/lang/typescript.md
- Depends: T-303, T-305, T-306

更新 `internal/scaffold/templates/langs/` 下 Rust、Swift、TypeScript 三份语言约定模板文档：在 rust.md 补充独立测试文件与 `src/**/*.rs` 内联 `#[cfg(test)]` 块的测试有效性检查（断言、`#[should_panic]`、`#[ignore]` 与 mock 路径）说明；在 swift.md 补充 XCTest 与 Swift Testing 的断言、跳过与 mock 导入识别说明；在 typescript.md 补充 `harness check unit` 自动探测 Vitest/Jest 覆盖率采集及前置插件（`@vitest/coverage-v8`、`jest-junit`）安装说明。

### T-308 完成 Release 21 端到端集成测试并切换 Current-Release 至 21
- Status: Done
- Covers: FR-084, FR-085
- Design: MOD-02, IF-040, IF-041, ADR-051
- Scope: internal/app/release21_integration_test.go, internal/app/rust_integration_test.go
- Depends: T-304, T-305, T-306, T-307, T-309

在 `internal/app/` 新增 release21_integration_test.go 端到端集成测试并更新 `internal/app/rust_integration_test.go` 中既有空测试体夹具 `rustInitTest` 补齐有效断言，完整覆盖 `FR-084`（`AC-084-1/N1,E1,E2,E3,B1` 与 `AC-084-2/N1,E1,E2,E3,B1`，验证 Rust 独立与内联测试及 Swift XCTest/Swift Testing 下 `test.04`、`test.05`、`test.06` 均生效且无跳过告警）与 `FR-085`（`AC-085-1/N1,N2,E1,E2,B1,B2`，验证 Vitest 与 Jest 自动探测、入口行未命中失败、缺运行器/覆盖率插件报错、与 Go 混合项目覆盖率统计及 `.harness/reports/*.xml` 正式报告隔离、`tools.typescript.cwd` 子目录路径前缀且无跳过告警）；验证全部测试通过后将 `docs/PRD.md` 的 `Current-Release` 切换为 `21` 并跑通全量 `harness check`（含 `lint`、`unit`、`smoke`、`ui`）。

### T-309 加固 MOD-14 Rust Inspector 原始字符串字面量与顶层比较判定
- Status: Done
- Kind: fix
- Covers: AC-084-1
- Design: MOD-14, IF-041, ADR-051
- Scope: internal/lang/rust/inspector.go, internal/lang/rust/inspector_test.go
- Depends: T-303

修复 `T-303` 独立只读评审发现的 `internal/lang/rust/inspector.go` 边界缺陷：（1）移除 `rustLitRe` 中会跨表达式贪婪匹配的 raw string 正则，改为复用 `rawPrefix` 精确校验 `#` 配对且闭合符恰落于串尾，消除 `assert!(r#"a"# == got || got == r#"b"#)` 等合法组合断言的恒真误报；（2）在 `isTrivialCond` 与 `isTrivialMacro` 中统一对双参断言做 `trimParens`，并借助 `code` 抹去字符串后按括号与泛型层级切分顶层比较运算符（支持 `assert!("a<b" == "a<b")` 与 `foo::<i32>() == foo::<i32>()` 及 `&&`/`||` 优先拆解）；（3）补充 `internal/lang/rust/inspector_test.go` 回归用例覆盖 raw string 组合断言、括号包裹参数、含 `<` 字符串字面量、裸 `#[ignore]` / `#[should_panic]` 与 `#![cfg(test)]` 文件。

    ### T-310 清理 MOD-13 typescript.md 模板中的非存在路径反引号
    - Status: Todo
    - Kind: fix
    - Covers: AC-085-1
    - Design: MOD-13, ADR-051
    - Scope: internal/scaffold/templates/langs/typescript/files/docs/lang/typescript.md
    - Depends: T-307

    去掉 `internal/scaffold/templates/langs/typescript/files/docs/lang/typescript.md` 中对示意路径 package.json 与 node_modules/.bin 的行内代码反引号，避免 `harness init --lang typescript` 在空目录初始化后触发 `doc.02` 路径不存在告警（回归修复 `TestInit_AC_001_1_B1`）。

### T-310 清理 MOD-13 typescript.md 模板中的非存在路径反引号
- Status: Done
- Kind: fix
- Covers: AC-085-1
- Design: MOD-13, ADR-051
- Scope: internal/scaffold/templates/langs/typescript/files/docs/lang/typescript.md
- Depends: T-307

去掉 `internal/scaffold/templates/langs/typescript/files/docs/lang/typescript.md` 中对示意路径 package.json 与 node_modules/.bin 的行内代码反引号，避免 `harness init --lang typescript` 在空目录初始化后触发 `doc.02` 路径不存在告警（回归修复 `TestInit_AC_001_1_B1`）。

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
