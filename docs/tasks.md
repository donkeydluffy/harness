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

## Release 22

### T-314 修复 MOD-24 回环审批底栏多批次下操作按钮被裁切
- Status: Done
- Kind: fix
- Covers: AC-083-2
- Design: MOD-24, IF-087, ADR-050
- Scope: internal/preview/template.html, internal/preview/preview.js, internal/preview/server_test.go
- Depends:

修复 `internal/preview/template.html` 中 `footer.approve-bar` 固定高度覆盖 `.lb-bar` 且 `.lb-queue` 换行导致多批次时 `.lb-actions`（批准当前批次、跳过此批按钮）被视口裁切的缺陷：提高 `footer.approve-bar.lb-bar` 选择器优先级并固定单行弹性布局，将 `.lb-queue` 改为横向可滚动单行胶囊条（`flex-wrap: nowrap; overflow-x: auto`）且在 `internal/preview/preview.js` 渲染当前首位批次时自动滚动聚焦，确保任意多批次场景下操作按钮与校验码始终固定可见；在 `internal/preview/server_test.go` 补充回归断言。

### T-315 实现 MOD-14 C# 测试有效性检查器（IF-041，覆盖 xUnit/MSTest/NUnit）
- Status: Done
- Covers: AC-086-1
- Design: MOD-14, IF-041, ADR-052
- Scope: internal/lang/csharp/csharp.go, internal/lang/csharp/csharp_test.go, internal/lang/csharp/inspector.go, internal/lang/csharp/inspector_test.go, internal/lang/lang_test.go
- Depends:

在 `internal/lang/csharp/` 新增 inspector.go 与 inspector_test.go 实现 `IF-041 Inspector`（`Tests` 方法），并同步扩展 `internal/lang/csharp/csharp.go` 的测试属性正则完整覆盖 xUnit（`[Fact]`、`[Theory]`）、MSTest（`[TestMethod]`、`[DataTestMethod]`）与 NUnit（`[Test]`、`[TestCase]`、`[TestCaseSource]`）三套测试框架；支持块体与表达式体测试方法并忽略非 `.cs` 文件，复用双视图扫描器排除注释与普通、逐字、插值、原始字符串干扰；识别 `Assert.*`、`StringAssert.*`、`CollectionAssert.*`、`Should.*`、`.Should()` 与 `[ExpectedException]` 断言及恒真表达式（全字面量或两侧相同表达式，排除含插值表达式的插值字符串），识别 `Skip`/`[Ignore]`/`[Explicit]` 及 `Assert.Skip`/`Assert.Ignore`/`Assert.Inconclusive` 跳过标记，提取 Moq（`new Mock<T>`）、NSubstitute（`Substitute.For<T>`）、FakeItEasy（`A.Fake<T>`）及含 `Mock`/`Mocks` 段的 `using` 导入映射；同步在 `internal/lang/lang_test.go` 新增 `TestInspectorFor_IF_041` 覆盖全部 8 门编程语言。

### T-316 更新 MOD-02 AC-021-2/B1 集成测试改用无 Coverer 的 protobuf 语言
- Status: Done
- Kind: fix
- Covers: AC-021-2
- Design: MOD-02, IF-040, ADR-052
- Scope: internal/app/unit_integration_test.go
- Depends:

对照 `CHG-082` 对 `AC-021-2/B1` 的修订，将 `internal/app/unit_integration_test.go` 中 `TestUnit_AC_021_2_B1` 的测试夹具由 `python` 切换为无 `IF-040 Coverer` 的契约语言 `protobuf`，验证仅含不支持覆盖率采集语言源码的项目仍正确跳过 `unit.02`/`unit.03` 并输出告警，为 Python 补齐 `IF-040 Coverer` 铺平回归测试基线。

### T-317 实现 MOD-14 Python 单元测试覆盖率采集器（IF-040）
- Status: Done
- Covers: AC-087-1
- Design: MOD-14, IF-040, ADR-052
- Scope: internal/lang/python/cover.go, internal/lang/python/cover_test.go, internal/lang/lang_test.go
- Depends: T-315, T-316

在 `internal/lang/python/` 新增 cover.go 与 cover_test.go 实现 `IF-040 Coverer`（`Coverage` 方法），并更新 `internal/lang/lang_test.go` 的 `TestCovererFor_IF_040` 将 `.py` 转为正向支持断言（保留 `.proto` 与 `README.md` 为不支持）：在语言工作目录 `root` 按本地虚拟环境（.venv、venv）→ 锁文件环境管理器（uv、poetry）→ 系统 PATH（pytest 或 python -m pytest）顺序探测运行入口；经独立临时目录与 `COVERAGE_FILE` 环境变量隔离产出 Cobertura XML 与 JUnit XML，绝不污染项目工作区与 `.harness/reports/`；按接口运行时提取字面过滤词传给 `-k` 并在解析 JUnit XML 后按原正则二次过滤测试名，解析 Cobertura XML 换算相对 `root` 路径并忽略 `root` 外与虚拟环境文件；缺工具、缺 pytest-cov 或缺失有效报告时返回带安装命令与错误输出末尾的非 0 错误；补充 cover_test.go 覆盖探测优先级、Cobertura/JUnit 解析、路径过滤、临时隔离与各类报错路径。

### T-318 实现 MOD-14 Java/Kotlin 单元测试覆盖率采集器（IF-040）
- Status: Done
- Covers: AC-087-2
- Design: MOD-14, IF-040, ADR-052
- Scope: internal/lang/java/cover.go, internal/lang/java/cover_test.go, internal/lang/lang_test.go
- Depends: T-317

在 `internal/lang/java/` 新增 cover.go 与 cover_test.go 实现 `IF-040 Coverer`（`Coverage` 方法），并更新 `internal/lang/lang_test.go` 的 `TestCovererFor_IF_040` 加入 `.java` 与 `.kt` 正向断言：在语言工作目录 `root` 自动探测 Maven（pom.xml，优先 mvnw 其次 mvn）与 Gradle（build.gradle 或 build.gradle.kts，优先 gradlew 其次 gradle），按接口运行传入对应测试过滤参数并在解析 JUnit XML 后用原正则二次过滤测试名；执行测试并生成 JaCoCo XML 覆盖率报告，绝不覆写 `.harness/reports/` 正式测试报告；解析单模块与多模块子工程 JaCoCo XML 的 `<line nr mi ci>` 并沿 src/main/java、src/main/kotlin 换算为相对 `root` 的源码路径；缺构建文件、缺构建工具、未配置 JaCoCo XML 插件或构建失败未产出报告时返回带安装或插件配置提示与错误输出末尾的非 0 错误；补充 cover_test.go 覆盖 Maven/Gradle 与 wrapper 探测、单/多模块 JaCoCo XML 与 JUnit XML 解析及报错路径。

### T-319 实现 MOD-14 C/C++ 单元测试覆盖率采集器（IF-040）
- Status: Done
- Covers: AC-087-3
- Design: MOD-14, IF-040, ADR-052
- Scope: internal/lang/cpp/cover.go, internal/lang/cpp/cover_test.go, internal/lang/lang_test.go
- Depends: T-318

在 `internal/lang/cpp/` 新增 cover.go 与 cover_test.go 实现 `IF-040 Coverer`（`Coverage` 方法），并更新 `internal/lang/lang_test.go` 的 `TestCovererFor_IF_040` 加入 `.cpp` 正向断言（覆盖全部 8 门编程语言）：在语言工作目录 `root` 校验 CMakeLists.txt 及 cmake、ctest 与覆盖率采集器（优先 gcovr，其次 lcov）；在独立临时构建目录附加 `--coverage` 标志执行 cmake 配置与构建、调用 ctest 输出 JUnit XML（按接口传 `-R <pattern>`），再经 gcovr 生成 Cobertura XML 或回退 lcov 生成 LCOV 报告解析语句行与已执行行，路径换算为相对 `root` 并忽略 `root` 外与临时构建目录文件，采集结束后清理临时目录且不改动项目已有构建目录与 `.harness/reports/`；缺少配置文件、工具或任一环节失败时返回带安装命令与错误输出末尾的非 0 错误；补充 cover_test.go 覆盖 gcovr/lcov 双路径、JUnit 解析、临时目录清理与报错路径。

### T-320 扩展 MOD-14 TypeScript/JavaScript Coverer 支持 Bun 与 node --test
- Status: Done
- Covers: AC-088-1
- Design: MOD-14, IF-040, ADR-052
- Scope: internal/lang/typescript/cover.go, internal/lang/typescript/cover_test.go
- Depends:

扩展 `internal/lang/typescript/cover.go` 的 `tsRunner` 运行器分派表与探测逻辑，将探测顺序升级为 Vitest → Jest → Bun（`bun test`）→ `node --test`：未探测到 Vitest 与 Jest 时，依据 package.json 的 `scripts.test` 或语言工作目录的 Bun 锁文件/配置文件探测 Bun（调用 `bun test --coverage --coverage-reporter=lcov --coverage-dir=<tmp> --reporter=junit --reporter-outfile=<tmp>`，按接口传 `-t`），依据 `scripts.test` 中的 `node` 与 `--test` 探测 `node --test`（调用 `node --test --experimental-test-coverage --test-reporter=lcov --test-reporter-destination=<tmp> --test-reporter=junit --test-reporter-destination=<tmp>`，按接口传 `--test-name-pattern`）；复用既有临时目录隔离、LCOV 与 JUnit 解析及路径过滤，缺可执行文件或 Node 版本不支持内置报告器时返回带安装或版本升级提示与错误输出末尾的非 0 错误；在 `internal/lang/typescript/cover_test.go` 补充探测优先级、Bun 与 `node --test` 正常及报错路径单测。

### T-321 同步 MOD-13 五门语言约定模板文档
- Status: Done
- Covers: AC-086-1, AC-087-1, AC-087-2, AC-087-3, AC-088-1
- Design: MOD-13, ADR-052
- Scope: internal/scaffold/templates/langs/csharp/files/docs/lang/csharp.md, internal/scaffold/templates/langs/python/files/docs/lang/python.md, internal/scaffold/templates/langs/java/files/docs/lang/java.md, internal/scaffold/templates/langs/cpp/files/docs/lang/cpp.md, internal/scaffold/templates/langs/typescript/files/docs/lang/typescript.md
- Depends: T-315, T-317, T-318, T-319, T-320

同步更新 `internal/scaffold/templates/langs/` 下 C#、Python、Java、C++ 与 TypeScript 五份语言约定模板文档：csharp.md 补充 xUnit/MSTest/NUnit 三框架测试识别及 `Inspector` 断言、跳过与 Moq/NSubstitute/FakeItEasy Mock 说明；python.md 补充 `harness check unit` 虚拟环境/uv/poetry/PATH 探测与 pytest-cov 前置插件说明；java.md 补充 Maven/Gradle 自动探测与 JaCoCo XML 插件配置说明；cpp.md 补充 CMake+CTest 临时隔离构建与 gcovr/lcov 覆盖率采集说明；typescript.md 补充 Bun 与 `node --test` 运行器探测顺序与 Node 版本要求说明（不给不存在的示意路径加行内代码反引号以避免 `doc.02` 告警）。

### T-322 完成 Release 22 端到端集成测试并切换 Current-Release 至 22
- Status: InProgress
- Covers: FR-086, FR-087, FR-088
- Design: MOD-02, IF-040, IF-041, ADR-052
- Scope: internal/app/release22_integration_test.go
- Depends: T-314, T-315, T-316, T-317, T-318, T-319, T-320, T-321

在 `internal/app/` 新增 release22_integration_test.go 端到端集成测试，完整覆盖 `FR-086`（`AC-086-1/N1,E1,E2,E3,B1`，验证 C# xUnit/MSTest/NUnit 测试下 `test.04`、`test.05`、`test.06` 生效且无跳过告警）、`FR-087`（`AC-087-1/N1,E1,E2,B1`、`AC-087-2/N1,E1,E2,B1`、`AC-087-3/N1,E1,E2,B1`，验证 Python/Java/C++ 的 `harness check unit`、`unit.02`、`unit.03`、子目录 cwd、报告隔离与缺失工具报错且无跳过告警）以及 `FR-088`（`AC-088-1/N1,N2,E1,B1`，验证 Bun 与 `node --test` 覆盖率采集及探测优先级）；验证全部测试通过后将 `docs/PRD.md` 的 `Current-Release` 切换为 `22` 并跑通全量 `harness check`（含 `lint`、`unit`、`smoke`、`ui`）。

### T-323 更新 MOD-16 TestUnit_IF_031 无 Coverer 语言夹具为 protobuf
- Status: Todo
- Kind: fix
- Covers: AC-021-2
- Design: MOD-16, IF-031, IF-040, ADR-052
- Scope: internal/toolrun/toolrun_test.go
- Depends:

对照 `CHG-082` 对 `AC-021-2/B1` 的修订及 `T-317` Python 补齐 `IF-040 Coverer` 后的行为，将 `internal/toolrun/toolrun_test.go` 中 `TestUnit_IF_031` 的 `Skipped` 语言夹具由 `python`（示意文件 internal/b/b.py）切换为无 `IF-040 Coverer` 的契约语言 `protobuf`（示意文件 internal/b/b.proto），恢复全量 `go test ./...` 绿灯。
