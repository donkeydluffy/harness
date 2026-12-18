# 进度记录

- Status: Draft
- Updated: 2026-11-26

任务变为 Done 时追加一条记录（AC-024-2）：标题为 `### <日期> T-n`，正文写结论与遗留问题。会话结束检查未通过的项也记在这里。

## 记录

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


### 2026-12-18 T-314
- 结论：Done。修复 `internal/preview/template.html` 与 `internal/preview/preview.js` 中多批次场景下回环审批底栏操作按钮被固定高度、换行或长标题裁切的缺陷：提高 `footer.approve-bar.lb-bar` 选择器优先级，将 `.lb-queue` 改为单行横向可滚动胶囊条并经容器 `qEl.scrollLeft` 自动聚焦当前批次（避免移动端纵向跳动），约束 `.lb-msg` 宽度并配 `title` 悬浮提示，同步强化 `@media(max-width:860px)` 响应式样式与 `internal/preview/server_test.go` 回归校验；经独立只读评审闭环修复后，`go test -race ./internal/preview/...`、`harness check ui`/`lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-315
- 结论：Done。在 `internal/lang/csharp/inspector.go` 实现 `IF-041 Inspector`（`Tests` 方法），完整覆盖 xUnit（`[Fact]`、`[Theory]`）、MSTest（`[TestMethod]`、`[DataTestMethod]`、`[ExpectedException]`）与 NUnit（`[Test]`、`[TestCase]`、`[TestCaseSource]`）三套测试框架，支持块体与表达式体测试方法并忽略非 `.cs`/XML 文件；复用双视图扫描器隔离注释与四类 C# 字符串，识别主流断言（含 FluentAssertions/Shouldly 与 NUnit `Assert.That` 约束）及恒真表达式、属性与函数体内跳过标记，以及 Moq/NSubstitute/FakeItEasy 与 Mock 命名空间映射；同步让 `csharp.go` 的 `TestNames`/`TestKind` 统一复用平衡括号扫描消除正则漏检分裂，新增 `inspector_test.go` 与 `internal/lang/lang_test.go` 的 `TestInspectorFor_IF_041` 覆盖全部 8 门编程语言；经独立只读评审修复 `global::` / 三元属性、`Is.True` 恒真、泛型初始化器与别名/父命名空间 Mock 边界后，`internal/lang/csharp` 覆盖率 85.7%，`internal/lang` 96.1%，`go test -race` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-316
- 结论：Done。按 `CHG-082` 对 `AC-021-2/B1` 的修订，将 `internal/app/unit_integration_test.go` 的 `TestUnit_AC_021_2_B1` 夹具从 `python` 切换为无 `IF-040 Coverer` 的契约语言 `protobuf`，`go test -race -v ./internal/app -run TestUnit_AC_021_2_B1` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-317
- 结论：Done。在 `internal/lang/python/cover.go` 实现 `IF-040 Coverer`（`Coverage` 方法）：按 `.venv`/`venv` → `uv.lock`/`poetry.lock` → 系统 PATH 严格优先级探测 pytest 运行入口，通过 `COVERAGE_FILE` 与独立临时目录隔离 Cobertura XML、JUnit XML 与 `.coverage` 数据文件（绝不污染工作区与 `.harness/reports/`）；按接口提取 `-k` 过滤词并在解析嵌套 JUnit XML 后用原正则二次过滤，解析 Cobertura XML 换算符号链接兼容的相对路径并忽略根外与虚拟环境目录；经独立只读评审修复退出码 2 收集期失败伴随非匹配 JUnit XML 防吞错边界后，新增 `cover_test.go`（`internal/lang/python` 覆盖率 92.8%）并更新 `internal/lang/lang_test.go` 的 `TestCovererFor_IF_040`，分两笔 ≤ 400 行提交，`go test -race` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-318
- 结论：Done。在 `internal/lang/java/cover.go` 实现 `IF-040 Coverer`（`Coverage` 方法）：在语言工作目录自动探测 Maven（优先 mvnw 其次 mvn）与 Gradle（优先 gradlew 其次 gradle），运行前清理遗留 JUnit/JaCoCo XML 与 `.exec` 防止串扰且绝不改动 `.harness/reports/`；支持 Maven `-Dtest=*#*<tok>*` + `-Dmaven.test.failure.ignore=true` 与 Gradle `test --tests *<tok>* jacocoTestReport --rerun-tasks --continue` 及 JUnit XML 正则二次过滤；解析单模块、多模块与聚合 `<group>` JaCoCo XML 沿 `src/main/java`/`src/main/kotlin` 换算相对路径；经独立只读评审修复 Gradle `--tests` 参数位置、精准 `noJaCoCo` 识别、多模块未匹配子模块退出判定及含 `build`/`target` 包名源码保护后，新增 `cover_test.go`（`internal/lang/java` 覆盖率 92.2%）并更新 `internal/lang/lang_test.go` 的 `TestCovererFor_IF_040`，分两笔 ≤ 400 行提交，`go test -race` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-319
- 结论：Done。在 `internal/lang/cpp/cover.go` 实现 `IF-040 Coverer`（`Coverage` 方法）：校验 `CMakeLists.txt` 及 cmake/ctest/gcovr/lcov 工具链，在独立临时构建目录附加 `--coverage` 标志完成配置编译与 CTest 执行（`--output-junit` 与 `-R` 过滤），优先 gcovr Cobertura XML 回退 lcov LCOV 报告解析，路径符号链接兼容且屏蔽临时构建目录（含 `TMPDIR` 位于根内）、`CMakeFiles/` 及根外路径，采集后清理临时目录且不改动已有 `build/` 与 `.harness/reports/`；新增 `cover_test.go`（`internal/lang/cpp` 覆盖率 91.2%）并更新 `internal/lang/lang_test.go` 的 `TestCovererFor_IF_040` 完成全部 8 门编程语言全量覆盖率接口断言；经独立只读评审双轴一次全通过，分两笔 ≤ 400 行提交，`go test -race` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-320
- 结论：Done。扩展 `internal/lang/typescript/cover.go` 的 `tsRunner` 分派表与探测逻辑，支持 Vitest → Jest → Bun（`bun test`）→ `node --test` 四运行器严格优先级探测，在临时目录预创建覆盖率输出目录并解析嵌套 `<testsuite>` JUnit XML 与 LCOV 报告（绝不覆写 `.harness/reports/`）；经独立只读评审修复 `node --test` 子目录测试文件合成包装节点路径后缀过滤、收紧 `bun.pluginHint` 与 `nodeTestRe` 跨命令分隔符并补充 `cover_test.go` 回归单测（`internal/lang/typescript` 覆盖率 85.2%），`go test -race`、`TestRelease21_AC_085_1` 与 `harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-321
- 结论：Done。同步更新 `internal/scaffold/templates/langs/` 下 `csharp.md`、`python.md`、`java.md`、`cpp.md` 与 `typescript.md` 五份语言约定模板文档（均未对不存在示意路径加反引号以符合 `doc.02`），补齐 C# 三框架测试与 `IF-041` 检查说明、Python/Java/C++ `IF-040` 覆盖率采集与前置配置说明以及 TypeScript 的 Bun/`node --test` 四运行器探测优先级；`go test ./internal/scaffold/...`、`go test ./internal/app -run TestInit`、`harness check lint`/`doc`/`unit.02` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-323
- 结论：Done。将 `internal/toolrun/toolrun_test.go` 中 `TestUnit_IF_031` 的无 `IF-040 Coverer` 语言 `Skipped` 夹具由 `python` 切换为契约语言 `protobuf`，全量 `go test -count=1 -json ./... > .harness/reports/go.jsonl`、`harness check lint` 与 `harness check unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-322
- 结论：Done。新增 `internal/app/release22_integration_test.go`（396 行）完整覆盖 Release 22 `FR-086`（`AC-086-1/N1,E1,E2,E3,B1`）、`FR-087`（`AC-087-1/N1,E1,E2,B1`、`AC-087-2/N1,E1,E2,B1`、`AC-087-3/N1,E1,E2,B1`）与 `FR-088`（`AC-088-1/N1,N2,E1,B1`）全部 21 条端到端验收用例并验证零工具链能力跳过告警；经独立只读评审加固 `r22UnitOK` 对 `IF-002` `EntryHit`/`Passed`/`Tests` 与 `MOD-02 == 100` 强断言、`COVERAGE_FILE` 真实覆写隔离校验、C# 注释与四类字符串伪断言独立验证以及 `.harness/reports/*.xml` 隔离校验后，全量 `go test -count=1 -json ./... > .harness/reports/go.jsonl`、`harness check lint`/`unit`/`smoke`/`ui` 均 0 违规通过（`docs/PRD.md` `Current-Release: 22` 随 Stage 1 审批切换）。
- 遗留：无。
