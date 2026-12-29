# MOD-06 lock 详细设计

- Status: Approved

## 职责与边界

管理仓库锁文件、正文和事务恢复，提供进程间互斥。变更哪些单位由上层决定，命令是否合法由 MOD-11 判定。

## 内部文件分层与事务实现边界（Release 26.4 核对）

经 `T-436` 等价精简切片合入，MOD-06 全部 7 个对外接口（`IF-005`、`IF-006`、`IF-074`、`IF-081`、`IF-088`、`IF-098`、`IF-099`）签名、锚点、v1/v2/v3 锁文件同态字节确定性与零下游依赖（`Fan-Out = 0`）保持不变，内部按职责收敛为五组文件：

1. **主锁与元数据读写**：`internal/lock/lock.go`（规范化哈希与主锁序列化）与 `internal/lock/metadata.go`（受保护元数据文件公共读写），支撑 `internal/lock/baseline.go`（`IF-081`）与 `internal/lock/manifest.go`（`IF-088`）。
2. **正文快照与只读一致视图**：`internal/lock/textstore.go`（`IF-074` 固定零时间戳 gzip 确定性读写）与 `internal/lock/approval_view.go`（`IF-099` 非阻塞共享视图与历史正文降级判定）。
3. **跨平台进程互斥**：`internal/lock/filelock_unix.go` 与 `internal/lock/filelock_windows.go` 统一提供工作区文件锁原语（替代此前分散在审批模块中的平台锁实现），供互斥写入、命令快照守卫与只读视图共用。
4. **分阶段发布日志与恢复**：`internal/lock/journal.go` 独立承载主锁/正文成对暂存与归档六文件发布日志校验、fsync 落盘与原子替换，由 `internal/lock/approval.go` 与 `internal/lock/approval_tx.go` 编排 `IF-098` 的事务互斥、未决恢复、升级回滚备份核验与外部冲突现场保留。

## 接口

### IF-005 Normalize
- Module: MOD-06
- Covers: FR-004, FR-037, FR-041

```go
// IF-005
// Normalize 统一换行为 LF，去掉行尾空白，合并连续空行，去掉首尾空行。
func Normalize(text string) string
// Hash 返回 "sha256:<hex>"，输入先经 Normalize。
func Hash(text string) string
```

### IF-006 Lockfile
- Module: MOD-06
- Covers: FR-004, FR-037, FR-041, FR-047, FR-048, FR-026, FR-080, FR-081

```go
// IF-006
type Lock struct {
	Version   int                     // 2 或 3；读到 1 时 Units 为空，Legacy 保留按文件批准供迁移
	Items     map[string]string
	Units     map[string]UnitApproval // 按批准单位编号（AC-047-1）
	Legacy    []Approval              // Release 1 的按文件批准，只读；Write 不再写出
	Audit     map[string]json.RawMessage
	Deps      map[string]DepAudit     // "<生态>:<包>" -> 审计结果（AC-026-3）
	Contracts map[string]ContractLock // Release 19：上游别名 -> 已锁定的离线契约快照（AC-081-2）
}
type DepAudit struct {
	Exists         bool
	FirstPublished time.Time // 零值：包仓库不提供发布时间，冷却期不适用
	OK             bool
	Reason         string    // 未通过的原因
	At             time.Time
}
type UnitApproval struct {
	Hash, Text, By string
	At             time.Time
	Upstream       map[string]string // 批准时各上游单位的哈希
	Source         string            // Release 19：来自上游规格包的批准出处，本地批准为空（AC-080-3）
}
type ContractLock struct {
	Repo       string            `json:"repo"`
	Commit     string            `json:"commit"`
	Interfaces map[string]string `json:"interfaces,omitempty"` // IF-n -> 规范化签名
	Events     map[string]string `json:"events,omitempty"`     // EVT-n -> 规范化 Payload 签名
}
type Approval struct{ Artifact, Hash, By string; At time.Time }

func Read(path string) (*Lock, error) // 文件不存在时返回空 Lock 而非错误
func (l *Lock) Write(path string) error // 键排序，末尾换行，两次写出逐字节一致；忽略并删除 phase 字段（AC-048-1）
```

### IF-074 TextStore
- Module: MOD-06
- Covers: FR-075

用于锁文件 `version: 3` 将已批单位正文从 `harness.lock` 剥离至独立 gzip 压缩快照 `.harness/approved-texts.json.gz`，支持热路径零解压、按需回填差异基线、归档裁剪与无 Git 兼容（ADR-047）。

```go
// IF-074
const TextStoreFile = ".harness/approved-texts.json.gz"

// ReadTexts 按需解压读取已批正文快照；文件不存在时返回空 map 与 nil error；文件损坏时返回非 nil error 供调用方降级提示。
func ReadTexts(path string) (map[string]string, error)

// WriteTexts 将 unitID -> text 以字典序 JSON 与固定零时间戳 gzip 头确定性写入 path（NFR-001）。
func WriteTexts(path string, texts map[string]string) error

// WriteV3 以 version: 3 格式写出主锁文件 lockPath（units 中省略 text 字段），并将未被 archived 标记的活跃单位正文经 WriteTexts 写入 textPath。
// 前置条件：l 非 nil；lockPath、textPath 为合法路径。
// 后置条件：两次对相同内容调用 WriteV3 产生逐字节一致的 lockPath 与 textPath；不修改 l 内存中各 UnitApproval.Text。
func (l *Lock) WriteV3(lockPath, textPath string, archived map[string]bool) error
```

### IF-081 Baseline
- Module: MOD-06
- Covers: FR-079

用于读写老工程渐进式迁移的受保护违规基线文件 .harness/baseline.json、计算确定性违规指纹并维护 10 条允许冻结存量噪音规则白名单（ADR-049）。

```go
// IF-081
const BaselineFile = ".harness/baseline.json"

type BaselineEntry struct {
	Rule        string `json:"rule"`
	File        string `json:"file"`
	Message     string `json:"message"`
	Fingerprint string `json:"fingerprint"`
}

type Baseline struct {
	Version int             `json:"version"`
	Entries []BaselineEntry `json:"entries"`
}

// AllowlistedBaselineRules 返回允许冻结进违规基线的 10 条存量噪音规则集合（lint.01、deps.03~06、supp.01、ui.01~03、unit.03）。
func AllowlistedBaselineRules() map[string]bool

// Fingerprint 对违规的规则编号、规范化路径与归一化消息计算确定性 SHA-256 指纹（"sha256:<hex>"）。
func Fingerprint(rule, file, message string) string

// ReadBaseline 读取违规基线文件；文件不存在时返回 nil, nil；格式非法时返回非 nil error。
func ReadBaseline(path string) (*Baseline, error)

// WriteBaseline 按规则、文件、指纹确定性排序并去重后写入违规基线文件，保证两次写出逐字节一致（NFR-001）。
func (b *Baseline) WriteBaseline(path string) error
```

### IF-088 Manifest
- Module: MOD-06
- Covers: FR-089, FR-090

用于读写项目升级清单 .harness/manifest.json（入库追踪且受 `gate.protect` 写保护）及计算托管文件的 LF 规范化 SHA-256 哈希，支撑离线四态托管资产协调、代理 hook 所有权键登记（`ownedHooks`）与版本漂移守卫（ADR-054、ADR-055）。

```go
// IF-088
const (
	ManifestFile          = ".harness/manifest.json"
	ManifestSchemaVersion = 1
)

type ManagedFile struct {
	Tier       string   `json:"tier"`                 // "managed" 或 "merged"
	SHA256     string   `json:"sha256"`               // "sha256:<hex>"（经 LF 规范化）
	OwnedHooks []string `json:"ownedHooks,omitempty"` // tier == "merged" 时登记 harness 拥有的 hook 键（"<adapter>:<event>"，排序去重）
}

type Manifest struct {
	SchemaVersion     int                    `json:"schemaVersion"`
	HarnessVersion    string                 `json:"harnessVersion"`
	MinHarnessVersion string                 `json:"minHarnessVersion"`
	Mode              string                 `json:"mode,omitempty"`
	Agents            []string               `json:"agents"`
	CI                string                 `json:"ci,omitempty"`
	LockVersion       int                    `json:"lockVersion"`
	LastUpgradeCommit string                 `json:"lastUpgradeCommit,omitempty"`
	Managed           map[string]ManagedFile `json:"managed"`
}

// HashContent 将 CRLF/CR 统一转换为 LF（保留原有行尾空白与空行结构）后返回 "sha256:<hex>"，
// 保证跨平台换行符一致且不掩盖模板内有意义的格式差异（AC-089-1/B1）。
func HashContent(b []byte) string

// ReadManifest 读取升级清单；文件不存在时返回 nil, nil；JSON 非法时返回非 nil error。
func ReadManifest(path string) (*Manifest, error)

// WriteManifest 将清单按键排序确定性写入 path（2 空格缩进、末尾换行），保证两次写出逐字节一致（NFR-001）。
// 前置条件：m 非 nil 且 path 合法；Agents 切片与 Managed 映射写出前确定性排序。
func (m *Manifest) WriteManifest(path string) error
```

### IF-098 UpdateApproval
- Module: MOD-06
- Covers: FR-094, FR-098, FR-101

为人工批准、维护写入与命令快照提供同一工作区的跨进程互斥。锁层只管理互斥、恢复与持久化，批准资格及交互由 app 负责。

```go
// IF-098
func UpdateApproval(root, batch string, update func(current *Lock) (changed bool, err error)) error
// 仅协调命令快照，禁止恢复未决批准事务或嵌套调用 UpdateApproval。
func WithSnapshotGuard(root string, action func() error) error
```

先获得工作区独占写权限、恢复未完成事务，再经 IF-006、IF-074 读取最新主锁与正文，调用一次 update。回调只能修改本次内存副本，不可等待人工输入或重入写锁。返回 false 时不落盘，返回错误则原样传播。v3 按 ADR-057 成对提交，兼容旧格式的单文件写入同样记录前后版本并受互斥保护。只有完成标记持久化后才返回写入成功。失败保留可恢复副本，报告批次、步骤及恢复结果，不输出批准正文。不同工作区互不阻塞。

在调用 update 前固定主锁及正文的存在性和原始字节摘要，以同一份原始数据解码。发布前与各替换步骤核验预期版本，外部变更保留现场并报告冲突。IF-006 与 IF-074 仍用于编码及暂存，不允许维护命令绕开事务直接覆盖正式文件。WithSnapshotGuard 与写入共用同一互斥对象，遇未决事务返回忙，不触发写入回调。

写入入口在读取业务快照前可用无变更回调完成中断恢复。v1 维护写入不得隐式丢弃文件级批准。归档通过清空对应单位的正文而保留元数据实现裁剪。恢复检查旧数据、目标摘要和备份是否一致，未知版本禁止覆盖。

### IF-099 ReadApprovalView
- Module: MOD-06
- Covers: FR-101

为状态查询和差异展示取得一致的只读批准视图。

```go
// IF-099
type ApprovalView struct {
    Current *Lock
    TextsMissing bool
}
func ReadApprovalView(root string, withTexts bool) (ApprovalView, error)
```

对已有写锁文件尝试非阻塞共享读取，遇独占、未完成日志或版本变化返回可重试的忙错误。首次没有锁文件时，读取前后核查锁文件出现、事务记录及主锁版本，变化则丢弃结果。不得创建目录、锁文件、恢复事务或删除日志。主锁损坏返回错误。withTexts 为假时不解压，真时将同版正文回填 Current。仅无在途事务的历史 v3 正文缺失或损坏设置 TextsMissing，禁止将并发错误降级为空正文。写入回调复用已持有的 current，不能重入共享读取。
