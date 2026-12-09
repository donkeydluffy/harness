# ADR-035 C# 语言支持

- Status: Proposed
- Relates: FR-063, FR-014, FR-021, FR-023, FR-026, NFR-006, EXT-01, MOD-05, MOD-14, MOD-16, IF-003, IF-030, IF-034, IF-035, IF-040, IF-046

## 背景

Release 9 经 EXT-01 新增 C#（FR-063），覆盖 .NET 与 WinUI 3 的 `.xaml`。`.NET` 的 `dotnet format` 与 `dotnet build -warnaserror` 输出 MSBuild 的 `文件(行,列): 级别 代码: 消息` 格式；C# 同时有 `.cs` 与 `.xaml`（以及 `.csproj`）三种源文件，且 `Language.Comments(src []byte)` 不接收路径参数；xUnit / MSTest 的 JUnit 报告测试名为 `命名空间.类.方法` 形式；`dotnet test --filter` 只支持子串匹配而不支持正则。

## 决策

- **单语言包覆盖 `.cs`、`.xaml`、`.csproj`**：C# 语言包实现 Language、Packer、Analyzer、Manifester、Coverer，提交只涉及 C# 语言包目录、C# 模板目录与语言注册表（EXT-01）。Pack 的默认 Runner 为 `windows-latest`，CI 测试命令运行 `dotnet test --logger "junit;LogFilePath=.harness/reports/csharp.xml"`；init 模板提供 `.editorconfig` 与约定文档（说明测试项目引用 `JunitXml.TestLogger` 与 `coverlet.collector`）。
- **按内容前缀分派扫描器**：不修改 IF-003 的 `Comments(src []byte)` 签名。去掉前导 BOM 与空白后，以 `<` 开头的内容按 XML（`.xaml`、`.csproj`）提取 `<!-- -->` 注释；其余按 C# 扫描 `//`、`///`、`/* */`，跳过普通、逐字（`@"…"`）、插值（`$"…"`、`@$"…"`、`$@"…"`）与原始（`"""…"""`）字符串。
- **MSBuild 诊断行解析**：IF-030 Lint（MOD-16）的 `lines` 输出解析增加匹配 `文件(行,列): 消息` 的模式，同时兼容 `dotnet format --verify-no-changes` 与 `dotnet build -warnaserror`（以及同类 MSBuild/MSVC 工具）。这是对所有语言通用的输出解析增强，单独提交。
- **测试分类与测试名**：所在 `.csproj` 文件名（或目录名）以 `IntegrationTests` 结尾的测试项目为集成测试，其余引用测试 SDK（含 `Microsoft.NET.Test.Sdk` 或项目名以 `Tests` 结尾）的为单元测试。TestNames 提取带 `[Fact]`、`[Theory]`、`[TestMethod]` 属性的方法名；与 Swift 共用内置规则 `moduleBase` 对点分隔测试名的剥离逻辑（去掉命名空间、类名与尾部参数）。
- **import、ProjectReference 与接口签名**：Imports 对 `.cs` 提取 `using` 指令（跳过 `using static` 的静态类与 `using` 语句块），对 `.csproj` 提取 `<ProjectReference Include="...">`；Resolve 按各 `.csproj` 的 `<RootNamespace>`（缺省取 `.csproj` 去扩展名的项目名）把命名空间最长前缀映射到项目目录，对 `ProjectReference` 按相对路径解析到被引用项目目录，系统与 NuGet 命名空间不解析。ModuleDecl 取 `.csproj` 的项目名（或 `AssemblyName`）。Anchors 提取 `// harness:IF-n` 后的 `public` 类型或成员声明到 `{`、`=>` 或 `;` 为止，EntryLine 为方法体 `{` 后第一行或 `=>` 所在行。`if.03` 的 `blockLangs` 加入 `csharp`、`cs`、`c#`。
- **依赖审计**：Manifester 解析 `*.csproj` 中的 `<PackageReference>` 与 `Directory.Packages.props` 中的 `<PackageVersion>`，生态名 `nuget`；Lookup 经 IF-046 的 Fetch 查询 NuGet v3 Registration API（`api.nuget.org/v3/registration5-semver1/<小写包名>/index.json`，页内未展开时再取首条页面 `@id`），404 为不存在，首次发布时间取最早版本的 `catalogEntry.published`。
- **覆盖率与变异测试**：Coverer 运行 `dotnet test --collect:"XPlat Code Coverage" --results-directory <临时目录> --logger "junit;LogFilePath=<临时目录>/junit.xml"`；按接口运行时把 `pattern` 转为不含正则后缀的字面量传给 `--filter "FullyQualifiedName~<token>"`，再按原正则过滤 JUnit 测试名。用标准库 `encoding/xml` 解析 Cobertura XML（coverage.cobertura.xml）得到 statements 与 executed 行。变异测试工具为 `dotnet-stryker $(printf -- '-m %s ' {files})`（直接调用 `dotnet-stryker`，未安装时按 AC-023-2 跳过并提示 `dotnet tool install -g dotnet-stryker`）。不实现 Inspector。

被否决的方案：

- 把 `.xaml` 拆成单独语言：WinUI 3 中 `.xaml` 与 `.xaml.cs` 属于同一项目与同一模块，拆成两门语言会增加用户配置与 CI 任务数。
- 调用 Roslyn / MSBuild SDK 做静态分析：需要运行 .NET 运行时，违背 NFR-002 单二进制与 ADR-019 轻量扫描器原则。
- 用 `dotnet stryker` 作为变异测试命令：工具是否安装按命令第一个词判断，已装 `dotnet` 但未装 `dotnet-stryker` 时会被误判为已安装。

## 后果

- 依赖审计复用现有 `Fetch` 与冷却期逻辑，不引入新网络出口；Cobertura XML 解析只用 Go 标准库 `encoding/xml`。
- 隐式全局 using（`global using` / `ImplicitUsings`）与复杂 MSBuild 条件表达式不解析，约定文档中写明限制。
- 测试项目需按约定文档引入 `JunitXml.TestLogger` 与 `coverlet.collector` 包才能在 CI 与 `harness check unit` 中生成报告与覆盖率。
