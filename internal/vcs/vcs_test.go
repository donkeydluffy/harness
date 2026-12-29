package vcs

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestRepo_IF_007(t *testing.T) {
	dir := t.TempDir()
	if _, err := Open(dir); err != ErrNotRepo {
		t.Fatalf("want ErrNotRepo, got %v", err)
	}
	git(t, dir, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1\n2\n"), 0o644)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "first\n\nTask: T-001")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1\n3\n4\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("x\n"), 0o644)
	git(t, dir, "add", ".")

	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	staged, err := r.Staged()
	if err != nil || len(staged) != 2 || staged[0].Path != "a.txt" || staged[0].Added != 2 || staged[0].Deleted != 1 || staged[1].Status != "A" {
		t.Fatalf("staged: %+v %v", staged, err)
	}
	if b, err := r.FileAt("", "b.txt"); err != nil || string(b) != "x\n" {
		t.Fatalf("index file: %q %v", b, err)
	}
	git(t, dir, "commit", "-q", "-m", "second\n\nbody\n\nTask: T-002\nRefs: FR-001")
	cs, err := r.Commits("HEAD~1..HEAD")
	if err != nil || len(cs) != 1 || cs[0].Trailers["Task"][0] != "T-002" || cs[0].Trailers["Refs"][0] != "FR-001" {
		t.Fatalf("commits: %+v %v", cs, err)
	}
	all, _ := r.Commits("HEAD")
	if len(all) != 2 || all[0].Trailers["Task"][0] != "T-001" {
		t.Fatalf("all: %+v", all)
	}
	ch, err := r.Changes(all[0])
	if err != nil || len(ch) != 1 || ch[0].Added != 2 || ch[0].Status != "A" {
		t.Fatalf("root changes: %+v %v", ch, err)
	}
	if b, err := r.FileAt("HEAD~1", "a.txt"); err != nil || string(b) != "1\n2\n" {
		t.Fatalf("FileAt: %q %v", b, err)
	}
	if _, err := r.FileAt("HEAD~1", "b.txt"); err == nil {
		t.Fatal("want error for missing file")
	}
	if n, err := r.CommitsTouching([]string{"b.txt"}, "HEAD~1"); err != nil || n != 1 {
		t.Fatalf("touching: %d %v", n, err)
	}
	if h, err := r.LastCommit([]string{"b.txt"}); err != nil || h != all[1].Hash {
		t.Fatalf("last commit: %q %v", h, err)
	}
	if h, err := r.LastCommit([]string{"none.txt"}); err != nil || h != "" {
		t.Fatalf("no commit: %q %v", h, err)
	}
}

func TestParseTrailers_IF_007(t *testing.T) {
	if got := ParseTrailers("subject\n\nnot: a trailer block\nplain text"); len(got) != 0 {
		t.Fatalf("mixed paragraph is not trailers: %v", got)
	}
	if got := ParseTrailers("subject only"); len(got) != 0 {
		t.Fatal("subject only")
	}
	if got := ParseTrailers("s\n\nTask: T-1\nTask: T-2"); len(got["Task"]) != 2 {
		t.Fatalf("multi: %v", got)
	}
}

// MergeBase 与 DiffFiles 取相对基线的改动：已提交、未提交与未跟踪的文件都算（T-086）。
func TestRepoBaseline_IF_007(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1\n"), 0o644)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "base")
	r, _ := Open(dir)
	base, err := r.LastCommit(nil)
	if err != nil {
		t.Fatal(err)
	}
	git(t, dir, "checkout", "-q", "-b", "feature")
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("x\ny\n"), 0o644)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "feature")
	git(t, dir, "checkout", "-q", "main")
	os.WriteFile(filepath.Join(dir, "m.txt"), []byte("m\n"), 0o644)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-q", "-m", "main moves on")
	git(t, dir, "checkout", "-q", "feature")

	if mb, err := r.MergeBase("main"); err != nil || mb != base {
		t.Fatalf("merge base: %q %v，want %q", mb, err, base)
	}
	if _, err := r.MergeBase("no-such-ref"); err == nil {
		t.Fatal("不存在的 ref 应返回错误")
	}
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("1\n2\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("n\n"), 0o644)
	got, err := r.DiffFiles(base)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]FileChange{
		"a.txt":   {Path: "a.txt", Added: 1, Status: "M"},
		"b.txt":   {Path: "b.txt", Added: 2, Status: "A"},
		"new.txt": {Path: "new.txt", Added: 1, Status: "A"},
	}
	if len(got) != len(want) {
		t.Fatalf("diff files: %+v", got)
	}
	for _, c := range got {
		if c != want[c.Path] {
			t.Fatalf("diff files: %+v", got)
		}
	}
}

func TestMergeBaseNoCommits_IF_007(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.MergeBase("main"); !errors.Is(err, ErrNoCommits) {
		t.Fatalf("want ErrNoCommits, got %v", err)
	}
}

func TestDefaultBaseline_IF_060(t *testing.T) {
	// 非 git 目录
	nonGit := t.TempDir()
	if got := DefaultBaseline(nonGit); got != "origin/main" {
		t.Fatalf("non-git: got %q, want origin/main", got)
	}

	// 空仓库（无提交、无远端）
	empty := t.TempDir()
	git(t, empty, "init", "-q", "-b", "trunk")
	if got := DefaultBaseline(empty); got != "trunk" {
		t.Fatalf("empty repo: got %q, want trunk", got)
	}

	// 有提交的本地仓库
	local := t.TempDir()
	git(t, local, "init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(local, "a.txt"), []byte("1\n"), 0o644)
	git(t, local, "add", ".")
	git(t, local, "commit", "-q", "-m", "init")
	if got := DefaultBaseline(local); got != "main" {
		t.Fatalf("local repo: got %q, want main", got)
	}

	// 游离 HEAD：回退 init.defaultBranch，再回退 main
	git(t, local, "checkout", "-q", "--detach", "HEAD")
	git(t, local, "config", "init.defaultBranch", "develop")
	if got := DefaultBaseline(local); got != "develop" {
		t.Fatalf("detached with defaultBranch: got %q, want develop", got)
	}
	git(t, local, "config", "--unset", "init.defaultBranch")
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	if got := DefaultBaseline(local); got != "main" {
		t.Fatalf("detached fallback: got %q, want main", got)
	}

	// 带 origin 远端但无 origin/HEAD
	withOrigin := t.TempDir()
	git(t, withOrigin, "init", "-q", "-b", "main")
	git(t, withOrigin, "remote", "add", "origin", local)
	if got := DefaultBaseline(withOrigin); got != "origin/main" {
		t.Fatalf("origin without HEAD: got %q, want origin/main", got)
	}

	// 从远端克隆（有 refs/remotes/origin/HEAD）
	upstream := t.TempDir()
	git(t, upstream, "init", "-q", "-b", "develop")
	os.WriteFile(filepath.Join(upstream, "a.txt"), []byte("1\n"), 0o644)
	git(t, upstream, "add", ".")
	git(t, upstream, "commit", "-q", "-m", "init")
	cloneDir := filepath.Join(t.TempDir(), "clone")
	git(t, t.TempDir(), "clone", "-q", upstream, cloneDir)
	if got := DefaultBaseline(cloneDir); got != "origin/develop" {
		t.Fatalf("cloned repo: got %q, want origin/develop", got)
	}
}

func TestTaskArchives_IF_007(t *testing.T) {
	if _, err := TaskArchivePaths(nil, "HEAD"); !errors.Is(err, ErrNotRepo) {
		t.Fatal(err)
	}
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := TaskArchivePaths(r, "HEAD"); !errors.Is(err, ErrNoCommits) {
		t.Fatal(err)
	}
	git(t, dir, "commit", "--allow-empty", "-m", "no archives")
	const first = "docs/tasks/archive/release-1.md"
	const second = "docs/tasks/archive/release-2.md"
	if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(first)), 0755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{first, "docs/tasks/archive/notes.md"} {
		if err := os.WriteFile(filepath.Join(dir, p), []byte("doc"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-m", "archive")
	git(t, dir, "mv", first, second)
	for rev, want := range map[string]string{"HEAD^": "", "HEAD": first, "": second} {
		paths, err := TaskArchivePaths(r, rev)
		if err != nil || (want == "" && len(paths) != 0) || (want != "" && (len(paths) != 1 || paths[0] != want)) {
			t.Fatal(rev, paths, err)
		}
	}
	if _, err := TaskArchivePaths(r, "missing"); err == nil {
		t.Fatal("unknown revision")
	}
}

func TestRepositoryProbe_IF_007(t *testing.T) {
	root := t.TempDir()
	git(t, root, "init", "-q")
	dir := filepath.Join(root, "nested")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.MergeBase("HEAD"); !errors.Is(err, ErrNoCommits) {
		t.Fatal(err)
	}
	git(t, root, "commit", "--allow-empty", "-qm", "first")
	if _, err = TaskArchivePaths(r, "HEAD^1"); !errors.Is(err, ErrNoCommits) {
		t.Errorf("root commit: %v", err)
	}
	git(t, root, "commit", "--allow-empty", "-qm", "second")
	shallow := t.TempDir()
	git(t, root, "clone", "-q", "--depth=1", "file://"+root, shallow)
	sr, err := Open(shallow)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = TaskArchivePaths(sr, "HEAD^1"); err == nil || errors.Is(err, ErrNoCommits) {
		t.Errorf("missing parent: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err = Open(dir); err == nil || errors.Is(err, ErrNotRepo) {
		t.Errorf("Git unavailable: %v", err)
	}
	if _, err = r.MergeBase("HEAD"); err == nil || errors.Is(err, ErrNoCommits) {
		t.Errorf("HEAD unavailable: %v", err)
	}
}

func TestNestedTasks_IF_007(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	project := filepath.Join(dir, "a[b]")
	for _, base := range []string{dir, project} {
		for _, p := range []string{"docs/tasks.md", "docs/tasks/archive/release-1.md"} {
			file := filepath.Join(base, p)
			if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(base), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "tasks")
	work := filepath.Join(t.TempDir(), "linked")
	git(t, dir, "worktree", "add", "-q", "--detach", work)
	for _, base := range []string{project, filepath.Join(work, "a[b]")} {
		r, err := Open(base)
		if err != nil {
			t.Fatal(err)
		}
		for _, rev := range []string{"HEAD", ""} {
			files, err := TaskFiles(r, base, rev)
			if err != nil || len(files) != 2 || string(files["docs/tasks.md"]) != project || string(files["docs/tasks/archive/release-1.md"]) != project {
				t.Fatalf("%s: %v %v", rev, files, err)
			}
		}
	}
}

func TestMountBoundaryNotRepo_IF_007(t *testing.T) {
	for _, msg := range []string{
		"fatal: not a git repository (or any of the parent directories): .git",
		"fatal: not a git repository (or any parent up to mount point /)\nStopping at filesystem boundary (GIT_DISCOVERY_ACROSS_FILESYSTEM not set).",
	} {
		if !isNotGitRepoMessage(msg) {
			t.Fatalf("应识别为非 Git 仓库提示：%q", msg)
		}
	}
	for _, msg := range []string{
		"fatal: dubious ownership in repository",
		"fatal: unable to read current working directory",
		"",
	} {
		if isNotGitRepoMessage(msg) {
			t.Fatalf("不应将真实异常误判为非 Git 仓库：%q", msg)
		}
	}
	broken := t.TempDir()
	if err := os.WriteFile(filepath.Join(broken, ".git"), []byte("gitdir: /nonexistent\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(broken); err == nil || errors.Is(err, ErrNotRepo) {
		t.Fatalf("损坏的 .git 必须保留失败而非返回 ErrNotRepo：%v", err)
	}
}
