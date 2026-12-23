# MOD-14 lang 详细设计

- Status: Approved

## 职责

语言相关知识的唯一位置：文件归属、注释提取（区分字符串字面量）、测试分类。新增语言是扩展点 EXT-01。工具执行由 MOD-16 负责，CI 生成由 MOD-13 负责。

## 接口

### IF-003 Language
- Module: MOD-14
- Covers: FR-020, FR-031, FR-059, FR-062, FR-063

```go
// IF-003
type Language interface {
	Name() string
	Extensions() []string
	// Comments 返回源码中的注释及行号，字符串字面量中的内容不计入。
	Comments(src []byte) []Comment
	// TestKind 判定测试文件是单元测试还是集成测试；非测试文件返回 NotTest。
	TestKind(path string, src []byte) TestKind
	// TestNames 返回测试文件中声明的测试名，用于"静态声明但报告中缺失"的检查。
	TestNames(src []byte) []string
}
```

### IF-004 Registry
- Module: MOD-14
- Covers: FR-020, FR-031

```go
// IF-004
func Register(l Language)
func ForPath(path string) (Language, bool)
func All() []Language
```

### IF-034 Pack
- Module: MOD-14
- Covers: FR-014, FR-059, FR-061, FR-062, FR-063, FR-100

```go
// IF-034
type Tool struct {
	Cmd     string // 经 IF-061 在该语言的 cwd 下运行（IF-062）
	Output  string // files：每行一个文件名；lines：文件:行[:列]: 消息
	Install string // 安装命令提示
}
type Pack struct {
	SourcePaths  []string
	Test         string // 本地与 CI 共用的测试命令，不包含安装步骤
	Format, Lint Tool
	Mutation     Tool // 变异测试；Cmd 中的 {files} 替换为改动的源文件，Cmd 为空表示没有可用工具（AC-023-2）
	Runner       string // CI 运行该语言任务的默认机器，空为 ubuntu-latest（AC-061-1）
}
// Packer 是语言的可选接口；声明了语言配置包的语言才能在 init 与 lint 中使用。
type Packer interface{ Pack() Pack }
func PackFor(name string) (Pack, bool)
```

Rust 默认测试命令为 cargo nextest run --profile ci，读取项目 nextest 配置。工具缺失时返回安装提示。工具准备由 IF-020 在 CI 中独立生成，语言包不在本机启动安装器。

默认工具见 PRD FR-014 的表格。

### IF-046 Manifester
- Module: MOD-14
- Covers: FR-026, FR-059, FR-062, FR-063

```go
// IF-046
type Dependency struct {
	Ecosystem, Name, Version string
	Line                     int
	Indirect                 bool // 如 go.mod 中标注 // indirect 的依赖，不检查（AC-026-1/B1）
}
type PackageInfo struct {
	Exists         bool
	FirstPublished time.Time // 零值：包仓库不提供发布时间（vcpkg、conan），冷却期不适用
}
// Fetch 取 url 的响应体；资源不存在（404、410）时 found 为 false，网络错误与其他状态返回错误。
// 语言包只经它访问包仓库，不引入网络包（NFR-001）；实现在 MOD-20（IF-051），测试中替换为本地数据。
type Fetch func(ctx context.Context, url string) (body []byte, found bool, err error)
// Manifester 是语言的可选接口：识别依赖清单文件、解析直接依赖、查询包仓库（ADR-025）。
type Manifester interface {
	Manifests() []string  // 清单文件名模式，如 go.mod、package.json、requirements*.txt
	Ecosystems() []string // 负责的生态，如 go、npm
	Dependencies(path string, src []byte) []Dependency
	Lookup(ctx context.Context, fetch Fetch, ecosystem, name string) (PackageInfo, error)
}
func ManifesterFor(path string) (Manifester, bool)
func ManifesterForEcosystem(ecosystem string) (Manifester, bool)
```

| 语言 | 清单文件 | 生态 | 包仓库 |
|---|---|---|---|
| Go | go.mod | go | Go module proxy（`proxy.golang.org`，取最早版本的时间） |
| TypeScript/JavaScript | package.json（dependencies、devDependencies） | npm | npm registry（`time.created`） |
| Python | pyproject.toml、requirements*.txt | pypi | PyPI JSON API（最早发布文件的上传时间） |
| Java/Kotlin | pom.xml、build.gradle、build.gradle.kts | maven | Maven Central 搜索接口（最早版本的时间） |
| C/C++ | vcpkg.json、conanfile.txt、conanfile.py | vcpkg、conan | vcpkg 与 conan-center 仓库中是否存在该包，不取发布时间 |
| Rust（Release 7） | Cargo.toml（dependencies、dev-dependencies、build-dependencies、workspace.dependencies） | crates | crates.io API（crate 的 `created_at`） |
| Swift（Release 9） | Package.swift（`.package(url:)`，跳过 `.package(path:)`） | swiftpm | `git ls-remote` 校验仓库存在，冷却期不适用 |
| C#（Release 9） | `*.csproj`（PackageReference）、Directory.Packages.props（PackageVersion） | nuget | NuGet v3 Registration API（最早版本的 `published`） |

### IF-035 Analyzer
- Module: MOD-14
- Covers: FR-008, FR-009, FR-018, FR-050, FR-059, FR-062, FR-063, FR-072

```go
// IF-035
type Import struct{ Path string; Line int }
type Decl struct {
	ID        string // 锚点上的编号（IF-n 或 EVT-n）
	File      string
	Line      int    // 锚点行
	EntryLine int    // 函数或方法体的第一行；类型声明与契约为 0
	Signature string // 去掉注释与函数体、空白规范化后的声明；EVT-n 含完整 Payload 字段定义
}
// Analyzer 是语言的可选接口：import 与锚点声明的静态提取（ADR-019、ADR-044）。
type Analyzer interface {
	Imports(src []byte) []Import
	// ModuleDecl 返回模块声明文件（如 go.mod）中的模块路径及其行号；不是该文件时 ok 为 false。
	ModuleDecl(path string, src []byte) (mod string, line int, ok bool)
	// Anchors 返回 harness:IF-n 与 harness:EVT-n 锚点紧随的声明；锚点后不是声明时 Signature 为空。
	Anchors(path string, src []byte) []Decl
	// Resolve 把文件 from 中的 import 路径解析为仓库相对路径（目录或文件）；标准库与第三方包 ok 为 false。
	// 相对 import（如 ./a、../b）按 from 所在目录解析。
	Resolve(root, from, importPath string) (target string, ok bool)
}
func AnalyzerFor(path string) (Analyzer, bool)
```

覆盖率采集在 IF-040 Coverer 中，语言可以只实现 Analyzer（静态提取）而不实现 Coverer。

### IF-040 Coverer
- Module: MOD-14
- Covers: FR-021, FR-059, FR-061, FR-062, FR-063, FR-085, FR-087, FR-088

```go
// IF-040
// Coverer 是语言的可选接口：运行单元测试并采集行覆盖率（ADR-013、ADR-014）。全部 8 门编程语言均已实现：Go、Rust（Release 7，ADR-031）、Swift 与 C#（Release 9，ADR-034、ADR-035）、TypeScript/JavaScript（Release 21/22，ADR-051、ADR-052）及 Python、Java/Kotlin、C/C++（Release 22，ADR-052）。
type Coverer interface {
	// Coverage 运行名称匹配 pattern 的单元测试，返回结果、已执行的行与全部含语句的行（文件 -> 行号）；
	// pattern 为空时运行全部测试（含集成测试），并合并测试经 HARNESS_COVERDIR 收集的子进程覆盖率。
	// root 为该语言的工作目录（IF-062 的 Cwd 对应的绝对路径），返回的文件路径相对 root（AC-061-2）。
	Coverage(root, pattern string) (passed bool, tests []string, executed, statements map[string][]int, err error)
}
func CovererFor(path string) (Coverer, bool)
```

### IF-041 Inspector
- Module: MOD-14
- Covers: FR-022, FR-084, FR-086

```go
// IF-041
type Assertion struct {
	Line    int
	Trivial bool // 恒真：参数全是字面量，或比较两侧是同一表达式
}
type TestFunc struct {
	Name       string
	Line       int
	Assertions []Assertion
	Skipped    bool     // 带跳过标记
	Mocks      []string // 被 mock 的目标，写法与 import 路径相同，可用 Resolve 解析
	Helper     bool     // 测试辅助函数（参数含测试上下文，名称不是测试函数）
	Calls      []string // 把测试上下文传入的同包函数名，供规则跨文件追踪辅助函数
}
// Inspector 是语言的可选接口：从测试文件提取测试函数、断言、跳过标记与 mock（ADR-020）。
type Inspector interface {
	Tests(path string, src []byte) []TestFunc
}
func InspectorFor(path string) (Inspector, bool)
```

### IF-064 Exporter
- Module: MOD-14
- Covers: FR-068

```go
// IF-064
type Export struct {
	Name   string // 导出符号名
	Kind   string // 声明类别：fn / type / const / var 等
	Line   int    // 声明所在行号
	Anchor string // 紧邻上方注释中的 harness:IF-n 编号，无则为空
}
// Exporter 是语言的可选接口：提取源文件对外公开的导出声明及其接口锚点（ADR-040）。
type Exporter interface {
	Exports(path string, src []byte) []Export
}
func ExporterFor(path string) (Exporter, bool)
```

Go（`go/parser` 提取导出的函数、类型、常量与变量声明及文档注释）、Rust（顶层 `pub` 声明，不含 `pub(crate)`/`pub(super)`）、TypeScript/JavaScript（顶层 `export` 声明）与 Swift（顶层 `public`/`open` 声明）实现该接口；其余语言暂不实现，`if.05` 自动跳过。

### IF-065 Artifacts
- Module: MOD-14
- Covers: FR-069

```go
// IF-065
// Artifacts 是语言的可选接口：声明该语言生态的构建/依赖缓存目录与依赖锁文件名（ADR-041）。
type Artifacts interface {
	BuildDirs() []string // 构建或依赖缓存目录名（如 target、.build、node_modules、dist、vendor、__pycache__、bin、obj）
	Lockfiles() []string // 依赖锁文件名（如 go.sum、Cargo.lock、package-lock.json、pnpm-lock.yaml、yarn.lock、Package.resolved、packages.lock.json）
}
func AllBuildDirs() []string
func IsLockfile(path string) bool
```

### IF-066 ReportMatcher
- Module: MOD-14
- Covers: FR-069

```go
// IF-066
// ReportMatcher 是语言的可选接口：封装各语言测试框架的报告名归一化与集成测试/套件匹配规则（ADR-041）。
type ReportMatcher interface {
	// NormalizeReportName 将测试报告中的测试名归一化为可与源码 TestNames 匹配的候选名列表（按优先级排序）。
	NormalizeReportName(name string) []string
	// MatchReportSuite 判断报告中的 suite/classname 是否对应静态测试文件 file。
	MatchReportSuite(suite, file string) bool
}
func ReportMatcherFor(path string) (ReportMatcher, bool)
```

各语言封装自己的报告匹配规则：Go 负责 `/` 子测试切分与包路径匹配；TypeScript/JavaScript 负责 ` > ` 套件前缀裁剪且不按 `/` 误切分测试名；Rust 负责 `::` 路径裁剪；Swift 负责顶层目标名（`TargetName`）与套件名（`TargetName.SuiteName`）按 `Tests/<TargetName>/` 匹配；C# 负责 `.` 命名空间与参数裁剪。未实现该接口的语言使用通用的括号/分隔符裁剪回退。

## 内部设计

- `internal/lang/registry.go` 只包含各语言包的注册调用，每种语言一行。
- Release 1 提供 `internal/lang/golang/`：用 `go/scanner` 提取注释；`*_integration_test.go` 或含 `//go:build integration` 的文件为集成测试。
- Release 2：五种语言都实现 Packer（原 `internal/scaffold/templates/langs/<语言>/pack.json` 的数据移入各语言包）；只有 Go 实现 Analyzer：`go/parser` 解析 import 与声明，`go test -run <pattern> -coverprofile -coverpkg=./...` 采集覆盖率。
- Release 3：Analyzer 拆出 Coverer（IF-040），Go 实现 Analyzer、Coverer、Inspector；TypeScript/JavaScript、Python、Java/Kotlin、C/C++ 实现 Analyzer 与 Inspector。非 Go 语言用手写的轻量扫描器（ADR-019），共用 `internal/lang/textscan` 的注释与字符串剥离，按语言规则逐 token 识别：

  | 语言 | import | Resolve | 锚点声明的签名 |
  |---|---|---|---|
  | TypeScript/JavaScript | `import ... from "x"`、`export ... from "x"`、`require("x")`、`import("x")` 中的字面量 | 以 `.` 开头的相对路径按 from 所在目录解析，补全扩展名与 `index`；其余视为第三方 | 锚点后的 function、class、interface、type、enum、`export const` 声明，到函数体或类体的 `{`（不含）为止；type 到 `;` 为止 |
  | Python | `import a.b`、`from a.b import c`、`from . import c` | 相对 import 按包目录解析；绝对 import 依次在项目根与语言配置包的源码目录下找 `a/b.py` 或 `a/b/` | 锚点后的 def、async def、class 行（含装饰器，到行末 `:` 为止） |
  | Java/Kotlin | `import a.b.C;`、`import a.b.*` | 包名转为目录，依次在 `src/main/java`、`src/main/kotlin`、项目根下查找 | 锚点后的类、接口、方法声明，到 `{` 为止（含注解） |
  | C/C++ | `#include "x.h"`；`<...>` 视为系统头文件 | 依次在 from 所在目录、项目根下查找 | 锚点后的函数原型、struct、class、typedef，到 `{` 或 `;` 为止 |

  条件 import、宏展开、动态拼接的路径、TypeScript 的 `paths` 别名认不出来，按第三方处理，不报告依赖违规；这些限制写进 init 生成的语言说明。签名规范化：去注释、连续空白合并为一个空格、去掉 `{` 前的空白。
- 契约文件（FR-018）：protobuf 注册为语言 `protobuf`（扩展名 `.proto`），这次扩展按 EXT-01 进行，作为 NFR-006 的示例语言（只改动 `internal/lang/protobuf/**` 与 `internal/lang/registry.go`）：import 为 `import "x.proto"`，锚点为 `// harness:IF-n` 后的 `service`、`rpc`、`message`，签名到 `{` 或 `;` 为止。OpenAPI 注册为语言 `openapi`，文件名须为 `openapi*.yaml|yml|json` 或 `*.openapi.yaml|yml|json`（语言用可选的 `Patterns()` 按文件名匹配，ForPath 先按文件名匹配再按扩展名匹配，其他 YAML/JSON 文件不算源文件）；锚点为 operation 下的 `x-harness-interface: IF-n`，签名为 `<METHOD> <path>` 加该 operation 的缩进块（JSON 为对象文本），去注释与 `x-harness-interface` 行、键按原顺序、空白规范化。不引入 YAML 库（ADR-019）。
- Inspector 的断言、跳过与 mock 识别（ADR-020）：

  | 语言 | 测试函数 | 断言 | 跳过 | mock |
  |---|---|---|---|---|
  | Go | `func TestX(t *testing.T)` | `t.Error*`、`t.Fatal*`、`assert.*`、`require.*` 调用 | `t.Skip*` | import 路径的最后一段以 `mock` 开头或结尾的包 |
  | TypeScript/JavaScript | `test(`、`it(` | `expect(`、`assert` 调用 | `.skip(`、`xit(`、`xtest(` | `jest.mock("x")`、`vi.mock("x")` 的参数 |
  | Python | `def test_*`、`unittest` 的 `test*` 方法 | `assert` 语句、`self.assert*`、`pytest.raises` | `@pytest.mark.skip*`、`@unittest.skip*` | `patch("a.b.c")`、`mock.patch.object` 的目标模块 |
  | Java/Kotlin | `@Test` 方法 | `assert*`、`assertThat`、`verify` | `@Disabled`、`@Ignore` | `@Mock` 字段的类型、`mock(X.class)` 中 X 所在的包 |
  | C/C++ | `TEST(`、`TEST_F(` | `EXPECT_*`、`ASSERT_*` | `GTEST_SKIP`、名称以 `DISABLED_` 开头 | gmock 的 `MOCK_METHOD` 所在类继承的类型（取其 include） |
  | Rust（Release 21） | `#[test]`、`#[*::test]` 函数（独立测试文件全文件扫描；普通 `.rs` 源文件仅扫描内联 `#[cfg(test)]` 块） | `assert!`、`assert_eq!`、`assert_ne!`、`debug_assert*!`、`assert_matches!` 及 `#[should_panic]` 属性 | `#[ignore]`、`#[ignore = "..."]` | `use` 路径末段或导入符号含 `mock`（不区分大小写）的仓库内路径 |
  | Swift（Release 21） | `func test...`（XCTest）、`@Test` 函数（Swift Testing） | `XCTAssert*`、`XCTFail`、`XCTUnwrap`、`#expect(...)`、`#require(...)`、`Issue.record(...)` | `XCTSkip`、`XCTSkipIf`、`XCTSkipUnless`、`@Test(.disabled(...))` | 导入名以 `Mock` 开头或结尾（不区分大小写）的 `import` / `@testable import` |
  | C#（Release 22） | xUnit（`[Fact]`、`[Theory]`）、MSTest（`[TestMethod]`、`[DataTestMethod]`）、NUnit（`[Test]`、`[TestCase]`、`[TestCaseSource]`）块体与表达式体方法 | `Assert.*`、`StringAssert.*`、`CollectionAssert.*`、`Should.*`、`.Should()`、`[ExpectedException]` | `[Fact(Skip=...)]`、`[Theory(Skip=...)]`、`[Ignore]`、`[Explicit]`、`Assert.Skip`/`Ignore`/`Inconclusive` | `new Mock<T>`（Moq）、`Substitute.For<T>`（NSubstitute）、`A.Fake<T>`（FakeItEasy）及含 `Mock`/`Mocks` 段的 `using` 命名空间 |

  Go 的测试辅助函数为参数含 `*testing.T` 或 `testing.TB` 的非测试函数，Tests 一并返回（Helper 为 true）；测试函数与辅助函数把测试上下文 `t` 作为参数调用的同包函数记入 Calls。规则按目录汇总同包文件，沿 Calls 传递地查找：调用的辅助函数含非恒真断言时，这次调用算一个非恒真断言；辅助函数的断言全是恒真时算恒真。其他语言的 Calls 暂为空。
  Go 中 `if ... { t.Fatal }` 形式的断言按 `t.Fatal` 计数；只在条件为字面量 `true`/`false`，或断言参数全是字面量（如 `assert.True(t, true)`、`expect(1).toBe(1)`）、比较两侧是同一表达式时记为恒真。
- 变异测试工具（IF-034 的 `Mutation`，`Output` 为 `text`）：Go `go-mutesting {files}`；TypeScript/JavaScript `npx stryker run --mutate {files}`；Python `mutmut run --paths-to-mutate {files}`；Java/Kotlin `mvn -q org.pitest:pitest-maven:mutationCoverage`（PIT 不按文件过滤，对整个项目运行）；C/C++ 为空；Rust `cargo-mutants mutants` 加每个文件的 `-f`（Release 7）。项目配置 `tools.<语言>.mutation` 可覆盖。
- Release 7：Rust 按 EXT-01 新增（FR-059，ADR-031），语言包在 Rust 语言包目录（internal/lang 下的 rust 子目录），模板在 init 模板的 langs 下的 rust 子目录，语言注册表登记一行；实现 Language、Packer、Analyzer、Manifester、Coverer，不实现 Inspector（test.04、test.05 对 Rust 测试不检查断言）。
  - 注释与字符串：自带扫描器，不改 textscan。识别 `//`（含 `///`、`//!`）与可嵌套的 `/* */`；跳过普通字符串、字节字符串与 raw string（`r#"…"#`，`#` 个数配对）；单引号后紧跟标识符且其后不是 `'` 时为生命周期或标签，不是字符字面量。
  - TestKind：tests 目录下的 .rs 为集成测试；首个条目为 `#![cfg(test)]`、或文件名为 tests.rs、以 _test.rs 或 _tests.rs 结尾的为单元测试；含内联 `#[cfg(test)] mod tests` 的源文件仍为源文件（harness 的规则会跳过测试文件的 import 与锚点）。TestNames：`#[test]` 或路径以 `::test` 结尾的属性（如 `#[tokio::test]`）后的 fn 名。
  - Pack：SourcePaths 为 `src/**`、`tests/**`、`crates/**`；Format `cargo fmt --check --message-format short`（files，输出绝对路径，由 IF-030 转为仓库相对路径）；Lint `cargo clippy --message-format=short -- -D warnings`（lines）；Test 先准备工具：没有 cargo 时用 rustup 安装 stable 最小工具链（含 clippy、rustfmt、llvm-tools-preview）并 source cargo 的环境文件，已有 rustup 时补装 llvm-tools-preview，再下载 cargo-nextest 与 cargo-llvm-cov 的 x86_64 Linux 预编译包到 cargo 的 bin 目录，最后运行 `cargo nextest run --profile ci`（ADR-031）；Mutation `cargo-mutants mutants` 加每个改动文件的 `-f <文件>`（直接调用 cargo-mutants，未安装时能被识别）。
  - 测试报告：init 生成的 nextest 配置中 `[profile.ci.junit]` 的 path 指向 .harness/reports/rust.xml（nextest 的 path 相对于 target/nextest/ci，写作上溯三级的相对路径），本地与 CI 运行同一条命令即得到报告。nextest 的 store 目录默认为工作区根下的 target/nextest，与 cargo 的 target 目录设置（CARGO_TARGET_DIR、cargo-llvm-cov 的 llvm-cov-target）无关；项目在 nextest 配置中改了 `[store] dir` 时由项目改写该路径。
  - Analyzer：Imports 返回 `use` 路径（展开 `{}` 分组的第一级，取到最后一个 `::` 之前的模块路径）与 `mod x;`（记为 `mod:x`），`mod x { … }` 内联模块不产生 import；内联模块中的 use 路径开头的 super 先抵消内联层数，指向内联模块自身的路径记为 self（本文件）。Resolve：从 from 向上找最近的 Cargo.toml 定 crate 根，模块根为其 src；`crate::a::b` 依次尝试 src/a/b.rs、src/a/b/mod.rs、src/a.rs、src/a/mod.rs，取最长匹配；`self::`、`super::` 按 from 的模块路径（lib.rs、main.rs、mod.rs 为所在目录，其余为去掉扩展名的同名目录）换算；`mod:x` 解析为模块目录下的 x.rs 或 x/mod.rs；首段与该 crate 的 Cargo.toml 中带 path 的依赖名（`-` 换成 `_`，或 package 改名）一致时解析为该依赖目录的 src，再按其余路径查找；其余为标准库或第三方。没有匹配的子模块文件时解析为查找根对应的模块文件（crate 根为 lib.rs 或 main.rs，其他为同名 .rs 或 mod.rs），模块文件也不存在时为目录。ModuleDecl：Cargo.toml 的 [package] name。Anchors：锚点后的 `pub`（含 `pub(crate)`）fn、trait、struct、enum、type，签名到 `{` 或 `;` 为止，属性行不计入；EntryLine 为 fn 体 `{` 之后的第一行。
  - Manifester：按行扫描 TOML，不引入 TOML 库（ADR-019）。识别四个依赖段、`[dependencies.x]` 形式的子表与 `x = "1"`、`x = { version = "1" }` 形式；含 path、git 或 `workspace = true` 的不返回。Lookup 请求 crates.io 的 crates 接口，404 为不存在，首次发布时间取 `crate.created_at`；User-Agent 由 IF-051 设置。
  - Coverer：`cargo llvm-cov nextest --profile ci --json`，按接口运行时加 nextest 过滤表达式 `-E 'test(/<pattern>/)'`；从 llvm-cov JSON 导出的各文件 segments 取含计数的行为 statements、计数大于 0 的行为 executed，路径转为仓库相对路径；测试名与是否通过从同一次运行的 JUnit 报告读取，报告位置为 store 目录（默认工作区根下的 target/nextest，nextest 配置的 `[store] dir` 可改）下的 ci 目录拼上 `[profile.ci.junit]` 的 path。用了 `--ignore-run-fail`，测试失败时退出码仍为 0；退出码非 0 表示 cargo-llvm-cov 本身失败（如缺少 llvm-tools），返回错误并附上输出的最后几行。cargo-llvm-cov 自动收集测试启动的同一工作区二进制的覆盖率，不需要 HARNESS_COVERDIR。
- Release 8（ADR-033）：Pack 新增 Runner，现有语言都为空（ubuntu-latest）。Coverer 的 root 由 toolrun 传入该语言的 cwd；Go 与 Rust 的实现已按 root 计算相对路径，不需要改动。
- Release 9：Swift（FR-062，ADR-034）与 C#（FR-063，ADR-035）均按 EXT-01 新增，各自只新增语言包目录、init 模板目录并在语言注册表登记一行；均实现 Language、Packer、Analyzer、Manifester、Coverer，不实现 Inspector。
  - Swift（internal/lang 下的 swift 子目录）：
    - 注释与字符串：自带扫描器，识别 `//`、`///` 与可嵌套 `/* */`，跳过普通字符串、`"""` 多行字符串与 `#` 个数配对的 `#"…"#` 原始字符串。
    - TestKind 与 TestNames：`Tests` 目录下测试目标目录名以 `IntegrationTests` 结尾的为集成测试，其余 `Tests` 下目录为单元测试；TestNames 提取 `func test...` 与带 `@Test` 属性的函数名。
    - Pack：SourcePaths 为 `Sources/**`、`Tests/**`；Runner 为 `macos-latest`；Format `swift format lint --strict --recursive .`（lines）；Lint `swiftlint lint --strict`（lines）；Test `mkdir -p .harness/reports && swift test --xunit-output .harness/reports/swift.xml`；Mutation 为空。
    - Analyzer：Imports 提取 `import` 与 `@testable import`；Resolve 读取 Package.swift（及 `.package(path:)` 引入的本地包的 Package.swift），匹配同包 target 目录（默认 `Sources/<target>`，支持显式 `path:`）与本地包 product 对应的源码目录，其余视为系统框架或远程包；ModuleDecl 取 Package.swift 的包 `name`；Anchors 提取锚点后的 `public` 或 `open` 的 `func`、`protocol`、`struct`、`class`、`enum` 声明到 `{` 为止，EntryLine 为函数体 `{` 后第一行。
    - Manifester：解析 Package.swift 中的 `.package(url: ...)`（跳过 `.package(path: ...)`），去掉协议与 `.git` 后缀作为包名，生态 `swiftpm`；Lookup 用 `git ls-remote --heads` 校验仓库存在，FirstPublished 为零值（冷却期不适用）。
    - Coverer：运行 `swift test --enable-code-coverage --xunit-output <临时 JUnit>`（按接口运行时加 `--filter <pattern>`），读取 `swift test --show-codecov-path` 指向的 llvm-cov JSON 导出计算 statements 与 executed 行，测试结果取同一次运行的 JUnit 报告。
  - C#（internal/lang 下的 csharp 子目录）：
    - 扩展名与注释：扩展名 `.cs`、`.xaml`、`.csproj`；`Comments` 按内容前导非空白字符分派：以 `<` 开头按 XML 提取 `<!-- -->`，其余按 C# 扫描 `//`、`///`、`/* */` 并跳过普通、逐字（`@"…"`）、插值（`$"…"`、`@$"…"`、`$@"…"`）与原始（`"""…"""`）字符串。
    - TestKind 与 TestNames：所在 `.csproj` 文件名或项目目录名以 `IntegrationTests` 结尾的为集成测试，其余含测试 SDK 引用或项目名以 `Tests` 结尾的为单元测试；TestNames 提取带 `[Fact]`、`[Theory]`、`[TestMethod]` 属性的方法名。
    - Pack：SourcePaths 为 `src/**`、`tests/**`、`**/*.cs`、`**/*.xaml`；Runner 为 `windows-latest`；Format `dotnet format --verify-no-changes`（lines）；Lint `dotnet build -warnaserror`（lines）；Test `dotnet test --logger "junit;LogFilePath=.harness/reports/csharp.xml"`；Mutation `dotnet-stryker $(printf -- '-m %s ' {files})`（安装提示 `dotnet tool install -g dotnet-stryker`）。
    - Analyzer：Imports 对 `.cs` 提取 `using` 指令、对 `.csproj` 提取 `<ProjectReference Include="...">`；Resolve 扫描各 `.csproj` 的 `<RootNamespace>`（缺省取项目名）把命名空间最长前缀解析到项目目录，对 `ProjectReference` 按相对路径解析到被引用项目目录，系统与 NuGet 命名空间不解析；ModuleDecl 取 `.csproj` 的项目名（或 `AssemblyName`）；Anchors 提取锚点后的 `public` 类型或成员声明到 `{`、`=>` 或 `;` 为止，EntryLine 为方法体 `{` 后第一行或 `=>` 所在行。
    - Manifester：解析 `*.csproj` 的 `<PackageReference>` 与 `Directory.Packages.props` 的 `<PackageVersion>`，生态 `nuget`；Lookup 经 Fetch 请求 NuGet v3 Registration API 取最早版本的 `published` 时间，404 为不存在。
    - Coverer：运行 `dotnet test --collect:"XPlat Code Coverage" --results-directory <临时目录> --logger "junit;LogFilePath=<临时目录>/junit.xml"`（按接口运行时将 `pattern` 转为字面量传给 `--filter "FullyQualifiedName~<token>"` 并按原正则过滤 JUnit 测试名），用标准库 `encoding/xml` 解析 Cobertura XML 得到 statements 与 executed 行。
- Release 16 领域事件锚点与 Payload 签名提取（FR-072，ADR-044）：
  - 复用 `IF-035 Analyzer.Anchors`（接口签名保持不变），在全部 8 种编程语言（Go、TypeScript/JavaScript、Python、Java/Kotlin、C/C++、Rust、Swift、C#）中将锚点正则扩展为匹配 `harness:(IF-\d+|EVT-\d+)`（Python 用 `#`，其余用 `//`）。
  - 针对 `IF-n` 锚点保持既有截取规则完全向后兼容；针对 `EVT-n` 锚点，按各语言提取包含完整 Payload 字段定义的规范化类型签名（Go 提取完整 `struct`/`type` 声明；TypeScript 提取 `interface`/`type`/`class`/`enum` 配对 `{ ... }` 字段体；Python 提取 `class`/`@dataclass`/`TypedDict` 缩进类体中的字段声明；Java/Kotlin、C/C++、Rust、Swift、C# 提取 `struct`/`class`/`record`/`enum`/`interface` 配对 `{ ... }` 字段体，去除注释并规范化空白），确保任意 Payload 字段增删改都能被 `evt.04` 与 `evt.05` 确定性捕获。未来新增语言的事件锚点支持随 `NFR-006`（`EXT-01`）演进，不新增扩展点。
- Release 21 补齐 Rust/Swift `Inspector` 与 TypeScript/JavaScript `Coverer`（FR-084、FR-085，ADR-051）：
  - Rust（`internal/lang/rust/` 新增 inspector.go）：实现 `IF-041 Inspector` 与可选的 `InspectsInlineTests() bool`；独立测试文件扫描全文件，普通 `.rs` 源文件仅扫描 `#[cfg(test)]` 修饰的模块体；识别宏断言与 `#[should_panic]`、恒真断言（全字面量或两侧相同表达式）、`#[ignore]` 跳过标记以及文件级和 `#[cfg(test)]` 块内的 mock `use` 路径。
  - Swift（`internal/lang/swift/` 新增 inspector.go）：实现 `IF-041 Inspector`；基于自带扫描器剥离注释与多行/原始字符串后识别 XCTest 与 `@Test` 函数、XCTest/Swift Testing 断言、恒真断言（含 `#expect(a == a)` / `#expect(1 == 1)` 与双参相同）、`XCTSkip*` / `@Test(.disabled(...))` 跳过标记及 `Mock*` 导入目标。
  - TypeScript/JavaScript（`internal/lang/typescript/` 新增 cover.go）：实现 `IF-040 Coverer`，内部以运行器分派结构组织；在语言工作目录 `root` 自动读取 package.json 与 `node_modules/.bin` 探测运行器（优先 Vitest，其次 Jest），全部覆盖率与 JUnit XML 均输出至独立临时目录不污染 `.harness/reports/`；优先解析 Istanbul JSON 覆盖率报告（coverage-final.json）并支持回退 LCOV（lcov.info），路径换算为相对 `root` 并忽略 `root` 外与 `node_modules/` 文件；缺运行器、覆盖率插件或 JUnit 报告器时返回带安装命令与错误输出末尾的非 0 错误。
- Release 22 补齐全语言 `IF-040`/`IF-041` 齐平与 TypeScript Bun/`node --test` 运行器扩展（FR-086、FR-087、FR-088，ADR-052）：
  - C#（`internal/lang/csharp/` 新增 inspector.go 并扩展 csharp.go）：实现 `IF-041 Inspector`，同步覆盖 xUnit、MSTest 与 NUnit 三套测试框架（含块体与表达式体方法，跳过非 `.cs` 文件）；识别主流断言与恒真表达式、属性与函数体内跳过标记，以及 Moq/NSubstitute/FakeItEasy 与 Mock 命名空间导入映射。
  - Python（`internal/lang/python/` 新增 cover.go）：实现 `IF-040 Coverer`，按本地虚拟环境（.venv/venv）→ 锁文件环境管理器（uv/poetry）→ 系统 PATH 顺序探测 pytest，经 `COVERAGE_FILE` 与独立临时目录隔离输出 Cobertura XML 与 JUnit XML，`-k` 过滤词配合原正则二次过滤测试名，路径换算为相对 `root` 并忽略 `root` 外与虚拟环境文件。
  - Java/Kotlin（`internal/lang/java/` 新增 cover.go）：实现 `IF-040 Coverer`，自动探测 Maven（优先 mvnw，其次 mvn）与 Gradle（优先 gradlew，其次 gradle），运行测试并生成 JaCoCo XML 与 JUnit XML（绝不覆写 `.harness/reports/`），支持单模块与多模块源码目录（src/main/java、src/main/kotlin）路径解析与正则二次过滤。
  - C/C++（`internal/lang/cpp/` 新增 cover.go）：实现 `IF-040 Coverer`，基于 CMakeLists.txt 在独立临时构建目录注入 `--coverage` 标志执行 cmake 配置构建与 ctest（`--output-junit` 与 `-R` 过滤），优先 gcovr 生成 Cobertura XML、回退 lcov 生成 LCOV 报告，采集后清理临时构建目录且不改动项目工作区已有构建目录与 `.harness/reports/`。
  - TypeScript/JavaScript（`internal/lang/typescript/` 扩展 cover.go）：运行器分派探测优先级扩展为 Vitest → Jest → Bun（`bun test`）→ `node --test`，Bun 与 `node --test` 均在独立临时目录产出 LCOV 与 JUnit XML 并复用既有解析与路径过滤逻辑。
