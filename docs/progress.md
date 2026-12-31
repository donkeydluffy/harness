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

### 2026-12-26 T-434
- 结论：Done。分两笔不超过 400 行的提交合入 MOD-07 vcs 模块（history.go、task_archive.go、vcs.go）的等价精简，保持 IF-007、IF-060、IF-070 锚点与签名不变，演进历史滑动窗口、归档任务加载与模块单元测试覆盖率全部通过。集成运行 TARJGKYPGEAO7N63EZSZZDIKU4，lint、unit、smoke、test 和全量门禁通过。
- 遗留：MOD-03 model 等其余四个底座能力精简由 T-435 至 T-439 继续合入。

### 2026-12-26 T-435
- 结论：Done。分两笔不超过 400 行的提交合入 MOD-03 model 模块（export.go、model.go）的等价精简，保持 IF-001、IF-002、IF-050 锚点与签名不变，PRD、架构、领域事件、ADR、任务、技术债与进度实体行号定位、表格解析、离线契约导出确定性及核心模块 90% 覆盖率阈值全部通过。集成运行 QQI7URK5TVEQMKXJ4RXP56YKLX，lint、unit、smoke、test 和全量门禁通过。
- 遗留：MOD-06 lock、MOD-21 design、MOD-22 tokenfmt 与 MOD-17 custom 四个底座能力精简由 T-436 至 T-439 继续合入。

### 2026-12-26 T-436
- 结论：Done。分五笔不超过 400 行的提交合入 MOD-06 lock 模块（metadata.go、baseline.go、manifest.go、lock.go、filelock_unix.go、filelock_windows.go、textstore.go、approval_view.go、journal.go、approval.go、approval_tx.go）的等价精简，保持 IF-005、IF-006、IF-074、IF-081、IF-088、IF-098、IF-099 锚点与签名不变，v1/v2/v3 锁同态字节确定性、跨平台文件锁互斥、半写入事务恢复、只读视图一致性及核心模块 90% 覆盖率阈值全部通过。集成运行 QYW6QCKC7L63ZAI3ZSD7VURUFY，lint、unit、smoke、test 和全量门禁通过。
- 遗留：MOD-21 design、MOD-22 tokenfmt 与 MOD-17 custom 三个底座能力精简由 T-437 至 T-439 继续合入。

### 2026-12-27 T-437
- 结论：Done。分四笔不超过 400 行的提交合入 MOD-21 design 模块（design.go、contrast.go、scan.go、scanner.go）的等价精简，收敛 DTCG token 解析、颜色与阴影值规范化、WCAG 2.2 对比度计算以及 Web 与四类原生界面规范外样式扫描器，保持 IF-053、IF-054、IF-055 锚点与签名零漂移，核心模块覆盖率与 UI 规则样本全部通过。集成运行 U7R6MRLMOMAIUTOVCOKNDXDBCF，lint、unit、smoke、test 和全量门禁通过。
- 遗留：MOD-22 tokenfmt 与 MOD-17 custom 两个底座能力精简由 T-438、T-439 继续合入。

### 2026-12-28 T-438
- 结论：Done。分三笔不超过 400 行的提交合入 MOD-22 tokenfmt 模块（tokenfmt.go、registry.go、css.go、tailwind.go、native/values.go、compose.go、xaml.go、swift.go）的等价精简，提取原生平台颜色与尺寸公共转换辅助，保持 IF-056 签名与 EXT-05 注册边界不变，明暗主题生成字节与 91.1% 模块覆盖率全部通过。集成运行 RTZPFNUGTMQ3M6RNOZA6XYIV5Q，lint、unit、smoke、test 和全量门禁通过。
- 遗留：最后一个底座能力精简（MOD-17 custom）及底座契约验收汇总由 T-439 完成。

### 2026-12-28 T-439
- 结论：Done。分两笔不超过 400 行的提交合入 MOD-17 custom 模块（command.go、custom.go）的等价精简，并在 foundation_simplification_integration_test.go 汇总验收全部六个精简底座能力（audit/version/shell、vcs、model、lock、design/tokenfmt 五端确定性生成、custom 声明式与外部命令规则自检）、接口快照零漂移、Windows 交叉构建、锁同态确定性与提交粒度门禁。集成运行 Q2DDWEDAV4P2NPUFWENSG4VZ3H，lint、unit、smoke、test 和全量门禁通过。
- 遗留：第一阶段六个底座能力精简全部完成，接下来按序进入第二阶段路线图修复（T-440 起先收敛默认测试耗时预算）。

### 2026-12-28 T-440
- 结论：Done。在同快照内缓存复用了 harness 测试二进制构建（编译失败或参数错误立即失败，不静默回退陈旧二进制）、升级/报告只读模板与标准语言报告，纯规则 checkJSON 改走进程内 app.Check，复用 TestWait 源码目录并为 20+ 个独立临时目录高耗时集成测试文件补齐 t.Parallel() 与命令级环境变量隔离，新增 test_budget_integration_test.go 覆盖 AC-116-2/N1、E1、B1。在 unset GOFLAGS 无超时覆盖的干净默认条件下实测：harness check integration 耗时 6m11.11s（原 13m16s，runId ZCAK54CG4LGVP562RLJJEURV6G）、harness check lint 1.55s、harness check unit 9m17.17s，smoke、test 与全量 99 条规则均 0 条违规。
- 遗留：接下来按序推进 T-441（跨进程与 Windows 恢复测试的独立完成信号与分项故障注入）。

### 2026-12-28 T-441
- 结论：Done。在 internal/toolrun/integration_guard.go 与 integration_job_windows.go 抽出独立的 runManagedTree 状态机，将作业关联失败、进程等待失败与进程树清空查询失败拆为独立故障注入分支并在 integration_guard_test.go 逐项验证；修正 process_handoff_integration_test.go 中 attemptHandoff 释放旧叶进程后必须等待独立完成信号 leaf-done（或确认已终止叶进程未复活写出）才放行恢复空跑，新增 verifyRecoveredRound 与 TestProcessHandoff_AC_116_1_N1_AC_116_1_E1_AC_116_1_B1 验证混入旧写入者输出或旧运行编号必失败以及 Windows 目标交叉编译，并保留原生 Windows 前置阻断。默认无 GOFLAGS 集成运行 LT74NU5N3D2EGCQUDAJLOP2R7I（6m27s）、lint、unit（9m12s）、smoke 与全量检查均 0 违规。
- 遗留：原生 Windows 与 WSL 共享检出实测仍归 T-401/T-431 保留前置阻断；下一步按序推进 T-442（兼容 Bash 无参长选项与 Python 附着警告参数）。

### 2026-12-28 T-442
- 结论：Done。在 internal/workspace/integration_runner.go 放行 Bash 明确的无参长选项（--noprofile、--norc、--posix、--login、--restricted、--verbose、--noediting）并逐位解析 Python 附着与分立参数（-W...、-X...、--check-hash-based-pycs=... 及安全无参短选项），同时对未知带参选项、动态 -c/-m 参数与缺失脚本路径维持运行前阻断。补齐 integration_script_test.go 单测与 interpreter_options_integration_test.go（AC-114-3/N1、E1、B1，含同名干扰文件对照与 env/sh -c 转发）。默认无 GOFLAGS 集成运行 K5L3NJROI3SO2FF57LK76YJECC（5m37s）、lint、unit（8m04s）、smoke 与全量检查均 0 违规。
- 遗留：下一步按序推进 T-443（未加引号环境展开、只读变量失败与输入文件描述符重定向的脚本选择核对）。

### 2026-12-28 T-443
- 结论：Done。分两笔不超过 400 行的提交（Slice 1 `2b256e8` + Slice 2 集成回归）封闭脚本选择的三处盲区：在 internal/workspace/integration_runner.go 实现按 POSIX 从左到右顺序合并输入文件描述符绑定（fdState、applyRedirs、fdDeviceNum），放行可唯一确定的 3< run.sh <&3、exec 3< run.sh、/dev/fd/3 与普通输出描述符 2>&1，并对倒序 <&3 3<、重复绑定、<>、条件 exec 与复合语句输入重定向一律拒绝；在 internal/workspace/integration_resources.go 收紧 chosenScript 与 hasUnsafeUnquoted 对未加引号环境变量展开（IFS 分词与通配歧义、含进程替换/扩展通配/花括号展开）的静态校验且不回显环境值，并追踪 readonly / declare -r / typeset -r / local -r 只读变量（覆盖赋值、printf -v、for、unset、read、算术/参数赋值）在只读重赋值失败时 fail-closed 同时不误拒无关只读变量。新增 integration_script_test.go 单测与 script_rebind_edge_integration_test.go（AC-114-2/N1、E1、B1）。默认无 GOFLAGS 集成运行 E6JZGENIUCF5AEVBAP2OBIW2OH（5m59s）、lint、unit（8m47s）、smoke 与全量检查均 0 违规。
- 遗留：下一步按序推进 T-444（受影响脚本命令升级至 scripts-v2 摘要域并完成真实旧版历史回归）。

### 2026-12-28 T-444
- 结论：Done。在 internal/workspace/integration_inputs.go 将受脚本选择与重绑规则影响的命令摘要域从 `\x00scripts-v1\x00` 升级至 `\x00scripts-v2\x00`（未含脚本选择的普通测试命令保持原摘要算法兼容）。固化真实旧版 `f334515` 生成的 `scripts-v1` 离线样本（internal/app/testdata/evidence264/f334515-{rebind,wrapped,ordinary}.json），补齐 TestScriptsV2DigestDomain_IF_096 单测与 historical_scripts_v2_integration_test.go（AC-114-1/N1、E1、B1）：验证脚本字节未变时旧版 scripts-v1 重绑与包装样本在首次本地 test.02、task.08、全量检查及独立检出 check collect 均被拒绝且不可通过清空/改写摘要绕过，普通测试命令历史证据继续有效，重跑受影响命令后生成 scripts-v2 摘要并完成独立检出汇总与全量验收。默认无 GOFLAGS 集成运行 IUAFWGWU3NFIYEN56N6Z3C4YXB（5m59s）、lint、unit（8m46s）、smoke 与全量检查均 0 违规。
- 遗留：下一步按序推进 T-445（拦截强制覆盖重定向绕行与缺失目录前缀折叠路径）。

### 2026-12-28 T-445
- 结论：Done。在 internal/workspace/integration_outputs.go 将强制覆盖重定向 `>|`（syntax.ClbOut）及读写重定向 `<>`（syntax.RdrInOut）纳入输出预检，直接调用与 env sh -c 内层均按真实路径校验；在 internal/workspace/integration_paths.go 的 checkedPath 中追踪 missing 状态，一旦经过尚不存在的目录前缀即拒绝后续 `..` 折叠，同时保留已存在普通子目录经 `..` 指向合法仓内报告及合法 `>|` 输出。新增 integration_test.go 单测与 clobber_and_prefix_path_integration_test.go（AC-115-1/N1、E1、B1），验证非法路径启动前即拒绝且无启动哨兵、仓内外原件与备份字节不变。默认无 GOFLAGS 集成运行 36P55Q7AFXZV3A2A6TBK5463WJ（6m06s）、lint、unit（8m46s）、smoke 与全量检查均 0 违规。
- 遗留：下一步按序推进 T-446（保护跨语言大小写输入别名与新建未来输出不侵占 Go testdata / go:embed 资源范围）。

### 2026-12-28 T-446
- 结论：Done。分两笔不超过 400 行的提交（Slice 1 `fe4e63d` + Slice 2 集成回归）落地跨语言大小写输入别名与未来新建输出资源范围保护：在 internal/workspace/integration_paths.go 实现只读卷大小写等价探测（dirCaseInsensitive，通过现有条目的 Lstat+os.SameFile 判定实际文件系统大小写敏感性，避免硬编码 OS 误伤大小写敏感卷）；在 internal/workspace/integration_resources.go 与 integration_inputs.go 统一提取 Go 包 testdata 目录范围与 //go:embed 指令范围（embedScope/matchesEmbedScope/inGoTestdataScope），并在 internal/workspace/integration_outputs.go 的 reportOwnersFold 中按卷等价语义统一校验已存在输入、os.SameFile 同对象及尚不存在的未来输出目标，覆盖本地执行、分片暂存与独立检出 check collect。补齐 integration_resources_test.go 的 ci=true/false 双模式单测与 case_alias_and_future_output_integration_test.go（AC-115-2/N1、E1、B1）。默认无 GOFLAGS 集成运行 RE5RUBRPKZEN4EGTJTOW76ZF3S（6m20s）、lint、unit（9m00s）、smoke 与全量检查均 0 违规。
- 遗留：下一步按序推进 T-447（在分片汇总落盘前整组校验目标与祖先目录等价冲突以保证零写入）。

### 2026-12-28 T-447
- 结论：Done。在 internal/toolrun/integration_shard.go 补齐 shardPath 的非目录祖先检查、只读卷大小写等价探测（collectCaseInsensitive）与落盘前整组预检函数 validateCollectTargets（先按排序顺序完成全部目标与祖先目录的 shardPath、磁盘冲突、重复目标与文件—父目录大小写等价冲突核查，通过后再按确定顺序排他写入），并在 internal/workspace/integration_paths.go 的 checkReportNamesFold 同步加入文件—父目录等价冲突校验。新增 collect_parent_conflict_integration_test.go（AC-115-3/N1、E1、B1），验证精确与大小写别名父子冲突、末片已有符号链接/普通文件祖先冲突在正反顺序下均保持目标工作区零文件零记录落盘且既有文件、备份与分片副本字节不变。默认无 GOFLAGS 集成运行 RBYBN5UBYYAKOKAYIZGMCAYSZ2（6m05s）、lint、unit（8m48s）、smoke 与全量检查均 0 违规。
- 遗留：下一步按序推进 T-448（隔离 BSD sed 非路径参数并防止敏感替换文本进入拒绝日志）。

### 2026-12-28 T-448
- 结论：Done。分两笔不超过 400 行的提交（Slice 1 门禁解析与私有明细 + Slice 2 事件目标防卫与回归）隔离 BSD `sed` 备份后缀与替换表达式，防止敏感替换文本泄漏至拒绝日志：在 internal/gate/command.go 基于 shell AST 词模型（`parseSedWord`/`sedTargets`/`writeTargetsWords`）精确区分 BSD `sed -i ''`/`.bak`/`bak` 独立后缀、附着 `-i''`/`-i.bak`、组合短选项（`-Ei`/`-ni`）、含通配符正则脚本（`s/a.*/.../g`）、`-e`/`-f`/`--expression`/`--file`/`-l` 及 `--`，对动态/未知选项或替换式形态操作数保持原有拒绝判定与退出码同时将 `denialDetail.Target` 置空（未知）；在 internal/gate/gate.go 与 internal/cli/events.go 为经静态确认的 `gate.protect`/`gate.write` 目标记录规范化相对路径；在 internal/metrics/denial.go 增加 `looksLikeSedExpr` 纵深防御（不扩大 MOD-11/MOD-19 公开导出面）。补齐 command_test.go、denial_test.go 与 sed_denial_privacy_integration_test.go（AC-117-1/N1、E1、B1），验证当前日志与 10 MB 轮转后日志均不含敏感哨兵。默认无 GOFLAGS 集成运行 S6W7Z5SK35KWZ2STAZBU46RWFO（5m52s）、lint、unit（8m24s，MOD-11 覆盖率达标 >= 90%）、smoke 与全量检查均 0 违规。
- 遗留：下一步按序推进 T-449（保留多份损坏分语言 lint 报告的逐份归属并区分联动阻断）。

### 2026-12-28 T-449
- 结论：Done。在 internal/rules/builtin/lint_01.go 修正多语言分语言 lint 报告损坏、缺失与过期的归属逻辑：将 `s.LangLintErr` 违规文件路径改为各语言实际报告路径 `filepath.ToSlash(testreport.LintPath("", name))`（替代硬编码 `.harness/reports/lint.json`），不再因部分语言报告损坏提前中断其余启用语言的 `s.LintView()` 缺口与问题检查（跳过已报 `lint_invalid` 的同语言避免重复报 `lint_missing`），并为多语言/`OnlyLang`/分语言报告模式下的 `gapViolation` 填入对应 `.harness/reports/lint-<lang>.json`（保持单语言默认 `lint.json` 兼容 `AC-113-1`）。新增 lint_01_test.go 与 lint_multi_attribution_integration_test.go（AC-117-2/N1、E1、B1），验证双份同时损坏、单份损坏叠加他语言缺失/过期与 `task.08` 联动阻断时逐份保留各语言路径明细与任务联动明细，外层事件仍按单次检查计数 1 次。默认无 GOFLAGS 集成运行 F4BXEKJOZK33YAUF7LDGPHGBGQ（5m41s）、lint、unit（8m15s）、smoke 与全量检查均 0 违规。
- 遗留：下一步按序推进 T-450（统一事件日志写入、流式读取与轮转的万级路径单行容量）。

### 2026-12-28 T-450
- 结论：Done。在 internal/metrics/metrics.go 统一事件日志单行容量上限 `maxEventBytes = MaxSize`（10 MiB，保持 MOD-19 公开导出面不变）：`Append` 在打开、轮转与写入前校验单行字节上限，超限时直接返回错误且不破坏既有日志；`Read` 用基于 `bufio.NewReaderSize(f, 64*1024)` 的流式 `readEventLine` 取代 1 MiB 固定 `bufio.Scanner`，完整支持万级路径单次拒绝事件在当前日志与 10 MB 轮转旧日志 `.harness/events.1.jsonl` 中的流式解析，同时安全跳过异常超限行而不中断后续统计。新增 events_test.go 单测与 large_event_capacity_integration_test.go（AC-117-3/N1、E1、B1），验证含 10,000 条路径的大事件与历史无明细旧事件混合及轮转后 `Read`/`stats`/`stats --evolution`/`stats --modules` 均完整解析且恒计为 1 次拦截，磁盘不可写或超限大补丁拒写时不改变门禁判定与退出码。默认无 GOFLAGS 集成运行 GBZ3VSSVA7BYZNHAFC5Y5DPRV7（6m04s）、lint、unit（9m04s）、smoke 与全量检查均 0 违规。
- 遗留：下一步按序推进 T-451（检出分片变量用途交换、步骤倒置与正文矛盾并兼容等义改写）。

### 2026-12-28 T-451
- 结论：Done。分两笔不超过 400 行的提交深化升级指引与汇总契约语义校验（不扩大 MOD-02 公开导出面）：在 internal/app/upgrade_guidance.go 扩展 `guidanceTopics`，新增按子句与双变量共现判定 `HARNESS_SHARD_ID` / `HARNESS_SHARD_ROOT` 角色绑定及用途互换的 `checkShardVarRoles`、聚焦 `### 多语言 CI 汇总` 章节校验分片产出/上传 → `harness check collect` → `harness check smoke` → 独立 `harness check` 先后偏序的 `checkStepOrder`，以及检出 `collect --lang`、`check --lang ... collect` 等禁用命令与正文/重跑示例自相矛盾且兼容等义中文改写的 `checkCollectConstraints`；同步在 internal/app/collect_contract_integration_test.go 对齐一致性校验，新增 upgrade_semantic_integration_test.go（AC-118-1/N1、E1、B1）验证等义改写/单语言/产品模式不误报、8 类语义破坏在 `--dry-run` 与正式 `upgrade` 均定位来源路径与差异主题，以及真实历史样本 `upgrade263/projects.json.gz` 升级保留用户定制字节、既有批准、幂等升级与回退。默认无 GOFLAGS 集成运行 MAHUECYKAYZ6Q4YPNC665MCR7K（6m17s）、lint、unit（9m17s）、smoke 与全量检查均 0 违规。
- 遗留：下一步按序推进 T-452（串联 Release 26.4 非原生回归、私有诊断边界校验与演进告警复评）。

### 2026-12-28 T-452
- 结论：Done。新增 internal/app/release264_integration_test.go（`TestRelease264_AC_118_2_N1_AC_118_2_E1_AC_118_2_B1` 与 `TestRelease264Workflow`），完成 AC-118-2 私有诊断边界/设计同步/200 提交演进复评与 Release 26.4 非原生端到端串联验证：（1）AST 与 Exporter 证明 `internal/gate/gate.go` 中 `denialDetail` 保持包内私有且 `Decision.Detail` 为 `*denialDetail` 并带 `json:"-"`，MOD-11/MOD-02/FLOW-49/FLOW-50/formats.md 已实质对齐，未登记导出 `DenialDetail` 或篡改锚定签名被 `if.05`/`if.02`/`if.03` 阻断；隔离仓库复验 `doc.05` 实质同步设计后告警即消；（2）端到端串联 `f334515-rebind.json` `scripts-v1` 阻断→重跑 `scripts-v2`→干净检出 `check collect`、`>|` 符号链接越界与缺失前缀折叠零哨兵拒跑、BSD `sed` 敏感替换文本零泄漏与万级路径事件读取、多语言 `HARNESS_SHARD_ID`/`HARNESS_SHARD_ROOT` 互换升级预演检出以及仓库接口快照零漂移；（3）同口径 200 提交窗口（维度 `task`，有效样本 135，0 隐性耦合，0 跨 Owner 耦合，8 模块 `--xray` 均无达阈值文件共现对，9/9 质量场景 `pass`，0 Open 债务，未调高 `maxFanOut=11`/`staleCommits=10` 且未清空 `.harness/events.jsonl`）复评 8 项热点：MOD-01（17/FanOut 10/拦截 3，维持 CLI 边界）、MOD-02（86/FanOut 11/拦截 21，未增依赖，热点主要为新增集成测试，新增依赖前复评）、MOD-05（13/FanOut 11/拦截 4，未增依赖，已在 `lint_01.go` 源头修正归因）、MOD-09（33/FanOut 6/拦截 3，已统一脚本与路径预检，出现稳定独立文件簇再评估拆分）、MOD-11（11/FanOut 5/拦截 8，已修复 `sed` 目标误识别与隐私边界）、MOD-13（13/FanOut 7/拦截 7，维持模板边界）、MOD-14（变更降至 6 < 8，已自动退出 `evo.02` 告警，FanOut 0）、MOD-16（20/FanOut 6/拦截 1，已补齐整组原子预检与进程状态机，原生验收后复评）；（4）逐例核对 `.harness/reports/go.jsonl`（默认 `unset GOFLAGS` 集成运行 `AYCK5N5DILHT55TQYXCMMFYH4Z`，耗时 `6m38.45s` <= 10m；`lint` 0 违规；`unit` `9m17.29s` 0 违规；`smoke` 0 违规；全量 99 规则 0 违规）：原四批 147 例基线 134 通过/0 失败/6 跳过（T-401 原生 Windows AC-104）/7 未执行（T-431 原生 Windows+WSL AC-110），Release 26.4 新增 14 条 AC 共 42 例 42/42 全部通过，总计 189 例中 176 通过、0 失败；保持 `Current-Release: 26`、T-401 `Blocked` 与 T-410/T-431/T-432 `Todo`。
- 遗留：原生 Windows（T-401）与 Windows+WSL 共享检出（T-431）及收尾任务（T-410/T-432）保留前置阻断；因阶段 2 同步设计（`fa271a5`）之后 T-433..T-452 陆续新增了 17+ 个集成测试提交及 T-436 的 11 笔 lock 精简切片提交，MOD-02-app.md 与 MOD-06-lock.md 的 `doc.05` 计数再次超过 10（属提示性告警，0 违规），如需清零可另行提交说明性文档同步并由人工 `harness approve`；下一步对 `aad1744^..HEAD` 执行独立子代理只读评审与最终复验。

### 2026-12-28 T-453
- 结论：Done。修复独立评审复现的三项脚本与路径边界问题：在 internal/workspace/integration_runner.go 的 `applyRedirs` 中对任意非输入重定向目标描述符统一清除旧绑定并置模糊，封堵 `3>&4`/`3>&-` 复制或关闭绕过输入 FD 绑定的漏洞；从 `bashNoArgLong` 移除会读取仓外 profile 的 `--login`；在 internal/workspace/integration_resources.go 为 `*syntax.LetClause` 与 `let` 补齐只读变量修改阻断，并在 internal/workspace/integration_paths.go 删除无调用方的旧 `checkReportNames`；在 integration_script_test.go、script_rebind_edge_integration_test.go 与 interpreter_options_integration_test.go 补齐失败先复现再转绿的回归用例。默认无 GOFLAGS 集成运行 4OHTVUNEEONBMZCD3SBLJCQLN5（5m45s）、lint、unit（8m51s）、smoke 与全量检查均 0 违规。
- 遗留：继续按序执行 T-454（收紧 BSD sed 裸后缀与非替换命令的隐私目标判定）与 T-455。

### 2026-12-28 T-454
- 结论：Done。在 internal/gate/command.go 的 `sedTargets` 中新增 `hasAmbiguousBSDExt`，当 BSD `sed -i` 后接不含路径分隔符的非选项裸词且其后仍有至少 1 个非选项操作数（无 `-e`/`-f` 时至少 2 个，含无脚本/非 `s`/`y` 编辑命令场景如 `sed -i bak '1cSECRET' other/b.go`、`sed -i bak '1cSECRET'`、`-e '1d' -i bak other/b.go`）时将目标置为 `uncertain = true`（不跳过该词，避免 GNU 多文件命令 `sed -i '1d' other/b.go src/a.go` 放行），保持原拒绝结论与退出码并令 `denialDetail.Target` 维持空值（未知）且事件 `Files` 为空；在 internal/gate/command_test.go 与 internal/app/sed_denial_privacy_integration_test.go 补齐先复现泄漏再转绿的单测与集成回归。`go test -race -cover ./internal/gate` 与 `TestSedDenialPrivacy` 均通过，默认无 GOFLAGS 集成运行 LVJZRIG7TEUPRQFX5ZKTN66GXX（6m00s）、lint、unit（9m01s）、smoke 与全量检查均 0 违规。
- 遗留：继续按序执行最后一项收尾修复任务 T-455（消除并行测试缓存与锁竞争并补强升级指引语义边界）。

### 2026-12-29 T-455
- 结论：Done。修复独立评审与全量实跑暴露的测试并发竞争与升级指引语义边界问题：（1）在 internal/app/version_integration_test.go 的 `buildInErr` 中改用同目录 `os.CreateTemp(..., ".build-*.tmp")` 独立临时产物路径，消除并发冷构建竞争同一 `.tmp` 文件；（2）在 internal/app/upgrade_fixtures_test.go（`materializeUpgradeFixture`）与 internal/app/evidence_integration_test.go（`reportProject`）将互斥锁保护区收口为 `defer Unlock()` 闭包，杜绝辅助函数 `t.Fatal` 导致并行测试死锁；（3）移除 internal/app/approval_recovery_integration_test.go 的 `t.Parallel()` 消除 `upgradePostCheckHook` 全局数据竞争与进程 `flock` 继承偶现 `批准事务忙`，并将 internal/app/dependency_integration_test.go `checkReady` 的 `wait-approve` 超时由 `100ms` 放宽至 `2s` 消除高并发超时偶现；（4）在 internal/app/upgrade_guidance.go 修正 `checkShardVarRoles` 对同子句前置定语双变量（如 `使用流水线标识 HARNESS_SHARD_ID 和暂存根目录 HARNESS_SHARD_ROOT`）的分段误报，并在 `checkStepOrder` 新增 `checkFencedStepOrder` 与 `p < idxSmoke` 约束以拦截代码块内及 `smoke` 之前的步骤倒置；同步对齐 internal/app/collect_contract_integration_test.go 的变量分段与占位符交换变异，并在 internal/app/upgrade_semantic_integration_test.go 补齐先复现再转绿的 N1/E1 回归。定向 `-race`（35s）、默认无 GOFLAGS 一次通过集成运行 QIII2FMC2B3KJXXFLTPNEZ3YIZ（6m09s，0 偶发失败）、lint、unit（8m50s）、smoke 与全量检查均 0 违规。
- 遗留：T-453..T-455 独立评审修复全部闭环；保留原生 Windows 前置阻断（T-401/T-431）及收尾任务（T-410/T-432），`MOD-02-app.md` 与 `MOD-06-lock.md` 两条 `doc.05` 提示性告警可按需另行同步。

### 2026-12-29 T-456
- 结论：Done。修复二次独立评审在 T-453 及相邻路径定位的全部脚本选择绕过问题：（1）在 internal/workspace/integration_runner.go 新增 `normalizeFD`、`invalidateFD`、`invalidateAllFDs` 统一规范化前导零 FD（如 `03>&4`、`00<`、`/dev/fd/03`），在 `applyRedirs` 中对移动并关闭源描述符（`4<&0-`/`4>&3-`）同步失效源 FD、对动态 dup 目标与命名变量关闭（`{fd}>&-`）保守失效全部已知 FD、对 `&>`/`&>>` 同步失效 fd 2；（2）新增 `shellShortOptions` 白名单收紧 `sh`/`bash` 短选项（阻断 `-l`、`-i`、`-n`、`-D` 及 `+c`/`+s` 与 `-o noexec`），保留 `-e`/`-u`/`-r` 等合法选项与普通重定向兼容；（3）在 internal/workspace/integration_resources.go 为经 `builtin` 转发的 `readonly`/`declare`/`typeset`/`local`/`export`（含 `+r` 解除只读尝试）与 `mapfile`（含默认 `MAPFILE` 与带参选项）补齐只读变量修改阻断；（4）在 integration_script_test.go、script_rebind_edge_integration_test.go 与 interpreter_options_integration_test.go 先以 26 条反例复现放行再转绿。`go test -race ./internal/workspace`、默认无 GOFLAGS 全量集成运行 JO243TJXZCXRMLJ63OWQFLR7CQ（6m9s ≤ 10m）、lint、unit（8m34s）、smoke 与全量检查均 0 违规。
- 遗留：继续按序执行 T-457（封堵 `sed -i ... --` 门禁绕过并消除 BSD `sed` 含分隔符脚本隐私泄漏）与 T-458。

### 2026-12-29 T-457
- 结论：Done。修复二次独立评审在 T-454 及相邻门禁路径定位的两项高危缺陷：（1）在 internal/gate/command.go 新增 `scanSedTail` 与 `isEmptyBSDExt` 并重构 `isBSDInPlaceExt`，当 `-i` 后接脚本或后续出现 `--`/`-n` 等选项但剩余操作数不足以同时容纳脚本与文件时不再误跳当前词，彻底封堵 `sed -i 's/a/b/' -- harness.lock`、`sed -i '1d' -- harness.lock`、`sed -i '1d' -- other/b.go`、`sed -i '1d' -n harness.lock` 与 `sed -i '' -- harness.lock` 绕过 `gate.protect`/`gate.write` 放行，同时保留合法 BSD `-i bak -- 's/...'`/`-i .bak -- '1c\...'` 与 `-i bak -e` 的精确路径归属；（2）新增 `isSimpleSedCommand` 与 `isPlainTargetPath` 收紧 `hasAmbiguousBSDExt` 单操作数判定，使真实 BSD 语法 `sed -i bak '1c\SECRET'`、`1,/SECRET/d`、`1c token.SECRET`、单点后缀 `.` 与 `sed -i 1d '1c\SECRET'` 均维持原拦截结论且 `Target` 保持未知、当前与轮转事件日志零哨兵泄漏；（3）在 command_test.go 与 sed_denial_privacy_integration_test.go 先复现 5 条绕过与 6 条泄漏再转绿。`go test -race -cover ./internal/gate`、`TestSedDenialPrivacy`、默认无 GOFLAGS 全量集成运行 66DTOVWGPGLBWSIMSOM52QR5TJ（7m24s ≤ 10m）、lint、unit（9m8s，MOD-11 核心覆盖率达标 >= 90%）、smoke 与全量检查均 0 违规。
- 遗留：继续按序执行最后一项复核整改任务 T-458（修正升级指引命令阶段误判、多块与行内倒置漏报、双变量分词及测试边界）。

### 2026-12-29 T-458
- 结论：Done。修复二次独立评审在 T-455 定位的语义、契约与测试边界问题：（1）在 internal/app/upgrade_guidance.go 收紧 `commandStage` 与 `findStandaloneChecks`，区分全量最终 `harness check`（stage 4）与规则子集/单语言检查（如 `harness check cfg.02`、`harness check test`、`harness check test.02`），将 `checkFencedStepOrder` 升级为 `checkCommandSequenceOrder`，过滤代码块内整行及行尾 `#` 注释、校验同界定符围栏，并补齐跨多代码块与行内段落的倒置顺序检出；（2）在 `findSepPos` 与三层 `splitDualVarSegments` 中排除“合并”“并行”等复合词内“并”字并将修饰语顿号“、”降为第三层，避免拆散“暂存…根目录”；（3）同步 internal/app/collect_contract_integration_test.go 的 `contractIssue` 契约口径（双变量分词、规则子集识别、多块与行内命令顺序及 `formats.md#9` 的“传输与汇总”章节切片），并在 `TestUpgradeSemantic_AC_118_1_N1_AC_118_1_E1_AC_118_1_B1` 与 `TestCollectPolarity_AC_112_1_E1_AC_112_1_B1` 补齐正反例回归；（4）收口 `buildInErr` 缓存回写前 `os.Stat` 核验、夹具构建失败目录 `defer` 清理及 `upgradePostCheckHook` 的 `defer` 复位。`go test -race` 定向回归、默认无 GOFLAGS 全量集成运行 UIW2BGP6J7AVPEBQZD5EFLI7RT（5m51s ≤ 10m）、lint、unit（8m27s）、smoke 与全量检查均 0 违规。
- 遗留：Stage 0（T-456..T-458）全部收口；后续在原生 Windows + WSL2 共享检出环境按既定方案顺序推进 T-401 → T-431 / T-410 → T-432 与 NFR-003 性能复测。

### 2026-12-29 T-401
- 结论：Done。在原生 Windows 11（`Microsoft Windows NT 10.0.26100.0`，`go1.27.5 windows/amd64`，`core.autocrlf=false`）+ WSL2 Ubuntu（`go1.27.0 linux/amd64`，共享 NTFS 目录 `/mnt/d/code/harnessme`，双端 `harness 0.25.3-0.20261229042614-ed5273470145` 与 HEAD `ed52734` 一致）完成 AC-104-1 与 AC-104-2 全部 6 例原生验收：（1）修复 `internal/app/windows_tree_integration_test.go` 中 `treeWriter` 使用 `os.Args[0]` 在纯 `cmd /C` 下触发 `exec.ErrDot` 的测试夹具问题（改为 `os.Executable()`），提取 `ensureWinHarnessBin` 复用于 `internal/app/integration_concurrency_integration_test.go`，并新增 `internal/app/windows_recovery_integration_test.go`（`TestWindowsRecovery_AC_104_2_B1`）补充验证中断后连续恢复、新活动轮次期间并发恢复均报忙且不改写 `.active` 标记与 `RunID`、等待独立完成信号 `new-done` 后凭 `verifyRecoveredRound` 核对新编号/字节/摘要及原件备份；（2）经人工批准扩大 Scope（批次校验码 `e1a30a02`）同步 `internal/app/foundation_simplification_integration_test.go` 与 `internal/app/release264_integration_test.go` 对 `T-401`/`T-410`/`T-431`/`T-432` 的生命周期状态断言（继续锁定 `Current-Release: 26`、`maxFanOut=11`、`staleCommits=10`），并消除 `docs/research/workflow-harness-roadmap.md:121` 的 `doc.02` 路径引用违规；（3）原生 Windows 专项 `-race` 全通过：`go test -race -v -count=1 -run TestJob ./internal/toolrun`（1.557s，3 例全过）；纯 `cmd /C` 路径（默认无 `sh.exe`）`TestWindowsLate_AC_104_1_*`（`ok` 2.10s / `fail` 1.92s，退出 0/7 迟到写入、`leaf-done` 信号、独立工作区与 `python` 并行）、`TestWindowsInterrupted_AC_104_2_*`（杀 `harness` 1.37s / 杀 `parent` 1.18s，忙拒绝、连续恢复、原件找回、新编号）、`TestWindowsRecovery_AC_104_2_B1`（1.58s→1.71s）与 `TestHandoffSignals_IF_097`（1.33s）全过（12.006s）；前置 Git Bash `C:\Program Files\Git\bin`（含 `sh.exe`）路径上述全部用例连同 `TestProcessHandoff_AC_116_1_*`（3.06s）及 `TestRunBusy`/`TestParallelLanguages`/`TestSeparateRuns`/`TestReplacedMarker` 全过（16.458s）；WSL2 Ubuntu POSIX 并发回归含 `TestRunCrash_AC_097_2_B1` 等 7 例全过（8.772s）；（4）默认无 `GOFLAGS` 全套门禁在共享检出双端通过：WSL2 `harness check integration` 运行编号 `UI56YZFSQ4LDHCHD4HCZWLDDIK`（583s / 9m43s ≤ 10m，1994 通过、0 失败、3 项 Windows 原生函数在 Linux 上跳过）、`harness check lint`（104s，0 违规）、`harness check unit`（36m16s，0 违规），原生 Windows `harness check lint`/`harness check smoke`（0 违规），最终全量 `harness check`（99 条规则）0 违规。
- 遗留：按顺序推进 `T-431`（原生 Windows + WSL2 共享检出跨环境交接 AC-110 7 例实测）→ `T-410` → `T-432`；本轮另定位两项 Scope 外跨平台问题留待后续专项修复：（a）`internal/vcs/vcs.go:67` 未识别跨文件系统挂载点的 `fatal: not a git repository (or any parent up to mount point `（WSL2 `/tmp` 为独立 `tmpfs` 时需设 `TMPDIR=/home/zhanghf/.tmp` 规避）；（b）非 `T-401` Scope 的其余 10 个包在原生 Windows 全量单测中存在 `TestMain` 缺 `.exe`、POSIX 假脚本桩、路径分隔符与未开开发者模式符号链接权限差异。

### 2026-12-29 T-459
- 结论：Done。先在 WSL2 Ubuntu 默认 `/tmp`（无 `TMPDIR` 覆写）复现 `TestRepo_IF_007` 失败（`git rev-parse --show-toplevel` 返回 `fatal: not a git repository (or any parent up to mount point /)` 触发 `无法确认 Git 仓库`），在 `internal/vcs/vcs.go` 新增 `isNotGitRepoMessage` 兼容跨挂载点非仓库提示（仍保留向上逐级检查 `.git` 的 fail-closed 语义，损坏 `.git` 与真实错误仍返回错误），并在 `internal/vcs/vcs_test.go` 新增 `TestMountBoundaryNotRepo_IF_007`。验证通过：原生 Windows `go test -race -v -cover -count=1 ./internal/vcs`（91.1% 覆盖率，6.675s）、WSL2 默认 `/tmp` `go test -count=1 ./internal/vcs ./internal/approval ./internal/gate`（全过，无需 `TMPDIR` 规避）、`harness check lint`/`smoke` 及静态规则检查 0 违规。
- 遗留：继续按序推进 `T-460` → `T-461` → `T-462` 落地 `FR-120` 同语言跨平台集成测试分片汇总后统一重跑双端全量门禁清零 `T-401` 的 `task.08` 跨 OS 跳过项。

### 2026-12-29 T-460
- 结论：Done。扩展 `MOD-09`（`internal/workspace/`）支持同语言多平台集成测试配置与多记录加载校验：（1）在 `workspace.go` 与 `lang.go` 为语言工具配置新增可选 `PlatformTests map[string]string`（保持 `Config.Tools` 既有类型与 JSON 往返兼容）；（2）在 `integration.go` 与 `integration_inputs.go` 实现 `ValidPlatform`、`IntegrationPathFor`、`ParseIntegrationRecordName`、`IntegrationRun.Platform` 与 `IntegrationRunFor`，令主记录与平台补充记录共用同一语言输入摘要并各自绑定命令摘要与脚本分析，扩展 `loadReports()` 同时加载并校验全部有效主/平台记录、拒绝非法平台名/重复 RunID/重叠路径与输入过期；（3）在 `integration_outputs.go` 新增 `ReportTargets` 并将 `platformTests` 输出纳入路径安全与归属冲突核验；（4）新增 `integration_platform_test.go`（`TestPlatformIntegration_IF_096`）。验证通过：原生 Windows `go test -race -v -run TestPlatformIntegration_IF_096 ./internal/workspace`、WSL2 全包 `go test -count=1 ./internal/workspace`、`harness check lint`/`smoke` 及 37 条静态规则全过。
- 遗留：继续按序推进 `T-461`（`MOD-16` 平台执行隔离与跨平台分片汇总）与 `T-462`（CLI `--platform` 入口与 `FR-120` 全量验收）。

### 2026-12-29 T-461
- 结论：Done。在 `MOD-16`（`internal/toolrun/`）落地同语言跨平台集成执行、旧报告隔离与跨平台分片汇总：（1）在 `integration.go` 与 `integration_guard.go` 新增 `IntegrationPlatform(s, only, platform)`、`targetKey`、`integrateTarget`、`withRunLockTarget` 与 `executeIntegrationTarget`，强制校验 `--lang`、可移植平台名及 `platform == runtime.GOOS`（禁止跨 OS 伪造证据），使用独立 `<lang>--<platform>` 锁与活动标记，按 `ReportTargets` 精准隔离本平台旧报告且绝不误删主平台或其他平台报告；（2）经人工批准扩充 Scope 并更新 `harness approve T-461`，在 `integration_retire.go` 的 `retireRemoved` 复用 `workspace.ParseIntegrationRecordName` 放行已配置的活跃平台补充记录、同时对非法或未配置平台记录保持 fail-closed；（3）在 `integration_shard.go` 扩展 `shipment.Platform`、`stageCIPlatform`、`validateReportTargets`、`verifyPlatformShard` 与 `Collect`，支持平台补充分片目录 `.harness/session/shards/harness-reports-<lang>--<platform>/`（仅需 `integration.manifest`），在 `verifyShard` 拒绝平台清单伪装主分片，整组核验流水线标识、跨片唯一 `RunID`、当前输入摘要与目标/祖先路径无冲突后原子排他还原；（4）新增 `integration_platform_test.go`（`TestPlatformExecutionAndCollect_IF_097`）。双端验证通过：原生 Windows `-race`（纯 `cmd /C` `2.777s` 与前置 Git Bash `sh.exe` `2.844s`，`TestJob*` + `TestPlatformExecutionAndCollect_IF_097` 全过）、WSL2 全包 `go test -count=1 ./internal/toolrun`（`1.610s`）、`harness check lint`（0 违规）、`harness check smoke`（0 违规）及 37 条静态规则（0 违规）；非文档改动 386 行（≤ 400）。
- 遗留：继续按序推进 `T-462`（接入 `MOD-01/MOD-02` `--platform` 命令行入口、`FR-120` 6 例端到端验收，并重装双端 `harness` 跑通全量跨平台双端门禁使 99 条规则 0 违规）。

### 2026-12-29 T-462
- 结论：Done。完成 `FR-120`（Release 26.5 / 批次 31）同语言跨平台集成测试分片汇总的 CLI/应用层接入与端到端双端闭环：（1）在 `internal/app/run.go` 新增同包配套入口 `RunPlatform(root, kind, lang, platform string)`（保留 `Run` 与 `IF-038` 签名零漂移），执行前拦截非 `integration`（含 `collect`/`lint`）、缺失 `--lang`、非法平台标识与未配置 `platformTests`（零写盘）；在 `internal/cli/cli.go` 为 `harness check integration` 接入 `--platform <平台>` 解析与帮助说明，同步补齐 `internal/app/run_test.go` 与 `internal/cli/cli_test.go` 单测；（2）新增 `internal/app/platform_integration_test.go`（`TestPlatformIntegration_AC_120_1_N1_AC_120_1_E1_AC_120_1_B1` 与 `TestPlatformCollect_AC_120_2_N1_AC_120_2_E1_AC_120_2_B1`），完整覆盖 `FR-120` 全部 6 例（多平台按用例合并通过 `test.02`/`task.08` 与全量检查、重跑主平台零误删、非目标 OS/路径重叠/任一平台失败/改源码仅重跑单侧/全平台跳过均阻断、平台分片仅写 `integration.manifest`、正反序 `collect` 与摘要一致、错误流水线/非法平台目录/输入过期/重复 RunID 零写入拒绝及单平台/产品模式兼容）；（3）修正 `docs/architecture/modules/MOD-02-app.md` 中 `IF-038` 断句（通过 `TestCollectContract_AC_106_2_*` 与 `TestCollectPolarity_AC_112_1_*`），经 `CHG-092` 在 `harness.json` 启用 `tools.go.platformTests.windows`（`go test -json -run TestWindows ./internal/app > .harness/reports/go-windows.jsonl`）并经人工 `harness approve` 完成锁链更新；（4）重装双端 `harness`（Windows `harness.exe` 与 WSL2 `harness`）后完成真实跨平台门禁闭环：原生 Windows `-race` 专项全过（`TestPlatformIntegration_*` `17.26s`、`TestPlatformCollect_*` `21.07s`、`TestCheckIntegrationLanguage` `0.01s`）、WSL2 专项与全包 `./internal/cli`（`50.910s`）全过；原生 Windows `harness check integration --lang go --platform windows` 通过（`runId: LI5ABDS7FLRDRCXD3UGAKWS2B2`，耗时 `12.98s`）、WSL2 默认无 `GOFLAGS` 且默认 `/tmp`（无 `TMPDIR` 覆写）`harness check integration` 通过（`runId: YRA4GE5FGXOPI76CT4LKYIEEXH`，耗时 `891s`，与 Windows 补充记录联合通过校验）、WSL2 `harness check lint`（`184s`，0 违规）、WSL2 `harness check unit`（`40m16s`，0 违规）、原生 Windows `harness check smoke`（0 违规），最终全量 `harness check`（99 条规则，含 `test.02` 与 `task.08` 对 `T-401` 和 `T-462` 的严格校验）在 Windows 与 WSL2 双端均 0 违规；非文档改动 384 行（≤ 400）。
- 遗留：`FR-120`（`T-459`..`T-462`）全部收口且本仓双端跨平台证据门禁已彻底打通；下一步恢复暂存的 `T-431` 实测并按序推进 `T-431` → `T-410` → `T-432`（`T-462` 提交后可顺带运行 `harness upgrade --hooks-only` 为本仓安装 Windows Git 钩子）。

### 2026-12-29 T-431
- 结论：Done。在原生 Windows 11（`windows/amd64`，`go1.27.5`）+ WSL2 Ubuntu（`linux/amd64`，`go1.27.0`）共享 NTFS 检出目录上，以双端真实编译的 `harness`（`4bf3578`）完成 `AC-110-1`（N1、E1、E2、B1）与 `AC-110-2`（N1、E1、B1）全部 7 例原生跨环境实测：（1）在 `T-431` Scope 内新增 `internal/app/windows_handoff_integration_test.go`（389 行：`TestWindowsHandoff_AC_110_1_N1_AC_110_1_E1_AC_110_1_E2_AC_110_1_B1` 与 `TestWindowsHandoff_AC_110_2_N1_AC_110_2_E1_AC_110_2_B1`）并补充 `internal/toolrun/integration_identity_test.go`（+8 行，非文档合计 397 行 ≤ 400）；（2）原生 Windows `-race` 双路径全通过：`go test -race -v -count=1 -run "TestJob|TestIdentity|TestCanRecover" ./internal/toolrun`（`1.544s`，3 例全过）；默认纯 `cmd /C` 路径 `TestWindowsHandoff` 全过（`14.895s`：`N1_same_env_recovery_and_active_protection` `1.29s`、`E1_wsl_interrupt_windows_refuses_handoff` `2.86s` 实测 WSL2 Ubuntu `harness` PID 1556 / `runId=T5NZ57LXYWE5XUFIDYCI66L7GK` 在共享 NTFS 写出 `v2:go:...` 活动标记中断后原生 Windows 立即拒收交接并原字节保留 `.active`、运行记录与旧报告、`E2_faults_and_marker_replacement` `1.55s`、`B1_legacy_marker_blocked_and_parallel_ok` `1.23s`、`N1_two_distinct_normal_rounds` `0.76s` 两轮独立编号 `DB4JAW4EA7OUALQW7VTUGEOUAB` / `RXTHLEOALJ23KIS3QRNHTEYFTR`、`E1_parent_exit_0_7_and_kill_harness_parent` `4.15s` 覆盖父进程退出 0/7 迟到写与 `leaf-done=ok` 独立完成信号、分别强杀 `harness` 与 `parent` 后空跑接管/重复恢复/原件备份与新旧字节核验）；前置 Git Bash `C:\Program Files\Git\bin`（含 `sh.exe`）路径全过（`15.094s`，真实 WSL2 Ubuntu PID 1613 / `runId=UEKVNFI7ZPQLPAAGQ3JVUPXJFJ`，`leaf-done=ok` 与双杀新旧编号全过）；WSL2 侧编译与 `./internal/toolrun` 全包测试全过（`1.580s`）；（3）默认无外部 `GOFLAGS` 全套双端门禁通过：原生 Windows `harness check integration --lang go --platform windows`（`runId: RLDWKYQCH62PLAGDZFKLXLCBVH`，`27.28s`，含 `AC-104` 6 例 + `AC-110` 7 例全过）与 `harness check smoke`（0 违规）；WSL2 `harness check integration`（`runId: KPNOBVU323WDW2HKZIVI5YA6MP`，`839s`，0 违规）、`harness check lint`（`175s`，0 违规）、`harness check unit`（`2294s`，0 违规）；最终全量 `harness check`（99 条规则）在 Windows 与 WSL2 双端均 0 违规。
- 遗留：原生 Windows（`T-401`）与 Windows+WSL2 共享检出（`T-431`）全部 13 例原生验收均已实测闭环；下一步按序推进 `T-410`（三批 105 例串联与演进告警复评）→ `T-432`（五批 189 例全量汇合与 NFR-003 性能基线重测）。

### 2026-12-30 T-410
- 结论：Done。新增 `internal/app/release262_integration_test.go`（151 行 ≤ 400：`TestRelease262Workflow` 与 `TestRelease262ThreeBatchLedger`），完成 Release 26（29 例）+ Release 26.1（50 例）+ Release 26.2（26 例，含 `T-401` 原生 Windows `AC-104` 6 例）共 105 例串联验收、本地双 CI 分片还原及 `doc.05`/`evo.02` 复评：（1）`TestRelease262Workflow` 在 GitHub Actions 与 GitLab CI 隔离项目中串联包装脚本（`env SCRIPT=a.sh sh -c 'sh "$SCRIPT"'`）篡改阻断与改选 `b.sh`、递归报告输出、过期分片整组零写入拒绝及干净检出 `check collect --json` / `check smoke` / 全量 `check` 0 违规（WSL2 `github` `2.37s`、`gitlab` `2.37s`；原生 Windows `-race` `TestRelease262ThreeBatchLedger` `4.55s`）；（2）按同一候选提交双端报告（WSL2 `.harness/reports/go.jsonl` `runId: XES6DNRHUKSX2DIMHYDRZFL5ZX` `916s` + 原生 Windows `.harness/reports/go-windows.jsonl` `runId: JPRPVCGG255KC3PXWLMQA6LYPZ` `26.61s`）逐例合并核对三批 105 例：Release 26（`FR-092..FR-095`）29/29 通过、Release 26.1（`FR-096..FR-102`）50/50 通过、Release 26.2（`FR-103..FR-106`）26/26 通过（其中 `AC-104` 6 例来自原生 Windows 实跑报告，非交叉编译或模拟），三批总计 **105 通过 / 0 失败 / 0 仅跳过 / 0 未执行**；（3）全套门禁通过：WSL2 `integration`（`916s`）、`lint`（`176s`）、`unit`（`2320s`），原生 Windows `integration --lang go --platform windows`（`26.61s`）、`smoke`（0 违规），`doc.05`/`cfg.02`（0 违规 0 `doc.05` 告警，MOD-02 与 MOD-09 已同步），`harness check commits origin/main..HEAD`（0 违规），双端全量 `harness check`（99 条规则）0 违规，保持 `Current-Release: 26`、`maxFanOut=11`、`staleCommits=10` 不变。
- 遗留：远端 CI 流水线未在本机触发（双 CI 模板均为隔离本地实跑），最后一项收尾任务 `T-432` 将在同一候选提交上核对五批 189 例全量汇合、重测 NFR-003 性能基线并做最终 `evo.02` 复评。

#### 演进复评（T-410）

以 `fbad176` 为止的近 200 次提交按 `task` 维度聚合（有效样本 138），共 6 组模块共现对（全部 `implicit=false`、`crossOwner=false`）。`doc.05` 0 违规 0 告警；历史 9 条告警中 `MOD-11`（13 变更 / 9 非测试文件 / Fan-Out 5 / 近 30 天拦截 0）、`MOD-13`（12 / 8 / Fan-Out 7 / 拦截 0）、`MOD-14`（1 / 61 / Fan-Out 0 / 拦截 0）均已退出 `evo.02` 告警（前期 `lint.01`、`task.08`、`gate.write` 拦截根因已闭环），当前保留 5 条 `evo.02` 提示性告警（不调阈值、不清日志）：

| 模块 | 变更 / 非测试文件 / 接口 / Fan-Out / 30 天拦截 | 文件热点与复评结论 |
|---|---|---|
| MOD-01 | 18 / 24 / 0 / 10 / 0 | 热点 `cli.go`（7 次），无文件共现对；CLI 薄入口参数路由与帮助对齐预期，若再增下游依赖（>10）或出现业务判定则收敛。 |
| MOD-02 | 94 / 29 / 21 / 11 / 1（`test.02`） | 变更主要集中在各批次集成测试与 `upgrade.go`/`upgrade_guidance.go`/`run.go`，无文件共现对；Fan-Out 维持上限 11 未增边，后续新增依赖或接口前复评拆分。 |
| MOD-05 | 13 / 101 / 1 / 11 / 0 | 热点 `commit_06.go`/`task_07.go`（各 3 次），无文件共现对；规则数随需求增长但 Fan-Out 稳定在 11 未增边，跨规则持续共变时复查。 |
| MOD-09 | 36 / 23 / 8 / 6 / 1（`if.05`） | 热点 `integration_resources.go`（14）、`integration_outputs.go`（12），仅测试-实现配对共现（`integration_runner.go`/`integration_resources.go` ↔ `integration_script_test.go`）；本次 1 次 `if.05` 为预期拦截并改用包内私有辅助，若只读集成分析再增职责则评估独立子包。 |
| MOD-16 | 21 / 20 / 7 / 6 / 0 | 热点 `integration.go`（11）、`integration_guard.go`（7）、`integration_shard.go`（6），无文件共现对；已完成原生 Windows+WSL2 交接与跨平台分片闭环，若新增执行器职责则评估拆分分片与进程守护。 |

### 2026-12-30 T-432
- 结论：Done。新增 `internal/app/release263_acceptance_integration_test.go`（153 行 ≤ 400：`TestRelease263FiveBatchAcceptance` 与 `TestRelease263EndToEndRegression`），在同一候选提交（基于 `588e123`）上完成五批 189 例（原四批 147 + Release 26.4 新增 42）及 Release 26.5 `FR-120` 6 例（共 195 例）双端全量汇合验收、NFR-003 性能基线重测、`T-453..T-458` 回归覆核与最终演进复评：（1）按同一候选提交双端实跑报告（WSL2 Ubuntu `.harness/reports/go.jsonl` `runId: WHZHGGMBOKZ5TOKLHDT6UWSBGQ` 耗时 `950s` + 原生 Windows `.harness/reports/go-windows.jsonl` `runId: NSHRGAXTW6G4AOK6ACAVCBGWKI` 耗时 `26.85s`，`sourceHash`/`testHash` 逐字节一致）分批核对全部用例：Release 26（`FR-092..FR-095`）29/29 通过、Release 26.1（`FR-096..FR-102`）50/50 通过、Release 26.2（`FR-103..FR-106`）26/26 通过（含原生 Windows `AC-104` 6 例）、Release 26.3（`FR-107..FR-113`）42/42 通过（含原生 Windows+WSL2 共享检出 `AC-110` 7 例）、Release 26.4（`FR-114..FR-119`）42/42 通过，五批合计 **189 / 189 全部通过（0 失败 / 0 仅跳过 / 0 未执行）**，叠加 Release 26.5 `FR-120` 6/6 共 **195 / 195 全部通过**，同时覆核 `T-453..T-458` 评审整改防护与回归全过、保留 `TestCheck_AC_003_2_B1` / `TestCheck_AC_007_1_B2`；（2）NFR-003 性能基线重测（WSL2 Ubuntu `TestPerf_AC_N003_*`，`3.739s`）：5000 源文件 / 200 任务仓库 `PreToolUse` 写门禁 p95 **`11.83 ms`**（阈值 `< 200 ms`）、全量检查 **`516.10 ms`**（阈值 `< 10 s`）、50020 行 PRD `harness check prd` **`69.85 ms`**（阈值 `< 2 s`）；（3）竞态与全套门禁通过：原生 Windows `-race` 通过 `TestRelease263FiveBatchAcceptance`（`0.41s`）及 8 个核心包（`vcs` `7.56s`、`gate` `21.72s`、`metrics` `11.04s`、`model` `1.66s`、`lock` `5.44s`、`approval` `3.05s`、`version` `1.24s`、`audit` `1.91s`）；默认无 `GOFLAGS` 完整套件耗时：原生 Windows `integration --lang go --platform windows` `26.85s` + `smoke` 0 违规，WSL2 `integration` `950s`（15m50s，NTFS 9P 跨文件系统全包测试）、`lint` `187s`、`unit` `2400s`（40m00s）；`doc.05` 0 违规 0 告警，`harness check commits origin/main..HEAD` 0 违规，最终全量 `harness check`（99 条规则）在 Windows 与 WSL2 双端均 0 违规；保持 `Current-Release: 26`、`maxFanOut=11`、`staleCommits=10` 不变。
- 遗留：全部计划内原生 Windows/WSL2 验收任务（`T-401`、`T-431`、`T-410`、`T-432`）及跨平台分片底座（`FR-120` `T-459..T-462`）均已 `Done` 且双端 0 违规闭环；远端 CI 矩阵尚未在 GitHub Actions / GitLab 远端执行（本地双模板与原生双端已完整验证），待独立只读评审确认后另行按 `change` 流程决定是否切换 `Current-Release`。

#### 五批 189 例与 NFR-003 / 演进最终复评（T-432）

| 批次 | 需求范围 | 用例数 | 通过（含原生 Windows） | 失败 / 仅跳过 / 未执行 | 证据来源 |
|---|---|---|---|---|---|
| Release 26 | FR-092..FR-095 | 29 | 29（0） | 0 / 0 / 0 | WSL2 `go.jsonl` (`WHZHGGMBOKZ5TOKLHDT6UWSBGQ`) |
| Release 26.1 | FR-096..FR-102 | 50 | 50（0） | 0 / 0 / 0 | WSL2 `go.jsonl` (`WHZHGGMBOKZ5TOKLHDT6UWSBGQ`) |
| Release 26.2 | FR-103..FR-106 | 26 | 26（6） | 0 / 0 / 0 | WSL2 `go.jsonl` + Windows `go-windows.jsonl` (`NSHRGAXTW6G4AOK6ACAVCBGWKI`) |
| Release 26.3 | FR-107..FR-113 | 42 | 42（7） | 0 / 0 / 0 | WSL2 `go.jsonl` + Windows `go-windows.jsonl` (`NSHRGAXTW6G4AOK6ACAVCBGWKI`) |
| Release 26.4 | FR-114..FR-119 | 42 | 42（0） | 0 / 0 / 0 | WSL2 `go.jsonl` (`WHZHGGMBOKZ5TOKLHDT6UWSBGQ`) |
| **五批合计** | **FR-092..FR-119** | **189** | **189（13）** | **0 / 0 / 0** | **双端同提交合并（0 模拟 / 0 跳过）** |
| Release 26.5 | FR-120 | 6 | 6（0） | 0 / 0 / 0 | WSL2 `go.jsonl` + Windows `-race` 专项全过 |

近 200 次提交演进最终复评（维度 `task`，有效样本 138，0 隐性耦合，0 跨 Owner 耦合，`doc.05` 0 告警）：历史 7 条 `evo.02` 告警中 `MOD-11` 与 `MOD-13` 已退出告警，当前仅余 5 条提示性 `evo.02` 告警（`MOD-01` 18 变更/Fan-Out 10、`MOD-02` 94 变更/Fan-Out 11、`MOD-05` 13 变更/Fan-Out 11、`MOD-09` 36 变更/接口 8、`MOD-16` 21 变更/非测试文件 20），各项 Fan-Out 与依赖图均未扩张，维持现有边界与阈值不变。

### 2026-12-30 T-463
- 结论：Done。修复独立评审在 `FR-120` 生产代码中定位的全部 4 项 High 与 1 项 Medium 缺陷并先复现后转绿：（1）`internal/workspace/integration.go` 的 `loadReports()` 改用 `ReportTargets` 按 `<语言>` / `<语言>--<平台>` 核验报告归属（拒绝平台记录错指主平台报告或跨平台互换），缺失平台运行记录时提示 `--platform <平台>`，且非法平台名不再拼接无效 `--platform`；（2）`internal/workspace/integration_outputs.go` 的 `reportOwnersTargetsFold()` 对每个 `platformTests` 补充命令同步调用 `inputResourcesFor`，将平台包装脚本与 Go `-overlay` 替换目标纳入输出重合保护；（3）`internal/toolrun/integration.go` 的 `IntegrationPlatform()` 在加锁与写出未完成记录前校验已配置 `platformTests[platform]`（零写盘，且加锁重载后再次核验），并将平台非零退出提示修正为 `tools.<语言>.platformTests.<平台>`；（4）`internal/toolrun/integration_shard.go` 的 `verifyShard()` 补校 `r.Platform == ""`（阻断带非空 `platform` 的篡改主记录落盘），并新增 `verifyShardToolReport` 在单语言分片下兼容带 `--lang <语言>` 或省略 `--lang` 的 `lint`/`unit` 报告暂存与校验（两者并存时拒绝）；（5）在 `workspace` 与 `toolrun` 的 `integration_platform_test.go` 补齐先复现再转绿的回归单测（非文档改动 228 行 ≤ 400）。双端验证通过：原生 Windows `-race` `TestPlatformIntegration_IF_096`（`0.28s`）与 `TestPlatformExecutionAndCollect_IF_097`（`1.46s`）及 `TestJob*`/`TestDomain_IF_097`/`TestUnknownOrigin_IF_097` 全过；WSL2 全包 `./internal/workspace`（`15.01s`）与 `./internal/toolrun`（`1.87s`）全过；重装双端 `harness` 后完成全套门禁：原生 Windows `integration --lang go --platform windows`（`runId: VHGVLXEU5ZQ4QLMF7F45UHNBEA`，`28.82s`）+ `smoke`（0 违规），WSL2 `integration`（`runId: FIICRYCDJYSEPFJER3NYS4VVVV`，`1039s`）、`lint`（`196s`）、`unit`（`2434s`），全量 `harness check`（99 条规则）0 违规。
- 遗留：继续按序执行 `T-464`（收口原生 Windows/WSL2 与多批验收测试假绿、恒真断言及跨平台分片覆盖缺口）。

### 2026-12-30 T-464
- 结论：Done。全面收口独立评审定位的 3 项 High 与 4 项 Medium 验收测试假绿与恒真断言（非文档改动 223 行 ≤ 400）：（1）`internal/app/windows_handoff_integration_test.go` 修正 `E2` 正则以完整运行 `TestJobAssociation_IF_097`/`TestJobExit_IF_097`/`TestJobLifetime_IF_097`/`TestDomain_IF_097`/`TestUnknownOrigin_IF_097`/`TestInterruptedStart_IF_097/(partial|wait|query|replace|drain_poll_success)`（并在 `sh` 可用时追加 `TestInterruptedStart_IF_097/association`），补齐标记换代后续重试继续阻断并提示“独立检出”断言、强杀后 `waitNoBorrow` Windows Job 异步清空重试循环及 `E1` 结束后 `winRecord` 核验；（2）`internal/app/release262_integration_test.go` 与 `internal/app/release263_acceptance_integration_test.go` 改用 Go AST（`integrationTestFuncs`）扫描真实顶层 `func Test...` 声明并排除台账文件自身，彻底消除 `TestCheck_AC_003_2_B1` / `TestCheck_AC_007_1_B2` 自匹配恒真断言；`release262` 补齐 `doc.05` 校验并改用真实原生 Windows 证据标记；`release263` 为 `T-456` `sh -l` 补齐执行哨兵零触达与错误原因断言，为 `FR-120` 跨 OS 伪造配置真实 `platformTests.<otherOS>` 并断言命中 `"不一致"`；（3）`internal/app/platform_integration_test.go` 同步刷新 `dup-run-id` 的 `integration.manifest` 以实际命中 `Collect` 的 `"重复运行"` 分支，校验单语言 `--lang go` `lint`/`unit` 分片兼容，补齐平台失败只读阻断、单侧过期 `--platform` 定位及平台分片与主分片报告路径重叠零写入拒绝。双端实跑通过：原生 Windows `-race` 双路径（纯 `cmd /C` `16.91s` 与前置 Git Bash `sh.exe` `16.43s`）、`TestPlatformIntegration_*`/`TestPlatformCollect_*`/`TestRelease262ThreeBatchLedger`/`TestRelease263FiveBatchAcceptance` 全过；WSL2 全套 6 项回归（`104.45s`）全过；原生 Windows `integration --lang go --platform windows`（`runId: C7C3XBN7KRQSBOAV6KHKVQFBCF`，`28.66s`）+ `smoke`（0 违规），WSL2 `integration`（`runId: POV5Y5EYUF74623QLXLRQX4O7U`，`1040s`）+ `lint`（`195s`）、`unit`（`40m9s`，0 违规），最终全量 `harness check`（99 条规则）0 违规。
- 遗留：独立评审定位的全部 High/Medium 问题均已闭环；下一步可推送远端分支并按 `change` 流程评估版本切换与远端 CI 矩阵验证。

### 2026-12-30 T-465
- 结论：Done。扩展 `MOD-13`（`internal/scaffold/ci.go`）在 `harness.json` 任一语言配置 `platformTests` 时自动生成跨 OS 分片汇总 CI 矩阵（GitHub Actions 与 GitLab CI），并在 `windows-*` 平台补充作业检出前执行 `git config --global core.autocrlf false` 以保证跨操作系统 `IntegrationInputs` 原始字节摘要一致；仅对 `SelfHosted`（harness 自身仓库）的 GitHub Actions `windows` 补充作业注入 WSL2 `Ubuntu-24.04`（`Vampire/setup-wsl@v7`, `wsl-version: 2`）与 Linux `harness` 交叉编译安装，不向普通用户项目注入 WSL 步骤，未配置 `platformTests` 的项目保持既有模板字节不变。在 `internal/scaffold/ci_test.go` 与 `internal/app/platform_integration_test.go` 补充单语言/多语言/自举/非自举矩阵与 `Expected`/`cfg.02` 回归（非文档改动 250 行 ≤ 400），重装双端 `harness` 并重新生成仓库 `.github/workflows/harness.yml`（`cfg.02`/`ci` 0 违规）。双端验证全过：Windows `-race` `TestCI_*`（`1.82s`）、`TestPlatformIntegration_*`（`16.90s`）、`TestPlatformCollect_*`（`24.26s`），WSL2 `./internal/scaffold` 全包（`0.154s`）；原生 Windows `integration --lang go --platform windows`（`runId: 24EHV7VFZKIMGOOHEITBWVGKYQ`）+ `smoke`（0 违规），WSL2 `integration`（`runId: ELQZ32DNDYQNWZSE2WTFL4T5U4`，`1057s`）、`lint`（`200s`）、`unit`（`2490s`），全量 `harness check`（99 条规则）0 违规。
- 遗留：推送至 `origin/wip/r26-win-acceptance` 获取 GitHub Actions 跨 OS 矩阵（`go` + `go-windows` + `harness` 汇总）真实远端运行证据，绿灯后再按 `change` 流程执行 `Current-Release: 26 → 31` 切换。

### 2026-12-30 T-466
- 结论：Done。在完成 `CHG-093`（`2cfac23`）将 `docs/PRD.md` `Current-Release` 从 `26` 切换至 `31` 后，一次性收口三项问题（非文档改动 28 行 ≤ 400）：（1）`internal/scaffold/ci.go` 自举 Windows 作业安装 WSL2 Linux `harness` 改为 `MSYS_NO_PATHCONV=1` 配合标准输入管道写入 `/usr/local/bin/harness`，消除 Git Bash 自动改写 POSIX 绝对路径导致的 `install: cannot stat 'C:/Program Files/Git/mnt/...'` 错误，同步更新 `internal/scaffold/ci_test.go`、重装双端 `harness` 并刷新 `.github/workflows/harness.yml`（`cfg.02`/`ci` 0 违规）；（2）移除 `internal/app/platform_integration_test.go` 中冗余改写全局 `scaffold.VerifiedCIBuilds` 的 3 行代码；（3）将 `release262_integration_test.go`、`release263_acceptance_integration_test.go`、`release264_integration_test.go` 中 3 处 `Current-Release != "26"` 放宽为整型 `>= 26`（`maxFanOut=11`、`staleCommits=10` 保持不变）。在扩大后的 `Current-Release: 31` 范围（Release 1–31 全量强制追溯与覆盖）下完成双端验证：Windows `-race` 定向回归全过，原生 Windows `integration --lang go --platform windows`（`runId: 2PBYFFSKEMTMRYWN2L7QZCTJKQ`）+ `smoke` 0 违规，WSL2 `integration`（`runId: BX4RGB6N75BTVN4TJUR4HQJIZO`，`1047s`）、`lint`（`196s`）、`unit`（`2425s`）全 0 违规，全量 `harness check`（99 条规则）0 违规。
- 遗留：推送至 `origin/wip/r26-win-acceptance` 并跟踪远端 GitHub Actions 跨 OS 矩阵（`go` + `go-windows` + `harness` 汇总）实跑全绿结果。

### 2026-12-31 T-467
- 结论：Done。在 `.goreleaser.yaml` 的 `builds[0].ldflags` 中补充 `-X github.com/donkeydluffy/harness/internal/scaffold.VerifiedCIBuilds={{ .Version }}:2`（非文档改动 4 行 ≤ 400），使 `v0.26.0+` 正式发布二进制在构建期登记自身版本与证据格式 v2 的兼容能力。本地按同等 GoReleaser `ldflags`（`version.injected=0.26.0`、`VerifiedCIBuilds=0.26.0:2`）实测构建并在独立外部临时项目验证：（1）`harness version` 输出 `harness 0.26.0`；（2）`harness init --lang go` 退出码 0，写入 24 个文件且 `.github/workflows/harness.yml` 正确固定 `releases/download/v0.26.0/harness_0.26.0_linux_amd64.tar.gz`，`harness check cfg.02` 0 违规；（3）`harness init --lang go --ci-version 0.25.2` 退出码 1，明确拒绝并提示“CI 目标 0.25.2 缺少 check integration（需要证据 v2），请用 --ci-version 指定已验证的版本 0.26.0”。全量 `harness check`（99 条规则）0 违规。
- 遗留：推送 `main` 复核远端跨 OS CI 全绿后，打并推送 `v0.26.0` tag 触发 `.github/workflows/release.yml` 完成 6 平台归档、SHA-256 校验和与 Homebrew formula 发布验收。
