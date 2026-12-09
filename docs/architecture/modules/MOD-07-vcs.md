# MOD-07 vcs 详细设计

- Status: Approved

## 接口

### IF-007 Repo
- Module: MOD-07
- Covers: FR-010, FR-013, FR-022, FR-023, FR-030, FR-034, FR-060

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

// ErrNoCommits 表示仓库还没有任何提交，无从求合并基点（ADR-032）。
var ErrNoCommits = errors.New("仓库还没有提交")
```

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

## 内部设计

调用系统 `git`（`git log --format`、`git diff --numstat`、`git interpret-trailers --parse`），不引入 git 库。
