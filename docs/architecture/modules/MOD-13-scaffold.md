# MOD-13 scaffold 详细设计

- Status: Approved

## 职责与边界

`MOD-13` 属于 `Tier 2 能力层`，负责项目初始化脚手架、内嵌产物与阶段 skill 模板、CI/git hook 生成以及 `cfg.02` 生成文件一致性比对。不负责解析命令行参数或编排交互确认（归 `MOD-01` / `MOD-02`）；不负责运行态门禁拦截与规则调度（归 `MOD-11` / `MOD-04`）；不直接修改或批准已锁定产物。

## 接口

### IF-020 Generate
- Module: MOD-13
- Covers: FR-001, FR-002, FR-013, FR-016, FR-043, FR-029, FR-044, FR-060, FR-061, FR-080, FR-100, FR-102, FR-105, FR-106, FR-112, FR-116, FR-118, FR-120

按 FLOW-49 对照生成的两种 CI、技能和语言文档。初始化单语言、产品及多语言项目分别验证。把命令、选项、先后关系、是否重跑与适用模式作为可单独检查的行为，不能用其他入口的正确描述抵消本处错误。

```go
// IF-020
type InitOptions struct {
	Languages, Agents []string
	CI, Binary        string
	Version           string // 当前 harness 版本（IF-037）
	CIVersion         string // --ci-version；为空时用 Version
	Mode              string // ""（标准代码模式）或 "product"（产品模式，AC-080-1）
}
type Result struct{ Written, Skipped []string }
// Generate 写入模板；已存在且内容不同的文件跳过并列入 Skipped（AC-001-2）。
// 各语言工具的配置文件（AC-014-6）只在缺失时写入，不属于生成文件。
// 每个启用的代理写入 hook 配置、skill 目录（同一目录只写一次）与 docs/agents/<代理>.md（AC-044-3、AC-044-4）。
// Mode == "product" 时仅写入带 "mode": "product" 的轻量 harness.json、clarify/change/ui 三个产品期 skill 与产品期 CI 模板；非法 Mode 返回参数错误且不写任何文件（AC-080-1）。
// CI 固定的版本不是发布版本号（IF-037 Release）且项目不是 harness 自身仓库时返回错误，不写任何文件（AC-051-2）。
func Generate(root string, opt InitOptions) (Result, error)
```

按 FLOW-44 生成平台工具准备、测试和传输步骤。初始化与 IF-091 升级共用相同的模式选择。项目指引应区分本地、单语言、多语言和产品模式，说明检查参数、传输目录和失败恢复。将生成内容与 IF-038 及 CLI 帮助配对测试，缺少汇总、误加 --lang 或顺序颠倒均须定位平台和步骤。生成前根据实际模板所需能力校验目标固定版本，校验失败不写文件。Rust 安装只在 CI 准备阶段按运行平台选择，禁止把 Linux 安装脚本拼入本地命令。

### IF-058 TokenSkeleton
- Module: MOD-13
- Covers: FR-015

```go
// IF-058
// TokenSkeleton 返回 harness init --ui 写入 design/tokens.json 的骨架：示例颜色、字号、间距、圆角、阴影
// 与一组正文对比度组合，骨架本身通过 harness check ui（AC-015-4）。
func TokenSkeleton() []byte
```

### IF-021 Expected
- Module: MOD-13
- Covers: FR-041, FR-044, FR-061, FR-120

```go
// IF-021
// Expected 返回"生成文件"的期望内容（hook 配置、git hook、CI 片段），供规则 cfg.02 比对。
// CI 片段按其中固定的版本生成期望内容（AC-051-3）。
// 已登记代理（IF-052）中 hook 配置存在的视为启用，比对其 hook 配置、skill 目录与代理说明；
// 一个都不存在时要求 claudecode 的 hook 配置（AC-044-3/B1）。
func Expected(s *workspace.Snapshot) (map[string][]byte, error)
```

### IF-091 PlanManaged
- Module: MOD-13
- Covers: FR-089, FR-090, FR-102, FR-105, FR-106, FR-112, FR-118

按 FLOW-49 向 IF-092 提供托管技能的目标和更新状态。docs/lang 下的项目语言文档不进入写入清单。按项目启用的语言、代理和模式对照当前模板，发现旧指引只提示差异与新版查阅位置。

基于内嵌模板、当前项目配置与现有升级清单（.harness/manifest.json），纯只读计算托管资产升级计划（CREATE / UPDATE / MERGE / SYNC / CONFLICT / PRUNE / ORPHAN）、冷启动推断上下文、代理 hook 键控合并（经 `IF-093`）、离线 Git 三方合并（经 `IF-007` 与 `IF-094`）、统一差异与下一版升级清单（ADR-054、ADR-055）。

```go
// IF-091
type ActionKind string // "create" / "update" / "merge" / "sync" / "conflict" / "prune" / "orphan"

type ManagedAction struct {
	Path          string      `json:"path"`
	Action        ActionKind  `json:"action"`
	BaseHash      string      `json:"baseHash,omitempty"`
	CurrentHash   string      `json:"currentHash,omitempty"`
	TargetHash    string      `json:"targetHash,omitempty"`
	Content       []byte      `json:"-"`
	Mode          fs.FileMode `json:"-"`
	Diff          string      `json:"diff,omitempty"`
	SidecarPath   string      `json:"sidecarPath,omitempty"`
	ConflictLines []string    `json:"conflictLines,omitempty"` // 三方合并存在行级重叠冲突时的行区段摘要（AC-090-2/E1）
	MergeSummary  string      `json:"mergeSummary,omitempty"`  // 三方合并或回退说明（AC-090-2）
	OwnedHooks    []string    `json:"ownedHooks,omitempty"`    // 代理 hook 配置文件合并后登记的 harness 拥有 hook 键（AC-090-1）
}

type PlanOptions struct {
	Binary           string // harness 命令名，空时默认 "harness"
	Version          string // 当前 harness 版本（IF-037）
	CIVersion        string // 可选覆盖 CI 固定版本
	HooksOnly        bool   // 仅规划带生成标记的 .git/hooks/{pre-commit,commit-msg}
	ForceManaged     bool   // 显式强制将冲突托管文件覆盖收敛为新版模板
	ConflictStrategy string // "" 或 "merge"（默认离线三方合并）或 "sidecar"（跳过三方合并直接回退旁路模式，AC-090-2）
}

type ManagedPlan struct {
	Bootstrap      bool            `json:"bootstrap"`
	FromVersion    string          `json:"fromVersion,omitempty"`
	ToVersion      string          `json:"toVersion"`
	Mode           string          `json:"mode,omitempty"`
	Agents         []string        `json:"agents"`
	CI             string          `json:"ci,omitempty"`
	Actions        []ManagedAction `json:"actions"`
	NextManifest   *lock.Manifest  `json:"-"`
}

// PlanManaged 严格只读规划 root 下的托管资产升级动作：
// 1) 读取现有 .harness/manifest.json；缺失时进入 Bootstrap 模式，从 harness.json、已有代理 hook 配置与 CI 文件自动推断上下文；
// 2) 仅纳入托管层文件（已启用代理的 hook 配置、该模式下全部 skill 含新版新增 skill、代理说明、CI 配置、带生成标记的 git hooks），
//    永不纳入 docs/PRD.md、docs/tasks.md、harness.json、语言配置文件与 design/tokens.json 等用户脚手架；
// 3) 对代理 hook 配置文件经 IF-093 执行键控 JSON 合并（保留用户顶层字段及其他工具 hook，清理清单登记的废弃 harness hook），
//    在 NextManifest 中记为 tier: "merged" 并更新 ownedHooks；若现有 JSON 非法则标为 conflict 并写出旁路参考文件；
// 4) 对常规托管文件经 IF-088 HashContent 对比 (base, disk, target) 分类动作并生成可读 unified diff；
//    双方修改（disk != base && target != base && disk != target）在未设 ForceManaged 且 ConflictStrategy != "sidecar" 时，
//    先经 IF-007 从本地 Git 对象库按 lastUpgradeCommit（必要时在 lastUpgradeCommit..HEAD 中按 baseHash 精确匹配）取回基线原文并调用 IF-094 Merge3：
//    无行级重叠冲突时标为 merge（若合并结果与磁盘一致则标为 sync）；存在行级冲突或浅克隆/无基线对象时安全回退 conflict + SidecarPath（<path>.harness-new）与 ConflictLines；
//    上游废弃（base 存在且 target 缺失）时未改动标为 prune，用户改过标为 orphan（保留不删）。
// 后置条件：不写入任何磁盘文件；相同仓库状态产生完全确定的计划排序与哈希（NFR-001）。
func PlanManaged(root string, opt PlanOptions) (*ManagedPlan, error)
```

初始化、IF-021 期望内容及升级计划复用同一离线能力判断。以目标版本核验新模板，不能因原项目固定旧版本而阻止升级到兼容目标。预演与实写返回同一诊断，不下载工具。

### IF-094 Merge3
- Module: MOD-13
- Covers: FR-090

纯 Go 离线逐行三方合并原语（ADR-055），供 `IF-091 PlanManaged` 对双方修改的托管文本文件执行无联网、无临时文件、零平台差异的三方合并，且绝不向用户原文件写入破坏性冲突标记。

```go
// IF-094
// MergeResult 描述离线逐行三方合并的结果（AC-090-2）。
type MergeResult struct {
	Content       []byte   // 无行级重叠冲突时的合并结果；存在冲突时为 nil
	Conflicted    bool     // 是否存在行级重叠冲突
	ConflictLines []string // 冲突行区段摘要（基于当前磁盘行号，如 "L1-L3"）
	Summary       string   // 人类可读合并摘要
}

// Merge3 对基线原文 base、当前磁盘版本 ours 与新版模板 theirs 执行逐行三方合并（AC-090-2）。
// 前置条件：输入为文本字节（自动兼容 CRLF/LF 换行归一化）。
// 后置条件：
// 1) 当 ours 与 theirs 仅改动不重叠行区段，或在同一区段作出完全一致的改动时，返回 Conflicted=false 与合并后字节；
// 2) 当 ours 与 theirs 对同一行区段或同一插入点作出不同改动时，返回 Conflicted=true、Content=nil 及非空 ConflictLines，
//    保证不产生破坏性 "<<<<<<<" 标记；相同输入确定性产出相同结果（NFR-001）。
func Merge3(base, ours, theirs []byte) MergeResult
```

调用下游接口：经 `IF-088`（`MOD-06`）读取现有升级清单并计算 LF 规范化 SHA-256 哈希，经 `IF-007`（`MOD-07`）离线从本地 Git 对象库取回历史基线原文，经 `IF-010`/`IF-052`（`MOD-09`）与 `IF-019`/`IF-093`（`MOD-12`）读取项目配置、执行代理 hook 键控合并与切片语义校验，经 `IF-037`（`MOD-18`）判定发布版本号。

## 规则

本模块注册规则 `cfg.02`：生成文件与 IF-021 的期望内容一致；本地 harness 是发布版且与 CI 固定版本不同时，报告两个版本并提示重新生成（AC-051-3）。

## 模板

`internal/scaffold/templates/`：

- `artifacts/`：PRD、架构总览、formats、ADR、tasks、debt、progress 骨架。
- `skills/<名称>/SKILL.md`：clarify（需求）、change（需求变更）、architect（设计）、plan（任务）、implement（实现）、test（测试）、review（评审，FR-029：新上下文、只读、问题清单只输出到对话；implement 在标为 Done 前建议运行）。每个 skill 的 frontmatter 声明结束前运行的 `harness check` 子命令；正文不再提阶段（FR-048）。
- `agents/<代理>/README.md`：该代理四个门禁事件的支持方式与需要人手动完成的设置，init 写到 `docs/agents/<代理>.md`（AC-044-2、ADR-027）。hook 配置由适配器的 HookConfig 生成。
- `ci/`：GitHub Actions、GitLab CI。用户项目下载固定版本的发布归档并用 checksums.txt 校验（AC-051-1，ADR-012），按 FLOW-44 完成 integration、lint、unit 和多语言汇总，再执行 smoke、全量及提交范围检查。产品模式省略测试和汇总（AC-014-7、AC-027-4）；harness 自身仓库仍从源码构建，构建前在 CI 工作区给当前提交打一个临时的发布版本 tag，不推送（AC-051-2）。
- `langs/<语言>/files/`：工具配置文件（如 `ruff.toml`、`.prettierrc`、`.clang-format`）。
- `githooks/`：commit-msg、pre-commit，只调用不带规则列表的子命令（AC-013-3）。Generate 写 git hook 时，已有文件第二行以 `# 由 harness init 生成` 开头而内容不同的视为旧版生成文件，直接替换并列入写入；没有该标记的跳过。

Release 6：ui skill 模板 `templates/skills/ui/SKILL.md` 随其他 skill 分发，frontmatter 声明 `check: harness check ui`（AC-015-4）；token 骨架模板为 `templates/ui/tokens.json`。

Release 8：

- 项目配置的 baseline 由 IF-060 DefaultBaseline(root) 给出（AC-060-2，ADR-032）。harness.json 已存在且内容不同时照旧跳过，已有的 baseline 不变。
- 项目配置 tools.<语言> 照旧写出 format、lint，不写 test、cwd、runner（取语言配置包默认值时不必出现在配置里）。
- CI 配置的测试步骤与任务划分从 IF-062 Config.Lang 取 test、cwd、runner：Generate 在项目已有 harness.json 时用其中的配置，否则用本次生成的配置；Expected 用快照的配置，两者生成的内容一致。
- 只有一种语言时用现有的单任务模板，测试步骤在 cwd 不是 "." 时加 `working-directory`（GitHub）或在命令前 `cd`（GitLab）。多种语言时用多任务模板（ADR-033）：GitHub Actions 每种语言一个任务（`defaults.run.shell: bash`，runs-on 为 runner，按 runner 的系统选择发布归档：ubuntu-* 为 linux_amd64 的 tar.gz，macos-* 为 darwin_arm64 的 tar.gz，windows-* 为 windows_amd64 的 zip），步骤为安装 harness、测试、`harness check lint --lang`、`harness check unit --lang`、上传 `.harness/reports/`（actions/upload-artifact，名称含语言）；汇总任务 needs 全部语言任务，下载报告后运行 smoke、check、commits。GitLab CI 每种语言一个任务，报告作为 artifacts，汇总任务用 needs 取得。

Release 15：

- 全部 8 个阶段 skill 模板（`clarify`、`change`、`architect`、`plan`、`implement`、`test`、`review`、`ui`）统一采用结果契约、前置检查、分步工作流、硬规则与自动验证交接结构，收口确定性 `harness` 命令为自动执行并守住人工批准红线；
- 四个产物阶段 skill（`clarify`、`change`、`architect`、`plan`）在人工批准交接前自动调用 `harness preview <目标> --open` 展示离线图文评审页（AC-070-5）；
- `ui` skill 强化为设计系统优先与本地可视化原型评审闭环（Primitive → Semantic 三层 Token、`$extensions.harness.dark` 双主题 WCAG 2.2 AA 对比度、完整交互态与数据反馈态矩阵及多端 Token 引用）；
- `clarify` skill 补充关键需求轻量场景脉络指引（不新增独立编号体系）；`architect` skill 显式区分 `C4-1`~`C4-4` 抽象视角与 `Tier 4`→`Tier 0` 内部架构分层可衡量准入标准，要求模块详细设计写清职责范围与非职责边界并为关键需求编写对应 `FLOW-n` 供评审页渲染垂直生命线时序图。

Release 17（FR-074、FR-075，ADR-046、ADR-047）：

- 四个产物阶段 skill 模板（`clarify`、`change`、`architect`、`plan`）在 `harness preview --open` 与交由人批准前增加“自动运行 `harness preflight` 确认 0 阻断并向用户展示 8 位批次校验码”指引（AC-074-4）；
- 五个流程 skill 模板（`implement`、`review`、`plan`、`architect`、`change`）增加“优先通过 `harness index` 与 `harness context` 按需提取最小依赖锥上下文”指引，替代全量通读长产物（AC-075-5）。

Release 18（FR-076、FR-077、FR-078，ADR-048）：

- 新增 `evolve` skill 模板（`templates/skills/evolve/SKILL.md`，frontmatter 声明 `check: harness check evo arch trace`）：规范五源只读诊断、`--xray` 行为接缝定位、证据→演进动作决策矩阵、冷模块与样本不足不动红线及 `harness preflight`/`harness preview --open` 审批交接（AC-076-2）；
- 新增 `init` skill 模板（`templates/skills/init/SKILL.md`，frontmatter 声明 `check: harness check cfg ci`）：引导语言清单探测、运行环境诊断、严守 `gate.protect` 禁止代理直写 `harness.json` 红线并衔接 `clarify`（AC-077-2）；
- 新增 `prune` skill 模板（`templates/skills/prune/SKILL.md`，frontmatter 声明 `check: harness check trace deps test`）：规范两阶段安全清理——先只读审计输出分级《清理候选清单》经人确认、严禁未经确认批量删代码，再核对 `CHG`/ADR 与保护 `EXT-n`/动态入口后按单任务小切片删除验证（AC-078-2）。

Release 19（FR-079、FR-080，ADR-049）：

- 支持产品模式初始化（`InitOptions.Mode == "product"`）：生成带 `"mode": "product"` 的轻量 `harness.json`（不要求声明 `languages`/`sourcePaths`/`start`/`smoke`），仅分发 `clarify`、`change`、`ui` 三个产品期 skill 与仅执行 `prd`/`term`/`ui`/`approve` 检查的产品期 CI 模板；`IF-021 Expected` 识别快照 `Config.Mode == "product"` 时对齐产品期 skill 与产品期 CI 期望内容（AC-080-1）。
- 新增四阶段老工程迁移 skill 模板（templates/skills/migrate/SKILL.md，frontmatter 声明 `name: migrate` 与 `check: harness check cfg arch`）：规范 Phase 0 只读存量盘点输出《纳管评估报告》 → Phase 1 人工抉择绞杀切片（Mode A）或全仓基线冻结（Mode B） → Phase 2 按改造域增量逆向编写 PRD 与架构并分阶段批准提交 → Phase 3 先补刻画测试、消解旧债后单向收缩基线，并明确禁止代理直接编辑 .harness/baseline.json 与 `harness.json` 的红线（AC-079-3）。

Release 23（FR-089，ADR-054）：

- `IF-020 Generate` 在初始化新项目完成后，同步收集本次生成的全部托管文件（skill、代理说明、CI 配置与代理 hook 配置），经 `IF-088` 计算 LF 规范化 SHA-256 哈希并确定性写出初始 .harness/manifest.json（常规既有 `harness.json` 跳过逻辑不变）。
- 规则 `cfg.02` 在检测到 CI 固定版本漂移或生成文件不一致时，将修复建议升级为引导运行 `harness upgrade --dry-run` 与 `harness upgrade` 平滑升级（替代手动删文件重跑 init，AC-089-4/N1）。

Release 24（FR-090，ADR-055）：

- `IF-020 Generate` 为代理 hook 配置文件在初始升级清单中登记 `tier: "merged"` 与对应 `ownedHooks` 列表。
- 规则 `cfg.02` 对已登记代理的 hook 配置文件（`.claude/settings.json`、.codex/hooks.json、`.agents/hooks.json`）升级为经 `IF-093 VerifyHookConfig` 执行切片语义校验：允许用户保留自定义顶层字段与额外 hook，但任一 harness 门禁 hook 缺失、命令或 matcher 被删改降级时立即拦截并精确报告对应事件；同时导出 `VerifyHookFile` 供 `MOD-02` `doctor` 复用（不增加 `MOD-02` 扇出）。

Release 26.5（FR-120，ADR-062）：

- 当 `harness.json` 中任一语言声明非空 `platformTests` 时，无论单语言或多语言项目，`IF-020 Generate`、`IF-021 Expected` 与 `IF-091 PlanManaged` 均采用分片多作业 CI 模板（GitHub Actions 与 GitLab CI）：为主语言生成标准语言作业（运行集成、lint、unit 并上传 `.harness/session/shards/harness-reports-<语言>/`），按平台字典序为每个平台补充命令生成独立平台补充作业（GitHub 映射 `windows` 为 `windows-latest`、`darwin` 为 `macos-latest`、`linux` 为 `ubuntu-latest`，仅运行 `harness check integration --lang <语言> --platform <平台>` 并上传 `.harness/session/shards/harness-reports-<语言>--<平台>/`，不重复运行 `lint` 与 `unit`），并将全部主语言作业与平台补充作业纳入汇总作业 `needs`。
- 仅在 `SelfHosted`（harness 自身仓库）的 GitHub Actions `windows` 平台补充作业中准备 WSL2（Ubuntu-24.04）并交叉编译安装 Linux `harness` 二进制，以在真实 Windows 与 WSL2 共享检出上运行 `AC-110-1/E1`，不向普通用户项目注入 WSL 步骤。
- 未配置 `platformTests` 的单语言与多语言项目保持既有 CI 模板字节完全不变。
