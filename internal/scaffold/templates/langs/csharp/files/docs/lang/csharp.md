# C# 约定

harness 按以下约定识别 C#（含 WinUI 3 的 `.xaml`）测试、依赖与注释。

## 测试

- 集成测试：项目名或目录名以 `IntegrationTests` 结尾的测试项目（例如 `App.IntegrationTests`）。
- 单元测试：其他测试项目（目录名以 `Tests` 结尾或引用 `Microsoft.NET.Test.Sdk`）。
- 测试名：带 `[Fact]`、`[Theory]`（xUnit）、`[TestMethod]`、`[DataTestMethod]`（MSTest）或 `[Test]`、`[TestCase]`、`[TestCaseSource]`（NUnit）属性的方法名（支持块体与表达式体方法）。
- 测试名引用验收用例或接口：把编号中的 `-` 与 `/` 换成 `_`，例如 `Init_AC_001_1_N1` 引用 `AC-001-1/N1`，`Save_IF_002` 引用 `IF-002`。JUnit 报告中 `命名空间.类.方法` 形式的测试名按方法名中的编号追溯。
- 测试有效性检查（`test.04`、`test.05`、`test.06`）：识别 `Assert.*`、`StringAssert.*`、`CollectionAssert.*`、`Should.*`、`.Should()` 与 `[ExpectedException]` 断言，`Skip`、`[Ignore]`、`[Explicit]`、`Assert.Skip`、`Assert.Ignore` 与 `Assert.Inconclusive` 跳过标记，以及 Moq（`new Mock<T>`）、NSubstitute（`Substitute.For<T>`）、FakeItEasy（`A.Fake<T>`）和含 `Mock` / `Mocks`（不区分大小写）的 `using` 命名空间作为 mock 目标。

## 测试报告与覆盖率

- 测试项目需在 `.csproj` 中引用 `JunitXml.TestLogger`（生成 JUnit 报告）与 `coverlet.collector`（采集 Cobertura 覆盖率）：

  ```xml
  <PackageReference Include="JunitXml.TestLogger" Version="4.0.0" />
  <PackageReference Include="coverlet.collector" Version="6.0.0" />
  ```

- 运行测试：`dotnet test --logger "junit;LogFilePath=.harness/reports/csharp.xml"`。
- 变异测试使用 Stryker.NET（`dotnet tool install -g dotnet-stryker`）；未安装时 `harness check mutation` 会输出安装说明并跳过。

## 依赖

- `using` 指令按各 `.csproj` 的 `<RootNamespace>`（未设置时取项目名）解析到对应项目目录；`.csproj` 中的 `<ProjectReference>` 产生项目间模块依赖；系统与 NuGet 命名空间不解析为模块依赖。
- `.csproj` 中的 `<PackageReference>` 与 `Directory.Packages.props` 中的 `<PackageVersion>` 须登记在依赖白名单中，生态填 `nuget`；`harness audit deps` 查询 NuGet API 校验包存在与冷却期。
- 不解析隐式全局 using（`ImplicitUsings` / `global using`）与复杂 MSBuild 条件表达式。

## 注释

TODO、FIXME、HACK、XXX 注释必须在同一行引用 Open 的 DEBT-n 或未完成的 T-n，例如 `// TODO(DEBT-n): 重试` 或 XAML 中的 `<!-- TODO(DEBT-n): 调整布局 -->`。

## 验收证据

在项目根运行 `harness check integration`，单独重跑本语言用 `harness check integration --lang csharp`。命令与目录取自 `tools.csharp.test` 和 `tools.csharp.cwd`，没有默认命令时请先配置测试命令及 `testReports`。保留原始报告和 `.harness/reports/integration-csharp.json`，缺少记录或输入变化时重新运行。

旧记录、裸报告和缺少运行编号的结果不能用于验收。先安装项目测试工具，确认工作目录，在 `integrationInputs` 的 `csharp` 键下声明脚本额外读取的项目相对路径或匹配模式，再重跑上述命令。移除语言后运行全量集成测试，检查隔离文件的找回位置。

生成或升级 CI 前，用 `harness upgrade --dry-run --ci-version <已验证版本>` 检查目标能力。0.25.2 缺少集成入口，尚无兼容版本时请等待发布。

### 多语言 CI 汇总

本地检查无须分片变量。单语言 CI 在同一作业完成检查，产品模式不运行测试或汇总。

1. 所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。
2. 各语言依次运行 `harness check integration --lang <语言>`、`harness check lint --lang <语言>`、`harness check unit --lang <语言>`。上传整个 `.harness/session/shards/harness-reports-<语言>/`，保留报告、运行记录及 `integration.manifest`、`lint.manifest`、`unit.manifest`。
3. 全部作业成功后，在同一提交的干净检出按原目录还原分片。执行 `harness check collect` 或 `harness check collect --json`，整体汇总不支持 `--lang`，不重跑测试。成功后依次运行 `harness check smoke` 和 `harness check`。
4. 缺片、标识不符或目标冲突时保留已有文件，核对流水线标识，重跑分片并在新检出重试。
