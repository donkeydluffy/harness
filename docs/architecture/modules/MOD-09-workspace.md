# MOD-09 workspace 详细设计

- Status: Approved

## 职责

一次性加载规则和门禁需要的全部输入，形成只读快照。测试执行归 MOD-16，批准写入归 MOD-06。规则只读快照，不自行读文件，便于样本测试和性能控制。

## 接口

### IF-009 Load
- Module: MOD-09
- Covers: FR-003, FR-041, FR-061, FR-096, FR-101

```go
// IF-009
type Snapshot struct {
	Root    string
	Config  *Config
	Project *model.Project
	Lock    *lock.Lock
	Repo    vcs.Repo          // 非 git 仓库时为 nil
	Tests   []testreport.TestCase
	Sources []SourceFile      // 按 sourcePaths 收集，惰性读取内容
	Lint    *testreport.LintReport // WithTests 时读取，不存在为 nil
	Unit    *testreport.UnitReport
	LangLint map[string]*testreport.LintReport // 语言 -> lint-<语言>.json（AC-061-3），WithTests 时读取
	LangUnit map[string]*testreport.UnitReport // 语言 -> unit-<语言>.json
	Perf    *testreport.PerfReport
	Commands []string         // cli 的子命令名，由 app 从 CheckOptions 填入
	Diags   []model.Diagnostic
}
type LoadOptions struct{ WithTests, WithSources bool; CommitRange, Message string } // Message：即将形成的提交的信息，检查暂存区时使用

// SourceHash 返回 sourcePaths 内全部源文件（按路径排序的路径与内容）的哈希，报告据此判断是否过期。
func (s *Snapshot) SourceHash() string
// LangSourceHash 只对语言 name 的源文件计算哈希，分语言报告据此判断是否过期（AC-061-3）。
func (s *Snapshot) LangSourceHash(name string) string

func Load(root string, opt LoadOptions) (*Snapshot, error)
// 批准（FR-037）：可批准的产物、批准覆盖的文档、批准哈希（不含文件头 Status 行）。
func Approvable(rel string) bool
func (s *Snapshot) ApprovalDocs(rel string) []*model.Doc
func (s *Snapshot) ApprovalHash(rel string) string
```

IF-007 的仓库探测和版本读取错误须传至需要完成证据的入口，摘要不发布受影响的 ready。批准读取使用 IF-099，轻量路径不读正文。差异展示需要正文时以整份视图替换旧快照中的锁并重算队列。事务内加载使用回调提供的当前锁，禁止再次获取文件锁。

### IF-052 AgentFiles
- Module: MOD-09
- Covers: FR-044

```go
// IF-052
// AgentFiles 是一种编程代理写入项目的文件：hook 配置与 skill 目录（ADR-027）。
type AgentFiles struct {
	Name       string // 适配器名称，如 claudecode
	HookConfig string // hook 配置文件的仓库相对路径，如 .codex/hooks.json
	SkillDir   string // skill 目录的仓库相对路径，如 .agents/skills；多个代理可共用
}
// RegisterAgent 登记代理文件；名称重复时 panic。适配器注册时调用（IF-019）。
func RegisterAgent(a AgentFiles)
// Agents 返回已登记的代理文件，按名称排序。门禁的保护文件、生成文件豁免、受检 Markdown、init 与 cfg.02 从这里取路径。
func Agents() []AgentFiles
```

### IF-010 Config
- Module: MOD-09
- Covers: FR-014, FR-041, FR-027, FR-026, FR-060, FR-061, FR-071, FR-073, FR-080, FR-081, FR-083, FR-097

```go
// IF-010
type Config struct { /* 字段见 formats.md 第 6 节；Release 2 新增 tools、start，删除 phases；Release 4 新增 licenses、cooldownDays；Release 8 tools.<语言> 新增 test、cwd、runner；Release 10 新增 uiFormats；Release 16 新增 quality 与 evolution 配置段；Release 19 新增 mode（"" 或 "product"）与 upstreamContracts；Release 20 新增可选 onApproveComplete 命令钩子 */ }
func LoadConfig(path string) (*Config, error) // 缺省字段填默认值
```

按 formats.md 第 6 节读取 integrationInputs，拒绝未知语言、越界或与报告输出重合的输入。额外输入不能缩减默认集合。

### IF-062 LangSetting
- Module: MOD-09
- Covers: FR-061

```go
// IF-062
// LangSetting 是一种语言合并后的设置（AC-061-1，ADR-033）。
type LangSetting struct {
	Format, Lint, Test, Mutation string // 命令
	Cwd    string // 相对项目根的工作目录，缺省为 "."
	Runner string // CI 运行该语言任务的机器，缺省为语言配置包的 Runner，再缺省为 ubuntu-latest
}
// Lang 返回语言 name 的设置：项目配置 tools.<name> 中非空的字段优先，其余取语言配置包（IF-034）的默认值。
// 不校验 Cwd，由规则 cfg.03 报告不存在或越出项目根的目录。
func (c *Config) Lang(name string) LangSetting
```

### IF-063 ReportView
- Module: MOD-09
- Covers: FR-061, FR-014, FR-021

```go
// IF-063
// ReportGap 是一种语言没有可用报告：Kind 为 lint 或 unit，Stale 为 true 表示有报告但已过期。
type ReportGap struct {
	Kind, Lang string
	Stale      bool
}
// LintView、UnitView 对每种声明了、有语言配置包且有源文件的语言选一份未过期的报告：全量报告（源码哈希等于 SourceHash）优先，
// 其次该语言的报告（源码哈希等于 LangSourceHash）；把选中的报告合并（IF-033 的 MergeLint、MergeUnit）后返回，
// 选不到的语言列入 gaps（AC-061-3）。没有需要报告的语言时返回 nil 与空的 gaps。
func (s *Snapshot) LintView() (*testreport.LintReport, []ReportGap)
func (s *Snapshot) UnitView() (*testreport.UnitReport, []ReportGap)
```

### IF-067 Ignore
- Module: MOD-09
- Covers: FR-069

```go
// IF-067
// IgnoreMatcher 统一封装仓库 .gitignore（含嵌套 .gitignore 与 .git/info/exclude）、
// 语言配置包声明的构建/依赖缓存目录（IF-065）与工具元数据目录（.git、.harness）的忽略判定（ADR-041）。
type IgnoreMatcher struct { /* 内部保存解析后的忽略规则集与目录集合 */ }
func LoadIgnore(root string) *IgnoreMatcher
func (m *IgnoreMatcher) Ignored(rel string, isDir bool) bool
```

`Snapshot` 增加 `Ignore *IgnoreMatcher` 字段，供 `workspace` 源码收集、`gate.write` 与命令前后快照、`ui.03` 与 `pkg.01` 统一复用，消除分散在各处的硬编码目录表。

### IF-090 VersionCompat
- Module: MOD-09
- Covers: FR-089, FR-091

用于加载与暴露受保护升级清单路径常量、执行旧二进制版本漂移 Fail-Closed 校验（阻止旧版 `harness` 误写新版项目状态，AC-089-4，ADR-054），以及在本机二进制高于项目清单版本且兼容时生成单行非侵入式温和升级提示（AC-091-1，ADR-056）。

```go
// IF-090
const ManifestFile = lock.ManifestFile

type VersionSkewError struct {
	Current   string
	Required  string
	Schema    int
	MaxSchema int
}

func (e *VersionSkewError) Error() string

// CheckManifestCompat 校验已加载升级清单与运行版本 currentVer 的兼容性：
// 1) m 为 nil 时放行（兼容尚未生成升级清单的老项目）；
// 2) m.SchemaVersion > lock.ManifestSchemaVersion 时始终返回 *VersionSkewError（Fail-Closed）；
// 3) currentVer 与 m.MinHarnessVersion 均为合法发布版且经 IF-089 Compare 判定 currentVer < m.MinHarnessVersion 时返回 *VersionSkewError；
//    非发布开发版在非自托管仓库上若声明了 minHarnessVersion 且显式要求校验，按同口径返回错误提示。
func CheckManifestCompat(m *lock.Manifest, currentVer string) error

// CheckVersionCompat 读取 root 下 .harness/manifest.json 并使用当前二进制版本（IF-037）执行 CheckManifestCompat；
// CheckVersionCompatFor 允许调用方与测试显式传入运行版本号。
func CheckVersionCompat(root string) error
func CheckVersionCompatFor(root, currentVer string) error

// UpgradeHint 在本机运行发布版 currentVer 严格高于项目清单 m.HarnessVersion 且满足 CheckManifestCompat 兼容约束时，
// 返回包含当前版本、项目版本与 "harness upgrade --dry-run" 的单行温和提示；
// 版本一致、清单缺失、存在兼容阻断或非发布开发版时返回空串（AC-091-1/N1、AC-091-1/B1）。
func UpgradeHint(m *lock.Manifest, currentVer string) string
```

调用下游接口：经 `IF-088`（`MOD-06`）读取 .harness/manifest.json，经 `IF-037` 与 `IF-089`（`MOD-18`）取得当前版本并比较发布版本号。

### IF-096 IntegrationInputs
- Module: MOD-09
- Covers: FR-093, FR-097, FR-100, FR-102, FR-103, FR-105, FR-107, FR-108, FR-109, FR-111, FR-114, FR-115, FR-120

FLOW-52（ADR-062）在语言工具配置中新增可选 `platformTests`（`map[string]string`，按可移植平台标识声明该平台的补充集成测试命令，未配置时与既有行为完全一致），并提供配套路径与运行构造辅助 `IntegrationPathFor(language, platform)`（主记录仍为 `.harness/reports/integration-<语言>.json`，平台补充记录为 `.harness/reports/integration-<语言>--<平台>.json`）与 `IntegrationRunFor(language, platform)`（与主记录共用同一份 `IntegrationInputs(language)`，仅将 `Platform` 与 `CommandHash` 绑定至该平台命令，且平台命令的脚本与输出路径同样纳入 `scripts-v2` 与路径安全核对）。`loadReports()` 同时加载全部主记录与平台补充记录，校验 `Platform` 合法性、跨记录 `RunID` 唯一性、报告路径互不重叠及各自输入与命令摘要一致，将全部有效报告并入 `Snapshot.Tests` 供规则引擎按用例合并。

FLOW-47 分两步构建只读证据。先按每种已启用语言收集显式与自动输入，保留来源，另按命令位置记录实际选中的脚本并以 `scripts-v2` 摘要域隔离跨版本重绑证据（与旧版 `scripts-v1` 区分）。再将候选、强制覆盖重定向 `>|` 输出与尚不存在的新建未来输出同所有启用语言的输入及资源范围对照，复用相同规则判定本地、分片与还原路径。单语言运行只执行所选工具，不把无关语言的文件内容混入本语言摘要。

按解释器区分选项值、脚本参数、标准输入、文件描述符重定向与内层命令。sh 的 -s 读取标准输入，-o 和 Bash -O 消耗一个选项名，Bash `--noprofile`、`--norc` 等无参长选项与 Python -s、`-W<spec>` 附着或独立警告选项均消费自身后继续定位真实脚本（AC-114-3）。静态转义按引用环境还原。变量状态区分未设置、空、已知值、只读锁定和未知：跟踪 `readonly`/`declare -r`/`typeset -r` 只读声明（后续重赋值失败导致控制流或脚本选择改变时阻断）、未加引号参数展开的分词/通配歧义及文件描述符（`<`、`0<`、`<&` 等）重定向（AC-114-2）。按作用域处理前置赋值、env 和 printf -v 的重绑，只有会影响选择的未知值或失败重绑才阻断。禁止执行命令求值或沿用未经核实的旧环境。

按 formats.md 第 9 节检查原始目录段。对路径前缀先核实对象真实存在且非越界链接再处理上级段 `..`，严禁让尚不存在的缺失目录前缀被后续 `..` 折叠消去（AC-115-1）。范围冲突并入 ReportOwners，按文件系统大小写等价语义与目录边界同时核对已有输入及落入他语言 `testdata`、`go:embed` 范围的新建未来输出（AC-115-2），同时保留大小写敏感卷上独立文件的合法使用。ReportPaths 遇到递归模式时不得把已证实无关的普通文件链接当目录。

为测试执行和报告读取提供同一份可复算的输入摘要，调用方每次用 IF-009 重新加载源码与配置。

```go
// IF-096
type IntegrationInputs struct {
    SourceHash, TestHash, ConfigHash string
}
func (s *Snapshot) IntegrationInputs(language string) (IntegrationInputs, error)
```

在枚举普通源码之外解析 Go embed 模式、测试夹具、overlay 的清单及替代文件、nextest 配置和命令引用的脚本。路径按工具实际基目录解析，显式输入不受源码扩展名和 testdata 排除规则影响。包装与动态选择见 FLOW-45。执行前后和验收均重建集合，不复用文件时间缓存。

对 AC-103-1、AC-103-2，按 IF-062 给出的工作目录解析命令语法树。遍历命令列表，剥离 env 选项和可判定的赋值，递归解析 sh、bash 的静态 -c 参数，保留引号、空格、作用域和展开次序。直接脚本与内层脚本都按规范化路径去重。对变量选择，只接受能从实际传给子进程的环境和明确赋值唯一确定的路径，逐项核对本语言 integrationInputs 实际匹配文件。外层先展开的参数不能使用内层 env 的赋值。遇到影响脚本选择的未知目录变更、命令替换、不确定分支或解析超限，提示改为明确调用，绝不执行命令求值。诊断限于语言、声明项、原因类别和重跑方法，禁止透传动态路径、凭据和原始解析错误。

对 AC-105-1、AC-105-2，由 ReportPaths 枚举候选，ReportOwners 对候选和显式输出统一验证。共用 formats.md 第 9 节的基目录与匹配规则，按模式的静态前缀限定遍历范围，保留未纳入源码的生成文件。读目录失败、链接绕行和越界必须报错。输出与显式输入、实际脚本或其他语言重合时，在移动或还原前拒绝整个集合。分片校验按目标相对路径调用同一判定，不能拿暂存路径参与匹配。

替换实现须保证相同输入和路径得到相同摘要、归属和顺序。新进程重算时对增删文件和变量改选同样敏感，缺项不得回退为部分结果。读取本地记录与 CI 分片时按 formats.md 第 9 节核对集合、归属、命令与每份报告摘要，再将同一份字节交给 IF-008。运行标识用于区分各次输出，不参与输入摘要。

按规范化的仓库相对路径排序，分组计算路径、长度和内容摘要。源码与测试按 IF-004 的语言及测试分类划分，按本语言和声明的跨语言依赖确定被测范围。配置组纳入语言、IF-062 解析出的命令和工作目录、源码与报告匹配范围、相关依赖清单及锁定版本。纳入构建实际读取的资源，排除无关语言、进度、任务状态、报告和运行时目录。缺少输入或读取错误不得替换为空内容。

加载报告时按相对路径逐份匹配 FLOW-36 的记录，先核对报告字节再解析同一份字节。把缺失、损坏、输入变化、报告变化及文件名作为诊断保留在快照中。仅需集成测试证据的规则消费诊断，纯文档检查与重跑入口不受损坏的旧报告阻断。

## 内部设计

门禁路径（PreToolUse）只用 `LoadOptions{}`，不读测试报告和源码，以满足 NFR-003 的 200ms。

Release 4：产物另含依赖白名单 `docs/dependencies.md`；WithTests 时另读 `.harness/reports/perf.json`；自定义规则 `rule:<编号>` 的锁文件哈希对 command 规则另含 Files 匹配的文件内容（AC-046-3）。

Release 8（ADR-033）：WithTests 时另读 `.harness/reports/` 下的 lint-<语言>.json 与 unit-<语言>.json，语言名取文件名中的部分，不在 languages 中的忽略。LangSourceHash 与 SourceHash 用同一种哈希方式，只是文件集合为 SourceFile.Lang 等于该语言的源文件。全量报告只要对整个源码未过期就覆盖全部语言；它过期时逐语言回落到分语言报告。

Release 10（FR-064，ADR-037）：Config 新增 `UIFormats []string`（JSON 字段 `uiFormats`），缺省或为空时由 `tokenfmt.Select` 使用默认 `["css", "tailwind"]`（AC-064-1）。

Release 16（FR-071、FR-072、FR-073，ADR-043、ADR-044、ADR-045）：

- `Config` 新增可选配置段 `Quality`（`attributes` 自定义质量属性列表、`requireFitness` 布尔开关默认 `false`）与 `Evolution`（`windowCommits: 200`、`minSamples: 10`、`maxModulesPerCommit: 5`、`minCoChanges: 5`、`couplingThreshold: 0.50`、`minCommits: 8`、`maxFiles: 15`、`maxInterfaces: 8`、`maxBlocks30d: 5`），缺省字段由 `LoadConfig` 统一填充默认值。
- **质量场景纯解析**：在 `MOD-09` 内提供共享只读解析函数（提取 NFR 的 `Attribute`/`Stimulus`/`Environment`/`Response`/`Fitness`、合并默认 7 项枚举与 `quality.attributes`、推导隐式绑定 `Measure`+`Threshold` → `perf.01` 与 `Type: Scenario` → `arch.04`/`arch.05`，以及无 `Attribute` 时的默认分类归组），供 `MOD-05` 规则、`MOD-02` `IF-069` 与 `MOD-24` 评审页复用同一口径。
- **领域事件加载与快照**：`ArtifactGlobs` 已包含 `docs/architecture/*.md`，自动加载可选产物 docs/architecture/events.md；新增事件快照辅助（常量路径 docs/architecture/events.txt、`Events()`/`ParseEvents`/`FormatEvents`/`ExtractEvents`，按 `EVT-` 前缀过滤 `Anchors()`），并将 `EVT-n` 实体哈希与 `snapshot:EVT-n` 纳入 `LockItems()`。

Release 17（FR-075，ADR-047）：

- **归档目录识别与编号唯一性支撑**：`Load` 额外扫描只读归档路径 `docs/tasks/archive/release-*.md`，提取轻量已归档任务编号集合（及各归档任务的 `Kind` 供演进统计排除机械重构任务）存入快照字段，不把归档任务并入活跃 `Project.Docs` 与批准单位列表；同时在热路径加载 `harness.lock` 时绝不解压 `.harness/approved-texts.json.gz`。
- **受保护正文快照路径常量**：复用 `lock.TextStoreFile` 导出统一路径常量供 `MOD-11 gate` 纳入受保护文件清单，不增加模块间依赖边。

Release 19（FR-079、FR-080、FR-081，ADR-049）：

- **违规基线加载与路径常量**：`Load` 自动读取可选的 .harness/baseline.json 至 `Snapshot.Baseline`（不存在时为 `nil`，零额外开销）；复用 `lock.BaselineFile` 导出路径常量供 `MOD-11 gate` 纳入 `gate.protect` 受保护清单。
- **变更行号与 HEAD 辅助**：在 `Snapshot` 上提供基于 `s.Repo`（`IF-007`）的只读方法：计算工作区相对 `HEAD` 的新增/修改行号映射（通过 `DiffFiles("HEAD")` 与 `FileAt("HEAD", path)` 纯 Go 行比对，未跟踪新文件视为全行变更，供 Clean-as-You-Code 判定），以及返回当前 `HEAD` 提交哈希（非 Git 或无提交时返回 `"none"`，供契约导出复用）。
- **产品模式与上游契约配置**：`Config` 新增可选字段 `Mode string`（`""` 为标准代码模式，`"product"` 为产品模式）与 `UpstreamContracts []UpstreamContract`（每项含 `alias` 与离线契约包路径 `path`）；未设置时与既有配置 100% 兼容。

Release 23（FR-089，ADR-054）：

- **升级清单加载与受保护常量**：`Load` 自动读取可选的 .harness/manifest.json 至 `Snapshot.Manifest`（不存在时为 `nil`，零额外开销；不直接阻断只读快照加载，由 `IF-090` 在门禁与受保护写/查入口统一执行 Fail-Closed）；复用 `lock.ManifestFile` 导出统一路径常量供 `MOD-11 gate` 纳入 `gate.protect`。
