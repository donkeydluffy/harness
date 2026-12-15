package vcs

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitEnv(t *testing.T, dir string, extraEnv []string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	env := append([]string{}, os.Environ()...)
	env = append(env, extraEnv...)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

type stubRepoOnly struct{}

func (stubRepoOnly) Root() string                                  { return "" }
func (stubRepoOnly) Commits(string) ([]Commit, error)              { return nil, nil }
func (stubRepoOnly) Changes(Commit) ([]FileChange, error)          { return nil, nil }
func (stubRepoOnly) Staged() ([]FileChange, error)                 { return nil, nil }
func (stubRepoOnly) FileAt(string, string) ([]byte, error)         { return nil, nil }
func (stubRepoOnly) CommitsTouching([]string, string) (int, error) { return 0, nil }
func (stubRepoOnly) LastCommit([]string) (string, error)           { return "", nil }
func (stubRepoOnly) MergeBase(string) (string, error)              { return "", nil }
func (stubRepoOnly) DiffFiles(string) ([]FileChange, error)        { return nil, nil }

type stubHistoryRepo struct {
	stubRepoOnly
	gotLimit int
	entries  []CommitEntry
	err      error
}

func (s *stubHistoryRepo) RecentHistory(limit int) ([]CommitEntry, error) {
	s.gotLimit = limit
	return s.entries, s.err
}

func TestRecentHistory_IF_070(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")

	// 1. 无提交时返回 ErrNoCommits
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RecentHistory(r, 10); !errors.Is(err, ErrNoCommits) {
		t.Fatalf("empty repo: want ErrNoCommits, got %v", err)
	}

	// 2. limit <= 0 与 nil 仓库返回明确参数错误
	for _, lim := range []int{0, -1, -100} {
		if _, err := RecentHistory(r, lim); err == nil {
			t.Fatalf("limit=%d: want error, got nil", lim)
		}
	}
	if _, err := RecentHistory(nil, 10); err == nil {
		t.Fatal("nil repo: want error, got nil")
	}

	// 3. 未实现 HistoryReader 的 Repo 返回错误；实现者按替换契约转发
	if _, err := RecentHistory(stubRepoOnly{}, 5); err == nil {
		t.Fatal("non-HistoryReader repo: want error, got nil")
	}
	stub := &stubHistoryRepo{entries: []CommitEntry{{Hash: "abc", Author: "alice@example.com"}}}
	gotStub, err := RecentHistory(stub, 7)
	if err != nil || stub.gotLimit != 7 || len(gotStub) != 1 || gotStub[0].Hash != "abc" {
		t.Fatalf("stub HistoryReader: got=%+v limit=%d err=%v", gotStub, stub.gotLimit, err)
	}
	wantErr := errors.New("boom")
	if _, err := RecentHistory(&stubHistoryRepo{err: wantErr}, 3); !errors.Is(err, wantErr) {
		t.Fatalf("stub error propagation: want %v, got %v", wantErr, err)
	}
	if _, err := r.(HistoryReader).RecentHistory(0); err == nil {
		t.Fatal("direct (*repo).RecentHistory(0): want error")
	}

	// 4. 创建多笔提交：邮箱规范化、无邮箱回退作者名、尾注、增删行、重命名、二进制文件
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\nfunc A() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	gitEnv(t, dir, []string{
		"GIT_AUTHOR_NAME=Alice", "GIT_AUTHOR_EMAIL=Alice@Example.COM",
		"GIT_COMMITTER_NAME=Alice", "GIT_COMMITTER_EMAIL=Alice@Example.COM",
	}, "commit", "-q", "-m", "feat: add a\n\nTask: T-001")

	// 第二笔：修改 a.go，新增二进制文件，邮箱为空回退作者名
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\nfunc A() int { return 1 }\nfunc B() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bin.dat"), []byte{0x00, 0x01, 0x02, 0xff}, 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", ".")
	gitEnv(t, dir, []string{
		"GIT_AUTHOR_NAME=Bob Builder", "GIT_AUTHOR_EMAIL=",
		"GIT_COMMITTER_NAME=Bob Builder", "GIT_COMMITTER_EMAIL=bob@example.com",
	}, "commit", "-q", "--author=Bob Builder <>", "-m", "feat: update a and bin\n\nTask: T-002\nRefs: FR-073")

	// 第三笔：重命名文件并修改
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "mv", "a.go", "sub/a_renamed.go")
	gitEnv(t, dir, []string{
		"GIT_AUTHOR_NAME=Carol", "GIT_AUTHOR_EMAIL=carol@example.com",
		"GIT_COMMITTER_NAME=Carol", "GIT_COMMITTER_EMAIL=carol@example.com",
	}, "commit", "-q", "-m", "refactor: rename a\n\nTask: T-003")

	// 读取全部 3 笔
	entries, err := RecentHistory(r, 10)
	if err != nil {
		t.Fatalf("RecentHistory(10): %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("want 3 entries, got %d: %+v", len(entries), entries)
	}

	// 最新一笔（索引 0）：T-003 重命名
	e0 := entries[0]
	if e0.Hash == "" || e0.Author != "carol@example.com" {
		t.Fatalf("e0 header: %+v", e0)
	}
	if got := e0.Trailers["Task"]; len(got) != 1 || got[0] != "T-003" {
		t.Fatalf("e0 trailers: %+v", e0.Trailers)
	}
	if len(e0.Changes) != 1 || e0.Changes[0].Path != "sub/a_renamed.go" {
		t.Fatalf("e0 changes (rename): %+v", e0.Changes)
	}

	// 第二笔（索引 1）：T-002 无邮箱回退作者名 + 增删行 + 二进制文件
	e1 := entries[1]
	if e1.Author != "bob builder" {
		t.Fatalf("e1 author fallback: got %q, want %q", e1.Author, "bob builder")
	}
	if !strings.Contains(e1.Message, "feat: update a and bin") {
		t.Fatalf("e1 message: %q", e1.Message)
	}
	if got := e1.Trailers["Task"]; len(got) != 1 || got[0] != "T-002" {
		t.Fatalf("e1 trailers: %+v", e1.Trailers)
	}
	changesByPath := map[string]FileChange{}
	for _, ch := range e1.Changes {
		changesByPath[ch.Path] = ch
	}
	if ch, ok := changesByPath["a.go"]; !ok || ch.Added != 2 || ch.Deleted != 1 {
		t.Fatalf("e1 a.go diff: %+v", changesByPath)
	}
	if ch, ok := changesByPath["bin.dat"]; !ok || ch.Added != 0 || ch.Deleted != 0 {
		t.Fatalf("e1 bin.dat diff: %+v", changesByPath)
	}

	// 根提交（索引 2）：T-001 邮箱规范化小写 + 根提交文件新增行
	e2 := entries[2]
	if e2.Author != "alice@example.com" {
		t.Fatalf("e2 author normalized: got %q, want %q", e2.Author, "alice@example.com")
	}
	if len(e2.Changes) != 1 || e2.Changes[0].Path != "a.go" || e2.Changes[0].Added != 2 || e2.Changes[0].Deleted != 0 {
		t.Fatalf("e2 root changes: %+v", e2.Changes)
	}

	// 5. limit 截断验证
	limited, err := RecentHistory(r, 2)
	if err != nil {
		t.Fatalf("RecentHistory(2): %v", err)
	}
	if len(limited) != 2 || limited[0].Hash != e0.Hash || limited[1].Hash != e1.Hash {
		t.Fatalf("limit=2 mismatch: got %+v", limited)
	}

	// 6. 空变更提交与子目录移回根目录重命名路径验证
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "chore: empty commit\n\nTask: T-004")
	git(t, dir, "mv", "sub/a_renamed.go", "a_root.go")
	git(t, dir, "commit", "-q", "-m", "refactor: move back to root\n\nTask: T-005")
	more, err := RecentHistory(r, 2)
	if err != nil || len(more) != 2 {
		t.Fatalf("RecentHistory after empty/move: %+v %v", more, err)
	}
	if len(more[0].Changes) != 1 || more[0].Changes[0].Path != "a_root.go" {
		t.Fatalf("move back to root path: %+v", more[0].Changes)
	}
	if len(more[1].Changes) != 0 || more[1].Trailers["Task"][0] != "T-004" {
		t.Fatalf("empty commit: %+v", more[1])
	}
	if got := renamed("{sub => }/a.go"); got != "a.go" {
		t.Fatalf("renamed({sub => }/a.go) = %q, want a.go", got)
	}
}
