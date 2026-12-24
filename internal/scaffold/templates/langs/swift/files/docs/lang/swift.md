# Swift 约定

harness 按以下约定识别 Swift 测试、依赖与注释（以 SwiftPM 包为准）。

## 测试

- 集成测试：`Tests` 目录下名称以 `IntegrationTests` 结尾的测试目标（例如 `Tests/AppIntegrationTests/`）。
- 单元测试：`Tests` 目录下其余测试目标（例如 `Tests/CoreTests/`）。
- 测试名：XCTestCase 子类中以 `test` 开头的方法，或带 `@Test` 属性的函数。
- 测试名引用验收用例或接口：把编号中的 `-` 与 `/` 换成 `_`，例如 `func test_AC_001_1_N1()` 引用 `AC-001-1/N1`，`@Test func save_IF_002()` 引用 `IF-002`。JUnit 报告中 `模块.类.方法` 形式的测试名按方法名中的编号追溯。
- 测试有效性检查（`test.04`、`test.05`、`test.06`）：识别 XCTest（`XCTAssert*`、`XCTFail`、`XCTUnwrap`）与 Swift Testing（`#expect(...)`、`#require(...)`、`Issue.record(...)`）断言，`XCTSkip` / `XCTSkipIf` / `XCTSkipUnless` 与 `@Test(.disabled(...))` 跳过标记，以及以 `Mock` 开头或结尾（不区分大小写）的 `import` / `@testable import` 目标。

## 测试报告与覆盖率

- 默认使用 SwiftPM：`mkdir -p .harness/reports && swift test --xunit-output .harness/reports/swift.xml`。
- Xcode 工程在项目配置的 `tools.swift.test` 中覆盖为产出 JUnit 报告的 `xcodebuild` 命令；harness 不内置 xcresult 转换。
- `harness check unit` 使用 `swift test --enable-code-coverage --filter` 采集 llvm-cov JSON 覆盖率；Swift 没有内置变异测试工具，`harness check mutation` 会说明并跳过。

## 依赖

- `import X` 与 `@testable import X`：同包内的 target 解析为该 target 的源码目录（默认 `Sources/X`，支持 `Package.swift` 中显式声明的 `path:`）；`Package.swift` 中以 `.package(path:)` 引入的本地包的 product 解析为该包的源码目录；系统框架与远程包不解析为模块依赖。
- `.package(url:)` 依赖须登记在依赖白名单中，包名为去掉协议与 `.git` 后缀的仓库路径（如 `github.com/apple/swift-argument-parser`），生态填 `swiftpm`；`harness audit deps` 用 `git ls-remote` 校验仓库存在，冷却期记为不适用。
- 仅按轻量扫描解析常见的 `Package.swift` 声明，动态控制流拼装的 target 或依赖无法静态解析。

## 注释

TODO、FIXME、HACK、XXX 注释必须在同一行引用 Open 的 DEBT-n 或未完成的 T-n，例如 `// TODO(DEBT-n): 重试`。

## 验收证据

在项目根运行 `harness check integration`，单独重跑本语言用 `harness check integration --lang swift`。命令与目录取自 `tools.swift.test` 和 `tools.swift.cwd`，没有默认命令时请先配置测试命令及 `testReports`。保留原始报告和 `.harness/reports/integration-swift.json`，缺少记录或输入变化时重新运行。

旧记录、裸报告和缺少运行编号的结果不能用于验收。先安装项目测试工具，确认工作目录，在 `integrationInputs` 的 `swift` 键下声明脚本额外读取的项目相对路径或匹配模式，再重跑上述命令。移除语言后运行全量集成测试，检查隔离文件的找回位置。

生成或升级 CI 前，用 `harness upgrade --dry-run --ci-version <已验证版本>` 检查目标能力。0.25.2 缺少集成入口，尚无兼容版本时请等待发布。

### 多语言 CI 汇总

本地检查无须分片变量。单语言 CI 在同一作业完成检查，产品模式不运行测试或汇总。

1. 所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。
2. 各语言依次运行 `harness check integration --lang <语言>`、`harness check lint --lang <语言>`、`harness check unit --lang <语言>`。上传整个 `.harness/session/shards/harness-reports-<语言>/`，保留报告、运行记录及 `integration.manifest`、`lint.manifest`、`unit.manifest`。
3. 全部作业成功后，在同一提交的干净检出按原目录还原分片。执行 `harness check collect` 或 `harness check collect --json`，整体汇总不支持 `--lang`，不重跑测试。成功后依次运行 `harness check smoke` 和 `harness check`。
4. 缺片、标识不符或目标冲突时保留已有文件，核对流水线标识，重跑分片并在新检出重试。
