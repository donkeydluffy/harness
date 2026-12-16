# MOD-06 lock 详细设计

- Status: Approved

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
- Covers: FR-004, FR-037, FR-041, FR-047, FR-048, FR-026

```go
// IF-006
type Lock struct {
	Version   int                     // 2；读到 1 时 Units 为空，Legacy 保留按文件批准供迁移
	Items     map[string]string
	Units     map[string]UnitApproval // 按批准单位编号（AC-047-1）
	Legacy    []Approval              // Release 1 的按文件批准，只读；Write 不再写出
	Audit     map[string]json.RawMessage
	Deps      map[string]DepAudit // "<生态>:<包>" -> 审计结果（AC-026-3）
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
