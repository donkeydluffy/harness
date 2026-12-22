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
- Status: InProgress
- Kind: fix
- Covers: AC-016-1, AC-016-2, AC-011-5, AC-015-4, AC-029-1, AC-029-2, AC-044-4, AC-070-5, AC-074-4, AC-075-5, AC-076-2, AC-077-2, AC-078-2, AC-079-3, AC-080-1
- Design: MOD-13, IF-020, FLOW-07
- Scope: internal/scaffold/templates/skills/**
- Depends:

优化全部 12 个流程技能的选择说明与结果契约，消除只读诊断与自动写入、预检与人工批准、构建与运行验收混淆。保留各技能的检查命令及评审隔离要求。用脚手架测试和隔离初始化核验标准模式、产品模式与代理副本，自举同步本仓库两套生成技能并检查一致性。
