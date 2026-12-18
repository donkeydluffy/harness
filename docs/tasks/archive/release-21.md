# 归档任务 Release 21

- Status: Approved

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

### T-314 修复 MOD-24 回环审批底栏多批次下操作按钮被裁切
- Status: Done
- Kind: fix
- Covers: AC-083-2
- Design: MOD-24, IF-087, ADR-050
- Scope: internal/preview/template.html, internal/preview/preview.js, internal/preview/server_test.go
- Depends:

修复 `internal/preview/template.html` 中 `footer.approve-bar` 固定高度覆盖 `.lb-bar` 且 `.lb-queue` 换行导致多批次时 `.lb-actions`（批准当前批次、跳过此批按钮）被视口裁切的缺陷：提高 `footer.approve-bar.lb-bar` 选择器优先级并固定单行弹性布局，将 `.lb-queue` 改为横向可滚动单行胶囊条（`flex-wrap: nowrap; overflow-x: auto`）且在 `internal/preview/preview.js` 渲染当前首位批次时自动滚动聚焦，确保任意多批次场景下操作按钮与校验码始终固定可见；在 `internal/preview/server_test.go` 补充回归断言。

### T-316 更新 MOD-02 AC-021-2/B1 集成测试改用无 Coverer 的 protobuf 语言
- Status: Done
- Kind: fix
- Covers: AC-021-2
- Design: MOD-02, IF-040, ADR-052
- Scope: internal/app/unit_integration_test.go
- Depends:

对照 `CHG-082` 对 `AC-021-2/B1` 的修订，将 `internal/app/unit_integration_test.go` 中 `TestUnit_AC_021_2_B1` 的测试夹具由 `python` 切换为无 `IF-040 Coverer` 的契约语言 `protobuf`，验证仅含不支持覆盖率采集语言源码的项目仍正确跳过 `unit.02`/`unit.03` 并输出告警，为 Python 补齐 `IF-040 Coverer` 铺平回归测试基线。

### T-323 更新 MOD-16 TestUnit_IF_031 无 Coverer 语言夹具为 protobuf
- Status: Done
- Kind: fix
- Covers: AC-021-2
- Design: MOD-16, IF-031, IF-040, ADR-052
- Scope: internal/toolrun/toolrun_test.go
- Depends:

对照 `CHG-082` 对 `AC-021-2/B1` 的修订及 `T-317` Python 补齐 `IF-040 Coverer` 后的行为，将 `internal/toolrun/toolrun_test.go` 中 `TestUnit_IF_031` 的 `Skipped` 语言夹具由 `python`（示意文件 internal/b/b.py）切换为无 `IF-040 Coverer` 的契约语言 `protobuf`（示意文件 internal/b/b.proto），恢复全量 `go test ./...` 绿灯。
