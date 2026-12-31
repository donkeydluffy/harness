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


## Release 22


### T-315 实现 MOD-14 C# 测试有效性检查器（IF-041，覆盖 xUnit/MSTest/NUnit）
- Status: Done
- Covers: AC-086-1
- Design: MOD-14, IF-041, ADR-052
- Scope: internal/lang/csharp/csharp.go, internal/lang/csharp/csharp_test.go, internal/lang/csharp/inspector.go, internal/lang/csharp/inspector_test.go, internal/lang/lang_test.go
- Depends:

在 `internal/lang/csharp/` 新增 inspector.go 与 inspector_test.go 实现 `IF-041 Inspector`（`Tests` 方法），并同步扩展 `internal/lang/csharp/csharp.go` 的测试属性正则完整覆盖 xUnit（`[Fact]`、`[Theory]`）、MSTest（`[TestMethod]`、`[DataTestMethod]`）与 NUnit（`[Test]`、`[TestCase]`、`[TestCaseSource]`）三套测试框架；支持块体与表达式体测试方法并忽略非 `.cs` 文件，复用双视图扫描器排除注释与普通、逐字、插值、原始字符串干扰；识别 `Assert.*`、`StringAssert.*`、`CollectionAssert.*`、`Should.*`、`.Should()` 与 `[ExpectedException]` 断言及恒真表达式（全字面量或两侧相同表达式，排除含插值表达式的插值字符串），识别 `Skip`/`[Ignore]`/`[Explicit]` 及 `Assert.Skip`/`Assert.Ignore`/`Assert.Inconclusive` 跳过标记，提取 Moq（`new Mock<T>`）、NSubstitute（`Substitute.For<T>`）、FakeItEasy（`A.Fake<T>`）及含 `Mock`/`Mocks` 段的 `using` 导入映射；同步在 `internal/lang/lang_test.go` 新增 `TestInspectorFor_IF_041` 覆盖全部 8 门编程语言。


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
- Status: Done
- Covers: FR-086, FR-087, FR-088
- Design: MOD-02, IF-040, IF-041, ADR-052
- Scope: internal/app/release22_integration_test.go
- Depends: T-314, T-315, T-316, T-317, T-318, T-319, T-320, T-321

在 `internal/app/` 新增 release22_integration_test.go 端到端集成测试，完整覆盖 `FR-086`（`AC-086-1/N1,E1,E2,E3,B1`，验证 C# xUnit/MSTest/NUnit 测试下 `test.04`、`test.05`、`test.06` 生效且无跳过告警）、`FR-087`（`AC-087-1/N1,E1,E2,B1`、`AC-087-2/N1,E1,E2,B1`、`AC-087-3/N1,E1,E2,B1`，验证 Python/Java/C++ 的 `harness check unit`、`unit.02`、`unit.03`、子目录 cwd、报告隔离与缺失工具报错且无跳过告警）以及 `FR-088`（`AC-088-1/N1,N2,E1,B1`，验证 Bun 与 `node --test` 覆盖率采集及探测优先级）；验证全部测试通过后将 `docs/PRD.md` 的 `Current-Release` 切换为 `22` 并跑通全量 `harness check`（含 `lint`、`unit`、`smoke`、`ui`）。


## Release 23

### T-324 实现 MOD-06 升级清单读写与 LF 规范化哈希（IF-088）
- Status: Done
- Covers: AC-089-1
- Design: MOD-06, IF-088, ADR-054
- Scope: internal/lock/manifest.go, internal/lock/manifest_test.go
- Depends:

在 `internal/lock/` 新增 manifest.go 与 manifest_test.go 实现 `IF-088 Manifest`（含 `// harness:IF-088` 锚点）：定义 `ManifestFile`（.harness/manifest.json）、`ManifestSchemaVersion`（1）、`ManagedFile` 与 `Manifest` 结构体；实现 `HashContent` 将 CRLF/CR 统一转换为 LF（保留原有行尾空白与空行结构）后输出 `sha256:<hex>`；实现 `ReadManifest`（文件不存在返回 nil 与 nil error，JSON 非法返回 error）与 `WriteManifest`（`Agents` 与 `Managed` 键确定性排序、2 空格缩进与末尾换行，两次写出逐字节一致）；补充 `TestManifest_IF_088` 覆盖 CRLF/LF 一致性、确定性序列化、缺失与损坏文件边界。

### T-325 实现 MOD-18 发布版本号语义比较（IF-089）
- Status: Done
- Covers: AC-089-4
- Design: MOD-18, IF-089, ADR-054
- Scope: internal/version/compare.go, internal/version/compare_test.go
- Depends:

在 `internal/version/` 新增 compare.go 与 compare_test.go 实现 `IF-089 Compare`（含 `// harness:IF-089` 锚点）：按主/次/修订号数值比较两个 `X.Y.Z` 发布版本号（兼容可选前缀 `v`），返回 `-1`/`0`/`+1` 与 `ok=true`，任一入参为 `dev`、提交哈希、`-dirty` 或非法格式时返回 `0, false`；补充 `TestCompare_IF_089` 覆盖多位数比较（如 `0.10.0 > 0.9.0`）、等值、前缀与非法版本边界。

### T-326 实现 MOD-09 升级清单加载与旧二进制版本漂移守卫（IF-090）
- Status: Done
- Covers: AC-089-1, AC-089-4
- Design: MOD-09, IF-090, ADR-054
- Scope: internal/workspace/manifest.go, internal/workspace/manifest_test.go, internal/workspace/workspace.go
- Depends: T-324, T-325

在 `internal/workspace/` 新增 manifest.go 与 manifest_test.go 实现 `IF-090 VersionCompat`（含 `// harness:IF-090` 锚点）并扩展 `internal/workspace/workspace.go`：导出受保护清单常量 `ManifestFile`，在 `Snapshot` 新增 `Manifest *lock.Manifest` 字段并在 `Load` 中惰性加载（缺失时为 nil，不阻断只读快照）；实现 `VersionSkewError`、`CheckManifestCompat`、`CheckVersionCompat` 与 `CheckVersionCompatFor`，当清单 `schemaVersion` 高于 `ManifestSchemaVersion` 或发布版运行版本经 `IF-089` 判定低于 `minHarnessVersion` 时返回带升级命令提示的 `*VersionSkewError`；补充 `TestVersionCompat_IF_090` 覆盖无清单兼容、schema 超前、旧二进制拦截与同/高版本放行场景。

### T-327 扩展 MOD-11 门禁保护升级清单、旧二进制 Fail-Closed 与升级命令边界
- Status: Done
- Covers: AC-089-1, AC-089-4
- Design: MOD-11, IF-017, IF-090, ADR-054
- Scope: internal/gate/gate.go, internal/gate/command.go, internal/gate/gate_test.go, internal/gate/command_test.go
- Depends: T-326

扩展 `internal/gate/gate.go` 与 `internal/gate/command.go`：将 `workspace.ManifestFile` 纳入 `protectedFiles()` 禁止 AI 代理写入或删除 .harness/manifest.json；在 `Decide` 对 `write` 与 `command` 请求前置调用 `workspace.CheckManifestCompat`，旧二进制或不支持的清单 schema 立即返回 `gate.version` 拒绝并提示升级本机二进制；在 `humanOnlyCommand` 中拦截不带 `--dry-run` 的 harness upgrade 命令（如 `--force-managed`、`--rollback`、`--hooks-only`），同时放行严格只读的 harness upgrade --dry-run（可组合 `--diff`、`--json`）；在 `internal/gate/gate_test.go` 与 `internal/gate/command_test.go` 补充全量单测。

### T-328 实现 MOD-13 托管资产四态规划、init 同步写清单与 cfg.02 指引更新（IF-091）
- Status: Done
- Covers: AC-089-1, AC-089-2, AC-089-4
- Design: MOD-13, MOD-02, IF-020, IF-021, IF-091, FLOW-32, ADR-054
- Flow: FLOW-32
- Scope: internal/scaffold/scaffold.go, internal/scaffold/rule.go, internal/scaffold/upgrade.go, internal/scaffold/upgrade_test.go, internal/scaffold/scaffold_test.go, internal/app/init_integration_test.go
- Depends: T-326

在 `internal/scaffold/` 新增 upgrade.go 与 upgrade_test.go 实现 `IF-091 PlanManaged`（含 `// harness:IF-091` 锚点）：读取现有清单或对无清单老项目执行 Bootstrap 推断（从 `harness.json`、已有代理 hook 配置与 CI 文件推导 `mode`/`agents`/`ci`），仅纳入托管层文件（已启用代理的 hook 配置、该模式下全部 skill 含新版新增 skill、代理说明、CI 配置与带生成标记的 git hooks），永不覆写用户脚手架文件；经 `IF-088 HashContent` 按 `(base, disk, target)` 划分 `create`/`update`/`sync`/`conflict`/`prune`/`orphan` 六类动作并生成 unified diff，冲突文件未设 `ForceManaged` 时填充旁路路径（后缀 .harness-new），支持 `HooksOnly` 仅规划 git hooks；同步更新 `internal/scaffold/scaffold.go` 使 `Generate` 初始化新项目时写出初始 .harness/manifest.json，更新 `internal/scaffold/rule.go` 将 `cfg.02` 修复建议升级为引导 harness upgrade --dry-run 与 harness upgrade，并同步更新 `internal/app/init_integration_test.go` 的 `goInitFiles` 与 `.harness/` 跟踪断言以匹配初始升级清单；补充 `TestPlanManaged_IF_091` 与初始化清单单测。

### T-329 实现 MOD-02 项目平滑升级事务编排、锁迁移、备份回滚与审批不变量守卫（IF-092）
- Status: Done
- Covers: AC-089-2, AC-089-3, AC-089-4
- Design: MOD-02, IF-079, IF-092, ADR-054
- Scope: internal/app/upgrade.go, internal/app/upgrade_test.go, internal/app/app.go, internal/app/lock.go, internal/app/approve.go, internal/app/preflight.go, internal/app/approve_guided.go, internal/app/doctor.go
- Depends: T-327, T-328

在 `internal/app/` 新增 upgrade.go 与 upgrade_test.go 实现 `IF-092 Upgrade`（`PlanUpgrade`、`Upgrade`、`RollbackUpgrade`，含 `// harness:IF-092` 锚点）：依次执行版本漂移守卫（`IF-090`）、Git 工作区干净校验（`AllowDirty`/`HooksOnly`/`DryRun` 可豁免）、托管计划规划（`IF-091`）、JSON/YAML 内存语法预校验与升级前审批基线采样（`IF-028`）；遇托管冲突且未传 `ForceManaged` 时不覆写冲突原文件、写出旁路参考文件并返回冲突错误；否则将全部受影响旧文件备份至 .harness/backups/<timestamp>/ 并写出回滚回执，经临时文件原子替换写入托管文件、幂等迁移 `harness.lock`（v1/v2 → v3 与 `.harness/approved-texts.json.gz`）及补齐 `.harness/.gitignore`（追加 backups/ 保留用户行）、写出最新 .harness/manifest.json；落盘后重载快照核验零新增 `Stale` 审批单位，任一步骤或后检失败自动全量回滚；同步在 `app.Check`、`app.Lock`、`app.Approve`、`app.Preflight`、`app.PreflightAll`、`app.NewGuidedSession` 入口前置调用 `IF-090` 拦截旧二进制，并更新 `app.Doctor` 漂移修复提示；补充 `TestUpgrade_IF_092` 覆盖全路径与异常回滚。

### T-330 接入 MOD-01 harness upgrade 命令行入口与参数解析
- Status: Done
- Covers: AC-089-2, AC-089-3, AC-089-4
- Design: MOD-01, IF-092, ADR-054
- Scope: internal/cli/cli.go, internal/cli/upgrade.go, internal/cli/upgrade_test.go
- Depends: T-329

在 `internal/cli/cli.go` 注册 `upgrade` 子命令并在 `internal/cli/` 新增 upgrade.go 实现命令行分派与输出渲染：支持 `--dry-run`、`--diff`、`--json`、`--force-managed`、`--allow-dirty`、`--hooks-only`、`--rollback [时间戳]`、`--ci-version <版本>` 与 `--yes`，调用 `IF-037 Current` 与 `IF-092` 执行预演、升级或回滚；严格区分退出码（0 通过、1 冲突/版本漂移/脏工作区、2 参数非法或内部错误），文本输出清晰分类展示 `CREATE`/`UPDATE`/`SYNC`/`CONFLICT`/`PRUNE`/`ORPHAN` 与迁移摘要，JSON 输出结构可机读；新增 upgrade_test.go 覆盖参数校验、文本/JSON 输出与退出码映射。

### T-331 完成 Release 23 端到端集成测试并切换 Current-Release 至 23
- Status: Done
- Covers: FR-089
- Design: MOD-02, IF-088, IF-089, IF-090, IF-091, IF-092, FLOW-32, ADR-054
- Scope: internal/app/release23_integration_test.go
- Depends: T-330

在 `internal/app/` 新增 release23_integration_test.go 端到端集成测试，完整覆盖 `FR-089` 全部 16 个验收用例（`AC-089-1/N1,N2,E1,B1`、`AC-089-2/N1,N2,E1,B1`、`AC-089-3/N1,N2,E1,B1`、`AC-089-4/N1,E1,E2,B1`），验证新项目初始化写清单、无清单老项目冷启动、CRLF/LF 跨平台一致、四态托管资产升级与旁路冲突保护、用户脚手架零覆写、`--hooks-only`、v2→v3 锁迁移零审批失效、备份回滚与异常自动回滚、重复升级幂等、旧二进制 Fail-Closed 拦截以及门禁拦截写升级/放行只读预演；验证全部测试通过后将 `docs/PRD.md` 的 `Current-Release` 切换为 `23` 并跑通全量 `harness check`（含 `lint`、`unit`、`smoke`）。

### T-332 扩展 MOD-06 升级清单支持 ownedHooks 与 merged 层级
- Status: Done
- Covers: AC-090-1
- Design: MOD-06, IF-088, ADR-055
- Scope: internal/lock/manifest.go, internal/lock/manifest_test.go
- Depends:

在 `internal/lock/manifest.go` 的 `ManagedFile` 中增加可选字段 `OwnedHooks []string`（JSON 标签 `ownedHooks,omitempty`），支持 `"managed"` 与 `"merged"` 层级；在 `WriteManifest` 中对 `OwnedHooks` 执行去重与确定性排序，保持与既有 Release 23 升级清单完全向后兼容；在 `internal/lock/manifest_test.go` 补充 `ownedHooks` 读写、去重排序与旧清单兼容单测。

### T-333 实现 MOD-12 IF-093 HookMerger 及 claudecode/codex/agy 键控合并与切片校验
- Status: Done
- Covers: AC-090-1
- Design: MOD-12, IF-019, IF-093, EXT-02, ADR-055
- Scope: internal/adapter/hookjson/**, internal/adapter/hookmerge.go, internal/adapter/adapter_test.go, internal/adapter/claudecode/claudecode.go, internal/adapter/codex/codex.go, internal/adapter/agy/agy.go
- Depends: T-332

新增内部子包 internal/adapter/hookjson 实现 `IF-093 HookMerger`（含 `// harness:IF-093` 锚点、`HookIssue`、`Spec`、`Entry`、`Merge`、`Verify`），并在 `internal/adapter/` 新增 hookmerge.go 通过类型别名与统一分派函数对外暴露 `MergeHookConfig` 与 `VerifyHookConfig`；为 `claudecode`（`.claude/settings.json`）、`codex`（.codex/hooks.json）与 `agy`（`.agents/hooks.json`）三个内置适配器统一实现 `HookMerger`，完整保留用户顶层字段（`permissions`/`env`/`model`/MCP/其他具名 hook）与同事件下用户 hook 顺序，支持原地更新、新增与按 `prevOwned` 清理废弃 harness hook，缺失/空文件初始化为规范 JSON，损坏 JSON 明确报错；`VerifyHookConfig` 校验必需事件、matcher 与完整门禁命令未被降级或缺失并精确报告事件；新增 `TestHookMerger_IF_093` 覆盖全部三适配器与边界场景，并更新 `docs/architecture/interfaces.txt`。

### T-334 实现 MOD-13 IF-094 Merge3 纯 Go 离线逐行三方合并
- Status: Done
- Covers: AC-090-2
- Design: MOD-13, IF-094, ADR-055
- Scope: internal/scaffold/merge3.go, internal/scaffold/merge3_test.go
- Depends:

在 `internal/scaffold/` 新增 merge3.go 实现 `IF-094 Merge3`（`MergeResult` 与 `Merge3(base, ours, theirs []byte) MergeResult`，含 `// harness:IF-094` 锚点）：基于行级 LCS 对齐计算 `base -> ours` 与 `base -> theirs` 变更区段，支持非重叠双方修改自动合并、相同修改无冲突收敛、CRLF/LF 归一化与尾换行保留；存在行级重叠冲突时返回 `Conflicted=true`、`Content=nil` 与冲突行区段 `ConflictLines`（绝不向原文件写入破坏性冲突标记）；新增 merge3_test.go（`TestMerge3_IF_094`）覆盖无重叠合并、同区段冲突、双侧同改、边界空文件与换行符场景，并更新 `docs/architecture/interfaces.txt`。

### T-335 接入 MOD-13 托管规划键控合并、Git 离线三方合并与 cfg.02 切片校验
- Status: Done
- Covers: AC-090-1, AC-090-2
- Design: MOD-13, MOD-07, IF-007, IF-020, IF-021, IF-091, IF-093, IF-094, FLOW-33, ADR-055
- Scope: internal/scaffold/upgrade.go, internal/scaffold/upgrade_test.go, internal/scaffold/scaffold.go, internal/scaffold/rule.go, internal/scaffold/scaffold_test.go
- Depends: T-332, T-333, T-334

更新 `internal/scaffold/upgrade.go` 的 `IF-091 PlanManaged`：1) 对已启用代理的 hook 配置文件改调 `IF-093 MergeHookConfig` 执行键控 JSON 合并并在 `NextManifest` 记为 `tier: "merged"` 与 `ownedHooks`（损坏 JSON 回退 `conflict` + 旁路）；2) 新增 `ConflictStrategy`（默认 `"merge"`，可选 `"sidecar"`）与 `ActionMerge` / `ConflictLines` / `MergeSummary` 字段，双方修改冲突时经 `IF-007 Repo.FileAt` 按 `lastUpgradeCommit`（必要时在 `lastUpgradeCommit..HEAD` 按基线哈希匹配）取回基线原文调用 `IF-094 Merge3`，无重叠输出 `merge`（与磁盘一致收敛为 `sync`），行级冲突或浅克隆缺失基线时安全回退 `.harness-new` 旁路并附冲突行提示；更新 `internal/scaffold/scaffold.go` 的 `Generate` 为初始清单 hook 配置登记 `tier: "merged"` 与 `ownedHooks`；更新 `internal/scaffold/rule.go` 将 `cfg.02` 对代理 hook 配置文件改为调用 `IF-093 VerifyHookConfig` 切片语义校验并导出 `VerifyHookFile` 供 `MOD-02 doctor` 复用；在 `upgrade_test.go` 与 `scaffold_test.go` 补充单元测试。

### T-336 升级 MOD-02 升级编排与 doctor 切片校验及 MOD-01 --conflict 入口
- Status: Done
- Covers: AC-090-1, AC-090-2
- Design: MOD-01, MOD-02, IF-079, IF-092, FLOW-33, ADR-055
- Scope: internal/app/upgrade.go, internal/app/upgrade_test.go, internal/app/doctor.go, internal/cli/upgrade.go, internal/cli/upgrade_test.go, internal/cli/cli.go
- Depends: T-335

在 `internal/app/upgrade.go` 的 `IF-092` 新增 `UpgradeOptions.ConflictStrategy` 并透传至 `PlanManaged`，在内存预校验、备份收集、原子落盘与幂等判定中支持 `ActionMerge`，在 `UpgradeConflictError` 附带冲突行区段提示；更新 `internal/app/doctor.go` 的 `checkAgentHooks` 复用 `scaffold.VerifyHookFile` 执行切片语义校验（零新增 `MOD-02` 扇出）；在 `internal/cli/upgrade.go` 与 `internal/cli/cli.go` 增加 `--conflict=<merge|sidecar>` 参数解析、合法性校验以及文本/JSON 中的 `[MERGE]` 摘要与冲突行渲染；补充 `upgrade_test.go` 单测。

### T-337 完成 Release 24 端到端集成测试并切换 Current-Release 至 24
- Status: Done
- Covers: FR-090
- Design: MOD-01, MOD-02, MOD-06, MOD-07, MOD-12, MOD-13, IF-088, IF-091, IF-092, IF-093, IF-094, FLOW-33, ADR-055
- Scope: internal/app/release24_integration_test.go
- Depends: T-336

在 `internal/app/` 新增 release24_integration_test.go 端到端集成测试，完整覆盖 `FR-090` 全部 7 个验收用例（`AC-090-1/N1,N2,E1,B1`、`AC-090-2/N1,E1,B1`），验证 `.claude/settings.json` / `.agents/hooks.json` / .codex/hooks.json 保留用户自定义配置与额外 hook、清理废弃 harness hook、删改降级门禁 hook 时 `cfg.02` 精确报事件拦截、空文件/缺失初始化规范输出、非重叠托管修改离线 Git 三方合并保留双方改动、行级重叠冲突不破坏原文件并生成旁路参考文件、浅克隆与 `--conflict=sidecar` 安全回退旁路模式；经独立只读评审与全量测试通过后，将 `docs/PRD.md` 的 `Current-Release` 切换为 `24` 并跑通全量 `harness check`（含 `lint`、`unit`、`smoke`）。

### T-338 修复 MOD-13 三方合并仅在双方相对基线均有改动时触发
- Status: Done
- Kind: fix
- Covers: AC-090-2
- Design: MOD-13, IF-091, IF-094, ADR-055
- Scope: internal/scaffold/rule.go, internal/scaffold/upgrade_test.go
- Depends: T-335

修复 `internal/scaffold/rule.go` 的 `planConflictAction`：当本地 Git 基线与上游新版模板哈希相同（`base == target`，即上游模板未变、仅用户单方面偏离托管文件）时，跳过三方合并并保持 `ActionConflict` 及 `.harness-new` 旁路保护，避免单方漂移被误判为 `ActionSync` 绕过 `cfg.02`；在 `internal/scaffold/upgrade_test.go` 补充回归单测。

### T-339 实现 MOD-09/MOD-11 新二进制温和提示与 MOD-05 Upgrade 独立提交尾注规则
- Status: Done
- Covers: AC-091-1
- Design: MOD-09, MOD-11, MOD-05, IF-090, IF-017, IF-014, FLOW-34, ADR-056
- Scope: internal/workspace/manifest.go, internal/workspace/manifest_test.go, internal/gate/session.go, internal/gate/gate_test.go, internal/rules/builtin/commit_01.go, internal/rules/builtin/util.go, internal/rules/builtin/exempt_test.go, internal/rules/builtin/testdata/commit.01/**
- Depends:

在 `internal/workspace/manifest.go` 新增 `UpgradeHint(m *lock.Manifest, currentVer string) string`（仅在兼容且本机发布版严格高于项目清单版本时返回含当前版本、项目版本及 `harness upgrade --dry-run` 的单行提示；版本一致、缺失清单或非发布版返回空串）并补充单测；在 `internal/gate/session.go` 的 `sessionStart` 注入非阻断单行提示并补充门禁单测；扩展 `internal/rules/builtin/commit_01.go` 识别独立 `Upgrade:` 尾注（与 `Task:`/`Change:` 互斥，严格限定提交仅含升级托管与状态文件白名单、拒绝混入业务源码或核心产物文档）并在 `internal/rules/builtin/util.go` 将 .harness/manifest.json 与 `.harness/.gitignore` 纳入生成文件豁免列表，补充规则样本与单测。

### T-340 实现 MOD-02 harness upgrade --commit 与 doctor 温和提示及 MOD-01 参数入口
- Status: Done
- Covers: AC-091-1
- Design: MOD-01, MOD-02, IF-079, IF-092, FLOW-34, ADR-056
- Scope: internal/app/upgrade.go, internal/app/upgrade_test.go, internal/app/doctor.go, internal/cli/upgrade.go, internal/cli/upgrade_test.go, internal/cli/cli.go
- Depends: T-339

在 `internal/app/upgrade.go` 的 `IF-092` 新增 `UpgradeOptions.Commit` 与 `UpgradeResult.CommitHash`：开启 `--commit` 时强制校验 Git 工作区干净（绝不夹带无关未提交改动），无变更时不建空提交，升级与审批不变量后检通过后仅暂存本次升级涉及的入库文件并运行真实 `git commit`（带 `Upgrade: <版本>` 尾注、绝不使用 `--no-verify`），若提交钩子失败自动全量回滚保持原有提交历史不变；在 `internal/app/doctor.go` 的 `Doctor` 复用 `workspace.UpgradeHint` 在 `B > P` 时输出 `harness.version` 告警项（`B == P` 时零冗余输出）；在 `internal/cli/upgrade.go` 与 `internal/cli/cli.go` 注册 `--commit` 参数并渲染提交哈希；补充 `upgrade_test.go` 单测。

### T-341 构建 Release 25 历史版本升级回归夹具集（Golden Fixtures）
- Status: Done
- Covers: AC-091-2
- Design: MOD-02, IF-092, FLOW-34, ADR-056
- Scope: internal/app/testdata/upgrade_fixtures/**, internal/app/upgrade_fixtures_test.go
- Depends: T-340

在 internal/app/testdata/upgrade_fixtures/ 内置多组历史版本项目布局夹具（无清单 + v2 锁文件老项目、v0.22 标准 Go 项目、v0.22 `--mode product` 产品模式工作区及 v0.23 多代理自定义 hook 工作区），并在 `internal/app/` 新增 upgrade_fixtures_test.go 提供可复用历史夹具回归校验器：复制到临时目录初始化本地 Git 仓库后执行 `harness upgrade`，自动核验既有全部已批准单位零新增失效、托管资产与清单对齐、`harness check`（退出码 0）与 `harness doctor` 通过以及标准/产品双模式资产零误写，并在破坏迁移或托管资产场景下精准报告对应夹具名称。

### T-342 完成 Release 25 端到端集成测试并切换 Current-Release 至 25
- Status: Done
- Covers: FR-091
- Design: MOD-01, MOD-02, MOD-05, MOD-09, MOD-11, IF-014, IF-017, IF-079, IF-090, IF-092, FLOW-34, ADR-056
- Scope: internal/app/release25_integration_test.go
- Depends: T-341

在 `internal/app/` 新增 release25_integration_test.go 端到端集成测试，完整覆盖 `FR-091` 全部 7 条验收用例（`AC-091-1/N1,N2,E1,B1`、`AC-091-2/N1,E1,B1`），验证新二进制高于项目版本时 `SessionStart` 与 `harness doctor` 输出单行温和提示、版本一致时无冗余提示、`harness upgrade --commit` 生成通过真实 `commit-msg` 与 `pre-commit` 钩子的独立升级提交、脏工作区/后检失败时拒绝提交保持历史不变、无变更时不建空提交，以及历史版本回归夹具全量通过、破坏注入精准报告夹具名与标准/产品双模式严格隔离；经独立只读评审与全量测试通过后，将 `docs/PRD.md` 的 `Current-Release` 切换为 `25` 并跑通全量 `harness check`（含 `lint`、`unit`、`smoke`）。

### T-343 修复 MOD-05 commit.01 同时含 Task 与 Change 尾注时的提示文案兼容性
- Status: Done
- Kind: fix
- Covers: AC-013-5, AC-091-1
- Design: MOD-05, IF-014, ADR-056
- Scope: internal/rules/builtin/commit_01.go
- Depends: T-339

修复 `internal/rules/builtin/commit_01.go` 在提交信息同时包含 `Task` 与 `Change` 尾注时保留原有提示文案“提交信息同时有 Task 与 Change 尾注，只能用其中一种”（同时继续对与 `Upgrade` 尾注混用的场景报错），恢复 `TestCheck_AC_013_5_E3` 回归通过。

### T-344 修复 MOD-05 commit.06 在历史提交范围检查中误报已 Done 任务上游演进级联失效
- Status: Done
- Kind: fix
- Covers: AC-065-1
- Design: MOD-05, MOD-02, IF-014, FLOW-09, ADR-036
- Scope: internal/rules/builtin/commit_06.go, internal/app/commit_approval_integration_test.go
- Depends:

修复 `internal/rules/builtin/commit_06.go` 在检查历史提交范围（`s.CommitRange != ""`）时与 `approve.01`、`approval.Plan` 语义对齐：对已在 HEAD 中为 `Done`、自身文本未变更（`!contains(st.Cause, t.ID)`）且全部上游均已处于有效批准状态的历史任务，不再因后续版本演进其共享上游接口/模块而误报 `commit.06` 级联失效（未批准任务、自身文本被篡改、上游本身未重新批准或实时暂存区 `commit-msg` 提交仍严格阻断）；在 `internal/app/commit_approval_integration_test.go` 补充跨版本多提交范围回归集成测试。

### T-345 修正 MOD-13 全部流程技能的触发边界、执行与验收指引
- Status: Done
- Kind: fix
- Covers: AC-016-1, AC-016-2, AC-011-5, AC-015-4, AC-029-1, AC-029-2, AC-044-4, AC-070-5, AC-074-4, AC-075-5, AC-076-2, AC-077-2, AC-078-2, AC-079-3, AC-080-1
- Design: MOD-13, IF-020, FLOW-07
- Scope: internal/scaffold/templates/skills/**
- Depends:

优化全部 12 个流程技能的选择说明与结果契约，消除只读诊断与自动写入、预检与人工批准、构建与运行验收混淆。保留各技能的检查命令及评审隔离要求。用脚手架测试和隔离初始化核验标准模式、产品模式与代理副本，自举同步本仓库两套生成技能并检查一致性。

## Release 26

本轮仅处理 CHG-085 的四个 P0。按编号优先选择前置均已提交完成的任务，同一时间只执行一项。每项先复现再修复，保留失败与通过证据。新接口各留一个锚点，补同编号单元测试并运行 `harness snapshot`。跨进程测试使用临时仓库和独立进程，禁止触碰真实批准记录。每个提交遵守 400 行上限。

### T-346 区分独立只读等待与普通命令
- Status: Done
- Covers: AC-095-1, AC-095-2
- Design: MOD-11, MOD-02, IF-017, IF-018, IF-025, ADR-057
- Flow: FLOW-38
- Scope: internal/gate/command.go, internal/gate/command_test.go, internal/app/gate.go, internal/app/gate_test.go
- Depends:

先验证单独等待创建快照的现象。收紧 IsReadOnlyWait 的可执行文件、字面参数与语法判定，在命令前及成功、失败后置事件中对称跳过等待的快照操作。通过表驱动测试核对合法选项、管道、重定向、串联、动态展开和代理代批，确认已有普通命令快照保持不变。

### T-347 验证真实门禁下的等待、人工确认与唤醒
- Status: Done
- Covers: FR-095
- Design: MOD-02, MOD-01, MOD-12, IF-019, IF-025, IF-086, IF-087, ADR-057
- Flow: FLOW-38
- Scope: internal/app/wait_approve_integration_test.go, internal/app/wait_hook_integration_test.go, internal/cli/release20_integration_test.go, internal/app/agents_integration_test.go, internal/app/agy_integration_test.go
- Depends: T-346

为全部 6 个用例编写带编号的集成测试。真实前置事件之后启动等待进程，分别经测试终端和回环会话确认，等待返回后才派发后置事件。检验空队列、超时、失败出口、同会话已有快照及三个宿主等价输入。用普通越界写回归恢复和找回副本，禁止依靠提前发送后置事件让测试通过。

### T-348 构建任务依赖判定并读取指定版本归档
- Status: Done
- Covers: AC-092-1, AC-092-2
- Design: MOD-15, MOD-07, IF-095, IF-007, ADR-057
- Flow: FLOW-35
- Scope: internal/approval/dependencies.go, internal/approval/dependencies_test.go, internal/vcs/task_archive.go, internal/vcs/vcs_test.go
- Depends:

实现 IF-095 及 IF-007 中的 TaskArchivePaths，保持 Repo 方法集不变。以分叉汇合、传递阻断、缺失、自环、长环、空依赖和归档叶节点验证稳定输出。建立两次提交及不同暂存区内容，确认归档列表来自指定版本，区分非 Git、无父提交、无归档和读取错误。

### T-349 统一可开工摘要、转入进行中和源码写入判定
- Status: Done
- Covers: AC-092-1, AC-092-2
- Design: MOD-15, MOD-11, MOD-05, MOD-02, IF-028, IF-095, IF-017, IF-014, IF-086, ADR-057
- Flow: FLOW-35
- Scope: internal/approval/approval.go, internal/approval/approval_test.go, internal/approval/dependencies.go, internal/approval/dependencies_test.go, internal/gate/stage.go, internal/gate/gate.go, internal/gate/stage_test.go, internal/rules/builtin/task_01.go, internal/rules/builtin/task_07.go, internal/rules/builtin/testdata/task.01/**, internal/rules/builtin/testdata/task.07/**, internal/app/dependency_integration_test.go
- Depends: T-348

让 Summarize、写门禁、task.01 和 task.07 复用依赖图，规划时只阻断无效引用与环。以已批准但前置 Blocked 的任务复现并覆盖 AC-092-1 全部 4 例和 AC-092-2/E1，检查 SessionStart、等待输出、直接改状态、写源码及新标 Done 的结果。保留原批准链、OQ、范围和单任务限制。

### T-350 在本地提交和 CI 逐提交复核依赖
- Status: Done
- Covers: AC-092-2
- Design: MOD-05, MOD-02, IF-007, IF-014, IF-095, ADR-057
- Flow: FLOW-35
- Scope: internal/rules/builtin/commit_06.go, internal/rules/builtin/util.go, internal/rules/builtin/testdata/commit.06/**, internal/app/commit_approval_integration_test.go, internal/app/dependency_integration_test.go
- Depends: T-349

对 Task 尾注按暂存区与 HEAD、提交与第一父提交成对取证。补齐 AC-092-2 的正常、同提交抢跑和历史归档边界用例。通过真实 commit-msg 和 `harness check commits` 验证后来补齐的完成记录不能掩盖早先违规，Change 文档提交及历史 Done 上游演进保持兼容。

### T-351 实现跨进程批准写入互斥和最新状态更新
- Status: Done
- Covers: AC-094-1
- Design: MOD-06, IF-006, IF-074, IF-098, ADR-057
- Flow: FLOW-37
- Scope: internal/lock/approval*.go, internal/lock/textstore.go, internal/lock/lock_test.go
- Depends:

实现 IF-098 的工作区级写锁、持锁重载及内存更新回调。用子进程同步屏障验证同一根目录串行、不同根目录独立、进程退出释放锁、回调报错与无变化均不落盘。检验各目标平台的编译兼容性。成对恢复通过前暂不接入批准入口。

### T-352 保证主锁和正文成对发布及崩溃恢复
- Status: Done
- Covers: AC-094-2
- Design: MOD-06, MOD-09, MOD-11, IF-006, IF-074, IF-098, IF-009, IF-018, ADR-057
- Flow: FLOW-37
- Scope: internal/lock/approval*.go, internal/lock/textstore.go, internal/lock/lock.go, internal/lock/lock_test.go, internal/workspace/workspace.go, internal/workspace/workspace_test.go, internal/gate/gate.go, internal/gate/gate_test.go, internal/gate/snapshot.go
- Depends: T-349, T-351

写入准备记录、备份和完成标记，保护运行时文件并让读者拒绝混合版本。在第二份文件替换失败、两次替换间进程被终止和恢复重复执行时比对前后文件摘要。外部改动或损坏备份必须保留现场并给出批次、失败步骤和恢复结果。验证历史 v3 项目读取无需迁移。

### T-353 统一指定目标、级联和引导批准的确认后复核
- Status: Done
- Covers: AC-094-1, AC-094-2
- Design: MOD-02, IF-024, IF-086, IF-098, IF-072, IF-029, ADR-057
- Flow: FLOW-37
- Scope: internal/app/approve.go, internal/app/approveunit.go, internal/app/guided.go, internal/app/approval_update.go, internal/app/approval_update_test.go, internal/app/guided_integration_test.go, internal/app/unitapprove_integration_test.go
- Depends: T-352

两类入口共用 IF-098。人工交互在写锁外，回调内重载并复查批次完整内容、上游批准和活动命令。独立更新合并，同内容重复确认不改人名和时间，冲突返回重新预检提示。测试取消、漂移、原批次增删、重复确认以及失败后队列、批准计数和完成钩子均未提前推进。

### T-354 复现两终端交错批准与文件写入中断
- Status: Done
- Covers: FR-094
- Design: MOD-02, MOD-01, IF-024, IF-086, IF-087, IF-098, ADR-057
- Flow: FLOW-37
- Scope: internal/app/approval_concurrency_integration_test.go, internal/app/approval_recovery_integration_test.go, internal/cli/release20_integration_test.go
- Depends: T-353, T-347

覆盖 FR-094 全部 6 例。让第二进程在第一进程等待确认时先提交，再确认第一批，第三进程核对两条记录和正文。使用同步屏障及故障注入验证第二次替换失败、异常退出、恢复重入及相同批次重复确认。交叉运行普通批准和回环批准，核对错误退出、审计信息和已成功批次。

### T-355 计算集成测试输入摘要与逐报告诊断
- Status: Done
- Covers: AC-093-1, AC-093-2
- Design: MOD-09, MOD-08, IF-009, IF-062, IF-096, IF-008, ADR-057
- Flow: FLOW-36
- Scope: internal/workspace/integration*.go, internal/workspace/sources.go, internal/workspace/workspace.go, internal/workspace/workspace_test.go, internal/testreport/integration*.go, internal/testreport/testreport.go, internal/testreport/testreport_test.go
- Depends: T-352

按 IF-096 分组计算源码、测试和配置摘要，加载报告时按路径校验记录与原始字节，保留逐文件诊断。用顺序变化、同名测试改体、只改配置、跨语言源码、缺失及损坏输入、报告替换、只改进度等样例验证确定性和失效范围。此步不改变既有规则的放行结论。

### T-356 隔离旧报告并发布本轮测试记录
- Status: Done
- Covers: AC-093-1
- Design: MOD-16, IF-097, IF-096, IF-062, IF-061, IF-008, ADR-057
- Flow: FLOW-36
- Scope: internal/toolrun/integration*.go, internal/toolrun/toolrun.go, internal/toolrun/toolrun_test.go
- Depends: T-355

实现 IF-097。先使旧成功记录失效，再从空输出位置接收本次报告，复核两次独立加载的输入摘要后发布记录。用真实子进程分别生成 Go JSONL 和 JUnit XML。验证退出非零、进程中断、执行中改源码、无输出、报告残缺和分片路径冲突均不能复用旧成功结果。

### T-357 接入本地集成测试重跑入口
- Status: Done
- Covers: AC-093-1, AC-093-2
- Design: MOD-01, MOD-02, IF-038, IF-097, ADR-057
- Flow: FLOW-36
- Scope: internal/cli/cli.go, internal/cli/cli_test.go, internal/app/run.go, internal/app/run_test.go, internal/app/integration_run_integration_test.go
- Depends: T-356

实现 `harness check integration` 与单语言分片入口。用真实 CLI 验证子工程工作目录、命令覆盖、损坏旧报告仍能重跑、缺少配置时给出指引。分片只检查自身输出，普通检查不隐式执行外部工具。用 Go 和 JUnit 两类项目核对新记录能够被重新加载。

### T-358 同步 CI 模板、本地测试指引与自举入口
- Status: Done
- Covers: AC-093-2
- Design: MOD-13, MOD-02, IF-020, IF-021, IF-038, ADR-057
- Flow: FLOW-36
- Scope: internal/scaffold/ci.go, internal/scaffold/ci_test.go, internal/scaffold/templates/ci/**, internal/scaffold/templates/langs/*/files/docs/lang/*.md, internal/scaffold/templates/skills/test/SKILL.md, internal/scaffold/templates/skills/implement/SKILL.md, internal/scaffold/skills_integration_test.go, internal/app/ci_integration_test.go, internal/app/initci_integration_test.go, internal/app/multilang_integration_test.go, internal/app/monorepo_gov_integration_test.go, internal/app/init_integration_test.go, internal/app/rust_integration_test.go, internal/app/swift_integration_test.go, internal/app/csharp_integration_test.go
- Depends: T-357

更新 GitHub Actions 与 GitLab 单语言及分片模板，使测试与记录同时上传、汇总验证。无默认命令时说明配置方式，产品模式保持原样。更新语言及两个执行技能的报告指引，使用本仓源码构建的 CLI 同步自举生成文件。以隔离初始化、升级和模板测试核对 AC-093-2/N1 与 cfg.02，实跑本地重跑命令。

### T-359 迁移依赖裸报告的历史测试夹具
- Status: Done
- Covers: AC-093-2
- Design: MOD-02, MOD-05, IF-022, IF-014, IF-096, IF-097, ADR-057
- Flow: FLOW-36
- Scope: internal/app/testreport_integration_test.go, internal/app/dod_integration_test.go, internal/app/defense_integration_test.go, internal/app/ext_integration_test.go, internal/app/prd_integration_test.go, internal/app/task_integration_test.go, internal/app/unit_integration_test.go, internal/app/stage_gate_integration_test.go, internal/app/upgrade_fixtures_test.go, internal/app/multilang_integration_test.go, internal/app/monorepo_gov_integration_test.go, internal/rules/builtin/reportview_test.go, internal/rules/builtin/test_02_test.go, internal/rules/builtin/testdata/test.02/**, internal/rules/builtin/testdata/task.08/**
- Depends: T-358

逐个识别以测试通过为前提的夹具，在夹具生成时构造同一输入的报告与记录。保留专门验证裸报告、失败、跳过和缺失用例的反例。运行内置规则正反样本、集成测试和历史升级夹具，断言仍命中原目标规则，不能把无关的缺证错误当成预期失败。

### T-360 在验收和完成定义中强制校验集成测试证据
- Status: Done
- Covers: FR-093
- Design: MOD-05, MOD-02, IF-014, IF-022, IF-096, IF-097, ADR-057
- Flow: FLOW-36
- Scope: internal/rules/builtin/test_02.go, internal/rules/builtin/test_03.go, internal/rules/builtin/task_08.go, internal/rules/builtin/util.go, internal/rules/builtin/test_02_test.go, internal/rules/builtin/testdata/test.02/**, internal/rules/builtin/testdata/task.08/**, internal/app/evidence_integration_test.go, internal/app/testreport_integration_test.go, internal/app/dod_integration_test.go
- Depends: T-350, T-359

让 test.02 和 task.08 共用诊断，拒绝任一缺失、损坏、不匹配或过期的报告。补齐 FR-093 全部 9 例。先生成通过报告，再保持用例名不变改成失败，独立实跑确认测试变红，保留旧报告验证两条规则均失败。复原后重跑，验证严格校验通过、test.03 仍报告真实失败，纯需求预检不依赖报告。

### T-361 验证 Release 26 四条流程的端到端一致性
- Status: Done
- Covers: FR-092, FR-093, FR-094, FR-095
- Design: MOD-02, FLOW-35, FLOW-36, FLOW-37, FLOW-38, IF-095, IF-096, IF-097, IF-098, ADR-057
- Scope: internal/app/release26_integration_test.go
- Depends: T-350, T-354, T-360

在隔离 Git 项目中串联后台等待、交错批准、前置提交、下游开工、旧报告阻断、重跑验收和任务提交。用真实 CLI、门禁事件及 Git 钩子核对最终批准记录与提交范围。核对 8 条验收标准、29 个用例逐项有通过记录，运行全量 Go 测试、并发相关包竞态测试和 integration、lint、unit、smoke、全量检查。仅在全部通过后按需求变更流程另行办理 Current-Release 切换，未获批准保持 25。

## Release 26.1（批次 27）

按 CHG-087 和 ADR-058 执行。只从前置均已提交完成的候选中按编号取一项。每项先保留失败复现，再补实现与同编号回归，记录前后命令、退出状态和遗留风险。修复任务不扩大模块公开导出面。每个任务单独提交，非产物与非生成文件增删合计不超过 400 行。

并发回归用独立进程和同步点控制先后，在临时工作区注入中断。批准测试只操作隔离样本。每项按实际输入重跑受影响的集成测试，旧证据禁止补绑。单项完成前核对相关用例、进度和门禁，收尾再次核对整批覆盖。

### T-362 区分非 Git 项目、空仓库与版本读取失败
- Status: Done
- Kind: fix
- Covers: AC-092-1, AC-092-2, AC-017-1
- Design: MOD-07, MOD-09, IF-007, IF-009, ADR-058
- Flow: FLOW-39
- Scope: internal/vcs/vcs.go, internal/vcs/vcs_test.go, internal/vcs/task_archive.go, internal/workspace/workspace.go, internal/workspace/workspace_test.go, internal/app/dependency_git_integration_test.go, internal/app/bootstrap_integration_test.go
- Depends:

复现 Git 不在 PATH 时把仓库当作非 Git 的误判。保留探测错误，按项目根解析子目录、工作树及版本路径。覆盖非仓库、空仓库、真实根提交、浅克隆缺父对象和命令不可用，验证只有确证非仓库才允许工作区判定。自举追溯反例使用未占用的需求编号，避免与新增 FR-099 冲突，保留对 trace.01 的精确断言。

### T-363 统一摘要、写门禁与新完成任务的版本判定
- Status: Done
- Kind: fix
- Covers: AC-096-2, AC-092-1, AC-092-2
- Design: MOD-15, MOD-11, MOD-05, IF-007, IF-009, IF-014, IF-017, IF-028, IF-095, ADR-058
- Flow: FLOW-39
- Scope: internal/approval/dependencies*.go, internal/approval/plan*.go, internal/approval/approval.go, internal/approval/approval_test.go, internal/gate/gate.go, internal/gate/gate_test.go, internal/gate/stage.go, internal/rules/builtin/task_07.go, internal/rules/builtin/util.go, internal/rules/builtin/testdata/task.07/**, internal/app/dependency_git_integration_test.go, internal/app/dependency_integration_test.go
- Depends: T-362

修复子目录跳过基准、无锁和 v1 仅凭本地 Done 放行。将读取错误带入依赖图，按各自版本枚举归档。逐例实现 AC-096-2 的 N1、E1、B1、B2，对照 SessionStart、等待 JSON、InProgress、写源码和 task.07，保留规划期引用。修正阶段门禁直接读取仓库根任务文件及比对仓库相对路径导致子项目已提交前置仍被拒绝的问题。

### T-364 拦截新完成即归档及历史提交中的依赖绕过
- Status: Done
- Kind: fix
- Covers: AC-096-1, AC-092-2
- Design: MOD-05, MOD-15, IF-007, IF-014, IF-095, ADR-058
- Flow: FLOW-39
- Scope: internal/rules/builtin/commit_06.go, internal/rules/builtin/task_07.go, internal/rules/builtin/util.go, internal/rules/builtin/testdata/commit.06/**, internal/rules/builtin/testdata/task.07/**, internal/approval/dependencies*.go, internal/app/dependency_integration_test.go, internal/app/commit_approval_integration_test.go, internal/app/archive_dependency_integration_test.go
- Depends: T-363

复现前置 Blocked、下游手改 Done 后移入归档并携源码提交。按编号比较两版活跃及归档任务，保留新增归档的 Depends。覆盖 AC-096-1 的 N1、E1、E2、B1，实跑 pre-commit、commit-msg、check commits 和全量检查。核对纯改名不误报、后续完成不能改变历史结论。

### T-365 在写入回调前固定事务基线并保护外部修改
- Status: Done
- Kind: fix
- Covers: AC-094-2
- Design: MOD-06, IF-006, IF-074, IF-098, ADR-058
- Scope: internal/lock/approval*.go, internal/lock/textstore.go, internal/lock/lock.go, internal/lock/lock_test.go
- Depends:

复现回调期间主锁或正文被外部替换、发布阶段才备份导致覆盖。基于首次读取的字节准备备份并逐步核对，保留旧锁格式和缺文件语义。用同步点注入冲突、第二次替换失败和中断，检查恢复可重入、未知内容保留且无虚假成功。

### T-366 增加无副作用的一致批准读取入口
- Status: Done
- Kind: fix
- Covers: AC-075-2, AC-094-2
- Design: MOD-06, IF-006, IF-074, IF-099, ADR-058
- Scope: internal/lock/approval*.go, internal/lock/lock.go, internal/lock/textstore.go, internal/lock/lock_test.go
- Depends: T-365

修复读取时擅自恢复的问题，实现 ReadApprovalView，添加唯一 IF-099 锚点与同编号单测，运行 harness snapshot。覆盖已有写锁、首次无锁、未决日志、旧 v2 和缺失或损坏的 v3 正文。验证 Unix 与 Windows 非阻塞读取及忙错误，不在读取中创建运行文件。此项验证锁文件读取，T-368 验证完整差异展示。

### T-367 让预检与等待只读并把恢复交还写入者
- Status: Done
- Kind: fix
- Covers: AC-101-2, AC-094-2, AC-095-1
- Design: MOD-01, MOD-02, MOD-06, MOD-09, IF-009, IF-024, IF-073, IF-086, IF-098, IF-099, ADR-058
- Flow: FLOW-43
- Scope: internal/lock/approval*.go, internal/lock/lock.go, internal/lock/textstore.go, internal/workspace/workspace.go, internal/workspace/workspace_test.go, internal/app/approval_update*.go, internal/app/approve.go, internal/app/guided.go, internal/app/preflight.go, internal/app/wait_approve*.go, internal/app/approval_recovery_integration_test.go, internal/app/preflight_integration_test.go, internal/cli/release20_integration_test.go
- Depends: T-362, T-366

复现等待和预检读取时替中断事务回滚。拆出写入前恢复，写入回调复用 current，避免重入锁。实现 AC-101-2 的 N1、E1、B1，在真实子进程终止后逐字节比较主锁、正文、备份和日志，验证首次读取计入超时，旧完成事件不提前唤醒。修正 CLI 旧用例要求 1 毫秒内必定完成首次读取的假设，分别验证首次读取超时与批准完成后的正常唤醒。

### T-368 为预览、差异和确认重算一致批次
- Status: Done
- Kind: fix
- Covers: AC-101-3, AC-094-1
- Design: MOD-02, MOD-15, MOD-24, IF-009, IF-029, IF-068, IF-072, IF-086, IF-099, ADR-058
- Flow: FLOW-43
- Scope: internal/approval/digest.go, internal/approval/approval.go, internal/approval/approval_test.go, internal/approval/plan*.go, internal/workspace/workspace.go, internal/workspace/workspace_test.go, internal/app/preflight*.go, internal/app/approveunit.go, internal/app/guided*.go, internal/app/approval_update*.go, internal/app/approval_view_integration_test.go, internal/preview/preview.go, internal/preview/views.go, internal/preview/preview_test.go, internal/cli/preview*.go
- Depends: T-363, T-367

复现旧元数据配新正文导致待批差异消失。在读取间隙完成另一批批准，校验 Pending、Before、提示和批次码均来自同一视图。实现 AC-101-3 的 N1、E1、B1，核对回环、终端及预览 HTML，保留无在途事务时的历史正文降级。

### T-369 让依赖审计只合并本次核验的字段
- Status: Done
- Kind: fix
- Covers: AC-094-1, AC-094-2
- Design: MOD-16, MOD-02, IF-047, IF-049, IF-098, ADR-058
- Flow: FLOW-41
- Scope: internal/toolrun/audit.go, internal/toolrun/audit_test.go, internal/app/audit.go, internal/app/audit_integration_test.go, internal/app/audit_concurrency_integration_test.go
- Depends: T-365

复现审计等待网络期间另一进程批准成功，网络返回后批准丢失。用可控 fetch 暂停和恢复，锁外查询、锁内重核依赖并只合并 Deps。验证同键冲突、网络失败、无冲突并发批准，补 AC-098-1/N1。审计入口遇未决事务时先由写入方恢复，再重载工作区，避免网络查询前永久报忙。

### T-370 使需求锁定与归档复用最新批准状态
- Status: Done
- Kind: fix
- Covers: AC-094-2, AC-075-1, AC-075-2
- Design: MOD-02, MOD-06, IF-023, IF-075, IF-098, ADR-058
- Flow: FLOW-41
- Scope: internal/app/lock.go, internal/app/lock_integration_test.go, internal/app/archive.go, internal/app/archive_integration_test.go, internal/app/maintenance_lock*.go, internal/lock/approval*.go, internal/lock/textstore.go, internal/lock/lock_test.go
- Depends: T-367

复现锁定与归档整份写回过期副本。分别处理 Items 变更、旧格式迁移、已归档正文裁剪，先核验再修改。注入归档写入失败，核对任务、进度与两份批准文件一致，验证旧版与空锁行为。

### T-371 保护规格同步和跨仓契约更新中的并发批准
- Status: Done
- Kind: fix
- Covers: AC-094-1, AC-094-2
- Design: MOD-02, IF-083, IF-084, IF-098, IF-099, ADR-058
- Flow: FLOW-41
- Scope: internal/app/spec.go, internal/app/spec_integration_test.go, internal/app/federation.go, internal/app/federation_integration_test.go, internal/app/maintenance_lock*.go
- Depends: T-370

规格导出和同步不再混读正文，禁止将旧批准集合覆盖到最新锁。分别验证同步规格、契约与另一进程批准交错，同一单位冲突时不写入，独立字段合并。dry-run 不触碰事务状态。

### T-372 保护升级回滚并复核全部正式写入口
- Status: Done
- Kind: fix
- Covers: AC-098-1, AC-094-2
- Design: MOD-02, MOD-06, IF-023, IF-047, IF-075, IF-083, IF-084, IF-092, IF-098, ADR-058
- Flow: FLOW-41
- Scope: internal/app/app.go, internal/app/upgrade.go, internal/app/upgrade_test.go, internal/app/upgrade_fixtures_test.go, internal/app/maintenance_lock*.go, internal/app/approval_recovery_integration_test.go, internal/app/archive.go, internal/app/spec_integration_test.go, internal/lock/approval_tx.go, internal/lock/approval_tx_test.go
- Depends: T-369, T-371

修复恢复旧升级备份撤销后续批准。区分本次写入与外部变化，核对迁移、自动回滚、显式回滚和失败找回。补 AC-098-1 的 E1、B1，连同 N1 检查各写入者。检索正式主锁与正文写入路径，确认均受同一协议约束。补齐旧版本原始字节及正文缺失状态的事务恢复，移除旧直写辅助函数并迁移其测试调用。

### T-373 协调快照登记、恢复和批准发布
- Status: Done
- Kind: fix
- Covers: AC-098-2, AC-094-2
- Design: MOD-02, MOD-06, MOD-11, IF-018, IF-024, IF-025, IF-086, IF-098, ADR-058
- Flow: FLOW-41
- Scope: internal/lock/approval*.go, internal/gate/snapshot*.go, internal/gate/gate.go, internal/gate/gate_test.go, internal/app/gate*.go, internal/app/approval_update*.go, internal/app/approve.go, internal/app/guided.go, internal/app/approval_concurrency_integration_test.go, internal/app/snapshot_race_integration_test.go
- Depends: T-368, T-370, T-372

复现最后一次忙碌检查后 pwd 获取旧快照并撤销新批准。在同一工作区互斥下调用 Before、After，普通命令运行和人工等待期间释放互斥。完成 AC-098-2 的 N1、E1、B1，覆盖两种先后、迟到事件、过期确认、失败恢复和多个活动快照。

### T-374 保留三种宿主的真实命令上下文及事件归属
- Status: Done
- Kind: fix
- Covers: AC-095-1, AC-095-2
- Design: MOD-12, MOD-11, IF-017, IF-018, IF-019, ADR-058
- Flow: FLOW-42
- Scope: internal/adapter/agy/*.go, internal/adapter/claudecode/*.go, internal/adapter/codex/*.go, internal/adapter/hookjson/*.go, internal/adapter/claudecode_test.go, internal/adapter/adapter_test.go, internal/gate/gate.go, internal/gate/snapshot*.go, internal/gate/gate_test.go
- Depends: T-373

修复同会话后置事件无法区分调用的问题。保留实际执行目录、原始命令与可用调用编号，缺失时仅匹配唯一登记。回放三个适配器的命令前、成功、失败、重复与乱序事件，确保不消费其他快照。

### T-375 仅为可确认的 Harness 等待入口免除快照
- Status: Done
- Kind: fix
- Covers: AC-095-1, AC-095-2
- Design: MOD-11, MOD-02, IF-017, IF-018, IF-019, IF-025, ADR-058
- Flow: FLOW-42
- Scope: internal/gate/command*.go, internal/gate/gate.go, internal/gate/gate_test.go, internal/app/gate*.go, internal/app/wait_hook_integration_test.go, internal/app/wait_approve_integration_test.go, internal/cli/gate.go, internal/cli/release20_integration_test.go
- Depends: T-374

复现其他仓库同名 go run 入口写受保护文件却未恢复。分离语法筛选与程序身份判断，核对受信二进制、源码根与执行上下文，身份不明走普通门禁。补 AC-099-1 的 E1、E2，检查找回副本、PATH 遮蔽、复合命令和代理代批拒绝。

### T-376 端到端验证可信等待、超时与唤醒
- Status: Done
- Covers: AC-099-1, AC-095-1
- Design: MOD-02, MOD-01, IF-019, IF-025, IF-086, IF-087, ADR-058
- Flow: FLOW-42
- Scope: internal/app/wait_hook_integration_test.go, internal/app/wait_approve_integration_test.go, internal/app/agents_integration_test.go, internal/app/agy_integration_test.go, internal/cli/release20_integration_test.go
- Depends: T-375

补 AC-099-1 的 N1、B1。用真实 CLI 和三种事件输入延迟后置事件，验证受信安装及受信自举两条路径、终端与回环确认、超时 JSON、保留其他快照。受信条件必须由隔离夹具提供，禁止放宽实际身份判定。

### T-377 按本次真实批准增量投递会话通知
- Status: Done
- Kind: fix
- Covers: AC-101-1, AC-094-1
- Design: MOD-02, MOD-01, IF-024, IF-044, IF-086, IF-087, IF-098, ADR-058
- Flow: FLOW-43
- Scope: internal/app/approve.go, internal/app/approveunit.go, internal/app/approval_update*.go, internal/app/guided*.go, internal/app/approval_concurrency_integration_test.go, internal/cli/approve_guided.go, internal/cli/cli.go, internal/cli/cli_test.go, internal/cli/release20_integration_test.go, internal/cli/approval_count_integration_test.go
- Depends: T-376

复现指定和级联批准固定报告一项、重复执行钩子。保留原错误入口，CLI 使用 ApproveTarget 的会话摘要，互斥内确定完成资格，锁外执行通知。补 AC-101-1 的 N1、E1、B1，实测多项、零项、部分成功、并发清零、钩子失败及终端和回环的一致性。

### T-378 按语言登记额外输入并稳定计算摘要
- Status: Done
- Kind: fix
- Covers: AC-093-1
- Design: MOD-09, IF-009, IF-010, IF-096, ADR-058
- Scope: internal/workspace/workspace.go, internal/workspace/workspace_test.go, internal/workspace/sources.go, internal/workspace/integration*.go, internal/workspace/lang*.go
- Depends: T-368

修复无关语言使记录过期且自定义输入无法声明的问题。按 IF-010 解析 integrationInputs，校验语言、根路径、匹配集合和可读性。核对跨语言显式依赖、文件增删与排序，验证声明只能增加输入，进度及运行时变化不触发重跑。

### T-379 覆盖嵌入资源、夹具和运行器读取的输入
- Status: Done
- Kind: fix
- Covers: AC-093-1
- Design: MOD-09, IF-009, IF-096, ADR-058
- Scope: internal/workspace/integration*.go, internal/workspace/sources.go, internal/workspace/workspace_test.go
- Depends: T-378

复现模板、testdata 和运行器配置变化不影响摘要。按正确的相对目录解析 Go embed、overlay 清单及替代文件、nextest 配置和脚本。表驱动验证路径集合及内容变化，覆盖隐藏文件、空匹配和输入输出重合，无法解析时指向声明方法。

### T-380 用实际变红的测试核对旧证据失效
- Status: Done
- Covers: AC-097-1, AC-093-1
- Design: MOD-02, MOD-09, MOD-05, IF-014, IF-096, IF-097, ADR-058
- Flow: FLOW-40
- Scope: internal/app/evidence_integration_test.go, internal/app/input_evidence_integration_test.go, internal/workspace/integration*.go, internal/rules/builtin/test_02.go, internal/rules/builtin/task_08.go, internal/rules/builtin/util.go, internal/rules/builtin/test_02_test.go
- Depends: T-364, T-379

覆盖 AC-097-1 的 N1、E1、E2、B1。在隔离项目保存成功报告，只改嵌入模板使同名测试实跑失败，分别检查 test.02、task.08、全量检查与修复重跑。对照 JUnit、Go JSONL、无关分片和运行中变更。

### T-381 校验嵌套 JUnit 与 Go 测试事件完整性
- Status: Done
- Kind: fix
- Covers: AC-093-1
- Design: MOD-08, IF-008, ADR-058
- Scope: internal/testreport/integration*.go, internal/testreport/testreport.go, internal/testreport/testreport_test.go
- Depends:

修复只核对根计数及 JSONL 孤立终态通过的问题。提供 IF-008 严格解析入口，逐套件汇总，逐包及测试校验生命周期。覆盖失败、错误、跳过、可选计数、截断、重复及并发子测试，保留原有非集成解析行为。

### T-382 将合成报告夹具迁移到完整运行序列
- Status: Done
- Kind: fix
- Covers: AC-093-2
- Design: MOD-02, MOD-05, MOD-09, IF-008, IF-014, IF-096, ADR-058
- Flow: FLOW-40
- Scope: internal/app/testreport_integration_test.go, internal/app/defense_integration_test.go, internal/app/dod_integration_test.go, internal/app/monorepo_gov_integration_test.go, internal/app/integration_run_integration_test.go, internal/app/evidence_integration_test.go, internal/app/prd_integration_test.go, internal/app/ext_integration_test.go, internal/app/unit_integration_test.go, internal/app/task_integration_test.go, internal/app/stage_gate_integration_test.go, internal/app/upgrade_fixtures_test.go, internal/rules/builtin/reportview_test.go, internal/rules/builtin/test_02_test.go, internal/rules/builtin/testdata/test.02/**, internal/rules/builtin/testdata/task.08/**, internal/workspace/integration_test.go, internal/toolrun/integration_test.go
- Depends: T-372, T-380, T-381

替换仅含 pass 的历史正例，集中构造含包和测试起止的合成数据，保留故意截断的反例。核查历史用例与升级样本，禁止对真实旧报告补写当前摘要。运行受影响包测试并比较迁移前后的业务断言。

### T-383 在报告发布与读取端使用同一完整性判定
- Status: Done
- Kind: fix
- Covers: AC-100-1, AC-093-2
- Design: MOD-02, MOD-08, MOD-09, MOD-16, IF-008, IF-096, IF-097, ADR-058
- Flow: FLOW-40
- Scope: internal/testreport/integration_strict.go, internal/testreport/integration_test.go, internal/toolrun/integration*.go, internal/workspace/integration*.go, internal/app/integration_run_integration_test.go, internal/app/testreport_integration_test.go, internal/app/report_integrity_integration_test.go, internal/rules/builtin/test_03.go, internal/rules/builtin/test_02_test.go
- Depends: T-382

覆盖 AC-100-1 的 N1、E1、E2。发布与验收均校验已核对摘要的字节，拒绝内层声明三个测试一个失败却只有两个通过的 XML 和不闭合的 JSONL。验证 test.03 仍能定位真实失败，保留计划中和跳过语义。修复真实 go test -count=2 首轮结束后同名测试再次启动被误拒的问题，保留各轮结果，拒绝未结束即重复启动与孤立终态。

### T-384 在移动文件前确定报告输出的唯一归属
- Status: Done
- Kind: fix
- Covers: AC-100-2, AC-093-1
- Design: MOD-16, MOD-09, IF-062, IF-096, IF-097, ADR-058
- Flow: FLOW-40
- Scope: internal/toolrun/integration*.go, internal/workspace/integration*.go, internal/app/report_ownership_integration_test.go, internal/app/integration_run_integration_test.go
- Depends: T-383

复现 mvn -f pom.xml 搭配 *.xml 将项目文件移走，以及 C++ 输出前缀误判。先检查整份清单再隔离。覆盖 AC-100-2 的 N1、E1、B1，实测 Go 与 C++、XML 与 JSON 输入、末项冲突、越界路径及失败找回。

### T-385 隔离同语言的跨进程运行与中断恢复
- Status: Done
- Kind: fix
- Covers: AC-093-1
- Design: MOD-16, MOD-02, IF-061, IF-097, ADR-058
- Flow: FLOW-40
- Scope: internal/toolrun/integration*.go, internal/app/integration_concurrency_integration_test.go, internal/app/integration_run_integration_test.go
- Depends: T-384

复现甲进程留下通过的 XML 后退出 7，乙进程未生成报告却退出 0 并复用甲的输出。按真实工作区和语言串行化从准备至发布的全过程，验证进程退出后旧子进程不能污染新一轮。补 AC-097-2 的 E1、B1，测试不同语言并行。

### T-386 发布第 2 版运行记录并拒绝跨次报告
- Status: Done
- Kind: fix
- Covers: AC-097-2, AC-093-2
- Design: MOD-09, MOD-16, MOD-02, IF-096, IF-097, ADR-058
- Flow: FLOW-40
- Scope: internal/workspace/integration*.go, internal/toolrun/integration*.go, internal/app/integration_concurrency_integration_test.go, internal/app/integration_run_integration_test.go, internal/app/monorepo_gov_integration_test.go, internal/app/evidence_integration_test.go, internal/rules/builtin/reportview_test.go, internal/rules/builtin/test_02_test.go, internal/rules/builtin/testdata/test.02/**, internal/rules/builtin/testdata/task.08/**
- Depends: T-385

为每次执行分配 runId，建立未完成标记，核对输入及输出后原子发布。读端拒绝旧格式、空标识和过期记录，给出逐语言重跑命令。补 AC-097-2/N1，连同 E1、B1 实跑两进程回归，检查隔离工作区、互不覆盖的分片和历史合成记录。

### T-387 移除语言后仅清理可确认的过期受管记录
- Status: Done
- Kind: fix
- Covers: AC-100-3, AC-093-2
- Design: MOD-09, MOD-16, MOD-02, IF-096, IF-097, ADR-058
- Flow: FLOW-40
- Scope: internal/workspace/integration*.go, internal/toolrun/integration*.go, internal/app/monorepo_gov_integration_test.go, internal/app/language_removal_integration_test.go
- Depends: T-386

复现去掉 Python 后旧 integration-python.json 持续阻断 Go。逐语言取得互斥，复查配置、记录内容与归属后隔离旧记录并列出找回位置。覆盖 AC-100-3 的 N1、E1，验证重复执行、用户文件、当前失效记录与未知冲突。

### T-388 分开 Rust 本地测试命令和 CI 工具准备
- Status: Done
- Kind: fix
- Covers: AC-100-4, AC-093-2
- Design: MOD-14, MOD-13, MOD-02, MOD-16, IF-020, IF-034, IF-097, ADR-058
- Flow: FLOW-44
- Scope: internal/toolrun/integration.go, internal/lang/rust/rust.go, internal/lang/rust/rust_test.go, internal/scaffold/ci.go, internal/scaffold/ci_test.go, internal/scaffold/templates/langs/rust/**, internal/app/rust_integration_test.go, internal/app/rust_tooling_integration_test.go
- Depends: T-387

复现本地集成测试启动 Linux 下载器。默认仅调用 cargo nextest run --profile ci，按 CI 平台显式准备工具。覆盖 AC-100-4 的 N1、E1，使用记录调用的工具替身与空用户目录，断言缺工具时不联网、不安装、由集成执行器在默认命令失败时给出安装与重跑指引。

### T-389 为 CI 模板和升级计划建立离线版本能力判定
- Status: Done
- Kind: fix
- Covers: AC-051-1, AC-051-2, AC-093-2
- Design: MOD-13, IF-020, IF-021, IF-037, IF-091, ADR-058
- Scope: internal/scaffold/ci*.go, internal/scaffold/scaffold_test.go, internal/scaffold/upgrade_test.go
- Depends: T-388

复现格式正确的旧固定版本无法执行模板命令。分开版本语法、模板所需能力及证据格式，建立离线判定与可控测试版本样本。验证 0.25.2、未知版本、兼容目标、产品模式和自举。此步先测判定函数，不收紧生产入口，不虚构首个兼容发行号。

### T-390 迁移旧版 CI 正例并保留历史升级反例
- Status: Done
- Kind: fix
- Covers: AC-051-2, AC-091-2
- Design: MOD-02, MOD-01, MOD-13, IF-020, IF-091, IF-092, ADR-058
- Flow: FLOW-44
- Scope: internal/app/agents_integration_test.go, internal/app/api_test.go, internal/app/baseline_integration_test.go, internal/app/cfg_integration_test.go, internal/app/ci_integration_test.go, internal/app/csharp_integration_test.go, internal/app/docref_integration_test.go, internal/app/doctor_integration_test.go, internal/app/evidence_integration_test.go, internal/app/gate_integration_test.go, internal/app/init_integration_test.go, internal/app/initci_integration_test.go, internal/app/multilang_integration_test.go, internal/app/prd_integration_test.go, internal/app/release23_integration_test.go, internal/app/release24_integration_test.go, internal/app/release25_integration_test.go, internal/app/rust_integration_test.go, internal/app/swift_integration_test.go, internal/app/ui_integration_test.go, internal/app/upgrade_fixtures_test.go, internal/app/upgrade_test.go, internal/app/ci_version_test.go, internal/cli/release18_integration_test.go, internal/cli/release19_integration_test.go, internal/cli/upgrade_test.go, internal/scaffold/ci_test.go, internal/scaffold/scaffold_test.go, internal/scaffold/upgrade_test.go
- Depends: T-376, T-387, T-389

将各包仅依赖版本固定行为的成功样本改为可验证能力的测试构建，保持旧模板固定与校验断言。保留旧版本作为升级来源和不兼容目标，不作全局字符串替换。复跑初始化、历史迁移、代理和产品模式样本。

### T-391 阻断目标版本不支持的集成模板
- Status: Done
- Kind: fix
- Covers: AC-102-2, AC-051-2
- Design: MOD-13, MOD-02, MOD-01, IF-020, IF-021, IF-026, IF-037, IF-091, IF-092, ADR-058
- Flow: FLOW-44
- Scope: internal/scaffold/ci*.go, internal/scaffold/scaffold.go, internal/scaffold/scaffold_test.go, internal/scaffold/upgrade*.go, internal/app/init.go, internal/app/upgrade.go, internal/app/initci_integration_test.go, internal/app/upgrade_test.go, internal/app/ci_version_integration_test.go, internal/cli/init.go, internal/cli/upgrade*.go
- Depends: T-390

覆盖 AC-102-2 的 N1、E1、B1。令生成、预演、升级与 cfg.02 复用离线能力判断，旧 pin 允许作为迁移来源。隔离执行生成的命令，确认不兼容目标写入前失败，升级保留批准和本地改动。明确区分测试构建与真实发布包。

### T-392 按运行清单收集和核对分片产物
- Status: Done
- Kind: fix
- Covers: AC-093-2, AC-061-4
- Design: MOD-16, MOD-09, MOD-02, IF-030, IF-031, IF-096, IF-097, ADR-058
- Flow: FLOW-44
- Scope: internal/toolrun/integration*.go, internal/toolrun/toolrun.go, internal/toolrun/unit.go, internal/workspace/integration*.go, internal/workspace/lang*.go, internal/app/run.go, internal/app/run_test.go, internal/app/shard_reports_integration_test.go
- Depends: T-387, T-388

修复作业扫描共享报告目录导致混入旧文件。仅暂存本次语言的原始报告、记录及 lint、unit 输出，保留相对路径。验证缺片、重复路径、未知语言、受版本控制的旧文件和嵌套目录，汇总前拒绝冲突。

### T-393 让两种 CI 只传输本作业的报告并同步指引
- Status: Done
- Kind: fix
- Covers: AC-093-2, AC-061-4
- Design: MOD-13, MOD-02, IF-020, IF-021, IF-091, IF-097, ADR-058
- Flow: FLOW-44
- Scope: internal/scaffold/ci*.go, internal/scaffold/templates/ci/**, internal/scaffold/templates/langs/*/files/docs/lang/*.md, internal/scaffold/templates/skills/test/SKILL.md, internal/scaffold/templates/skills/implement/SKILL.md, internal/scaffold/skills_integration_test.go, internal/app/ci_integration_test.go, internal/app/initci_integration_test.go, internal/app/multilang_integration_test.go, internal/app/monorepo_gov_integration_test.go
- Depends: T-391, T-392

修复 GitHub Actions 和 GitLab CI 上传整个共享目录及先合并后校验的行为。生成独立语言目录、上传清单与汇总步骤，覆盖单语言和产品模式。同步旧记录重跑、额外输入、工具安装和版本指引。用仓库构建的 CLI 自举受管副本，运行 cfg.02 并核对 init、upgrade。

### T-394 用独立检出实测分片传输和两种合并顺序
- Status: Done
- Covers: AC-102-1
- Design: MOD-02, MOD-13, IF-020, IF-021, IF-096, IF-097, ADR-058
- Flow: FLOW-44
- Scope: internal/app/shard_transport_integration_test.go, internal/app/ci_integration_test.go, internal/scaffold/ci_test.go
- Depends: T-393

覆盖 AC-102-1 的 N1、E1、B1。在独立目录执行两种模板的命令并按产物声明打包与还原，自定义报告路径下分别正序、逆序汇总，校验结果及文件清单相同。植入旧记录、漏传和路径冲突，断言拒绝。记录本地模拟与实际远端 CI 的验证边界。

### T-395 串联验证 Release 26.1 并复查告警
- Status: Done
- Covers: AC-096-1, AC-096-2, AC-097-1, AC-097-2, AC-098-1, AC-098-2, AC-099-1, AC-100-1, AC-100-2, AC-100-3, AC-100-4, AC-101-1, AC-101-2, AC-101-3, AC-102-1, AC-102-2
- Design: MOD-02, IF-095, IF-096, IF-097, IF-098, IF-099, FLOW-39, FLOW-40, FLOW-41, FLOW-42, FLOW-43, FLOW-44, ADR-058
- Scope: internal/app/release261_integration_test.go
- Depends: T-377, T-394

以隔离仓库串联真实 Git 门禁、批准读写与等待、运行隔离和 CI 汇总。对照 FLOW-39 至 FLOW-44，逐项核对本轮 16 条标准的 50 例及 Release 26 的 29 例均有通过记录。运行全量 Go 测试、并发相关包竞态检测、integration、lint、unit、smoke、test.02、task.08、全量及提交范围检查。复核 doc.05 与六项 evo.02，比较变更共现、拦截和扇出，记录未实测平台与剩余风险。独立评审通过后另走 change 审批切换 Current-Release，本任务保持 26。

## Release 26.2（批次 28）

按 CHG-088、ADR-059 执行。只从 Depends 已全部完成并提交的任务中取编号最小者。每项先在隔离样本保留失败复现或基线，再补实现与对应回归。用仓库构建的 CLI 验证，记录命令、退出码、证据位置及未验证项。按任务更新进度并单独提交，非产物与非生成文件增删合计不超过 400 行。审批与中断实验只操作临时项目，禁止为旧报告补写记录。

### T-396 识别嵌套命令实际读取的静态脚本
- Status: Done
- Kind: fix
- Covers: AC-103-1, AC-097-1
- Design: MOD-09, IF-062, IF-096, ADR-059
- Flow: FLOW-45
- Scope: internal/workspace/integration_resources*.go, internal/workspace/integration_inputs*.go, internal/workspace/integration_script*.go
- Depends:

复现 sh -c 和 env 转发脚本变化后摘要不变。复用命令语法解析，按 cwd 展开静态包装层，遍历多条命令，去重脚本并核对文件内容。用 IF-096 测试直接调用、嵌套引号与空格、不同目录同名文件、重复引用和只改第二个脚本。用哨兵文件证明分析不执行命令替换。拒绝越界、失踪和无法安全解析的脚本。

### T-397 绑定动态脚本选择和本语言声明
- Status: Done
- Kind: fix
- Covers: AC-103-2, AC-097-1
- Design: MOD-09, IF-096, ADR-059
- Flow: FLOW-45
- Scope: internal/workspace/integration_resources*.go, internal/workspace/integration_inputs*.go, internal/workspace/integration_script*.go, internal/workspace/integration.go
- Depends: T-396

复现存在无关声明时漏验 env sh "$SCRIPT"。按实际展开顺序解析变量与包装赋值，核对本语言声明的实际文件集合。用两个内容相同且同模式命中的文件验证改选会失效。缺声明、声明错配、跨语言借用、未设置变量、越界或选择不确定都应阻断。核对诊断和记录不泄露环境值与凭据，验证包装旧记录重跑和普通命令摘要兼容。

### T-398 用新进程验证旧通过报告不能证明已变更的脚本
- Status: Done
- Kind: fix
- Covers: AC-103-1, AC-103-2, AC-093-2
- Design: MOD-02, MOD-09, MOD-16, IF-038, IF-096, IF-097, ADR-059
- Flow: FLOW-45
- Scope: internal/app/input_evidence_integration_test.go, internal/app/script_evidence_integration_test.go, internal/toolrun/integration_shard.go, internal/workspace/integration.go, internal/workspace/integration_inputs*.go, internal/workspace/integration_resources*.go, internal/workspace/integration_script*.go
- Depends: T-397

补齐独立评审复现的 exec、command 转发漏验、循环重绑变量误用和普通 export 误拒。覆盖两条标准各自的 N1、E1、E2、B1。先跑通子工程和分片，再仅改内层脚本使其退出 7，保留原报告，分别用新进程运行 test.02、task.08 和全量检查。核对语言、重跑命令、真实失败和修复后恢复。执行期间用同步点修改或移走脚本，确认不发布成功。验证只读验收无写入、变量改选、无关变量与历史记录，并在独立检出重验分片。

### T-399 在 Windows 受控启动并等待整棵测试进程树
- Status: Done
- Kind: fix
- Covers: AC-097-2
- Design: MOD-16, IF-061, IF-097, ADR-059
- Flow: FLOW-46
- Scope: internal/toolrun/integration_guard*.go, internal/toolrun/integration_windows*.go, internal/toolrun/integration_job*.go, internal/toolrun/integration_unix.go, internal/toolrun/integration.go, internal/toolrun/integration_test.go
- Depends:

实现 AC-104-1 所需的进程树隔离。此项验证启动与等待契约及 Windows 构建，原生运行由 T-401 单独验收。复现实现在 Windows 上直接认定后代已退出的偏差。按运行创建专用作业，在执行用户代码前完成关联，禁止控制句柄泄漏和后代脱离。保留父进程真实结果，作业未空禁止发布或复用路径。用平台测试覆盖关联失败不执行、父进程先退、正常回收与句柄释放。保持 IF-061 的 shell 选择和工作目录，交叉编译与原生执行分别记录。

### T-400 保护 Windows 中断后的活动标记和恢复
- Status: Done
- Kind: fix
- Covers: AC-097-2
- Design: MOD-16, IF-097, ADR-059
- Flow: FLOW-46
- Scope: internal/toolrun/integration_guard*.go, internal/toolrun/integration_windows*.go, internal/toolrun/integration_job*.go, internal/toolrun/integration_unix.go, internal/toolrun/integration.go, internal/toolrun/integration_test.go
- Depends: T-399

实现 AC-104-2 所需的中断保护。此项验证恢复状态与互斥，原生中断和后代写入由 T-401 单独验收。修复父进程退出后过早移除活动标记的问题。按工作区、语言和本轮身份保护登记、交接与重复恢复。注入启动中断、等待失败、旧标记和标记换代，在丢失进程状态时拒绝复用，给出核查、找回和重跑指引。验证不能误清活动轮次、误杀无关进程或删除用户原件，确认安全后用新编号恢复，复跑非 Windows 互斥与中断测试。

### T-401 在原生 Windows 验证迟到写入和跨进程恢复
- Status: Done
- Covers: AC-104-1, AC-104-2
- Design: MOD-02, MOD-16, IF-038, IF-097, ADR-059
- Flow: FLOW-46
- Scope: internal/app/integration_concurrency_integration_test.go, internal/app/windows_tree_integration_test.go, internal/app/windows_recovery_integration_test.go, internal/app/foundation_simplification_integration_test.go, internal/app/release264_integration_test.go
- Depends: T-400

覆盖两条标准各自的 N1、E1、B1。用真实 CLI、子孙进程和同步信号控制迟到写入，父进程分别退出 0、7，另起同语言无输出命令，断言无法借用旧结果。分别终止 Harness 和测试父进程，核对忙、连续恢复、原件找回和新编号。验证独立工作区及无冲突语言可并行。保留原生系统与测试日志，跳过或仅交叉编译不能计为通过。

原生验收仍阻断。保留 `internal/app/windows_tree_integration_test.go` 在本任务 Scope 内以对齐历史提交 `5df2e2e3` 及 AC-104 六例原生回归（与 `T-431` 通过 `Depends: T-401` 显式排序），执行原生命令须包含 `T-422` 与 `T-441` 补强后的独立完成信号与故障分支。

### T-402 统一报告递归枚举与匹配范围
- Status: Done
- Kind: fix
- Covers: AC-100-2
- Design: MOD-09, IF-009, IF-096, ADR-059
- Flow: FLOW-45
- Scope: internal/workspace/integration.go, internal/workspace/integration_reports*.go, internal/workspace/integration_test.go, internal/workspace/integration_inputs*.go, internal/workspace/integration_outputs*.go, internal/workspace/sources.go, internal/workspace/sources_test.go
- Depends: T-398

实现 AC-105-1 的发现与匹配，T-403 负责完整的本地集成验收。复现 out/**/*.jsonl 仅发现一层。让发现、归属和输入冲突判断共用基目录及路径语义，限制遍历范围，保留子工程默认目录。验证 JSONL、XML 的零层、一层、多层，重叠模式去重排序及单星号反例。排除批准数据、受管记录、备份和分片目录，保留被源码忽略的合法输出。越界、链接绕行和读取失败不返回部分成功。

### T-403 在移动前验证全部深层输出并逐份验收
- Status: Done
- Kind: fix
- Covers: AC-105-1, AC-100-2
- Design: MOD-09, MOD-16, MOD-02, IF-096, IF-097, ADR-059
- Flow: FLOW-45
- Scope: internal/workspace/integration*.go, internal/toolrun/integration.go, internal/toolrun/integration_test.go, internal/app/report_ownership_integration_test.go, internal/app/recursive_reports_integration_test.go
- Depends: T-402, T-400

AC-105-2 的跨检出一致性在 T-404 完成汇总校验后由 T-405 验收。修复深层候选漏查导致旧报告残留。覆盖 AC-105-1 的 N1、E1、B1 和 AC-105-2 的本地冲突。在真实项目验证最深报告删除、篡改、失败及空跑均被拒绝，定位路径并核对全量记录。让最后一项与脚本、其他输入或语言输出冲突，确认移动前整批拒绝。旧报告、用户文件、链接目标和其他语言记录逐字节核对。

### T-404 在分片暂存与汇总中复用报告归属检查
- Status: Done
- Kind: fix
- Covers: AC-102-1
- Design: MOD-16, MOD-09, MOD-02, IF-096, IF-097, ADR-059
- Flow: FLOW-44
- Scope: internal/toolrun/integration_shard*.go, internal/workspace/integration*.go, internal/app/shard_reports_integration_test.go, internal/app/recursive_shards_integration_test.go
- Depends: T-403

AC-105-2 的完整验收由 T-405 汇合本项反例和两平台正例。修复暂存和汇总独立匹配路径造成的差异。按目标位置复核递归清单、输入与归属，只上传当次生成文件。覆盖 AC-105-2 的 E1、B1。向末片植入深层冲突、越界或链接，验证首片也未写入。对受版本控制的旧报告、历史备份、重复暂存及嵌套分片做反例，保留已有文件。

### T-405 在两种 CI 的独立检出还原递归报告
- Status: Done
- Covers: AC-105-2, AC-102-1
- Design: MOD-02, MOD-13, IF-020, IF-091, IF-096, IF-097, ADR-059
- Flow: FLOW-44
- Scope: internal/app/shard_transport_integration_test.go, internal/app/recursive_transport_integration_test.go, internal/scaffold/ci_test.go
- Depends: T-404

覆盖 AC-105-2 的 N1。执行 GitHub Actions 与 GitLab CI 生成步骤，分别按正序、逆序还原同一组分片，比对原始目录、路径集合、文件摘要及验收结论。覆盖单语言递归输出，多语言混合 Go 与 JUnit，以及仅破坏深层文件的反例。保留作业日志，区分本地模拟与远端执行。

### T-406 在可执行帮助中明确整体汇总入口与参数
- Status: Done
- Kind: fix
- Covers: AC-102-1
- Design: MOD-01, MOD-02, IF-038, ADR-059
- Flow: FLOW-44
- Scope: internal/cli/cli.go, internal/cli/cli_test.go, internal/cli/collect*.go, internal/app/run.go, internal/app/run_test.go
- Depends:

实现 AC-106-1 的帮助与参数契约，T-407 用真实分片验收。复现 ToolKinds 已含 collect 而帮助漏列。列出 harness check collect、--json、流水线标识、下载目录、干净检出、失败重试和最终验收命令。检查实际帮助和分派，验证 --lang 仅适用于 integration、lint、unit，汇总拒绝它。保持普通本地项目不依赖分片变量，文本与 JSON 的退出状态一致。

### T-407 按帮助在干净检出实测汇总与失败恢复
- Status: Done
- Covers: AC-106-1
- Design: MOD-01, MOD-02, MOD-16, IF-038, IF-097, ADR-059
- Flow: FLOW-44
- Scope: internal/app/collect_cli_integration_test.go, internal/app/shard_reports_integration_test.go, internal/toolrun/integration_shard*.go, internal/app/run.go, internal/cli/cli.go, internal/cli/collect*.go
- Depends: T-404, T-406

AC-106-2 的完整验收需等待 T-408 同步项目指引，由 T-409 负责。覆盖 AC-106-1 的 N1、E1、B1 与 AC-106-2 的 B1。用构建出的 CLI 获取帮助，分别以文本和 JSON 在新检出汇总两片，对照文件字节，用调用哨兵证明汇总未执行语言工具，再做全量检查。分别注入缺标识、缺片、编号错误、已存在目标，验证非零、修复提示及原件未变。对照本地无分片流程和旧证据重跑。

### T-408 同步两种 CI 与初始化、升级后的项目指引
- Status: Done
- Kind: fix
- Covers: AC-106-1, AC-061-4
- Design: MOD-13, MOD-02, IF-020, IF-021, IF-091, ADR-059
- Flow: FLOW-44
- Scope: internal/scaffold/templates/skills/implement/SKILL.md, internal/scaffold/templates/skills/test/SKILL.md, internal/scaffold/templates/langs/*/files/docs/lang/*.md, internal/scaffold/templates/ci/**, internal/scaffold/ci*.go, internal/scaffold/skills_integration_test.go, internal/app/ci_integration_test.go, internal/app/initci_integration_test.go
- Depends: T-405, T-406

本项提供 AC-106-2 所需的生成指引与模式回归，跨入口一致性由 T-409 验收。修复项目指引缺少完整汇总步骤。按实际帮助说明 HARNESS_SHARD_ID 与 HARNESS_SHARD_ROOT、清单目录、干净检出、恢复和最终检查。核对两平台多语言作业后汇总、单语言单作业、产品模式无测试与汇总。对标准及产品项目做 init 和 upgrade 冒烟验证，保留定制内容。用仓库构建的 CLI 同步受管副本，核对 docs/lang/go.md 和 cfg.02。

### T-409 阻止帮助、接口说明与生成指引再次分歧
- Status: Done
- Covers: AC-106-2
- Design: MOD-01, MOD-02, MOD-13, IF-020, IF-038, IF-091, ADR-059
- Flow: FLOW-44
- Scope: internal/app/collect_contract_integration_test.go, internal/app/ci_integration_test.go, internal/cli/collect_contract_test.go, internal/scaffold/ci_test.go, internal/scaffold/skills_integration_test.go
- Depends: T-407, T-408

覆盖 AC-106-2 的 N1、E1。比对可执行检查集合与参数、IF-038、报告格式第 9 节、FLOW-44、两种 CI 和生成指引。对隔离副本逐项删除汇总入口或添加错误的 --lang，要求测试定位到文件与缺项。验证单语言和产品模式不误报，按语义比对，避免固定整段帮助文案。

### T-410 串联复验三批用例并复评九条告警
- Status: Done
- Covers: AC-103-1, AC-103-2, AC-104-1, AC-104-2, AC-105-1, AC-105-2, AC-106-1, AC-106-2
- Design: MOD-02, IF-038, IF-096, IF-097, FLOW-44, FLOW-45, FLOW-46, ADR-059
- Scope: internal/app/release262_integration_test.go
- Depends: T-401, T-409

用独立项目串联包装脚本改选、递归输出、分片还原、旧证据阻断与修复重跑。逐项对照本轮 26 例、Release 26.1 的 50 例与 Release 26 的 29 例，保留用例编号、平台、实际结果和报告来源。原生 Windows 未验证不能计入通过，远端流水线与本地模拟分列。

运行 go test ./...、相关包 go test -race、harness check integration、lint、unit、smoke、test.02、task.08、cfg.02、全量与本批提交范围检查。复查 MOD-02、MOD-09 的 doc.05。按 ADR-059 重取近 200 次提交共现、文件热点、扇出和 30 天拦截，优先复核 MOD-02 的 lint.01、task.08 及 MOD-11、MOD-13 的 gate.write。逐模块记录预期、误报或证据不足和复评条件，不改阈值。独立评审后另行批准版本切换，本批保持 Current-Release 为 26。

## Release 26.3（批次 29）

按 CHG-089、ADR-060 与 FLOW-47 至 FLOW-50 执行。只从已获批、全部前置已完成并提交的任务中选编号最小者。每项先在隔离项目重现偏差，再以仓库构建的 CLI 核对正反例。对照 Release 26.1 的 be6c638 和 Release 26.2 的 2f47571，保存命令、平台、输入、退出码及报告来源。历史样本只用去敏的最小项目，不依赖联网和开发机安装的版本。

每项单独更新进度并提交，非产物与非生成文件增删合计不超过 400 行。完成前核对 Covers 的全部用例，运行 integration、lint、unit、smoke、test 与全量门禁，提交后检查本次提交范围。补充现有契约的前置修复先复跑原有用例并增加针对性测试，新标准由对应的集成任务完整验收。不得以未来批次未纳入 Current-Release 或其他任务仍在计划中作为通过依据。

T-401 保持 Blocked，既有六例原生验收要求不变。进程身份与测试程序的修改由 T-420 至 T-422 负责，原生结果不能由这些任务代签。原生环境未就绪时先完成所有不依赖它的工作。T-410、T-431、T-432 均不能跨过原生验收。

### T-411 识别标准输入脚本和带值的解释器选项
- Status: Done
- Kind: fix
- Covers: AC-103-1, AC-097-1
- Design: MOD-09, IF-062, IF-096, ADR-060
- Flow: FLOW-47
- Scope: internal/workspace/integration_resources*.go, internal/workspace/integration_inputs*.go, internal/workspace/integration_script*.go, internal/workspace/integration_runner*.go
- Depends:

复现标准输入脚本变更未影响摘要、Python -s 漏验及 shell 把选项值当文件。区分标准输入、脚本、命令字符串和带值选项，保留工作目录和脚本顺序。测试有无同名选项文件、嵌套调用、重复引用及无法确定的输入，验证分析无执行副作用。为 AC-107-1 和 AC-107-3 增加可区别的摘要域，完整命令验收见 T-414、T-415。

### T-412 保留普通环境赋值和含空格路径的兼容性
- Status: Done
- Kind: fix
- Covers: AC-111-1
- Design: MOD-09, MOD-02, IF-096, IF-038, ADR-060
- Flow: FLOW-47
- Scope: internal/workspace/integration_resources*.go, internal/workspace/integration_script*.go, internal/workspace/integration_runner*.go, internal/app/script_compat_integration_test.go
- Depends: T-411

对照旧版复现空 GOFLAGS 误拒、env 展开后丢失赋值名和转义空格误判。覆盖 N1、E1、B1，分别验证空值、未设置、非空和无关变量。确认带引号和反斜杠的同名脚本修改后旧报告均失效，真实选择为空或未声明时仍拒绝，复跑 export、exec、command。

### T-413 识别变量重绑并核对实际脚本选择
- Status: Done
- Kind: fix
- Covers: AC-107-2
- Design: MOD-09, MOD-02, IF-096, IF-038, ADR-060
- Flow: FLOW-47
- Scope: internal/workspace/integration_resources*.go, internal/workspace/integration_inputs*.go, internal/workspace/integration_script*.go, internal/workspace/integration_runner*.go, internal/app/script_selection_integration_test.go
- Depends: T-412

复现 printf -v 改选后仍采信外层声明。按作用域区分可证明的改选与不可判定的写入，阻止回退旧值。覆盖 N1、E1、B1，核对同内容改选、分支、循环、读入、命令替换和无关变量。分别在发布、重新验收和分片还原检查未声明脚本与旧记录，敏感哨兵不得出现在日志或诊断中。

### T-414 从真实 CLI 验证解释器输入在各阶段失效
- Status: Done
- Covers: AC-107-1
- Design: MOD-02, IF-038, IF-096, FLOW-47, ADR-060
- Scope: internal/app/script_evidence_integration_test.go, internal/app/script_stdin_integration_test.go
- Depends: T-411

覆盖 N1、N2、E1、B1。每个命令从实际子工程生成通过报告，单改脚本为退出 7，再分别启动新进程运行 test.02、task.08 及全量检查。核对语言和重跑指引、只读阶段原件不变、真实退出码与修复后恢复。以同步信号触发执行中变化与消失，验证不发布成功。

### T-415 引入真实历史记录与分片的跨版本回归
- Status: Done
- Covers: AC-107-3
- Design: MOD-02, MOD-09, MOD-16, IF-038, IF-096, IF-097, ADR-060
- Flow: FLOW-47
- Scope: internal/app/testdata/evidence263/**, internal/app/historical_evidence_integration_test.go, internal/app/script_evidence_integration_test.go, internal/workspace/integration_inputs*.go, internal/toolrun/integration_shard.go
- Depends: T-413, T-414

覆盖 N1、E1、B1。离线生成并保留两版完整非空记录、最小报告与分片的可复验样本及来源，核对未改字节的旧输入也不能借用缺绑定记录。保留普通命令兼容对照。检查旧记录在第一次验收及汇总被拒，修复重跑后独立检出可通过。拒绝仅清空摘要替代旧版证据。

### T-416 逐段核对脚本和工作目录的实际访问路径
- Status: Done
- Kind: fix
- Covers: AC-108-1
- Design: MOD-09, MOD-02, IF-062, IF-096, IF-038, ADR-060
- Flow: FLOW-47
- Scope: internal/workspace/integration_paths*.go, internal/workspace/integration_resources*.go, internal/workspace/integration_inputs*.go, internal/workspace/integration_script*.go, internal/app/script_path_integration_test.go
- Depends: T-415

覆盖 N1、E1、B1。重现路径先折叠导致声明文件与实际脚本不同。核对 cwd 与每个原始目录段，比较可证明安全的父目录引用和链接绕行，验证根文件与实际文件内容相同也不误判。测试执行期间替换、失效链接、越界与读取阶段无副作用。

### T-417 在移动与还原前拒绝整组不安全输出
- Status: Done
- Kind: fix
- Covers: AC-108-2
- Design: MOD-09, MOD-16, MOD-02, IF-096, IF-097, IF-038, ADR-060
- Flow: FLOW-47
- Scope: internal/workspace/integration_paths*.go, internal/workspace/integration_outputs*.go, internal/workspace/integration_reports*.go, internal/toolrun/integration.go, internal/toolrun/integration_shard.go, internal/app/output_path_integration_test.go
- Depends: T-416

覆盖 N1、E1、B1。用临时父目录中的两份原件复现包装重定向错误覆盖，分别测试直接调用、env 内层、声明但尚不存在的目标。移动前完成整组核查，使用前复核对象。按两平台正反序验证末片才出现冲突也无部分写入，核对启动哨兵、原件位置和字节、其他语言记录及备份。

### T-418 防止一种语言的输出移走其他语言的自动输入
- Status: Done
- Kind: fix
- Covers: AC-109-1
- Design: MOD-09, MOD-16, MOD-02, IF-096, IF-097, IF-038, ADR-060
- Flow: FLOW-47
- Scope: internal/workspace/integration_inputs*.go, internal/workspace/integration_resources*.go, internal/workspace/integration_outputs*.go, internal/workspace/integration_owners*.go, internal/toolrun/integration.go, internal/toolrun/integration_shard.go, internal/app/cross_language_inputs_integration_test.go
- Depends: T-417

覆盖 N1、E1、E2、B1。复现 Python 单跑隔离并替换 Go 测试夹具。按语言收集显式和自动输入路径，核对夹具、嵌入资源、overlay、脚本与配置。对照本地、暂存及独立检出汇总的冲突处理，验证原件未移动。无冲突项目交换顺序及并行运行均正常，不执行其他语言工具，不扩大单语言摘要。

### T-419 统一递归链接和平台文件名的适用范围
- Status: Done
- Kind: fix
- Covers: AC-111-2
- Design: MOD-09, MOD-16, MOD-02, IF-096, IF-097, IF-038, ADR-060
- Flow: FLOW-47
- Scope: internal/workspace/integration_paths*.go, internal/workspace/integration_outputs*.go, internal/workspace/integration_reports*.go, internal/toolrun/integration_shard.go, internal/app/report_portability_integration_test.go
- Depends: T-418

覆盖 N1、E1、B1。复现无关普通文件链接导致递归扫描中断，区分真正命中的文件、可引入候选的目录和不可确认对象。核对 POSIX 含冒号路径本地与同平台暂存、还原均成功。测试不支持的目标名称、平台特殊语义及等价路径冲突在写入前失败，不静默改名。平台模拟和实机结果分列。

### T-420 让活动标记可核实运行所属的执行环境
- Status: Done
- Kind: fix
- Covers: AC-097-2
- Design: MOD-16, IF-097, ADR-060
- Flow: FLOW-48
- Scope: internal/toolrun/integration_guard*.go, internal/toolrun/integration_identity*.go, internal/toolrun/integration_unix.go, internal/toolrun/integration_windows*.go, internal/toolrun/integration_job*.go, internal/toolrun/integration.go
- Depends: T-419

为 AC-110-1 修复其他环境查无同名作业就解除占用的问题。活动记录绑定检出、语言、运行、环境和树身份，核对身份后再查询旧树。用可控身份测试同环境安全恢复、主机或命名空间不符、旧格式和无法查询。检查记录不含原始环境值。保留独立工作区、无冲突语言及非 Windows 互斥，交叉构建两个 Windows 目标，原生验收留给 T-431。

### T-421 验证启动中断、等待失败与重复恢复
- Status: Done
- Kind: fix
- Covers: AC-097-2
- Design: MOD-16, IF-097, ADR-060
- Flow: FLOW-48
- Scope: internal/toolrun/integration_guard*.go, internal/toolrun/integration_identity*.go, internal/toolrun/integration_unix.go, internal/toolrun/integration_windows*.go, internal/toolrun/integration_job*.go, internal/toolrun/integration_test.go
- Depends: T-420

补足 T-400 缺少的失败注入。分别触发部分标记、启动中断、关联失败、等待及查询错误、标记换代和重复交接。检查失败轮次不发布、记录与备份可核查、无关进程未终止，安全后使用新编号。用真实非 Windows 进程与定向竞态检测验证，原生场景由 T-431 复验。

### T-422 让跨进程测试能区分迟到输出与本轮结果
- Status: Done
- Kind: fix
- Covers: AC-097-2
- Design: MOD-02, MOD-16, IF-038, IF-097, ADR-060
- Flow: FLOW-48
- Scope: internal/app/windows_tree_integration_test.go, internal/app/process_handoff_integration_test.go, internal/toolrun/integration_job_windows_test.go
- Depends: T-421

修复原中断测试在两次空跑后才释放旧叶且新旧内容相同的盲区。父进程退出 0 或 7、杀 Harness、杀测试父进程分别使用明确的尝试接管、释放和退出信号。对仍存活的旧写入者与本轮写入使用不同内容，故意混入旧结果时测试必须能识别。在本机实跑可移植的进程与信号对照，编译 Windows 测试和辅助程序。只交付测试能力，保留 T-401 与 T-431 的原生阻断。

### T-423 按行为验证汇总说明并定位单处语义反转
- Status: Done
- Kind: fix
- Covers: AC-112-1
- Design: MOD-01, MOD-02, MOD-13, IF-038, IF-020, IF-091, ADR-060
- Flow: FLOW-49
- Scope: internal/app/collect_contract_integration_test.go, internal/app/collect_cli_integration_test.go, internal/cli/collect_test.go, internal/scaffold/ci_test.go, internal/scaffold/skills_integration_test.go
- Depends:

覆盖 N1、E1、B1。用真实帮助、参数、工具调用哨兵及两平台作业顺序建立对照。对接口说明、格式、流程、帮助、受管技能和语言文档各自适用的声明逐条检查。隔离样本只改一处否定词、选项位置或作业顺序，其余说明保持正确，仍须定位到具体来源与错误行为。接受等义改写，复跑单语言和产品模式。

### T-424 在升级预演与结果中提示旧语言指引差异
- Status: Done
- Kind: fix
- Covers: AC-091-2
- Design: MOD-01, MOD-02, MOD-13, IF-020, IF-091, IF-092, ADR-060
- Flow: FLOW-49
- Scope: internal/scaffold/upgrade.go, internal/scaffold/upgrade_test.go, internal/scaffold/guidance*.go, internal/app/upgrade.go, internal/app/upgrade_test.go, internal/app/upgrade_guidance*.go, internal/cli/upgrade*.go
- Depends:

复现升级仅更新技能、原语言文档未说明新步骤且无提示。比较旧指引与当前契约，预演及升级以文本和 JSON 返回路径、主题和可用技能位置。核对冲突、无须提示、定制内容、单语言和产品模式，保留只读预演、原批准与回退能力，不将项目文档改为托管。AC-112-2 的完整旧版对照由 T-425 验收。

### T-425 用真实旧项目验证两平台初始化与升级
- Status: Done
- Covers: AC-112-2
- Design: MOD-02, IF-020, IF-091, IF-092, FLOW-49, ADR-060
- Scope: internal/app/testdata/upgrade263/**, internal/app/upgrade_fixtures_test.go, internal/app/historical_upgrade_integration_test.go, internal/app/initci_integration_test.go
- Depends: T-423, T-424

覆盖 N1、E1、B1。用 Release 26.1 实际生成的最小样本，记录构建版本、生成步骤和原件摘要，离线重放。两平台验证单语言、多语言、产品模式及两类代理。预演无写入，升级保留定制字节、批准及回退能力，四份受管技能按模式更新。复跑 cfg.02，依据升级后指引完成真实汇总和全量验收，重复升级保持幂等。

### T-426 保留逐条拒绝原因并兼容旧事件
- Status: Done
- Kind: fix
- Covers: AC-028-2, AC-028-3
- Design: MOD-19, MOD-04, IF-044, IF-045, IF-011, IF-012, ADR-060
- Flow: FLOW-50
- Scope: internal/metrics/metrics.go, internal/metrics/events_test.go, internal/metrics/stats_test.go, internal/metrics/denial*.go, internal/rules/engine/engine.go, internal/rules/engine/engine_test.go
- Depends:

复现仅有集合时多规则与多路径无法准确配对。为 AC-113-1 增加可选的逐项关联信息，保留违规与诊断对应关系，检查 JSON 和既有聚合计数不变。测试重复、未知和历史字段、轮转、写入失败和敏感信息过滤。不得以新状态补写旧记录。

### T-427 记录写门禁判定时实际使用的范围与批准状态
- Status: Done
- Kind: fix
- Covers: AC-047-4, AC-028-2
- Design: MOD-11, MOD-02, MOD-01, MOD-19, IF-017, IF-025, IF-044, ADR-060
- Flow: FLOW-50
- Scope: internal/gate/gate.go, internal/gate/gate_test.go, internal/gate/denial*.go, internal/app/gate.go, internal/app/gate_test.go, internal/cli/gate.go, internal/cli/events*.go, internal/metrics/denial*.go
- Depends: T-426

复现 gate.write 只记录整组路径导致无法回查拒绝对象。由实际判定分支提供目标、原因类别、任务、范围匹配和已核实的批准摘要。测试未开工、范围外、批准链无效、缺少快照与正常放行。不能将所有请求路径套用同一原因，不改变协议和退出码。AC-113-1 的真实 hook 字节回查由 T-429 完成。

### T-428 区分 lint 失败、完成条件缺项与联动阻断
- Status: Done
- Kind: fix
- Covers: AC-014-5, AC-039-1, AC-039-2
- Design: MOD-05, MOD-04, MOD-01, MOD-19, IF-014, IF-011, IF-012, IF-044, ADR-060
- Flow: FLOW-50
- Scope: internal/rules/builtin/lint_01*.go, internal/rules/builtin/task_08*.go, internal/rules/builtin/util.go, internal/rules/builtin/denial*.go, internal/rules/engine/engine*.go, internal/cli/events*.go
- Depends: T-427

复现同一事件无法区分直接与联动拒绝。分别注入报告缺失、过期、损坏、真实违规、用例缺证、进度缺项和全量联动失败。逐项关联已知目标，拒绝根据消息文本反推，不写入原始工具输出。核对多项命中与告警，既有规则计数、放行语义和退出码不变。

### T-429 从真实检查与写入事件复核历史原因
- Status: Done
- Covers: AC-113-1
- Design: MOD-02, MOD-19, IF-025, IF-022, IF-044, IF-045, ADR-060
- Flow: FLOW-50
- Scope: internal/app/events_integration_test.go, internal/app/denial_integration_test.go, internal/metrics/evolution_test.go
- Depends: T-428

覆盖 N1、E1、B1。在临时项目经真实 hook 和 CLI 触发多路径写入、联合规则失败与正常放行。事后更改任务和批准状态，核对事件仍反映拒绝当时的已知事实。验证旧事件未知、日志轮转与写入失败处理。检查日志中无敏感哨兵，按事件汇总与历史口径一致，区分一条事件内多条规则。

### T-430 串联非原生回归并复评八条演进告警
- Status: Done
- Covers: AC-107-1, AC-107-2, AC-107-3, AC-108-1, AC-108-2, AC-109-1, AC-111-1, AC-111-2, AC-112-1, AC-112-2, AC-113-1
- Design: MOD-02, IF-038, IF-096, IF-097, IF-092, IF-044, IF-071, IF-078, FLOW-47, FLOW-48, FLOW-49, FLOW-50, ADR-060
- Scope: internal/app/release263_integration_test.go
- Depends: T-419, T-422, T-425, T-429

用独立检出串联真实旧版报告、脚本变更、输出拒绝、修复重跑、两平台分片与拒绝事件。逐项确认本批非原生的 35 例和前三批可独立执行的 99 例，另列原生缺口。运行 go test ./...、相关包 go test -race、test.02、task.08、cfg.02、doc.05、全量与本批提交范围检查。记录本地模拟及真实远端结果，未执行不得填通过。

按 ADR-060 同口径复取近 200 次提交的任务共现、八个模块的文件热点、扇出、近 30 天拦截和质量场景。逐模块记录判断与复评条件，复核 MOD-02、MOD-05 的扇出上限，MOD-09、MOD-16 的职责，MOD-01、MOD-13 的指引，MOD-11 的拒绝及 MOD-14 的适配器。核对历史与新增事件，证据不足单列，可复现误报保留样本登记修复。不得为消除告警改阈值或清日志。

### T-431 原生验证跨环境交接与新旧写入者
- Status: Done
- Covers: AC-110-1, AC-110-2
- Design: MOD-02, MOD-16, IF-038, IF-097, ADR-060
- Flow: FLOW-48
- Scope: internal/app/windows_handoff_integration_test.go, internal/app/windows_tree_integration_test.go, internal/toolrun/integration_identity_test.go, internal/toolrun/integration_job_windows_test.go
- Depends: T-401, T-422, T-441

原生 Windows 与 WSL 共享检出实测。覆盖 AC-110-1 的 N1、E1、E2、B1 及 AC-110-2 的 N1、E1、B1。分别中断 Harness 与父进程，覆盖子孙迟到写、父进程退出 0 或 7、空跑接管、重复恢复、旧标记与身份不明。核对忙或安全隔离的实际证据、新旧字节、编号、备份、其他语言和工作区。保留环境、步骤、信号与进程状态。缺原生或共享检出证据保持阻断，交叉编译与模拟不计通过。

### T-432 核对五批验收证据、性能基线与发布阻断
- Status: Done
- Covers: FR-107, FR-108, FR-109, FR-110, FR-111, FR-112, FR-113, FR-114, FR-115, FR-116, FR-117, FR-118, FR-119
- Design: MOD-02, IF-038, IF-039, IF-096, IF-097, IF-092, IF-044, IF-071, IF-078, FLOW-47, FLOW-48, FLOW-49, FLOW-50, FLOW-51, ADR-060, ADR-061
- Scope: internal/app/release263_acceptance_integration_test.go
- Depends: T-410, T-430, T-431, T-452, T-458

在同一个候选提交上完整重跑并按编号分列对照 Release 26 至 26.4 五批用例：原四批基线 29、50、26、42 共 147 例，以及 Release 26.4 新增 42 例，合计 189 例（并核对 T-453 至 T-458 评审整改回归）。按相同版本的实际报告分别记录平台、运行编号、通过、失败、跳过和未执行，缺证、版本不符或原生场景仅有模拟时阻断。在默认无外部 GOFLAGS 超时条件下复跑 integration、lint、unit、smoke、全量检查、相关包竞态检测与完整提交区间检查，重测 NFR-003 性能基线并记录完整测试套件耗时，按最终提交同口径复核七条 evo.02 告警、doc.05 与远端 CI 验证边界。独立评审通过后另行按 change 审批切换 Current-Release，本任务保持 Current-Release 为 26。

## Release 26.4（批次 30）

按 CHG-090、ADR-061 与 FLOW-47 至 FLOW-51 执行。只从已获批、全部前置已完成并提交的任务中选编号最小者开工。第一阶段（T-433 至 T-439）按不超过 400 行的任务提交分批合入六个底座能力的等价代码精简，保持接口快照、锚点、锁文件同态确定性、跨平台交叉构建与核心模块覆盖率不退化。第二阶段（T-440 至 T-452）先收敛默认验证耗时与跨进程恢复测试时序，再逐项复现并修复路线图的 3 组 P0、5 项 P1 与 6 项 P2 问题及设计对齐项。

每项单独更新进度并提交，单个提交非产物与非生成文件增删合计不超过 400 行。完成前核对 Covers 的全部用例，运行 integration、lint、unit、smoke、test 与全量门禁，提交后检查本次提交范围。保留既有四批 147 例基线与 T-401 原生 Windows 阻断，T-431 在 T-401 与 T-441 完成后执行原生共享检出实测，本批保持 Current-Release 为 26。

### T-433 精简依赖审计、版本比较与跨平台 shell 并建立底座契约回归
- Status: Done
- Covers: AC-119-1
- Design: MOD-02, MOD-18, MOD-20, MOD-23, IF-037, IF-039, IF-051, IF-061, IF-089, ADR-061
- Flow: FLOW-51
- Scope: internal/audit/audit.go, internal/version/compare.go, internal/version/version.go, internal/shell/shell.go, internal/app/foundation_simplification_integration_test.go
- Depends:

合入依赖审计、语义化版本比较与跨平台命令执行三个叶子模块的等价代码精简。建立 AC-119-1 的 N1、E1、B1 集成回归，校验接口快照无未登记漂移、锚点完整、Windows 交叉构建、锁文件确定性与 400 行提交粒度及 Task 尾注约束，供后续精简切片持续复验。

### T-434 精简 Git 历史窗口、归档任务读取与 VCS 命令封装
- Status: Done
- Covers: AC-119-1
- Design: MOD-07, IF-007, IF-060, IF-070, ADR-061
- Flow: FLOW-51
- Scope: internal/vcs/**
- Depends: T-433

按不超过 400 行的提交分批合入 VCS 模块对提交范围、滑动窗口提交历史与归档任务文件读取的等价精简。保持 IF-007、IF-060、IF-070 签名与锚点不变，核对演进窗口读取、归档状态加载及模块单元测试覆盖率不低于声明阈值。

### T-435 精简 Markdown 产物解析器与规格契约导出模型
- Status: Done
- Covers: AC-119-1
- Design: MOD-03, IF-001, IF-002, IF-050, ADR-061
- Flow: FLOW-51
- Scope: internal/model/**
- Depends: T-434

按不超过 400 行的提交分批合入产物文档解析器与规格契约导出模型的等价精简。保持 PRD、架构、领域事件、ADR、任务、技术债与进度实体的行号定位、表格解析和离线契约序列化确定性，验证核心模块 90% 覆盖率阈值。

### T-436 精简锁文件序列化、基线清单与批准事务日志
- Status: Done
- Covers: AC-119-1
- Design: MOD-06, IF-005, IF-006, IF-074, IF-081, IF-088, IF-098, IF-099, ADR-061
- Flow: FLOW-51
- Scope: internal/lock/**
- Depends: T-435

按不超过 400 行的提交分批合入锁文件读写、压缩正文存储、违规基线、升级清单、跨平台文件锁与批准事务日志的等价精简。验证 v1、v2、v3 锁文件同态字节确定性、并发互斥、半写入事务恢复与只读视图一致性不变，核心模块覆盖率不低于 90%。

### T-437 精简设计 token 解析、对比度与界面规范扫描
- Status: Done
- Covers: AC-119-1
- Design: MOD-21, IF-053, IF-054, IF-055, ADR-061
- Flow: FLOW-51
- Scope: internal/design/**
- Depends: T-436

按不超过 400 行的提交分批收敛 DTCG token 解析、颜色与尺寸值规范化、WCAG 2.2 对比度计算以及 Web 与原生界面规范外样式扫描器。保持 IF-053、IF-054、IF-055 契约与错误语义一致，核对核心模块覆盖率与现有 UI 规则样本全部通过。

### T-438 精简多端设计 token 格式化输出器
- Status: Done
- Covers: AC-119-1
- Design: MOD-22, IF-056, ADR-061
- Flow: FLOW-51
- Scope: internal/tokenfmt/**
- Depends: T-437

按不超过 400 行的提交分批提取原生平台颜色与尺寸公共转换辅助，精简 CSS、Tailwind、Swift、Compose 与 XAML 五类 token 输出器实现。保持 EXT-05 扩展注册边界、IF-056 签名及明暗主题生成字节不变。

### T-439 精简项目自定义声明式与外部命令规则并汇总底座验收
- Status: Done
- Covers: AC-119-1
- Design: MOD-02, MOD-17, IF-036, IF-039, ADR-061
- Flow: FLOW-51
- Scope: internal/rules/custom/**, internal/app/foundation_simplification_integration_test.go
- Depends: T-438

按不超过 400 行的提交分批精简自定义声明式规则与外部命令规则构造、样本自检及批准前检查绑定，并在集成回归中汇总校验全部六个精简底座能力的接口快照、跨平台编译、锁确定性、覆盖率与提交区间门禁。

### T-440 收敛集成测试重复构建与夹具初始化开销以守住默认十分钟预算
- Status: Done
- Covers: AC-116-2
- Design: MOD-01, MOD-02, IF-038, ADR-061
- Flow: FLOW-48
- Scope: internal/app/prd_integration_test.go, internal/app/upgrade_fixtures_test.go, internal/app/evidence_integration_test.go, internal/app/historical_evidence_integration_test.go, internal/app/initci_integration_test.go, internal/app/release25_integration_test.go, internal/app/version_integration_test.go, internal/app/test_budget_integration_test.go, internal/app/script_stdin_integration_test.go, internal/app/script_evidence_integration_test.go, internal/app/shard_transport_integration_test.go, internal/app/recursive_transport_integration_test.go, internal/app/release263_integration_test.go, internal/app/approval_recovery_integration_test.go, internal/app/dependency_integration_test.go, internal/app/release261_integration_test.go, internal/app/security_integration_test.go, internal/app/archive_dependency_integration_test.go, internal/app/historical_upgrade_integration_test.go, internal/app/release26_integration_test.go, internal/app/unit_integration_test.go, internal/app/dependency_git_integration_test.go, internal/app/input_evidence_integration_test.go, internal/app/release22_integration_test.go, internal/app/stage_gate_integration_test.go, internal/app/rust_integration_test.go, internal/app/gate_integration_test.go, internal/app/mechanical_integration_test.go, internal/app/foundation_simplification_integration_test.go, internal/cli/release20_integration_test.go
- Depends: T-439

覆盖 AC-116-2 的 N1、E1、B1。定位并收敛测试套件中重复的子进程二进制编译与基础标准工程夹具重复物化开销，在同快照内安全复用构建与只读模板副本，并为独立临时目录集成测试补齐并发隔离（t.Parallel() 与命令级环境变量）以释放多核吞吐。验证编译失败时立即报错不静默回退陈旧二进制，在不设置外部 GOFLAGS 延长超时的干净默认条件下完成测试与 check integration 并记录耗时。

### T-441 强化跨进程与 Windows 恢复测试的独立完成信号和分项故障注入
- Status: Done
- Covers: AC-116-1
- Design: MOD-02, MOD-16, IF-038, IF-097, ADR-061
- Flow: FLOW-48
- Scope: internal/app/windows_tree_integration_test.go, internal/app/process_handoff_integration_test.go, internal/toolrun/integration_guard*.go, internal/toolrun/integration_windows*.go, internal/toolrun/integration_job*.go, internal/toolrun/integration_test.go
- Depends: T-440

覆盖 AC-116-1 的 N1、E1、B1。修正释放旧叶进程后未经独立完成确认即恢复空跑的时序缺陷，要求独立信号证明旧写入已完成或旧进程树已退出后再校验恢复结果。将作业关联失败、等待失败与状态查询失败拆分为独立故障注入分支，区分新旧轮次报告内容，验证故意混入旧写入者结果时断言失败，并交叉编译 Windows 目标。

### T-442 兼容 Bash 无参长选项与 Python 附着警告参数并绑定真实脚本
- Status: Done
- Covers: AC-114-3
- Design: MOD-09, MOD-02, IF-096, IF-038, ADR-061
- Flow: FLOW-47
- Scope: internal/workspace/integration_runner.go, internal/workspace/integration_script*.go, internal/workspace/integration_resources*.go, internal/app/interpreter_options_integration_test.go
- Depends: T-441

覆盖 AC-114-3 的 N1、E1、B1。先复现 bash --noprofile --norc 与 python3 -Wignore::DeprecationWarning 被误拒，补齐解释器无参长选项与附着警告选项解析（含 env 与内层 sh -c 转发），绑定真实项目脚本并在脚本变更时令旧证据失效。核对工作目录存在同名普通文件时不误绑选项文本，未知带参选项或动态代码执行参数仍在运行前阻断。

### T-443 核对未加引号环境展开、只读变量失败与描述符重定向的脚本选择
- Status: Done
- Covers: AC-114-2
- Design: MOD-09, MOD-02, IF-096, IF-038, ADR-061
- Flow: FLOW-47
- Scope: internal/workspace/integration_runner.go, internal/workspace/integration_script*.go, internal/workspace/integration_inputs.go, internal/workspace/integration_resources*.go, internal/app/script_rebind_edge_integration_test.go
- Depends: T-442

覆盖 AC-114-2 的 N1、E1、B1。分别复现未加引号的环境展开分词或通配歧义、readonly 变量重赋值失败改变实际脚本选择、以及输入文件描述符重定向改选脚本三条盲区。无法唯一证明最终脚本选择时在执行前、发布前与只读验收统一阻断且不回显环境值；可唯一证明时绑定真实脚本，修改脚本为退出 7 即令旧报告失效，无关只读变量与普通输出描述符不误拒。

### T-444 升级受影响脚本命令至 scripts-v2 摘要域并完成跨版本历史回归
- Status: Done
- Covers: AC-114-1
- Design: MOD-09, MOD-16, MOD-02, IF-096, IF-097, IF-038, ADR-061
- Flow: FLOW-47
- Scope: internal/workspace/integration_inputs.go, internal/workspace/integration_script*.go, internal/toolrun/integration_shard.go, internal/app/testdata/evidence264/**, internal/app/historical_scripts_v2_integration_test.go
- Depends: T-443

覆盖 AC-114-1 的 N1、E1、B1。将受脚本选择、选项与重绑规则影响的命令统一升级至 scripts-v2 摘要域，与旧版 scripts-v1 严格隔离。固化真实旧版重绑历史记录与分片样本离线复验，确保脚本字节未变时首次本地 test.02、task.08、全量检查与独立检出 check collect 均拒绝并提示重跑，清空或手工改写摘要不可绕过，同时保留普通测试命令既有有效证据兼容。

### T-445 拦截强制覆盖重定向绕行与缺失目录前缀折叠路径
- Status: Done
- Covers: AC-115-1
- Design: MOD-09, MOD-16, MOD-02, IF-096, IF-097, IF-038, ADR-061
- Flow: FLOW-47
- Scope: internal/workspace/integration_paths.go, internal/workspace/integration_outputs.go, internal/workspace/integration_script*.go, internal/workspace/integration_test.go, internal/toolrun/integration.go, internal/toolrun/integration_shard.go, internal/app/clobber_and_prefix_path_integration_test.go
- Depends: T-444

覆盖 AC-115-1 的 N1、E1、B1。复现强制覆盖重定向符号经符号链接加父目录引用绕过输出预检，以及尚不存在的中间目录前缀被后续 .. 折叠放行的偏差。在直接调用与 env sh -c 内层统一识别强制覆盖重定向并按真实目录访问顺序逐段校验，越界、链接绕行与缺失前缀折叠均在启动工具前拒绝，验证启动哨兵不存在且仓内外原件与备份字节不变。

### T-446 保护跨语言大小写输入别名与新建未来输出不侵占测试资源
- Status: Done
- Covers: AC-115-2
- Design: MOD-09, MOD-16, MOD-02, IF-096, IF-097, IF-038, ADR-061
- Flow: FLOW-47
- Scope: internal/workspace/integration_outputs.go, internal/workspace/integration_resources*.go, internal/workspace/integration_paths.go, internal/workspace/integration_inputs.go, internal/toolrun/integration.go, internal/toolrun/integration_shard.go, internal/app/case_alias_and_future_output_integration_test.go
- Depends: T-445

覆盖 AC-115-2 的 N1、E1、B1。复现他语言输出通过大小写别名覆盖 Go testdata 夹具，以及尚不存在的新建输出落入 Go testdata 或 go:embed 资源范围的问题。按文件系统实际大小写等价语义与资源目录范围在本地执行、分片暂存与独立检出汇总前统一预检，冲突时在启动工具和移动旧报告前整组拒绝，同时保留大小写敏感卷上独立路径的合法单跑、换序与并行执行。

### T-447 在分片汇总落盘前整组校验目标与祖先目录等价冲突以保证零写入
- Status: Done
- Covers: AC-115-3
- Design: MOD-16, MOD-09, MOD-02, IF-096, IF-097, IF-038, ADR-061
- Flow: FLOW-47
- Scope: internal/toolrun/integration_shard.go, internal/workspace/integration_paths.go, internal/workspace/integration_outputs.go, internal/app/collect_parent_conflict_integration_test.go
- Depends: T-446

覆盖 AC-115-3 的 N1、E1、B1。复现一分片目标文件与另一分片目标父目录等价（含大小写或平台路径等价）导致汇总中途失败却已写入前序分片的非原子问题。在 check collect 创建或写入任何目录、报告与内部记录前，完成全部目标路径、祖先目录和运行记录的等价冲突核查，验证正反两种下载顺序的末片冲突均保持目标检出零写入且分片副本字节不变。

### T-448 隔离 BSD sed 非路径参数并防止敏感替换文本进入拒绝日志
- Status: Done
- Covers: AC-117-1
- Design: MOD-11, MOD-02, MOD-01, MOD-19, IF-017, IF-025, IF-044, ADR-061
- Flow: FLOW-50
- Scope: internal/gate/command*.go, internal/gate/gate*.go, internal/cli/gate.go, internal/cli/events*.go, internal/metrics/denial*.go, internal/app/sed_denial_privacy_integration_test.go
- Depends: T-447

覆盖 AC-117-1 的 N1、E1、B1。复现 BSD sed 原地编辑命令的空备份后缀与替换表达式被误识别为写入目标并写入拒绝明细的隐私缺陷。精确区分 sed 备份后缀、-e/-f 脚本参数与真实目标文件参数，仅在静态确认为项目路径或实体编号时记录 target，无法确认时保留目标未知。核对当前事件日志与轮转日志均不含敏感哨兵，且门禁拦截结论与退出码不变。

### T-449 保留多份损坏分语言 lint 报告的逐份归属并区分联动阻断
- Status: Done
- Covers: AC-117-2
- Design: MOD-05, MOD-09, MOD-04, MOD-01, MOD-02, MOD-19, IF-014, IF-063, IF-011, IF-012, IF-022, IF-044, ADR-061
- Flow: FLOW-50
- Scope: internal/workspace/lang*.go, internal/workspace/workspace.go, internal/rules/builtin/lint_01*.go, internal/rules/builtin/task_08*.go, internal/rules/builtin/util.go, internal/rules/engine/engine*.go, internal/cli/events*.go, internal/app/lint_multi_attribution_integration_test.go
- Depends: T-448

覆盖 AC-117-2 的 N1、E1、B1。复现两门及以上语言的分语言 lint 报告同时损坏或缺失时违规路径被合并为单一默认 lint.json 的归因错误。让分语言损坏、缺失与过期违规各自指向对应分语言报告实际路径并携带语言标识，同时不提前中断其余启用语言的缺口检查；联动触发 task.08 时分别保留各 lint.01 直接失败明细与任务联动明细，外层仍按单次事件计数。

### T-450 统一事件日志写入、流式读取与轮转的万级路径单行容量
- Status: Done
- Covers: AC-117-3
- Design: MOD-19, MOD-09, MOD-01, MOD-02, IF-044, IF-045, IF-009, IF-025, ADR-061
- Flow: FLOW-50
- Scope: internal/metrics/metrics.go, internal/metrics/denial.go, internal/metrics/events_test.go, internal/metrics/stats*.go, internal/metrics/evolution*.go, internal/cli/events*.go, internal/app/large_event_capacity_integration_test.go
- Depends: T-449

覆盖 AC-117-3 的 N1、E1、B1。复现包含 10,000 条路径的单次拒绝事件超过默认流式扫描行缓冲导致读取与轮转后统计失败的问题。在事件写入、流式读取与超过 10 MB 自动轮转全链路统一单行容量上限，验证含 10,000 条路径的大事件与历史无明细旧事件混合及轮转后均可完整解析且单次拒绝恒计为 1 次拦截，极端超限或不可写时不改变门禁放行与阻断结论。

### T-451 检出分片变量用途交换、步骤倒置与正文矛盾并兼容等义改写
- Status: Done
- Covers: AC-118-1
- Design: MOD-02, MOD-13, MOD-01, IF-092, IF-091, IF-020, IF-038, ADR-061
- Flow: FLOW-49
- Scope: internal/app/upgrade_guidance*.go, internal/app/collect_contract_integration_test.go, internal/app/upgrade_semantic_integration_test.go, internal/scaffold/upgrade*.go, internal/cli/upgrade*.go
- Depends: T-450

覆盖 AC-118-1 的 N1、E1、B1。复现升级指引与汇总契约检查对 HARNESS_SHARD_ID 和 HARNESS_SHARD_ROOT 用途互换、分片上传与汇总验收步骤倒置、正文与命令示例自相矛盾漏报，以及对等义改写误报的问题。按变量角色绑定、作业先后偏序和同文档正文示例一致性深化语义核对，在只读预演、正式升级与一致性回归中准确定位来源路径与差异主题，保留用户定制字节、旧批准、幂等升级与回退能力。

### T-452 串联 Release 26.4 非原生回归、私有诊断边界校验与演进告警复评
- Status: Done
- Covers: AC-118-2, AC-114-1, AC-114-2, AC-114-3, AC-115-1, AC-115-2, AC-115-3, AC-116-1, AC-116-2, AC-117-1, AC-117-2, AC-117-3, AC-118-1, AC-119-1
- Design: MOD-02, IF-038, IF-039, IF-044, IF-071, IF-078, IF-092, IF-096, IF-097, FLOW-47, FLOW-48, FLOW-49, FLOW-50, FLOW-51, ADR-061
- Scope: internal/app/release264_integration_test.go
- Depends: T-439, T-441, T-447, T-450, T-451

覆盖 AC-118-2 的 N1、E1、B1 并串联本批非原生端到端回归。校验 MOD-11 私有 denialDetail 未暴露出模块公开导出面（违规暴露时 if.05 与接口快照必须阻断）、MOD-02 的 doc.05 过期告警已随实质设计同步消除，并在独立检出串联 scripts-v2 跨版本阻断、输出与汇总零写入预检、拒绝隐私与万级路径统计、升级深层语义和底座契约快照校验。按 ADR-061 同口径复取最近 200 次提交的演进热点、扇出、近 30 天拦截与质量场景，逐项记录八条 evo.02 告警复评结论与复查条件，核对既有 147 例基线与新增 36 例非原生结果，保留原生 Windows 阻断且保持 Current-Release 为 26。

### T-453 封闭非零描述符复制绕行与 Bash 登录选项并清理冗余代码
- Status: Done
- Kind: fix
- Covers: AC-114-2, AC-114-3, AC-115-3
- Design: MOD-09, MOD-02, IF-096, IF-038, ADR-061
- Flow: FLOW-47
- Scope: internal/workspace/integration_runner.go, internal/workspace/integration_resources.go, internal/workspace/integration_paths.go, internal/workspace/integration_script_test.go, internal/app/script_rebind_edge_integration_test.go, internal/app/interpreter_options_integration_test.go
- Depends: T-452

修复独立评审复现的三项脚本与路径边界问题：在 applyRedirs 中对任意非输入重定向目标描述符统一清除旧绑定并置模糊，封堵 3>&4 复制绕过输入描述符绑定的漏洞；从 bashNoArgLong 白名单移除会加载仓外初始化脚本的 --login 选项；补齐 let 语句对只读变量的修改校验，并移除无调用方的旧 checkReportNames 函数，补充对应单测与集成回归。

### T-454 收紧 BSD sed 裸后缀与非替换命令的隐私目标判定
- Status: Done
- Kind: fix
- Covers: AC-117-1
- Design: MOD-11, MOD-02, IF-017, IF-025, ADR-061
- Flow: FLOW-50
- Scope: internal/gate/command.go, internal/gate/command_test.go, internal/app/sed_denial_privacy_integration_test.go
- Depends: T-453

修复独立评审发现的 BSD sed -i 裸后缀叠加非 s/y 编辑命令（如 sed -i bak '1cSECRET' other/b.go）导致脚本正文写入 Target 与事件日志的隐私缺口。当 -i 后接非点号裸词且后方仍有至少两个非选项操作数时将目标判定置为不确定，保持原拒绝结论与退出码并令 Target 维持未知，补齐单测与集成回归。

### T-455 消除并行测试缓存与锁竞争并补强升级指引语义边界
- Status: Done
- Kind: fix
- Covers: AC-116-2, AC-118-1, AC-098-1, AC-101-2, AC-092-1
- Design: MOD-02, IF-038, IF-092, ADR-061
- Scope: internal/app/version_integration_test.go, internal/app/upgrade_fixtures_test.go, internal/app/evidence_integration_test.go, internal/app/approval_recovery_integration_test.go, internal/app/dependency_integration_test.go, internal/app/upgrade_guidance.go, internal/app/collect_contract_integration_test.go, internal/app/upgrade_semantic_integration_test.go
- Depends: T-454

修复独立评审与全量实跑暴露的测试并发与语义边界问题：buildInErr 改用独立临时产物路径避免并发冷构建竞争同一 .tmp 文件，materializeUpgradeFixture 与 reportProject 加锁区改用 defer 释放避免失败死锁；移除 approval_recovery_integration_test.go 的并行标记消除全局钩子竞争与 flock 继承偶现，并将 checkReady 的 wait-approve 超时由 100ms 放宽至 2s；修正 upgrade_guidance.go 对同子句前置定语双变量的误报与代码块内步骤倒置漏报，加固契约变异测试并补充回归。

### T-456 封闭前导零与移动关闭描述符、合并重定向及 Bash 短选项和只读内建绕过
- Status: Done
- Kind: fix
- Covers: AC-114-2, AC-114-3
- Design: MOD-09, MOD-02, IF-096, IF-038, ADR-061
- Flow: FLOW-47
- Scope: internal/workspace/integration_runner.go, internal/workspace/integration_resources.go, internal/workspace/integration_script_test.go, internal/app/script_rebind_edge_integration_test.go, internal/app/interpreter_options_integration_test.go
- Depends: T-455

修复二次独立评审在 T-453 及相邻路径定位的脚本选择绕过问题：在 redirTargetFD 与 applyRedirs 中规范化前导零数字描述符（如 03>&4、00<），对移动并关闭源描述符（如 4<&0-、4>&3-）同步失效被关闭源 FD，对合并重定向（&>、&>>）同步失效 fd 2，对命名变量描述符关闭（如 {fd}>&-）保守失效已知 FD；收紧 sh/bash 短选项白名单阻断 -l、-i、-n、-D 等读取仓外配置或跳过执行的选项，并补齐 builtin 封装与 mapfile 的只读变量修改阻断。先以反例复现放行，再补齐单测与集成回归并保持合法选项与普通重定向兼容。

### T-457 封堵 sed 选项终止符门禁绕过并消除 BSD 含分隔符脚本隐私泄漏
- Status: Done
- Kind: fix
- Covers: AC-117-1, AC-012-2
- Design: MOD-11, MOD-02, IF-017, IF-025, ADR-061
- Flow: FLOW-50
- Scope: internal/gate/command.go, internal/gate/command_test.go, internal/app/sed_denial_privacy_integration_test.go
- Depends: T-456

修复二次独立评审在 T-454 及相邻门禁路径定位的两项高危缺陷：第一，修正 isBSDInPlaceExt 在后续参数为 -- 或其他以短横开头选项时未先排除 sed 脚本即误跳当前词的漏洞，彻底封堵 sed -i 's/a/b/' -- harness.lock 与 sed -i '1d' -- other/b.go 绕过 gate.protect / gate.write 放行；第二，修正 hasAmbiguousBSDExt 单操作数分支对包含反斜杠、斜杠或点号的非替换脚本放行的缺陷，确保真实 BSD sed -i bak '1c\SECRET'、1,/SECRET/d、1c api.SECRET 与单点后缀均保持原拦截结论且 Target 维持未知、当前与轮转事件日志零哨兵泄漏。先复现绕过与泄漏，再补齐单测与集成回归并保留合法 GNU 单文件 sed 路径归属。

### T-458 修正升级指引命令阶段误判、多块与行内倒置漏报、双变量分词及测试边界
- Status: Done
- Kind: fix
- Covers: AC-118-1, AC-116-2, AC-112-1, AC-094-2
- Design: MOD-02, IF-038, IF-092, ADR-061
- Flow: FLOW-49
- Scope: internal/app/upgrade_guidance.go, internal/app/collect_contract_integration_test.go, internal/app/upgrade_semantic_integration_test.go, internal/app/version_integration_test.go, internal/app/upgrade_fixtures_test.go, internal/app/evidence_integration_test.go, internal/app/approval_recovery_integration_test.go
- Depends: T-457

修复二次独立评审在 T-455 定位的语义与测试边界问题：在 upgrade_guidance.go 中区分最终全量 harness check 与规则子集检查（如 harness check cfg.02、harness check test）并过滤代码块内的 shell 注释行，避免将合规自定义代码块或汇总章节误判为步骤倒置；同时补齐跨多个围栏代码块及行内代码示例的倒置顺序检出并同步 collect_contract_integration_test.go 的 contractIssue 契约口径；修正 splitDualVarSegments 避免在“合并”“并行”等词内“并”字或修饰语顿号处拆散“暂存…根目录”；顺手收口 buildInErr 缓存重建回写检查、夹具失败目录清理及 upgradePostCheckHook 的 defer 复位，补齐正反例回归。

## Release 26.5（批次 31）

按 CHG-091、ADR-062 与 FLOW-52 执行。先补齐跨文件系统挂载点 Git 识别修复与同语言跨平台集成测试证据分片及汇总能力，使共享检出与远端双平台 CI 均可严格通过 `task.08` 与 `test.02`，随后顺次完成 `T-431`、`T-410` 与 `T-432`。每项任务非文档/非生成改动不超过 400 行，保持 `Current-Release: 26` 与既有模块扇出上限不变。

### T-459 修复 MOD-07 vcs.Open 跨文件系统挂载点误判非 Git 目录
- Status: Done
- Kind: fix
- Covers: AC-013-1
- Design: MOD-07, IF-007
- Scope: internal/vcs/vcs.go, internal/vcs/vcs_test.go
- Depends:

复现 Linux/WSL2 下 `/tmp` 位于独立挂载点时 `git rev-parse --show-toplevel` 输出 `fatal: not a git repository (or any parent up to mount point ` 导致 `vcs.Open` 误报 `无法确认 Git 仓库` 而非 `ErrNotRepo` 的缺陷；兼容两类标准非仓库提示并在向上核查 `.git` 后返回 `ErrNotRepo`，在 `internal/vcs/vcs_test.go` 补充跨挂载点提示解析与真实非 Git 目录回归测试。

### T-460 扩展 MOD-09 配置与快照支持同语言多平台集成记录加载与校验
- Status: Done
- Covers: AC-120-1
- Design: MOD-09, IF-062, IF-096, ADR-062
- Flow: FLOW-52
- Scope: internal/workspace/lang.go, internal/workspace/workspace.go, internal/workspace/integration.go, internal/workspace/integration_inputs.go, internal/workspace/integration_outputs.go, internal/workspace/integration_test.go, internal/workspace/integration_platform_test.go
- Depends:

在 `internal/workspace/lang.go` 与 `internal/workspace/workspace.go` 为语言工具配置新增可选 `PlatformTests map[string]string`（JSON 标签 `platformTests,omitempty`）；在 `internal/workspace/integration.go` 与关联文件实现可移植平台标识校验、`IntegrationPathFor(language, platform)`（主记录仍为 `.harness/reports/integration-<语言>.json`，平台补充记录为 `.harness/reports/integration-<语言>--<平台>.json`）、`IntegrationRun.Platform` 字段与 `IntegrationRunFor(language, platform)`（共用同一 `IntegrationInputs(language)`，绑定该平台命令摘要与脚本/输出路径校验）；扩展 `loadReports()` 同时校验并加载全部主记录与平台补充记录，拒绝非法平台名、跨记录重复 `RunID`、报告路径重叠及输入或命令过期，将全部有效报告用例并入 `Snapshot.Tests`，并在 integration_platform_test.go 补充单元测试。

### T-461 实现 MOD-16 同语言跨平台集成执行、平台分片暂存与原子汇总
- Status: Done
- Covers: AC-120-1, AC-120-2
- Design: MOD-16, IF-097, IF-096, IF-062, IF-061, IF-008, ADR-062
- Flow: FLOW-52
- Scope: internal/toolrun/integration.go, internal/toolrun/integration_guard.go, internal/toolrun/integration_retire.go, internal/toolrun/integration_shard.go, internal/toolrun/integration_platform_test.go
- Depends: T-460

在 `internal/toolrun/` 实现 `IntegrationPlatform(s *workspace.Snapshot, only, platform string) error`：当 `platform != ""` 时校验 `only != ""`、平台标识合法、`platform == runtime.GOOS`（禁止在非目标操作系统伪造平台证据）且已配置对应 `platformTests` 命令；使用独立平台锁与活动标记（`<语言>--<平台>`），隔离旧输出时仅移动本平台先前报告或命令输出路径、绝不误删主平台或其他平台的有效报告，且拒绝产出与其他平台记录重叠的报告路径。扩展 `stageCI` 与 `Collect` 支持平台补充分片目录 `.harness/session/shards/harness-reports-<语言>--<平台>/` 及带 `Platform` 字段的 `integration.manifest`（无需重复上传 `lint`/`unit`），整组核验流水线标识、跨片唯一 `RunID`、当前输入摘要与目标/祖先路径无冲突后原子排他落盘；在 integration_platform_test.go 补充单元测试。

### T-462 接入 MOD-01/MOD-02 --platform 命令行入口与 FR-120 端到端集成验收
- Status: Done
- Covers: FR-120
- Design: MOD-01, MOD-02, MOD-09, MOD-16, IF-038, IF-096, IF-097, FLOW-52, ADR-062
- Flow: FLOW-52
- Scope: internal/app/run.go, internal/app/run_test.go, internal/cli/cli.go, internal/cli/cli_test.go, internal/app/platform_integration_test.go
- Depends: T-459, T-461

在 `internal/app/run.go` 新增 `RunPlatform(root, kind, lang, platform string)` 并在 `internal/cli/cli.go` 为 `harness check integration` 接入 `--platform <平台>` 参数解析与帮助说明（对 `collect` 及非 `integration` 种类或缺少 `--lang` 时明确报错拒绝）；在 platform_integration_test.go 完整覆盖 `FR-120` 全部 6 例（`AC-120-1/N1,E1,B1` 与 `AC-120-2/N1,E1,B1`），验证多平台有效报告按用例合并通过 `test.02` 与 `task.08`、非目标 OS 伪造执行/路径重叠/任一平台失败/单侧过期/全平台跳过均阻断、主分片与平台补充分片正反序 `collect` 与全量 `harness check` 0 违规、非法分片冲突零写入及单平台/多语言/产品模式兼容。

### T-463 修复 FR-120 跨平台归属校验、平台输入保护、前置拦截与单语言分片兼容
- Status: Done
- Kind: fix
- Covers: AC-120-1, AC-120-2
- Design: MOD-09, MOD-16, IF-096, IF-097, ADR-062
- Flow: FLOW-52
- Scope: internal/workspace/integration.go, internal/workspace/integration_outputs.go, internal/workspace/integration_platform_test.go, internal/toolrun/integration.go, internal/toolrun/integration_shard.go, internal/toolrun/integration_platform_test.go
- Depends: T-462

复现独立评审定位的 `FR-120` 生产边界缺陷并修复：（1）`internal/workspace/integration.go` 的 `loadReports()` 改用 `ReportTargets` 按 `<语言>` / `<语言>--<平台>` 核验报告归属并补齐平台重跑提示（非合法平台名不拼接无效 `--platform`）；（2）`internal/workspace/integration_outputs.go` 的 `reportOwnersTargetsFold()` 对每个 `platformTests` 补充命令同步调用 `inputResourcesFor`，将平台包装脚本与 Go `-overlay` 替换输入纳入输出重合保护；（3）`internal/toolrun/integration.go` 的 `IntegrationPlatform()` 在加锁与写出未完成记录前校验已配置 `platformTests[platform]`（零写盘），并将平台非零退出提示改为 `tools.<语言>.platformTests.<平台>`；（4）`internal/toolrun/integration_shard.go` 的 `verifyShard()` 补校 `r.Platform == ""`，并在单语言分片下兼容带 `--lang <语言>` 或省略 `--lang` 的 `lint`/`unit` 报告暂存与校验；（5）在 `integration_platform_test.go` 补齐先复现再转绿的单元测试并运行双端 `-race`。

### T-464 收口原生 Windows/WSL2 与多批验收测试假绿、恒真断言及跨平台分片覆盖缺口
- Status: Done
- Kind: fix
- Covers: AC-110-1, AC-110-2, AC-120-1, AC-120-2
- Design: MOD-02, IF-038, IF-097, FLOW-48, FLOW-52, ADR-060, ADR-062
- Flow: FLOW-52
- Scope: internal/app/windows_handoff_integration_test.go, internal/app/platform_integration_test.go, internal/app/release262_integration_test.go, internal/app/release263_acceptance_integration_test.go
- Depends: T-432, T-463

修复独立评审定位的验收测试假绿与恒真断言：（1）`windows_handoff_integration_test.go` 修正 `E2` 正则以完整运行 `TestJobAssociation_IF_097`/`TestJobExit_IF_097`/`TestJobLifetime_IF_097`/`TestDomain_IF_097`/`TestInterruptedStart_IF_097`/`TestUnknownOrigin_IF_097`/`TestMarkerReplacement_IF_097` 并补齐重试阻断与独立检出指引断言；`E1` 保持空跑命令调用 `attemptHandoff` 并核验 `winRecord`，强杀后补齐 Job 异步清空重试循环；（2）`release262_integration_test.go` 与 `release263_acceptance_integration_test.go` 改用 Go AST 扫描 `func Test...` 声明并排除验收测试文件自身，消除 `TestCheck_AC_003_2_B1` / `TestCheck_AC_007_1_B2` 自匹配恒真断言；`release262` 核验 `doc.05` 并改用真实 Windows `runId` 标记；`release263` 为 `FR-120` 跨 OS 伪造配置真实 `platformTests.<otherOS>` 并断言 `"不一致"`、为 `T-456` `sh -l` 增加执行哨兵与报错原因断言；（3）`platform_integration_test.go` 同步刷新 `dup-run-id` 的 `integration.manifest` 以命中 `Collect` 的 `"重复运行"` 路径，补齐平台与主分片报告路径重叠零写入拒绝、只读跨平台报告互换拒绝、单侧过期精确归属及多语言分片兼容校验。

### T-465 扩展 MOD-13 生成跨平台分片 CI 矩阵并刷新自举工作流
- Status: Done
- Kind: fix
- Covers: AC-120-2
- Design: MOD-13, MOD-02, IF-020, IF-021, FLOW-52, ADR-062
- Flow: FLOW-52
- Scope: internal/scaffold/ci.go, internal/scaffold/ci_test.go, internal/app/platform_integration_test.go
- Depends: T-464

扩展 `internal/scaffold/ci.go`：当 `harness.json` 中任一语言声明非空 `platformTests` 时，无论单语言或多语言均切换为跨 OS 分片汇总 CI 模板（GitHub Actions 与 GitLab CI），为主语言生成标准语言作业，按平台字典序为每个平台补充命令生成独立平台补充作业（GitHub 映射 `windows`/`darwin`/`linux` 至 `windows-latest`/`macos-latest`/`ubuntu-latest`，仅运行 `harness check integration --lang <语言> --platform <平台>` 并上传 `harness-reports-<语言>--<平台>`，不重复跑 `lint` 与 `unit`），并将全部作业纳入汇总 `harness` 作业的 `needs`；仅对 `SelfHosted` 的 GitHub Actions `windows` 平台作业准备 WSL2 Ubuntu-24.04 与交叉编译的 Linux `harness` 二进制以真实覆盖 `AC-110-1/E1`，未配置 `platformTests` 的项目保持既有模板字节不变。在 `internal/scaffold/ci_test.go` 与 `internal/app/platform_integration_test.go` 补充单语言/多语言/自举/非自举及 `Expected` 一致性回归测试，并按新模板刷新仓库 `.github/workflows/harness.yml` 满足 `cfg.02`。

### T-466 修复自举 Windows CI 的 MSYS2 路径转换并适配 Current-Release 31 回归断言
- Status: Done
- Kind: fix
- Covers: AC-003-5, AC-118-2, AC-120-2
- Design: MOD-13, MOD-02, IF-020, IF-021, FLOW-52, ADR-062
- Flow: FLOW-52
- Scope: internal/scaffold/ci.go, internal/scaffold/ci_test.go, internal/app/platform_integration_test.go, internal/app/release262_integration_test.go, internal/app/release263_acceptance_integration_test.go, internal/app/release264_integration_test.go
- Depends: T-465

修复远端 GitHub Actions（run 52712775040）与 `CHG-093` 切换 `Current-Release: 26 → 31` 后暴露的三项问题：（1）`internal/scaffold/ci.go` 自举 `windows` 平台作业安装 WSL2 Linux `harness` 时禁用 MSYS2 路径自动转换（`MSYS_NO_PATHCONV=1`）并通过标准输入管道写入 /usr/local/bin/harness，避免 Git Bash 改写 POSIX 绝对路径，同步更新 `internal/scaffold/ci_test.go` 与 `.github/workflows/harness.yml`；（2）移除 `internal/app/platform_integration_test.go` 中冗余改写包全局变量 `scaffold.VerifiedCIBuilds` 的 3 行代码以消除并发污染；（3）将 `release262_integration_test.go`、`release263_acceptance_integration_test.go` 与 `release264_integration_test.go` 中 3 处硬编码 `Current-Release != "26"` 断言放宽为整型 `>= 26`（同时保持 `maxFanOut=11`、`staleCommits=10` 等阈值不变）。

### T-467 在 GoReleaser 构建参数注入 VerifiedCIBuilds 以启用发布版 CI 固定能力
- Status: Done
- Kind: fix
- Covers: AC-N002-1, AC-102-2
- Design: MOD-01, MOD-13, IF-020, ADR-008
- Flow: FLOW-44
- Scope: .goreleaser.yaml
- Depends: T-466

在 `.goreleaser.yaml` 的 `builds[0].ldflags` 中补充 `-X github.com/donkeydluffy/harness/internal/scaffold.VerifiedCIBuilds={{ .Version }}:2`，使通过 GoReleaser 构建的 `v0.26.0+` 正式发布二进制在构建期登记自身版本与证据格式 v2 的兼容能力，外部项目安装该发布包后可直接执行 `harness init` 与 `harness upgrade` 固定 CI 版本并通过 `cfg.02`；不改变测试构建语义，继续拒绝 `0.25.2` 与未登记旧版本。本地使用同等 `ldflags` 构建并实测外部临时目录 `harness init --lang go`、`harness check cfg.02` 与 `0.25.2` 拒绝路径，并复核全量门禁。
