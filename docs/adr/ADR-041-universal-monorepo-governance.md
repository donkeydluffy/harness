# ADR-041 多语言工程治理能力通用化与语言边界收口

- Status: Proposed
- Date: 2026-12-12
- Relates: FR-069, MOD-05, MOD-09, MOD-11, MOD-14, MOD-16, IF-032, IF-040, IF-065, IF-066, IF-067

## 背景

在多语言 Monorepo 项目的实际运行中，暴露出若干通用治理边界问题与历史语言硬编码外泄：
1. `workspace/sources.go`、`gate/snapshot.go`、`rules/builtin/ui_tokens.go`、`rules/builtin/pkg_01.go` 各自维护了一份不一致的跳过目录表且未读取 `.gitignore`，导致构建缓存目录在门禁中被快照回滚或在 `deps.02`/`ui.03` 中被误扫。
2. `rules/builtin/util.go` 在通用规则层硬编码了 Go 的 `/` 子测试切分、Rust `::`、C#/Swift `.` 以及 Go 包路径式 `Suite` 匹配，既违反语言特性收口原则，也导致 Vitest（`describe > test` 与测试名含 `/`）和 Swift Testing（顶层 `@Test` 仅含目标名 `classname`）无法匹配。
3. Rust 覆盖率采集直接运行 `cargo llvm-cov nextest --profile ci`，会覆写正式的 `testReports` 报告路径，导致全量集成测试记录丢失。
4. `commit.03`（400 行上限）未排除各语言的依赖锁文件与标准自动生成文件；`harness check smoke` 未自动管理常驻 `start` 服务进程组；`secret.entropy` 对跨语言长函数声明与测试追溯标识符产生误报。

## 决策

1. **统一文件忽略机制（IF-065 + IF-067）**：
   - 在 `MOD-14` 新增可选接口 `IF-065 Artifacts`（`BuildDirs()`、`Lockfiles()`）及聚合查询 `AllBuildDirs()`、`IsLockfile(path)`，由各语言配置包声明各自的构建/依赖缓存目录与依赖锁文件名。
   - 在 `MOD-09` 新增 `IF-067 Ignore`（`IgnoreMatcher` / `LoadIgnore`），统一合并仓库 `.gitignore`（含嵌套 `.gitignore` 与 `.git/info/exclude`）、`lang.AllBuildDirs()` 与工具元数据目录（`.git`、`.harness`）。`workspace`、`gate`（`gate.write` 与命令前后快照）、`ui.03`、`pkg.01` 全部复用 `IgnoreMatcher`，删除分散的硬编码目录表。
   - 被否决的方案：在 `gate/snapshot.go` 和 `workspace/sources.go` 中各自追加 `target`、`.build`、`dist`、`.vite` 等硬编码列表。该方案会导致多处漂移且无法覆盖用户自定义的构建工具目录。

2. **测试报告匹配与集成测试归类下沉语言包（IF-066）**：
   - 在 `MOD-14` 新增可选接口 `IF-066 ReportMatcher`（`NormalizeReportName`、`MatchReportSuite`），由各语言包按自身测试框架语义实现（Go 保留 `/` 子测试切分；TS/JS 裁剪 ` > ` 套件前缀且不切分 `/`；Rust 裁剪 `::`；Swift 按目标名匹配 `Tests/<TargetName>/` 覆盖顶层 `@Test` 与套件测试；C# 裁剪 `.` 与参数）。通用规则层 `util.go` 仅调用 `lang.ReportMatcherFor`，不保留语言特定分隔符硬编码。
   - 被否决的方案：在 `rules/builtin/util.go` 中按扩展名或启发式继续堆叠 `if strings.Contains(name, " > ")` 特判。该方案违反“语言特性收口在 `MOD-14`”的架构边界。

3. **覆盖率采集与正式测试报告隔离（IF-040）**：
   - `IF-040 Coverer` 约定任何语言的覆盖率采集均不得覆盖、截断或删除正式 `testReports` 文件；Rust 在 `internal/lang/rust/cover.go` 中为 `cargo llvm-cov nextest` 使用独立临时目录/临时配置或重定向输出，避免触碰正式 JUnit 报告路径。
   - 被否决的方案：在采集前备份并在采集后恢复正式报告文件。该方案在进程被中断时会丢失或损坏正式报告，不如源头输出隔离可靠。

4. **提交行数上限豁免非手写文件（`commit.03`）**：
   - `commit.03` 豁免 `lang.IsLockfile(path)` 匹配的语言依赖锁文件以及首行含 `@generated`、`DO NOT EDIT` 或 `Code generated` 的自动生成文件；正文非首行出现上述字样的普通文件不获豁免。
   - 被否决的方案：在 `commit_03.go` 硬编码各语言锁文件名，或引入特定托管平台专有属性约定。前者违反语言收口原则，后者增加不必要的外部平台耦合。

5. **冒烟测试自动管理 `start` 进程组（IF-032）**：
   - 保持 `IF-032 Smoke` 签名不变；当 `start` 非空且不以 `none:` 开头时，在独立进程组启动 `start`，按重试间隔循环执行 `smoke` 直到成功或超时（默认 15s），退出前先发 SIGTERM 宽限再 SIGKILL 终止整个进程组。
   - 被否决的方案：要求项目把后台启动与 `trap kill` 写进 `smoke` 命令字符串。该做法难以跨平台且容易遗留孤儿进程。

6. **高熵密钥检测区分代码标识符与值上下文（`sec.02`）**：
   - `secret.entropy` 仅对值上下文（引号字符串字面量、配置与键值赋值右侧、凭据 URL）或非声明标识符执行高熵判定，跳过跨语言声明标识符（`fn`/`func`/`def`/`type`/`struct`/`class`/`enum`/`interface`/`trait`/`const`/`let`/`var` 后的标识符）以及含 `_AC_`/`_IF_`/`_EXT_` 的追溯标识符；测试文件字符串字面量中的真实密钥仍检出。
   - 被否决的方案：直接豁免所有测试文件或仅针对单一语言关键字特判。前者会漏报测试中的真实密钥泄露，后者缺乏跨语言通用性。

7. **明确不引入的配置冗余与平台耦合**：
   - 不新增 `tools.<lang>.workdir` 同义字段，统一沿用 `FR-061` 已实现的 `tools.<lang>.cwd` 避免配置二义性。
   - 不在框架内硬编码特定操作系统或包管理器路径（如 macOS Homebrew `/opt/homebrew/opt/llvm@<major>/bin`），工具链伴随二进制继续通过标准环境变量（`LLVM_COV`、`LLVM_PROFDATA`）与 `PATH` 解析。

## 后果

- 新增语言（`EXT-01`）只需在自身语言包中实现 `Artifacts` 与 `ReportMatcher`，即可自动获得门禁/扫描目录忽略、依赖锁文件提交豁免与测试框架报告匹配能力，无需修改 `workspace`、`gate` 或 `rules/builtin`。
- `MOD-09`、`MOD-14` 新增 `IF-065`、`IF-066`、`IF-067` 均为增量接口，对既有接口与 `harness.json` 完全向后兼容。
