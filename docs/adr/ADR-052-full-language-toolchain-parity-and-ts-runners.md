# ADR-052 补齐全 8 门编程语言工具链能力齐平与 TypeScript Bun/node --test 扩展

- Status: Proposed
- Date: 2026-12-18
- Relates: FR-086, FR-087, FR-088, NFR-006, MOD-14, IF-040, IF-041, ADR-019, ADR-020, ADR-035, ADR-041, ADR-051

## 背景

Release 21（`ADR-051`）补齐了 Rust/Swift 测试有效性检查器（`IF-041`）与 TypeScript/JavaScript 的 Vitest/Jest 覆盖率采集器（`IF-040`）后，已注册的 8 门编程语言仍存在 4 处能力缺口：C# 缺少 `IF-041 Inspector`（导致 `test.04`/`test.05`/`test.06` 跳过 C#），Python、Java/Kotlin 与 C/C++ 缺少 `IF-040 Coverer`（导致 `unit.02`/`unit.03` 输出不支持覆盖率采集告警）。同时，TypeScript/JavaScript 生态中除 Vitest 与 Jest 外，Bun（`bun test`）与 Node 内置运行器（`node --test`）使用广泛，有必要复用 `ADR-051` 预留的运行器分派结构一并补齐。

## 决策

1. **复用既有扩展点与稳定接口（零 Breaking 变更、零模块依赖增长）**：
   - 沿用 `NFR-006`（`EXT-01`）与 `IF-040 Coverer`、`IF-041 Inspector` 既有签名，全部实现收敛在 `MOD-14`（`internal/lang/**`）内部，不新增扩展点、模块或模块间依赖边；`MOD-14` 保持 `Depends` 为空（`Fan-Out = 0`）。
   - `MOD-05` 规则层与 `MOD-16` 工具运行层均已完全经 `CovererFor`/`InspectorFor` 动态发现，无需改动任何生产规则代码；8 门编程语言齐平后，`FR-021` 的 `AC-021-2/B1` 不支持覆盖率采集边界用例由无 `Coverer` 的契约语言 `protobuf` 承接。

2. **C# `Inspector` 与三框架识别对齐（`FR-086`）**：
   - 在 `internal/lang/csharp/` 新增 inspector.go，复用已有 `scanCS` / `stripCSComments` / `code` 双视图扫描器（剥离注释及普通、逐字、插值、原始字符串，遵循 `ADR-019`）并同步扩展 csharp.go 的测试属性正则，完整覆盖 xUnit（`[Fact]`、`[Theory]`）、MSTest（`[TestMethod]`、`[DataTestMethod]`）与 NUnit（`[Test]`、`[TestCase]`、`[TestCaseSource]`）三套测试框架。
   - 同时支持块体（`{ ... }`）与表达式体（`=> ...;`）测试方法；跳过 `.xaml`、`.csproj` 等非 `.cs` 文件。
   - 断言识别：`Assert.*`、`StringAssert.*`、`CollectionAssert.*`、`Should.*`、`.Should()`（FluentAssertions / Shouldly）以及 MSTest `[ExpectedException]` 属性；单参或双参断言参数全为字面量（跳过含 `{...}` 插值表达式的插值字符串）或比较两侧表达式相同时判为恒真断言。
   - 跳过识别：`[Fact(Skip = ...)]`、`[Theory(Skip = ...)]`、`[Ignore]`、`[Explicit]` 属性及函数体内 `Assert.Skip`、`Assert.Ignore`、`Assert.Inconclusive` 调用。
   - Mock 识别：提取测试体或测试类中的 `new Mock<T>(...)`（Moq）、`Substitute.For<T>(...)`（NSubstitute）、`A.Fake<T>(...)`（FakeItEasy）类型参数 `T`（结合 `using` 与同文件命名空间解析）以及路径含 `Mock`/`Mocks` 段的 `using` 命名空间，返回可经 `csharp.Resolve` 定位到所属模块的导入路径供 `test.05` 判定。

3. **Python `Coverer`（`FR-087` / `AC-087-1`）**：
   - 在 `internal/lang/python/` 新增 cover.go 实现 `IF-040 Coverer`。
   - 运行入口探测顺序（在语言工作目录 `root` 内）：优先本地虚拟环境（.venv、venv 下的 pytest 或 python -m pytest），其次项目锁文件对应的环境管理器（存在 uv.lock 且 PATH 有 uv 时用 `uv run pytest`，存在 poetry.lock 且 PATH 有 poetry 时用 `poetry run pytest`），最后回退 PATH 中的 pytest 或 python3/python `-m pytest`。
   - 临时目录与环境隔离：每次采集创建独立临时目录，设置 `COVERAGE_FILE=<tmp>/.coverage`，运行 pytest 附加 `--cov=. --cov-report=xml:<tmp>/coverage.xml --junitxml=<tmp>/junit.xml`，绝不污染项目工作区覆盖率数据文件与 `.harness/reports/` 正式测试报告。
   - 按接口过滤：因 pytest 的 `-k` 接受子串表达式而非正则，先从 `pattern` 提取字面过滤词（如 `IF_002`）传给 `-k`，再在解析 JUnit XML 时按原正则二次精确过滤 `<testcase>` 名称（与 `csharp/cover.go` 一致）；解析 Cobertura XML 得到相对 `root` 的语句行与已执行行，忽略 `root` 外与虚拟环境（.venv、venv）内文件。
   - 错误语义：缺少 pytest 或 pytest-cov（缺覆盖率插件或未产出有效报告）返回非 0 并附 `pip install pytest pytest-cov` 安装提示与错误输出末尾。

4. **Java/Kotlin `Coverer`（`FR-087` / `AC-087-2`）**：
   - 在 `internal/lang/java/` 新增 cover.go 实现 `IF-040 Coverer`。
   - 构建工具探测（在 `root` 内）：存在 pom.xml 时选 Maven（优先项目根 mvnw / mvnw.cmd，其次 PATH 中的 mvn）；存在 build.gradle 或 build.gradle.kts 时选 Gradle（优先项目根 gradlew / gradlew.bat，其次 PATH 中的 gradle）；两者均不存在时返回非 0 配置提示。
   - 采集与隔离：
     - Maven：执行 `test jacoco:report`（按接口过滤时加 `-Dtest=*<token>*` 与 `-DfailIfNoTests=false`），同时支持通过临时目录或 Maven 构建目录读取 Surefire JUnit XML（target/surefire-reports/TEST-*.xml）与单/多模块 JaCoCo XML（target/site/jacoco/jacoco.xml），绝不写入 `.harness/reports/`。
     - Gradle：执行 `test jacocoTestReport`（按接口过滤时加 `--tests *<token>*`），读取 Gradle JUnit XML（build/test-results/test/TEST-*.xml）与单/多模块 JaCoCo XML（build/reports/jacoco/test/jacocoTestReport.xml），绝不写入 `.harness/reports/`。
     - 每次运行前清理同次调用的临时输出或仅读取本次运行后更新的报告，避免复用过期产物；解析 JUnit XML 后用传入正则二次过滤 `<testcase>` 名称。
   - JaCoCo XML 解析：读取 `<report><package name="..."><sourcefile name="..."><line nr="..." mi="..." ci="..."/>`，以 `mi + ci > 0` 为可执行语句行、`ci > 0` 为已执行行；将 `package/sourcefile` 依次在对应模块子目录与 `root` 下的 src/main/java、src/main/kotlin 目录中解析为相对 `root` 的真实源码路径。
   - 错误语义：缺构建工具可执行文件、未配置 JaCoCo 插件导致缺失 XML 报告、或构建失败未产出有效报告时返回非 0 并给出安装与 JaCoCo XML 插件配置提示及错误输出末尾。

5. **C/C++ `Coverer`（`FR-087` / `AC-087-3`）**：
   - 在 `internal/lang/cpp/` 新增 cover.go 实现 `IF-040 Coverer`。
   - CMake + CTest 隔离构建策略：校验 `root` 下存在 CMakeLists.txt 且 PATH 存在 cmake、ctest 及至少一个覆盖率采集器（优先 gcovr，其次回退 lcov）；每次采集在独立临时构建目录执行 `cmake -S <root> -B <tmp>/build -DCMAKE_C_FLAGS=--coverage -DCMAKE_CXX_FLAGS=--coverage -DCMAKE_EXE_LINKER_FLAGS=--coverage` 与 `cmake --build <tmp>/build`，绝不改动项目已有构建目录与 `.harness/reports/` 正式测试报告，采集结束后清理临时目录。
   - 测试与覆盖率采集：运行 `ctest --test-dir <tmp>/build --output-on-failure --output-junit <tmp>/junit.xml`（按接口过滤时加 `-R <pattern>`）；随后优先运行 `gcovr --root <root> --xml <tmp>/coverage.xml <tmp>/build` 解析 Cobertura XML，若 gcovr 缺失则回退 `lcov --capture --directory <tmp>/build --output-file <tmp>/lcov.info` 解析 LCOV（`SF:`/`DA:`）；路径规范化为相对 `root`（兼容符号链接），忽略 `root` 外与临时构建目录内的生成文件。
   - 错误语义：缺少 CMakeLists.txt、cmake、ctest、或 gcovr 与 lcov 均缺失，或配置/编译/采集任一环节失败且未产出有效报告时返回非 0 并附安装提示与错误输出末尾。

6. **TypeScript/JavaScript 扩展 Bun 与 `node --test` 运行器（`FR-088`）**：
   - 复用 `internal/lang/typescript/` 下 cover.go 的 `tsRunner` 分派表，将 `tsRunner` 拆分为逻辑名 `name` 与可执行文件名 `binName`（或提供 `resolveBin`），按严格优先级 **Vitest → Jest → Bun（`bun test`）→ `node --test`** 探测：
     - Vitest、Jest 探测条件与命令参数完全保持不变；
     - 未命中 Vitest/Jest 时，若 package.json 的 `scripts.test` 匹配 `\bbun\s+test\b` 或工作目录存在 bun.lock、bun.lockb、bunfig.toml，则探测为 Bun，调用 `bun test --coverage --coverage-reporter=lcov --coverage-dir=<covDir> --reporter=junit --reporter-outfile=<junitPath>`（按接口传 `-t <pattern>`）；
     - 否则若 `scripts.test` 匹配 `\bnode\b.*--test\b`，则探测为 `node --test`，调用 `node --test --experimental-test-coverage --test-reporter=lcov --test-reporter-destination=<covDir>/lcov.info --test-reporter=junit --test-reporter-destination=<junitPath>`（按接口传 `--test-name-pattern=<pattern>`）。
   - 两者均直接复用既有临时目录隔离、LCOV 解析器（`parseLCOV`）、JUnit 解析器（`tsJUnitCases`）与路径过滤逻辑（忽略 `root` 外与 `node_modules/`）。

7. **被否决的方案**：
   - **C# 仅支持 xUnit 与 MSTest、忽略 NUnit**：NUnit 在 .NET 存量工程中占比高，同步补齐 NUnit 属性与断言成本低且避免用户困惑。
   - **Python 仅支持全局 `pytest` 不探测 `.venv`/uv/poetry**：现代 Python 工程普遍隔离虚拟环境，直接调全局 pytest 会高频报缺依赖。
   - **C++ 要求复用项目已有 build 目录而非临时构建目录**：用户本地构建目录通常未开 `--coverage` 标志，直接复用会导致 0 覆盖率假失败或污染用户构建缓存；采用独立临时构建目录注入 `--coverage` 既保证 GCC/Clang 跨平台可采集，又确保零工作区污染。
   - **C++ 优先引入 `llvm-cov` 专有 profraw 流程替代 `--coverage` + gcovr/lcov**：GCC 与 Clang（含 macOS Apple Clang）均原生支持 `--coverage` 输出 `.gcno`/`.gcda`，经 gcovr/lcov 统一采集比绑定特定编译器二进制与 profdata 合并链路更稳定且兼容双编译器。
   - **在 `MOD-14` 引入第三方 XML/LCOV/AST 解析库**：违反 `ADR-019` 与最小外部依赖原则；Go 标准库 `encoding/xml` 配合轻量扫描即可完整解析 Cobertura XML、JaCoCo XML、JUnit XML 与 LCOV。

## 后果

- 全部 8 门已注册编程语言（Go、TypeScript/JavaScript、Python、Java/Kotlin、C/C++、Rust、Swift、C#）实现 `IF-040 Coverer` 与 `IF-041 Inspector` 100% 齐平，编程语言维度的工具链跳过告警清零。
- TypeScript/JavaScript 覆盖率采集全面覆盖 Vitest、Jest、Bun 与 `node --test` 四大主流运行器。
- 零 Breaking 接口变更，零新增外部依赖，模块依赖图与扇出无变化。
- 需同步更新 `MOD-13` 下 C#、Python、Java、C++ 与 TypeScript 五份语言约定模板文档，以及 `internal/app/unit_integration_test.go` 中 `TestUnit_AC_021_2_B1`（改用 `protobuf`）。
