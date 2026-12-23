// Package vcs 通过调用系统 git 访问提交范围、提交改动、指定版本的文件内容（MOD-07）。
package vcs

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// ErrNotRepo 表示目录不在 git 仓库中。
var ErrNotRepo = errors.New("不是 git 仓库")

// ErrNoCommits 表示仓库还没有任何提交，无从求合并基点（ADR-032）。
var ErrNoCommits = errors.New("仓库还没有提交")

// Repo 是 git 仓库的只读访问（IF-007）。
//
// harness:IF-007
type Repo interface {
	Root() string
	Commits(rangeSpec string) ([]Commit, error)
	Changes(c Commit) ([]FileChange, error)
	Staged() ([]FileChange, error)
	FileAt(rev, path string) ([]byte, error) // rev 为空表示暂存区
	CommitsTouching(paths []string, since string) (int, error)
	LastCommit(paths []string) (string, error)  // 最后一次改动 paths 的提交；没有时为空串（AC-030-4）
	MergeBase(ref string) (string, error)       // HEAD 与 ref 的合并基点（AC-022-3、AC-023-1）
	DiffFiles(rev string) ([]FileChange, error) // rev 与工作区之间改动的文件，含未提交与未跟踪的文件
}

// Commit 是一个提交。
type Commit struct {
	Hash, Message string
	Trailers      map[string][]string
}

// FileChange 是提交中一个文件的改动。Status 为 A、M、D、R 等。
type FileChange struct {
	Path           string
	Added, Deleted int
	Status         string
}

type repo struct{ root string }

// Open 打开 dir 所在的 git 仓库；非 git 仓库返回 ErrNotRepo（IF-007）。
func Open(dir string) (Repo, error) {
	out, err := run(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		// Git 的退出码 128 也可能是权限、对象库或配置错误。
		if strings.Contains(err.Error(), "fatal: not a git repository (or any of the parent directories)") && os.Getenv("GIT_DIR") == "" {
			abs, e := filepath.Abs(dir)
			if e != nil {
				return nil, e
			}
			abs, e = filepath.EvalSymlinks(abs)
			if e != nil {
				return nil, e
			}
			for {
				if _, e = os.Lstat(filepath.Join(abs, ".git")); !os.IsNotExist(e) {
					return nil, err
				}
				if filepath.Dir(abs) == abs {
					return nil, ErrNotRepo
				}
				abs = filepath.Dir(abs)
			}
		}
		return nil, fmt.Errorf("无法确认 Git 仓库，请检查 Git 安装、权限与工作目录：%w", err)
	}
	return &repo{root: strings.TrimSpace(string(out))}, nil
}

func run(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-c", "core.quotepath=off"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "LC_ALL=C")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s：%w：%s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func (r *repo) Root() string { return r.root }

func (r *repo) Commits(rangeSpec string) ([]Commit, error) {
	out, err := run(r.root, "log", "--reverse", "--format=%H%x00%B%x1e", rangeSpec)
	if err != nil {
		return nil, err
	}
	var cs []Commit
	for _, rec := range strings.Split(string(out), "\x1e") {
		rec = strings.TrimLeft(rec, "\n")
		hash, msg, ok := strings.Cut(rec, "\x00")
		if !ok {
			continue
		}
		msg = strings.TrimRight(msg, "\n")
		cs = append(cs, Commit{Hash: hash, Message: msg, Trailers: ParseTrailers(msg)})
	}
	return cs, nil
}

var trailerRe = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9-]*):\s*(.+)$`)

// ParseTrailers 解析提交信息最后一段中形如 "Key: value" 的尾注；最后一段必须全部是尾注行。
func ParseTrailers(msg string) map[string][]string {
	paras := strings.Split(strings.TrimSpace(strings.ReplaceAll(msg, "\r\n", "\n")), "\n\n")
	t := map[string][]string{}
	if len(paras) < 2 {
		return t
	}
	for _, l := range strings.Split(paras[len(paras)-1], "\n") {
		m := trailerRe.FindStringSubmatch(strings.TrimSpace(l))
		if m == nil {
			return map[string][]string{}
		}
		t[m[1]] = append(t[m[1]], strings.TrimSpace(m[2]))
	}
	return t
}

func (r *repo) Changes(c Commit) ([]FileChange, error) {
	return r.changes("diff-tree", "--root", "--no-commit-id", "-r", "-M", c.Hash)
}

func (r *repo) Staged() ([]FileChange, error) {
	return r.changes("diff", "--cached", "-M")
}

func (r *repo) changes(args ...string) ([]FileChange, error) {
	num, err := run(r.root, append(append([]string{}, args...), "--numstat")...)
	if err != nil {
		return nil, err
	}
	st, err := run(r.root, append(append([]string{}, args...), "--name-status")...)
	if err != nil {
		return nil, err
	}
	status := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(st)), "\n") {
		f := strings.Split(l, "\t")
		if len(f) >= 2 {
			status[f[len(f)-1]] = f[0][:1]
		}
	}
	var out []FileChange
	for _, l := range strings.Split(strings.TrimSpace(string(num)), "\n") {
		f := strings.Split(l, "\t")
		if len(f) < 3 {
			continue
		}
		path := f[len(f)-1]
		if i := strings.Index(path, " => "); i >= 0 { // 重命名 a => b 或 dir/{a => b}
			path = renamed(path)
		}
		a, _ := strconv.Atoi(f[0]) // 二进制文件为 "-"，计 0
		d, _ := strconv.Atoi(f[1])
		out = append(out, FileChange{Path: path, Added: a, Deleted: d, Status: status[path]})
	}
	return out, nil
}

func renamed(p string) string {
	if i, j := strings.Index(p, "{"), strings.Index(p, "}"); i >= 0 && j > i {
		if _, to, ok := strings.Cut(p[i+1:j], " => "); ok {
			res := strings.ReplaceAll(p[:i]+to+p[j+1:], "//", "/")
			return strings.TrimPrefix(res, "/")
		}
	}
	_, to, _ := strings.Cut(p, " => ")
	return to
}

func (r *repo) FileAt(rev, path string) ([]byte, error) {
	return run(r.root, "show", rev+":"+path)
}

func (r *repo) CommitsTouching(paths []string, since string) (int, error) {
	out, err := run(r.root, append([]string{"rev-list", "--count", since + "..HEAD", "--"}, paths...)...)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(out)))
}

func (r *repo) LastCommit(paths []string) (string, error) {
	out, err := run(r.root, append([]string{"log", "-1", "--format=%H", "--"}, paths...)...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (r *repo) unborn() bool {
	ref, err := run(r.root, "symbolic-ref", "-q", "HEAD")
	if err != nil {
		return false
	}
	_, err = run(r.root, "show-ref", "--verify", "--quiet", strings.TrimSpace(string(ref)))
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() == 1
}

func (r *repo) MergeBase(ref string) (string, error) {
	if _, err := run(r.root, "rev-parse", "--verify", "-q", "HEAD"); err != nil {
		if r.unborn() {
			return "", ErrNoCommits
		}
		return "", err
	}
	out, err := run(r.root, "merge-base", "HEAD", ref)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// DefaultBaseline 返回 init 写入项目配置的 baseline（AC-060-2，ADR-032）：有 origin 远端时为 origin/<远端默认分支>，
// 取不到默认分支时为 origin/main；没有远端时为本地当前分支名（尚无提交也能取到），取不到时依次用 git 配置的
// init.defaultBranch 与 main。dir 不是 git 仓库时返回 origin/main。
//
// harness:IF-060
func DefaultBaseline(dir string) string {
	out, err := run(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "origin/main"
	}
	root := strings.TrimSpace(string(out))
	if _, err := run(root, "remote", "get-url", "origin"); err == nil {
		if ref, err := run(root, "symbolic-ref", "refs/remotes/origin/HEAD"); err == nil {
			if branch, ok := strings.CutPrefix(strings.TrimSpace(string(ref)), "refs/remotes/origin/"); ok && branch != "" {
				return "origin/" + branch
			}
		}
		return "origin/main"
	}
	if ref, err := run(root, "symbolic-ref", "--short", "HEAD"); err == nil {
		if branch := strings.TrimSpace(string(ref)); branch != "" {
			return branch
		}
	}
	if cfg, err := run(root, "config", "init.defaultBranch"); err == nil {
		if branch := strings.TrimSpace(string(cfg)); branch != "" {
			return branch
		}
	}
	return "main"
}

// DiffFiles 返回 rev 与工作区（含暂存区）之间改动的文件；未跟踪的文件按新增计，行数为文件行数。
func (r *repo) DiffFiles(rev string) ([]FileChange, error) {
	out, err := r.changes("diff", "-M", rev)
	if err != nil {
		return nil, err
	}
	untracked, err := run(r.root, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	for _, p := range strings.Split(string(untracked), "\x00") {
		if p == "" {
			continue
		}
		b, _ := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(p)))
		out = append(out, FileChange{Path: p, Added: bytes.Count(b, []byte("\n")), Status: "A"})
	}
	return out, nil
}

// RecentHistory 通过单次 git log -n <limit> --numstat 批量读取最近 limit 条提交历史（IF-070）。
func (r *repo) RecentHistory(limit int) ([]CommitEntry, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("提交窗口 limit 必须大于 0，实际为 %d", limit)
	}
	out, err := run(r.root, "log", "-n", strconv.Itoa(limit), "--numstat", "-M", "--format=%x1e%H%x00%aE%x00%aN%x00%B%x1f")
	if err != nil {
		if _, headErr := run(r.root, "rev-parse", "--verify", "-q", "HEAD"); headErr != nil && r.unborn() {
			return nil, ErrNoCommits
		}
		return nil, err
	}
	return parseHistoryOutput(out), nil
}
