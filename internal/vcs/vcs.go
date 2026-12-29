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

var (
	ErrNotRepo   = errors.New("不是 git 仓库")
	ErrNoCommits = errors.New("仓库还没有提交")
	trailer      = regexp.MustCompile(`^([a-zA-Z][-a-zA-Z0-9]*):\s*(.+)$`)
)

type Commit struct {
	Hash, Message string
	Trailers      map[string][]string
}
type FileChange struct {
	Path           string
	Added, Deleted int
	Status         string
}

// harness:IF-007
type Repo interface {
	Root() string
	Commits(rangeSpec string) ([]Commit, error)
	Changes(c Commit) ([]FileChange, error)
	Staged() ([]FileChange, error)
	FileAt(rev, path string) ([]byte, error)
	CommitsTouching(paths []string, since string) (int, error)
	LastCommit(paths []string) (string, error)
	MergeBase(ref string) (string, error)
	DiffFiles(rev string) ([]FileChange, error)
}

type repo struct{ root string }

func (r *repo) Root() string { return r.root }
func (r repo) output(args ...string) ([]byte, error) {
	proc := exec.Command("git", append([]string{"-c", "core.quotepath=off"}, args...)...)
	proc.Dir = r.root
	proc.Env = append(proc.Environ(), "LC_ALL=C")
	var log bytes.Buffer
	proc.Stderr = &log
	data, e := proc.Output()
	if e == nil {
		return data, nil
	}
	return nil, fmt.Errorf("git %s：%w：%s", strings.Join(args, " "), e, strings.TrimSpace(log.String()))
}
func (r *repo) query(args ...string) (string, error) {
	b, e := r.output(args...)
	return strings.TrimSpace(string(b)), e
}
func isNotGitRepoMessage(msg string) bool {
	return strings.Contains(msg, "fatal: not a git repository (or any of the parent directories)") ||
		strings.Contains(msg, "fatal: not a git repository (or any parent up to mount point ")
}

func Open(dir string) (Repo, error) {
	root, failure := (&repo{dir}).query("rev-parse", "--show-toplevel")
	if failure == nil {
		return &repo{root}, nil
	}
	if os.Getenv("GIT_DIR") != "" || !isNotGitRepoMessage(failure.Error()) {
		return nil, fmt.Errorf("无法确认 Git 仓库，请检查 Git 安装、权限与工作目录：%w", failure)
	}
	here, e := filepath.Abs(dir)
	if e != nil {
		return nil, e
	}
	here, e = filepath.EvalSymlinks(here)
	if e != nil {
		return nil, e
	}
	for ; ; here = filepath.Dir(here) {
		if _, e = os.Lstat(filepath.Join(here, ".git")); !os.IsNotExist(e) {
			return nil, failure
		}
		if here == filepath.Dir(here) {
			return nil, ErrNotRepo
		}
	}
}

// harness:IF-060
func DefaultBaseline(dir string) string {
	const fallback = "origin/main"
	r := &repo{dir}
	top, e := r.query("rev-parse", "--show-toplevel")
	if e != nil {
		return fallback
	}
	r.root = top
	if _, e = r.query("remote", "get-url", "origin"); e == nil {
		head, _ := r.query("symbolic-ref", "refs/remotes/origin/HEAD")
		if branch, ok := strings.CutPrefix(head, "refs/remotes/origin/"); ok && branch != "" {
			return "origin/" + branch
		}
		return fallback
	}
	for _, args := range [][]string{{"symbolic-ref", "--short", "HEAD"}, {"config", "init.defaultBranch"}} {
		if branch, _ := r.query(args...); branch != "" {
			return branch
		}
	}
	return "main"
}
func (r *repo) headError() error {
	_, failure := r.query("rev-parse", "--verify", "-q", "HEAD")
	if failure != nil {
		if ref, e := r.query("symbolic-ref", "-q", "HEAD"); e == nil {
			_, e = r.query("show-ref", "--verify", "--quiet", ref)
			var status *exec.ExitError
			if errors.As(e, &status) && status.ExitCode() == 1 {
				return ErrNoCommits
			}
		}
	}
	return failure
}
func (r *repo) MergeBase(ref string) (string, error) {
	if failure := r.headError(); failure != nil {
		return "", failure
	}
	return r.query("merge-base", "HEAD", ref)
}
func (r *repo) FileAt(rev, path string) ([]byte, error) { return r.output("show", rev+":"+path) }
func (r *repo) LastCommit(paths []string) (string, error) {
	return r.query(append([]string{"log", "-1", "--format=%H", "--"}, paths...)...)
}
func (r *repo) CommitsTouching(paths []string, since string) (int, error) {
	total, e := r.query(append([]string{"rev-list", "--count", since + "..HEAD", "--"}, paths...)...)
	if e != nil {
		return 0, e
	}
	return strconv.Atoi(total)
}
func ParseTrailers(msg string) map[string][]string {
	blocks := strings.Split(strings.TrimSpace(strings.ReplaceAll(msg, "\r\n", "\n")), "\n\n")
	result := make(map[string][]string)
	if len(blocks) > 1 {
		for row := range strings.SplitSeq(blocks[len(blocks)-1], "\n") {
			parts := trailer.FindStringSubmatch(strings.TrimSpace(row))
			if parts == nil {
				return map[string][]string{}
			}
			key := parts[1]
			result[key] = append(result[key], strings.TrimSpace(parts[2]))
		}
	}
	return result
}
func (r *repo) Commits(rangeSpec string) ([]Commit, error) {
	var list []Commit
	b, err := r.output("log", "--reverse", "--format=%H%x00%B%x1e", rangeSpec)
	for chunk := range strings.SplitSeq(string(b), "\x1e") {
		if id, body, ok := strings.Cut(chunk, "\x00"); ok {
			body = strings.TrimRight(body, "\n")
			list = append(list, Commit{strings.TrimLeft(id, "\n"), body, ParseTrailers(body)})
		}
	}
	return list, err
}
func renamed(p string) string {
	rest, right, close := strings.Cut(p, "}")
	left, mid, open := strings.Cut(rest, "{")
	if _, newName, ok := strings.Cut(mid, " => "); open && close && ok {
		return strings.TrimPrefix(strings.ReplaceAll(left+newName+right, "//", "/"), "/")
	}
	_, dest, _ := strings.Cut(p, " => ")
	return dest
}
func stats(raw string, status map[string]string) (list []FileChange) {
	for row := range strings.SplitSeq(raw, "\n") {
		cols := strings.Split(strings.TrimRight(row, "\r"), "\t")
		if len(cols) < 3 {
			continue
		}
		file := cols[len(cols)-1]
		if strings.Contains(file, " => ") {
			file = renamed(file)
		}
		add, _ := strconv.Atoi(cols[0])
		del, _ := strconv.Atoi(cols[1])
		list = append(list, FileChange{file, add, del, status[file]})
	}
	return
}
func (r *repo) diff(args ...string) ([]FileChange, error) {
	sizes, e := r.query(append(args, "--numstat")...)
	if e != nil {
		return nil, e
	}
	names, e := r.query(append(args, "--name-status")...)
	if e != nil {
		return nil, e
	}
	kinds := map[string]string{}
	for line := range strings.SplitSeq(names, "\n") {
		if j := strings.LastIndexByte(line, '\t'); j > 0 {
			kinds[line[j+1:]] = line[:1]
		}
	}
	return stats(sizes, kinds), nil
}
func (r *repo) Changes(c Commit) ([]FileChange, error) {
	return r.diff("diff-tree", "--root", "--no-commit-id", "-r", "-M", c.Hash)
}
func (r *repo) Staged() ([]FileChange, error) { return r.diff("diff", "--cached", "-M") }
func (r *repo) DiffFiles(rev string) ([]FileChange, error) {
	files, e := r.diff("diff", "-M", rev)
	if e != nil {
		return nil, e
	}
	raw, e := r.output("ls-files", "--others", "--exclude-standard", "-z")
	if e != nil {
		return nil, e
	}
	for name := range strings.SplitSeq(string(raw), "\x00") {
		if name != "" {
			contents, _ := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(name)))
			files = append(files, FileChange{Path: name, Status: "A", Added: bytes.Count(contents, []byte{10})})
		}
	}
	return files, nil
}
