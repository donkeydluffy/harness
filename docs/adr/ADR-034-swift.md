# ADR-034 Swift 语言支持

- Status: Proposed
- Relates: FR-062, FR-014, FR-021, FR-026, NFR-006, EXT-01, MOD-05, MOD-14, IF-003, IF-034, IF-035, IF-040, IF-046

## 背景

Release 9 经 EXT-01 新增 Swift（FR-062），面向 macOS、iOS、watchOS。Swift 工程有 SwiftPM 包与 Xcode 工程两种形式；Swift 注释支持可嵌套的块注释与 `"""` 多行字符串、`#"…"#` 原始字符串；SwiftPM 依赖以 Git 仓库 URL 声明而非中心包索引；Swift 测试包含 XCTest 与 Swift Testing（`@Test`），JUnit 报告中的测试名为 `模块.类.方法` 形式。

## 决策

- **以 SwiftPM 为准**：Swift 语言包实现 Language、Packer、Analyzer、Manifester、Coverer，提交只涉及 Swift 语言包目录、Swift 模板目录与语言注册表（EXT-01）。Pack 的默认 Runner 为 `macos-latest`，CI 测试命令运行 `swift test --xunit-output .harness/reports/swift.xml`；Xcode 工程通过 `tools.swift.test` 覆盖为产出 JUnit 报告的 xcodebuild 命令，不内置 xcresult 转换。
- **自带注释与字符串扫描器**：不修改 textscan。识别 `//`、`///` 与可嵌套的 `/* */`，跳过普通字符串、`"""` 多行字符串与 `#` 个数配对的 `#"…"#` 原始字符串（含插值中的引号）。
- **测试分类与测试名**：`Tests` 目录下测试目标目录名以 `IntegrationTests` 结尾的为集成测试，其余 `Tests` 下的测试目标为单元测试。TestNames 提取 XCTestCase 子类中 `func test...` 与带 `@Test` 属性的函数名。内置规则的 `moduleBase` 扩展为同时去掉 `.` 分隔的模块与类前缀（含尾部参数列表），让 JUnit 报告中的 `模块.类.方法` 对应到源码函数名；这是跨语言通用的规则修正，单独提交。
- **import 与接口签名**：Imports 识别 `import` 与 `@testable import` 的模块名；Resolve 读取当前包与本地 `.package(path:)` 依赖的 Package.swift，匹配同包 target（默认 `Sources/<target>`，支持显式 `path:`）与本地包 product 对应的源码目录，其余（系统框架、远程包）不解析。ModuleDecl 取 Package.swift 中的包 `name`。Anchors 提取 `// harness:IF-n` 后的 `public` 或 `open` 的 `func`、`protocol`、`struct`、`class`、`enum` 声明到 `{` 为止，EntryLine 为函数体 `{` 后的第一行。`if.03` 的 `blockLangs` 加入 `swift` 以便比对设计签名。
- **依赖审计**：Manifester 解析 Package.swift 中的 `.package(url: ...)`，跳过 `.package(path: ...)`；包名为去掉协议与 `.git` 后缀的仓库路径（如 `github.com/apple/swift-argument-parser`），生态名 `swiftpm`。Lookup 调用 `git ls-remote --heads`（设 `GIT_TERMINAL_PROMPT=0`）校验仓库存在，不引入网络包（NFR-001）；SwiftPM 没有统一的包发布时间，FirstPublished 返回零值，冷却期记为不适用。
- **覆盖率与变异测试**：Coverer 运行 `swift test --enable-code-coverage --xunit-output <临时 JUnit>`（按接口运行时加 `--filter <pattern>`），经 `swift test --show-codecov-path` 读取 llvm-cov JSON 导出的 segments 计算 statements 与 executed 行，测试名与通过状态取同一次运行的 JUnit 报告。Swift 没有内置变异测试工具，Pack.Mutation 留空，按 AC-023-2 跳过。不实现 Inspector。

被否决的方案：

- 内置 xcresult 解析或依赖 `xcresulttool`：绑定 Xcode 私有格式且仅在 macOS 可用，SwiftPM 的 `--xunit-output` 与 llvm-cov JSON 跨平台且稳定。
- 引入 SwiftSyntax / SourceKit 做语法解析：引入重型外部工具链与平台绑定，违背 NFR-002 与 ADR-019 的轻量扫描器原则。
- 通过 GitHub API 查仓库创建时间充当冷却期：SwiftPM 依赖可托管在任意 Git 服务器（GitLab、自建 Git），且 API 存在匿名限流。

## 后果

- `Package.swift` 的解析按轻量扫描器识别常见的 `.target(name:path:)`、`.executableTarget(...)`、`.library(name:targets:)`、`.package(url:)`、`.package(path:)`；用 Swift 控制流动态拼装的复杂清单无法静态解析，约定文档中写明限制。
- Swift 测试与覆盖率采集依赖本机安装的 `swift` 工具链（Linux 或 macOS），CI 默认分配到 `macos-latest`。
