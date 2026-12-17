# ADR-051 补齐 Rust/Swift 测试有效性检查器与 TypeScript/JavaScript 覆盖率采集

- Status: Proposed
- Date: 2026-12-17
- Relates: FR-084, FR-085, NFR-006, MOD-05, MOD-14, IF-040, IF-041, ADR-019, ADR-020, ADR-031, ADR-034, ADR-041

## 背景

Release 7（`ADR-031`）与 Release 9（`ADR-034`）新增 Rust 与 Swift 支持时为控制首批交付范围未实现 `IF-041 Inspector`，Release 3 拆分 `IF-040 Coverer` 后也仅在 Go、Rust、Swift、C# 实现而未覆盖 TypeScript/JavaScript。这导致包含 Rust、Swift 或 TypeScript 的多语言项目在运行 `harness check` 时始终存在 `[test.04]`、`[test.05]`（rust, swift）与 `[unit.02]`（typescript）三条工具链能力跳过告警。此外，Rust 惯用写法是将单元测试内联在 `src/**/*.rs` 源文件的 `#[cfg(test)] mod tests` 块中，而 `AC-059-4` 规定这类文件仍归为非测试源文件，既有 `MOD-05` 的 `inspectTests` 仅扫描 `Kind != NotTest` 的测试文件，无法覆盖内联测试。

## 决策

1. **复用既有语言扩展点与稳定接口（零 Breaking 变更、零模块依赖增长）**：
   - 严格沿用 `NFR-006`（`EXT-01`）与 `IF-040 Coverer`、`IF-041 Inspector` 既有签名，不新增代码扩展点，不新增模块或模块间依赖边；`MOD-05`（扇出 `11/11`）与 `MOD-14`（扇出 `0`）拓扑结构完全不变。

2. **Rust `Inspector` 与源文件内联 `#[cfg(test)]` 扫描**：
   - 在 `internal/lang/rust/` 目录新增 inspector.go，复用 `rust` 自带扫描器（剥离行注释、可嵌套块注释、普通/字节/raw 字符串与生命周期，遵循 `ADR-019`）实现 `IF-041 Inspector`：
     - 当 `TestKind(path, src) != NotTest`（`tests/**`、`*_test.rs`、`*_tests.rs`、`tests.rs`、`#![cfg(test)]`）时扫描全文件带 `#[test]` 或 `#[*::test]` 属性的函数；
     - 当 `TestKind(path, src) == NotTest`（普通 `.rs` 源文件）时仅扫描 `#[cfg(test)]` 属性修饰的 `mod ... { ... }` 块内的测试函数，避免误扫非测试业务代码。
   - 断言识别：`assert!`、`assert_eq!`、`assert_ne!`、`debug_assert!`、`debug_assert_eq!`、`debug_assert_ne!`、`assert_matches!` 及带 `#[should_panic]` 属性（含 `expected` 参数）的测试函数；参数全字面量或比较两侧相同表达式记为恒真断言；`#[ignore]` 与 `#[ignore = "..."]` 记为跳过标记；文件级与当前 `#[cfg(test)]` 块内 `use` 路径末段或导入符号含 `mock`（不区分大小写）的路径作为 mock 目标供 `test.05` 经 `Analyzer.Resolve` 判定。
   - `MOD-05` 内联扫描去硬编码（遵循 `ADR-041` 边界收敛原则）：`rust.Lang` 提供无参可选方法 `InspectsInlineTests() bool { return true }`（非 `MOD-14` 公开入口新增导出，不破坏 `IF-041` 签名）；`MOD-05` 的 `inspectTests` 通过局部窄接口断言该能力，仅对声明支持内联测试的语言在 `Kind == NotTest` 时调用 `in.Tests(f.Path, src)` 并按 `lang.Unit` 计入 `test.04`/`test.05`（`test.06` 已按 diff 扫描变更文件，自动生效）。

3. **Swift `Inspector` 识别策略**：
   - 在 `internal/lang/swift/` 目录新增 inspector.go，复用 `swift` 自带扫描器（剥离行/嵌套块注释、`"""` 多行字符串与 `#"…"#` 原始字符串）实现 `IF-041 Inspector`，识别 XCTest（`func test...`）与 Swift Testing（`@Test` 函数）。
   - 断言识别：`XCTAssert*`、`XCTFail`、`XCTUnwrap`、`#expect(...)`、`#require(...)`、`Issue.record(...)`；参数全字面量（含单参数比较表达式如 `#expect(1 == 1)`、`#expect(got == got)`）或双参数比较断言前两参相同记为恒真断言；函数体内调用 `XCTSkip`、`XCTSkipIf`、`XCTSkipUnless` 或 `@Test(.disabled(...))` 记为跳过标记；导入名以 `Mock` 开头或结尾（不区分大小写）的 `import` / `@testable import` 记为 mock 目标供 `test.05` 经 `Analyzer.Resolve` 判定。

4. **TypeScript/JavaScript `Coverer`（自动探测运行器与临时目录隔离）**：
   - 在 `internal/lang/typescript/` 目录新增 cover.go 实现 `IF-040 Coverer`，内部采用运行器分派结构（`tsRunner`），便于后续扩展 Bun 或 `node --test` 而无需改动对外接口。
   - 自动探测：在语言工作目录 `root`（由 `MOD-16` 按 `tools.typescript.cwd` 传入）读取 `package.json`（`devDependencies`、`dependencies`、`scripts.test`）与 `node_modules/.bin`，优先探测 Vitest，其次 Jest；执行时优先调用 `root/node_modules/.bin/<runner>`，其次回退 `PATH`。
   - 临时目录隔离（遵循 `ADR-041`）：每次采集创建独立临时目录输出覆盖率与 JUnit XML，绝不写入或覆盖项目 `.harness/reports/`：
     - Vitest：`vitest run --coverage --coverage.enabled=true --coverage.reporter=json --coverage.reporter=lcovonly --coverage.reportsDirectory=<tmp>/coverage --reporter=junit --outputFile=<tmp>/junit.xml`（按接口运行时附加 `-t <pattern>`）。
     - Jest：`jest --coverage --coverageReporters=json --coverageReporters=lcovonly --coverageDirectory=<tmp>/coverage --reporters=default --reporters=jest-junit`（设置环境变量 `JEST_JUNIT_OUTPUT_DIR=<tmp>`、`JEST_JUNIT_OUTPUT_NAME=junit.xml`，按接口运行时附加 `-t <pattern>`）。
   - 覆盖率解析：优先解析 Istanbul JSON 报告（coverage-final.json，由 `statementMap` 与 `s` 映射得出源码语句行与已执行行），缺失时回退解析 LCOV 报告（lcov.info，`SF:` / `DA:<line>,<hits>`）；将文件路径规范化为相对 `root`（兼容符号链接），忽略 `root` 外与 `node_modules/` 路径。
   - 错误语义：测试失败但临时 JUnit 与覆盖率报告均成功产出时返回 `passed=false` 与实际测试/覆盖率数据，由 `unit.01`/`unit.02` 报告测试失败；未探测到受支持运行器、可执行文件或覆盖率插件/JUnit 报告器（如 `@vitest/coverage-v8`、`@vitest/coverage-istanbul`、`jest-junit`）缺失、或命令执行异常未产出有效报告时返回非 0 错误并附明确安装命令与错误输出末尾。

5. **被否决的方案**：
   - **将含内联 `#[cfg(test)]` 的 `.rs` 文件 `TestKind` 改为 `Unit`**：违背 `AC-059-4`，会导致该源文件退出 `deps.*`、`if.*` 与变异测试检查。
   - **在 `MOD-05` 中对全部语言的 `NotTest` 文件无条件调用 `Inspector.Tests`**：TypeScript 等正则扫描器容易将普通业务代码中的 `regex.test("...")` 误判为测试函数且带来无谓扫描开销。
   - **在 `MOD-05` 中硬编码 `f.Lang.Name() == "rust"`**：违背 `ADR-041` 语言特性收口至 `MOD-14` 的原则；通过局部可选行为接口 `InspectsInlineTests() bool` 既零硬编码又零 Breaking 变更。
   - **在 `IF-041 Inspector` 公开接口签名上追加方法**：属于 Breaking 变更，会影响全部语言包与测试替身。
   - **TypeScript 仅支持单一运行器（如仅 Vitest）或要求项目手动配置覆盖率命令**：主流 TypeScript/JavaScript 项目在 Vitest 与 Jest 间并存，自动探测实现零配置接入且维持 `AC-061-2`（`unit` 采集不耦合 `tools.*.test`）。
   - **引入 tree-sitter、SwiftSyntax 或 TypeScript Compiler API**：破坏 `NFR-002` 单二进制分发与 `ADR-019` 轻量扫描原则。

## 后果

- `test.04`、`test.05` 与 `test.06` 正式覆盖 Rust（含独立测试文件与 `src/**/*.rs` 内联 `#[cfg(test)]` 块）与 Swift，`unit.02` 与 `unit.03` 正式覆盖 TypeScript/JavaScript（Vitest 与 Jest），原有 3 条固有工具链跳过告警清零。
- 零 Breaking 接口变更，零新增外部依赖，模块依赖图与扇出无变化。
- 同步更新 `MOD-13` 下的 Rust、Swift、TypeScript 语言约定模板文档，写明断言/跳过/Mock 识别与覆盖率前置插件说明。
