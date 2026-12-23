# MOD-07 vcs 详细设计

- Status: Approved

## 职责与边界

负责 Git 仓库发现、路径枚举与版本取证。任务文件解析和状态判定由调用方负责。

## 接口

### IF-007 Repo
- Module: MOD-07
- Covers: FR-010, FR-013, FR-022, FR-023, FR-030, FR-034, FR-060, FR-092, FR-096

```go
// IF-007
type Repo interface {
	Root() string
	Commits(rangeSpec string) ([]Commit, error)       // 如 "origin/main..HEAD"
	Changes(c Commit) ([]FileChange, error)           // 路径、增删行数
	Staged() ([]FileChange, error)                    // pre-commit 使用
	FileAt(rev, path string) ([]byte, error)
	CommitsTouching(paths []string, since string) (int, error)
	LastCommit(paths []string) (string, error)        // 最后一次改动 paths 的提交；没有时为空串（AC-030-4）
	MergeBase(ref string) (string, error)             // HEAD 与 ref 的合并基点（AC-022-3、AC-023-1）；HEAD 无法解析（没有提交）时返回 ErrNoCommits（AC-060-1）
	DiffFiles(rev string) ([]FileChange, error)       // rev 与工作区之间改动的文件，含未提交与未跟踪的文件
}
type Commit struct{ Hash, Message string; Trailers map[string][]string }
type FileChange struct{ Path string; Added, Deleted int; Status string }

func Open(dir string) (Repo, error) // 非 git 仓库返回 ErrNotRepo

// 按版本枚举归档中的已跟踪路径，空 rev 取暂存区。无归档返回空列表，读取失败返回错误。
func TaskArchivePaths(r Repo, rev string) ([]string, error)

// ErrNoCommits 表示仓库还没有任何提交，无从求合并基点（ADR-032）。
var ErrNoCommits = errors.New("仓库还没有提交")
```

从调用目录向上查找仓库，支持工作树的 .git 文件与项目子目录。只有确证非仓库时返回 ErrNotRepo。无法启动 Git、权限不足、对象缺失或枚举失败须保留具体错误，已确认的空仓库与真实根提交才允许空基线。历史路径按各自版本和项目相对前缀独立枚举，不能从候选树反推父版本。

MergeBase 先以 `git rev-parse --verify -q HEAD` 判断有无提交，没有时返回 ErrNoCommits，不再调用 merge-base。

DiffFiles 由 `git diff --numstat -M <rev>` 加 `git ls-files --others --exclude-standard` 得出；未跟踪的文件按新增计，新增行数为文件行数。

### IF-060 DefaultBaseline
- Module: MOD-07
- Covers: FR-060

```go
// IF-060
// DefaultBaseline 返回 init 写入项目配置的 baseline（AC-060-2，ADR-032）：有 origin 远端时为 origin/<远端默认分支>，
// 取不到默认分支时为 origin/main；没有远端时为本地当前分支名（尚无提交也能取到），取不到时依次用 git 配置的
// init.defaultBranch 与 main。dir 不是 git 仓库时返回 origin/main。
func DefaultBaseline(dir string) string
```

### IF-070 History
- Module: MOD-07
- Covers: FR-073

面向演进耦合观测的滑动窗口批量历史读取接口（ADR-045），与 `IF-007 Repo` 隔离以保持既有 `IF-007` 签名零破坏性变更，并支持单测注入替换。

```go
// IF-070
type CommitEntry struct {
	Hash    string
	Author  string // 规范化提交作者标识（邮箱优先，缺失时回退作者名）
	Message string
	Trailers map[string][]string
	Changes []FileChange
}

// HistoryReader 是 Repo 的可选扩展接口：单次调用 git log -n <limit> --numstat 批量返回最近 limit 条提交的
// 作者、尾注与文件增删行数，避免逐提交派生 git 进程导致的性能退化（NFR-003）。
type HistoryReader interface {
	RecentHistory(limit int) ([]CommitEntry, error)
}

// RecentHistory 从 Repo 读取最近 limit 条提交历史；若 r 实现 HistoryReader 则走批量路径，
// 否则返回错误；仓库尚无提交时返回 ErrNoCommits，limit <= 0 时返回参数错误。
func RecentHistory(r Repo, limit int) ([]CommitEntry, error)
```

## 内部设计

- **职责范围（In-Scope）**：封装全部只读 `git` 子进程调用（提交范围、暂存区、文件历史、合并基点与滑动窗口批量历史）。
- **非职责边界（Out-of-Scope）**：不做模块归属映射、机械改动过滤或变更共现统计（归 `MOD-19 metrics`）；不执行任何写库/提交操作。
- 内部实现：调用系统 `git`（`git log --format`、`git log -n <N> --numstat`、`git diff --numstat`、`git interpret-trailers --parse`），不引入第三方 git 库（ADR-003）。
