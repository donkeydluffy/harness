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

### T-001 CLI 骨架与 PRD 编号、必填字段检查
- Status: Done
- Covers: AC-003-1, AC-003-2, AC-003-4, NFR-004
- Design: FLOW-01, IF-001, IF-002, IF-009, IF-010, IF-011, IF-012, IF-013, IF-014, IF-022, ADR-001, ADR-002, ADR-007
- Flow: FLOW-01
- Scope: go.mod, cmd/harness/**, internal/cli/**, internal/app/app.go, internal/app/check.go, internal/model/**, internal/workspace/**, internal/rules/engine/**, internal/rules/builtin/registry.go, internal/rules/builtin/registry_test.go, internal/rules/builtin/util.go, internal/rules/builtin/prd_01.go, internal/rules/builtin/testdata/prd.01/**, internal/rules/builtin/prd_02.go, internal/rules/builtin/testdata/prd.02/**, internal/app/prd_integration_test.go, internal/app/testdata/prd/**
- Depends: 

端到端骨架（prd.02 同时实现 Release、Current-Release 与 NFR Type 字段校验，AC-003-5 的追溯部分在 T-006 验收）：model 解析器、workspace 加载配置与产物、engine 注册与运行（含样本自检与修复建议必填）、app.Check、`harness check [--json]` 与退出码 0/1/2。完成后 `harness check prd.01 prd.02` 可检查本仓库。engine 附 `TestExample_EXT_03` 示例规则测试。

### T-002 锁文件、`harness lock` 与需求变更追踪
- Status: Done
- Covers: FR-004, AC-003-3, AC-019-3
- Design: FLOW-10, IF-005, IF-006, IF-023, ADR-004
- Flow: FLOW-01
- Scope: internal/lock/**, internal/workspace/**, internal/cli/**, internal/app/lock.go, internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/prd_03.go, internal/rules/builtin/testdata/prd.03/**, internal/rules/builtin/prd_08.go, internal/rules/builtin/testdata/prd.08/**, internal/app/lock_integration_test.go, internal/app/testdata/lock/**
- Depends: T-001

规范化与哈希、锁文件读写（键排序、逐字节稳定）、`harness lock`（检查通过才写，保留批准与阶段）、prd.03 编号不得消失或复用、prd.08 CHG 与哈希差异一致。

### T-003 澄清记录、验收用例与需求文本质量
- Status: Done
- Covers: FR-002, AC-019-1, AC-019-2, FR-040
- Design: FLOW-01, IF-014
- Flow: FLOW-01
- Scope: internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/prd_04.go, internal/rules/builtin/testdata/prd.04/**, internal/rules/builtin/prd_05.go, internal/rules/builtin/testdata/prd.05/**, internal/rules/builtin/prd_06.go, internal/rules/builtin/testdata/prd.06/**, internal/rules/builtin/prd_07.go, internal/rules/builtin/testdata/prd.07/**, internal/rules/builtin/prd_09.go, internal/rules/builtin/testdata/prd.09/**, internal/rules/builtin/prd_10.go, internal/rules/builtin/testdata/prd.10/**, internal/app/clarify_integration_test.go, internal/app/testdata/clarify/**
- Depends: T-002

三章齐全、Open 待澄清项阻止 Approved、澄清记录按轮次且每轮不超过 5 问、用例编号与 N 加 B/E、模糊词（跳过代码格式）、Quantitative NFR 含数值与单位。

### T-004 统一语言一致性
- Status: Done
- Covers: FR-005
- Design: FLOW-01, IF-014
- Flow: FLOW-01
- Scope: internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/term_01.go, internal/rules/builtin/testdata/term.01/**, internal/rules/builtin/term_02.go, internal/rules/builtin/testdata/term.02/**, internal/app/term_integration_test.go, internal/app/testdata/term/**
- Depends: T-003

### T-005 架构产物校验
- Status: Done
- Covers: FR-006, AC-033-2
- Design: FLOW-01, MOD-03, IF-002, IF-014
- Flow: FLOW-01
- Scope: internal/model/**, internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/arch_01.go, internal/rules/builtin/testdata/arch.01/**, internal/rules/builtin/arch_02.go, internal/rules/builtin/testdata/arch.02/**, internal/rules/builtin/arch_03.go, internal/rules/builtin/testdata/arch.03/**, internal/app/arch_integration_test.go, internal/app/testdata/arch/**
- Depends: T-004

模块、接口、流程、扩展点必填字段与模块路径不重叠，依赖无环，流程步骤与依赖一致。

### T-006 需求到设计追溯与覆盖矩阵
- Status: Done
- Covers: FR-007, AC-003-5
- Design: FLOW-01, IF-014, IF-022
- Flow: FLOW-01
- Scope: internal/cli/**, internal/app/trace.go, internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/trace_01.go, internal/rules/builtin/testdata/trace.01/**, internal/rules/builtin/trace_02.go, internal/rules/builtin/testdata/trace.02/**, internal/rules/builtin/trace_03.go, internal/rules/builtin/testdata/trace.03/**, internal/app/trace_integration_test.go, internal/app/testdata/trace/**
- Depends: T-005

trace.01 ~ trace.03 与 `harness trace --format md|json`。完成后退役原型脚本 selfcheck.py。

### T-007 git 访问与架构决策记录检查
- Status: Done
- Covers: FR-010
- Design: FLOW-01, IF-007, IF-009, IF-014
- Flow: FLOW-01
- Scope: internal/vcs/**, internal/workspace/**, internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/adr_01.go, internal/rules/builtin/testdata/adr.01/**, internal/rules/builtin/adr_02.go, internal/rules/builtin/testdata/adr.02/**, internal/rules/builtin/adr_03.go, internal/rules/builtin/testdata/adr.03/**, internal/app/adr_integration_test.go, internal/app/testdata/adr/**
- Depends: T-006

vcs 通过 `git` 命令实现提交范围、改动、指定版本文件；adr.03 判断模块增删、依赖变化、扩展点变化是否在同一提交中被 ADR 引用。

### T-008 测试报告解析、Go 语言包与集成测试追溯
- Status: Done
- Covers: FR-020
- Design: FLOW-01, IF-003, IF-004, IF-008, IF-009, IF-014
- Flow: FLOW-01
- Scope: internal/testreport/**, internal/lang/**, internal/workspace/**, internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/test_01.go, internal/rules/builtin/testdata/test.01/**, internal/rules/builtin/test_02.go, internal/rules/builtin/testdata/test.02/**, internal/app/tests_integration_test.go, internal/app/testdata/tests/**
- Depends: T-007

JUnit XML 与 `go test -json` 解析；Go 语言包（注释提取、`*_integration_test.go` 判定为集成测试）；test.01、test.02。lang 附 `TestExample_EXT_01` 示例语言测试。完成后本仓库的测试报告写入 `.harness/reports/`。

### T-009 技术债登记检查
- Status: Done
- Covers: FR-031
- Design: FLOW-01, IF-003, IF-014
- Flow: FLOW-01
- Scope: internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/debt_01.go, internal/rules/builtin/testdata/debt.01/**, internal/rules/builtin/debt_02.go, internal/rules/builtin/testdata/debt.02/**, internal/rules/builtin/debt_03.go, internal/rules/builtin/testdata/debt.03/**, internal/app/debt_integration_test.go, internal/app/testdata/debt/**
- Depends: T-008

### T-010 扩展场景与扩展点规则
- Status: Done
- Covers: AC-033-1, AC-033-3, AC-033-4
- Design: FLOW-01, IF-014
- Flow: FLOW-01
- Scope: internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/prd_11.go, internal/rules/builtin/testdata/prd.11/**, internal/rules/builtin/arch_04.go, internal/rules/builtin/testdata/arch.04/**, internal/rules/builtin/arch_05.go, internal/rules/builtin/testdata/arch.05/**, internal/app/ext_integration_test.go, internal/app/testdata/ext/**
- Depends: T-009

### T-011 任务列表检查
- Status: Done
- Covers: AC-011-1, AC-011-2, AC-011-3, AC-011-4, AC-011-6, AC-034-2
- Design: FLOW-01, IF-014, ADR-008
- Flow: FLOW-01
- Scope: internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/task_01.go, internal/rules/builtin/testdata/task.01/**, internal/rules/builtin/task_02.go, internal/rules/builtin/testdata/task.02/**, internal/rules/builtin/task_03.go, internal/rules/builtin/testdata/task.03/**, internal/rules/builtin/task_04.go, internal/rules/builtin/testdata/task.04/**, internal/rules/builtin/task_05.go, internal/rules/builtin/testdata/task.05/**, internal/rules/builtin/task_06.go, internal/rules/builtin/testdata/task.06/**, internal/app/task_integration_test.go, internal/app/testdata/task/**
- Depends: T-010

task.02 按 ADR-008 判定覆盖：FR 被直接关联，或其每条 Active AC 都被关联。完成后本文件由 `harness check task` 校验。

### T-012 提交检查
- Status: Done
- Covers: AC-013-1, AC-013-2, AC-013-4, AC-034-1
- Design: FLOW-09, IF-007, IF-014, IF-022, ADR-008
- Flow: FLOW-01
- Scope: internal/cli/**, internal/app/check.go, internal/workspace/workspace.go, internal/rules/builtin/registry.go, internal/rules/builtin/registry_test.go, internal/rules/builtin/util.go, internal/rules/builtin/commit_01.go, internal/rules/builtin/testdata/commit.01/**, internal/rules/builtin/commit_02.go, internal/rules/builtin/testdata/commit.02/**, internal/rules/builtin/commit_03.go, internal/rules/builtin/testdata/commit.03/**, internal/rules/builtin/commit_04.go, internal/rules/builtin/testdata/commit.04/**, internal/app/commit_integration_test.go, internal/app/testdata/commit/**
- Depends: T-011

`harness check commits <范围>`；commit.02 豁免产物文件和生成文件。

### T-013 人工批准与批准有效性
- Status: Done
- Covers: AC-037-1, AC-037-3
- Design: FLOW-08, IF-005, IF-006, IF-024
- Flow: FLOW-01
- Scope: internal/cli/**, internal/app/approve.go, internal/workspace/approval.go, internal/lock/**, internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/approve_01.go, internal/rules/builtin/testdata/approve.01/**, internal/app/approve_integration_test.go, internal/app/testdata/approve/**
- Depends: T-012

`harness approve <产物>` 要求交互式终端并确认，写入批准人、时间、哈希；approve.01 内容与批准哈希不一致时视为 Draft。完成后用户在终端补录 PRD 与架构的批准。

### T-014 流程阶段定义与推进
- Status: Done
- Covers: AC-045-1, AC-045-2
- Design: FLOW-08, IF-015, IF-016, IF-024, ADR-005
- Flow: FLOW-08
- Scope: internal/phase/**, internal/lock/**, internal/cli/**, internal/app/phase.go, internal/app/app.go, internal/app/approve.go, internal/app/phase_integration_test.go, internal/app/testdata/phase/**
- Depends: T-013

内置四个阶段 JSON、项目配置合并、phase.01（由 phase 模块注册）、`harness phase list|next`（交互式终端、退出与进入规则通过）。AC-045-3 的 `phase next` 在本任务实现并写测试，但其 E3（门禁拒绝代理改阶段）依赖门禁，整条 AC 由 T-016 关联。phase 附 `TestExample_EXT_04` 示例阶段测试。

### T-015 阶段前置条件与任务完成定义
- Status: Done
- Covers: FR-038, FR-039, AC-024-2
- Design: FLOW-01, IF-014, ADR-008
- Flow: FLOW-01
- Scope: internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/test_02.go, internal/app/task_integration_test.go, internal/rules/builtin/task_07.go, internal/rules/builtin/testdata/task.07/**, internal/rules/builtin/task_08.go, internal/rules/builtin/testdata/task.08/**, internal/app/dod_integration_test.go, internal/app/testdata/dod/**
- Depends: T-014

task.07：InProgress 任务要求 PRD 与所引用设计的批准有效、关联需求无 Open 待澄清项。task.08：Done 任务所关联条目涉及的用例全部 passed、全量检查通过、进度文件有记录。

### T-016 写操作门禁与 Claude Code 适配器
- Status: Done
- Covers: AC-012-1, AC-012-2, AC-012-5, AC-037-2, AC-045-3, AC-045-4
- Design: FLOW-02, FLOW-03, IF-017, IF-018, IF-019, IF-025, ADR-003, ADR-006
- Flow: FLOW-02
- Scope: go.mod, go.sum, internal/gate/**, internal/adapter/**, internal/cli/**, internal/app/gate.go, internal/app/gate_integration_test.go, internal/app/testdata/gate/**
- Depends: T-015

gate.protect、gate.artifact、gate.write；Bash 命令用 mvdan.cc/sh 事前解析，事后快照比对与回滚（大于 1 MiB 只报告）；claudecode 适配器解码 PreToolUse、编码 deny，无法解析即拒绝；`harness gate`。adapter 附 `TestExample_EXT_02` 示例适配器测试。

### T-017 安全边界
- Status: Done
- Covers: FR-025
- Design: FLOW-02, IF-017
- Flow: FLOW-02
- Scope: internal/gate/**, internal/app/gate.go, internal/app/security_integration_test.go, internal/app/testdata/security/**
- Depends: T-016

gate.sensitive、gate.secret、gate.command；敏感路径、密钥规则、危险命令可配置。

### T-018 写后检查、会话结束检查与会话开始注入
- Status: Done
- Covers: AC-012-3, AC-012-4, AC-024-1, AC-024-3
- Design: FLOW-04, FLOW-05, FLOW-06, IF-012, IF-017, IF-019, IF-025
- Flow: FLOW-05
- Scope: internal/gate/**, internal/adapter/**, internal/cli/**, internal/rules/engine/engine.go, internal/app/gate.go, internal/app/session_integration_test.go, internal/app/testdata/session/**
- Depends: T-017

PostToolUse 写产物后按类型运行规则并反馈；Stop 全量检查，连续阻止 3 次后放行并写进度文件；SessionStart 注入阶段、InProgress 任务、未通过检查、Open 待澄清项、冒烟测试结果。

### T-019 项目初始化与产物模板
- Status: Done
- Covers: FR-001, AC-N002-2, NFR-005
- Design: FLOW-07, IF-020, IF-021, IF-026
- Flow: FLOW-07
- Scope: internal/scaffold/**, internal/lang/**, internal/cli/**, internal/app/init.go, internal/app/init_integration_test.go, internal/app/testdata/init/**
- Depends: T-018

go:embed 模板；`harness init --lang go` 生成产物骨架、harness.json、Claude Code hook 配置；重复执行不覆盖已修改文件并列出跳过的文件。

### T-020 流程 skill 集
- Status: Done
- Covers: FR-016, AC-011-5, AC-033-5
- Design: MOD-13, IF-020, IF-026, FLOW-07
- Flow: FLOW-07
- Scope: internal/scaffold/templates/skills/**, internal/scaffold/scaffold.go, internal/scaffold/skills_integration_test.go, internal/app/init_integration_test.go
- Depends: T-019

clarify、change、architect、plan、implement、test 六个 skill；每个声明结束前运行的 `harness check` 子命令；静态测试校验声明存在、测试命名约定与 test.01 的提取规则一致。

### T-021 git hook、CI 模板与生成文件一致性
- Status: Done
- Covers: AC-013-3, AC-043-1, AC-041-2
- Design: FLOW-07, IF-020, IF-021
- Flow: FLOW-07
- Scope: internal/scaffold/**, internal/app/init.go, internal/app/app.go, internal/app/init_integration_test.go, internal/app/session_integration_test.go, internal/cli/init.go, internal/cli/cli.go, internal/app/ci_integration_test.go, internal/app/testdata/ci/**
- Depends: T-020

commit-msg、pre-commit hook；GitHub Actions 与 GitLab CI 模板运行 `harness check` 和 `harness check commits`；cfg.02（由 scaffold 模块注册）。

### T-022 门禁配置锁定与 CI 检查步骤
- Status: Done
- Covers: AC-041-1, AC-043-2
- Design: FLOW-01, IF-014
- Flow: FLOW-01
- Scope: internal/workspace/lockitems.go, internal/rules/builtin/prd_08.go, internal/app/session_integration_test.go, internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/cfg_01.go, internal/rules/builtin/testdata/cfg.01/**, internal/rules/builtin/ci_01.go, internal/rules/builtin/testdata/ci.01/**, internal/app/cfg_integration_test.go, internal/app/testdata/cfg/**
- Depends: T-021

### T-023 扩展场景回归：新增阶段与新增规则
- Status: Done
- Covers: NFR-008, NFR-009
- Design: FLOW-09, EXT-03, EXT-04
- Scope: internal/app/extdemo_integration_test.go, internal/app/testdata/extdemo/**
- Depends: T-022

在临时 git 仓库中按 EXT-04、EXT-03 各做一次示例扩展提交，验证只改允许路径时 commit.04 通过、改动封闭模块时失败。

### T-024 确定性与无网络访问
- Status: Done
- Covers: NFR-001
- Design: FLOW-01, ADR-001
- Scope: internal/app/determinism_integration_test.go, internal/app/testdata/determinism/**
- Depends: T-023

静态测试：除 audit 包外不得引入网络包；全部检查子命令在禁用网络时结果一致。

### T-025 性能基准
- Status: Done
- Covers: NFR-003
- Design: FLOW-01, FLOW-02
- Scope: internal/app/perf_integration_test.go, internal/app/testdata/perf/**
- Depends: T-024

生成 5000 个源文件、200 个任务的样例仓库；PreToolUse 门禁 p95 < 200ms，全量检查 < 10s，50000 行 PRD 的 `harness check prd` < 2s。

### T-026 自举：本仓库启用 harness
- Status: Done
- Covers: FR-017
- Design: FLOW-01, FLOW-07
- Scope: internal/rules/builtin/util.go, internal/app/bootstrap_integration_test.go, internal/app/testdata/bootstrap/**
- Depends: T-025

对本仓库执行 `harness init`，提交生成文件与锁文件，启用 hook 与 CI；集成测试对仓库根目录运行 `harness check` 并校验 hook 配置存在。

### T-027 跨平台构建与发布
- Status: Done
- Covers: AC-N002-1, AC-N002-3
- Design: MOD-01, ADR-001, FLOW-07
- Scope: cmd/harness/**, .goreleaser.yaml, .github/workflows/release.yml, internal/scaffold/**, internal/app/ci_integration_test.go, internal/app/cfg_integration_test.go
- Depends: T-026

6 个平台交叉编译、GitHub Release 附校验和、Homebrew tap formula。需要 GitHub 仓库与 tap 仓库，发布前由用户确认。

### T-028 门禁修复：纯赋值命令崩溃与路径误判为密钥
- Status: Done
- Covers: AC-012-2, AC-025-2
- Design: FLOW-02
- Flow: FLOW-02
- Scope: internal/gate/**, internal/app/gate_integration_test.go, internal/app/security_integration_test.go
- Depends: T-026

T-027 期间发现：只含变量赋值的命令（如 `d=$(mktemp -d)`）使门禁 panic 并以退出码 2 拒绝命令；secret.entropy 把含大小写与数字的长路径当作密钥（DEBT-006）。T-027 在本任务完成前为 Blocked。

### T-029 解析测试不再断言本仓库产物的固定数量
- Status: Done
- Covers: AC-003-1
- Design: IF-001
- Scope: internal/model/model_test.go
- Depends: T-028

`TestParseRepoArtifacts_IF_001` 用固定数字断言本仓库的需求、模块、接口、任务数量，新增 T-028 后失败。改为下限断言，测试只保证本仓库产物能无诊断地解析。

### T-030 找不到 harness 二进制时 hook 失败即阻断（DEBT-004）
- Status: Done
- Covers: AC-012-5
- Design: IF-019, FLOW-02
- Flow: FLOW-02
- Scope: internal/adapter/**, internal/app/hookcmd_integration_test.go
- Depends: T-029

生成的 hook 命令先检查 harness 是否可执行：PreToolUse 找不到时输出拒绝，SessionStart 注入"harness 未安装"，PostToolUse 与 Stop 不阻止。

### T-031 门禁允许删除不属于任何模块的生成文件（DEBT-009）
- Status: Done
- Covers: AC-012-2
- Design: FLOW-02
- Flow: FLOW-02
- Scope: internal/gate/**, internal/workspace/generated.go, internal/app/gate_integration_test.go
- Depends: T-030

代理可按 cfg.02 的修复办法删除生成文件，再由单独一次 `harness init` 写回；写入其他内容仍按范围判定。

### T-032 报告失败的测试与剩余的解析诊断（DEBT-008、DEBT-002、DEBT-003）
- Status: Done
- Covers: AC-039-2, AC-003-1
- Design: MOD-05
- Scope: internal/rules/builtin/**
- Depends: T-031

新增规则：测试报告中有失败的测试时报告测试名；报告 PRD 与进度文件中尚无规则输出的解析诊断。task.08 改用 `engine.FullCheck`。

### T-033 harness init 忽略门禁运行时目录（DEBT-005）
- Status: Done
- Covers: AC-001-1
- Design: FLOW-07
- Scope: internal/scaffold/**, internal/app/init_integration_test.go
- Depends: T-032

init 写入 `.harness/.gitignore`，忽略门禁的 `snap/`、`session/` 与它自身：不改项目根目录的 `.gitignore`，不需要提交；已有项目重新运行 `harness init` 即补上。

### T-034 测试包构建失败记为失败结果（DEBT-011）
- Status: Done
- Covers: AC-020-2
- Design: IF-008
- Scope: internal/testreport/**
- Depends: T-033

`go test -json` 中某个包失败、而该包没有任何失败的测试时（构建失败、TestMain 失败、测试外的 panic、超时），解析结果增加一条该包的失败记录，由 test.03 报告。

### T-035 门禁解析命令时跟随 cd（DEBT-012）
- Status: Done
- Covers: AC-012-2
- Design: FLOW-02
- Flow: FLOW-02
- Scope: internal/gate/**, internal/app/gate_integration_test.go
- Depends: T-034

同一条命令中字面量的 `cd <目录>` 之后，相对路径按该目录解析；`cd` 的目标无法静态判定时，之后的写入交给命令后比对。

### T-036 secret.entropy 不把由单词拼成的标识符判为密钥（DEBT-013）
- Status: Done
- Covers: AC-025-2
- Design: FLOW-02
- Scope: internal/gate/**, internal/app/security_integration_test.go
- Depends: T-035

计算熵之前排除标识符形状的 token：只含字母、数字、下划线，按大小写边界、字母数字边界与 `_` 切开后至少 3 段，且大部分字母落在 3 个字符以上的段中。随机密钥切开后多为一两个字符的碎片，仍按熵判定。

### T-037 需求提交使用 Change 尾注
- Status: Done
- Covers: AC-013-5
- Design: FLOW-09, IF-014
- Flow: FLOW-01
- Scope: internal/rules/builtin/commit_01.go, internal/rules/builtin/testdata/commit.01/**, internal/app/commit_integration_test.go
- Depends: T-036

commit.01 接受只改 `docs/` 与 `harness.lock` 的提交用一个 `Change: CHG-n` 尾注代替 Task 尾注；Change 尾注引用的 CHG 须在变更日志中存在，不能与 Task 尾注同时出现。

### T-038 需求取代关系（Replaces / Replaced-By）
- Status: Done
- Covers: AC-003-6
- Design: FLOW-01, IF-014, IF-022
- Flow: FLOW-01
- Scope: internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/rules/builtin/prd_02.go, internal/rules/builtin/prd_12.go, internal/rules/builtin/trace_01.go, internal/rules/builtin/task_02.go, internal/rules/builtin/test_02.go, internal/rules/builtin/testdata/prd.12/**, internal/rules/builtin/trace_03.go, internal/rules/builtin/testdata/trace.03/**, internal/app/prd_integration_test.go, internal/app/testdata/prd/**
- Depends: T-037

被取代的条目在取代者的 Release 不大于 Current-Release 时按 Removed 判定：覆盖检查不再要求它，trace.03 报告对它的引用。新增 prd.12 校验 `Replaces` 与 `Replaced-By` 互相对应、引用存在、被取代者的 Release 小于取代者。


### T-039 门禁以项目根判定，命令从代理的当前目录解析（DEBT-015）
- Status: Done
- Covers: AC-012-2, AC-025-4
- Design: FLOW-02, FLOW-03, IF-017, IF-018, IF-019
- Flow: FLOW-02
- Scope: internal/cli/gate.go, internal/app/gate.go, internal/gate/**, internal/adapter/**, internal/app/gate_integration_test.go
- Depends: T-037

适配器在 Request 中填写 Root（从 hook 输入的 cwd 向上查找的项目根）与 Cwd；`harness gate` 以 Root 加载快照、保存命令前快照与会话状态，Root 为空时退回进程当前目录；命令中的相对路径从 Cwd 开始解析。回归测试：shell 停在子目录时，写 `../harness.lock` 被拒绝，命令前快照建在仓库根的 `.harness/` 下。

## Release 2

各任务实现新接口时，在实现处加 `// harness:IF-n` 锚点（formats.md 第 8 节），并为接口写测试名含其编号的单元测试（如 `TestUnits_IF_027`）；任务涉及已有模块时，顺带补齐这些模块中接口的锚点与单元测试。T-048、T-049 的规则依赖这些锚点与测试。

### T-040 版本信息
- Status: Done
- Covers: FR-049
- Design: MOD-18, IF-037, FLOW-07
- Flow: FLOW-07
- Scope: internal/version/**, internal/cli/**, .goreleaser.yaml, internal/scaffold/scaffold.go, internal/scaffold/rule.go, internal/scaffold/*_test.go, internal/app/version_integration_test.go
- Depends: T-039

`harness version` 与 `--version` 输出版本；发布构建经 -ldflags 注入版本号，`go install` 构建取模块版本或提交哈希（含 -dirty）。顺带为 IF-020、IF-021 补锚点与单元测试。

### T-041 按单位批准
- Status: Done
- Covers: AC-047-1, AC-047-2, AC-047-3
- Design: MOD-15, IF-027, IF-028, IF-029, IF-006, IF-011, IF-024, FLOW-08
- Flow: FLOW-08
- Scope: internal/approval/**, internal/lock/**, internal/rules/engine/**, internal/rules/builtin/approve_01.go, internal/rules/builtin/task_07.go, internal/rules/builtin/testdata/approve.01/**, internal/rules/builtin/testdata/task.07/**, internal/rules/builtin/registry.go, internal/app/**, internal/cli/**
- Depends: T-040

批准单位与哈希、批准链与状态（IF-027、IF-028），锁文件第 2 版的 `units`，`harness approve <路径、prd 或单位编号>` 显示差异并按单位记录。engine 的告警（Violation.Warn，不影响退出码）在此加入；approve.01 在锁文件为第 2 版时按单位列出未批准与失效项（告警），task.07 在第 2 版时按批准链判定。

### T-042 锁文件迁移
- Status: Done
- Covers: AC-047-6
- Design: IF-029, IF-006, IF-023, FLOW-10
- Flow: FLOW-10
- Scope: internal/approval/**, internal/lock/**, internal/app/**
- Depends: T-041

`harness lock` 把 Release 1 的按文件批准迁移为按单位批准，写审计记录；`phase` 字段由 T-054 删除（在此之前门禁仍按阶段判定产物写入）。在本仓库执行迁移后，任务需要按单位批准才能开工。

### T-043 门禁按批准链判定
- Status: Done
- Covers: AC-047-4, AC-047-5, AC-048-2, AC-048-3
- Design: IF-017, IF-028, IF-025, FLOW-02, FLOW-06
- Flow: FLOW-02
- Scope: internal/gate/**, internal/adapter/**, internal/approval/**, internal/phase/**, internal/app/**
- Depends: T-042

锁文件为第 2 版时：`docs/` 任何时候可写（去掉 gate.artifact），源码写入检查 InProgress 任务的批准链，会话开始注入批准状态摘要与建议的 skill。顺带为 IF-015 ~ IF-019、IF-025 补锚点与单元测试。

### T-044 声明式自定义规则
- Status: Done
- Covers: FR-054
- Design: MOD-17, IF-036, IF-013, IF-024, FLOW-08
- Flow: FLOW-08
- Scope: internal/rules/custom/**, internal/workspace/**, internal/lock/**, internal/app/**
- Depends: T-043

按 `harness.json` 的 rules 构造 required、enum、ref、forbid 四类规则；校验编号前缀、样本与批准单位类型；样本目录纳入锁文件；`approveFor` 的规则在批准该类单位时运行。

### T-045 外部工具运行器与 lint
- Status: Done
- Covers: AC-014-2, AC-014-3, AC-014-4, AC-014-5
- Design: MOD-16, IF-030, IF-031, IF-032, IF-033, IF-034, IF-038, FLOW-11
- Flow: FLOW-11
- Scope: internal/toolrun/**, internal/lang/**, internal/testreport/**, internal/workspace/**, internal/app/**, internal/cli/**, internal/rules/builtin/lint_01.go, internal/rules/builtin/cfg_03.go, internal/rules/builtin/testdata/lint.01/**, internal/rules/builtin/testdata/cfg.03/**, internal/rules/builtin/registry.go
- Depends: T-044

五种语言的语言配置包（IF-034）；toolrun 的 Lint、Unit、Smoke 运行器与报告读写；`harness check lint|unit|smoke`；规则 lint.01、cfg.03。Unit 的覆盖率采集在 T-049 接入 Go。

### T-046 启动与冒烟测试命令声明
- Status: Done
- Covers: AC-055-1
- Design: IF-010, IF-014, FLOW-01
- Flow: FLOW-01
- Scope: internal/workspace/**, internal/rules/builtin/smoke_01.go, internal/rules/builtin/testdata/smoke.01/**, internal/rules/builtin/registry.go, internal/app/**
- Depends: T-045

项目配置的 `start` 字段（`none: <原因>`）与规则 smoke.01；本仓库的 `harness.json` 补上 start（由人修改并登记 CHG）。

### T-047 init 与 CI：语言配置包、工具配置文件、固定版本
- Status: Done
- Covers: AC-014-1, AC-014-6, AC-014-7, AC-055-2, FR-051
- Design: IF-020, IF-021, IF-026, IF-034, IF-037, FLOW-07
- Flow: FLOW-07
- Scope: internal/scaffold/**, internal/lang/**, internal/app/**, internal/cli/**
- Depends: T-046

init 改用 IF-034 的语言配置包，缺失时生成工具配置文件；CI 模板依次运行 lint、unit、smoke、check、check commits；用户项目下载固定版本的发布归档并校验，没有发布版本号时拒绝（`--ci-version`）；cfg.02 按 CI 固定版本比对并提示升级。本仓库的 CI 配置用 `harness init` 重新生成。

### T-048 Go 接口锚点与签名快照
- Status: Done
- Covers: FR-052
- Design: IF-035, IF-039, IF-014, FLOW-01, FLOW-12
- Flow: FLOW-01
- Scope: internal/lang/**, internal/app/**, internal/cli/**, internal/workspace/**, internal/lock/**, internal/model/**, internal/rules/engine/**, internal/rules/builtin/**, internal/rules/custom/**, internal/vcs/**, internal/testreport/**, internal/approval/**
- Depends: T-047

Go Analyzer 的 Imports、Anchors、Resolve；`harness snapshot` 写 `docs/architecture/interfaces.txt`；规则 if.01 ~ if.04；锁文件的 `snapshot:IF-n`。补齐 FLOW-01 各模块的锚点。详细设计与代码签名不一致的接口，改设计或改代码，改设计时需人重新批准。

### T-049 单元测试追溯
- Status: Done
- Covers: FR-021
- Design: IF-031, IF-033, IF-035, IF-014, FLOW-11
- Flow: FLOW-11
- Scope: internal/lang/**, internal/toolrun/**, internal/testreport/**, internal/workspace/**, internal/app/**, internal/cli/**, internal/rules/builtin/unit_0*.go, internal/rules/builtin/testdata/unit.0*/**, internal/rules/builtin/registry.go
- Depends: T-048, T-057

Go Analyzer 的 Coverage；Unit 运行器按接口运行测试并统计模块覆盖率；规则 unit.01 ~ unit.03。补齐 IF-004、IF-022 ~ IF-026 的单元测试；模块覆盖率低于阈值时补测试。

### T-050 Go 模块依赖与封装
- Status: Done
- Covers: FR-053, FR-035
- Design: IF-035, IF-014, FLOW-01
- Flow: FLOW-01
- Scope: internal/lang/**, internal/rules/builtin/deps_0*.go, internal/rules/builtin/testdata/deps.0*/**, internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/app/**
- Depends: T-049, T-058

规则 deps.01 ~ deps.04：跨模块 import 须在 Depends 中且指向 Public，sourcePaths 内的源文件须有归属，Depends 中的模块须被使用。

### T-051 机械改动任务
- Status: Done
- Covers: FR-050
- Design: IF-035, IF-014, FLOW-09
- Flow: FLOW-09
- Scope: internal/lang/**, internal/rules/builtin/task_01.go, internal/rules/builtin/task_03.go, internal/rules/builtin/task_05.go, internal/rules/builtin/task_09.go, internal/rules/builtin/commit_03.go, internal/rules/builtin/commit_05.go, internal/rules/builtin/testdata/task.09/**, internal/rules/builtin/testdata/commit.05/**, internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/app/**
- Depends: T-050, T-059

`Kind: mechanical` 与 Rewrite 的声明（task.09）；task.03、task.05、commit.03 豁免机械改动任务；commit.05 逐行校验只改 import 路径与模块声明行。

### T-052 文档引用检查
- Status: Done
- Covers: FR-030
- Design: IF-007, IF-012, IF-014, IF-022, IF-009, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/doc_0*.go, internal/rules/builtin/testdata/doc.0*/**, internal/rules/builtin/registry.go, internal/rules/builtin/registry_test.go, internal/rules/builtin/util.go, internal/vcs/**, internal/workspace/**, internal/app/**, internal/cli/**
- Depends: T-051, T-060

规则 doc.02 ~ doc.05：受检 Markdown 行内代码中的路径、`harness` 子命令、编号引用，以及详细设计可能过期的告警；cli 把子命令名传入 CheckOptions。修正本仓库文档中被报告的过期引用。

### T-053 抑制注释登记
- Status: Done
- Covers: FR-042
- Design: IF-003, IF-014, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/supp_01.go, internal/rules/builtin/testdata/supp.01/**, internal/rules/builtin/registry.go, internal/app/**
- Depends: T-052

规则 supp.01：抑制注释同一行须引用 Open 的 DEBT。

### T-054 删除阶段（门禁、命令）
- Status: Done
- Covers: AC-048-1
- Design: IF-017, IF-024, FLOW-02
- Flow: FLOW-02
- Scope: internal/gate/**, internal/app/**, internal/cli/**
- Depends: T-053, T-062

去掉门禁、app、cli 中的阶段逻辑、对阶段模块的引用（含 phase.01 的注册与 AC-045 的测试）与 Release 1 的按文件批准分支；`harness phase` 提示已删除。Current-Release 为 1 时阶段需求仍生效，本任务与 T-055、T-061 在同一次推送中完成。

### T-055 删除阶段模块，Release 2 生效
- Status: Done
- Covers: FR-048
- Design: MOD-10, EXT-04
- Scope: internal/phase/**
- Depends: T-054, T-062

删除阶段模块的代码目录（app、cli、gate 中的引用由 T-054 去掉）；设计中的删除与 Current-Release 改为 2 随本任务一起提交。

### T-056 默认工具命令按语言配置包的输出格式解析
- Status: Done
- Covers: AC-014-3, AC-014-4
- Design: IF-030, IF-034
- Scope: internal/toolrun/**
- Depends: T-049

`harness init` 把各语言的默认命令写入 `tools`（AC-014-1），toolrun 却把 `tools` 中的命令一律按 `lines` 解析，`gofmt -l` 这类按文件名输出的默认命令因此查不出问题。`tools` 中的命令与语言配置包的默认命令相同时，沿用配置包声明的输出格式与安装提示。

### T-057 锁文件模块补单元测试
- Status: Done
- Covers: AC-021-3
- Design: MOD-06, IF-006
- Scope: internal/lock/lock_test.go
- Depends:

计入集成测试后 MOD-06 的行覆盖率为 87.6%，低于阈值 90%：`LastApproval`、`Read` 的读取失败与字段缺失、`Write` 的写入失败没有测试。T-049 的 unit.03 依赖本任务通过。

### T-058 脚手架去掉对阶段的引用
- Status: Done
- Covers: AC-016-1
- Design: MOD-13
- Scope: internal/scaffold/skills_integration_test.go, internal/scaffold/templates/githooks/pre-commit
- Depends:

scaffold 的非测试代码已不 import MOD-10，MOD-13 的 Depends 随 T-050 去掉 MOD-10，FLOW-07 也去掉 `MOD-13 -> IF-015`。剩下两处引用一并去掉：pre-commit 模板的检查列表中的 `phase`，skill 测试中注册阶段规则并逐个检查阶段 skill 的部分。T-055 删除 MOD-10 时不再涉及 scaffold。

### T-059 批准前检查不等待下游
- Status: Done
- Covers: AC-047-2
- Design: MOD-02, IF-024
- Scope: internal/app/approveunit.go, internal/app/api_test.go
- Depends: T-050

### T-060 脚手架模板的示例改为占位写法
- Status: Done
- Covers: AC-016-1
- Design: MOD-13
- Scope: internal/scaffold/templates/**
- Depends: T-059

skill 与产物骨架中的示例编号改为 `MOD-n`、`IF-n`、`T-n` 这类占位写法，尚未创建的产物路径不用行内代码，使 `harness init` 生成的项目通过 doc.02 ~ doc.04（AC-030-1/B4 由 T-052 验证）；本仓库的 `.claude/skills` 同步修改。

### T-061 锁文件去掉阶段字段
- Status: Done
- Covers: AC-048-1
- Design: IF-006, FLOW-10
- Flow: FLOW-10
- Scope: internal/lock/**, internal/app/**
- Depends: T-055

锁文件结构去掉 phase 字段（读到时忽略，`harness lock` 写出后消失），新建的锁文件为第 2 版，不再写出 Release 1 的按文件批准记录。

### T-062 Removed 的设计元素与历史记录
- Status: Done
- Covers: AC-007-5, AC-030-3
- Design: MOD-05, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/**, internal/app/**
- Depends: T-053

arch.01、trace.02、trace.03 不检查 Removed 的设计元素与 Superseded 的 ADR 自身，task.03 把 Removed 模块的 Paths 计入归属，task.03、task.05 不检查 Done 的任务；doc.04 在 ADR 与 Done 的任务中只检查编号存在；内置规则的 Covers 去掉已被取代的验收标准。

### T-063 skill 模板去掉阶段说明
- Status: Done
- Covers: FR-048
- Design: MOD-13
- Scope: internal/scaffold/templates/**
- Depends: T-055

plan、clarify、architect、implement 等 skill 模板中关于阶段的说明改为按批准状态的说法；本仓库的 `.claude/skills` 由人同步。

### T-064 完成定义不要求已被取代的用例
- Status: Done
- Covers: AC-003-6
- Design: MOD-05, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/**, internal/app/**
- Depends: T-061, T-062

task.08 计算 Done 任务应有集成测试的用例时，跳过已生效地被取代的需求与验收标准下的用例（与 test.02 一致）。

### T-065 ADR 的 Relates 可引用 Removed 的元素
- Status: Done
- Covers: AC-007-5
- Design: MOD-05, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/**, internal/app/**
- Depends: T-064

trace.03 检查 ADR 的 Relates 时只要求编号存在，不再报告 Removed、Superseded 与已被取代的引用（AC-007-5/B3）；其他设计元素照常检查。

### T-066 代码中阶段的残留
- Status: Done
- Covers: FR-048
- Design: MOD-02, MOD-04, MOD-05, MOD-06, MOD-09, FLOW-08
- Flow: FLOW-08
- Scope: internal/app/**, internal/lock/**, internal/rules/engine/**, internal/rules/builtin/**, internal/workspace/**
- Depends: T-065

去掉代码与测试中阶段的残留：注释中关于阶段的说法（覆盖类规则改为说明由 CI 中的全量检查保证）；"新增流程阶段"这一已被取代的扩展场景的测试；确定性测试中的 `harness phase list`；harness.json 中未使用的 `phases` 字段（存在时仍被忽略）。AC-048-1 要求的 `harness phase` 提示与锁文件中旧 `phase` 字段的处理及其测试保留。

### T-067 门禁去掉 harness phase next 的拦截
- Status: Done
- Covers: FR-048
- Design: MOD-11, IF-017, FLOW-02
- Flow: FLOW-02
- Scope: internal/gate/**, internal/app/**
- Depends: T-066

`harness phase next` 已不存在，门禁只拦截 harness approve；删除对应的测试断言。

### T-068 Lock 注释去掉第 1 版锁文件的过时说明
- Status: Done
- Covers: AC-047-6
- Design: MOD-02, IF-023
- Scope: internal/app/lock.go
- Depends: T-061

T-061 后 harness lock 写出的锁文件总是第 2 版，Lock 的注释仍写着"没有批准记录的第 1 版锁文件在 Release 2 生效前保持第 1 版"；改为与 IF-023 一致的说明，只改注释。

### T-069 architect skill 模板去掉多余的空格
- Status: Done
- Covers: FR-048
- Design: MOD-13
- Scope: internal/scaffold/templates/**
- Depends: T-063

T-063 改写 architect 模板的 description 时留下"依据已批准的需求 设计模块"，去掉多余的空格；本仓库的 `.claude/skills` 由人同步。

### T-070 命令后恢复前另存被覆盖的内容
- Status: Done
- Covers: AC-056-2
- Design: IF-018, FLOW-03
- Flow: FLOW-03
- Scope: internal/gate/**, internal/app/gate.go, internal/app/gate_integration_test.go
- Depends:
- Depends: T-069

IF-018 After 恢复或删除文件前把当前内容另存到 `.harness/session/restored/<时间>/<路径>`，Change 增加 Saved；恢复报告列出另存位置，受保护文件被恢复时提示由人在终端复制回去（DEBT-021）。

### T-071 批准等待正在执行的代理命令
- Status: Done
- Covers: AC-056-1
- Design: IF-024, IF-018, FLOW-08
- Flow: FLOW-08
- Scope: internal/app/**, internal/cli/terminal.go, internal/gate/snapshot.go
- Depends: T-070

新增 IF-018 Running；Terminal 增加 Notify；Approve 在列出待批准单位前与写入锁文件前检查正在执行的代理命令并等待，快照早于 10 分钟前时询问人（ADR-018）。

### T-072 进度文件"未完成"段的边界
- Status: Done
- Covers: AC-057-1
- Design: IF-017, FLOW-05
- Flow: FLOW-05
- Scope: internal/gate/**, internal/app/session_integration_test.go
- Depends: T-071

"未完成"段到下一个任意级别的标题结束，替换与清除不删掉段后的进度记录（DEBT-020）。

### T-073 门禁以最近的 harness.json 判定项目根
- Status: Done
- Covers: AC-058-1
- Design: IF-019, FLOW-02
- Flow: FLOW-02
- Scope: internal/adapter/**, internal/app/gate_integration_test.go
- Depends: T-072

适配器的项目根取最近的含 harness.json 的目录，其次 git 仓库根，不再看 docs/PRD.md（DEBT-019）。

### T-074 版本测试不依赖当前提交是否打了 tag
- Status: Done
- Covers: AC-049-1, AC-051-2
- Design: IF-026, IF-037, FLOW-07
- Flow: FLOW-07
- Scope: internal/app/version_integration_test.go, internal/app/initci_integration_test.go
- Depends: T-073

Go 从源码构建时，干净且被 tag 指向的提交取 tag 为模块版本。AC-049-1/N2 与 AC-051-2/E1 的测试在仓库本身中构建，HEAD 打了 v0.2.0 后版本输出为 0.2.0，发布流程的 go test 失败。改为在不带 tag 的仓库副本中构建（同 AC-049-1/B1）。

### T-075 集成测试的 harness 二进制不取 tag 版本
- Status: Done
- Covers: AC-051-3
- Design: IF-026, IF-037, FLOW-07
- Flow: FLOW-07
- Scope: internal/app/prd_integration_test.go
- Depends: T-074

TestMain 在被测仓库中构建 harness；提交被 tag 指向时二进制带发布版本，用 `--ci-version 0.2.0` 生成 CI 的 16 个集成测试触发 cfg.02 的版本不一致，v0.2.1 的发布流程失败。构建时加 `-buildvcs=false`，测试用二进制的版本固定为 dev。

### T-076 路径形状的 token 不按熵判定
- Status: Done
- Covers: AC-025-2
- Design: IF-017, FLOW-02
- Flow: FLOW-02
- Scope: internal/gate/**, internal/app/security_integration_test.go
- Depends: T-075

去掉开头的 `变量名=` 后，按 `/` 分出的每一段都是单词形状或十六进制串的 token 视为路径，不按熵判定；带 `/` 的 base64 密钥仍命中（DEBT-014）。

### T-077 写入目标含变量时交给命令后比对
- Status: Done
- Covers: AC-012-2
- Design: IF-017, FLOW-02
- Flow: FLOW-02
- Scope: internal/gate/**, internal/app/gate_integration_test.go
- Depends: T-076

`cp`、`mv`、`install`、`ln` 的最后一个操作数含变量时目标无法判定，不以前面的操作数代替（DEBT-016）。

### T-078 lint 不报告 .harness/ 下的文件
- Status: Done
- Covers: AC-014-4
- Design: IF-030, FLOW-11
- Flow: FLOW-11
- Scope: internal/toolrun/**, internal/app/lint_integration_test.go
- Depends: T-077

工具输出中 `.harness/` 下的文件丢弃，门禁快照中的未格式化副本不报为 lint.01（DEBT-022）。

### T-079 harness 自身仓库的 CI 构建前打临时 tag
- Status: Done
- Covers: AC-051-2
- Design: IF-020, IF-021, FLOW-07
- Flow: FLOW-07
- Scope: internal/scaffold/**, internal/app/initci_integration_test.go
- Depends: T-078

自身仓库的 CI 模板在构建 harness 之前给当前提交打轻量 tag v0.0.0（只在 CI 工作区），每次推送都按发布构建的版本运行测试（DEBT-023）。模板改动后本仓库的 `.github/workflows/harness.yml` 由人删除并重新运行 harness init 生成。

### T-080 钩子不带规则列表，init 替换旧版生成的钩子
- Status: Done
- Covers: AC-013-3
- Design: IF-020, IF-022, FLOW-07, FLOW-09
- Flow: FLOW-07
- Scope: internal/cli/**, internal/scaffold/**, internal/app/ci_integration_test.go
- Depends: T-079

`harness check pre-commit` 展开为提交前适用的产物规则；pre-commit 钩子模板改为调用它。Generate 写 git hook 时替换带生成标记的旧版钩子，没有标记的跳过（DEBT-018）。本仓库的 `.git/hooks/pre-commit` 由人重新运行 harness init 替换。

### T-081 CI 的 actions 升级到 Node 24 版本
- Status: Done
- Covers: AC-051-1, AC-N002-1
- Design: IF-020, FLOW-07
- Flow: FLOW-07
- Scope: internal/scaffold/**, .github/workflows/release.yml
- Depends: T-080

CI 模板与发布流程中的 `actions/checkout`、`actions/setup-go` 从 v4、v5 升级到 v7（Node 24），消除 Node 20 弃用告警。本仓库的 `.github/workflows/harness.yml` 由人删除后重新运行 harness init 生成。

### T-082 发布流程的 goreleaser-action 升级到 Node 24 版本
- Status: Done
- Covers: AC-051-1
- Design: FLOW-07
- Scope: .github/workflows/release.yml
- Depends: T-081

发布流程中的 `goreleaser/goreleaser-action` 从 v6 升级到 v7（Node 24），消除 v0.2.5 发布时剩下的 Node 20 弃用告警。

### T-083 Bash 命令失败时同样做命令后比对
- Status: Done
- Covers: AC-056-1, AC-012-5
- Design: IF-019, FLOW-03
- Flow: FLOW-03
- Scope: internal/adapter/**, internal/app/gate_integration_test.go, internal/app/approve_integration_test.go
- Depends: T-082

claudecode 适配器把 PostToolUseFailure 按 PostToolUse 处理：命令后比对并清除命令前快照，失败命令的写入同样受检；生成的 hook 配置增加 PostToolUseFailure（DEBT-024）。本仓库的 `.claude/settings.json` 由人删除后重新运行 harness init 生成。

### T-102 未完成任务引用的元素暂不做实现类检查
- Status: Done
- Covers: AC-011-7
- Design: IF-014, ADR-021, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/util.go, internal/rules/builtin/if_01.go, internal/rules/builtin/if_03.go, internal/rules/builtin/unit_01.go, internal/rules/builtin/deps_03.go, internal/rules/builtin/test_02.go, internal/rules/builtin/task_08.go, internal/rules/builtin/testdata/**, internal/app/task_integration_test.go, internal/app/dod_integration_test.go
- Depends: T-083

计划中的元素由任务列表算出（AC-011-7）：Design 中的接口与模块、Covers 中的需求与验收标准，引用它们的任务不全是 Done。if.01、if.03、unit.01、deps.03、test.02 与 task.08 的用例部分跳过计划中的元素。完成后本仓库 Release 3 的设计先于代码，提交不再被阻止。

### T-084 仓库中存在的路径不按熵判定
- Status: Done
- Covers: AC-025-2
- Design: IF-017, FLOW-02
- Flow: FLOW-02
- Scope: internal/gate/**, internal/app/security_integration_test.go
- Depends: T-102

secret.entropy 检查 Bash 命令时，相对项目根存在的文件或目录路径直接视为路径，不再按单词形状判定（"lightweight" 这类元音比例低的单词使长文件名被误判）。

### T-085 MOD-02 详细设计与代码核对
- Status: Done
- Covers: AC-030-4
- Design: MOD-02
- Scope: internal/app/**
- Depends: T-084

逐个核对 MOD-02 详细设计中的接口签名、职责说明与 `internal/app` 的现状，修正过期的描述；doc.05 不再告警。只改设计文档时不改代码。

### T-086 vcs 合并基点与工作区差异
- Status: Done
- Covers: AC-022-3, AC-023-1
- Design: IF-007
- Scope: internal/vcs/**
- Depends: T-085

IF-007 增加 MergeBase（`git merge-base HEAD <ref>`）与 DiffFiles（`git diff --numstat <rev>` 加未跟踪文件），供 test.06 与变异测试取相对基线的改动。

### T-087 Analyzer 拆出 Coverer，Resolve 接收所在文件
- Status: Done
- Covers: AC-008-1, AC-021-2
- Design: IF-035, IF-040, ADR-019, FLOW-11
- Flow: FLOW-11
- Scope: internal/lang/**, internal/toolrun/**, internal/workspace/**, internal/rules/builtin/deps_01.go, internal/rules/builtin/unit_01.go, internal/rules/builtin/unit_02.go, internal/rules/builtin/if_01.go, internal/rules/builtin/if_03.go, internal/rules/builtin/commit_05.go, internal/rules/builtin/util.go
- Depends: T-086

按 IF-035、IF-040 修改接口：Coverage 移入 Coverer，CovererFor 取代 unit.* 与 toolrun 中的 AnalyzerFor 判定；Resolve 增加 from 参数，Go 实现与调用处随之修改。行为不变，现有测试全部通过。

### T-088 TypeScript/JavaScript 的 import 与锚点
- Status: Done
- Covers: AC-008-1, AC-008-2, AC-008-4, AC-009-5, AC-018-1
- Design: IF-035, ADR-019, FLOW-01
- Flow: FLOW-01
- Scope: internal/lang/typescript/**, internal/lang/textscan/**, internal/app/deps_integration_test.go, internal/app/snapshot_integration_test.go
- Depends: T-087

按 MOD-14 的扫描规则实现 TypeScript/JavaScript 的 Analyzer：import、export from、require、动态 import 的字面量，相对路径解析（补全扩展名与 index），锚点后声明的签名。

### T-089 Python 的 import 与锚点
- Status: Done
- Covers: AC-008-1, AC-008-2, AC-008-4, AC-009-5, AC-018-1
- Design: IF-035, ADR-019, FLOW-01
- Flow: FLOW-01
- Scope: internal/lang/python/**, internal/lang/textscan/**, internal/app/deps_integration_test.go, internal/app/snapshot_integration_test.go
- Depends: T-088

实现 Python 的 Analyzer：import、from import、相对 import，按项目根与源码目录解析；`# harness:IF-n` 锚点后的 def、async def、class（含装饰器）签名。

### T-090 Java/Kotlin 的 import 与锚点
- Status: Done
- Covers: AC-008-1, AC-008-2, AC-008-4, AC-009-5, AC-018-1
- Design: IF-035, ADR-019, FLOW-01
- Flow: FLOW-01
- Scope: internal/lang/java/**, internal/lang/textscan/**, internal/app/deps_integration_test.go, internal/app/snapshot_integration_test.go
- Depends: T-089

实现 Java/Kotlin 的 Analyzer：import 与通配 import，包名按 `src/main/java`、`src/main/kotlin`、项目根解析为目录；锚点后的类、接口、方法签名（含注解）。

### T-091 C/C++ 的 include 与锚点
- Status: Done
- Covers: AC-008-1, AC-008-2, AC-008-3, AC-008-4, AC-009-5, AC-018-1
- Design: IF-035, ADR-019, FLOW-01
- Flow: FLOW-01
- Scope: internal/lang/cpp/**, internal/lang/textscan/**, internal/app/deps_integration_test.go, internal/app/snapshot_integration_test.go
- Depends: T-090

实现 C/C++ 的 Analyzer：带引号的 include 按所在目录与项目根解析，尖括号视为系统头文件；锚点后的函数原型、struct、class、typedef 签名。补充五种语言混合项目的依赖检查测试（AC-008-3）。

### T-092 protobuf 语言（新增语言的示例扩展）
- Status: Done
- Covers: NFR-006, AC-018-1
- Design: EXT-01, IF-003, IF-035
- Extends: EXT-01
- Scope: internal/lang/protobuf/**, internal/lang/registry.go
- Depends: T-091

按 EXT-01 新增 protobuf 语言：注释、`import "x.proto"`、`// harness:IF-n` 后的 service、rpc、message 签名。提交只改动语言包目录与注册表文件（AC-N006-1）。

### T-093 OpenAPI 契约与契约快照
- Status: Done
- Covers: AC-018-1, AC-018-2, AC-009-4, AC-N006-1
- Design: IF-004, IF-035, FLOW-12, FLOW-01
- Flow: FLOW-01
- Scope: internal/lang/lang.go, internal/lang/spec/**, internal/lang/openapi/**, internal/lang/registry.go, internal/workspace/**, internal/app/snapshot.go, internal/rules/builtin/if_03.go, internal/app/snapshot_integration_test.go, internal/app/ext_integration_test.go
- Depends: T-092

语言增加可选的 Patterns()，ForPath 先按文件名匹配；新增 openapi 语言，按缩进截取带 `x-harness-interface` 的 operation 作为签名，不引入 YAML 库。if.03 按设计代码块的语言选择分析器规范化设计签名，非 Go 接口的设计签名与代码不一致时同样失败（AC-009-4/E1）。补充 protobuf 与 OpenAPI 的快照集成测试，以及 T-092 提交范围的扩展点测试。

### T-094 依赖稳定性与扇出
- Status: Done
- Covers: AC-036-1, AC-036-2, AC-036-3
- Design: IF-014, IF-009, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/deps_05.go, internal/rules/builtin/deps_06.go, internal/rules/builtin/testdata/deps.05/**, internal/rules/builtin/testdata/deps.06/**, internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/workspace/**, internal/app/deps_integration_test.go
- Depends: T-093

新增 deps.05（不稳定度，Exempt-Stability 豁免须引用 ADR）与 deps.06（扇出），配置项 `stability` 由 workspace 读取。本仓库 MOD-02、MOD-05 的扇出超过默认上限：由人在 harness.json 中配置上限并新增说明原因的 ADR，或拆分模块，在本任务中决定。

### T-095 接口变更的失败信息附负责人
- Status: Done
- Covers: AC-009-1, AC-009-2, AC-009-3
- Design: IF-014, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/if_04.go, internal/rules/builtin/testdata/if.04/**, internal/app/snapshot_integration_test.go
- Depends: T-094

if.04 的失败信息为每个下游模块附上 Owner，没有 Owner 的标注"无负责人"；ADR 引用接口时同样视为已登记。

### T-096 harness codeowners
- Status: Done
- Covers: AC-009-6
- Design: IF-042, FLOW-13
- Flow: FLOW-13
- Scope: internal/app/codeowners.go, internal/app/codeowners_test.go, internal/app/codeowners_integration_test.go, internal/cli/cli.go
- Depends: T-095

按模块 Owner 生成 .github 目录下的 CODEOWNERS：模块路径归其 Owner，接口锚点所在文件加上下游模块的 Owner；第一行为生成标记，已有文件没有标记时不覆盖。

### T-097 Go 的测试检查器与 test.04、test.05
- Status: Done
- Covers: AC-022-1, AC-022-2
- Design: IF-041, ADR-020, FLOW-01
- Flow: FLOW-01
- Scope: internal/lang/spec/**, internal/lang/lang.go, internal/lang/golang/**, internal/rules/builtin/test_04.go, internal/rules/builtin/test_05.go, internal/rules/builtin/testdata/test.04/**, internal/rules/builtin/testdata/test.05/**, internal/rules/builtin/registry.go, internal/rules/builtin/util.go, internal/app/testeff_integration_test.go, internal/app/testreport_integration_test.go
- Depends: T-096

新增 IF-041 Inspector 与 Go 实现（测试函数、断言、恒真断言、跳过、mock 包）；test.04 检查被追溯测试的断言，test.05 检查接口单元测试不 mock 接口所属模块。本仓库现有测试中被判为无效的，在本任务中修正测试。

### T-098 其余语言的测试检查器
- Status: Done
- Covers: AC-022-1, AC-022-2
- Design: IF-041, ADR-020, FLOW-01
- Flow: FLOW-01
- Scope: internal/lang/typescript/**, internal/lang/python/**, internal/lang/java/**, internal/lang/cpp/**, internal/app/testeff_integration_test.go
- Depends: T-097

按 MOD-14 的识别表实现 TypeScript/JavaScript、Python、Java/Kotlin、C/C++ 的 Inspector。

### T-099 测试相对基线不被削弱
- Status: Done
- Covers: AC-022-3
- Design: IF-007, IF-041, ADR-020, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/test_06.go, internal/rules/builtin/testdata/test.06/**, internal/rules/builtin/registry.go, internal/workspace/**, internal/app/testeff_integration_test.go
- Depends: T-098

新增 test.06：取 HEAD 与 `baseline` 的合并基点，比较基点版本与工作区版本的被追溯测试，断言减少、删除、新增跳过时要求锁定之后新增的、引用对应用例或接口的 CHG。

### T-100 变异测试
- Status: Done
- Covers: AC-023-1, AC-023-2
- Design: IF-034, IF-043, IF-033, IF-038, ADR-020, FLOW-11
- Flow: FLOW-11
- Scope: internal/lang/**, internal/toolrun/**, internal/testreport/**, internal/app/run.go, internal/app/mutation_integration_test.go, internal/rules/builtin/mutation_01.go, internal/rules/builtin/testdata/mutation.01/**, internal/rules/builtin/registry.go, internal/cli/cli.go
- Depends: T-099

语言配置包增加 Mutation 工具，toolrun 对相对基线改动的源文件运行并写 mutation 报告，`harness check mutation` 运行后输出 mutation.01 的告警，退出码不受影响。

### T-101 Release 3 收尾：替换已被取代需求的引用，Current-Release 改为 3
- Status: Done
- Covers: AC-003-5
- Design: FLOW-01, ADR-020
- Flow: FLOW-01
- Scope: internal/app/deps_integration_test.go, internal/app/testeff_integration_test.go, internal/rules/builtin/test_06.go, internal/rules/builtin/testdata/test.06/**, internal/app/snapshot_integration_test.go, internal/app/snapshot.go, internal/workspace/interfaces.go, internal/lang/golang/analyzer.go, internal/rules/builtin/deps_01.go, internal/rules/builtin/deps_02.go, internal/rules/builtin/deps_03.go, internal/rules/builtin/if_01.go, internal/rules/builtin/if_02.go, internal/rules/builtin/if_03.go, internal/rules/builtin/if_04.go
- Depends: T-100

Release 2 的 Go 接口签名与 Go 模块依赖约束被 FR-009、FR-018、FR-008 取代：测试名、注释与设计 Covers 中对它们的引用改为对应的新编号，PRD 的 Current-Release 改为 3，test.06 的"新 CHG"改为按合并基点版本的 PRD 判断（ADR-020），全量检查通过后发布 v0.3.0（由人打 tag）。

### T-103 doc.04 检出只隔一个字符的相邻编号
- Status: Done
- Covers: AC-030-3
- Design: MOD-05, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/doc_04.go, internal/rules/builtin/testdata/doc.04/**, internal/app/docref_integration_test.go
- Depends: T-101

doc.04 的编号匹配不再消耗两侧的分隔字符，"、"这类单个字符隔开的两个编号都检查（DEBT-025）；修复后报出的 PRD 中 AC-014-1 对已被取代需求的引用改为取代者并登记 CHG。

### T-104 项目模型导出 JSON
- Status: Done
- Covers: AC-046-2
- Design: MOD-03, IF-050, ADR-023
- Scope: internal/model/**
- Depends: T-103

model.Export 按 formats.md 第 11 节输出实体、用例、术语、变更记录与依赖白名单（依赖白名单字段在 T-113 补上前为空数组），键排序，两次输出逐字节一致。

### T-105 外部命令规则
- Status: Done
- Covers: AC-046-2, AC-046-3, AC-046-6
- Design: MOD-17, IF-036, IF-050, ADR-023, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/custom/**, internal/workspace/lockitems.go, internal/app/custom_integration_test.go
- Depends: T-104

custom 支持 kind `command`：经 IF-050 把项目模型写入标准输入，解析标准输出的违规数组，退出码非 0、超时（默认 30 秒）或输出不合法时报告失败；样本同样先运行（AC-046-4/B1）；`rule:<编号>` 的锁文件哈希另含 files 匹配的脚本。formats.md 第 11 节写明外部命令不得联网（AC-046-6）。写入门禁不运行外部命令规则的集成测试（AC-046-2/B1）。

### T-119 if.04 对新增接口接受已有的登记
- Status: Done
- Covers: AC-009-1, AC-009-3
- Design: MOD-05, IF-011, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/if_04.go, internal/rules/builtin/testdata/if.04/**, internal/app/snapshot_integration_test.go
- Depends: T-105

锁文件中没有其快照的新增接口，任何引用它的 CHG 或未被取代的 ADR 都算登记，不要求是锁定之后新增的：设计阶段登记的 CHG 在实现前被一次 lock 计入锁文件后，后续实现的接口不再需要逐个补 CHG。修改签名与删除接口仍要求锁定之后新增的 CHG 或 ADR，Breaking 标注要求不变。

### T-106 事件日志
- Status: Done
- Covers: AC-028-2
- Design: MOD-19, IF-044, ADR-024
- Scope: internal/metrics/**
- Depends: T-119

metrics.Append 追加一行 JSON，超过 10 MB 先轮转为 events.1.jsonl；Tasks 为空时填入 InProgress 的任务。metrics.Read 按时间返回事件，含轮转的旧文件。

### T-107 检查与门禁记录事件
- Status: Done
- Covers: AC-028-2
- Design: MOD-01, IF-044, ADR-024, FLOW-01
- Flow: FLOW-01
- Scope: internal/cli/**, internal/app/events_integration_test.go, internal/metrics/**
- Depends: T-106

cli 在 check（含 pre-commit）与 gate 每次执行后追加事件：Trigger、Blocked、不是告警的违规的规则编号与文件、耗时；写入失败只在标准错误输出一行警告，输出与退出码不变。metrics.Append 首次写入时在 .harness/.gitignore 中补上事件日志，已有项目不必重新 init。

### T-108 规则统计 harness stats
- Status: Done
- Covers: AC-028-3
- Design: IF-045, ADR-024, FLOW-15, FLOW-01
- Flow: FLOW-15, FLOW-01
- Scope: internal/metrics/**, internal/cli/**, internal/app/app.go
- Depends: T-107

metrics.Summarize 统计 days 天内各规则的拦截次数、首次通过率与从未触发的规则；cli 增加 stats 子命令（`--days`，默认 30），Markdown 输出。集成测试在 internal/cli 中以进程内调用 cli.Main 进行。

### T-109 内置规则样本自测
- Status: Done
- Covers: AC-028-1
- Design: MOD-05, IF-013, IF-014
- Scope: internal/rules/builtin/registry_test.go, internal/rules/builtin/registry_integration_test.go
- Depends: T-108

registry 的自身测试按 AC-028-1 的用例命名：每条内置规则的违规与合规样本符合预期；缺少合规样本、违规样本未被报告时测试失败（以测试内构造的规则验证）。

### T-110 模块健康报告
- Status: Done
- Covers: AC-032-1, AC-032-2
- Design: IF-045, ADR-024, FLOW-15, FLOW-01
- Flow: FLOW-15, FLOW-01
- Scope: internal/metrics/**, internal/cli/**, internal/app/app.go
- Depends: T-109

metrics.Modules 按模块给出覆盖率与阈值、deps.* 违规数、test.04 与 test.05 违规数、Open 技术债数、未通过集成测试的验收用例数、近 30 天拦截次数；stats 子命令的 `--modules` 输出 Markdown 或 `--format json`，不支持的格式失败。

### T-111 性能测量
- Status: Done
- Covers: AC-027-2
- Design: IF-048, IF-038, IF-033, IF-009, ADR-026, FLOW-11
- Flow: FLOW-11
- Scope: internal/testreport/**, internal/toolrun/**, internal/workspace/**, internal/app/run.go, internal/app/perfcheck_integration_test.go, internal/rules/builtin/perf_01.go, internal/rules/builtin/perf_02.go, internal/rules/builtin/testdata/perf.01/**, internal/rules/builtin/testdata/perf.02/**, internal/rules/builtin/registry.go, internal/cli/cli.go
- Depends: T-110

toolrun.Perf 对声明了 Measure 的 NFR 运行 3 次取中位数，写 perf 报告；perf.01 比较阈值并检查报告是否过期，perf.02 检查 Measure 与 Threshold 成对、Threshold 格式。`harness check perf` 接入 IF-038。toolrun 中冒烟测试的注释改引用 AC-027-4。

### T-112 截图验收的测试报告
- Status: Done
- Covers: AC-027-3
- Design: IF-008, FLOW-01
- Scope: internal/app/screenshot_integration_test.go
- Depends: T-111

以 Playwright 风格的 JUnit 报告（测试名含验收用例编号）验证：通过的用例记为有通过的集成测试，失败的记为失败；不新增代码。

### T-120 deps.03 不报告指向计划中模块的依赖声明
- Status: Done
- Covers: AC-011-7
- Design: MOD-05, IF-011, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/deps_03.go, internal/rules/builtin/testdata/deps.03/**, internal/app/task_integration_test.go
- Depends: T-112

模块 Depends 中声明的模块在未完成任务的 Design 中（尚未实现）时，deps.03 不报告该声明为过时：设计先声明了新模块和对它的依赖，在实现它的任务完成前，其他任务的提交不被阻止。引用它的任务全部 Done 后照常检查。

### T-113 依赖白名单解析与 Go 依赖清单
- Status: Done
- Covers: AC-026-1, AC-026-3
- Design: IF-002, IF-046, IF-009, IF-010, ADR-025, FLOW-01
- Flow: FLOW-01
- Scope: internal/model/**, internal/lang/lang.go, internal/lang/registry.go, internal/lang/spec/**, internal/lang/golang/**, internal/workspace/**
- Depends: T-120

model 解析 docs/dependencies.md 为 Dependencies；workspace 把它列为产物，配置增加 licenses、cooldownDays；lang 增加 Manifester 接口与 ManifesterFor、ManifesterForEcosystem；Go 解析 go.mod 的直接依赖（`// indirect` 标记 Indirect），经 Go module proxy 查询最早版本时间。

### T-114 其余语言的依赖清单与包仓库查询
- Status: Done
- Covers: AC-026-1, AC-026-3
- Design: IF-046, MOD-14, ADR-025
- Scope: internal/lang/**
- Depends: T-113

TypeScript/JavaScript（package.json，npm）、Python（pyproject.toml、requirements*.txt，PyPI）、Java/Kotlin（pom.xml、build.gradle*，Maven Central）、C/C++（vcpkg.json、conanfile*，只查包是否存在）实现 Manifester；查询用测试中的本地 HTTP 服务验证。

### T-115 新增依赖须登记白名单
- Status: Done
- Covers: AC-026-1, AC-026-2
- Design: MOD-05, IF-046, ADR-025, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/pkg_01.go, internal/rules/builtin/pkg_02.go, internal/rules/builtin/testdata/pkg.01/**, internal/rules/builtin/testdata/pkg.02/**, internal/rules/builtin/registry.go, internal/app/pkg_integration_test.go
- Depends: T-114

pkg.01：依赖清单中相对基线合并基点新增的直接依赖须在白名单中且引用存在的 ADR，给出清单文件与行号；pkg.02：白名单每行有 license，配置了 licenses 时须在其中。

### T-116 harness audit deps
- Status: Done
- Covers: AC-026-3
- Design: IF-047, IF-049, IF-051, IF-006, MOD-20, ADR-025, FLOW-14
- Flow: FLOW-14
- Scope: internal/lock/**, internal/toolrun/**, internal/audit/**, internal/app/audit.go, internal/app/audit_integration_test.go, internal/app/determinism_integration_test.go, internal/cli/**
- Depends: T-115

锁文件增加 deps；audit.Fetch 以 HTTP GET 访问包仓库，AC-N001-1/E1 的测试改为只允许 audit 直接引入网络包、只允许 cli 导入 audit；toolrun.AuditDeps 按生态查询白名单中的包并按冷却期判定，网络错误时锁文件不变；app.AuditDeps 与 cli 的 audit deps 子命令；`harness lock` 保留 deps。

### T-117 依赖须审计通过
- Status: Done
- Covers: AC-026-3
- Design: MOD-05, IF-006, ADR-025, FLOW-01
- Flow: FLOW-01
- Scope: internal/rules/builtin/pkg_03.go, internal/rules/builtin/testdata/pkg.03/**, internal/rules/builtin/registry.go, internal/app/pkg_integration_test.go
- Depends: T-116

pkg.03：白名单中的包在锁文件中有审计结果且通过，否则失败并提示运行 audit deps 子命令；不联网。

### T-118 Release 4 收尾：替换已被取代需求的引用，Current-Release 改为 4
- Status: Done
- Covers: AC-003-5, AC-046-1, AC-046-4, AC-046-5, AC-046-7, AC-027-1, AC-027-4
- Design: FLOW-01
- Flow: FLOW-01
- Scope: internal/app/custom_integration_test.go, internal/app/custom.go, internal/app/initci_integration_test.go, internal/app/run.go, internal/app/smoke_integration_test.go, internal/rules/builtin/smoke_01.go, internal/rules/custom/custom.go, internal/workspace/lockitems.go, internal/workspace/workspace.go
- Depends: T-117

Release 2 的声明式自定义规则与启动、冒烟测试命令被 FR-046、FR-027 取代：测试名、注释与设计 Covers 中对它们的引用改为对应的新编号；设计文档中新命令与依赖白名单路径恢复为行内代码；PRD 的 Current-Release 改为 4，全量检查通过后发布 v0.4.0（由人打 tag）。

### T-121 新克隆的仓库运行检查后保持干净
- Status: Done
- Covers: AC-028-2
- Design: MOD-19, IF-044, ADR-024, FLOW-01
- Flow: FLOW-01
- Scope: internal/metrics/**, internal/app/events_integration_test.go
- Depends: T-118

metrics.Append 新建 .harness/.gitignore 时同 init 模板一样忽略它自身，否则新克隆的仓库（如 CI）运行检查后出现未跟踪的 .harness/，goreleaser 认为工作区不干净而拒绝发布；已有的 .gitignore 只补事件日志一行，不改其余内容。修复后由人重新发布。

### T-122 依赖白名单正文是批准单位
- Status: Done
- Covers: AC-037-1, AC-047-1
- Design: MOD-15, IF-027, ADR-009, ADR-025, FLOW-08
- Flow: FLOW-08
- Scope: internal/approval/**, internal/app/unitapprove_integration_test.go
- Depends: T-121

approval 把 docs/dependencies.md 列为按单位批准的文件，正文单位归设计层（Summarize 未批准时建议 architect）；补 AC-047-1/N3 集成测试。

### T-123 lock 不运行依赖白名单的规则
- Status: Done
- Covers: AC-004-3
- Design: MOD-02, IF-023, ADR-025
- Scope: internal/app/lock.go, internal/app/lock_integration_test.go
- Depends: T-122

Lock 从产物文档规则中去掉 pkg.*；补 AC-004-3/B2 集成测试：白名单有未审计的包时 lock 成功，check 仍报告 pkg.03。

### T-124 代理文件登记表
- Status: Done
- Covers: AC-044-3, AC-044-4
- Design: MOD-09, IF-052, ADR-027
- Scope: internal/workspace/**
- Depends: T-123

workspace 增加 AgentFiles、RegisterAgent、Agents（IF-052）：名称重复时 panic，Agents 按名称排序。

### T-125 适配器登记代理文件
- Status: Done
- Covers: AC-044-4
- Design: MOD-12, IF-019, MOD-09, IF-052, FLOW-02, ADR-027
- Flow: FLOW-02
- Scope: internal/adapter/adapter.go, internal/adapter/adapter_test.go, internal/adapter/claudecode/**, internal/workspace/docrefs.go, internal/workspace/agents_test.go
- Depends: T-124

IF-019 增加 SkillDir，claudecode 返回 `.claude/skills`；adapter.Register 同时以 HookConfig 的路径与 SkillDir 调用 RegisterAgent。受检 Markdown 的 skill 路径改为取全部已登记代理的 SkillDir，不再写死 `.claude/skills`；与登记一起提交，否则单独改受检 Markdown 会让 claudecode 的 skill 暂时不受检查。

### T-126 门禁保护全部代理的 hook 配置，拿不到路径时写入后比对
- Status: Done
- Covers: AC-044-2, AC-044-3
- Design: MOD-11, IF-017, MOD-02, IF-025, FLOW-02, FLOW-03, ADR-027
- Flow: FLOW-02
- Scope: internal/gate/**, internal/app/gate.go, internal/app/gate_integration_test.go
- Depends:
- Depends: T-125

gate 的保护文件取全部已登记代理的 HookConfig，不再写死 `.claude/settings.json`；Request 增加 Verify：Verify 的 write 放行并记录写前快照，Verify 的 post_write 按实际改动恢复范围外的文件，与命令执行后比对共用一套实现。

### T-127 生成文件豁免取自代理登记表
- Status: Done
- Covers: AC-044-3
- Design: MOD-05, IF-052, ADR-027
- Scope: internal/rules/builtin/**
- Depends: T-124

内置规则的生成文件与生成目录取全部已登记代理的 HookConfig 与 SkillDir。

### T-128 Codex 适配器
- Status: Done
- Covers: AC-044-1, AC-044-2
- Design: MOD-12, IF-019, FLOW-02, FLOW-03, ADR-027
- Scope: internal/adapter/codex/**, internal/adapter/registry.go
- Depends: T-125, T-126

`harness gate codex <事件>`：SessionStart、PreToolUse(apply_patch 解析补丁头得到全部路径，内容取新增行；Bash)、PostToolUse、Stop 四个事件对齐 Claude Code；HookConfig 生成 `.codex/hooks.json`，SkillDir 为 `.agents/skills`；找不到 harness 时输出拒绝。

### T-129 init 生成各代理的 hook 配置、skill 与说明文档
- Status: Done
- Covers: AC-044-2, AC-044-3, AC-044-4
- Design: MOD-13, IF-020, IF-021, FLOW-07, ADR-027
- Flow: FLOW-07
- Scope: internal/scaffold/**, internal/app/init_integration_test.go
- Depends: T-128

init 为每个启用的代理写 hook 配置、skill 目录（同一目录只写一次）与 `docs/agents/<代理>.md`（模板 `agents/<代理>/README.md`，含事件支持方式与人工设置）；Expected 以 hook 配置已存在的代理为启用代理，都不存在时要求 claudecode，cfg.02 据此检查：hook 配置缺失时报告，skill 与代理说明只比对已存在的。init 生成文件清单的集成测试随之更新。

### T-130 评审 skill
- Status: Done
- Covers: AC-029-1, AC-029-2
- Design: MOD-13, IF-020, FLOW-07, ADR-027
- Flow: FLOW-07
- Scope: internal/scaffold/templates/skills/**, internal/scaffold/skills_integration_test.go, internal/app/init_integration_test.go
- Depends: T-129

新增 review skill 模板（`context: fork`，只读，每条问题给出文件、行号与验收标准或设计编号，结论只输出到对话）；implement skill 在标为 Done 前建议运行评审。本仓库的 `.claude/skills` 由人按模板同步。

### T-131 Cursor 适配器（EXT-02 扩展）
- Status: Done
- Covers: AC-N007-1, AC-044-1, AC-044-2
- Design: MOD-12, IF-019, MOD-13, EXT-02, FLOW-07, ADR-027
- Extends: EXT-02
- Flow: FLOW-07
- Scope: internal/adapter/cursor/**, internal/scaffold/templates/agents/cursor/**, internal/adapter/registry.go
- Depends: T-129, T-126

`harness gate cursor <事件>`：sessionStart、preToolUse(Write、Delete，解码不出路径时发 Verify)、beforeReadFile、beforeShellExecution、afterShellExecution 与 afterFileEdit、stop（followup_message）；HookConfig 生成 `.cursor/hooks.json`，阻断类 hook 设 failClosed；提交只涉及适配器目录、模板目录与注册表一行。

### T-132 Release 5 收尾：Current-Release 改为 5
- Status: Done
- Covers: FR-044, FR-029, NFR-007
- Design: FLOW-01
- Scope: internal/app/**
- Depends: T-130, T-131

PRD 的 Current-Release 改为 5，全量检查通过后由人打 tag 发布 v0.5.0。

### T-133 删除 Cursor 适配器
- Status: Done
- Covers: AC-044-1, AC-044-2, AC-044-3, AC-044-4, AC-N007-1
- Design: MOD-12, IF-019, MOD-13, IF-020, FLOW-07, ADR-028
- Flow: FLOW-07
- Scope: internal/adapter/cursor/**, internal/adapter/registry.go, internal/scaffold/templates/agents/cursor/**, internal/app/agents_integration_test.go
- Depends: T-132

删除 cursor 适配器、说明模板与注册表中的一行；Release 5 集成测试改为只用 Codex：补 AC-044-1/E3（apply_patch 修改锁文件被拒绝）、AC-044-2/N3（Codex 结束时有失败项被阻断），AC-044-3、AC-044-4 的用例改为 claudecode、codex，AC-N007-1 的示例扩展改为 Codex。

### T-134 删除写入后比对 Verify
- Status: Done
- Covers: AC-044-2
- Design: MOD-11, IF-017, MOD-02, IF-025, FLOW-02, FLOW-03, ADR-028
- Flow: FLOW-02
- Scope: internal/gate/gate.go, internal/app/gate.go, internal/app/gate_integration_test.go
- Depends: T-133

删除 Request.Verify 及 app.Gate 中 Verify 的 write、post_write 分支与对应集成测试；恢复清单的说明只剩命令执行后比对一种。

### T-135 设计 token 解析
- Status: Done
- Covers: AC-015-1
- Design: MOD-21, IF-053, ADR-029
- Scope: internal/design/**
- Depends: T-134

design 包解析 DTCG token 文件：组与 token、`$type` 继承、支持的类型（color、dimension、fontFamily、fontWeight、number、shadow）、颜色与尺寸的两种写法、别名解析与成环检测、`$extensions.harness.contrast` 中的对比度组合；返回全部 TokenError。单元测试覆盖每种错误。

### T-136 对比度与规范外样式扫描
- Status: Done
- Covers: AC-015-2, AC-015-3
- Design: MOD-21, IF-054, IF-055, ADR-029
- Scope: internal/design/**
- Depends: T-135

Ratio 与 CheckContrast 按 WCAG 2.2 相对亮度计算，带透明度的颜色报错；Scan 逐行匹配颜色字面量、指定属性中的长度、jsx/tsx 行内样式的数字与 Tailwind 任意值，关键字与 `var(...)` 不报告，读出同一行 harness:ignore-ui 引用的 DEBT 编号。

### T-137 token 输出格式接口与 CSS 变量
- Status: Done
- Covers: AC-015-1
- Design: MOD-22, IF-056, ADR-029
- Scope: internal/tokenfmt/tokenfmt.go, internal/tokenfmt/tokenfmt_test.go, internal/tokenfmt/registry.go, internal/tokenfmt/css/**
- Depends: T-135

tokenfmt 的 TokenFormat 接口、Register、All、Build，css 格式生成 `design/tokens.css`（`--` 加以 `-` 连接的路径），别名取被引用 token 的值，输出逐字节确定。

### T-138 Tailwind 主题输出格式
- Status: Done
- Covers: AC-015-1, AC-N010-1
- Design: MOD-22, IF-056, EXT-05, ADR-029
- Extends: EXT-05
- Scope: internal/tokenfmt/tailwind/**, internal/tokenfmt/registry.go
- Depends: T-137

NFR-010 的示例扩展：tailwind 子包生成 `design/tailwind.theme.js`，按类型与顶层组名映射主题键；提交只改 tailwind 子包与注册表文件。

### T-139 ui 检查规则
- Status: Done
- Covers: AC-015-1, AC-015-2, AC-015-3
- Design: MOD-05, IF-014, MOD-21, MOD-22, FLOW-17, ADR-029
- Scope: internal/rules/builtin/ui_*.go, internal/rules/builtin/testdata/ui.*/**, internal/rules/builtin/registry.go
- Depends: T-136, T-138, T-141

ui.01 token 文件合法、ui.02 生成文件一致、ui.03 规范外样式（sourcePaths 内 StyleExts 文件，跳过生成文件，Open 技术债豁免）、ui.04 对比度；token 文件不存在时都不报告。每条规则带违规与合规样本。排在 T-141 之后：app 先依赖 design 与 tokenfmt，builtin 新增这两个依赖后才不会比 app 更不稳定（deps.05）。

### T-140 token 骨架
- Status: Done
- Covers: AC-015-4
- Design: MOD-13, IF-058, ADR-029
- Scope: internal/scaffold/ui.go, internal/scaffold/ui_test.go, internal/scaffold/templates/ui/**
- Depends: T-136

TokenSkeleton 返回骨架模板（示例颜色、字号、间距、圆角、阴影与正文对比度组合），单元测试确认骨架可解析且对比度组合满足 AA。ui skill 的 `check: harness check ui` 要在 ui 规则登记后才能选中规则，移到 T-142。

### T-141 harness ui build 与 init --ui
- Status: Done
- Covers: AC-015-1, AC-015-4
- Design: MOD-02, IF-057, MOD-01, FLOW-16, ADR-029
- Flow: FLOW-16
- Scope: internal/app/ui.go, internal/app/ui_test.go, internal/cli/**
- Depends: T-138, T-140

app.UIBuild 解析 token 文件并写入全部输出格式的文件，失败时列出 token 路径且不写文件；cli 新增 `ui build` 子命令，init 的 `--ui` 在 init 之后以 skeleton 为真调用 UIBuild。

### T-142 Release 6 集成测试与收尾：Current-Release 改为 6
- Status: Done
- Covers: FR-015, NFR-010
- Design: FLOW-07, FLOW-16, FLOW-17, MOD-13
- Flow: FLOW-07
- Scope: internal/app/ui_integration_test.go, internal/app/init_integration_test.go, internal/scaffold/templates/skills/ui/**, internal/scaffold/skills_integration_test.go
- Depends: T-139, T-141

ui skill 模板随其他 skill 分发，frontmatter 声明 `check: harness check ui`，正文要求样式引用 token（AC-015-4/N2），init 生成文件列表的测试加入 ui skill。按 AC-015-1 ~ AC-015-4 与 AC-N010-1 的用例写集成测试（AC-N010-1 以 tailwind 扩展的改动在示例仓库中验证扩展点范围）；PRD 的 Current-Release 改为 6，全量检查通过后由人打 tag 发布 v0.6.0。

### T-143 项目无法加载时的门禁判定（DEBT-026）
- Status: Done
- Covers: AC-012-4, AC-025-1
- Design: MOD-11, IF-059, MOD-02, IF-025, FLOW-02, FLOW-05, ADR-030
- Flow: FLOW-05
- Scope: internal/gate/**, internal/app/gate.go, internal/app/gate_integration_test.go
- Depends:

gate.Unloaded：read 用默认配置判定敏感路径；stop 与正常结束检查共用会话状态文件计数，上限取默认值，达到后放行并把加载错误写入进度文件"未完成"段；其余请求返回 gate.error。app.Gate 在快照加载失败时改调 Unloaded。按 AC-012-4/E2、AC-025-1/B2 写集成测试（用含冲突标记的锁文件制造加载失败），DEBT-026 改为 Resolved。

### T-144 lint 报告中的绝对路径转为仓库相对路径
- Status: Done
- Covers: AC-059-2
- Design: MOD-16, IF-030, ADR-031
- Scope: internal/toolrun/toolrun.go, internal/toolrun/toolrun_test.go
- Depends:

files 与 lines 两种输出中，位于项目根下的绝对路径转为仓库相对路径（cargo fmt 只输出绝对路径）；项目根外的绝对路径保持原样。单元测试覆盖两种输出格式。

### T-145 Rust 语言识别与语言配置包
- Status: Done
- Covers: AC-059-2, AC-059-3, AC-059-4, AC-059-8
- Design: MOD-14, IF-003, IF-034, EXT-01, ADR-031
- Extends: EXT-01
- Scope: internal/lang/rust/rust.go, internal/lang/rust/scan.go, internal/lang/rust/rust_test.go, internal/lang/rust/scan_test.go
- Depends: T-144

Rust 语言包：扩展名 .rs；自带扫描器识别行注释、可嵌套块注释，跳过字符串、字节字符串与 raw string，生命周期不当作字符字面量；TestKind 按 tests 目录与 `#[cfg(test)]` 判定；TestNames 取测试属性后的函数名；Pack 给出源码路径、cargo fmt、clippy、nextest 测试命令与 cargo-mutants 变异测试命令。语言注册表在 T-150 登记：登记后 rust 即为 init 支持的语言，须等模板就绪，并同步调整以 rust 为"不支持的语言"示例的已有测试。

### T-146 Rust 的 init 模板
- Status: Done
- Covers: AC-059-1, AC-059-4
- Design: MOD-13, EXT-01, ADR-031
- Extends: EXT-01
- Scope: internal/scaffold/templates/langs/rust/**
- Depends: T-145

rustfmt.toml、nextest 配置（ci 配置的 JUnit 报告写到 .harness/reports/rust.xml）与 Rust 约定文档：测试识别、测试函数加 `#[allow(non_snake_case)]` 与用例编号写法、测试报告、use 解析的限制、GitLab 需要带 Rust 的镜像、TODO 注释须引用技术债。

### T-147 Rust 的 import 与接口提取
- Status: Done
- Covers: AC-059-5
- Design: MOD-14, IF-035, EXT-01, ADR-031
- Extends: EXT-01
- Scope: internal/lang/rust/analyzer.go, internal/lang/rust/analyzer_test.go
- Depends: T-145

Imports 提取 use 与 `mod x;`；Resolve 按 crate::、self::、super::、mod 与 Cargo.toml 的 path 依赖解析为仓库路径；ModuleDecl 取 [package] name；Anchors 取锚点后的 pub fn、trait、struct、enum、type 签名与 fn 体的入口行。

### T-148 Rust 的依赖清单与 crates.io 查询
- Status: Done
- Covers: AC-059-6
- Design: MOD-14, IF-046, EXT-01, ADR-031
- Extends: EXT-01
- Scope: internal/lang/rust/manifest.go, internal/lang/rust/manifest_test.go
- Depends: T-145

按行解析 Cargo.toml 的四个依赖段与 `[dependencies.x]` 子表，跳过 path、git 与 `workspace = true` 的依赖；Lookup 查询 crates.io，404 为不存在，首次发布时间取 created_at。单元测试用替换的 Fetch。

### T-149 Rust 的覆盖率采集
- Status: Done
- Covers: AC-059-7
- Design: MOD-14, IF-040, EXT-01, ADR-031, ADR-013
- Extends: EXT-01
- Scope: internal/lang/rust/cover.go, internal/lang/rust/cover_test.go
- Depends: T-147

Coverage 运行 `cargo llvm-cov nextest --profile ci --json`，按接口运行时加 nextest 过滤表达式；从 llvm-cov JSON 的 segments 取 statements 与 executed 行，转为仓库相对路径；测试名与结果读同一次运行的 JUnit 报告。单元测试用样本 JSON 与 JUnit 验证解析。

### T-151 deps.01 识别解析为文件的 import 目标
- Status: Done
- Covers: AC-059-5
- Design: MOD-05, IF-035
- Scope: internal/rules/builtin/deps_01.go, internal/rules/builtin/deps_01_test.go
- Depends: T-147

IF-035 的 Resolve 可以返回目录或文件，deps.01 的目标归属只按"目录下有源文件"匹配，解析为文件时找不到所属模块、跳过该 import。Rust 的 use 解析到具体的 .rs 文件（src/api.rs 与 src/store.rs 同在 src 目录、分属不同模块是常见布局），不修改时 AC-059-5/N1、E1 不成立。目标是源文件时按该文件归属模块，是目录时保持原逻辑；test.05 共用同一函数。

### T-152 测试报告中带模块路径的测试名与源码测试对应
- Status: Done
- Covers: AC-059-4
- Design: MOD-05, IF-003
- Scope: internal/rules/builtin/util.go, internal/rules/builtin/test_01.go, internal/rules/builtin/testname_test.go
- Depends: T-151

nextest 的 JUnit 报告中测试名为 `mod::path::函数名`（如 init::init_AC_001_1_N1），源码中的测试名（IF-003 的 TestNames）是函数名。报告与源码测试的对应（reportKind）只去掉 Go 子测试 `/` 之后的部分，Rust 测试因此找不到对应的源码测试：用例被当作"只被无法识别类型的测试引用"，test.02 同时报告该测试"没有出现在测试报告中"，test.01 也会把同一个测试按报告名再报一次。改为对应时取 `::` 最后一段；其他语言的测试名不含 `::`，不受影响。

### T-153 Rust 内联模块中的 self、super 与引用 crate 根的 use
- Status: Done
- Covers: AC-059-4, AC-059-5
- Design: MOD-14, IF-035, EXT-01, ADR-031
- Extends: EXT-01
- Scope: internal/lang/rust/analyzer.go, internal/lang/rust/analyzer_test.go
- Depends: T-147

T-150 的集成测试暴露两处误报。一是源文件内联的 `#[cfg(test)] mod tests { use super::*; }`：Imports 不区分内联模块，`super` 按文件模块的上一级解析成了 crate 根。二是 `use crate::Error;`、`use super::X;` 这类引用 lib.rs 或上级模块文件中定义的项：没有匹配的 .rs 文件时 Resolve 退回目录，deps.01 取目录中任意一个源文件的模块，把 MOD-02 对 crate 根的引用报告成 import 了 MOD-01。改为：Imports 记录每个 use 所在的内联 `mod 名称 { … }` 层数，开头的 super 先抵消内联层数，抵消不完的 self、super 指向本文件；Resolve 没有匹配的文件时返回查找根对应的模块文件（src 为 lib.rs 或 main.rs，其他目录为同名 .rs 或其中的 mod.rs），模块文件不存在时才返回目录。

### T-154 Rust 设计签名与代码签名比较
- Status: Done
- Covers: AC-059-5
- Design: MOD-05, IF-035
- Scope: internal/rules/builtin/if_03.go
- Depends: T-147

if.03 只比较 blockLangs 中登记的代码块语言，其中没有 rust：详细设计里 ```rust 的接口签名不与快照比较，Rust 接口签名变化后 if.03 仍通过。blockLangs 加入 rust 与 rs（扩展名 .rs），由 Rust 分析器从设计代码块中提取签名；由 T-150 的 AC-059-5/N3 集成测试覆盖。

### T-150 Release 7 集成测试与收尾：Current-Release 改为 7
- Status: Done
- Covers: FR-059
- Design: MOD-02, MOD-14, MOD-16, ADR-031
- Flow: FLOW-07
- Scope: internal/app/rust_integration_test.go, internal/app/init_integration_test.go, internal/app/initci_integration_test.go, internal/lang/registry.go, internal/lang/lang_test.go
- Depends: T-146, T-148, T-149, T-151, T-152, T-153, T-154

在语言注册表登记 Rust；已有测试中"不支持的语言"示例从 rust 改为 cobol，支持的语言列表加入 rust。按 AC-059-1 ~ AC-059-8 的用例写集成测试：cargo、cargo-llvm-cov、cargo-mutants 在测试中用 PATH 上的替身脚本输出样本，本机装有真实工具时不依赖它们；PRD 的 Current-Release 改为 7，全量检查通过后由人打 tag 发布 v0.7.0。

### T-155 Rust 覆盖率读取 nextest store 目录下的 JUnit 报告，cargo-llvm-cov 失败时报错
- Status: Done
- Covers: AC-059-7
- Design: MOD-14, IF-040, ADR-031
- Flow: FLOW-07
- Scope: internal/lang/rust/cover.go, internal/lang/rust/cover_test.go, internal/app/rust_integration_test.go, internal/scaffold/templates/langs/rust/files/.config/nextest.toml
- Depends: T-150

用真实的 cargo-nextest 0.9.152 与 cargo-llvm-cov 验证时发现两处问题。一是 junitPath 到 cargo-llvm-cov 的 target/llvm-cov-target 下找 JUnit 报告，而 nextest 的 store 目录按工作区根下的 target/nextest 计算，与 CARGO_TARGET_DIR、CARGO_LLVM_COV_TARGET_DIR 都无关，报告实际写到 .harness/reports/rust.xml：unit 报告中 Rust 接口的测试名为空、passed 为 false，unit.02 因没有测试名跳过，AC-059-7/E1 不生效。二是 cargo llvm-cov 本身失败（如 Homebrew 安装的 Rust 没有 llvm-tools-preview）时 Coverage 忽略退出码，写出空的 unit 报告并以 0 退出。改为：JUnit 报告取 store 目录（默认工作区根下的 target/nextest，nextest 配置的 `[store] dir` 可改）下的 ci 目录拼上 `[profile.ci.junit]` 的 path；用了 `--ignore-run-fail` 后测试失败时退出码仍为 0，退出码非 0 时返回错误并附上输出的最后几行。AC-059-7 集成测试的 cargo 替身改为把报告写到 nextest 的实际位置；init 生成的 nextest 配置中"自定义 target 目录时相应改写"的注释改为按 `[store] dir` 说明。

### T-156 Rust 的 CI 测试命令自行准备工具链、llvm-tools 与 cargo-llvm-cov
- Status: Done
- Covers: AC-059-1
- Design: MOD-14, ADR-031
- Flow: FLOW-07
- Scope: internal/lang/rust/rust.go, internal/lang/rust/rust_test.go, internal/app/rust_integration_test.go, internal/scaffold/templates/langs/rust/files/docs/lang/rust.md
- Depends: T-155

CHG-062：生成的 CI 中，GitHub 的 runner 没有 cargo-llvm-cov 与 llvm-tools-preview，`harness check unit` 失败；GitLab 的镜像没有 cargo（DEBT-027）。Pack 的 Test 命令改为：没有 cargo 时用 rustup 安装 stable 最小工具链（含 clippy、rustfmt、llvm-tools-preview）并 source cargo 的环境文件，已有 rustup 时补装 llvm-tools-preview；再下载 cargo-nextest 与 cargo-llvm-cov 的 x86_64 Linux 预编译包，最后运行 `cargo nextest run --profile ci`。集成测试补 AC-059-1/N3（GitLab 配置），约定文档改写 CI 一节；DEBT-027 改为 Resolved。


### T-157 shell 模块：按平台选择 shell 运行命令
- Status: Done
- Covers: AC-061-5
- Design: MOD-23, IF-061, ADR-033
- Scope: internal/shell/**
- Depends: 

新增 internal/shell。Command 在 dir 中运行 cmd：非 Windows 用 sh -c；Windows 上 PATH 中有 sh 时用 sh -c，否则 cmd /C。选择 shell 的内部函数接收操作系统名与查找可执行文件的函数，单元测试在 macOS、Linux 上覆盖 Windows 的两条分支（AC-061-5/N1、B1）；Windows 上查找 sh 的结果每个进程缓存一次。

### T-158 vcs：没有提交时的哨兵错误与 init 用的默认基线
- Status: Done
- Covers: AC-060-1, AC-060-2
- Design: MOD-07, IF-007, IF-060, ADR-032
- Scope: internal/vcs/**
- Depends: 

MergeBase 先用 `git rev-parse --verify -q HEAD` 判断有无提交，没有时返回 ErrNoCommits。新增 DefaultBaseline：有 origin 远端取 `git symbolic-ref refs/remotes/origin/HEAD` 对应的 origin/<分支>，取不到为 origin/main；没有远端取 `git symbolic-ref --short HEAD`，取不到依次用 `git config init.defaultBranch` 与 main；不是 git 仓库返回 origin/main。单元测试在临时目录中建空仓库、有提交的本地仓库、带 origin 远端的克隆。

### T-159 pkg.01 与 test.06 在没有提交的仓库中跳过
- Status: Done
- Covers: AC-060-1
- Design: MOD-05, IF-007, ADR-032
- Scope: internal/rules/builtin/pkg_01.go, internal/rules/builtin/test_06.go, internal/rules/builtin/baseline_test.go, internal/rules/builtin/testdata/pkg.01/**, internal/rules/builtin/testdata/test.06/**
- Depends: T-158

MergeBase 返回 vcs.ErrNoCommits 时输出一条告警（Warn）"仓库还没有提交，跳过相对基线的比较"，不报告违规；其他错误照旧报告并提示配置 baseline（AC-022-3/B1）。

### T-160 init 按仓库状态写入 baseline
- Status: Done
- Covers: AC-060-2
- Design: MOD-13, IF-020, IF-060, ADR-032
- Flow: FLOW-07
- Scope: internal/scaffold/scaffold.go, internal/scaffold/scaffold_test.go
- Depends: T-158

生成的项目配置加入 `baseline`，取值为 DefaultBaseline(root)。harness.json 已存在且内容不同时照旧跳过，已有的 baseline 不变（AC-060-2/B1）。

### T-161 testreport：分语言报告路径、模块行数与报告合并
- Status: Done
- Covers: AC-061-3
- Design: MOD-08, IF-033, ADR-033
- Scope: internal/testreport/**
- Depends: 

UnitReport 新增 Lines（模块的命中与总行数）；新增 LintPath、UnitPath（lang 为空时为 lint.json、unit.json，否则为 lint-<lang>.json、unit-<lang>.json）、MergeLint、MergeUnit。MergeUnit 对同一接口取任一份通过且入口行已执行的结果，按 Lines 重算模块覆盖率；缺少 Lines 的旧报告直接取其 Modules 中的值。

### T-162 workspace：语言设置、分语言报告的加载与报告视图
- Status: Done
- Covers: AC-061-1, AC-061-3
- Design: MOD-09, MOD-14, IF-009, IF-010, IF-034, IF-062, IF-063, ADR-033
- Flow: FLOW-01
- Scope: internal/workspace/**, internal/lang/lang.go, internal/lang/spec/spec.go
- Depends: T-161

lang.Pack 新增 Runner（现有语言都为空）。Config.Lang 合并 tools.<语言> 中非空的 format、lint、test、mutation、cwd、runner 与语言配置包的默认值，Cwd 缺省为 "."，Runner 缺省为 ubuntu-latest。WithTests 时读取 lint-<语言>.json、unit-<语言>.json 到 LangLint、LangUnit；新增 LangSourceHash；LintView、UnitView 对每种需要报告的语言选全量报告（未过期时）或该语言的报告（未过期时），合并后返回，选不到的语言列入 gaps。

### T-163 cfg.03 检查语言的工作目录
- Status: Done
- Covers: AC-061-1
- Design: MOD-05, IF-062, ADR-033
- Scope: internal/rules/builtin/cfg_03.go, internal/rules/builtin/testdata/cfg.03/**
- Depends: T-162

tools.<语言>.cwd 为绝对路径、含 `..` 段或在项目根下不存在时报告，给出该字段（AC-061-1/E1、E2）。

### T-164 toolrun：按语言在 cwd 下运行工具，支持只运行一种语言
- Status: Done
- Covers: AC-061-2, AC-061-3
- Design: MOD-16, IF-030, IF-031, IF-032, IF-043, IF-048, IF-040, IF-061, IF-062, ADR-033
- Flow: FLOW-11
- Scope: internal/toolrun/**, internal/app/run.go
- Depends: T-157, T-161, T-162

Lint、Unit 增加 only 参数：非空时只处理该语言，报告写到 LintPath、UnitPath(only)，源码哈希为 LangSourceHash。各语言的设置取 Config.Lang；命令经 shell.Command 在 cwd 下运行（Smoke、Perf 在项目根）；工具输出的相对路径按 cwd 换算为仓库相对路径。Coverer 以 cwd 为 root，返回的路径加上 cwd 前缀；Unit 同时写 Lines。Mutation 在 cwd 下运行、{files} 为相对 cwd 的路径，MergeBase 返回 ErrNoCommits 时按没有改动处理。cwd 下没有该语言源文件时不运行（AC-061-2/B1）。

### T-165 lint.01 与 unit.* 改读报告视图
- Status: Done
- Covers: AC-061-3, AC-014-5, AC-021-2
- Design: MOD-05, IF-063, ADR-033
- Scope: internal/rules/builtin/lint_01.go, internal/rules/builtin/unit_01.go, internal/rules/builtin/unit_02.go, internal/rules/builtin/unit_03.go, internal/rules/builtin/reportview_test.go
- Depends: T-162

lint.01、unit.01 ~ unit.03 改用 LintView、UnitView：每个 gap 报告一条，缺失时提示运行 `harness check lint --lang <语言>`（或 unit），过期时提示重新生成；只有全量报告的单语言项目结果与之前一致。

### T-166 `harness check lint|unit --lang`
- Status: Done
- Covers: AC-061-3
- Design: MOD-01, MOD-02, IF-038, IF-030, IF-031, ADR-033
- Flow: FLOW-11
- Scope: internal/app/run.go, internal/app/run_test.go, internal/cli/cli.go
- Depends: T-164, T-165

Run 增加 lang 参数，只对 lint、unit 有效，其他 kind 给出时返回错误；lang 不在 languages 中时返回错误。cli 解析 `--lang <语言>`，用法说明写入帮助。

### T-167 会话开始的冒烟命令经 shell 模块运行
- Status: Done
- Covers: AC-061-5
- Design: MOD-11, IF-061, ADR-033
- Scope: internal/gate/session.go
- Depends: T-157

runSmoke 改用 shell.Command，超时与输出处理不变。

### T-168 外部命令规则经 shell 模块运行
- Status: Done
- Covers: AC-061-5
- Design: MOD-17, IF-036, IF-061, ADR-033
- Scope: internal/rules/custom/command.go
- Depends: T-157

command 规则改用 shell.Command 在项目根运行，超时、标准输入与输出解析不变。

### T-169 init 按语言生成 CI 任务
- Status: Done
- Covers: AC-061-4, AC-061-1
- Design: MOD-13, IF-020, IF-021, IF-062, ADR-033
- Flow: FLOW-07
- Scope: internal/scaffold/scaffold.go, internal/scaffold/ci.go, internal/scaffold/ci_test.go, internal/scaffold/rule.go, internal/scaffold/templates/ci/**
- Depends: T-160, T-162

CI 的测试命令、cwd、runner 取自 Config.Lang（Generate 在项目已有 harness.json 时用其中的配置，Expected 用快照的配置）。单一语言保持单任务，cwd 不是 "." 时加 working-directory（GitHub）或在命令前 cd（GitLab）。多种语言时：GitHub Actions 每种语言一个任务（defaults.run.shell: bash，runs-on 为 runner，按 runner 系统下载 linux_amd64、darwin_arm64 的 tar.gz 或 windows_amd64 的 zip），步骤为安装 harness、测试、`harness check lint --lang`、`harness check unit --lang`、上传 `.harness/reports/`；汇总任务 needs 全部语言任务，下载报告后运行 smoke、check、commits。GitLab CI 每种语言一个任务，报告作为 artifacts，汇总任务用 needs 取得。CI 渲染从 scaffold.go 移到 ci.go。

### T-170 Release 8 集成测试与收尾：Current-Release 改为 8
- Status: Done
- Covers: FR-060, FR-061
- Design: MOD-02, MOD-05, MOD-13, MOD-16, ADR-032, ADR-033
- Flow: FLOW-11
- Scope: internal/app/baseline_integration_test.go, internal/app/multilang_integration_test.go, internal/app/testdata/multilang/**
- Depends: T-159, T-163, T-166, T-167, T-168, T-169

按 AC-060-1 ~ AC-060-2、AC-061-1 ~ AC-061-5 的用例写集成测试：没有提交的仓库与本地仓库、带远端的克隆在临时目录中构造；Rust（cwd crates）与 Go 混合的夹具中 cargo 用 PATH 上的替身脚本；Windows 的 shell 选择由 T-157 的单元测试覆盖，集成测试只验证非 Windows 平台。PRD 的 Current-Release 改为 8，全量检查通过后由人打 tag 发布。


### T-171 toolrun 的 lines 输出支持 MSBuild 的文件(行,列)格式
- Status: Done
- Covers: AC-063-2
- Design: MOD-16, IF-030, ADR-035
- Scope: internal/toolrun/toolrun.go, internal/toolrun/toolrun_test.go
- Depends: 

`parse` 的 `lines` 分支在 `文件:行[:列]: 消息` 之外另识别 MSBuild 的 `文件(行,列): 级别 代码: 消息` 格式（`dotnet format --verify-no-changes` 与 `dotnet build -warnaserror`），文件路径同样按 `cwd` 与 `root` 换算为仓库相对路径。单元测试覆盖相对路径、绝对路径与带 `cwd` 的 MSBuild 诊断输出。

### T-172 内置规则支持点分隔测试名与 Swift、C# 设计签名比较
- Status: Done
- Covers: AC-062-4, AC-062-5, AC-063-4, AC-063-5
- Design: MOD-05, IF-003, IF-035, ADR-034, ADR-035
- Scope: internal/rules/builtin/util.go, internal/rules/builtin/test_01.go, internal/rules/builtin/testname_test.go, internal/rules/builtin/if_03.go
- Depends: 

`moduleBase` 在 `::` 之外另剥离 `.` 分隔的前缀（以及尾部 `(...)` 参数），让 Swift 的 `模块.类.方法` 与 C# 的 `命名空间.类.方法` 对应到源码中的测试函数名；`if.03` 的 `blockLangs` 加入 `swift`（`.swift`）与 `csharp`、`cs`、`c#`（`.cs`）。单元测试覆盖 `::`、`.` 与带参数测试名。

### T-173 Swift 语言识别与语言配置包
- Status: Done
- Covers: AC-062-2, AC-062-3, AC-062-4, AC-062-7
- Design: MOD-14, IF-003, IF-034, EXT-01, ADR-034
- Extends: EXT-01
- Scope: internal/lang/swift/swift.go, internal/lang/swift/scan.go, internal/lang/swift/swift_test.go, internal/lang/swift/scan_test.go
- Depends: T-172

新增 Swift 语言包（`swift`，扩展名 `.swift`）：自带扫描器识别 `//`、`///` 与可嵌套的 `/* */`，跳过普通字符串、`"""` 多行字符串与 `#` 个数配对的 `#"…"#` 原始字符串；TestKind 按 `Tests` 目录下测试目标目录名是否以 `IntegrationTests` 结尾区分集成测试与单元测试；TestNames 提取 `func test...` 与带 `@Test` 属性的函数名；Pack 声明 Sources/Tests 源码路径、Runner 为 `macos-latest`、Format 为 `swift format lint --strict --recursive .`、Lint 为 `swiftlint lint --strict`、Test 为 `mkdir -p .harness/reports && swift test --xunit-output .harness/reports/swift.xml`、Mutation 为空。语言注册表在 T-183 登记。

### T-174 Swift 的 init 模板
- Status: Done
- Covers: AC-062-1, AC-062-4
- Design: MOD-13, EXT-01, ADR-034
- Extends: EXT-01
- Scope: internal/scaffold/templates/langs/swift/**
- Depends: T-173

提供 `.swift-format`、`.swiftlint.yml` 与 Swift 约定文档（docs/lang/swift.md：测试目标命名与 `@Test`/XCTest 约定、`swift test --xunit-output` 测试报告、Xcode 工程覆盖 `tools.swift.test` 的方式、Package.swift 解析限制与 TODO 注释要求）。

### T-175 Swift 的 import 与接口提取
- Status: Done
- Covers: AC-062-5
- Design: MOD-14, IF-035, EXT-01, ADR-034
- Extends: EXT-01
- Scope: internal/lang/swift/analyzer.go, internal/lang/swift/analyzer_test.go
- Depends: T-173

Imports 识别 `import X` 与 `@testable import X`；Resolve 解析所在包及 `.package(path:)` 本地包的 Package.swift，把同包 target（默认 `Sources/<target>`，支持显式 `path:`）与本地包 product 解析为源码目录，系统框架与远程包不解析；ModuleDecl 取 Package.swift 的包 `name`；Anchors 提取 `// harness:IF-n` 后的 `public` 或 `open` 的 `func`、`protocol`、`struct`、`class`、`enum` 声明到 `{` 为止，EntryLine 为函数体 `{` 后的第一行。

### T-176 Swift 的依赖清单与 git ls-remote 校验
- Status: Done
- Covers: AC-062-6
- Design: MOD-14, IF-046, EXT-01, ADR-034
- Extends: EXT-01
- Scope: internal/lang/swift/manifest.go, internal/lang/swift/manifest_test.go
- Depends: T-173

Manifester 识别 `Package.swift`，生态 `swiftpm`；Dependencies 提取 `.package(url: ...)` 并去掉协议与 `.git` 后缀作为包名，跳过 `.package(path: ...)`；Lookup 调用 `git ls-remote --heads`（设 `GIT_TERMINAL_PROMPT=0`）校验仓库存在，FirstPublished 保持零值（冷却期不适用）。单元测试替换执行函数覆盖存在、不存在与网络错误分支。

### T-177 Swift 的覆盖率采集
- Status: Done
- Covers: AC-062-7
- Design: MOD-14, IF-040, EXT-01, ADR-034, ADR-013
- Extends: EXT-01
- Scope: internal/lang/swift/cover.go, internal/lang/swift/cover_test.go
- Depends: T-175

Coverage 运行 `swift test --enable-code-coverage --xunit-output <临时 JUnit>`（按接口运行时加 `--filter <pattern>`），读取 `swift test --show-codecov-path` 指向的 llvm-cov JSON 导出计算 statements 与 executed 行并转为相对 root 路径，测试名与通过结果取同一次运行的 JUnit 报告；未安装 `swift` 时返回带安装提示的错误。单元测试用样本 JSON、JUnit 与 PATH 上的替身脚本。

### T-178 C# 语言识别与语言配置包
- Status: Done
- Covers: AC-063-2, AC-063-3, AC-063-4, AC-063-7
- Design: MOD-14, IF-003, IF-034, EXT-01, ADR-035
- Extends: EXT-01
- Scope: internal/lang/csharp/csharp.go, internal/lang/csharp/scan.go, internal/lang/csharp/csharp_test.go, internal/lang/csharp/scan_test.go
- Depends: T-171, T-172

新增 C# 语言包（`csharp`，扩展名 `.cs`、`.xaml`、`.csproj`）：`Comments` 按前导非空白字符是否 `<` 分派 XML 注释（`<!-- -->`）与 C# 注释（`//`、`///`、`/* */`，跳过普通、逐字 `@"…"`、插值与原始 `"""…"""` 字符串）；TestKind 按所在项目名是否以 `IntegrationTests` 结尾及是否引用测试 SDK 区分集成测试与单元测试；TestNames 提取带 `[Fact]`、`[Theory]`、`[TestMethod]` 的方法名；Pack 声明 `.cs`/`.xaml` 源码路径、Runner 为 `windows-latest`、Format 为 `dotnet format --verify-no-changes`、Lint 为 `dotnet build -warnaserror`、Test 为 `dotnet test --logger "junit;LogFilePath=.harness/reports/csharp.xml"`、Mutation 为 `dotnet-stryker $(printf -- '-m %s ' {files})`。

### T-179 C# 的 init 模板
- Status: Done
- Covers: AC-063-1, AC-063-4
- Design: MOD-13, EXT-01, ADR-035
- Extends: EXT-01
- Scope: internal/scaffold/templates/langs/csharp/**
- Depends: T-178

提供 `.editorconfig` 与 C# 约定文档（docs/lang/csharp.md：测试项目命名与 `[Fact]`/`[Theory]`/`[TestMethod]` 约定、引用 `JunitXml.TestLogger` 与 `coverlet.collector` 的说明、`dotnet test --logger junit` 报告生成、`using`/`.csproj` 解析限制与 TODO 注释要求）。

### T-180 C# 的 import 与接口提取
- Status: Done
- Covers: AC-063-5
- Design: MOD-14, IF-035, EXT-01, ADR-035
- Extends: EXT-01
- Scope: internal/lang/csharp/analyzer.go, internal/lang/csharp/analyzer_test.go
- Depends: T-178

Imports 对 `.cs` 提取 `using` 指令、对 `.csproj` 提取 `<ProjectReference Include="...">`；Resolve 扫描各 `.csproj` 的 `<RootNamespace>`（未设置时取项目名）按最长前缀把命名空间解析到项目目录，对 `ProjectReference` 按相对路径解析到被引用项目目录，系统与 NuGet 命名空间不解析；ModuleDecl 取 `.csproj` 的项目名（或 `AssemblyName`）；Anchors 提取 `// harness:IF-n` 后的 `public` 类型或成员声明到 `{`、`=>` 或 `;` 为止，EntryLine 为方法体 `{` 后第一行或 `=>` 所在行。

### T-181 C# 的依赖清单与 NuGet 查询
- Status: Done
- Covers: AC-063-6
- Design: MOD-14, IF-046, EXT-01, ADR-035
- Extends: EXT-01
- Scope: internal/lang/csharp/manifest.go, internal/lang/csharp/manifest_test.go
- Depends: T-178

Manifester 识别 `*.csproj` 与 `Directory.Packages.props`，生态 `nuget`；Dependencies 解析 `<PackageReference>` 与 `<PackageVersion>` 及其行号；Lookup 经 Fetch 查询 NuGet v3 Registration API，404 为不存在，首次发布时间取最早版本的 `catalogEntry.published`（页内未展开时再拉首条页面）。单元测试用替换的 Fetch 覆盖存在、不存在、分页展开与网络错误。

### T-182 C# 的覆盖率采集
- Status: Done
- Covers: AC-063-7
- Design: MOD-14, IF-040, EXT-01, ADR-035, ADR-013
- Extends: EXT-01
- Scope: internal/lang/csharp/cover.go, internal/lang/csharp/cover_test.go
- Depends: T-180

Coverage 运行 `dotnet test --collect:"XPlat Code Coverage" --results-directory <临时目录> --logger "junit;LogFilePath=<临时目录>/junit.xml"`，按接口运行时将 `pattern` 转为字面量传给 `--filter "FullyQualifiedName~<token>"` 并按原正则过滤 JUnit 测试名；用标准库 `encoding/xml` 解析 Cobertura XML 得到 statements 与 executed 行并转为相对 root 路径；未安装 `dotnet` 时返回带安装说明的错误。单元测试用样本 Cobertura XML、JUnit 与 PATH 上的替身脚本。

### T-183 Release 9 集成测试与收尾：登记 Swift、C# 并改 Current-Release 为 9
- Status: Done
- Covers: FR-062, FR-063
- Design: MOD-02, MOD-14, MOD-16, ADR-034, ADR-035
- Flow: FLOW-07
- Scope: internal/lang/registry.go, internal/lang/lang_test.go, internal/app/init_integration_test.go, internal/app/swift_integration_test.go, internal/app/csharp_integration_test.go
- Depends: T-174, T-176, T-177, T-179, T-181, T-182

在语言注册表登记 `swift` 与 `csharp`，同步更新 `lang_test.go` 与 `init_integration_test.go` 中的支持语言列表。按 AC-062-1 ~ AC-062-7、AC-063-1 ~ AC-063-7 的全部用例写集成测试：`swift`、`swiftlint`、`dotnet`、`dotnet-stryker` 与 `git` 替身均通过 PATH 上的替身脚本构造，不依赖本机工具链。PRD 的 Current-Release 改为 9，全量检查通过后由人批准 PRD 并打 tag 发布。

### T-184 批准链提交门禁 commit.06 与 task.07 拦截新标 Done 任务
- Status: Done
- Covers: AC-065-1, AC-065-2
- Design: MOD-05, MOD-02, IF-014, ADR-036
- Flow: FLOW-01
- Scope: internal/rules/builtin/commit_06.go, internal/rules/builtin/testdata/commit.06/**, internal/rules/builtin/task_07.go, internal/rules/builtin/testdata/task.07/**, internal/rules/builtin/registry.go, internal/app/commit_approval_integration_test.go
- Depends: T-183

新增内置规则 `commit.06`（并在 registry.go 注册，补齐 violation/ok 样本）：仓库有第 2 版锁文件或 PRD 时，对带 `Task: T-n` 尾注的提交校验 `approval.Chain` 全部有效，任一单位未批准或已失效时拒绝提交并列出失效单位，`Change: CHG-n` 提交不阻断。扩展 `task.07`（实现 `Needs() InputGit`）：除 `InProgress` 任务外，在 git 仓库中还检查工作区为 `Done` 但在 `HEAD` 中尚未为 `Done` 的任务，已在 `HEAD` 为 `Done` 的历史任务不检查。编写 AC-065-1 与 AC-065-2 的全部集成测试。

### T-185 审批前校验未来版本 Active 需求的验收用例完整性
- Status: Done
- Covers: AC-065-3
- Design: MOD-02, MOD-13, IF-024, ADR-036
- Flow: FLOW-07
- Scope: internal/app/approveunit.go, internal/app/unitapprove_integration_test.go, internal/scaffold/templates/artifacts/docs/PRD.md
- Depends: T-184

在 `approveunit.go` 的 `unitViolations` 中，对本次待批准的 `Status` 为 `Active` 的需求单位，凡已编写至少一条未 Removed 用例的验收标准，即使 `Release` 大于 `Current-Release`，也校验其至少有一个未 Removed 的 N 用例和一个未 Removed 的 B 或 E 用例，缺失时按 `prd.07` 报错拒绝批准；0 条用例的未来版本占位验收标准与常规 `harness check prd` 行为不变。同步补齐 `harness init` 的 PRD 骨架模板中 `NFR-001` 缺失的 `AC-N001-1/E1` 示例用例。在 `unitapprove_integration_test.go` 补充 AC-065-3/N1、E1、B1 的集成测试。

### T-186 设计 token 深色值解析与双外观对比度判定
- Status: Done
- Covers: AC-064-1, AC-064-2
- Design: MOD-21, IF-053, IF-054, ADR-037
- Scope: internal/design/design.go, internal/design/contrast.go, internal/design/design_test.go
- Depends: T-185

扩展 `DesignToken` 新增 `Dark` 字段与 `DarkValue()`（无深色值时取浅色 `Value`）；`Parse` 支持颜色 token 的 `$extensions.harness.dark`（字面量、别名与沿别名链继承）并校验非法深色值与深色透明度。扩展 `ContrastFailure` 新增 `Mode` 字段，`CheckContrast` 在任一 token 有深色值时分别按 `"light"` 与 `"dark"` 判定 WCAG 2.2 AA 对比度。补充单元测试并更新接口快照。

### T-187 可扩展样式扫描器登记表与原生扫描器（.swift、.xaml、.cs、.kt）
- Status: Done
- Covers: AC-064-3
- Design: MOD-21, IF-055, ADR-037
- Scope: internal/design/scan.go, internal/design/scanner.go, internal/design/native_scan.go, internal/design/scan_test.go
- Depends: T-186

在 `design` 包引入 `Scanner` 接口与 `RegisterScanner`，自动维护有序的 `StyleExts`；原 Web 扫描器通过登记表注册，新增 `.swift`、`.xaml`、`.cs`、`.kt` 四个原生扫描器，识别硬编码颜色与间距/字号/圆角，放行 token 引用与 0 值，支持同一行 `harness:ignore-ui` + `DEBT-n` 豁免。补充单元测试并更新接口快照。

### T-188 项目配置新增 uiFormats 字段
- Status: Done
- Covers: AC-064-1
- Design: MOD-09, IF-010, ADR-037
- Scope: internal/workspace/workspace.go, internal/workspace/workspace_test.go
- Depends: T-185

在 `workspace.Config` 新增 `UIFormats []string`（JSON 字段 `uiFormats`），缺省为空由上层按默认格式处理；补充配置读取单元测试。

### T-189 tokenfmt 支持多文件格式与按配置筛选格式
- Status: Done
- Covers: AC-064-1
- Design: MOD-22, IF-056, ADR-037
- Scope: internal/tokenfmt/tokenfmt.go, internal/tokenfmt/tokenfmt_test.go
- Depends: T-186

保持 `TokenFormat`（IF-056）不变，新增可选 `MultiFormat` 接口、`DefaultFormats`（`css`、`tailwind`）、`Files`、`Select` 与 `BuildFor`，未知格式名返回错误；补充单元测试。

### T-190 新增 Swift token 输出格式（EXT-05）
- Status: Done
- Covers: AC-064-1
- Design: MOD-22, IF-056, EXT-05, ADR-037
- Extends: EXT-05
- Scope: internal/tokenfmt/swift/**, internal/tokenfmt/registry.go
- Depends: T-189

经 EXT-05 新增 `swift` 输出格式并在 `registry.go` 登记：实现 `TokenFormat` 与 `MultiFormat`，产出 `<design>/Tokens.xcassets/Contents.json`、每个颜色 token 的 `.colorset/Contents.json`（含浅色默认与 `luminosity: dark` 深色外观，无深色值时取浅色值）以及尺寸/数值常量的 `<design>/DesignTokens.swift`。补充单元测试。

### T-191 新增 XAML token 输出格式（EXT-05）
- Status: Done
- Covers: AC-064-1
- Design: MOD-22, IF-056, EXT-05, ADR-037
- Extends: EXT-05
- Scope: internal/tokenfmt/xaml/**, internal/tokenfmt/registry.go
- Depends: T-190

经 EXT-05 新增 `xaml` 输出格式并在 `registry.go` 登记：产出 `<design>/Tokens.xaml`，包含 `ResourceDictionary.ThemeDictionaries` 的 `Light` 与 `Dark` 颜色及 `SolidColorBrush`（无深色值时取浅色值）与尺寸 `x:Double` 资源。补充单元测试。

### T-192 新增 Compose token 输出格式（EXT-05）
- Status: Done
- Covers: AC-064-1
- Design: MOD-22, IF-056, EXT-05, ADR-037
- Extends: EXT-05
- Scope: internal/tokenfmt/compose/**, internal/tokenfmt/registry.go
- Depends: T-191

经 EXT-05 新增 `compose` 输出格式并在 `registry.go` 登记：产出 `<design>/DesignTokens.kt`，包含 `DesignTokens.LightColors`、`DesignTokens.DarkColors`（`Color(0xAARRGGBB)`，无深色值时取浅色值）与 `DesignTokens.Dimensions`（`.dp` / `.sp`）。补充单元测试。

### T-193 适配 UI 规则（ui.02 ~ ui.04）与 cfg.03 支持 uiFormats、双外观与多文件生成
- Status: Done
- Covers: AC-064-1, AC-064-2, AC-064-3
- Design: MOD-05, IF-014, ADR-037
- Scope: internal/rules/builtin/ui_02.go, internal/rules/builtin/ui_03.go, internal/rules/builtin/ui_04.go, internal/rules/builtin/ui_tokens.go, internal/rules/builtin/cfg_03.go, internal/rules/builtin/testdata/ui.02/**, internal/rules/builtin/testdata/ui.03/**, internal/rules/builtin/testdata/ui.04/**, internal/rules/builtin/testdata/cfg.03/**
- Depends: T-187, T-188, T-192

`ui.02` 改为按 `Config.UIFormats` 与 `tokenfmt.Files` 检查声明格式的全部生成文件（含多文件格式）；`ui.03` 跳过声明格式生成的全部文件及已登记格式的默认输出路径，确保生成的 token 文件不扫描；`ui.04` 在 `ContrastFailure.Mode` 非空时注明“浅色”或“深色”外观；`cfg.03` 校验 `uiFormats` 中所有格式名已登记。补充样本测试。

### T-194 Release 10 集成测试与收尾：app.UIBuild 适配 uiFormats 并改 Current-Release 为 10
- Status: Done
- Covers: FR-064
- Design: MOD-02, IF-057, ADR-037
- Scope: internal/app/ui.go, internal/app/ui_integration_test.go, internal/app/native_ui_integration_test.go
- Depends: T-193

`app.UIBuild` 读取 `harness.json` 的 `uiFormats` 调用 `tokenfmt.BuildFor` 生成声明的格式文件（未声明的不生成，未知格式报错）。新增原生 UI 集成测试文件覆盖 AC-064-1 ~ AC-064-3 全部 13 条用例，并同步更新 `TestExample_EXT_05` 的已登记输出格式列表。PRD 的 Current-Release 改为 10，全量检查通过后由人批准 PRD 并打 tag 发布。

### T-195 新增 Antigravity（agy）适配器与说明模板（EXT-02 扩展）
- Status: Done
- Covers: AC-066-1, AC-066-2, AC-066-3, AC-066-4
- Design: MOD-12, IF-019, MOD-13, EXT-02, FLOW-07, ADR-038
- Extends: EXT-02
- Flow: FLOW-07
- Scope: internal/adapter/agy/**, internal/scaffold/templates/agents/agy/**, internal/adapter/registry.go
- Depends: T-194

经 EXT-02 新增 agy 适配器目录并在 `internal/adapter/registry.go` 登记，在代理模板目录补充 agy 说明模板与单元测试：`Decode` 支持 camelCase 输入、当前 CLI/App 工具名与 IDE/旧版工具名、编辑后内容计算与项目根查找；`Encode` 按 protojson 输出（`SessionStart` 用 `injectSteps`、`PreToolUse` 放行 `{}`/拒绝 `deny`、`PostToolUse` 用 `overwriteResult`、`Stop` 用 `continue`）；`HookConfig` 生成 `.agents/hooks.json`（含找不到 `harness` 时的 `deny` 退出码 0 兜底）；`SkillDir` 返回 `.agents/skills`。提交只涉及 EXT-02 允许路径，不修改 MOD-11。

### T-197 修正 agy 适配器 PreToolUse 放行输出为 decision=allow（EXT-02 扩展）
- Status: Done
- Covers: AC-066-1
- Design: MOD-12, IF-019, MOD-13, EXT-02, FLOW-07, ADR-038
- Extends: EXT-02
- Flow: FLOW-07
- Scope: internal/adapter/agy/**, internal/scaffold/templates/agents/agy/**
- Depends: T-195

按真实 `agy` 会话实测结果，`Encode` 在 `PreToolUse` 放行时改为输出 `{"decision":"allow"}`（而非省略 `decision` 的 `{}`），同步更新适配器单元测试与 agy 代理说明模板。

### T-196 Release 11 集成测试、收尾与本仓库启用 agy
- Status: Done
- Covers: FR-066
- Design: MOD-02, IF-025, IF-020, FLOW-02, FLOW-07, ADR-038
- Scope: internal/app/agy_integration_test.go
- Depends: T-195, T-197

新增 agy 集成测试文件覆盖 `FR-066`（`AC-066-1 ~ AC-066-4` 全部用例，含缺 `harness` 时的真实 shell 执行验证与 `commit.04` 扩展点开闭校验）；将 PRD 的 `Current-Release` 改为 11 并为本仓库启用 `agy`（生成 `.agents/hooks.json`、`.agents/skills/` 与 `docs/agents/<代理>.md`），全量检查与测试通过后收尾。

### T-198 deps.04 识别解析为文件的 import 目标
- Status: Done
- Covers: AC-035-2, AC-059-5
- Design: MOD-05, IF-014, IF-035
- Scope: internal/rules/builtin/deps_04.go, internal/rules/builtin/deps_04_test.go
- Depends: T-151

IF-035 的 Resolve 可以返回目录或文件（Rust 跨 crate 的 use 返回具体文件路径），而 deps.04 的 publicDir 只按目录比对，导致解析为文件时即使在 Public 内也误报 deps.04。与 deps.01 的 dirOwner 对齐：目标是源文件时按该文件自身匹配 Public（同目录下未声明在 Public 中的文件仍报告违规），是目录时保持原逻辑；补充 Rust 跨 crate 与目录目标的单元测试。

### T-199 门禁实现阶段提交门禁与任务提交门禁
- Status: Done
- Covers: AC-067-1, AC-067-2
- Design: MOD-11, IF-017, ADR-039
- Scope: internal/gate/**
- Depends: T-198

在 `internal/gate` 中实现：(1) 阶段提交门禁：git 仓库中 `docs/PRD.md` 或 `docs/prd/**` 有未提交改动时拒绝写入 `docs/architecture/**`、`docs/adr/**`、`docs/tasks.md` 与源码；`docs/architecture/**/*.md` 或 `docs/adr/**/*.md` 有未提交改动时拒绝写入 `docs/tasks.md` 与源码（`docs/architecture/interfaces.txt` 不阻断）；(2) 任务提交门禁：写入 `docs/tasks.md` 把新任务置为 `InProgress` 或写源码时，若工作区存在相对 `HEAD` 新标为 Done 的未提交任务或范围外未提交源码改动，拒绝并要求先提交上一任务；补齐单元测试。

### T-200 if.01 跳过未来版本接口以支持架构阶段独立提交
- Status: Done
- Covers: AC-067-1
- Design: MOD-05, IF-014, ADR-039
- Scope: internal/rules/builtin/if_01.go, internal/rules/builtin/testdata/if.01/**
- Depends: T-199

`if.01` 对 `Covers` 全部属于未来版本（`Release > Current-Release`）的接口跳过锚点检查，使架构阶段可在拆分任务前独立通过检查并提交；补充正反样本与单元测试。

### T-201 FR-067 端到端集成测试与 Release 12 收尾
- Status: Done
- Covers: FR-067
- Design: MOD-02, IF-025, ADR-039
- Scope: internal/app/stage_gate_integration_test.go
- Depends: T-200

新增端到端集成测试覆盖 `AC-067-1` 与 `AC-067-2` 全部正常、边界与错误用例；将 PRD 的 `Current-Release` 改为 12 并全量检查通过。

### T-202 unit.01 同步跳过未来版本接口以支持架构阶段独立提交
- Status: Done
- Covers: AC-067-1
- Design: MOD-05, IF-014, ADR-039
- Scope: internal/rules/builtin/unit_01.go, internal/rules/builtin/testdata/unit.01/**
- Depends: T-200

修复在架构阶段新增未来版本接口（`Release > Current-Release`）尚未拆分任务时 `unit.01` 误报缺少单元测试的问题：复用 `futureReleaseOnly(s, e)` 跳过未来版本接口，补充回归样本测试。

### T-203 修复 Stop 钩子无“未完成”段时误改写 docs/progress.md
- Status: Done
- Covers: AC-057-1
- Design: MOD-11, IF-017
- Scope: internal/gate/session.go, internal/gate/gate_test.go
- Depends: T-202

修复 `internal/gate/session.go` 中 `writeUnfinished(root, "")` 在 `docs/progress.md` 本身不含 `## 未完成` 段时仍执行首尾换行规范化并回写文件、导致每次会话结束出现无意义 `git diff` 的问题；无 `## 未完成` 段且 `text == ""` 时直接返回不修改文件，并补充单元测试。

### T-204 approve.01 忽略历史 Done 任务的级联失效告警
- Status: Done
- Covers: AC-068-8
- Design: MOD-05, IF-014, ADR-040
- Scope: internal/rules/builtin/approve_01.go, internal/rules/builtin/approve_01_test.go
- Depends: T-203

第 2 版锁文件下，`approve.01`（实现 `Needs() InputGit`）对状态为 `Done`（在 git 仓库中且 `HEAD` 已为 `Done`）、曾获批准且自身内容未变化（`!contains(st.Cause, id)`）的历史任务不再输出上游演进引起的级联失效告警；未批准、自身变化与非 `Done` 任务仍正常告警；补充单元测试。

### T-205 实现 harness approve --cascade 级联批准
- Status: Done
- Covers: AC-068-9
- Design: MOD-01, MOD-02, MOD-15, IF-024, IF-029, ADR-040
- Flow: FLOW-08
- Scope: internal/approval/cascade.go, internal/approval/cascade_test.go, internal/app/approve.go, internal/app/approveunit.go, internal/cli/cli.go, internal/cli/cli_test.go
- Depends: T-204

在 `internal/approval` 中新增 `CascadePendingIn(s, target)` 反向遍历 `Unit.Upstream` 收集目标单位（若非 Approved）及所有直接/传递依赖它的非 Approved 下游单位（按先上游后下游拓扑序）；在 `internal/app` 新增 `ApproveCascade` 复用 `unitViolations` 与单次终端确认完成批量批准；`internal/cli` 的 `approveCmd` 支持 `--cascade` 标志；补充单元测试。

### T-206 语言包新增可选导出提取接口 IF-064 Exporter
- Status: Done
- Covers: AC-068-1
- Design: MOD-14, IF-064, ADR-040
- Scope: internal/lang/spec/spec.go, internal/lang/lang.go, internal/lang/lang_test.go, internal/lang/golang/**, internal/lang/rust/**, internal/lang/typescript/**, internal/lang/swift/**
- Depends: T-205

在 `internal/lang/spec` 与 `internal/lang` 新增 `Export`、`Exporter`（`// harness:IF-064`）与 `ExporterFor`；在 Go、Rust、TypeScript/JavaScript、Swift 语言包中实现 `Exports(path, src)` 提取公开导出声明及紧邻上方的 `harness:IF-n` 锚点，更新接口快照并补充单元测试。

### T-207 新增 if.05 公开导出面守卫并支持 Kind: fix
- Status: Done
- Covers: AC-068-1
- Design: MOD-05, IF-014, IF-064, ADR-040
- Scope: internal/rules/builtin/if_05.go, internal/rules/builtin/if_05_test.go, internal/rules/builtin/testdata/if.05/**, internal/rules/builtin/task_09.go, internal/rules/builtin/registry.go
- Depends: T-206

在 `task.09` 中允许任务声明 `Kind: fix`；新增内置规则 `if.05` 并在 `registry.go` 登记：在 git 仓库中对比 `HEAD` 检查模块 `Public` 路径下新增的公开导出，`Kind: fix` 禁止新增公开导出，普通任务新增公开导出须带架构中存在的 `harness:IF-n` 锚点，存量与非 `Public` 路径不报告；补充规则样本与单元测试。

### T-208 新增 task.10 防搭便车与 approve 重复覆盖提示
- Status: Done
- Covers: AC-068-2
- Design: MOD-02, MOD-05, IF-014, IF-024, ADR-040
- Flow: FLOW-08
- Scope: internal/rules/builtin/task_10.go, internal/rules/builtin/testdata/task.10/**, internal/rules/builtin/registry.go, internal/app/approveunit.go
- Depends: T-207

新增内置规则 `task.10` 并在 `registry.go` 登记：对非 `Done` 且未声明 `Kind: fix` / `Kind: mechanical`、未引用 `Open` 技术债的任务，若其 `Covers` 全部已被现有 `Done` 任务覆盖且需求内容哈希与覆盖它的 `Done` 任务批准时一致则拒绝；`approveunit.go` 展示待批准任务时提示已被 `Done` 任务覆盖的 `Covers` 项；补充样本测试。

### T-209 门禁禁止重开 HEAD Done 任务与拦截绕过 git 钩子
- Status: Done
- Covers: AC-068-3, AC-068-5
- Design: MOD-11, IF-017, ADR-040
- Scope: internal/gate/stage.go, internal/gate/stage_test.go, internal/gate/command.go, internal/gate/command_test.go
- Depends: T-208

在 `gate.write`（`stage.go`）中拦截将 `HEAD` 中已为 `Done` 的任务改回 `InProgress`/`Todo`；在 `gate.command`（`command.go`）通过 shell AST 参数解析拦截 `git commit --no-verify`、`-n`（含合并短选项）与 `git -c core.hooksPath=...` 且不误拦提交消息正文；补充单元测试。

### T-210 规则层防重开、收窄 planned 豁免与 commit.01 变更日志联动
- Status: Done
- Covers: AC-068-3, AC-068-4, AC-068-7
- Design: MOD-05, IF-014, ADR-040
- Scope: internal/rules/builtin/util.go, internal/rules/builtin/if_01.go, internal/rules/builtin/task_07.go, internal/rules/builtin/commit_06.go, internal/rules/builtin/testdata/commit.06/**, internal/rules/builtin/commit_01.go, internal/rules/builtin/testdata/commit.01/**
- Depends: T-209

在 `task.07` 与 `commit.06` 中拦截将 `HEAD` 中已为 `Done` 的任务改回非 `Done`；收窄 `planned()` 使已被现有 `Done` 任务覆盖的用例以及 `HEAD` 源码中已存在锚点的接口不再因新 `Todo` 任务引用而跳过 `test.02`、`if.01`；扩展 `commit.01`，在存在父提交且本次提交修改了 PRD 时校验 `Change: CHG-n` 对应条目在本提交变更日志中实际新增或修改；补充样本测试。

### T-211 ADR 批准纳入上游链与豁免规则生效前提
- Status: Done
- Covers: AC-068-6
- Design: MOD-05, MOD-15, IF-014, IF-027, ADR-040
- Flow: FLOW-01
- Scope: internal/approval/approval.go, internal/approval/approval_test.go, internal/rules/builtin/util.go, internal/rules/builtin/pkg_01.go, internal/rules/builtin/deps_05.go, internal/rules/builtin/if_04.go, internal/rules/builtin/cfg_01.go, internal/rules/builtin/adr_03.go, internal/rules/builtin/task_09.go
- Depends: T-210

在 `approval.Units` 中将 `Task.Relates` 与模块 `Exempt-Stability` 引用的 ADR 纳入对应单位的 `Upstream`；在第 2 版锁文件下，让 `pkg.01`、`deps.05`、`if.04`、`cfg.01`、`adr.03`、`task.09` 校验豁免引用的 ADR 处于有效批准状态（第 1 版锁文件与无锁文件保持向后兼容）；补充单元测试。

### T-212 FR-068 端到端集成测试与 Release 13 收尾
- Status: Done
- Covers: FR-068
- Design: MOD-02, IF-024, IF-025, ADR-040
- Scope: internal/app/defense_integration_test.go, internal/app/cascade_approve_integration_test.go
- Depends: T-211

新增端到端集成测试覆盖 `FR-068`（`AC-068-1` ~ `AC-068-9` 全部正常、错误与边界用例），将 PRD 的 `Current-Release` 切换为 13，刷新全部测试与覆盖率报告并通过全量 `harness check`。

### T-213 兼容未启用单位批准的锁文件与同批计划任务
- Status: Done
- Covers: AC-068-4, AC-068-6
- Design: MOD-05, IF-014, ADR-040
- Scope: internal/rules/builtin/util.go
- Depends: T-211

修复 `internal/rules/builtin/util.go` 中两处向后兼容边界：(1) `adrApproved` 在第 2 版锁文件尚未记录任何单位批准（`len(s.Lock.Units) == 0`）时保持向后兼容返回 true，修复仅执行 `harness lock` 未启用批准流的既有测试（`TestCheck_ConfigChangeWithADR`、`TestCheck_AC_009_1_B1`）；(2) `planned` 仅对 `HEAD` 中已提交为 `Done` 的历史任务（`headDone[t.ID]`）收窄 `Covers` 豁免，保持同批拆分任务（`TestCheck_AC_011_7_N2`）向后兼容。

### T-214 同批批准时对规则检查临时视同批单位已批准
- Status: Done
- Covers: AC-068-6, AC-068-9
- Design: MOD-02, IF-025, ADR-040
- Scope: internal/app/approveunit.go, internal/app/cascade_approve_integration_test.go
- Depends: T-212

修复 `internal/app/approveunit.go` 的 `unitViolations`：对同批待批准单位运行文档规则（如 `deps.05`、`if.04`、`adr.03`、`task.09`）时，在快照副本的锁文件中临时填入本批待批准单位的批准记录，使“同一批中一起批准的上游视为已批准”同时对依赖 ADR 批准状态的豁免规则生效，避免 `MOD`（`Exempt-Stability` 引用 `ADR`）与 `ADR`（`Relates` 引用 `MOD`）互引时级联批准死锁；补充回归测试。

### T-215 实现语言产物接口 IF-065 Artifacts 与报告匹配接口 IF-066 ReportMatcher
- Status: Done
- Covers: AC-069-1, AC-069-3, AC-069-4
- Design: MOD-14, IF-065, IF-066, ADR-041
- Scope: internal/lang/**
- Depends: T-214

在 `internal/lang/spec/spec.go` 与 `internal/lang/lang.go` 新增 `IF-065 Artifacts`（`AllBuildDirs`、`IsLockfile`）与 `IF-066 ReportMatcher`（`ReportMatcherFor`）；在各语言配置包实现 `BuildDirs()` 与 `Lockfiles()`，并在 Go、TypeScript、Rust、Swift、C# 实现 `ReportMatcher`（Go 保留 `/` 子测试切分，TS 裁剪 ` > ` 套件前缀且不切分 `/` ，Swift 支持顶层目标名与套件名匹配）；更新 `docs/architecture/interfaces.txt` 并补充 `IF_065`、`IF_066` 单元测试。

### T-216 Rust 覆盖率采集隔离正式测试报告
- Status: Done
- Covers: AC-069-2
- Design: MOD-14, IF-040, IF-066, ADR-041
- Scope: internal/lang/rust/cover.go, internal/lang/rust/cover_test.go, internal/lang/lang.go
- Depends: T-215

修改 `internal/lang/rust/cover.go`，使 `cargo llvm-cov nextest` 采集覆盖率时使用独立临时 nextest 配置与临时 JUnit 输出路径，不再覆写项目 `.config/nextest.toml` 指向的正式 `testReports` 文件，并在 `internal/lang/rust/cover_test.go` 补充单元测试验证原有正式报告内容保持完整；同步修正 `internal/lang/lang.go` 中 `ReportMatcherFor` 的参数名以与 `IF-066` 设计签名一致。

### T-217 实现统一忽略器 IF-067 Ignore 并接入 workspace 源码扫描
- Status: Done
- Covers: AC-069-1
- Design: MOD-09, IF-067, IF-009, ADR-041
- Scope: internal/workspace/ignore.go, internal/workspace/ignore_test.go, internal/workspace/sources.go, internal/workspace/workspace.go
- Depends: T-215

新增统一忽略器实现 `IF-067 Ignore`（`LoadIgnore`、`IgnoreMatcher.Ignored`，解析根目录与嵌套 `.gitignore` 及 `.git/info/exclude`，合并 `lang.AllBuildDirs()` 与 `.git`/`.harness`）；在 `Snapshot` 中挂载 `Ignore` 字段；`sources.go` 改用 `IgnoreMatcher` 替代硬编码 `skipDirs`；更新 `docs/architecture/interfaces.txt` 并补充 `IF_067` 单元测试。

### T-218 gate 接入统一忽略器与 secret.entropy 标识符上下文防误报
- Status: Done
- Covers: AC-069-1, AC-069-6
- Design: MOD-11, IF-017, IF-067, ADR-041
- Scope: internal/gate/gate.go, internal/gate/snapshot.go, internal/gate/security.go, internal/gate/gate_test.go
- Depends: T-217

在 `internal/gate/gate.go` 与 `internal/gate/snapshot.go` 中复用 `IgnoreMatcher` 替代硬编码 `snapSkip`，使静态路径校验与命令前后快照回滚统一跳过 `.gitignore` 与语言构建/缓存目录；在 `internal/gate/security.go` 中优化 `secret.entropy`，区分源码声明标识符（跨语言声明关键字后标识符及含 `_AC_`/`_IF_`/`_EXT_` 测试标识符）与值上下文，避免长函数名误报并保持测试文件字符串字面量中真实密钥检出；补充单元测试。

### T-219 builtin 规则接入 IF-066 ReportMatcher 与 IF-067 Ignore
- Status: Done
- Covers: AC-069-1, AC-069-3
- Design: MOD-05, IF-014, IF-066, IF-067, ADR-041
- Scope: internal/rules/builtin/util.go, internal/rules/builtin/test_01.go, internal/rules/builtin/test_02_test.go, internal/rules/builtin/ui_tokens.go, internal/rules/builtin/pkg_01.go
- Depends: T-217

重构 `internal/rules/builtin/util.go` 的 `reportKind` 与 `test_01.go` 改为委托 `lang.ReportMatcherFor`（清除通用层语言分隔符硬编码，完整支持 Vitest `describe > test`、测试名含 `/` 及 Swift Testing 顶层 `@Test` 目标名匹配）；`ui_tokens.go` 与 `pkg_01.go` 改用 `s.Ignore.Ignored` 替代分散硬编码的 `uiSkipDirs` 与 `thirdParty`；补充单元测试。

### T-220 commit.03 豁免语言依赖锁文件与标准自动生成文件
- Status: Done
- Covers: AC-069-4
- Design: MOD-05, IF-014, IF-065, ADR-041
- Scope: internal/rules/builtin/commit_03.go, internal/rules/builtin/commit_03_test.go
- Depends: T-215

修改 `internal/rules/builtin/commit_03.go`，在统计 400 行提交上限时自动排除 `lang.IsLockfile` 匹配的依赖锁文件以及文件首行含 `@generated`、`DO NOT EDIT` 或 `Code generated` 的自动生成文件（正文非首行出现不豁免）；补充单元测试。

### T-221 smoke 自动管理常驻 start 进程组生命周期
- Status: Done
- Covers: AC-069-5
- Design: MOD-16, IF-032, ADR-041
- Scope: internal/toolrun/toolrun.go, internal/toolrun/smoke.go, internal/toolrun/smoke_unix.go, internal/toolrun/smoke_windows.go, internal/toolrun/toolrun_test.go
- Depends: T-214

扩展 `internal/toolrun` 的 `Smoke`（`IF-032`）：当 `s.Config.Start` 非空且不以 `none:` 开头时，在独立进程组后台启动 `start`，按重试间隔循环执行 `smoke` 直到成功或超时（默认 15s），退出前先发 SIGTERM 宽限再 SIGKILL 终止整个进程组；`start` 为 `none: ...` 或为空时直接执行 `smoke`；补充单元测试。

### T-222 FR-069 端到端集成测试与 Release 14 收尾
- Status: Done
- Covers: FR-069
- Design: MOD-02, IF-024, ADR-041
- Scope: internal/app/monorepo_gov_integration_test.go, internal/app/rust_integration_test.go
- Depends: T-216, T-218, T-219, T-220, T-221

新增端到端集成测试覆盖 `FR-069`（`AC-069-1` ~ `AC-069-6` 全部 20 条正常、错误与边界用例），同步更新 `internal/app/rust_integration_test.go` 的 `cargo` 替身适配 `T-216` 的 `--config-file` 临时 JUnit 隔离参数，将 PRD 的 `Current-Release` 切换为 14，刷新全量测试、lint 与 unit 覆盖率报告并通过全量 `harness check`。

### T-223 修复 task.10 误拦同批已批准的多模块拆分任务
- Status: Done
- Kind: fix
- Covers: AC-068-2
- Design: MOD-05, IF-014, ADR-040
- Scope: internal/rules/builtin/task_10.go, internal/rules/builtin/testdata/task.10/**
- Depends: T-214

修复 `internal/rules/builtin/task_10.go`：已在 `harness.lock` 中获得批准且自身内容未变化的同批拆分任务（如同一验收标准拆分为多个单模块任务，首个任务完成后其余已批准的下游任务）不应被 `task.10` 误判为搭便车；未批准或内容发生变更的新任务仍按 `AC-068-2` 严格拦截；补充样本测试。

### T-224 清理 IF-065/IF-066 重复锚点并切换 Current-Release 为 14
- Status: Done
- Kind: fix
- Covers: FR-069
- Design: MOD-14, IF-065, IF-066, ADR-041
- Scope: internal/lang/lang.go
- Depends: T-222

移除 `internal/lang/lang.go` 中 `IF-065`（`IsLockfile`、`type Artifacts`）与 `IF-066`（`type ReportMatcher`）的重复 `// harness:IF-n` 锚点注释，每个接口仅在主入口函数保留唯一锚点以满足 `if.01`；同步将 `docs/PRD.md` 的 `Current-Release` 切换为 14 并通过全量 `harness check`。

### T-225 修复同版本新增需求时 pre-commit 与阶段提交门禁的死锁
- Status: Done
- Kind: fix
- Covers: AC-067-1
- Design: MOD-01, MOD-02, IF-022, FLOW-01
- Scope: internal/cli/cli.go, internal/app/check.go, internal/app/stage_gate_integration_test.go
- Depends: T-224

将 `pre-commit` 规则展开下沉至 `internal/app/check.go` 并按 git 暂存区所处阶段收敛规则集：仅暂存 Stage 1（PRD 与 `harness.lock`）时只跑 `prd`/`term`/`approve`，仅暂存 Stage 2（架构/ADR 与 `harness.lock`）时只跑 `prd`/`term`/`arch.01..04`/`trace`/`adr`/`approve`，仅暂存 `harness.lock` 时只跑 `approve`，其余情况（含暂存区为空或含 `docs/tasks.md`/源码）保持全套 `pre-commit` 规则，解除同版本（`Release == Current-Release`）新增需求时与 `AC-067-1` 阶段提交门禁的互锁；补充端到端回归测试。

### T-226 强化各阶段流程 skill 模板并贴合 harness 完整能力
- Status: Done
- Kind: fix
- Covers: FR-016, FR-029, FR-015
- Design: MOD-13, IF-020
- Scope: internal/scaffold/templates/skills/**, internal/scaffold/skills_integration_test.go
- Depends: T-225

吸收 `tw93/Waza`（结果契约、硬规则/硬停、无证据不宣称、反空心绿灯、先定因再改与举一反三）、`mattpocock/skills`（决策树追问、深模块设计、垂直切片、严格红-绿-重构 TDD、双轴独立评审）与 `jimliu/baoyu-skills`（前置阻断检查、结构化分步流程、带推荐默认的交互确认）的设计模式，重写 `internal/scaffold/templates/skills/` 下全部 8 个阶段 skill（`clarify`、`change`、`architect`、`plan`、`implement`、`test`、`review`、`ui`）：收口确定性 `harness` 命令为 skill 自动执行（`trace`、`lock`、`snapshot`、`codeowners`、`audit deps`、`ui build`、`check` 全套子命令）并守住人工批准红线；在 `architect` 中落地 C4 分层映射（L1-L4）与 SOLID 五项可核查原则；补齐对单位级批准与 `--cascade`、`Replaces`/`Replaced-By`、`Kind: fix`/`mechanical`、多端 UI token 等能力的衔接；保持全部 skill 契约测试与 `doc.02`~`doc.04` 静态检查通过。

### T-227 实现 MOD-24 preview 目标解析与架构视图 SVG 渲染
- Status: Done
- Covers: AC-070-1, AC-070-2
- Design: MOD-24, IF-068, ADR-042
- Scope: internal/preview/**
- Depends: T-226

实现 preview 模块核心骨架与架构图文数据层：定义 `Options`、`Result` 与 `Build`（`// harness:IF-068`），支持 `Target` 与 `Cascade` 范围解析（目标不存在时返回错误且不写文件）；提取 C4 分层说明、模块依赖拓扑（含批准状态徽章、扇出与稳定性方向提示、新增/删除/既有依赖边对比）、接口签名代码块与 Breaking 标识、调用流程链路、扩展点与封闭模块、ADR 决策卡；实现纯 Go 分层拓扑自绘 SVG 渲染与 `TestBuild_IF_068` 单元测试。

### T-228 补齐任务 DAG、需求影响面、UI Token 与离线交互 HTML 模板
- Status: Done
- Covers: AC-070-1, AC-070-2, AC-070-3, AC-070-4
- Design: MOD-24, IF-068, ADR-042
- Scope: internal/preview/**
- Depends: T-227

在 preview 模块补齐任务依赖 DAG（自绘 SVG，含状态/Kind/Scope/Covers）、需求变更影响面追溯图与 UI Token（色板、字号/间距/圆角阶梯及对比度预览卡片）三类视图渲染；完善单文件自包含 HTML 模板（零外部 CDN、按目标自动聚焦主视图标签页、点击节点展开右侧详情抽屉、批准状态筛选、底部只读待批准清单与精确 `harness approve` 命令复制）及跨平台系统浏览器打开（失败时写入 `Result.OpenErr` 降级）；补充单元测试覆盖全部视图与空状态。

### T-229 CLI 接入 preview 子命令与 harness approve --view 联动
- Status: Done
- Covers: AC-070-1, AC-070-4
- Design: MOD-01, MOD-24, IF-068, IF-024, FLOW-18, ADR-042
- Flow: FLOW-18
- Scope: internal/cli/**
- Depends: T-228

在 `internal/cli/cli.go` 注册 `preview` 子命令（支持可选 `<target>` 与 `--open`）并更新 `commands` 列表与帮助文本；在 `approveCmd` 增加 `--view` 选项（支持与 `--cascade` 组合）：先验证交互终端，再调用 `preview.Build` 生成并打开评审页，最终确认与写入锁文件仍由 `app.Approve` / `app.ApproveCascade` 在交互终端完成；补充 CLI 测试验证退出码与降级提示。

### T-230 产物阶段 skill 模板接入 preview 联动指引
- Status: Done
- Covers: AC-070-5
- Design: MOD-13, IF-020, ADR-042
- Scope: internal/scaffold/templates/skills/**, internal/scaffold/skills_integration_test.go
- Depends: T-229

在 `clarify`、`change`、`architect`、`plan` 四个产物阶段 skill 模板的交接步骤中加入在人工批准前自动运行 preview 子命令（带 `--open`）生成并展示图文评审页的指引；在 `internal/scaffold/skills_integration_test.go` 新增 `AC-070-5/N1` 与 `AC-070-5/E1` 集成测试。

### T-231 FR-070 端到端集成测试与 Release 15 收尾
- Status: Done
- Covers: FR-070
- Design: MOD-01, MOD-24, IF-068, FLOW-18, ADR-042
- Flow: FLOW-18
- Scope: internal/cli/preview_integration_test.go
- Depends: T-229, T-230

新增 CLI 端到端集成测试覆盖 `AC-070-1` ~ `AC-070-4` 全部正常、错误与边界验收用例（配合 `T-230` 覆盖 `FR-070` 全部 14 条用例）；将 `docs/PRD.md` 的 `Current-Release` 切换为 15，刷新全量测试、lint 与 unit 覆盖率报告并通过全量 `harness check`。

### T-232 重构 preview 架构与多视图为 C4 四层由宏入微渐进钻取
- Status: Done
- Kind: fix
- Covers: AC-070-2, AC-070-3
- Design: MOD-24, IF-068, ADR-042
- Scope: internal/preview/**
- Depends: T-231

将 `internal/preview` 的扁平全量大图重构为标准 C4 四层由宏入微渐进钻取体验（顶部面包屑 `L1 系统上下文 → L2 分层容器 → L3 模块聚焦 → L4 接口契约` 自由切换与点击下钻），图形样式与配色严格采用 C4 Model 官方规范（Person `#08427B` 经典人像轮廓、Software System `#1168BD`、External System `#999999`、Container `#438DD5`、Component `#85BBF0`、虚线边界框、`#707070` 虚线关系箭头与说明标签、标准 C4 图例，并以右上角审批角标与新增绿/删除红边叠加变更状态）：L1 自绘标准 C4 系统上下文图；L2 在虚线系统边界内按架构分层容器泳道聚合模块与跨层汇总关系，支持悬停高亮直接上下游与点击下钻；L3 采用左（上游调用方）→ 中（聚焦模块大卡与内部接口徽章）→ 右（下游依赖与新增/删除边）三列零交叉聚焦视图，并支持切换按变更焦点、`FLOW-n` 泳道流程、`EXT-n` 扩展点/封闭模块聚焦及按需展开全图；L4 采用左侧按模块折叠可搜索接口树 + 右侧单接口契约/签名/Diff/调用关系详情面板；同步优化任务 DAG（默认聚焦活跃/待批任务，可切换全量历史）与需求影响面（左侧列表 + 右侧三列追溯图）；保持既有 `AC-070-1`~`4` 全部测试通过并补充 C4 四层单元测试。

### T-233 借鉴 open-artifacts 全面强化 ui 设计 skill
- Status: Done
- Kind: fix
- Covers: FR-015, FR-016
- Design: MOD-13, IF-020
- Scope: internal/scaffold/templates/skills/ui/SKILL.md, internal/scaffold/skills_integration_test.go
- Depends: T-232

参考 `openartifactsai/open-artifacts`（原 `baoyu-design`）的设计系统优先、媒介分诊、三层 Token 架构、本地可视化原型评审闭环与完整状态/可访问性实践，重构 `internal/scaffold/templates/skills/ui/SKILL.md`：明确媒介与视口分诊、Primitive → Semantic → 界面模式三层 Token 分层、`$extensions.harness.dark` 深色主题与双主题 WCAG 2.2 AA 对比度、数据可视化色盲安全与非纯色编码、完整交互态/数据反馈态矩阵、改完 Token 后自动 `harness ui build` + `harness preview --open` 可视化核验及多端（Web / Swift / Compose / XAML）规则；补充 `skills_integration_test.go` 校验并保持 `AC-015-4` 与 `doc.02`~`doc.04`、`term.01` 全部通过。

### T-234 按 C4 官方风格与三层 UI Token 落地 C4 Architecture Studio 离线评审界面
- Status: Done
- Kind: fix
- Covers: FR-015, FR-070
- Design: MOD-24, IF-068, ADR-029, ADR-042
- Scope: design/**, internal/preview/**
- Depends: T-233

依据 `docs/ui.md` 与 `docs/architecture/overview.md` 正式落地全部离线 HTML 界面的 C4 官方风格重构：新建 `design/tokens.json`（Primitive → Semantic 三层 W3C DTCG Token、`$extensions.harness.dark` 深色主题、18 组浅/深双主题 WCAG 2.2 AA 对比度矩阵），运行 `harness ui build` 生成 `design/tokens.css` 与 `design/tailwind.theme.js` 并经 `design/embed.go` 内嵌至单二进制；重构 `internal/preview/` 为三栏全屏蓝图工作台（`C4-1`~`C4-4` 缩放阶梯、Structurizr 官方 Person 轮廓、`C4-2` 按 `Tier 4`→`Tier 0` 可衡量准入标准分层且支持悬停/单击显式接口调用连线与角色标签、`C4-3` 模块职责/非职责边界与下游调用接口用途 + UML 垂直生命线时序图、`C4-4` 语法着色接口契约、修复需求影响面悬空连线并升级 UI Token 五阶瀑布与对比度展示页）；确保 `internal/preview/template.html` 100% 引用 CSS Token 变量、通过 `harness check ui`（`ui.01`~`ui.04`）及全部既有和新增单元测试与集成测试。

### T-235 同步强化 clarify 与 architect skill 的场景脉络、Tier 准入标准与职责/非职责规范
- Status: Done
- Kind: fix
- Covers: FR-016, FR-070
- Design: MOD-13, IF-020
- Scope: internal/scaffold/templates/skills/clarify/SKILL.md, internal/scaffold/templates/skills/architect/SKILL.md, internal/scaffold/skills_integration_test.go
- Depends: T-234

在 `clarify` skill 中补充关键需求编写轻量用户场景/故事脉络的指引（不新增独立编号体系）；在 `architect` skill 中明确区分 `C4-1`~`C4-4` 抽象视角与 `Tier 4`→`Tier 0` 架构分层可衡量准入标准，要求模块详细设计显式写明职责范围与非职责边界，并为关键 `FR-n` 编写对应 `FLOW-n` 供评审页渲染垂直生命线时序图；同步更新 `internal/scaffold/skills_integration_test.go` 校验并保持全量检查 0 违规。

### T-236 新增 quality 配置段与质量场景纯解析
- Status: Done
- Covers: AC-071-1, AC-071-2, AC-071-3, AC-071-4
- Design: MOD-09, IF-009, IF-010, ADR-043
- Scope: internal/workspace/workspace.go, internal/workspace/quality.go, internal/workspace/quality_test.go, internal/workspace/workspace_test.go
- Depends: T-235

在 `internal/workspace/workspace.go` 的 `Config` 新增可选配置段 `quality`（`attributes` 自定义质量属性列表、`requireFitness` 布尔开关默认 `false`），由 `LoadConfig` 填充缺省值并保持存量配置向后兼容；新增 quality.go 提供共享只读纯解析函数：提取 NFR 的 `Attribute`/`Stimulus`/`Environment`/`Response`/`Fitness` 字段、合并默认 7 项枚举（`Performance`、`Reliability`、`Security`、`Modifiability`、`Maintainability`、`Usability`、`Portability`）与 `quality.attributes`、推导隐式适应度函数绑定（`Measure`+`Threshold` → `perf.01`、`Type: Scenario` → `arch.04`/`arch.05`）及无 `Attribute` 时的默认分类归组（`Type: Scenario` 归入 `Modifiability`）；补充单元测试验证默认枚举、自定义属性合并、隐式绑定与存量 NFR 兼容性。

### T-237 新增质量场景与适应度函数规则 prd.13、qual.01、qual.02
- Status: Done
- Covers: AC-071-1, AC-071-2, AC-071-3
- Design: MOD-05, IF-014, ADR-043
- Scope: internal/rules/builtin/prd_13.go, internal/rules/builtin/qual_01.go, internal/rules/builtin/qual_02.go, internal/rules/builtin/registry.go, internal/rules/builtin/testdata/prd.13/**, internal/rules/builtin/testdata/qual.01/**, internal/rules/builtin/testdata/qual.02/**
- Depends: T-236

新增三条只读产物与配置规则（均 `Needs() == 0`，自动纳入 `harness lock` 与批准前检查）并在 `internal/rules/builtin/registry.go` 注册：`prd.13` 校验 NFR 可选质量场景字段完整性（`Stimulus`/`Environment`/`Response` 声明任一项时三者须齐全）与 `Attribute` 合法枚举（默认 7 项与 `quality.attributes` 合并集合，存量未声明 NFR 兼容通过）；`qual.01` 校验 `Fitness` 指向已注册内置规则、至少匹配一条规则的前缀、`harness.json` 已登记自定义规则编号或带括号内非空原因的 `manual (<原因>)`；`qual.02` 在开启 `quality.requireFitness: true` 时校验当前 Release 范围内 Active NFR 均具备显式或隐式适应度函数绑定（`Release > Current-Release` 与 `Removed` 豁免）；为三条规则补充精简最小违规/合规样本通过规则样本自检。

### T-238 实现 IF-069 QualityTree 与 pre-commit 接入 qual
- Status: Done
- Covers: AC-071-1, AC-071-2, AC-071-3, AC-071-4
- Design: MOD-02, IF-069, IF-022, FLOW-19, ADR-043
- Scope: internal/app/quality.go, internal/app/quality_test.go, internal/app/check.go, internal/app/quality_integration_test.go, internal/app/ci_integration_test.go
- Depends: T-237

在 MOD-02 新增 quality.go 实现 `IF-069` `QualityTree(root, format string) ([]byte, error)`（加 `// harness:IF-069` 锚点）：复用 MOD-09 质量场景与隐式绑定解析，注册内置规则与项目自定义规则（MOD-17 `IF-036`），仅对被 NFR 绑定的规则子集运行确定性 `engine.Run`（不执行外部命令，性能指标读取已有报告），按 `Attribute` 分组输出 Markdown 或 JSON 格式的质量场景树与守护状态（`pass`/`warn`/`fail`/`manual`/`unbound`），不改动既有 `Trace` 输出以保持 `AC-007-4` 逐字节向后兼容；在 `internal/app/check.go` 将 `qual` 纳入 `preCommitAllRules`、`preCommitStage1Rules` 与 `preCommitStage2Rules` 并同步更新 `internal/app/ci_integration_test.go`（解决 `DEBT-030`）；更新 `docs/architecture/interfaces.txt`，补充 `IF_069` 单元测试及覆盖 `AC-071-1` ~ `AC-071-3` 的集成测试。

### T-239 CLI 接入 harness trace --quality 与格式校验
- Status: Done
- Covers: AC-071-4
- Design: MOD-01, IF-069, FLOW-19, ADR-043
- Scope: internal/cli/cli.go, internal/cli/cli_test.go
- Depends: T-238

扩展 `internal/cli/cli.go` 的 `trace` 子命令支持 `--quality` 与 `--format md|json`：传入 `--quality` 时调用 `app.QualityTree`（`IF-069`）输出按质量属性分组的质量场景树，传入非法格式时返回非 0 退出码并列出支持格式；未传 `--quality` 时保持既有 `app.Trace` 行为与输出逐字节不变；更新帮助文本并补充 `internal/cli/cli_test.go` 命令行测试。

### T-240 离线评审页新增质量场景树视图
- Status: Done
- Covers: AC-071-4
- Design: MOD-24, IF-068, FLOW-19, ADR-043
- Scope: internal/preview/**, design/**
- Depends: T-238

在 MOD-24 中接入 MOD-04 与 MOD-17 依赖，按与 `IF-069` 一致的确定性规则子集评估口径为离线评审页新增质量场景树视图标签页：按 `Attribute` 分组展示每条 NFR 的优先级、质量场景四元组、显式与隐式适应度函数列表及守护状态徽章（通过/告警/失败/人工豁免/未绑定，无 `Attribute` 时按默认分类归组并清晰标示未绑定条目）；严格遵循 `ui` skill，修改 `internal/preview/template.html`、`internal/preview/preview_render.js` 及 `design/tokens.json`（如需新增语义 token 须补齐深色主题与双主题 WCAG 2.2 AA 对比度矩阵并运行 `harness ui build`）时确保 100% 引用语义 token 且采用非纯色双重编码，通过 `harness check ui` 及覆盖 `AC-071-4` 的单元测试与集成测试。

### T-241 实现批量历史查询接口 IF-070 History
- Status: Done
- Covers: AC-073-1
- Design: MOD-07, IF-070, ADR-045
- Scope: internal/vcs/history.go, internal/vcs/history_test.go, internal/vcs/vcs.go
- Depends: T-235

保持 `IF-007` `Repo` 接口签名零破坏性变更，在 MOD-07 新增 `CommitEntry`、`HistoryReader` 可选接口与 `RecentHistory(r Repo, limit int)`（加 `// harness:IF-070` 锚点）：在 `internal/vcs/vcs.go` 的 git 实现中通过单次 `git log -n <limit> --numstat --format=...` 批量拉取最近提交的哈希、规范化作者标识（邮箱优先，缺失回退作者名）、提交信息、尾注与文件增删行数，零第三方依赖；仓库无提交时返回 `ErrNoCommits`，`limit <= 0` 时返回明确参数错误；更新 `docs/architecture/interfaces.txt` 并补充 `IF_070` 单元测试。

### T-242 新增 evolution 配置段与默认阈值
- Status: Done
- Covers: AC-073-1, AC-073-2, AC-073-3
- Design: MOD-09, IF-010, ADR-045
- Scope: internal/workspace/workspace.go, internal/workspace/workspace_test.go
- Depends: T-236

在 `internal/workspace/workspace.go` 的 `Config` 新增可选 `evolution` 配置段并在 `LoadConfig` 中统一填充默认值：`windowCommits: 200`、`minSamples: 10`、`maxModulesPerCommit: 5`、`minCoChanges: 5`、`couplingThreshold: 0.50`、`minCommits: 8`、`maxFiles: 15`、`maxInterfaces: 8`、`maxBlocks30d: 5`；补充 `internal/workspace/workspace_test.go` 单元测试验证缺省填充与显式覆盖。

### T-243 实现演进耦合与模块认知负载计算接口 IF-071 Evolution
- Status: Done
- Covers: AC-073-1, AC-073-2
- Design: MOD-19, IF-071, IF-070, IF-044, ADR-045
- Scope: internal/metrics/evolution.go, internal/metrics/evolution_test.go
- Depends: T-241, T-242

在 MOD-19 引入 MOD-07 与 MOD-14 依赖，新增 evolution.go 实现 `IF-071` `AnalyzeEvolution(s, opt)` 与 `Evolution(root, opt)`（加 `// harness:IF-071` 锚点）：经 `IF-070` 批量拉取窗口提交历史、经 `IF-003` 区分非测试源文件统计文件数与代码行数、经本模块 `IF-044` 统计近 30 天拦截次数 `blocks30d`；自动排除 `Kind: mechanical` 任务提交及单次触达活跃模块数超过 `maxModulesPerCommit` 的大范围提交，默认按 `task` 维度聚合（无 `Task:` 尾注回退单提交）并支持 `--by commit`；确定性输出模块演进与结构事实及满足 `minCoChanges` 与 `couplingThreshold` 的变更共现对（标注 `implicit` 与 `crossOwner`），非 git、无提交或有效样本低于 `minSamples` 时返回明确 `InsufficientReason` 与空列表，严格只列事实不打分；更新 `docs/architecture/interfaces.txt` 并补充 `IF_071` 单元测试。

### T-244 新增演进诊断非阻断告警规则 evo.01、evo.02
- Status: Done
- Covers: AC-073-3
- Design: MOD-05, IF-014, IF-071, ADR-045
- Scope: internal/rules/builtin/evo_01.go, internal/rules/builtin/evo_02.go, internal/rules/builtin/registry.go, internal/rules/builtin/testdata/evo.01/**, internal/rules/builtin/testdata/evo.02/**
- Depends: T-237, T-243

在 MOD-05 引入 MOD-19 依赖，新增两条默认非阻断告警规则（`Warn: true`，声明 `InputGit | InputSources`，不阻断 `pre-commit` 与任务完成）并在 `internal/rules/builtin/registry.go` 注册：`evo.01` 调用 `IF-071` `AnalyzeEvolution` 对无静态 `Depends` 边的隐性变更共现与跨 `Owner` 共现输出告警；`evo.02` 对窗口变更次数达到 `minCommits` 且满足非测试源文件数 `>= maxFiles`、对外接口数 `>= maxInterfaces`、`Fan-Out >= maxFanOut - 1` 或 `blocks30d >= maxBlocks30d` 之一的模块输出告警，仅列客观事实数值与操作建议；非 git 仓库或有效样本不足 `minSamples` 时静默跳过；补充违规与合规样本通过规则样本自检。

### T-245 CLI 接入 harness stats --evolution 与集成测试
- Status: Done
- Covers: AC-073-1, AC-073-2, AC-073-3
- Design: MOD-01, IF-071, FLOW-21, ADR-045
- Scope: internal/cli/stats.go, internal/cli/cli.go, internal/cli/stats_integration_test.go
- Depends: T-239, T-244

扩展 `internal/cli/stats.go` 与 `internal/cli/cli.go` 支持 `harness stats --evolution [--commits N] [--by task|commit] [--format md|json]`：调用 `IF-071` `Evolution` 输出模块演进事实表与变更共现对，确保 Markdown 与 JSON 数值取自同一结构体完全一致；校验非法 `--format`、`--by` 或 `--commits <= 0` 参数并返回明确错误与非 0 退出码；非 git 仓库或样本不足时输出明确原因说明与空列表且退出码为 0；在 `internal/cli/stats_integration_test.go` 补充覆盖 `AC-073-1`、`AC-073-2`、`AC-073-3` 全部正常、错误与边界用例的集成测试。

### T-246 架构拓扑图新增演进热力与隐性耦合叠加层
- Status: Done
- Covers: AC-073-4
- Design: MOD-24, IF-068, IF-071, FLOW-21, ADR-045
- Scope: internal/preview/**, design/**
- Depends: T-240, T-243

在 MOD-24 引入 MOD-19 依赖并复用 `IF-071` `AnalyzeEvolution`，在架构模块依赖拓扑图新增默认关闭的演进热力与隐性耦合叠加开关：开启后在模块节点上以非纯色双重编码（窗口变更频次角标 + 热点边框阶梯样式）展示演进热度，以独立虚线弧绘制隐性变更共现边（标注共现次数、耦合度、无静态依赖或跨 `Owner` 标签），点击节点或共现边在右侧详情抽屉查看完整演进事实；非 git 仓库或提交样本不足时开关置为禁用并给出明确原因提示；严格遵循 `ui` skill 与 `design/tokens.json` 语义 token，通过 `harness check ui` 及覆盖 `AC-073-4` 的单元测试与集成测试。

### T-247 实体解析器识别领域事件 EVT-n 并导出
- Status: Done
- Covers: AC-072-1
- Design: MOD-03, IF-001, IF-002, IF-050, ADR-044
- Scope: internal/model/model.go, internal/model/model_test.go
- Depends: T-235

保持 `IF-001`、`IF-002` 与 `IF-050` 签名不变，在 `internal/model/model.go` 扩展实体标题识别正则 `entityRe` 支持领域事件 `EVT` 前缀（编号格式 `EVT-\d{2,}`），自动组装入 `Project.ByKind["EVT"]` 与 `Project.ByID` 并在 `IF-050` `Export` 中确定性导出；在 `internal/model/model_test.go` 补充解析与导出单元测试。

### T-248 加载可选领域事件文档、事件快照辅助与锁文件条目
- Status: Done
- Covers: AC-072-1, AC-072-4
- Design: MOD-09, IF-009, ADR-044
- Scope: internal/workspace/events.go, internal/workspace/events_test.go, internal/workspace/lockitems.go, internal/workspace/workspace.go
- Depends: T-242, T-247

在 MOD-09 新增 events.go 提供可选产物 docs/architecture/events.md 与独立快照 docs/architecture/events.txt 的加载与格式化辅助（按 `EVT-` 前缀过滤 `Anchors()`，提供 `Events()`、`ParseEvents`、`FormatEvents`、`ExtractEvents`）；在 `internal/workspace/lockitems.go` 将 `EVT-n` 实体哈希与 `snapshot:EVT-n` 纳入 `LockItems()`（不存在领域事件文档与锚点时不增加任何锁文件条目）；补充单元测试。

### T-249 将 EVT-n 与事件文档正文纳入设计层单位批准
- Status: Done
- Covers: AC-072-1
- Design: MOD-15, IF-027, ADR-044
- Scope: internal/approval/approval.go, internal/approval/approval_test.go
- Depends: T-248

在 `internal/approval/approval.go` 中将领域事件实体 `EVT-n`（归 `design` 类型，批准链上游取 `Covers`）及可选产物 docs/architecture/events.md 正文纳入 `IF-027` `Units` 与批准链评估体系；不存在该可选产物时保持既有行为完全不变；在 `internal/approval/approval_test.go` 补充单元测试。

### T-250 扩展 Go、TypeScript、Python、Java 四种语言 IF-035 支持 EVT-n 锚点与 Payload 签名
- Status: Done
- Covers: AC-072-4
- Design: MOD-14, IF-035, ADR-044
- Scope: internal/lang/golang/**, internal/lang/typescript/**, internal/lang/python/**, internal/lang/java/**, internal/lang/textscan/**
- Depends: T-247

保持 `IF-035` `Analyzer` 接口签名与 `IF-n` 既有签名提取行为完全向后兼容，在 `internal/lang/textscan` 与 Go、TypeScript/JavaScript、Python、Java/Kotlin 四个语言包中扩展 `Anchors` 识别 `harness:EVT-n`（Python 为 `#`，其余为 `//`），并对 `EVT-` 锚点提取包含完整 Payload 字段定义的规范化类型签名（Go 提取完整 `struct`/`type` 声明，TypeScript 与 Java/Kotlin 提取配对 `{ ... }` 字段体，Python 提取缩进类体字段声明，去除注释并规范化空白）；补充四种语言的单元测试验证字段变更可触发签名变化。

### T-251 扩展 C/C++、Rust、Swift、C# 四种语言 IF-035 支持 EVT-n 锚点与 Payload 签名
- Status: Done
- Covers: AC-072-4
- Design: MOD-14, IF-035, ADR-044
- Scope: internal/lang/cpp/**, internal/lang/rust/**, internal/lang/swift/**, internal/lang/csharp/**
- Depends: T-250

保持 `IF-035` `Analyzer` 签名与 `IF-n` 既有提取行为完全不变，在 C/C++、Rust、Swift、C# 四个语言包中扩展 `Anchors` 识别 `// harness:EVT-n`，并对 `EVT-` 锚点提取包含完整 Payload 字段定义的规范化类型签名（配对 `{ ... }` 结构体/类/记录/枚举/接口体，去除注释并规范化空白）；补充四种语言的单元测试。

### T-252 扩展既有架构与追溯规则并新增领域事件结构规则 evt.01
- Status: Done
- Covers: AC-072-1, AC-072-2
- Design: MOD-05, IF-014, ADR-044
- Scope: internal/rules/builtin/util.go, internal/rules/builtin/arch_01.go, internal/rules/builtin/arch_03.go, internal/rules/builtin/trace_01.go, internal/rules/builtin/trace_02.go, internal/rules/builtin/trace_03.go, internal/rules/builtin/term_02.go, internal/rules/builtin/doc_04.go, internal/rules/builtin/evt_01.go, internal/rules/builtin/registry.go, internal/rules/builtin/testdata/evt.01/**
- Depends: T-244, T-249

扩展 `internal/rules/builtin/util.go` 的 `parseSteps` 同时识别同步调用 `MOD-a -> IF-n` 与异步步骤 `MOD-a => EVT-n`、`EVT-n => MOD-b`，更新 `arch.01` 与 `arch.03` 使 `arch.03` 仅校验同步步骤的静态 `Depends` 而不对异步步骤要求发布方依赖订阅方；扩展 `trace.01` ~ `trace.03`、`term.02` 与 `doc.04` 将 `EVT-n` 纳入有效设计元素、追溯编号与 `Domain` 统一语言校验；新增 `evt.01`（`Needs() == 0`）并在 `internal/rules/builtin/registry.go` 注册：校验 docs/architecture/events.md 中 `EVT-n` 编号格式、必填字段（`Status`/`Publisher`/`Subscribers`/`Covers`）、`// EVT-n` Payload 签名代码块与模块引用，`Subscribers` 为空且未标 `External` 时发出 `Warn: true` 孤儿告警，无事件文档且无异步流时静默通过；补充 `evt.01` 样本与回归测试。

### T-253 新增异步流与逻辑环规则 evt.02、evt.03
- Status: Done
- Covers: AC-072-2, AC-072-3
- Design: MOD-05, IF-014, ADR-044
- Scope: internal/rules/builtin/evt_02.go, internal/rules/builtin/evt_03.go, internal/rules/builtin/registry.go, internal/rules/builtin/testdata/evt.02/**, internal/rules/builtin/testdata/evt.03/**
- Depends: T-252

新增两条只读产物规则（`Needs() == 0`）并在 `internal/rules/builtin/registry.go` 注册：`evt.02` 校验 `FLOW-n` 异步发布 `MOD-a => EVT-n`（`MOD-a` 属于 `EVT-n.Publisher`）与异步订阅 `EVT-n => MOD-b`（`MOD-b` 属于 `EVT-n.Subscribers`），支持同一事件一对多扇出且不要求静态 `Depends`；`evt.03` 基于模块发布/订阅有向图静态检测跨事件异步逻辑环，存在闭环且环上无任一事件声明指向有效已批准 ADR（经 `IF-028` 校验）的 `Exempt-Cycle` 时报告失败并输出完整环路路径；补充违规与合规样本通过样本自检。

### T-254 新增领域事件源码锚点与演进保护规则 evt.04、evt.05
- Status: Done
- Covers: AC-072-4
- Design: MOD-05, IF-014, ADR-044
- Scope: internal/rules/builtin/evt_04.go, internal/rules/builtin/evt_05.go, internal/rules/builtin/registry.go, internal/rules/builtin/testdata/evt.04/**, internal/rules/builtin/testdata/evt.05/**
- Depends: T-251, T-253

新增 `evt.04`（`InputSources`）与 `evt.05`（`InputSources`）并在 `internal/rules/builtin/registry.go` 注册：`evt.04` 校验纳入范围且非计划中的 `EVT-n` 在所属发布方模块源码中存在有效 `harness:EVT-n` 锚点，且独立事件快照 docs/architecture/events.txt 与源码、设计文档 Payload 签名规范化一致（沿用未来版本 `Release > Current-Release` 与 `Todo` 任务计划中豁免策略）；`evt.05` 对比锁文件 `snapshot:EVT-n`，修改或删除已锁定事件 Payload 签名时要求 PRD 变更日志登记 `Breaking:` 变更或有效已批准 ADR，并在失败信息中列出受影响的订阅方模块及其 `Owner`；补充违规与合规样本通过样本自检。

### T-255 IF-039 Snapshot 按需写出 events.txt、Trace 纳入 EVT-n 与 pre-commit 接入
- Status: Done
- Covers: AC-072-1, AC-072-2, AC-072-3, AC-072-4
- Design: MOD-02, IF-039, IF-022, FLOW-12, FLOW-20, ADR-044
- Scope: internal/app/snapshot.go, internal/app/trace.go, internal/app/check.go, internal/app/ci_integration_test.go, internal/app/domain_events_integration_test.go
- Depends: T-238, T-254, T-259, T-260

扩展 `internal/app/snapshot.go`（`IF-039`）仅在存在 docs/architecture/events.md 或源码含 `harness:EVT-n` 锚点时按事件编号排序写出独立快照 docs/architecture/events.txt（无领域事件的项目不生成该文件，且不改动 `docs/architecture/interfaces.txt`）；更新 `internal/app/trace.go` 将有效 `EVT-n` 纳入覆盖矩阵设计元素列；在 `internal/app/check.go` 将 `evt.01`、`evt.02`、`evt.03` 加入 `preCommitAllRules` 与 `preCommitStage2Rules`，并同步更新 `internal/app/ci_integration_test.go` 的 `TestCheck_AC_013_3_N3` 将 `DEBT-030` 标为 `Resolved`；新增 domain_events_integration_test.go 端到端集成测试覆盖 `AC-072-1` ~ `AC-072-4` 全部正常、错误与边界用例。

### T-256 架构视图按需新增领域事件通道叠加层与异步虚线时序渲染
- Status: Done
- Covers: AC-072-5
- Design: MOD-24, IF-068, FLOW-20, ADR-044
- Scope: internal/preview/**, design/**
- Depends: T-246, T-249

扩展 MOD-24 离线评审页按需支持领域事件视图：仅当项目存在 docs/architecture/events.md 时启用架构视图的领域事件通道叠加开关（无事件文档的项目静默隐藏相关空控件）；模块详情抽屉新增本模块发布与订阅的 `EVT-n` 清单；`FLOW-n` 垂直生命线时序图以虚线开放箭头与独立事件标签区分异步发布/订阅步骤（`=>`）；严格遵循 `ui` skill 与 `design/tokens.json` 语义 token，通过 `harness check ui` 及覆盖 `AC-072-5` 的单元测试与集成测试。

### T-257 Release 16 端到端验收集成测试与切换 Current-Release 为 16
- Status: Done
- Covers: FR-071, FR-072, FR-073
- Design: MOD-01, IF-068, IF-069, IF-071, FLOW-19, FLOW-20, FLOW-21, ADR-043, ADR-044, ADR-045
- Scope: internal/cli/release16_integration_test.go
- Depends: T-245, T-255, T-256

新增 Release 16 端到端综合集成测试验证 `FR-071`（质量场景树 CLI 与评审页）、`FR-073`（演进耦合统计、告警与评审页叠加层）及 `FR-072`（领域事件建模、异步流、快照与评审页）全链路联动并确认 38 条验收用例全覆盖；将 `docs/PRD.md` 的 `Current-Release` 从 15 切换为 16，刷新全量测试报告、lint 报告与 unit 覆盖率报告并通过全量 `harness check`。

### T-258 修复纯产物阶段会话结束时 gate.stop 误跑源码与任务全量检查
- Status: Done
- Kind: fix
- Covers: AC-012-4, AC-067-1
- Design: MOD-11, IF-017, ADR-039
- Scope: internal/gate/session.go, internal/gate/stage.go, internal/gate/stage_test.go, internal/gate/gate_test.go
- Depends: T-235

解决 `docs/debt.md` 中 `DEBT-029`：在 `internal/gate/session.go` 与 `internal/gate/stage.go` 中让 `gate.stop` 对齐 `pre-commit` 的治理阶段感知判定——当不存在 `InProgress` 任务且工作区变动仅涉及 Stage 1（PRD 与 `harness.lock`）或 Stage 2（架构文档、ADR 与 `harness.lock`）产物时，仅运行对应阶段的文档规则，不再执行 `deps.03`、`task.08` 等下游源码与任务全量检查，避免纯需求/架构会话误阻断并向 `docs/progress.md` 写入 `## 未完成` 段而与 `AC-067-1` 阶段提交门禁冲突；补充回归单元测试并将 `DEBT-029` 标记为 `Resolved`。

### T-259 修复 ExtractInterfaces 按 IF- 前缀过滤避免混入 EVT-n 锚点
- Status: Done
- Kind: fix
- Covers: AC-072-4
- Design: MOD-09, IF-009, ADR-044
- Scope: internal/workspace/interfaces.go, internal/workspace/events_test.go
- Depends: T-248

解决 `docs/debt.md` 中 `DEBT-031`：在 `internal/workspace/interfaces.go` 的 `ExtractInterfaces()` 中按 `IF-` 前缀过滤 `s.Anchors()`，防止 `harness:EVT-n` 领域事件锚点混写入 `docs/architecture/interfaces.txt` 并触发 `if.02` 误报；在 `internal/workspace/events_test.go` 补充 `IF-n` 与 `EVT-n` 共存时的隔离单元测试，并将 `DEBT-031` 标记为 `Resolved`。

### T-260 修复 if.01 与 if.04 按 IF- 前缀隔离领域事件锚点与快照条目
- Status: Done
- Kind: fix
- Covers: AC-009-1, AC-009-5, AC-072-4
- Design: MOD-05, IF-014, ADR-044
- Scope: internal/rules/builtin/if_01.go, internal/rules/builtin/if_04.go, internal/rules/builtin/testdata/if.01/**, internal/rules/builtin/testdata/if.04/**
- Depends: T-254

解决 `docs/debt.md` 中 `DEBT-032`：在 `internal/rules/builtin/if_01.go` 遍历 `s.Anchors()` 时限定 `IF-` 前缀，避免把 `harness:EVT-n` 误报为未知接口锚点；在 `internal/rules/builtin/if_04.go` 筛选锁文件快照键时限定 `snapshot:IF-` 前缀，避免与 `evt.05` 对 `snapshot:EVT-n` 重复报告；补充 `if.01` 与 `if.04` 含领域事件锚点/快照的回归样本并通过样本自检，将 `DEBT-032` 标记为 `Resolved`。

### T-261 离线评审工作台视觉与排版重构
- Status: Done
- Kind: fix
- Covers: FR-070, FR-071, FR-072, FR-073
- Design: MOD-24, IF-068
- Scope: internal/preview/**, design/**
- Depends: T-256

依据 `docs/ui.md` 重构 `MOD-24` 离线 HTML 评审工作台与 `design/tokens.json` 语义 token：确立工程制图台（Architectural Drafting Desk）双主题表面与配色体系，收敛正文为 3 档字号标尺（`13px` / `14px` / `18px`，零小于 `13px` 微字）与 `tabular-nums` 等宽数字，消除装饰性胶囊、全大写眉标与嵌套卡片围栏，以紧凑 C4-1~C4-4 垂直层级尺、底线导航页签、分段筛选器与干净无网格文档阅读面重构主工作台；同步优化 C4-1~C4-3 及 UML 时序图 SVG 清晰度、清理展示摘要中的原始 Markdown 标记、声明显式过渡属性与 `prefers-reduced-motion` 支持，保持零外部网络引用、C4 官方五阶配色、`harness check ui` 0 违规及既有单元与集成测试全部通过。

### T-262 评审页左栏按 C4 层级动态联动大纲并将标题改为 harness preview
- Status: Done
- Kind: fix
- Covers: FR-070
- Design: MOD-24, IF-068
- Scope: internal/preview/**
- Depends: T-261

修复离线评审页两项交互与品牌体验问题：（1）左栏大纲随 `C1`~`C4` 抽象视角动态切换：`C1` 展示系统上下文要素（角色、核心系统、外部系统，点击联动高亮与右侧说明）、`C2` 展示架构分层容器（`Tier 4`~`Tier 0` 分层清单，点击高亮对应泳道并在右侧展示准入标准与所含模块，搜索框支持按分层或 `MOD-n` 筛选）、`C3` 随模式分别展示分层模块大纲 / `FLOW-n` 业务场景时序 / `EXT-n` 扩展点清单、`C4` 展示按所属模块分组的 `IF-n` 接口契约清单（支持按编号、签名或模块筛选并直达契约）；（2）将页面顶栏主标题与 `<title>` 统一改为 `harness preview`。保持 `harness check ui` 0 违规及既有单测与集成测试全部通过。

### T-263 根治残留命令快照导致 harness approve 反复弹窗与漏等活跃命令
- Status: Done
- Kind: fix
- Covers: AC-056-1
- Design: MOD-02, MOD-11, IF-024, IF-018, FLOW-08
- Flow: FLOW-08
- Scope: internal/app/approve.go, internal/app/approve_integration_test.go, internal/gate/gate.go, internal/gate/session.go, internal/gate/snapshot.go, internal/gate/gate_test.go
- Depends: T-071

保持 `IF-018` 与 `IF-024` 接口签名不变，从产生与消费两端根治 `.harness/snap/` 残留快照问题：（1）在 `internal/app/approve.go` 中，当检测到超过 `staleAfter`（10 分钟）的过期快照且人在终端确认 `y` 时，实际删除 `.harness/snap/` 下全部已过期的残留目录后重新检查 `gate.Running`，消除后续 `harness approve` 重复提示同一过期快照的问题，同时修复存在旧残留快照时忽略同一目录下较新活跃命令快照的漏等缺陷；（2）在 `internal/gate/gate.go`、`internal/gate/session.go` 与 `internal/gate/snapshot.go` 中，在 `SessionStart` 与 `Stop` 钩子触发时自动清理当前 `req.SessionID` 遗留在 `.harness/snap/<SessionID>` 的命令前快照（不触碰其他会话的快照），避免命令被中断、取消或未触发 `PostToolUse` 后留下孤儿目录；（3）在 `internal/app/approve_integration_test.go` 与 `internal/gate/gate_test.go` 补充回归测试覆盖确认清理不复发、过期与活跃快照共存仍等待、以及同会话 `SessionStart`/`Stop` 隔离清理。

### T-264 修复离线评审页详情栏按钮反转、仅看待批划过失效与分层图点击锁定
- Status: Done
- Kind: fix
- Covers: FR-070
- Design: MOD-24, IF-068
- Scope: internal/preview/preview.js, internal/preview/preview_render.js, internal/preview/template.html, internal/preview/preview_test.go
- Depends: T-262

修复离线 HTML 评审页三项交互缺陷：（1）详情栏开关按钮 `#btn-toggle-insp` 选中态反转：将 `active` 类与 `inspOpen` 正向绑定并在初始化与 `renderAll()` 中同步状态，使详情栏打开时按钮呈选中态、隐藏时取消选中态；（2）“仅看待批”筛选（`onlyPending`）在鼠标划过 `C4-2` 分层图后失效：将 `onlyPending` 的过滤状态与悬停/聚焦高亮正交组合，开启“仅看待批”后无论鼠标划过、移出还是点击分层图节点，已批准节点均持续保持淡化过滤；（3）`C4-2` 分层图单击模块后未真正锁定：在 `l2PinnedMod` 非空时，鼠标悬停或移出其他模块不再覆盖当前锁定的依赖连线与右侧详情栏，仅在单击另一模块、再次单击同一模块、点击空白画布或按 `Escape` 时切换或解除锁定，并为已锁定模块提供清晰选中视觉反馈；补充单元测试验证修复后的交互脚本与模板，通过 `harness check ui` 与既有测试。

### T-265 实现 MOD-06 锁文件 v3 与受保护压缩正文快照（IF-074 TextStore）
- Status: Done
- Covers: AC-075-2
- Design: MOD-06, IF-006, IF-074, ADR-047
- Scope: internal/lock/lock.go, internal/lock/textstore.go, internal/lock/lock_test.go
- Depends:

保持 `IF-006` 既有结构体与 `Read`/`Write` 签名不变，在 `internal/lock/` 新增 textstore.go 实现 `IF-074`（`// harness:IF-074`）：定义常量 `TextStoreFile = ".harness/approved-texts.json.gz"`，实现 `ReadTexts(path)`（缺失返回空 map 与 nil，损坏返回 error）、`WriteTexts(path, texts)`（字典序 JSON + 零时间戳 gzip 头确保两次写出逐字节一致）与 `(l *Lock) WriteV3(lockPath, textPath string, archived map[string]bool)`（写出 `version: 3` 且省略 `units.*.text` 的主锁文件，并将未归档单位正文写入压缩快照）；确保 `Read` 向后兼容读取 `version: 1/2/3`；在 `internal/lock/lock_test.go` 补充单元测试覆盖确定性、损坏容错、归档裁剪、v2/v3 互读与压缩体积缩减。

### T-266 实现 MOD-15 IF-072 BatchDigest 与锁文件 v3 正文按需回填
- Status: Done
- Covers: AC-074-2, AC-075-2
- Design: MOD-15, IF-029, IF-072, ADR-046, ADR-047
- Scope: internal/approval/approval.go, internal/approval/digest.go, internal/approval/approval_test.go
- Depends: T-265

在 `internal/approval/` 新增 digest.go 实现 `IF-072`（`// harness:IF-072`）`BatchDigest(s, pending)`：按单位编号字典序拼接 `(ID, Hash, 排序后的上游哈希集合)` 取 SHA-256 前 8 位小写十六进制（空切片返回空串）；在 `internal/approval/approval.go` 中扩展 `PendingIn` 与 `CascadePendingIn`，当 `s.Lock.Version >= 3` 且存在待批单位时按需调用 `lock.ReadTexts`（`IF-074`）回填 `Pending.Before`（缺失或损坏时保留空 `Before` 不失败，不阻塞普通检查与门禁）；补充单元测试覆盖校验码确定性、上游变动敏感性、级联集合与 v3 降级回填。

### T-267 实现 MOD-02 IF-073 Preflight 只读预检与 Approve 批次校验码及 v3 写锁
- Status: Done
- Covers: AC-074-1, AC-074-2, AC-074-3
- Design: MOD-02, IF-024, IF-073, IF-072, FLOW-22, ADR-046
- Scope: internal/app/preflight.go, internal/app/approve.go, internal/app/approveunit.go, internal/app/preflight_integration_test.go
- Depends: T-266

在 `internal/app/` 新增 preflight.go 实现纯只读 `IF-073`（`// harness:IF-073`）`Preflight(root, target, cascade)`：不接收 `Terminal`、不调用 `awaitAgent`、不写锁文件，复用 `unitViolations`、`approveCaseViolations`、`approveChecks`、上游硬阻断与 `reusedCoversHint`，调用 `IF-072 BatchDigest` 计算 8 位批次校验码，返回包含免责声明、新增/修改/失效与级联统计、待批清单、违规与精确人工批准命令的 `PreflightReport`；更新 `internal/app/approve.go` 与 `internal/app/approveunit.go`，在交互确认提示中输出同一 8 位批次校验码并在写入时经 `WriteV3`（`IF-074`）写出 `version: 3` 锁文件与正文快照；新增 preflight_integration_test.go 覆盖 `AC-074-1` 与 `AC-074-2` 全部用例。

### T-268 扩展 MOD-09 工作区识别归档任务索引与受保护正文快照路径常量
- Status: Done
- Covers: AC-075-1, AC-075-2
- Design: MOD-09, IF-009, ADR-047
- Scope: internal/workspace/workspace.go, internal/workspace/archive.go, internal/workspace/archive_test.go
- Depends: T-265

在 `internal/workspace/` 新增 archive.go 导出受保护正文快照路径常量 `LockTextsFile = lock.TextStoreFile` 并实现只读归档目录 `docs/tasks/archive/release-*.md` 轻量扫描，将已归档任务编号与 `Kind` 挂载到 `Snapshot.ArchivedTasks`（不将归档文件加入 `Project.Docs` 与活跃批准单位列表），同时确保 `workspace.Load` 在热路径读取 `harness.lock` 时绝不解压 `.harness/approved-texts.json.gz`；新增 archive_test.go 补充归档扫描、编号采集与热路径零解压单元测试。

### T-269 扩展 MOD-11 门禁拦截不带 --dry-run 的 approve 并保护正文快照文件
- Status: Done
- Covers: AC-074-3, AC-075-2
- Design: MOD-11, IF-017, ADR-046, ADR-047
- Scope: internal/gate/gate.go, internal/gate/command.go, internal/gate/gate_test.go, internal/gate/command_test.go
- Depends: T-268

在 `internal/gate/gate.go` 将 `workspace.LockTextsFile`（`.harness/approved-texts.json.gz`）加入 `protectedFiles()`（仅允许单条纯 `harness` 命令在 `AfterAllowed` 中更新）；在 `internal/gate/command.go` 中扩展 `gate.command` 判定：拦截代理执行不带 `--dry-run` 的 `harness approve` 命令并明确提示改用 preflight 子命令，同时放行 harness preflight 与 `harness approve --dry-run`；在 `gate_test.go` 与 `command_test.go` 补充覆盖 `AC-074-3/N1`、`AC-074-3/E1` 与正文快照写保护的单元测试。

### T-270 扩展 MOD-05 任务规则禁止复用已归档编号并兼容已归档前置依赖
- Status: Done
- Kind: fix
- Covers: AC-075-1, AC-075-2
- Design: MOD-05, IF-014, ADR-047
- Scope: internal/rules/builtin/task_01.go, internal/rules/builtin/task_02.go, internal/rules/builtin/task_03.go, internal/rules/builtin/task_04.go, internal/rules/builtin/commit_01.go, internal/rules/builtin/doc_02.go, internal/rules/builtin/doc_03.go, internal/rules/builtin/doc_04.go, internal/rules/builtin/util.go, internal/rules/builtin/testdata/task.01/**
- Depends: T-268

更新 `internal/rules/builtin/task_01.go`、`task_02.go`、`commit_01.go`、`doc_02.go`、`doc_03.go`、`doc_04.go` 与 `util.go`（及涉及 `Depends` 状态检查的 `task_03.go`、`task_04.go`）：当活跃 `docs/tasks.md` 中存在与 `s.ArchivedTasks` 重名的 `T-n` 编号时由 `task.01` 报告编号重复违规（`AC-075-1/E1`）；当活跃任务的 `Depends`、历史提交的 `Task:` 尾注或文档引用指向已归档的 `T-n` 时视为合法已完成任务，归档任务的 `Covers` 计入 `task.02` 覆盖，只读归档文档跳过 `doc.02`~`doc.04` 路径与引用误报，并将 `workspace.LockTextsFile` 加入 `generatedFiles` 与 `Change:` 提交白名单；在 `testdata/task.01/` 补充含归档任务的违规与合规样本并通过规则样本自检。

### T-271 实现 MOD-02 历史任务/进度归档（IF-075）、Lock 迁移 v3 与 PRD 分片（IF-076）
- Status: Done
- Covers: AC-075-1, AC-075-2, AC-075-3
- Design: MOD-02, IF-023, IF-075, IF-076, FLOW-23, ADR-047
- Scope: internal/app/archive.go, internal/app/shard.go, internal/app/lock.go, internal/app/check.go, internal/app/archive_integration_test.go, internal/app/shard_integration_test.go, internal/app/unitapprove_integration_test.go
- Depends: T-266, T-268, T-270

在 `internal/app/` 新增 archive.go 实现 `IF-075`（`// harness:IF-075`）`Archive(root, opt)`：筛选目标 Release 范围内已 `Done`（且覆盖需求归属版本不大于 `opt.Release`）的任务及对应 `docs/progress.md` 条目迁入 `docs/tasks/archive/release-<R>.md` 与 `docs/progress/archive/release-<R>.md`（存在未完成任务且 `!opt.OnlyDone` 时拒绝并列出编号，无匹配项时不改写磁盘），并调用 `WriteV3` 升级锁文件与裁剪归档任务正文；更新 `internal/app/lock.go`（`IF-023`）在写入锁文件时合并既有正文并自动迁移写出 `version: 3` 锁文件与 `.harness/approved-texts.json.gz`，更新 `internal/app/check.go` 使阶段 `pre-commit` 同样识别 `workspace.LockTextsFile`，并同步更新 `internal/app/unitapprove_integration_test.go` 的版本号断言；新增 shard.go 实现 `IF-076`（`// harness:IF-076`）`ShardPRD(root, opt)`，按原文保哈希拆分 `docs/PRD.md` 的 `FR` 条目至 `docs/prd/<分片名>.md` 并在 `docs/PRD.md` 写入分片索引；补充集成测试覆盖 `AC-075-1`、`AC-075-2`、`AC-075-3` 全部正常、错误与边界用例（含无 Git 目录与损坏快照降级）。

### T-272 实现 MOD-02 实体摘要索引与按需最小依赖锥上下文提取（IF-077 Context）
- Status: Done
- Covers: AC-075-4
- Design: MOD-02, IF-077, FLOW-23, ADR-047
- Scope: internal/app/context.go, internal/app/context_integration_test.go
- Depends: T-268

在 `internal/app/` 新增 context.go 实现 `IF-077`（`// harness:IF-077`）`Index(root, format)` 与 `Context(root, id, format)`：`Index` 输出全项目活跃实体的紧凑摘要表（编号、类型、标题、状态、版本、覆盖与依赖边，支持 `md` 与 `json` 且两格式实体数完全一致）；`Context` 校验目标实体编号存在性（不存在返回明确错误），按追溯图仅提取目标实体（覆盖 `T-n`、`FR-n`/`NFR-n`、`MOD-n` 及其他实体视角）的最小直接上下游依赖锥正文与正文中命中的 `TERM` 定义，严格排除无关历史任务与无关需求；补充集成测试覆盖 `AC-075-4` 全部用例。

### T-273 在 MOD-24 评审页底栏展示 IF-072 8 位批次校验码
- Status: Done
- Covers: AC-074-2
- Design: MOD-24, IF-068, IF-072, FLOW-22, ADR-046
- Scope: internal/preview/preview.go, internal/preview/types.go, internal/preview/template.html, internal/preview/preview_test.go
- Depends: T-264, T-266

在 `internal/preview/preview.go` 中调用 `approval.BatchDigest`（`IF-072`）计算当前评审目标集合的 8 位批次校验码，经 `types.go` 传入 `template.html` 并在底部操作栏精确批准命令旁以 `design/tokens.json` 语义 token 展示该校验码（与 harness preflight 及交互式 `harness approve` 保持一致）；在 `preview_test.go` 补充单元测试验证单目标与 `--cascade` 模式下评审页输出与 `IF-072` 一致的校验码，并通过 `harness check ui`。

### T-274 更新 MOD-13 阶段 skill 模板衔接 preflight、index 与 context
- Status: Done
- Covers: AC-074-4, AC-075-5
- Design: MOD-13, IF-020, ADR-046, ADR-047
- Scope: internal/scaffold/templates/skills/**, internal/scaffold/skills_integration_test.go
- Depends: T-267, T-272

更新 `internal/scaffold/templates/skills/` 中 `clarify`、`change`、`architect`、`plan` 四个产物阶段 skill 模板，在 `harness preview --open` 与交由人批准前增加自动运行 harness preflight <目标> 确认 0 阻断并附 8 位批次校验码的指引（`AC-074-4`）；更新 `implement`、`review`、`plan`、`architect`、`change` 五个 skill 模板，增加优先使用 harness index 与 harness context <实体编号> 获取最小依赖锥上下文的指引（`AC-075-5`）；在 `skills_integration_test.go` 补充静态测试覆盖 `AC-074-4` 与 `AC-075-5`。

### T-275 接入 MOD-01 CLI 子命令、完成 Release 17 端到端验收与切换 Current-Release
- Status: Done
- Covers: FR-074, FR-075
- Design: MOD-01, IF-073, IF-075, IF-076, IF-077, FLOW-22, FLOW-23, ADR-046, ADR-047
- Scope: internal/cli/cli.go, internal/cli/preflight.go, internal/cli/archive.go, internal/cli/context.go, internal/cli/release17_integration_test.go
- Depends: T-267, T-269, T-271, T-272, T-273, T-274

在 `MOD-01 cli` 接入 harness preflight [--cascade] [--json] <target>、`harness approve --dry-run`（与 `--view` 互斥返回退出码 2，直接路由至 `IF-073`）、harness archive --release <R> [--only-done] [--dry-run]、harness shard prd [--by release|group] [--dry-run] [--force]、harness index [--format md|json] 与 harness context <ID> [--format md|json]，同步更新 `usage` 与 `commands` 列表；新增 release17_integration_test.go 端到端集成测试覆盖 `FR-074` 与 `FR-075` 全链路验收用例；验证通过后更新 `docs/architecture/interfaces.txt`、将 `docs/PRD.md` 的 `Current-Release` 切换为 17、同步更新本仓库 skill 文件并跑通全量 `harness check`（含 `lint`、`unit`、`smoke`、`ui`）。

### T-276 实现 MOD-19 按规则拦截分布扩展（IF-071）与单模块文件共现剖析（IF-078）
- Status: Done
- Covers: AC-076-1
- Design: MOD-19, IF-071, IF-078, FLOW-24, ADR-048
- Scope: internal/metrics/evolution.go, internal/metrics/xray.go, internal/metrics/evolution_test.go, internal/metrics/xray_test.go
- Depends:

在 `internal/metrics/evolution.go` 为 `IF-071` `ModuleEvolution` 新增 `BlocksByRule` 字段，统计近 30 天 `.harness/events.jsonl` 中命中各模块文件的按规则编号拆解拦截次数；新增 xray.go 实现 `IF-078`（`// harness:IF-078`）`XRay(root, moduleID, opt)`，校验目标活跃模块与聚合维度参数，复用机械重构与超广跨模块提交过滤口径，计算该模块滑动窗口内文件级变更频次、增删行数、作者数与满足共现阈值的文件共现对（非 git 或样本不足时返回空列表与 `InsufficientReason`）；在 `internal/metrics/evolution_test.go` 与 xray_test.go 补充接口单元测试与边界场景覆盖。

### T-277 实现 MOD-02 新工程只读环境诊断（IF-079 Doctor）
- Status: Done
- Covers: AC-077-1
- Design: MOD-02, IF-079, FLOW-25, ADR-048
- Scope: internal/app/doctor.go, internal/app/doctor_integration_test.go
- Depends:

在 `internal/app/` 新增 doctor.go 实现纯只读 `IF-079`（`// harness:IF-079`）`Doctor(root)`：依次确定性检查（1）Git 仓库与本地 `pre-commit`/`commit-msg` 钩子可执行状态；（2）`harness.json` 存在性与解析有效性、声明的 `languages`/`sourcePaths` 与 `tools.<lang>.cwd` 目录有效性；（3）经 `IF-062` 按声明语言检查 `format`/`lint`/`test` 工具命令首词在 `PATH` 中的可执行性；（4）经 `IF-021` 校验已启用代理钩子配置一致性及 `start`/`smoke` 配置状态（`start` 缺失记为 `warn`）。逐项返回 `pass`/`warn`/`fail` 与可操作修复命令，空目录或未初始化仓库优雅降级且不写任何文件；新增 doctor_integration_test.go 补充 `IF-079` 单元测试与 `AC-077-1` 集成用例。

### T-278 实现 MOD-19 需求与架构驱动的无用代码候选审计（IF-080 Prune）
- Status: Done
- Covers: AC-078-1
- Design: MOD-19, IF-080, FLOW-26, ADR-048
- Scope: internal/metrics/prune.go, internal/metrics/prune_integration_test.go
- Depends:

在 `internal/metrics/` 新增 prune.go 实现零外部依赖、严格只读的 `IF-080`（`// harness:IF-080`）`Prune(root)`：基于含源码快照与语言分析器（`IF-035`、`IF-046`）确定性扫描 7 类无用代码与冗余依赖候选（`orphan-source`、`stale-anchor`、`unused-interface`、`orphan-event`、`dead-test`、`ghost-dep`、`unused-dep`），自动排除 `EXT-n` 扩展点接口、入口模块与无源文件的计划中模块，按 `(Category, File, Line, Ref)` 稳定排序；新增 prune_integration_test.go 补充 `IF-080` 单元测试与 `AC-078-1` 集成用例。

### T-279 新增 MOD-13 的 evolve、init、prune 内置流程 skill 模板与静态校验
- Status: Done
- Covers: AC-076-2, AC-077-2, AC-078-2
- Design: MOD-13, IF-020, ADR-048
- Scope: internal/scaffold/templates/skills/**, internal/scaffold/skills_integration_test.go
- Depends:

在 `internal/scaffold/templates/skills/` 新增 evolve/SKILL.md、init/SKILL.md 与 prune/SKILL.md 三个由 `go:embed` 自动分发的内嵌 skill 模板：`evolve` 声明 `check: harness check evo arch trace`，规范五源诊断、`--xray` 拆分接缝、冷模块不动红线、`Kind: mechanical` 搬迁及 ADR 经 `harness preflight` 与 `harness preview --open` 交接；`init` 声明 `check: harness check cfg ci`，规范只读探测、环境诊断体检、禁止代理直写 `harness.json` 红线及衔接 `clarify`；`prune` 声明 `check: harness check trace deps test`，规范两阶段安全清理、严禁未经人确认直接批量删代码与先合规变更再切片清理红线；在 `internal/scaffold/skills_integration_test.go` 补充 `AC-076-2`、`AC-077-2`、`AC-078-2` 静态测试。

### T-280 接入 MOD-01 CLI 子命令、完成 Release 18 端到端验收与切换 Current-Release
- Status: Done
- Covers: FR-076, FR-077, FR-078
- Design: MOD-01, MOD-02, MOD-13, IF-020, IF-026, IF-071, IF-078, IF-079, IF-080, FLOW-07, FLOW-24, FLOW-25, FLOW-26, ADR-048
- Flow: FLOW-07
- Scope: internal/cli/cli.go, internal/cli/stats.go, internal/cli/doctor.go, internal/cli/prune.go, internal/cli/release18_integration_test.go, internal/scaffold/templates/skills/init/SKILL.md, internal/app/init_integration_test.go
- Depends: T-276, T-277, T-278, T-279

在 `internal/cli/stats.go` 接入 `blocksByRule` 输出与 `--xray <MOD-n>` 子开关（未搭配 `--evolution` 单独使用时返回参数错误与非 0 退出码）；新增 doctor.go 与 prune.go 接入 harness doctor [--json]（存在 `fail` 项退出码 1，否则 0）与 harness prune [--format md|json]（只列事实退出码 0，非法 `--format` 退出码 2），同步更新 `internal/cli/cli.go` 的 `usage`、`commands` 列表与主分发；同步消除 `internal/scaffold/templates/skills/init/SKILL.md` 示意语言清单路径的 `doc.02` 误报并更新 `internal/app/init_integration_test.go` 的 `goInitFiles` 期望技能清单；新增 release18_integration_test.go 端到端集成测试覆盖 `FR-076`、`FR-077`、`FR-078` 全部 17 条验收用例；验证通过后刷新 `docs/architecture/interfaces.txt`、将 `docs/PRD.md` 的 `Current-Release` 切换为 18、同步新 skill 至本仓库并跑通全量 `harness check`（含 `lint`、`unit`、`smoke`、`ui`）。

### T-281 实现 MOD-06 违规基线存储（IF-081）与锁文件多仓契约/出处扩展（IF-006）
- Status: Done
- Covers: AC-079-1, AC-080-3, AC-081-2
- Design: MOD-06, IF-006, IF-081, ADR-049
- Scope: internal/lock/lock.go, internal/lock/textstore.go, internal/lock/baseline.go, internal/lock/baseline_test.go, internal/lock/lock_test.go
- Depends:

在 `internal/lock/` 新增 baseline.go 实现 `IF-081`（`// harness:IF-081`）：定义 `BaselineFile`（`.harness/baseline.json`）、`Baseline` 与 `BaselineEntry`，提供 10 条允许冻结存量噪音规则白名单 `AllowlistedBaselineRules`（`lint.01`、`deps.03`~`deps.06`、`supp.01`、`ui.01`~`ui.03`、`unit.03`）、确定性违规指纹 `Fingerprint`、`ReadBaseline` 与按规则/文件/指纹排序去重的 `WriteBaseline`；在 `internal/lock/lock.go` 为 `Lock` 追加可选字段 `Contracts`（`ContractLock` 映射）及为 `UnitApproval` 追加可选字段 `Source`（不引入新增无锚点公开符号，保持 v1/v2/v3 向后兼容）；在 baseline_test.go 与 `internal/lock/lock_test.go` 补充 `IF-081` 接口单元测试与读写往返覆盖。

### T-282 扩展 MOD-09 快照支持违规基线、产品模式、上游契约配置与变更行号辅助
- Status: Done
- Covers: AC-079-2, AC-080-1, AC-081-1, AC-081-2
- Design: MOD-09, IF-009, IF-010, ADR-049
- Scope: internal/workspace/workspace.go, internal/workspace/baseline.go, internal/workspace/baseline_test.go
- Depends: T-281

在 `internal/workspace/workspace.go` 为 `Config` 追加可选字段 `Mode` 与 `UpstreamContracts`，为 `Snapshot` 追加可选字段 `Baseline` 并在 `Load` 时按需加载违规基线（不存在时为 `nil`）；新增 baseline.go 定义 `UpstreamContract`、复用导出 `BaselineFile = lock.BaselineFile` 供门禁保护、实现基于 `s.Repo`（`IF-007`）的 `(s *Snapshot) ChangedLines()`（结合 `DiffFiles("HEAD")` 与 `FileAt("HEAD", path)` 做纯 Go 行比对，未跟踪文件视为全行变更）与 `(s *Snapshot) HeadCommit()`（非 Git 或无提交返回 `"none"`）；在 baseline_test.go 补充配置加载、变更行号与 HEAD 哈希单元测试。

### T-283 加固 MOD-11 门禁保护违规基线文件与阻断代理冻结基线
- Status: Done
- Covers: AC-079-1
- Design: MOD-11, IF-017, FLOW-27, ADR-049
- Scope: internal/gate/gate.go, internal/gate/command.go, internal/gate/gate_test.go
- Depends: T-282

在 `internal/gate/gate.go` 将 `workspace.BaselineFile` 加入 `protectedFiles()`，确保代理通过写入或重定向直接修改 .harness/baseline.json 被 `gate.protect` 拒绝；在 `internal/gate/command.go` 的 `humanOnly` 判定中拦截代理调用基线冻结命令并提示由人在终端执行，放行只读迁移扫描与单向收缩；在 `internal/gate/gate_test.go` 补充写保护与命令拦截单元测试。

### T-284 新增 MOD-05 内置规则 base.01（基线单向棘轮）与 ctr.01（离线跨仓契约引用）
- Status: Done
- Covers: AC-079-2, AC-081-2
- Design: MOD-05, IF-014, IF-081, IF-006, FLOW-27, FLOW-29, ADR-049
- Scope: internal/rules/builtin/base_01.go, internal/rules/builtin/ctr_01.go, internal/rules/builtin/doc_04.go, internal/rules/builtin/util.go, internal/rules/builtin/arch_03.go, internal/rules/builtin/evt_02.go, internal/rules/builtin/registry.go, internal/rules/builtin/testdata/base.01/**, internal/rules/builtin/testdata/ctr.01/**, internal/rules/builtin/release19_test.go
- Depends: T-282

在 `internal/rules/builtin/` 新增 base_01.go 实现 `base.01`（声明 `InputGit`；当仓库存在违规基线时对比 `HEAD` 或提交范围父提交，若在无有效已批准 ADR 引用 .harness/baseline.json 的情况下新增违规指纹则报告违规，仅删除旧条目收缩时通过）与 ctr_01.go 实现 `ctr.01`（当项目配置 `upstreamContracts` 或锁文件含 `contracts` 段时，100% 离线扫描架构文档与流程步骤中的 `<alias>:IF-n`、`<alias>:EVT-n` 引用并核验其存在于本地 `s.Lock.Contracts`，绝不访问网络或上游目录）；在 `internal/rules/builtin/registry.go` 登记两条规则，补齐 `testdata/` 违规/合规样本与 release19_test.go 单元测试。

### T-285 实现 MOD-02 存量扫描与基线编排（IF-082）及 Check 过滤（基线/变更行/产品模式）
- Status: Done
- Covers: AC-079-1, AC-079-2, AC-080-1
- Design: MOD-02, IF-022, IF-082, FLOW-27, ADR-049
- Scope: internal/app/baseline.go, internal/app/check.go, internal/app/baseline_integration_test.go
- Depends: T-283, T-284

在 `internal/app/` 新增 baseline.go 实现 `IF-082`（`// harness:IF-082`）：`MigrateScan(root)` 只读盘点语言分布、源文件数及按规则区分可冻结噪音与不可冻结红线的违规计数；`BaselineFreeze(root)` 仅将 10 条允许冻结存量噪音规则的当前违规指纹确定性写入 .harness/baseline.json；`BaselineShrink(root)` 对照当前原始检查结果单向移除已消除条目且绝不新增；更新 `internal/app/check.go` 的 `IF-022 Check`：（1）当 `Config.Mode == "product"` 且未显式指定规则时仅运行产品层适用规则（跳过源码/工具/测试/架构/任务规则）；（2）当存在违规基线时仅豁免命中白名单且行号不在 `s.ChangedLines()` 范围内的已冻结旧债，红线规则永不豁免；新增 baseline_integration_test.go 覆盖 `IF-082` 单元测试与基线/变更行/产品模式场景。

### T-286 实现 MOD-02 产品离线规格包导出与下游增量同步（IF-083 SpecBundle）
- Status: Done
- Covers: AC-080-2, AC-080-3
- Design: MOD-02, IF-083, FLOW-28, ADR-049
- Scope: internal/app/spec.go, internal/app/spec_integration_test.go
- Depends: T-285

在 `internal/app/` 新增 spec.go 实现 `IF-083`（`// harness:IF-083`）：`ExportSpec(root, outDir)` 校验产品层规则通过且无 `Open` 待澄清项后，导出 `docs/PRD.md`（及存在的 `docs/prd/*.md`、UI 规范与设计 token）与确定性清单 spec-manifest.json（含文件 SHA-256 与已批准产品层单位哈希/批准人/时间，无易变时间戳）；`SyncSpec(root, bundleDir, dryRun)` 校验清单格式与全部文件 SHA-256（篡改或缺失即拒绝且不改写磁盘），将规格文件同步至工作区，把已批准产品层单位（附 `source` 出处）合并入本地锁文件（保留本地工程层批准与 v3 正文快照），并利用 `upstream` 哈希图报告受改动需求波及的下游单位；`dryRun` 仅返回同步计划不写磁盘；新增 spec_integration_test.go 覆盖 `IF-083` 单元测试与导出/同步/篡改校验场景。

### T-287 实现 MOD-02 多仓契约导出、离线锁定与跨仓工作区协调（IF-084 Federation）
- Status: Done
- Covers: AC-081-1, AC-081-2, AC-081-3
- Design: MOD-02, IF-084, FLOW-29, ADR-049
- Scope: internal/app/federation.go, internal/app/federation_integration_test.go
- Depends: T-286

在 `internal/app/` 新增 federation.go 实现 `IF-084`（`// harness:IF-084`）：`ExportContracts(root, outFile)` 确定性提取仓库名、`HeadCommit()`（无 Git 记 `"none"`）与全部 Active `IF-n`/`EVT-n` 签名快照写出离线契约包（默认 harness-contracts.json）；`SyncContracts(root)` 读取 `Config.UpstreamContracts` 校验各契约包并写入本地锁文件 `Contracts` 段，检测相对已锁版本的删除或签名变更并输出 `Breaking` 差异清单；`WorkspaceTrace(root, format)` 与 `WorkspaceCheck(root)` 读取顶层 harness.work.json 汇总跨仓需求到 `<repo>:<MOD-n>` 覆盖矩阵并核验各消费方锁定契约与提供方当前 Active 快照的一致性；新增 federation_integration_test.go 覆盖 `IF-084` 单元测试与联邦场景。

### T-288 实现 MOD-13 产品模式初始化支持与四阶段 migrate 内置 skill 模板
- Status: Done
- Covers: AC-079-3, AC-080-1
- Design: MOD-13, MOD-02, IF-020, IF-021, IF-026, FLOW-07, FLOW-28, ADR-049
- Flow: FLOW-07
- Scope: internal/scaffold/scaffold.go, internal/scaffold/ci.go, internal/scaffold/rule.go, internal/scaffold/templates/skills/migrate/SKILL.md, internal/scaffold/skills_integration_test.go, internal/scaffold/scaffold_test.go, internal/app/init_integration_test.go
- Depends: T-285

在 `internal/scaffold/scaffold.go` 与 `internal/scaffold/ci.go` 扩展 `IF-020 InitOptions` 支持 `Mode`（`""` 标准模式 / `"product"` 产品模式，非法取值返回参数错误且不写文件）：产品模式生成带 `"mode": "product"` 的轻量 `harness.json`、仅分发 `clarify`/`change`/`ui` 三个产品期 skill 与仅运行 `prd`/`term`/`ui`/`approve` 检查的产品期 CI 模板，并同步更新 `IF-021 Expected`；新增内置四阶段 migrate skill 模板（frontmatter 声明 `name: migrate` 与 `check: harness check cfg arch`，规范 Phase 0~3 存量评估、绞杀切片/全仓冻结抉择、增量逆向与基线单向收缩及禁止代理直写受保护文件红线，正文避免反引号包裹示意路径或未注册子命令）；同步更新 `internal/app/init_integration_test.go` 的 `goInitFiles` 列表并在 `internal/scaffold/skills_integration_test.go` 与 `internal/scaffold/scaffold_test.go` 补充 `AC-079-3` 与 `AC-080-1` 覆盖测试。

### T-289 接入 MOD-01 Release 19 CLI 子命令、端到端验收与切换 Current-Release
- Status: Done
- Covers: FR-079, FR-080, FR-081
- Design: MOD-01, MOD-06, IF-026, IF-081, IF-082, IF-083, IF-084, FLOW-27, FLOW-28, FLOW-29, ADR-049
- Flow: FLOW-27
- Scope: internal/cli/cli.go, internal/cli/migrate.go, internal/cli/spec.go, internal/cli/federation.go, internal/cli/release19_integration_test.go, internal/lock/baseline.go, internal/lock/baseline_test.go
- Depends: T-286, T-287, T-288

在 `internal/cli/` 扩展 `init` 支持 `--mode product`（非法 mode 退出码 2），新增 migrate.go、spec.go 与 federation.go 接入迁移扫描、基线冻结与单向收缩、规格包导出与同步、契约导出与锁定及跨仓工作区追溯与兼容审计全部子命令，同步更新 `internal/cli/cli.go` 的 `usage`、`commands` 列表与主分发；在 `internal/lock/baseline.go` 修正 `.harness` 为普通文件时 `ReadBaseline` 将 `ENOTDIR` 视同无基线文件（保障 `AC-028-2/E1` 回归通过）；新增 release19_integration_test.go 端到端集成测试完整覆盖 `FR-079`、`FR-080`、`FR-081` 全部 28 条验收用例；验证通过后刷新 `docs/architecture/interfaces.txt`、同步新 skill 至本仓库、将 `docs/PRD.md` 的 `Current-Release` 切换为 19 并跑通全量 `harness check`（含 `lint`、`unit`、`smoke`、`ui`）。

### T-290 实现 MOD-15 全量拓扑引导批准队列规划与成环检测（IF-085 PlanPending）
- Status: Done
- Covers: AC-082-1
- Design: MOD-15, IF-085, IF-072, FLOW-30, ADR-050
- Scope: internal/approval/plan.go, internal/approval/plan_test.go
- Depends:

在 `internal/approval/` 新增 plan.go 实现纯只读 `IF-085`（`// harness:IF-085`）`Plan(s *workspace.Snapshot, byUnit bool) (ApprovalPlan, error)`：扫描全项目未批准与批准失效单位（沿用 `approve.01` 约定忽略历史 `Done` 任务因上游演进引起的级联失效），执行全局 Kahn 拓扑排序并检测上游引用环（成环时返回确定性成环单位列表 `Cycle` 且 `Batches` 为空）；默认按 `(拓扑层, 文件)` 聚类为有序 `PlanBatch`（遇跨文件依赖交错时自动拆分为前后批次确保批内及批间零上游缺口），`byUnit` 为真时按拓扑序逐单位独立成批；每批经 `IF-072 BatchDigest` 计算 8 位防漂移校验码、记录前置批次依赖 `DependsOn` 并经 `HydratePending` 按需回填旧正文；新增 plan_test.go 覆盖多文件拓扑、跨文件交错拆分、`--by-unit`、历史 `Done` 任务过滤与引用环检测单元测试。

### T-291 扩展 MOD-09 配置支持可选 onApproveComplete 完成钩子（IF-010）
- Status: Done
- Covers: AC-083-3
- Design: MOD-09, IF-010, ADR-050
- Scope: internal/workspace/workspace.go, internal/workspace/workspace_test.go
- Depends:

在 `internal/workspace/workspace.go` 的 `Config` 结构体追加可选字段 `OnApproveComplete string`（`json:"onApproveComplete,omitempty"`），保持未声明该字段的既有 `harness.json` 默认空字符串且完全兼容；在 `internal/workspace/workspace_test.go` 补充配置解析与默认值单元测试。

### T-292 扩展 MOD-19 事件日志结构支持 approve_complete 计数（IF-044）
- Status: Done
- Covers: AC-083-3
- Design: MOD-19, IF-044, FLOW-31, ADR-050
- Scope: internal/metrics/metrics.go, internal/metrics/events_test.go
- Depends:

在 `internal/metrics/metrics.go` 的 `Event` 结构体非破坏追加可选 JSON 字段 `Approved`、`Skipped`、`Remaining`（均带 `omitempty`），供 `approve_complete` 事件与完成钩子失败告警记录；在 `internal/metrics/events_test.go` 补充 `approve_complete` 事件追加与读取往返测试，确认不破坏既有事件日志字段与轮转行为。

### T-293 更新 MOD-11 门禁命令判定（拦截无参 approve、放行只读 wait-approve）
- Status: Done
- Covers: AC-082-3, AC-083-3
- Design: MOD-11, IF-017, ADR-050
- Scope: internal/gate/command.go, internal/gate/command_test.go
- Depends:

在 `internal/gate/command.go` 核验并完善 `harness approve` 拦截判定：无目标参数的 `harness approve`（含 `--by-unit`、`--no-view` 等参数且不含 `--dry-run`）一律拒绝并提示改用只读 `harness preflight` 或交由人在终端执行，同时显式放行只读等待命令 harness wait-approve（允许代理后台挂起等待批准完成）；在 `internal/gate/command_test.go` 补充无参 `approve` 拦截与只读 wait-approve 放行单元测试。

### T-294 实现 MOD-02 全局试算预检与有状态引导批准会话（IF-086）
- Status: Done
- Covers: AC-082-1, AC-082-2, AC-082-3
- Design: MOD-02, IF-086, IF-085, IF-072, FLOW-30, ADR-050
- Scope: internal/app/guided.go, internal/app/guided_integration_test.go
- Depends: T-290, T-291

在 `internal/app/` 新增 guided.go 实现 `IF-086`（`// harness:IF-086`）的 `PreflightAll(root, byUnit)`、`FormatGuidedPreflightText`、`NewGuidedSession(root, byUnit, identity)` 与 `ApproveGuided(root, byUnit, t)`：全局预检将完整拓扑待批队列一次性写入 `provisionalSnapshot` 试算全部批准前规则（文档规则、`AC-065-3`、`AC-046-7` 与复用提示），消除前置未批上游引发的假性 `approve.01` 报错并一次性暴露全部真实阻断违规与成环引用；`GuidedSession` 暴露 `Batches()`、`CurrentIndex()`、`ApproveCurrent(expectedDigest)`（现场重载快照、按 `AC-056-1` 等待活跃代理命令、核验 `BatchDigest` 防 TOCTOU 漂移并立即写锁文件 v3 与正文快照）、`SkipCurrent()`（沿 `DependsOn` 级联跳过下游依赖批次并写明上游编号）及 `Summary()`；`ApproveGuided` 通过可选 `ChoiceTerminal` 支持终端 `y`/`s`/`q` 交互（向后兼容原 `Terminal`）；新增 guided_integration_test.go 覆盖全局去假阳性预检、违规前置阻断、逐批落盘、`q` 中断保留与跳过级联传播。

### T-295 实现 MOD-02 只读等待唤醒（WaitApprove）并更新 NFR-001 回环静态检查
- Status: Done
- Covers: AC-083-3
- Design: MOD-02, IF-086, FLOW-31, ADR-050
- Scope: internal/app/wait_approve.go, internal/app/wait_approve_integration_test.go, internal/app/determinism_integration_test.go
- Depends: T-294

在 `internal/app/` 新增 wait_approve.go 实现严格只读的 `WaitApprove(ctx, root, timeout)` 与 `FormatWaitApproveText`：调用 `IF-085 Plan` 与 `IF-028 Summarize`，启动时已无待批项则立即返回 `Completed: true` 及可开工任务与下一步建议 skill；存在待批项时按可配置轮询间隔监听直至全部待批清零后返回，超时返回 `ErrWaitTimeout` 并附剩余待批摘要，绝不写任何文件；同步按 `NFR-001` 与 `ADR-050` 更新 `internal/app/determinism_integration_test.go` 的 `TestCheck_AC_N001_1_E1`，除 `internal/audit` 外仅放行 `internal/preview` 引入网络标准库且静态断言 `internal/preview` 严禁包含任何外发客户端调用（`http.Get`/`http.Post`/`http.DefaultClient`/`http.Client`/`net.Dial`）；新增 wait_approve_integration_test.go 覆盖即刻返回、异步落盘唤醒与超时场景。

### T-296 实现 MOD-24 本机 127.0.0.1 回环 4 位 PIN 审批会话服务端（IF-087）
- Status: InProgress
- Covers: AC-083-2
- Design: MOD-24, IF-087, IF-072, FLOW-31, ADR-050
- Scope: internal/preview/server.go, internal/preview/server_test.go
- Depends: T-295

在 `internal/preview/` 新增 server.go 实现 `IF-087`（`// harness:IF-087`）`ServeApproval(root, ctrl, opt)`：仅监听本机回环 `127.0.0.1:0`（零外发网络调用），使用 `crypto/rand` 在内存生成 256 位十六进制访问令牌与 4 位数字一次性 PIN 码（PIN 仅通过 `opt.Notify` 打印到人工交互终端，绝不落盘或写入 HTML）；若 `opt.OpenBrowser` 为真则打开带 `#token=<令牌>` 的回环地址，打开失败立即关闭监听并返回 `ErrOpenBrowser`；提供 `/api/state`、`/api/unlock`（校验令牌与 4 位 PIN，连续输错 5 次立即锁定并终止服务返回错误）、`/api/approve`（校验令牌、已解锁状态、仅限首位批次且携带当前 `BatchDigest`，漂移返回 409、未授权返回 403）与 `/api/skip`（仅限首位批次，调用 `ctrl.SkipCurrent()`）；支持空闲超时（默认 15 分钟）自动关闭与全部处理完毕自动退出；新增 server_test.go 覆盖令牌校验、PIN 5 次错锁、顺序锁、漂移拒绝、跳过传播、空闲超时与浏览器打开失败回退。

### T-297 在 MOD-24 图文评审页模板集成回环顺序审批面板与 4 位 PIN 解锁界面
- Status: Todo
- Covers: AC-083-2
- Design: MOD-24, IF-087, IF-068, ADR-050
- Scope: internal/preview/template.html, internal/preview/preview.js, internal/preview/server.go, internal/preview/server_test.go
- Depends: T-296

在 `internal/preview/template.html` 与 `internal/preview/preview.js` 增加回环审批面板与 4 位 PIN 解锁弹窗（样式 100% 引用 `design/tokens.json` 语义 token，保障 `harness check ui` 0 违规）：纯静态 `harness preview` 生成的 HTML 保持只读模式不渲染交互按钮；由 `ServeApproval` 提供的回环页读取 URL `location.hash` 中的 `#token=`，展示全局拓扑批次队列、当前批次差异与 8 位校验码，经 4 位 PIN 解锁后仅激活当前首位批次的「批准」与「跳过」操作并实时同步服务端状态与跳过标记；补充 server_test.go 断言回环页面 HTML 不含内存令牌与 PIN 明文且静态预览页无写操作控件。

### T-298 更新 MOD-13 产物阶段 skill 模板衔接全局预检与后台等待唤醒
- Status: Todo
- Covers: AC-083-3
- Design: MOD-13, IF-020, ADR-050
- Scope: internal/scaffold/templates/skills/**, internal/scaffold/skills_integration_test.go
- Depends: T-293

更新 `internal/scaffold/templates/skills/` 下的 `clarify`、`change`、`architect`、`plan` 四个产物阶段 skill 模板：在验证与交接步骤中引导代理先运行无参 `harness preflight` 确认全量 0 违规，提示人直接在终端执行无参 `harness approve`（自动打开本机回环评审页并用终端 4 位 PIN 按序确认），并引导代理在后台启动只读等待命令等待人工批完自动续跑（避免在未注册子命令前使用反引号引发 `doc.03`）；在 `internal/scaffold/skills_integration_test.go` 补充 `AC-083-3` 静态测试验证四份模板均包含全局预检与等待唤醒指引。

### T-299 接入 MOD-01 引导批准、preview TTY 默认打开、回环 PIN 会话、wait-approve 与完成钩子
- Status: Todo
- Covers: AC-082-1, AC-082-2, AC-082-3, AC-083-1, AC-083-2, AC-083-3
- Design: MOD-01, IF-068, IF-086, IF-087, IF-044, IF-061, FLOW-30, FLOW-31, ADR-050
- Scope: internal/cli/cli.go, internal/cli/preflight.go, internal/cli/preview.go, internal/cli/terminal.go, internal/cli/approve_guided.go
- Depends: T-292, T-295, T-297, T-298

在 `internal/cli/` 新增 approve_guided.go 并更新 cli.go、preflight.go、preview.go、terminal.go：（1）无参 `harness preflight [--by-unit] [--json]` 路由至 `app.PreflightAll`（无参搭配 `--cascade` 返回退出码 2），保留单目标与 `--cascade` 兼容；（2）`harness preview` 在交互终端且非 `CI=true` 环境下默认设置 `Open: true`，新增 `--no-open`（与 `--open` 互斥返回退出码 2）；（3）无参 `harness approve [--by-unit] [--no-view] [--dry-run] [--json]` 路由至引导批准流程（默认经 `IF-087 ServeApproval` 注入 `IF-086 GuidedSession` 适配器，传入 `--no-view` 或 `ErrOpenBrowser` 时自动回退终端 `IF-086 ApproveGuided` 并支持 `terminal.Choose` 的 `y`/`s`/`q`）；（4）任意批准会话写入锁文件后经 `IF-044 Append` 记录 `approve_complete` 事件，若剩余待批清零且配置了 `onApproveComplete` 则经 `IF-061 shell.Command` 以 30 秒超时与摘要 JSON 标准输入执行完成钩子（失败或超时仅打印告警并记事件日志，绝不回滚锁文件）；（5）注册子命令 wait-approve（`--timeout` 默认 `30m`、`--json`）至 `usage`、`commands` 与主分发。

### T-300 完成 Release 20 端到端验收测试、同步快照与技能并切换 Current-Release
- Status: Todo
- Covers: FR-082, FR-083
- Design: MOD-01, IF-085, IF-086, IF-087, FLOW-30, FLOW-31, ADR-050
- Scope: internal/cli/release20_integration_test.go
- Depends: T-299

新增 release20_integration_test.go 端到端集成测试完整覆盖 `FR-082` 与 `FR-083` 全部验收用例（全量拓扑分批、`--by-unit`、成环阻断、去假阳性全局预检、终端 `y`/`s`/`q` 与跳过级联传播、非交互与门禁拦截、`preview` TTY 默认打开与 `--no-open`/非 TTY 静默、回环 4 位 PIN 顺序确认/5 次错锁/漂移拒绝/空闲超时/浏览器回退、只读 wait-approve 唤醒与超时、`onApproveComplete` 成功与失败不回滚）；验证通过后刷新 `docs/architecture/interfaces.txt`、同步更新本仓库 `.agents/skills` 与 `.claude/skills`、将 `docs/PRD.md` 的 `Current-Release` 切换为 20 并跑通全量 `harness check`（含 `lint`、`unit`、`smoke`、`ui`）。
