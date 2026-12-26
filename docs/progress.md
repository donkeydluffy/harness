# 进度记录

- Status: Draft
- Updated: 2026-11-26

任务变为 Done 时追加一条记录（AC-024-2）：标题为 `### <日期> T-n`，正文写结论与遗留问题。会话结束检查未通过的项也记在这里。

## 记录

### 2026-12-18 T-315
- 结论：Done。在 `internal/lang/csharp/inspector.go` 实现 `IF-041 Inspector`（`Tests` 方法），完整覆盖 xUnit（`[Fact]`、`[Theory]`）、MSTest（`[TestMethod]`、`[DataTestMethod]`、`[ExpectedException]`）与 NUnit（`[Test]`、`[TestCase]`、`[TestCaseSource]`）三套测试框架，支持块体与表达式体测试方法并忽略非 `.cs`/XML 文件；复用双视图扫描器隔离注释与四类 C# 字符串，识别主流断言（含 FluentAssertions/Shouldly 与 NUnit `Assert.That` 约束）及恒真表达式、属性与函数体内跳过标记，以及 Moq/NSubstitute/FakeItEasy 与 Mock 命名空间映射；同步让 `csharp.go` 的 `TestNames`/`TestKind` 统一复用平衡括号扫描消除正则漏检分裂，新增 `inspector_test.go` 与 `internal/lang/lang_test.go` 的 `TestInspectorFor_IF_041` 覆盖全部 8 门编程语言；经独立只读评审修复 `global::` / 三元属性、`Is.True` 恒真、泛型初始化器与别名/父命名空间 Mock 边界后，`internal/lang/csharp` 覆盖率 85.7%，`internal/lang` 96.1%，`go test -race` 与 `harness check lint`/`unit` 均 0 违规通过。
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


### 2026-12-18 T-322
- 结论：Done。新增 `internal/app/release22_integration_test.go`（396 行）完整覆盖 Release 22 `FR-086`（`AC-086-1/N1,E1,E2,E3,B1`）、`FR-087`（`AC-087-1/N1,E1,E2,B1`、`AC-087-2/N1,E1,E2,B1`、`AC-087-3/N1,E1,E2,B1`）与 `FR-088`（`AC-088-1/N1,N2,E1,B1`）全部 21 条端到端验收用例并验证零工具链能力跳过告警；经独立只读评审加固 `r22UnitOK` 对 `IF-002` `EntryHit`/`Passed`/`Tests` 与 `MOD-02 == 100` 强断言、`COVERAGE_FILE` 真实覆写隔离校验、C# 注释与四类字符串伪断言独立验证以及 `.harness/reports/*.xml` 隔离校验后，全量 `go test -count=1 -json ./... > .harness/reports/go.jsonl`、`harness check lint`/`unit`/`smoke`/`ui` 均 0 违规通过（`docs/PRD.md` `Current-Release: 22` 随 Stage 1 审批切换）。
- 遗留：无。


### 2026-12-18 T-324
- 结论：Done。在 `internal/lock/manifest.go` 实现 `IF-088 Manifest`（`ManifestFile`、`ManifestSchemaVersion`、`ManagedFile`、`Manifest`、`HashContent`、`ReadManifest`、`WriteManifest` 及 `// harness:IF-088` 锚点），按仅转换 CRLF/CR 为 LF 规范化内容计算 SHA-256 并以确定性按键排序写出；新增 `internal/lock/manifest_test.go`（`TestManifest_IF_088`，`internal/lock` 语句覆盖率 91.6%），同步更新 `docs/architecture/interfaces.txt`，`go test -race`、`harness check lint`/`unit`/`smoke` 与全量 `harness check` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-325
- 结论：Done。在 `internal/version/compare.go` 实现 `IF-089 Compare`（含 `// harness:IF-089` 锚点），按主/次/修订号数值比较 `X.Y.Z` 发布版本号（兼容可选前缀 `v`）并拒绝 `dev`/哈希/`-dirty` 等非发布版本；新增 `internal/version/compare_test.go`（`TestCompare_IF_089`，`internal/version` 语句覆盖率 97.9%），同步更新 `docs/architecture/interfaces.txt`，`go test -race`、`harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-326
- 结论：Done。在 `internal/workspace/manifest.go` 实现 `IF-090 VersionCompat`（导出 `ManifestFile`、定义 `VersionSkewError` 及 `CheckManifestCompat`/`CheckVersionCompat`/`CheckVersionCompatFor` 与 `// harness:IF-090` 锚点），并在 `internal/workspace/workspace.go` 的 `Snapshot` 增加 `Manifest` 字段且在 `Load` 中惰性加载升级清单并执行旧二进制与高 `schemaVersion` Fail-Closed 拦截；新增 `internal/workspace/manifest_test.go`（`TestVersionCompat_IF_090`），同步更新 `docs/architecture/interfaces.txt`，`go test -race`、`harness check lint`/`if`/`deps`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-327
- 结论：Done。扩展 `internal/gate/gate.go` 与 `internal/gate/command.go`：将 `workspace.ManifestFile`（`.harness/manifest.json`）纳入 `protectedFiles()` 禁止 AI 代理写入或删除；在 `Decide` 对 `Write` 与 `Command` 前置调用 `workspace.CheckManifestCompat`，旧二进制或高 `schemaVersion` 立即返回 `gate.version` 拒绝；提取共享 `hasDryRun` 在 `humanOnlyReason` 中拦截非 `--dry-run` 的 `harness upgrade`（含 `--force-managed`/`--rollback`/`--hooks-only`）并放行严格只读的 `harness upgrade --dry-run`；在 `internal/gate/gate_test.go` 与 `internal/gate/command_test.go` 补充单测，`go test -race`、`harness check lint`/`deps`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-328
- 结论：Done。在 `internal/scaffold/upgrade.go` 实现 `IF-091 PlanManaged`（含 `// harness:IF-091` 锚点）：支持托管资产四态协调规划（`create`/`update`/`sync`/`conflict`/`prune`/`orphan`）、无清单老项目 Bootstrap 推断、unified diff 与 `.harness-new` 旁路路径、`--force-managed`、`--hooks-only` 与用户脚手架零纳入；更新 `internal/scaffold/scaffold.go` 在 `Generate` 初始化新项目时同步生成初始 `.harness/manifest.json`，更新 `internal/scaffold/rule.go` 将 `cfg.02` 修复建议升级为引导 `harness upgrade --dry-run` 与 `harness upgrade`，同步更新 `internal/app/init_integration_test.go` 并新增 `internal/scaffold/upgrade_test.go`（`TestPlanManaged_IF_091`，`internal/scaffold` 覆盖率 81.3%）；分两笔 ≤ 400 行提交，`go test -race`、`harness check lint`/`if`/`deps`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-329
- 结论：Done。在 `internal/app/upgrade.go` 与 `internal/app/app.go` 实现 `IF-092 Upgrade`（`PlanUpgrade`、`Upgrade`、`RollbackUpgrade` 及 `// harness:IF-092` 锚点）：依次执行版本漂移守卫（`IF-090`）、Git 工作区干净校验、JSON/YAML 内存预检、冲突 `.harness-new` 旁路保护（`--force-managed` 备份覆盖）、`.harness/backups/<timestamp>/` 快照备份与回滚回执、临时文件原子写入、`harness.lock` v1/v2→v3 与 `.harness/.gitignore` 幂等迁移、升级前后 `IF-028` 审批不变量守卫与异常自动全量回滚；更新 `internal/app/doctor.go` 新增托管资产漂移诊断并引导 `harness upgrade --dry-run`/`harness upgrade`/`--hooks-only`；新增 `internal/app/upgrade_test.go`（`TestUpgrade_IF_092`），分三笔 ≤ 400 行提交，`go test -race`、`harness check lint`/`if`/`deps`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-18 T-330
- 结论：Done。在 `internal/cli/cli.go` 注册 `upgrade` 子命令并在 `internal/cli/upgrade.go` 实现命令行参数解析与文本/JSON 输出渲染（支持 `--dry-run`、`--diff`、`--json`、`--force-managed`、`--allow-dirty`、`--hooks-only`、`--rollback [时间戳]`、`--ci-version <版本>` 与 `--yes`），严格区分退出码（0 通过、1 冲突/版本漂移/脏工作区/审批回退、2 非法参数或内部错误）；新增 `internal/cli/upgrade_test.go` 覆盖全路径参数校验与退出码映射，`go test -race`、`harness check lint`/`deps`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-19 T-331
- 结论：Done。新增 `internal/app/release23_integration_test.go`（397 行）完整覆盖 Release 23 `FR-089` 全部 16 条端到端验收用例（`AC-089-1/N1,N2,E1,B1`、`AC-089-2/N1,N2,E1,B1`、`AC-089-3/N1,N2,E1,B1`、`AC-089-4/N1,E1,E2,B1`），验证新项目初始化写升级清单及哈希对齐、无清单老项目冷启动、门禁保护 `.harness/manifest.json`、CRLF/LF 跨平台一致、四态托管资产升级与 `.harness-new` 冲突保护、`--force-managed` 备份收敛、用户脚手架与自定义 hook 零覆写、`harness.lock` v2→v3 幂等迁移零审批失效、显式回滚与落盘中途不可写异常自动全量回滚、重复升级零写入幂等、`cfg.02`/`doctor` 升级指引、旧二进制 Fail-Closed 拦截与门禁拦截写升级/放行 `--dry-run`；经两轮独立只读评审闭环全部 5 项断言深度与跨平台问题后，全量 `go test -count=1 -json ./... > .harness/reports/go.jsonl`、`harness check lint`/`unit`/`smoke` 与 99 条全量 `harness check` 均 0 违规通过（随后切换 `docs/PRD.md` `Current-Release: 23` 并送人审批）。
- 遗留：无。


### 2026-12-19 T-332
- 结论：Done。扩展 `internal/lock/manifest.go` 的 `ManagedFile` 新增可选字段 `OwnedHooks []string`（`ownedHooks,omitempty`），支持 `"managed"` 与 `"merged"` 层级并在 `WriteManifest` 中对 `OwnedHooks` 执行去重与确定性排序（空切片省略以保持与 Release 23 清单向后兼容）；在 `internal/lock/manifest_test.go` 补充 `ownedHooks` 与 `"merged"` 层级读写单测，`go test -race -cover ./internal/lock/...` 覆盖率 91.7%，`harness check lint` 0 违规通过。
- 遗留：无。


### 2026-12-19 T-333
- 结论：Done。新增内部子包 `internal/adapter/hookjson/hookjson.go` 实现 `IF-093 HookMerger`（含 `// harness:IF-093` 锚点、`HookIssue`、`Spec`、`Entry`、`Merge`、`Verify`）与 `internal/adapter/hookmerge.go` 类型别名及分派函数，为 `claudecode`、`codex`、`agy` 三个内置适配器统一接入键控 JSON 共建合并（保留用户顶层字段与同事件其他工具 hook 顺序、原地更新与按 `prevOwned` 清理废弃事件）与切片语义校验；新增 `TestHookMerger_IF_093` 并刷新 `docs/architecture/interfaces.txt`，`MOD-12` 联合语句覆盖率 88.2%（≥ 85%），分两笔 ≤ 400 行提交，`go test -race`、`harness check lint`/`if`/`deps`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-19 T-334
- 结论：Done。在 `internal/scaffold/merge3.go` 实现 `IF-094 Merge3`（`MergeResult`、`Merge3` 及 `// harness:IF-094` 锚点）：基于行级 LCS 对齐支持非重叠双方修改自动合并、相同修改无冲突收敛、CRLF/LF 归一化与尾换行保留，行级重叠冲突时返回 `Conflicted=true`、`Content=nil` 与冲突行区段 `ConflictLines`（绝不写出破坏性冲突标记）；新增 `internal/scaffold/merge3_test.go`（`TestMerge3_IF_094`）并刷新 `docs/architecture/interfaces.txt`，`internal/scaffold` 语句覆盖率 83.3%，`go test -race`、`harness check lint`/`if`/`deps`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-19 T-335
- 结论：Done。更新 `internal/scaffold/upgrade.go`、`internal/scaffold/rule.go` 与 `internal/scaffold/scaffold.go`：将代理 hook 配置文件纳入 `IF-093 MergeHookConfig` 键控 JSON 合并并在清单登记 `tier: "merged"` 与 `ownedHooks`（损坏 JSON 回退旁路）；将托管资产冲突接入本地 Git 对象库离线基线检索（`IF-007 FileAt` + `lastUpgradeCommit..HEAD` 精确哈希匹配）与 `IF-094 Merge3`（支持 `ConflictStrategy` `merge`/`sidecar`、`ActionMerge`、冲突行区段及浅克隆回退）；将 `cfg.02` 代理 hook 校验升级为 `IF-093 VerifyHookConfig` 切片语义校验并导出 `VerifyHookFile` 供 `MOD-02 doctor` 复用；补充 `TestPlanManaged_HookMergeAndOfflineMerge3`，`internal/scaffold` 语句覆盖率 86.4%，`go test -race`、`harness check lint`/`if`/`deps`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-19 T-338
- 结论：Done。修复 `internal/scaffold/rule.go` 的 `planConflictAction`，当本地 Git 基线与上游新版模板哈希一致（`base == target`）且仅用户单方面偏离托管文件时，跳过三方合并并保持 `ActionConflict` 及 `.harness-new` 旁路保护；在 `internal/scaffold/upgrade_test.go` 补充回归单测，`internal/scaffold` 语句覆盖率 86.5%，`go test -race`、`harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-19 T-336
- 结论：Done。扩展 `internal/app/upgrade.go` 的 `IF-092` 新增 `ConflictStrategy` 透传、支持 `ActionMerge` 预校验/备份/原子落盘与幂等判定并在 `UpgradeConflictError` 附带冲突行区段；更新 `internal/app/doctor.go` 的 `checkAgentHooks` 复用 `scaffold.VerifyHookFile` 执行代理 hook 切片语义校验（保持 `MOD-02` 扇出 11/11 不变）；更新 `internal/cli/upgrade.go` 与 `internal/cli/cli.go` 支持 `--conflict=<merge|sidecar>` 参数校验以及 `[MERGE]` 摘要与冲突行输出；补充 `internal/app/upgrade_test.go` 与 `internal/cli/upgrade_test.go` 单测，`go test -race`、`harness check lint`/`deps`/`if`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-19 T-337
- 结论：Done。新增 `internal/app/release24_integration_test.go`（331 行）完整覆盖 Release 24 `FR-090` 全部 7 条端到端验收用例（`AC-090-1/N1,N2,E1,B1`、`AC-090-2/N1,E1,B1`），实测 `claudecode`（`.claude/settings.json`）、`codex`（.codex/hooks.json）与 `agy`（`.agents/hooks.json`）键控合并保留用户顶层字段与额外 hook、三代理 hook 文件继续受 `gate.protect` 写保护、废弃 harness hook 清理与新增事件插入、`ownedHooks` 精确收敛、删改/降级门禁 hook 时 `cfg.02` 精确报事件拦截、空/缺失文件确定性排序缩进写出、非重叠修改离线 Git 三方合并自动保留双方改动、重叠冲突零破坏原文件并生成 `.harness-new` 旁路与冲突行提示、真实 `--depth 1` 浅克隆与 `--conflict=sidecar` 安全回退旁路；经独立只读评审闭环全部阻塞与跨平台建议项后，全量 `go test -count=1 -json ./... > .harness/reports/go.jsonl`、`harness check lint`/`unit`/`smoke` 均 0 违规通过（随后切换 `docs/PRD.md` `Current-Release: 24` 并送人审批）。
- 遗留：无。


### 2026-12-19 T-339
- 结论：Done。在 `internal/workspace/manifest.go` 新增 `UpgradeHint`（仅兼容且本机发布版严格高于项目清单版本时返回单行温和提示，版本一致/无清单/非发布版返回空串）；在 `internal/gate/session.go` 的 `sessionStart` 注入非阻断单行升级提示；扩展 `internal/rules/builtin/commit_01.go` 识别严格限定于升级托管与状态文件白名单的独立 `Upgrade:` 尾注（拒绝混入业务源码或核心产物），并在 `internal/rules/builtin/util.go` 将 .harness/manifest.json 与 `.harness/.gitignore` 纳入生成文件豁免列表；补充三模块单元测试，`go test -race`、`harness check lint`/`deps`/`if`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-19 T-340
- 结论：Done。扩展 `internal/app/upgrade.go` 的 `IF-092` 新增 `UpgradeOptions.Commit` 与 `UpgradeResult.CommitHash`：开启 `--commit` 时强制校验 Git 工作区干净、无变更时不建空提交、升级与后检通过后仅暂存本次升级涉及的入库文件并执行带真实 `pre-commit`/`commit-msg` 钩子的 `git commit`（附 `Upgrade: <版本>` 尾注、绝不使用 `--no-verify`），钩子或后检失败自动全量回滚保持提交历史不变；在 `internal/app/doctor.go` 新增 `checkHarnessVersion`（`B > P` 输出 `harness.version` `warn`，`B == P` 零冗余）；在 `internal/cli/upgrade.go` 与 `internal/cli/cli.go` 接入 `--commit` 与提交哈希输出；补充 `upgrade_test.go` 单测，`go test -race`、`harness check lint`/`deps`/`if`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-19 T-341
- 结论：Done。在 `internal/app/testdata/upgrade_fixtures/` 内置 4 组历史版本项目布局夹具（`legacy-no-manifest-v2`、`v022-standard-go`、`v022-product-mode`、`v023-multi-agent-merged`）并在 `internal/app/upgrade_fixtures_test.go` 实现可复用回归校验器 `runUpgradeFixtureRegression` 与 `TestUpgradeFixtures_GoldenRegression`：自动验证跨版本升级后零新增失效批准单位、v3 锁与升级清单对齐、废弃 skill 清理、标准与 `--mode product` 双模式严格资产隔离以及全量 `harness check`（退出码 0）与 `harness doctor` 通过，并在异常场景按 `[fixture:<名称>]` 精确报错；`go test`、`harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。


### 2026-12-19 T-343
- 结论：Done。在 `internal/rules/builtin/commit_01.go` 对同时含 `Task` 与 `Change` 尾注的分支保留原有提示文案“提交信息同时有 Task 与 Change 尾注，只能用其中一种”，同时保留与 `Upgrade` 尾注混用的报错分支；全量 `go test` 与 `harness check lint`/`unit` 均 0 违规通过，`TestCheck_AC_013_5_E3` 回归通过。
- 遗留：无。


### 2026-12-19 T-342
- 结论：Done。新增 `internal/app/release25_integration_test.go`（309 行），完整覆盖 `FR-091` 全部 7 条验收用例（`AC-091-1/N1,N2,E1,B1`、`AC-091-2/N1,E1,B1`），经独立只读评审加固后验证新二进制单行温和提示、真实 `pre-commit`/`commit-msg` 钩子与 `--commits` 校验下的 `--commit` 独立升级提交、脏工作区与钩子失败自动回滚、无变更不建空提交、历史黄金夹具全量回归、破坏注入精准报错及标准/产品双模式严格隔离；全量 `go test`、`harness check lint`/`unit`/`smoke` 均 0 违规通过，随后切换 `docs/PRD.md` `Current-Release` 至 `25`。
- 遗留：无。


### 2026-12-20 T-344
- 结论：Done。修复 `internal/rules/builtin/commit_06.go` 在历史提交范围检查（`s.CommitRange != ""`）中与 `approve.01` / `approval.Plan` 对齐，跳过已在 HEAD 为 `Done`、自身文本未变更且全部上游均已重新批准的历史任务级联失效（同时继续拦截上游未批准、自身篡改与实时暂存区提交）；在 `internal/app/commit_approval_integration_test.go` 补充 `TestCommitApproval_AC_065_1_HistoricalDoneEvolvedUpstream` 回归测试，实测 `harness check commits a0a8f72..HEAD` 及全量 `go test`、`harness check lint`/`unit` 均 0 违规通过。
- 遗留：无。

### 2026-12-22 T-345
- 结论：Done。更新 MOD-13 的 12 个技能模板，明确触发条件、只读与写入边界、人工审批和运行验证要求。用仓库源码构建的 harness 自举同步两套技能，24 份副本与模板一致。标准模式与产品模式隔离初始化和升级后分别保留 12 个和 3 个技能，重复预演无待更新项。全量 Go 测试通过，lint、unit、smoke 及全量检查均为 0 违规。
- 遗留：保留原有 7 条 evo.02 架构告警。

### 2026-12-23 T-346
- 结论：Done。复现独立等待创建阻塞快照及动态参数误判后，前后事件共用严格的等待命令识别，保留其他命令已有快照。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：宿主与并发唤醒验证见 T-347。保留原有 evo.02 告警。

### 2026-12-23 T-347
- 结论：Done。FR-095 六例通过。真实等待进程在终端和回环确认后先于后置事件唤醒。复现普通命令未结束时批准等待，验证三个宿主、超时、快照保留和越界恢复副本。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：保留原有 evo.02 架构告警。

### 2026-12-23 T-351
- 结论：Done。子进程同步验证跨进程互斥、重载最新正文、工作区隔离和退出释放。回调报错或无变化时不发布。锁包 IF-098 竞态检测通过，darwin、linux、windows 的 amd64 和 arm64 均编译通过。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：成对发布与批准入口接入由 T-352、T-353 完成。保留已有 evo.02 告警，T-348 文件范围调整单独待批。

### 2026-12-23 T-348
- 结论：Done。IF-095 按编号遍历传递依赖，覆盖分叉汇合、缺失、环及完成提交基线。IF-007 保持方法集，实测两版提交与暂存区读取归档，区分无仓库、无提交及版本错误。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：开工及历史提交门禁分别由 T-349、T-350 接入。

### 2026-12-23 T-349
- 结论：Done。复现 Blocked 下游误入 ready 且可转入进行中。摘要、写入、task.01 与 task.07 复用依赖判定，验证 AC-092-1 四例及 AC-092-2/E1。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：保留原有 evo.02 架构告警。

### 2026-12-23 T-350
- 结论：Done。复现前置同提交抢跑，验证真实 commit-msg 与逐提交复核均拒绝，后补完成无效。独立提交、Change、归档与 46 个历史提交复查通过。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：保留原有 evo.02 架构告警。

### 2026-12-23 T-352
- 结论：Done。批准事务先持久化备份和摘要，再发布正文、主锁和完成标记。实测第二次替换失败、进程退出、恢复重入和完成后重载。冲突或损坏时保留事务现场。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：回退前按 ADR-057 停止写入、恢复并成对备份。批准入口接入见 T-353。

### 2026-12-23 T-353
- 结论：Done。复现旧确认接受漂移和批次增项。指定、级联与引导共用持锁复核，拒绝基线、上游或内容冲突；重复确认不覆盖首次记录。取消、活动命令及写入失败时未提前推进队列、计数或钩子。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：保留原有 evo.02 架构告警。

### 2026-12-23 T-354
- 结论：Done。FR-094 六例通过。独立进程交错批准并从第三进程重读，回环与指定目标混合确认只新增一次。实测替换故障、子进程退出、冲突保留及重试，定向竞态检测通过。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：保留原有 evo.02 架构告警。

### 2026-12-23 T-355
- 结论：Done。IF-096 按组绑定工作区源码、语言测试、工具设置及依赖文件。覆盖顺序、同名改体、跨语言输入、缺失、损坏和只改进度。按报告原始字节比对并解析，保留逐路径诊断。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：诊断在 T-360 迁移完成后启用阻断。

### 2026-12-23 T-356
- 结论：Done。IF-097 在空输出位置运行测试、复核前后输入并原子替换记录。两种格式均验证成功，进程中断、非零退出、无新报告、报告残缺、输入漂移和分片冲突均无法沿用旧成功。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：保留原有 evo.02 架构告警。

### 2026-12-23 T-357
- 结论：Done。新增 check integration 及 --lang。实测 Go 子工程和 JUnit 覆盖命令、坏报告重跑及普通检查不执行测试。仓库首次经新入口生成记录，独立核对退出码与 JSONL 摘要。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：保留原有 evo.02 架构告警。

### 2026-12-23 T-358
- 结论：Done。同步 GitHub Actions、GitLab、语言文档、执行技能和仓库自举副本，验证标准及产品模式的隔离初始化与升级预演，cfg.02 和 ci.01 通过。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：全量检查有 6 条告警，未执行远端 CI。

### 2026-12-23 T-359
- 结论：Done。迁移验收夹具和内置规则正反样本，历史升级测试通过真实集成入口生成证据，核对反例仍命中具体用例及进度字段。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：保留现有 6 条告警。

### 2026-12-23 T-360
- 结论：Done。test.02 与 task.08 共用证据诊断，独立实跑同名红测确认两处均拒绝旧报告，覆盖缺证、篡改、中断、多报告、重跑恢复和纯需求预检，FR-093 九例通过。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：保留现有 6 条告警。

### 2026-12-23 T-361
- 结论：Done。隔离 Git 项目中串联后台等待、两终端交错确认、前置提交、下游写入、拒绝旧报告和重跑验收，复核批准正文、提交范围及真实双钩子。8 条验收标准的 29 个用例全部有通过记录，7 个并发相关包竞态测试通过。全量 Go 测试及 lint、smoke、unit、全量检查通过。
- 遗留：保留 6 条 evo.02 告警。Current-Release 切换另走需求变更与人工批准。

### 2026-12-23 T-362
- 结论：InProgress。已复现 Git 缺失时 task.07 放行本地新 Done，仓库探测、根提交、浅克隆和嵌套工作树定向回归通过。lint、unit、smoke 通过。首次集成测试有 20 个失败，运行记录为未完成。
- 遗留：自举追溯反例与 FR-099 撞号，新增 AC-017-1 与对应测试文件后需重批 T-362。其余失败涉及缺少 Git 的工具测试和空 .git 目录，需限定版本取证错误的影响范围并重跑全部门禁。

### 2026-12-23 T-362
- 结论：Done。区分非仓库、未创建首个提交与 Git 探测失败，按项目路径读取任务树。自举反例避开现有需求编号，上一轮 20 个失败用例均已通过。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：T-363 接入任务依赖判定，T-364 校验历史归档。

### 2026-12-23 T-363
- 结论：Done。统一任务摘要、写入和新 Done 的 HEAD 判定，覆盖子项目、无锁、旧锁、非仓库、空仓库及 Git 读取错误。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：历史归档迁移由 T-364 验证。MOD-09 达到 evo.02 变更阈值，合计 7 条告警，T-395 复查。

### 2026-12-23 T-364
- 结论：Done。归档资格以 HEAD 或第一父版本的已完成记录为准；工作区、暂存区、提交和历史范围校验覆盖缺尾注、同次归档、纯改名和浅克隆。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：保留 7 条演进告警，T-395 汇总。

### 2026-12-23 T-365
- 结论：Done。以回调前读取的原始文件作事务备份，在发布日志、替换与完成标记前复核两份文件。覆盖已有及首次写入冲突、中断和恢复，批准相关竞态测试通过。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：外部冲突保留原件并报告批次与文件；只读查询与恢复分离由 T-366、T-367 验证。

### 2026-12-23 T-366
- 结论：Done。新增 IF-099 只读一致视图和接口快照，验证写锁、首次读取、并发变化、未决记录、旧版内嵌正文及历史正文降级。锁模块竞态测试通过。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：Windows 测试程序交叉编译通过，未在 Windows 运行；T-367 接入只读入口，T-368 复核展示。

### 2026-12-23 T-367
- 结论：Done。预检和等待只读，批准写入者在确认前恢复，事务内复用 current。中断、历史事件、超时和唤醒回归通过。修复运行目录异常时事件日志影响检查结果。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：归档等待夹具曾在并行测试下超时，定向重复和全量复测通过。T-368 接入一致差异展示。

### 2026-12-23 T-368
- 结论：Done。按只读视图核对批准元数据和旧正文，拒绝混批进入确认，保留历史正文降级提示。终端、回环与 HTML 预览定向竞态回归通过。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：批准增量与通知资格由 T-377 处理。

### 2026-12-23 T-369
- 结论：Done。依赖查询在写锁外执行，锁内重核白名单、冷却期与同键旧值，仅合并 Deps。验证跨进程批准、网络失败、冲突、中断恢复及缺失项目。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：含旧版文件级批准的项目先由 harness lock 迁移，避免丢失批准。

### 2026-12-23 T-370
- 结论：Done。锁定与归档在互斥内读取、迁移并重算基线。归档保留批准元数据，六个文件按日志恢复，验证最后一次替换失败、重复恢复、旧版空锁及相同内容暂存清理。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：规格、契约和升级仍由 T-371、T-372 迁移；出现恢复冲突保留日志与原件。

### 2026-12-23 T-371
- 结论：Done。规格导出与同步使用一致视图，按单位和契约别名复核，仅更新本次字段。子进程交错批准、同键冲突、发布失败恢复及 dry-run 验证通过。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：升级回滚保护和正式写入路径复核由 T-372 处理。

### 2026-12-23 T-372
- 结论：InProgress。TestUpgradeRollback_AC_098_1_E1 在隔离仓库复现自动和显式升级回滚均撤销后续批准。TestMaintenanceRecovery_AC_098_1_B1 通过。T-362 至 T-371 十个独立提交的范围检查零违规。
- 遗留：原范围缺少恢复旧版主锁和正文缺失状态所需的事务实现、测试以及旧直写辅助函数与测试调用。已补 T-372 范围，T-373 因共用事务文件增加前置。全局预检通过，等待人工批准超时，未修改新增范围源码。重批后修复并重新执行完整门禁。

### 2026-12-23 T-372
- 结论：Done。升级迁移和回滚复核主锁、正文与备份，保留后续批准，验证显式和自动回滚。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：快照登记与批准发布互斥由 T-373 处理。

### 2026-12-23 T-373
- 结论：Done。命令登记和恢复与批准发布共用互斥，覆盖两种先后、活跃与过期快照、失败找回及迟到事件。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：同一会话的调用归属由 T-374 补齐。

### 2026-12-23 T-374
- 结论：Done。三种适配器保留命令、目录和调用编号，快照按调用匹配，验证重复、乱序和无编号歧义。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：应用入口接线和等待身份核验见 T-375。

### 2026-12-23 T-375
- 结论：Done。分离等待语法与入口身份，接入逐调用登记，实测同名源码、PATH 遮蔽、目录缺失及后置恢复。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：构建来源、系统 Git 或执行环境不可确认时保留普通快照。跨宿主唤醒由 T-376 验证。

### 2026-12-23 T-376
- 结论：Done。隔离检出构建受信入口，三宿主验证真实等待、终端及回环确认、超时 JSON、保留其他登记和源码变化降级。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：宿主事件使用协议输入回放。

### 2026-12-23 T-377
- 结论：Done。指定、级联与引导确认按实际新增汇总，提交时固定通知资格，验证并发零新增、延迟汇总、回环和钩子失败。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：钩子失败只记录告警，不回滚批准或重放。

### 2026-12-23 T-378
- 结论：Done。按语言筛选源码与清单，校验额外输入的项目边界、匹配集和内容，覆盖跨语言依赖、增删、排序与缺失。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：嵌入资源、测试夹具和运行器参数由 T-379 纳入。

### 2026-12-23 T-379
- 结论：Done。纳入 Go 嵌入资源、testdata、overlay 清单与替代文件、nextest 配置和脚本，验证隐藏文件、动态路径和报告重合。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：动态依赖须显式声明。T-380 以真实失败复查两项验收规则。

### 2026-12-23 T-380
- 结论：Done。隔离项目验证嵌入模板变更使同名测试失败，两项验收及全量检查拒绝旧证据，实测修复重跑和运行中输入消失。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：Rust 配置失效采用受控 JUnit 输出，未调用 nextest。

### 2026-12-23 T-381
- 结论：Done。新增严格集成解析入口，逐层核对 JUnit 计数、逐包跟踪 Go 测试起止与暂停恢复，保留非集成解析。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：合成夹具迁移与发布读取接线分别由 T-382、T-383 完成。

### 2026-12-23 T-382
- 结论：Done。合成报告补齐包和测试起止，迁移四份受管规则样本并核对原有通过、失败、跳过和覆盖诊断。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：仅作历史诊断的裸样本仍保留，不能作为通过证据。

### 2026-12-23 T-383
- 结论：InProgress。发布和读取已接入严格解析，嵌套计数、截断事件、失败诊断的定向竞态测试通过。TestEvidence_AC_093_1_E2 复现 go test -count=2 的第二轮 run 被误拒。
- 遗留：补充 IF-008 严格解析实现及单测范围，单项和全局预检通过，待人工重批后修复并重跑全部门禁。

### 2026-12-24 T-383
- 结论：Done。发布与读取共用严格解析，核对嵌套 JUnit、缺失终态与同名测试多轮执行，保留各轮结果和失败诊断。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：报告所有权与运行隔离见 T-384、T-385。

### 2026-12-24 T-384
- 结论：Done。从重定向和明确选项识别报告，整份清单校验后才隔离，验证 GoogleTest、项目输入保护、末项冲突和失败找回。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：跨进程运行隔离见 T-385。

### 2026-12-24 T-385
- 结论：Done。工作区按语言锁定准备至发布，验证并发报忙、独立分片、父进程中断与遗留进程退出后重跑。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：Windows 仅交叉编译，中断遗留标记需人工核实进程树后清理。

### 2026-12-24 T-386
- 结论：Done。运行开始与原子发布绑定唯一 runId，拒绝标记被替换、旧版本、重复或空编号，隔离工作区及跨语言测试通过。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：历史项目须重新执行对应语言的集成测试。

### 2026-12-24 T-387
- 结论：Done。移除语言后在对应锁内复查归属、摘要与报告，隔离到可找回路径。验证重复运行、失效记录和未知文件。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：归属不明或超出受管目录的文件保留，需人工核对。

### 2026-12-24 T-388
- 结论：InProgress。替身复现本地调用 rustup。拆出默认 nextest 命令后本地成功用例通过，缺工具返回 101 时仍缺具体安装命令，原两种 CI 的工具准备断言待迁移。
- 遗留：执行器诊断需扩展 T-388 范围，T-392 与其重叠需补前置依赖。待两项变更获批后完成诊断、CI 准备和全量验证。

### 2026-12-24 T-388
- 结论：Done。本地 Rust 默认只运行 nextest，缺工具时提示安装和重跑。验证工具替身、用户目录和两种 CI 的独立准备步骤。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：未在远端运行 CI 或下载 Rust 工具。

### 2026-12-24 T-389
- 结论：Done。复现旧版本仍生成集成步骤。离线判定区分语法、命令与证据版本，覆盖已知不兼容、未知、测试构建、自举与产品模式。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：真实兼容发行表为空，生产入口由 T-391 接入。

### 2026-12-24 T-390
- 结论：Done。固定版本正例使用独立测试编号，历史夹具仅在测试进程与测试构建中登记，保留产品、自举、版本差异与校验失败断言。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：历史测试构建不代表真实发行包的能力。

### 2026-12-24 T-391
- 结论：Done。模板渲染前统一拒绝不兼容目标。验证初始化、升级预演与写入、旧固定版本迁移、原批准保留和 cfg.02，在隔离项目执行生成的集成命令。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：未登记任何真实兼容发行版，标准集成模板需等能力登记后方可固定发布包。

### 2026-12-24 T-392
- 结论：Done。按流水线、语言和 runId 暂存本次输出，汇总验证完整清单、归属与摘要后排他写入。覆盖嵌套路径、受版本控制的旧记录、重名、缺片和未知分片。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：目标冲突或写入中断须使用干净检出重新汇总。

### 2026-12-24 T-393
- 结论：Done。两种 CI 按本作业分片上传，汇总前验证。同步语言与技能指引及仓库生成副本，隔离验证自举、产品模式初始化与升级，cfg.02 通过。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：远端 CI 未运行，T-394 验证本地传输。

### 2026-12-24 T-394
- 结论：Done。独立 Git 检出执行模板中的集成、lint、unit 和汇总检查。按两种平台声明打包 ZIP，正反还原的八个文件逐字节相同。单语言与本地一致，缺片、错配、内容变更和冲突均被拒绝。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：本地模拟产物服务与 Python 工具，Go 使用真实工具。未执行远端安装、上传或下载。

### 2026-12-24 T-395
- 结论：Done。隔离仓库串联 FLOW-39 至 FLOW-44，实跑 Git 钩子、批准等待与正文核对、跨检出重跑和分片汇总。全量 Go 测试、并发相关包竞态检测、test.02、task.08 和开发提交范围检查通过。按 PRD 逐项核对本轮 50/50、上轮 29/29，均无失败或跳过。复核两条 doc.05 与七条 evo.02。近 200 提交中 MOD-01 与 MOD-02 任务共现由 6 增至 10，MOD-02 与 MOD-05、09、16 各 9 次，均有显式依赖。MOD-01、02、05、09、11、13、14 的扇出保持 10、11、11、6、5、7、0，近 30 天拦截为 3、17、4、3、7、7、9。优先排查 MOD-02 的 lint 和任务完成检查，以及 MOD-11、13 的写入拦截，保留阈值。 集成、单元、lint、smoke 与全量门禁通过。
- 遗留：独立评审暂缓切换。MOD-09 的 sh -c 和 env 包装脚本未显式声明时，改为退出 7 后 test.02 仍采信旧记录，显式声明可阻断。递归报告模式漏掉多层输出。MOD-02 的 IF-038 与命令帮助缺 collect。Windows 子进程回收风险仅静态核对。未实跑 Windows 或远端 CI，未登记兼容发行包。Current-Release 保持 26。

### 2026-12-24 T-396
- 结论：Done。修复前五类包装命令漏验，修复后 IF-096 覆盖静态嵌套、多脚本、工作目录与拒绝执行替换。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：动态选择由 T-397 继续。

### 2026-12-24 T-397
- 结论：Done。修复变量改选与声明错配复用旧记录。验证同字节改选、赋值展开顺序与脱敏拒绝。按 task.08 补齐 T-396 的四个脚本集成用例，真实 CLI 运行后从独立快照复核。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：跨进程规则及分片验证见 T-398。

### 2026-12-24 T-398
- 结论：Done。FR-103 八例通过。真实进程核对保留旧报告、重跑退出 7、运行中改写、分片改选和恢复。复现并修复 exec、command、循环重绑和无关 export 四项偏差。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：不能安全判定的动态选择要求显式改写。

### 2026-12-24 T-399
- 结论：Done。启动时绑定作业并等待活动进程归零，保留父进程结果。补充关联失败、生命周期和退出测试。修正信号终止的退出码回归。Windows amd64 与 arm64 CLI、工具测试交叉编译及 amd64 vet 通过。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：未执行 Windows 原生测试，留给 T-401。

### 2026-12-24 T-400
- 结论：Done。阻断活动标记被替换后误清与重复恢复，核对语言、未完成记录、运行编号和进程树。中断、互斥、换代与并行定向竞态测试两轮通过。Windows 两架构交叉编译通过。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：旧标记或身份不明时保留现场待核查。Windows 原生恢复由 T-401 验收。

### 2026-12-24 T-401
- 结论：Blocked。为 AC-104-1、AC-104-2 六例增加父进程、孙进程和中断恢复测试，Windows amd64 和 arm64 应用测试及辅助进程交叉编译通过。仅本机集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：本机无原生 Windows。需在原生 Windows 执行 go test -count=1 ./internal/toolrun ./internal/app -run "TestJob|TestWindows" 验证实际结果，未通过前阻断 T-410 和版本切换。

### 2026-12-24 T-402
- 结论：Done。复现并修正双星号只发现一层、受管文件混入与越界链接未拒绝的问题。测试覆盖零层、多层、单星号、路径重合、子工程默认位置和受保护目录。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：实际移动、验收和分片复核由 T-403 至 T-405 完成。

### 2026-12-24 T-403
- 结论：Done。复现内层重定向缺少报告归属并修复。实测 JSONL 与 JUnit 在三种深度下的完整记录、缺失、篡改、失败、空跑和单星号范围。末项冲突在命令启动和移动前拒绝。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：跨作业传输由 T-404 和 T-405 继续验证。

### 2026-12-24 T-404
- 结论：Done。汇总前核对目标路径、清单和额外旧报告。修复嵌套命令的 JUnit 等号参数误判为输入。验证末片冲突、链接、越界、重复暂存与受版本控制的旧输出，确保冲突不落盘。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：两平台正反序由 T-405 核对。

### 2026-12-24 T-405
- 结论：Done。两平台生成步骤均在独立检出运行，正反序还原同一批四份报告的路径和字节摘要一致。单作业验证三层输出，破坏深层文件时阻断汇总。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：本地按模板模拟传输与 Python 工具，未触发远端 CI。

### 2026-12-24 T-406
- 结论：Done。修复帮助漏列 collect。核对三个帮助入口、实际分派、缺标识时的文本与 JSON 退出状态以及两种 --lang 写法的拒绝。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：两份有效分片的完整命令链由 T-407 验证。

### 2026-12-24 T-407
- 结论：Done。两份实际分片在独立检出分别用文本和 JSON 汇总，8 个文件与传输字节一致，工具探针未触发。验证缺标识、缺片、编号不符、目标冲突、参数误用和本地旧证据重跑。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：分片平台步骤仅本地执行。

### 2026-12-24 T-408
- 结论：Done。两种 CI 各三种模式均经过隔离初始化和升级，保留语言约定或需求文档中的定制内容。用仓库构建的 CLI 同步技能与 Go 指引，cfg.02 通过。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：既有项目的自定义语言文档由项目维护，升级后可查受管技能。

### 2026-12-24 T-409
- 结论：Done。实测七种检查的参数边界，对照帮助、IF-038、报告格式第 9 节、FLOW-44、两平台生成结果与八种语言模板。隔离删除汇总入口、误加分语言参数、互换分片变量均能定位到来源。集成、lint、单元、smoke、test 与全量检查通过。
- 遗留：T-401 的原生 Windows 验收仍阻断 T-410。

### 2026-12-25 T-411
- 结论：Done。复现并修正标准输入、Python -s、shell -o 和 -O 漏验，核对嵌套调用、同名文件和不可判定重定向。集成运行 6W5S3AWAH23B4ZSZD6MBJYXF4A，lint、unit、smoke、test 和全量门禁通过。
- 遗留：真实进程与历史证据由 T-414、T-415 复验。

### 2026-12-25 T-412
- 结论：Done。三类旧版误拒已复现，核对 CLI 空值、非空值、引号、转义及未声明选择的安全诊断。集成运行 SSPCF5SBUE44UZMOURSS4FR2LN，lint、unit、smoke、test 和全量门禁通过。
- 遗留：变量重绑见 T-413。

### 2026-12-25 T-413
- 结论：Done。复现 printf -v 使用旧声明，实测分支、循环、读取及替换拒绝，切换同字节脚本后验收及分片还原均拒绝。集成运行 456CLYLUG2CD75PZPENJG2RJIK，lint、unit、smoke、test 和全量门禁通过。
- 遗留：旧版证据见 T-415。

### 2026-12-25 T-414
- 结论：Done。八个子工程入口逐一验证原件不变、退出 7 与修复重跑，信号同步修改或移走标准输入均不能发布成功。集成运行 MEO4VIXPD2MGASRDD4FKO5MLBZ，lint、unit、smoke、test 和全量门禁通过。
- 遗留：历史对照见 T-415。

### 2026-12-25 T-415
- 结论：Done。两版各三组原始样本，标准输入和 Python -s 首次验收及还原拒绝，普通命令兼容，新版重跑后独立检出汇总通过。集成运行 H6RBIUX5JANEC2TYO2I6MTE6MH，lint、unit、smoke、test 和全量门禁通过。
- 遗留：本地检出未触发远端 CI。

### 2026-12-25 T-416
- 结论：Done。复现实路径与折叠路径不同，核对直接、变量与内层重定向、普通父目录和执行中替换拒绝。集成运行 B6NLJ6U7NA3QNGCFESHULB5JRV，lint、unit、smoke、test 和全量门禁通过。
- 遗留：输出整组验证见 T-417。

### 2026-12-25 T-417
- 结论：Done。复现链接返回上级后写错目标，修复后仓内外原件保留，两平台正反序还原及末片冲突验证通过。集成运行 6HZGVVARDL73KJIQ56QM4MVYOE，lint、unit、smoke、test 和全量门禁通过。
- 遗留：平台验证为本地生成作业重放。

### 2026-12-25 T-418
- 结论：Done。复现 Python 移走 Go 测试数据，验证夹具、嵌入、覆盖文件、脚本、显式声明及分片冲突，独立路径交换顺序及并行通过。集成运行 JR6Q37ZE3U3P6XD5INLGZTFG3N，lint、unit、smoke、test 和全量门禁通过。
- 遗留：不要求运行其他语言工具。

### 2026-12-25 T-419
- 结论：Done。普通文件链接不再误拒，候选链接、目录及失效链接拒绝，macOS 真实冒号文件名完成暂存与还原，校验平台别名。集成运行 ZUUWZ4MQ7OIZPE7H5FJ7G3KR2T，lint、unit、smoke、test 和全量门禁通过。
- 遗留：Windows 只交叉编译，原生阻断保留。

### 2026-12-25 T-420
- 结论：Done。旧 PID 标记不再放行，验证主机、命名空间、检出、编号和不完整身份，macOS 真实恢复与 Windows 双架构交叉构建通过。集成运行 CCMHWBP2LDI34ZXECVOS72KWGI，lint、unit、smoke、test 和全量门禁通过。
- 遗留：T-401、T-431 保留原生阻断。

### 2026-12-25 T-421
- 结论：Done。复现同路径换检出后误认标记，加入目录对象身份；验证启动、关联、等待、查询、标记中断及换代，竞态与双架构构建通过。集成运行 PD5VIDSROCNJYUTLQDKRHUBXFT，lint、unit、smoke、test 和全量门禁通过。
- 遗留：Job Object 原生行为留给 T-431。

### 2026-12-25 T-422
- 结论：Done。旧辅助程序未发出接管信号，补足空跑同步及新旧字节对照，macOS 实跑子孙进程与退出 0、7，交叉编译 Windows 测试和辅助程序。集成运行 ERNMVZKQBZC3IFCRY4G5WMXHQ5，lint、unit、smoke、test 和全量门禁通过。
- 遗留：原生验收 T-401、T-431 仍阻断。

### 2026-12-25 T-423
- 结论：Done。单处否定反转及参数移位都定位到来源，对照等义表述、实际 CLI 工具探针、两平台作业和模式边界。集成运行 QOSRFRPS2FUCODHKBDOSA6LGRT，lint、unit、smoke、test 和全量门禁通过。
- 遗留：本地重放不代表远端 CI 已运行。

### 2026-12-25 T-424
- 结论：Done。预演和升级提示缺失主题及受管技能位置，保留定制原文，校验当前指引、单语言、产品模式及冲突处理。集成运行 TGT7SEHTU7GLNDYIIG5ZFTFW5L，lint、unit、smoke、test 和全量门禁通过。
- 遗留：真实历史项目回放见 T-425。

### 2026-12-25 T-425
- 结论：Done。以 be6c638 的测试能力配置离线生成六个样本，逐文件核对摘要，两平台实跑升级、幂等、回滚、保留批准及本地分片汇总。集成运行 CVQMIUZYTK2PPZZRVGPCIKJD4J，lint、unit、smoke、test 和全量门禁通过。
- 遗留：远端 CI 未运行，样本固定版本仅用于测试。

### 2026-12-25 T-426
- 结论：Done。复现旧事件丢失逐条关联，验证去重、未知枚举、历史缺项、敏感信息、轮转和写入失败，检查 JSON 不变。集成运行 BZBCSEJGPGRYGKW77SY2L3SA37，lint、unit、smoke、test 和全量门禁通过。
- 遗留：已有事件缺少对应关系时保留未知。

### 2026-12-25 T-427
- 结论：Done。多路径只关联实际拒绝目标，核对未开工、范围外、批准失效及允许写入，未评估项保留未知。集成运行 JAUTRQDDQOMQH6GYGG5ML5CD4M，lint、unit、smoke、test 和全量门禁通过。
- 遗留：真实 hook 日志串联见 T-429。

### 2026-12-25 T-428
- 结论：Done。复现 lint 缺报无分类，按实际分支区分过期、损坏、违规以及任务证据、进度和联动问题，保留原判定和输出。集成运行 ZE2LXIBXLBPAZICWEE3HZUSYDE，lint、unit、smoke、test 和全量门禁通过。
- 遗留：联合事件历史回查见 T-429。

### 2026-12-25 T-429
- 结论：Done。验证 Codex hook 多路径归属、事后改范围和批准、CLI 四种 lint 与任务联动、隐私及历史计数，复跑日志轮转和失败对照。集成运行 IUHM6NI3V2HZPZPA24BPBEHCMH，lint、unit、smoke、test 和全量门禁通过。
- 遗留：缺明细的历史记录仅按旧口径统计。

### 2026-12-25 T-430
- 结论：Done。macOS arm64，2f47571 旧输入首次拒绝、修复重跑、脚本变化、输出冲突保护、拒绝事件和两平台独立检出还原通过。按原报告核对 29 + 50 + 20 + 35 共 134 例。GOFLAGS=-timeout=45m 执行 go test -count=1 ./... 和相关九包 -race 通过。集成运行 FDZAXW3TTCNMSZNCHHC3JUBBZA，lint、unit、smoke、test 和全量门禁通过。
- 遗留：AC-104 六例跳过、AC-110 七例未执行。T-401、T-410、T-431、T-432 需原生 Windows 与 WSL 共享检出证据。两平台均为本地模板重放，未触发远端 CI，未切换版本。

#### 演进复评（T-430）

以 2251bfd 为止的 200 次提交按任务聚合，共 139 个样本。五组共现均有显式依赖，无跨 Owner 对。八次 xray 均无达到阈值的文件共现对。九项质量场景通过，未发现 Open 债务。5000 文件样本的写门禁 p95 为 18.33 ms，全量检查 457 ms，50020 行 PRD 检查 61.57 ms。保持阈值与现有边界。

| 模块 | 变更 / 扇出 / 30 天拦截 | 证据与复评条件 |
|---|---|---|
| MOD-01 | 17 / 10 / 3 | cli.go 7 次。对照真实参数和升级提示，出现独立业务判定再收敛入口。 |
| MOD-02 | 75 / 11 / 18 | guided.go 6 次。lint.01 共 9 次、task.08 共 8 次，旧事件缺逐项信息，不能归因到每个文件。扇出到上限，新增依赖前复评。doc.05 计入大量回归文件，生产变化集中在 upgrade.go 和 upgrade_guidance.go，已核对 IF-092。后续设计变更再同步文档。 |
| MOD-05 | 13 / 11 / 4 | commit_06.go 3 次。扇出到上限，分类由原规则判定，无新增下游，跨规则持续共变时复查。 |
| MOD-09 | 28 / 6 / 3 | integration_resources.go 10 次。7eb3dc9 与 4a516e7 分别核实脚本入口和路径。与 MOD-02 共现 18 次，均有契约链，若摘要与输出枚举再次分歧则复评。 |
| MOD-11 | 12 / 5 / 8 | gate_test.go 5 次。三次旧 gate.write 缺明细，不能补推批准状态。if.05 确实拦截了新增导出，改用包内类型。新 hook 样本验证真实拒绝目标，持续出现未知拒绝时回查。 |
| MOD-13 | 16 / 7 / 7 | TypeScript 语言模板 6 次。五次旧 gate.write 缺当时详情。已用旧项目验证两平台升级，如模板再与 CLI 不一致则复评。 |
| MOD-14 | 11 / 0 / 9 | lang_test.go 5 次，71cd282 和 1477d17 为适配器覆盖，不据此拆分生产代码。新增生产依赖时复评。 |
| MOD-16 | 18 / 6 / 1 | integration.go 10 次，与 MOD-02 共现 12 次。3e35c33 核实移动前归属，fe2e74f 验证中断与换代。原生证据不足，T-431 后重评进程保护与分片职责。 |

逐例结果来自 .harness/reports/go.jsonl，按 integration-go.json 中运行编号和摘要核对。保留旧日志，未确认可复现的规则误报。T-432 仍须重新核对全部 147 例与最终告警。

### 2026-12-26 T-433
- 结论：Done。合入 MOD-20 audit、MOD-18 version 与 MOD-23 shell 三个叶子模块的等价代码精简，保留 IF-037、IF-051、IF-061、IF-089 锚点与签名零漂移，新增 AC-119-1 的 N1、E1、B1 集成回归校验快照、Windows 交叉构建、锁同态确定性与 400 行提交约束。集成运行 3WAUET235IRMJB3WSZOU2G36HB，lint、unit、smoke、test 和全量门禁通过。
- 遗留：其余五个底座能力精简由 T-434 至 T-439 依次按切片合入。

## 未完成

2026-12-26 会话 95dade65-36b5-49a3-8ca9-05e715b3d7fc 结束时未通过的检查（已连续阻止 3 次后放行；相关任务不能标为 Done）：

.harness/reports/go.jsonl:1 [task.08] .harness/reports/go.jsonl：.harness/reports/go.jsonl：包 github.com/donkeydluffy/harness/internal/cli 缺少终态
.harness/reports/go.jsonl:1 [task.08] .harness/reports/go.jsonl：缺失运行记录，请运行 harness check integration --lang go
.harness/reports/integration-go.json:1 [task.08] .harness/reports/integration-go.json：运行未完成或失败，请运行 harness check integration --lang go
.harness/reports/unit.json:1 [unit.02] unit 报告已过期（go）：生成报告后源码有改动；运行 harness check unit --lang go 重新生成
docs/architecture/modules/MOD-02-app.md:348 [unit.01] IF-082 没有测试名含 IF_082 且通过的单元测试
docs/tasks.md:1 [task.08] 全量检查（不含 test.02、arch.05、task.08）有 2 条失败项，Done 的任务不满足完成定义：T-315, T-317, T-318, T-319, T-320, T-321, T-322, T-324, T-325, T-326, T-327, T-328, T-329, T-330, T-331, T-332, T-333, T-334, T-335, T-336, T-337, T-338, T-339, T-340, T-341, T-342, T-343, T-344, T-345, T-346, T-347, T-348, T-349, T-350, T-351, T-352, T-353, T-354, T-355, T-356, T-357, T-358, T-359, T-360, T-361, T-362, T-363, T-364, T-365, T-366, T-367, T-368, T-369, T-370, T-371, T-372, T-373, T-374, T-375, T-376, T-377, T-378, T-379, T-380, T-381, T-382, T-383, T-384, T-385, T-386, T-387, T-388, T-389, T-390, T-391, T-392, T-393, T-394, T-395, T-396, T-397, T-398, T-399, T-400, T-402, T-403, T-404, T-405, T-406, T-407, T-408, T-409, T-411, T-412, T-413, T-414, T-415, T-416, T-417, T-418, T-419, T-420, T-421, T-422, T-423, T-424, T-425, T-426, T-427, T-428, T-429, T-430
docs/tasks.md:30 [task.08] T-315 为 Done，但这些用例没有通过的集成测试：AC-086-1/N1, AC-086-1/E1, AC-086-1/E2, AC-086-1/E3, AC-086-1/B1
docs/tasks.md:40 [task.08] T-317 为 Done，但这些用例没有通过的集成测试：AC-087-1/N1, AC-087-1/E1, AC-087-1/E2, AC-087-1/B1
docs/tasks.md:49 [task.08] T-318 为 Done，但这些用例没有通过的集成测试：AC-087-2/N1, AC-087-2/E1, AC-087-2/E2, AC-087-2/B1
docs/tasks.md:58 [task.08] T-319 为 Done，但这些用例没有通过的集成测试：AC-087-3/N1, AC-087-3/E1, AC-087-3/E2, AC-087-3/B1
docs/tasks.md:67 [task.08] T-320 为 Done，但这些用例没有通过的集成测试：AC-088-1/N1, AC-088-1/N2, AC-088-1/E1, AC-088-1/B1
docs/tasks.md:76 [task.08] T-321 为 Done，但这些用例没有通过的集成测试：AC-086-1/N1, AC-086-1/E1, AC-086-1/E2, AC-086-1/E3, AC-086-1/B1, AC-087-1/N1, AC-087-1/E1, AC-087-1/E2, AC-087-1/B1, AC-087-2/N1, AC-087-2/E1, AC-087-2/E2, AC-087-2/B1, AC-087-3/N1, AC-087-3/E1, AC-087-3/E2, AC-087-3/B1, AC-088-1/N1, AC-088-1/N2, AC-088-1/E1, AC-088-1/B1
docs/tasks.md:85 [task.08] T-322 为 Done，但这些用例没有通过的集成测试：AC-086-1/N1, AC-086-1/E1, AC-086-1/E2, AC-086-1/E3, AC-086-1/B1, AC-087-1/N1, AC-087-1/E1, AC-087-1/E2, AC-087-1/B1, AC-087-2/N1, AC-087-2/E1, AC-087-2/E2, AC-087-2/B1, AC-087-3/N1, AC-087-3/E1, AC-087-3/E2, AC-087-3/B1, AC-088-1/N1, AC-088-1/N2, AC-088-1/E1, AC-088-1/B1
docs/tasks.md:97 [task.08] T-324 为 Done，但这些用例没有通过的集成测试：AC-089-1/N1, AC-089-1/N2, AC-089-1/E1, AC-089-1/B1
docs/tasks.md:106 [task.08] T-325 为 Done，但这些用例没有通过的集成测试：AC-089-4/N1, AC-089-4/E1, AC-089-4/E2, AC-089-4/B1
docs/tasks.md:115 [task.08] T-326 为 Done，但这些用例没有通过的集成测试：AC-089-1/N1, AC-089-1/N2, AC-089-1/E1, AC-089-1/B1, AC-089-4/N1, AC-089-4/E1, AC-089-4/E2, AC-089-4/B1
docs/tasks.md:124 [task.08] T-327 为 Done，但这些用例没有通过的集成测试：AC-089-1/N1, AC-089-1/N2, AC-089-1/E1, AC-089-1/B1, AC-089-4/N1, AC-089-4/E1, AC-089-4/E2, AC-089-4/B1
docs/tasks.md:133 [task.08] T-328 为 Done，但这些用例没有通过的集成测试：AC-089-1/N1, AC-089-1/N2, AC-089-1/E1, AC-089-1/B1, AC-089-2/N1, AC-089-2/N2, AC-089-2/E1, AC-089-2/B1, AC-089-4/N1, AC-089-4/E1, AC-089-4/E2, AC-089-4/B1
docs/tasks.md:143 [task.08] T-329 为 Done，但这些用例没有通过的集成测试：AC-089-2/N1, AC-089-2/N2, AC-089-2/E1, AC-089-2/B1, AC-089-3/N1, AC-089-3/N2, AC-089-3/E1, AC-089-3/B1, AC-089-4/N1, AC-089-4/E1, AC-089-4/E2, AC-089-4/B1
docs/tasks.md:152 [task.08] T-330 为 Done，但这些用例没有通过的集成测试：AC-089-2/N1, AC-089-2/N2, AC-089-2/E1, AC-089-2/B1, AC-089-3/N1, AC-089-3/N2, AC-089-3/E1, AC-089-3/B1, AC-089-4/N1, AC-089-4/E1, AC-089-4/E2, AC-089-4/B1
docs/tasks.md:161 [task.08] T-331 为 Done，但这些用例没有通过的集成测试：AC-089-1/N1, AC-089-1/N2, AC-089-1/E1, AC-089-1/B1, AC-089-2/N1, AC-089-2/N2, AC-089-2/E1, AC-089-2/B1, AC-089-3/N1, AC-089-3/N2, AC-089-3/E1, AC-089-3/B1, AC-089-4/N1, AC-089-4/E1, AC-089-4/E2, AC-089-4/B1
docs/tasks.md:170 [task.08] T-332 为 Done，但这些用例没有通过的集成测试：AC-090-1/N1, AC-090-1/N2, AC-090-1/E1, AC-090-1/B1
docs/tasks.md:179 [task.08] T-333 为 Done，但这些用例没有通过的集成测试：AC-090-1/N1, AC-090-1/N2, AC-090-1/E1, AC-090-1/B1
docs/tasks.md:188 [task.08] T-334 为 Done，但这些用例没有通过的集成测试：AC-090-2/N1, AC-090-2/E1, AC-090-2/B1
docs/tasks.md:197 [task.08] T-335 为 Done，但这些用例没有通过的集成测试：AC-090-1/N1, AC-090-1/N2, AC-090-1/E1, AC-090-1/B1, AC-090-2/N1, AC-090-2/E1, AC-090-2/B1
docs/tasks.md:206 [task.08] T-336 为 Done，但这些用例没有通过的集成测试：AC-090-1/N1, AC-090-1/N2, AC-090-1/E1, AC-090-1/B1, AC-090-2/N1, AC-090-2/E1, AC-090-2/B1
docs/tasks.md:215 [task.08] T-337 为 Done，但这些用例没有通过的集成测试：AC-090-1/N1, AC-090-1/N2, AC-090-1/E1, AC-090-1/B1, AC-090-2/N1, AC-090-2/E1, AC-090-2/B1
docs/tasks.md:224 [task.08] T-338 为 Done，但这些用例没有通过的集成测试：AC-090-2/N1, AC-090-2/E1, AC-090-2/B1
docs/tasks.md:234 [task.08] T-339 为 Done，但这些用例没有通过的集成测试：AC-091-1/N1, AC-091-1/N2, AC-091-1/E1, AC-091-1/B1
docs/tasks.md:243 [task.08] T-340 为 Done，但这些用例没有通过的集成测试：AC-091-1/N1, AC-091-1/N2, AC-091-1/E1, AC-091-1/B1
docs/tasks.md:252 [task.08] T-341 为 Done，但这些用例没有通过的集成测试：AC-091-2/N1, AC-091-2/E1, AC-091-2/B1
docs/tasks.md:261 [task.08] T-342 为 Done，但这些用例没有通过的集成测试：AC-091-1/N1, AC-091-1/N2, AC-091-1/E1, AC-091-1/B1, AC-091-2/N1, AC-091-2/E1, AC-091-2/B1
docs/tasks.md:270 [task.08] T-343 为 Done，但这些用例没有通过的集成测试：AC-013-5/N1, AC-013-5/E1, AC-013-5/E2, AC-013-5/E3, AC-013-5/B1, AC-091-1/N1, AC-091-1/N2, AC-091-1/E1, AC-091-1/B1
docs/tasks.md:280 [task.08] T-344 为 Done，但这些用例没有通过的集成测试：AC-065-1/N1, AC-065-1/E1, AC-065-1/E2, AC-065-1/B1
docs/tasks.md:290 [task.08] T-345 为 Done，但这些用例没有通过的集成测试：AC-011-5/E1, AC-015-4/N1, AC-015-4/B1, AC-029-2/N1
docs/tasks.md:304 [task.08] T-346 为 Done，但这些用例没有通过的集成测试：AC-095-1/E1, AC-095-1/B1, AC-095-2/N1, AC-095-2/E1, AC-095-2/B1
docs/tasks.md:314 [task.08] T-347 为 Done，但这些用例没有通过的集成测试：AC-095-1/E1, AC-095-1/B1, AC-095-2/N1, AC-095-2/E1, AC-095-2/B1
docs/tasks.md:324 [task.08] T-348 为 Done，但这些用例没有通过的集成测试：AC-092-1/N1, AC-092-1/E1, AC-092-1/E2, AC-092-1/B1, AC-092-2/N1, AC-092-2/E1, AC-092-2/E2, AC-092-2/B1
docs/tasks.md:334 [task.08] T-349 为 Done，但这些用例没有通过的集成测试：AC-092-1/N1, AC-092-1/E1, AC-092-1/E2, AC-092-1/B1, AC-092-2/N1, AC-092-2/E1, AC-092-2/E2, AC-092-2/B1
docs/tasks.md:344 [task.08] T-350 为 Done，但这些用例没有通过的集成测试：AC-092-2/N1, AC-092-2/E1, AC-092-2/E2, AC-092-2/B1
docs/tasks.md:394 [task.08] T-355 为 Done，但这些用例没有通过的集成测试：AC-093-1/N1, AC-093-1/E1, AC-093-1/E2, AC-093-1/E3, AC-093-1/B1, AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:404 [task.08] T-356 为 Done，但这些用例没有通过的集成测试：AC-093-1/N1, AC-093-1/E1, AC-093-1/E2, AC-093-1/E3, AC-093-1/B1
docs/tasks.md:414 [task.08] T-357 为 Done，但这些用例没有通过的集成测试：AC-093-1/N1, AC-093-1/E1, AC-093-1/E2, AC-093-1/E3, AC-093-1/B1, AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:424 [task.08] T-358 为 Done，但这些用例没有通过的集成测试：AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:434 [task.08] T-359 为 Done，但这些用例没有通过的集成测试：AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:444 [task.08] T-360 为 Done，但这些用例没有通过的集成测试：AC-093-1/N1, AC-093-1/E1, AC-093-1/E2, AC-093-1/E3, AC-093-1/B1, AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:454 [task.08] T-361 为 Done，但这些用例没有通过的集成测试：AC-092-1/N1, AC-092-1/E1, AC-092-1/E2, AC-092-1/B1, AC-092-2/N1, AC-092-2/E1, AC-092-2/E2, AC-092-2/B1, AC-093-1/N1, AC-093-1/E1, AC-093-1/E2, AC-093-1/E3, AC-093-1/B1, AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1, AC-095-1/E1, AC-095-1/B1, AC-095-2/N1, AC-095-2/E1, AC-095-2/B1
docs/tasks.md:469 [task.08] T-362 为 Done，但这些用例没有通过的集成测试：AC-092-1/N1, AC-092-1/E1, AC-092-1/E2, AC-092-1/B1, AC-092-2/N1, AC-092-2/E1, AC-092-2/E2, AC-092-2/B1, AC-017-1/N1, AC-017-1/E1
docs/tasks.md:480 [task.08] T-363 为 Done，但这些用例没有通过的集成测试：AC-096-2/N1, AC-096-2/E1, AC-096-2/B1, AC-096-2/B2, AC-092-1/N1, AC-092-1/E1, AC-092-1/E2, AC-092-1/B1, AC-092-2/N1, AC-092-2/E1, AC-092-2/E2, AC-092-2/B1
docs/tasks.md:491 [task.08] T-364 为 Done，但这些用例没有通过的集成测试：AC-096-1/N1, AC-096-1/E2, AC-096-1/B1, AC-092-2/N1, AC-092-2/E1, AC-092-2/E2, AC-092-2/B1
docs/tasks.md:522 [task.08] T-367 为 Done，但这些用例没有通过的集成测试：AC-095-1/E1, AC-095-1/B1
docs/tasks.md:577 [task.08] T-372 为 Done，但这些用例没有通过的集成测试：AC-098-1/N1
docs/tasks.md:599 [task.08] T-374 为 Done，但这些用例没有通过的集成测试：AC-095-1/E1, AC-095-1/B1, AC-095-2/N1, AC-095-2/E1, AC-095-2/B1
docs/tasks.md:610 [task.08] T-375 为 Done，但这些用例没有通过的集成测试：AC-095-1/E1, AC-095-1/B1, AC-095-2/N1, AC-095-2/E1, AC-095-2/B1
docs/tasks.md:621 [task.08] T-376 为 Done，但这些用例没有通过的集成测试：AC-099-1/E1, AC-099-1/E2, AC-099-1/B1, AC-095-1/E1, AC-095-1/B1
docs/tasks.md:642 [task.08] T-378 为 Done，但这些用例没有通过的集成测试：AC-093-1/N1, AC-093-1/E1, AC-093-1/E2, AC-093-1/E3, AC-093-1/B1
docs/tasks.md:652 [task.08] T-379 为 Done，但这些用例没有通过的集成测试：AC-093-1/N1, AC-093-1/E1, AC-093-1/E2, AC-093-1/E3, AC-093-1/B1
docs/tasks.md:662 [task.08] T-380 为 Done，但这些用例没有通过的集成测试：AC-097-1/N1, AC-097-1/E1, AC-097-1/E2, AC-097-1/B1, AC-093-1/N1, AC-093-1/E1, AC-093-1/E2, AC-093-1/E3, AC-093-1/B1
docs/tasks.md:672 [task.08] T-381 为 Done，但这些用例没有通过的集成测试：AC-093-1/N1, AC-093-1/E1, AC-093-1/E2, AC-093-1/E3, AC-093-1/B1
docs/tasks.md:682 [task.08] T-382 为 Done，但这些用例没有通过的集成测试：AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:693 [task.08] T-383 为 Done，但这些用例没有通过的集成测试：AC-100-1/N1, AC-100-1/E1, AC-100-1/E2, AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:704 [task.08] T-384 为 Done，但这些用例没有通过的集成测试：AC-100-2/N1, AC-100-2/E1, AC-100-2/B1, AC-093-1/N1, AC-093-1/E1, AC-093-1/E2, AC-093-1/E3, AC-093-1/B1
docs/tasks.md:715 [task.08] T-385 为 Done，但这些用例没有通过的集成测试：AC-093-1/N1, AC-093-1/E1, AC-093-1/E2, AC-093-1/E3, AC-093-1/B1
docs/tasks.md:726 [task.08] T-386 为 Done，但这些用例没有通过的集成测试：AC-097-2/N1, AC-097-2/E1, AC-097-2/B1, AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:737 [task.08] T-387 为 Done，但这些用例没有通过的集成测试：AC-100-3/N1, AC-100-3/E1, AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:748 [task.08] T-388 为 Done，但这些用例没有通过的集成测试：AC-100-4/N1, AC-100-4/E1, AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:759 [task.08] T-389 为 Done，但这些用例没有通过的集成测试：AC-051-1/N1, AC-051-1/N2, AC-051-1/E1, AC-051-2/N1, AC-051-2/E1, AC-051-2/B1, AC-051-2/B2, AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:769 [task.08] T-390 为 Done，但这些用例没有通过的集成测试：AC-051-2/N1, AC-051-2/E1, AC-051-2/B1, AC-051-2/B2, AC-091-2/N1, AC-091-2/E1, AC-091-2/B1
docs/tasks.md:780 [task.08] T-391 为 Done，但这些用例没有通过的集成测试：AC-102-2/N1, AC-102-2/E1, AC-102-2/B1, AC-051-2/N1, AC-051-2/E1, AC-051-2/B1, AC-051-2/B2
docs/tasks.md:791 [task.08] T-392 为 Done，但这些用例没有通过的集成测试：AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1, AC-061-4/N1, AC-061-4/N2, AC-061-4/B1
docs/tasks.md:802 [task.08] T-393 为 Done，但这些用例没有通过的集成测试：AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1, AC-061-4/N1, AC-061-4/N2, AC-061-4/B1
docs/tasks.md:813 [task.08] T-394 为 Done，但这些用例没有通过的集成测试：AC-102-1/N1, AC-102-1/E1, AC-102-1/B1
docs/tasks.md:823 [task.08] T-395 为 Done，但这些用例没有通过的集成测试：AC-096-1/N1, AC-096-1/E2, AC-096-1/B1, AC-096-2/N1, AC-096-2/E1, AC-096-2/B1, AC-096-2/B2, AC-097-1/N1, AC-097-1/E1, AC-097-1/E2, AC-097-1/B1, AC-097-2/N1, AC-097-2/E1, AC-097-2/B1, AC-098-1/N1, AC-099-1/E1, AC-099-1/E2, AC-099-1/B1, AC-100-1/N1, AC-100-1/E1, AC-100-1/E2, AC-100-2/N1, AC-100-2/E1, AC-100-2/B1, AC-100-3/N1, AC-100-3/E1, AC-100-4/N1, AC-100-4/E1, AC-102-1/N1, AC-102-1/E1, AC-102-1/B1, AC-102-2/N1, AC-102-2/E1, AC-102-2/B1
docs/tasks.md:836 [task.08] T-396 为 Done，但这些用例没有通过的集成测试：AC-097-1/N1, AC-097-1/E1, AC-097-1/E2, AC-097-1/B1
docs/tasks.md:847 [task.08] T-397 为 Done，但这些用例没有通过的集成测试：AC-103-2/N1, AC-103-2/E1, AC-103-2/E2, AC-103-2/B1, AC-097-1/N1, AC-097-1/E1, AC-097-1/E2, AC-097-1/B1
docs/tasks.md:858 [task.08] T-398 为 Done，但这些用例没有通过的集成测试：AC-103-2/N1, AC-103-2/E1, AC-103-2/E2, AC-103-2/B1, AC-093-2/N1, AC-093-2/E1, AC-093-2/E2, AC-093-2/B1
docs/tasks.md:869 [task.08] T-399 为 Done，但这些用例没有通过的集成测试：AC-097-2/N1, AC-097-2/E1, AC-097-2/B1
docs/tasks.md:880 [task.08] T-400 为 Done，但这些用例没有通过的集成测试：AC-097-2/N1, AC-097-2/E1, AC-097-2/B1
docs/tasks.md:903 [task.08] T-402 为 Done，但这些用例没有通过的集成测试：AC-100-2/N1, AC-100-2/E1, AC-100-2/B1
docs/tasks.md:914 [task.08] T-403 为 Done，但这些用例没有通过的集成测试：AC-105-1/N1, AC-105-1/E1, AC-105-1/B1, AC-100-2/N1, AC-100-2/E1, AC-100-2/B1
docs/tasks.md:925 [task.08] T-404 为 Done，但这些用例没有通过的集成测试：AC-102-1/N1, AC-102-1/E1, AC-102-1/B1
docs/tasks.md:936 [task.08] T-405 为 Done，但这些用例没有通过的集成测试：AC-105-2/N1, AC-105-2/E1, AC-105-2/B1, AC-102-1/N1, AC-102-1/E1, AC-102-1/B1
docs/tasks.md:946 [task.08] T-406 为 Done，但这些用例没有通过的集成测试：AC-102-1/N1, AC-102-1/E1, AC-102-1/B1
docs/tasks.md:957 [task.08] T-407 为 Done，但这些用例没有通过的集成测试：AC-106-1/N1, AC-106-1/E1, AC-106-1/B1
docs/tasks.md:967 [task.08] T-408 为 Done，但这些用例没有通过的集成测试：AC-106-1/N1, AC-106-1/E1, AC-106-1/B1, AC-061-4/N1, AC-061-4/N2, AC-061-4/B1
docs/tasks.md:978 [task.08] T-409 为 Done，但这些用例没有通过的集成测试：AC-106-2/N1, AC-106-2/E1, AC-106-2/B1
docs/tasks.md:1007 [task.08] T-411 为 Done，但这些用例没有通过的集成测试：AC-097-1/N1, AC-097-1/E1, AC-097-1/E2, AC-097-1/B1
docs/tasks.md:1103 [task.08] T-420 为 Done，但这些用例没有通过的集成测试：AC-097-2/N1, AC-097-2/E1, AC-097-2/B1
docs/tasks.md:1114 [task.08] T-421 为 Done，但这些用例没有通过的集成测试：AC-097-2/N1, AC-097-2/E1, AC-097-2/B1
docs/tasks.md:1125 [task.08] T-422 为 Done，但这些用例没有通过的集成测试：AC-097-2/N1, AC-097-2/E1, AC-097-2/B1
docs/tasks.md:1147 [task.08] T-424 为 Done，但这些用例没有通过的集成测试：AC-091-2/N1, AC-091-2/E1, AC-091-2/B1
docs/tasks.md:1167 [task.08] T-426 为 Done，但这些用例没有通过的集成测试：AC-028-2/N1, AC-028-2/E1, AC-028-2/B1, AC-028-2/B2, AC-028-3/N1, AC-028-3/N2, AC-028-3/B1, AC-028-3/B2
docs/tasks.md:1178 [task.08] T-427 为 Done，但这些用例没有通过的集成测试：AC-047-4/N1, AC-047-4/E1, AC-047-4/E2, AC-047-4/E3, AC-028-2/N1, AC-028-2/E1, AC-028-2/B1, AC-028-2/B2
docs/tasks.md:1189 [task.08] T-428 为 Done，但这些用例没有通过的集成测试：AC-014-5/N1, AC-014-5/E1, AC-014-5/E2, AC-014-5/B1, AC-039-1/N1, AC-039-1/E1, AC-039-1/B1, AC-039-1/B2, AC-039-2/N1, AC-039-2/E1
