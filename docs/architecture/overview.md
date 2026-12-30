# 架构总览：harness

- Status: Approved
- Updated: 2026-12-26
- PRD: 1.0-rc3

本文件是概要设计：模块划分、依赖、扩展点。每个模块的接口签名和内部设计见 `docs/architecture/modules/`，跨模块调用流程见 `docs/architecture/flows.md`，产物格式见 `docs/architecture/formats.md`，架构决策见 `docs/adr/`。

## 1. 分层与依赖

为避免 C4 抽象视角与系统内部架构分层命名混淆，本文档与离线评审页统一区分两套维度：
- **C4 抽象视角（宏观→微观缩放维度）**：`C4-1` 系统上下文 → `C4-2` 容器与架构分层 → `C4-3` 模块聚焦与场景时序 → `C4-4` 接口契约。
- **内部架构分层（单向依赖维度）**：`Tier 4` 入口层 → `Tier 3` 编排层 → `Tier 2` 能力层 → `Tier 1` 加载层 → `Tier 0` 基础层。

- **C4-1 系统上下文**：开发者与 AI 编程代理（Claude Code、Codex、Antigravity）通过终端命令与 hook 协议调用 `harness` 单二进制；`harness` 读取本机 Git 仓库产物文档、源码、测试报告与锁文件，仅在 `harness audit deps` 时访问外部包仓库 HTTP 接口（Release 20 起人工交互终端执行无参 `harness approve` 时可临时监听本机 `127.0.0.1` 回环审批会话，零外发网络请求）。
- **C4-2 容器边界**：`harness` 为单一无状态 CLI 二进制进程（`ADR-001`），全部检查规则、模板、设计 token 与预览页面内嵌于二进制中；运行态状态仅落盘在仓库 `.harness/` 目录（快照、会话计数、测试报告与只读预览 HTML）及根目录 `harness.lock`。
- **测试与 CI 边界**（ADR-059）开发者与 GitHub Actions、GitLab CI 分别调用同一 CLI。每次调用只信任当前检出重新核对的证据。语言工具及其后代是独立进程，MOD-16 在交还输出路径前确认其退出。作业间仅通过分语言文件传输，无常驻协调服务。MOD-09 负责只读输入与路径判定，MOD-16 负责隔离、发布和还原，MOD-02 选择执行、汇总或验收，MOD-01 与 MOD-13 分别呈现命令帮助与生成指引。
- **共享检出与恢复边界**（ADR-060）同一工作区可以由不同主机、原生 Windows 与 WSL 访问。测试进程树属于启动它的执行环境，检出中的锁文件和活动记录可见不代表能够查询原进程树。FLOW-47 在工具执行与文件移动前统一验证脚本、输入与报告，FLOW-48 仅在原执行环境可核实或输出已隔离时交接。FLOW-49 对照旧项目与当前指引，FLOW-50 保留拒绝发生时的最小诊断。保持现有分层、依赖和离线存储边界。
- **跨版本证据隔离、全路径原子预检与底座精简边界**（ADR-061）受脚本选择、选项与重绑影响的证据统一隔离至 `scripts-v2`，输出预检覆盖强制覆盖重定向、缺失前缀折叠、跨语言大小写输入别名与新建未来输出冲突，`check collect` 对目标及祖先目录执行整组预检确保冲突零写入；拒绝诊断严守模块私有边界与目标隐私并对齐万级路径事件读写容量，6 个底座能力在不改变模块依赖图与公开接口契约的前提下按小切片精简（FLOW-47 至 FLOW-51）。
- **C4-2 / C4-3 架构分层与可衡量准入标准（`Tier 4` → `Tier 0`）**：

| 架构分层 | 英文定位 | 职责范围 | 可衡量准入标准（硬约束） |
|---|---|---|---|
| `Tier 4 入口层` | Entry / CLI | 命令行参数解析、文本/JSON 输出、退出码、事件日志记录与批准完成钩子执行 | `Fan-In = 0`（严禁被任何内部模块反向依赖）；禁止包含核心业务校验逻辑；唯一允许引入网络审计出口（`MOD-20`）与本机回环审批页（`MOD-24`） |
| `Tier 3 编排层` | Orchestration | 跨能力用例编排（check/trace/lock/approve/gate/init/toolrun）与交互终端判定 | 仅依赖 `Tier 2` / `Tier 1` / `Tier 0`，严禁依赖 `Tier 4`；负责用例编排而不重复实现底层规则算法 |
| `Tier 2 能力层` | Domain Capabilities | 独立可组合的领域能力（门禁、规则引擎、内置/自定义规则、批准链、脚手架、工具运行器、预览、审计等） | 仅依赖 `Tier 1` / `Tier 0` 或更稳定的同层深模块；严禁依赖 `Tier 3` / `Tier 4`；单向无环且扇出不超过 `maxFanOut`（11） |
| `Tier 1 加载层` | Workspace Snapshot | 一次性聚合读取项目配置、产物模型、锁文件、Git、测试报告与语言注册表形成只读快照 | 严格仅依赖 `Tier 0` 基础层，禁止依赖任何 `Tier 2` / `Tier 3` / `Tier 4` 模块 |
| `Tier 0 基础层` | Foundation / Leaf | 纯领域模型、文档解析、哈希、VCS、测试报告、语言包、版本、设计 token 模型与薄 OS 封装 | `Fan-Out = 0`（`Depends` 必须为空）、不稳定度 `I = 0.00`，零内部模块依赖 |

```
Tier 4 入口层   MOD-01 cli ──▶ app, adapter, version, metrics, audit, preview, shell
Tier 3 编排层   MOD-02 app
Tier 2 能力层   MOD-13 scaffold ──▶ adapter, lang, version, vcs, lock
                MOD-11 gate ──────▶ approval, engine, shell          MOD-12 adapter ──▶ gate ◀ EXT-02
                MOD-16 toolrun ───▶ testreport, lang, lock, vcs, shell
                MOD-19 metrics ───▶ engine, workspace, vcs, lang（事件日志、统计与演进耦合观测）
                MOD-20 audit                                    （包仓库的 HTTP 访问，唯一的网络出口）
                MOD-22 tokenfmt ──▶ design                      （token 输出格式）◀ EXT-05
                MOD-24 preview ───▶ approval, workspace, model, design, engine, custom, metrics（图文评审页与本机回环 PIN 审批会话）
                MOD-17 custom ────▶ engine, model, shell             （项目自定义规则）
                MOD-05 builtin ───▶ engine, approval, metrics + Tier 0 ◀ EXT-03
                MOD-04 engine
                MOD-15 approval ──▶ workspace, lock, model
Tier 1 加载层   MOD-09 workspace
Tier 0 基础层   MOD-03 model · MOD-06 lock · MOD-07 vcs · MOD-08 testreport · MOD-14 lang ◀ EXT-01 · MOD-18 version · MOD-21 design · MOD-23 shell
```

依赖规则（与第 2 节各模块的 Depends 字段一致，以 Depends 字段为准）：

- 叶子模块（model、lock、vcs、testreport、lang、version、design、shell）不依赖任何模块。
- workspace 只依赖叶子模块，负责一次性加载项目快照。
- engine 只依赖 workspace；approval 依赖 workspace 与叶子模块；metrics 依赖 engine、workspace 与叶子模块（vcs、lang）；builtin（内置规则）依赖 engine、approval、metrics 和叶子模块；custom 依赖 engine、workspace、model、shell；preview 依赖 approval、workspace、model、design、engine、custom 与 metrics。
- gate、scaffold、toolrun 依赖其下各层，不互相依赖。
- app 是唯一的编排层；cli 另直接依赖 metrics 与 preview：每次检查与门禁的结果由 cli 写入事件日志，`harness stats`（含 `--evolution`）由 cli 直接调用 metrics（ADR-024、ADR-045），预览页由 cli 直接调用 preview（ADR-042）。

### Release 26.1 的进程与数据边界

开发者在终端或回环页确认，代理只等待。一个工作区可同时运行多份 CLI。批准写入和命令快照登记共用工作区互斥，等待读者无恢复权限。测试执行使用独立的语言级互斥，外部测试进程与 CI 作业不持有批准写锁。

沿用现有依赖图。MOD-02 编排批准与快照，不向 MOD-11 引入锁文件格式。MOD-09 提供输入与报告事实，MOD-16 负责运行和发布，MOD-13 生成分片传输步骤，MOD-05 仅消费诊断。详见 ADR-058 及 FLOW-39 至 FLOW-44。

## 2. 模块

### MOD-01 cli
- Status: Active
- Paths: cmd/harness/**, internal/cli/**, go.mod, go.sum, .goreleaser.yaml, .github/workflows/release.yml
- Public: cmd/harness/main.go
- Depends: MOD-02, MOD-04, MOD-11, MOD-12, MOD-13, MOD-18, MOD-19, MOD-20, MOD-23, MOD-24
- Interfaces:
- Covers: FR-001, FR-007, FR-012, FR-037, FR-048, FR-049, NFR-002, FR-009, FR-023, FR-026, FR-028, FR-032, FR-015, FR-061, FR-068, FR-070, FR-071, FR-073, FR-074, FR-075, FR-076, FR-077, FR-078, FR-079, FR-080, FR-081, FR-082, FR-083, FR-089, FR-090, FR-091, FR-101, FR-106, FR-112, FR-113, FR-117, FR-118, FR-120
- Core: false
- Coverage: 60

命令行入口：参数解析、输出格式（文本 / `--json`）、退出码（0 通过 / 1 违规 / 2 内部错误）。同时拥有 Go 模块文件和发布配置（ADR-008）。Release 16 新增 `harness trace --quality` 与 `harness stats --evolution` 入口分派（ADR-043、ADR-045）；Release 17 新增 `harness preflight`、`harness approve --dry-run`、`harness archive`、`harness shard`、`harness index` 与 `harness context` 入口分派（ADR-046、ADR-047）；Release 18 扩展 `harness stats --evolution --xray` 并新增 doctor 与 prune 只读诊断入口分派（ADR-048）；Release 19 扩展 `harness init --mode` 并新增迁移基线、规格包与契约导出同步及跨仓工作区命令分派（ADR-049）；Release 20 新增无参引导批准与全局预检分派、`preview` TTY 默认打开（含 `--no-open`）、本机回环 PIN 审批页编排、只读等待唤醒命令 harness wait-approve 及批准完成事件/可选 `onApproveComplete` 钩子执行（ADR-050）；Release 23 新增 `harness upgrade`（含 `--dry-run`/`--diff`/`--json`/`--force-managed`/`--allow-dirty`/`--hooks-only`/`--rollback`/`--ci-version`）项目平滑升级入口分派（ADR-054）；Release 24 扩展 `harness upgrade` 支持 `--conflict=<merge|sidecar>` 策略与离线三方合并摘要/冲突行输出（ADR-055）；Release 25 扩展 `harness upgrade --commit` 生成规范独立升级提交并输出提交哈希（ADR-056）。

### MOD-02 app
- Status: Active
- Paths: internal/app/**
- Public: internal/app/app.go
- Depends: MOD-04, MOD-05, MOD-06, MOD-09, MOD-11, MOD-13, MOD-15, MOD-16, MOD-17, MOD-21, MOD-22
- Interfaces: IF-022, IF-023, IF-024, IF-025, IF-026, IF-038, IF-039, IF-042, IF-049, IF-057, IF-069, IF-073, IF-075, IF-076, IF-077, IF-079, IF-082, IF-083, IF-084, IF-086, IF-092
- Covers: FR-001, FR-004, FR-007, FR-012, FR-014, FR-017, FR-021, FR-037, FR-047, FR-018, FR-046, FR-027, FR-056, FR-009, FR-023, FR-026, FR-027, FR-015, FR-061, FR-068, FR-069, FR-071, FR-072, FR-074, FR-075, FR-077, FR-079, FR-080, FR-081, FR-082, FR-083, FR-089, FR-090, FR-091, FR-098, FR-099, FR-101, FR-103, FR-104, FR-105, FR-106, FR-107, FR-108, FR-109, FR-110, FR-111, FR-112, FR-113, FR-114, FR-115, FR-116, FR-117, FR-118, FR-120
- Core: true
- Coverage: 80

用例编排：check（含产品模式规则过滤与违规基线/变更行判定）、trace（含质量场景树 IF-069）、lock、approve、preflight（IF-073）、引导批准与全局试算预检及只读等待唤醒（IF-086，ADR-050）、archive（IF-075）、shard（IF-076）、index/context（IF-077）、doctor 环境诊断（IF-079，ADR-048，Release 24 复用 MOD-13 代理 hook 切片语义校验，ADR-055；Release 25 新增本机版本高于项目版本时的非侵入式温和升级提示，ADR-056）、存量扫描与违规基线冻结收缩（IF-082）、产品规格包导出与下游同步（IF-083）、多仓契约导出锁定与工作区联邦审计（IF-084，ADR-049）、项目平滑升级与事务备份回滚编排（IF-092，ADR-054、ADR-055；Release 25 扩展 `--commit` 规范独立升级提交并内置历史版本升级回归夹具集，ADR-056）、门禁、init、外部工具报告（lint、unit、smoke）、接口与领域事件契约快照。交互式终端判定在此层。代理协议转换在 cli 调用 adapter 完成，app 只接收门禁请求（ADR-046、ADR-047）。

### MOD-03 model
- Status: Active
- Paths: internal/model/**
- Public: internal/model/model.go
- Depends:
- Interfaces: IF-001, IF-002, IF-050
- Covers: FR-003, FR-006, FR-010, FR-011, FR-019, FR-031, FR-033, FR-026, FR-046, FR-072, FR-119
- Core: true
- Coverage: 90

Markdown 字段格式的通用解析器，以及 PRD、架构（含领域事件 EVT）、ADR、任务、技术债、进度的统一实体模型。

### MOD-04 engine
- Status: Active
- Paths: internal/rules/engine/**
- Public: internal/rules/engine/engine.go
- Depends: MOD-09
- Exempt-Stability: MOD-09 (ADR-022)
- Interfaces: IF-011, IF-012, IF-013
- Covers: FR-028, FR-030, FR-046, FR-113
- Core: true
- Coverage: 90

规则引擎：规则接口、注册表、按选择器运行、违规结构、样本自检。

### MOD-05 builtin
- Status: Active
- Paths: internal/rules/builtin/**
- Public: internal/rules/builtin/registry.go
- Depends: MOD-03, MOD-04, MOD-06, MOD-07, MOD-08, MOD-09, MOD-14, MOD-15, MOD-19, MOD-21, MOD-22
- Interfaces: IF-014
- Covers: FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-010, FR-011, FR-013, FR-014, FR-019, FR-020, FR-021, FR-024, FR-030, FR-031, FR-033, FR-034, FR-035, FR-037, FR-039, FR-040, FR-041, FR-042, FR-043, FR-047, FR-050, FR-027, FR-008, FR-009, FR-022, FR-036, FR-026, FR-027, FR-028, FR-015, FR-060, FR-061, FR-062, FR-063, FR-067, FR-068, FR-069, FR-071, FR-072, FR-073, FR-075, FR-079, FR-081, FR-091, FR-096, FR-097, FR-100, FR-113, FR-117
- Core: true
- Coverage: 90

全部内置规则，每条规则一个文件，样本在 `testdata/<规则编号>/`。Release 16 新增质量场景与适应度函数规则（prd.13、qual.01、qual.02）、领域事件与异步流规则（evt.01 ~ evt.05）及演进耦合与模块热点告警规则（evo.01、evo.02，通过 MOD-19 复用演进观测，ADR-043、ADR-044、ADR-045）；Release 17 扩展任务编号唯一性校验以禁止复用已归档 `T-n`（ADR-047）；Release 19 新增违规基线单向棘轮规则（base.01）与离线跨仓契约引用校验规则（ctr.01，ADR-049）；Release 25 扩展 `commit.01` 识别严格限定于升级托管/状态文件的独立 `Upgrade:` 尾注，并将 .harness/manifest.json 与 `.harness/.gitignore` 纳入生成文件豁免列表（ADR-056）。

### MOD-06 lock
- Status: Active
- Paths: internal/lock/**
- Public: internal/lock/lock.go
- Depends:
- Interfaces: IF-005, IF-006, IF-074, IF-081, IF-088, IF-098, IF-099
- Covers: FR-004, FR-037, FR-041, FR-047, FR-048, FR-026, FR-075, FR-079, FR-080, FR-081, FR-089, FR-090, FR-094, FR-098, FR-101, FR-119
- Core: true
- Coverage: 90

内容规范化与哈希、`harness.lock`（兼容 v1/v2/v3，含可选 `contracts` 上游契约快照与单位批准 `source` 出处）读写、批准记录、按需加载的 gzip 压缩正文快照 `.harness/approved-texts.json.gz`（IF-074，ADR-047）、受保护违规基线读写与白名单指纹计算（IF-081，ADR-049），以及受保护项目升级清单 .harness/manifest.json 读写、LF 规范化文件内容哈希与可选 `ownedHooks` 记录（IF-088，ADR-054、ADR-055）。

### MOD-07 vcs
- Status: Active
- Paths: internal/vcs/**
- Public: internal/vcs/vcs.go
- Depends:
- Interfaces: IF-007, IF-060, IF-070
- Covers: FR-010, FR-013, FR-034, FR-022, FR-023, FR-060, FR-073, FR-090, FR-096, FR-119
- Core: false
- Coverage: 75

git 访问：提交范围、提交改动、指定版本的文件内容，以及滑动窗口内提交历史批量读取（IF-070，ADR-045）。通过调用 `git` 命令实现。

### MOD-08 testreport
- Status: Active
- Paths: internal/testreport/**
- Public: internal/testreport/testreport.go
- Depends:
- Interfaces: IF-008, IF-033
- Covers: FR-014, FR-020, FR-021, FR-039, FR-023, FR-027, FR-061, FR-100
- Core: false
- Coverage: 85

解析 JUnit XML 与 `go test -json`，输出统一的测试结果。

### MOD-09 workspace
- Status: Active
- Paths: internal/workspace/**
- Public: internal/workspace/workspace.go
- Depends: MOD-03, MOD-06, MOD-07, MOD-08, MOD-14, MOD-18
- Interfaces: IF-009, IF-010, IF-052, IF-062, IF-063, IF-067, IF-090, IF-096
- Covers: FR-003, FR-014, FR-030, FR-041, FR-027, FR-026, FR-027, FR-044, FR-061, FR-068, FR-069, FR-071, FR-072, FR-073, FR-075, FR-079, FR-080, FR-081, FR-083, FR-089, FR-091, FR-093, FR-096, FR-097, FR-100, FR-101, FR-102, FR-103, FR-105, FR-107, FR-108, FR-109, FR-111, FR-114, FR-115, FR-120
- Core: false
- Coverage: 80

加载项目快照：配置（`harness.json`，含 quality、evolution、可选 mode、upstreamContracts 与 onApproveComplete 配置段）、产物模型（含可选领域事件文档）、锁文件（热路径不解压正文快照）、可选违规基线（.harness/baseline.json）、可选项目升级清单（.harness/manifest.json）与二进制版本兼容守卫及温和升级提示（IF-090，ADR-054、ADR-056）、归档任务编号索引（`docs/tasks/archive/release-*.md`，ADR-047）、事件与接口快照、git 仓库（含相对 HEAD 变更行号集合与 HEAD 哈希辅助，ADR-049）、测试报告、语言注册表，以及质量场景与隐式适应度绑定纯解析。代理文件登记表（IF-052）记录各代理的 hook 配置与 skill 目录，供门禁、规则与 init 取路径（ADR-027）。

### MOD-10 phase
- Status: Removed
- Paths: internal/phase/**
- Public: internal/phase/phase.go
- Depends: MOD-04, MOD-09
- Interfaces: IF-015, IF-016
- Covers: FR-038, FR-045
- Core: true
- Coverage: 85

阶段定义、当前阶段与推进。Release 2 取消阶段（FR-048），本模块与其代码目录一并删除。

### MOD-11 gate
- Status: Active
- Paths: internal/gate/**
- Public: internal/gate/gate.go
- Depends: MOD-03, MOD-04, MOD-09, MOD-15, MOD-23
- Interfaces: IF-017, IF-018, IF-059
- Covers: FR-012, FR-024, FR-025, FR-037, FR-047, FR-048, FR-056, FR-057, FR-044, FR-061, FR-067, FR-068, FR-069, FR-074, FR-075, FR-079, FR-082, FR-083, FR-089, FR-091, FR-098, FR-099, FR-113, FR-117, FR-118
- Core: true
- Coverage: 90

与代理无关的门禁判定：读写、命令（拦截不带 `--dry-run` 的 `harness approve` 含无参引导模式、基线冻结命令与不带 `--dry-run` 的 `harness upgrade` 命令，放行 `harness preflight`、只读 `harness wait-approve` 与只读 `harness upgrade --dry-run`，ADR-046、ADR-049、ADR-050、ADR-054）、受保护文件（含 `.harness/approved-texts.json.gz`、.harness/baseline.json 与 .harness/manifest.json，ADR-047、ADR-049、ADR-054）、旧二进制版本漂移 Fail-Closed 拦截与新二进制 `SessionStart` 单行温和升级提示（经 IF-090，ADR-056）、会话开始、写后检查、结束检查；Bash 命令解析；写前快照与写后回滚。

### MOD-12 adapter
- Status: Active
- Paths: internal/adapter/**
- Public: internal/adapter/adapter.go
- Depends: MOD-09, MOD-11
- Exempt-Stability: MOD-11 (ADR-022)
- Interfaces: IF-019, IF-093
- Covers: FR-012, FR-058, FR-044, FR-066, FR-090, FR-099
- Core: false
- Coverage: 85

代理适配器注册表；把各代理的 hook 输入输出转换为门禁请求和判定。Release 1 只有 `claudecode`；Release 5 以 `codex` 作为 EXT-02 的一次扩展（ADR-027）；不支持 Cursor（ADR-028）；Release 11 经 EXT-02 新增 Antigravity（`agy`）适配器（ADR-038）；Release 24 新增统一键控 JSON 共建合并与切片语义校验接口 `IF-093 HookMerger`，由 `claudecode`、`codex`、`agy` 统一实现，升级时仅增删改 harness 拥有的 hook 条目并保留用户自定义顶层字段与其他工具 hook（ADR-055）。

### MOD-13 scaffold
- Status: Active
- Paths: internal/scaffold/**
- Public: internal/scaffold/scaffold.go
- Depends: MOD-04, MOD-06, MOD-07, MOD-09, MOD-12, MOD-14, MOD-18
- Interfaces: IF-020, IF-021, IF-058, IF-091, IF-094
- Covers: FR-001, FR-002, FR-013, FR-016, FR-041, FR-043, FR-048, FR-051, FR-027, FR-029, FR-044, FR-015, FR-060, FR-061, FR-070, FR-074, FR-075, FR-076, FR-077, FR-078, FR-079, FR-080, FR-082, FR-083, FR-089, FR-090, FR-100, FR-102, FR-105, FR-106, FR-112, FR-116, FR-118, FR-120
- Core: false
- Coverage: 80

`go:embed` 模板（产物骨架、skill、rule、CI、git hook、代理说明）；生成与"期望内容"计算（供生成文件一致性检查）及托管资产四态升级计划规划（IF-091，ADR-054）。skill 写入每个启用代理的 skill 目录；评审 skill 随其他 skill 分发（FR-029）；Release 17 更新产物与实现阶段 skill 模板衔接 `harness preflight`、`harness index` 与 `harness context` 子命令（ADR-046、ADR-047）；Release 18 新增 `evolve`、`init`、`prune` 三个全生命周期 skill 模板（ADR-048）；Release 19 支持 `--mode product` 产品模式初始化（仅分发 `clarify`/`change`/`ui` 与产品期 CI 模板）并新增四阶段 `migrate` 老工程迁移 skill 模板（ADR-049）；Release 20 更新 `clarify`、`change`、`architect`、`plan` 四个产物阶段 skill 模板衔接无参全局预检与后台只读 harness wait-approve 自动续跑（ADR-050）；Release 23 在 `init` 同步写出初始升级清单、新增只读四态托管资产规划接口（IF-091）并将 `cfg.02` 漂移修复建议升级为引导 `harness upgrade`（ADR-054）；Release 24 接入 `IF-093 HookMerger` 实现代理 hook 配置文件键控合并与 `cfg.02` 切片语义校验，并新增纯 Go 离线逐行三方合并接口 `IF-094 Merge3` 结合本地 Git 历史基线自动消解非重叠托管文件冲突（ADR-055）；Release 26.5 在配置 `platformTests` 时生成跨操作系统分片与汇总 CI 矩阵（ADR-062）。

### MOD-14 lang
- Status: Active
- Paths: internal/lang/**
- Public: internal/lang/lang.go
- Depends:
- Interfaces: IF-003, IF-004, IF-034, IF-035, IF-040, IF-041, IF-046, IF-064, IF-065, IF-066
- Covers: FR-014, FR-020, FR-021, FR-031, FR-050, FR-008, FR-009, FR-018, FR-022, FR-023, NFR-006, FR-026, FR-059, FR-061, FR-062, FR-063, FR-068, FR-069, FR-072, FR-084, FR-085, FR-086, FR-087, FR-088, FR-100
- Core: false
- Coverage: 85

语言注册表：文件扩展名、注释提取、测试分类（单元 / 集成）、语言配置包（格式化与静态检查命令）；8 种编程语言的源码分析（import、接口与领域事件锚点及签名提取、覆盖率与测试检查，ADR-044）；Release 21 补齐 Rust（含内联 `#[cfg(test)]` 块）与 Swift 测试有效性检查器（IF-041）以及 TypeScript/JavaScript 单元测试覆盖率采集器（IF-040，ADR-051）；Release 22 补齐 C# 测试有效性检查器（IF-041）、Python/Java/C++ 单元测试覆盖率采集器（IF-040）与 TypeScript 的 Bun、`node --test` 运行器支持，实现全 8 门编程语言工具链能力 100% 齐平（ADR-052）。

### MOD-15 approval
- Status: Active
- Paths: internal/approval/**
- Public: internal/approval/approval.go
- Depends: MOD-03, MOD-06, MOD-09
- Interfaces: IF-027, IF-028, IF-029, IF-072, IF-085, IF-095
- Covers: FR-047, FR-048, FR-068, FR-072, FR-074, FR-075, FR-082, FR-092, FR-096, FR-101
- Core: true
- Coverage: 85

批准单位、内容哈希、批准链与批准状态、批准记录、8 位批次校验码（IF-072，ADR-046）、全量拓扑引导批准队列规划与成环检测（IF-085，ADR-050）、锁文件 v3 正文快照按需回填（ADR-047）与 Release 1 锁文件迁移（ADR-009）。Release 16 将领域事件（EVT-n）及其文档正文纳入设计层批准单位（ADR-044）。

### MOD-16 toolrun
- Status: Active
- Paths: internal/toolrun/**
- Public: internal/toolrun/toolrun.go
- Depends: MOD-08, MOD-09, MOD-14, MOD-07, MOD-06, MOD-23
- Interfaces: IF-030, IF-031, IF-032, IF-043, IF-047, IF-048, IF-097
- Covers: FR-014, FR-021, FR-027, FR-023, FR-026, FR-027, FR-059, FR-061, FR-063, FR-069, FR-093, FR-097, FR-098, FR-100, FR-102, FR-103, FR-104, FR-105, FR-106, FR-107, FR-108, FR-109, FR-110, FR-111, FR-114, FR-115, FR-116, FR-120
- Core: false
- Coverage: 75

运行外部工具（格式化与静态检查、按接口的单元测试与覆盖率、冒烟测试、变异测试、性能测量）并写报告，审计依赖白名单并写入锁文件；全量检查只读报告与锁文件（ADR-011、ADR-025、ADR-026）。

### MOD-17 custom
- Status: Active
- Paths: internal/rules/custom/**
- Public: internal/rules/custom/custom.go
- Depends: MOD-04, MOD-09, MOD-03, MOD-23
- Interfaces: IF-036
- Covers: FR-046, FR-046, FR-061, FR-119
- Core: false
- Coverage: 85

项目自定义规则：按 `harness.json` 的 rules 构造声明式规则与外部命令规则，校验编号、样本与批准前检查登记（ADR-010、ADR-023）。

### MOD-18 version
- Status: Active
- Paths: internal/version/**
- Public: internal/version/version.go
- Depends:
- Interfaces: IF-037, IF-089
- Covers: FR-049, FR-051, FR-089, FR-119
- Core: false
- Coverage: 80

当前二进制的版本、发布版本判定与语义化版本比较（IF-089，ADR-054）。

### MOD-19 metrics
- Status: Active
- Paths: internal/metrics/**
- Public: internal/metrics/metrics.go
- Depends: MOD-04, MOD-07, MOD-09, MOD-14
- Interfaces: IF-044, IF-045, IF-071, IF-078, IF-080
- Covers: FR-028, FR-032, FR-073, FR-076, FR-078, FR-083, FR-113, FR-117
- Core: false
- Coverage: 75

事件日志 `.harness/events.jsonl` 的追加与读取；规则统计、模块健康报告；基于 Git 滑动窗口与任务历史的模块演进事实、按规则拆解拦截分布与变更共现观测（IF-071）、单模块文件级共现剖析（IF-078），以及 7 类需求/架构驱动的无用代码候选只读审计（IF-080，只列事实不打分、零外部依赖，ADR-024、ADR-045、ADR-048）。

### MOD-20 audit
- Status: Active
- Paths: internal/audit/**
- Public: internal/audit/audit.go
- Depends:
- Interfaces: IF-051
- Covers: FR-026, FR-119
- Core: false
- Coverage: 75

以 HTTP GET 实现 IF-046 的 Fetch，是唯一引入网络包的模块，只由 cli 导入（ADR-025、NFR-001）。

### MOD-21 design
- Status: Active
- Paths: internal/design/**
- Public: internal/design/design.go
- Depends:
- Interfaces: IF-053, IF-054, IF-055
- Covers: FR-015, FR-119
- Core: true
- Coverage: 85

设计 token 文件（W3C DTCG）的解析与别名解析、对比度组合的 WCAG 2.2 对比度、样式文件与界面代码文件的规范外样式扫描（ADR-029）。只处理传入的字节，不读文件系统。

### MOD-22 tokenfmt
- Status: Active
- Paths: internal/tokenfmt/**
- Public: internal/tokenfmt/tokenfmt.go
- Depends: MOD-21
- Interfaces: IF-056
- Covers: FR-015, NFR-010, FR-119
- Core: false
- Coverage: 80

token 输出格式：每种格式一个子包（css、tailwind），在 registry.go 登记（EXT-05，ADR-029）。

### MOD-23 shell
- Status: Active
- Paths: internal/shell/**
- Public: internal/shell/shell.go
- Depends:
- Interfaces: IF-061
- Covers: FR-061, FR-083, FR-119
- Core: false
- Coverage: 80

在指定目录以平台对应的 shell 运行项目配置中的命令：Windows 上 PATH 中有 sh 时用它，否则用 cmd /C（ADR-033）。

### MOD-24 preview
- Status: Active
- Paths: internal/preview/**, design/**
- Public: internal/preview/preview.go
- Depends: MOD-03, MOD-04, MOD-09, MOD-15, MOD-17, MOD-19, MOD-21
- Interfaces: IF-068, IF-087
- Covers: FR-070, FR-071, FR-072, FR-073, FR-074, FR-083
- Core: false
- Coverage: 80

离线单文件 HTML 图文评审页生成器、本机回环 PIN 审批会话服务（IF-087，仅监听 `127.0.0.1`、零外发网络请求、经依赖倒置回调交由编排层落盘，ADR-050）及其 C4 官方风格设计 token（`design/tokens.json` 与内嵌主题产物）：基于工作区快照、批准差异、8 位批次校验码（IF-072，ADR-046）、追溯关系、适应度函数状态、领域事件通道、演进耦合事实与设计 token，采用自绘交互式 SVG 渲染架构视图（C4 分层、模块依赖拓扑与演进热力/隐性变更共现叠加层、领域事件通道叠加层、接口签名、含异步虚线箭头的调用流程时序、扩展点、ADR）、质量场景树视图、任务 DAG、需求变更影响面与 UI Token 预览，并负责按平台尝试调用系统默认浏览器打开（ADR-042、ADR-043、ADR-044、ADR-045、ADR-046、ADR-050）。

## 3. 扩展点

### EXT-01 新增编程语言
- Status: Active
- Interface: IF-003
- Paths: internal/lang/<语言>/**, internal/lang/registry.go, internal/scaffold/templates/langs/<语言>/**
- Closed: MOD-03, MOD-05, MOD-11
- Relates: NFR-006

### EXT-02 新增编程代理
- Status: Active
- Interface: IF-019
- Paths: internal/adapter/<代理>/**, internal/scaffold/templates/agents/<代理>/**, internal/adapter/registry.go
- Closed: MOD-11
- Relates: NFR-007

### EXT-03 新增内置规则
- Status: Active
- Interface: IF-011
- Paths: internal/rules/builtin/<规则文件>.go, internal/rules/builtin/testdata/<规则编号>/**, internal/rules/builtin/registry.go
- Closed: MOD-03, MOD-04, MOD-11
- Relates: NFR-009

### EXT-04 新增内置阶段
- Status: Removed
- Interface: IF-015
- Paths: internal/phase/builtin/<阶段>.json, internal/phase/builtin/order.json, internal/scaffold/templates/skills/<阶段>/**
- Closed: MOD-03, MOD-04, MOD-11
- Relates: NFR-008

Release 2 随阶段一起删除（FR-048）。

### EXT-05 新增 token 输出格式
- Status: Active
- Interface: IF-056
- Paths: internal/tokenfmt/<格式>/**, internal/tokenfmt/registry.go
- Closed: MOD-05, MOD-21
- Relates: NFR-010

项目级扩展（不重新编译）：自定义规则写在 `harness.json` 的 `rules`，由 MOD-17 构造为 IF-011 规则（FR-046、FR-046，ADR-010、ADR-023），含声明式规则与外部命令规则，可登记为某类批准单位的批准前检查。Release 1 的项目阶段配置已删除。
