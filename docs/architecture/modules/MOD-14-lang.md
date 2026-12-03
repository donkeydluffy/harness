# MOD-14 lang 详细设计

- Status: Approved

## 职责

语言相关知识的唯一位置：文件归属、注释提取（区分字符串字面量）、测试分类。新增语言是扩展点 EXT-01。

## 接口

### IF-003 Language
- Module: MOD-14
- Covers: FR-020, FR-031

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
- Covers: FR-014

```go
// IF-034
type Tool struct {
	Cmd     string // 在项目根以 sh -c 运行
	Output  string // files：每行一个文件名；lines：文件:行[:列]: 消息
	Install string // 安装命令提示
}
type Pack struct {
	SourcePaths  []string
	Test         string // CI 中的测试命令
	Format, Lint Tool
	Mutation     Tool // 变异测试；Cmd 中的 {files} 替换为改动的源文件，Cmd 为空表示没有可用工具（AC-023-2）
}
// Packer 是语言的可选接口；声明了语言配置包的语言才能在 init 与 lint 中使用。
type Packer interface{ Pack() Pack }
func PackFor(name string) (Pack, bool)
```

默认工具见 PRD FR-014 的表格。

### IF-046 Manifester
- Module: MOD-14
- Covers: FR-026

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

### IF-035 Analyzer
- Module: MOD-14
- Covers: FR-008, FR-009, FR-018, FR-050

```go
// IF-035
type Import struct{ Path string; Line int }
type Decl struct {
	ID        string // 锚点上的接口编号
	File      string
	Line      int    // 锚点行
	EntryLine int    // 函数或方法体的第一行；类型声明与契约为 0
	Signature string // 去掉注释与函数体、空白规范化后的声明
}
// Analyzer 是语言的可选接口：import 与锚点声明的静态提取（ADR-019）。
type Analyzer interface {
	Imports(src []byte) []Import
	// ModuleDecl 返回模块声明文件（如 go.mod）中的模块路径及其行号；不是该文件时 ok 为 false。
	ModuleDecl(path string, src []byte) (mod string, line int, ok bool)
	// Anchors 返回 harness:IF-n 锚点紧随的声明；锚点后不是声明时 Signature 为空。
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
- Covers: FR-021

```go
// IF-040
// Coverer 是语言的可选接口：运行单元测试并采集行覆盖率（ADR-013、ADR-014）。Release 3 只有 Go 实现。
type Coverer interface {
	// Coverage 运行名称匹配 pattern 的单元测试，返回结果、已执行的行与全部含语句的行（文件 -> 行号）；
	// pattern 为空时运行全部测试（含集成测试），并合并测试经 HARNESS_COVERDIR 收集的子进程覆盖率。
	Coverage(root, pattern string) (passed bool, tests []string, executed, statements map[string][]int, err error)
}
func CovererFor(path string) (Coverer, bool)
```

### IF-041 Inspector
- Module: MOD-14
- Covers: FR-022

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

  Go 的测试辅助函数为参数含 `*testing.T` 或 `testing.TB` 的非测试函数，Tests 一并返回（Helper 为 true）；测试函数与辅助函数把测试上下文 `t` 作为参数调用的同包函数记入 Calls。规则按目录汇总同包文件，沿 Calls 传递地查找：调用的辅助函数含非恒真断言时，这次调用算一个非恒真断言；辅助函数的断言全是恒真时算恒真。其他语言的 Calls 暂为空。
  Go 中 `if ... { t.Fatal }` 形式的断言按 `t.Fatal` 计数；只在条件为字面量 `true`/`false`，或断言参数全是字面量（如 `assert.True(t, true)`、`expect(1).toBe(1)`）、比较两侧是同一表达式时记为恒真。
- 变异测试工具（IF-034 的 `Mutation`，`Output` 为 `text`）：Go `go-mutesting {files}`；TypeScript/JavaScript `npx stryker run --mutate {files}`；Python `mutmut run --paths-to-mutate {files}`；Java/Kotlin `mvn -q org.pitest:pitest-maven:mutationCoverage`（PIT 不按文件过滤，对整个项目运行）；C/C++ 为空。项目配置 `tools.<语言>.mutation` 可覆盖。
