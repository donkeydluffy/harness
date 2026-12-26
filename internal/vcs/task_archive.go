package vcs

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

func TaskArchivePaths(r Repo, rev string) ([]string, error) { return taskList(r, rev, "") }
func taskList(r Repo, rev, prefix string) ([]string, error) {
	if r == nil {
		return nil, ErrNotRepo
	}
	if strings.HasPrefix(rev, "-") {
		return nil, fmt.Errorf("无效版本 %q", rev)
	}
	dir := path.Join(prefix, "docs/tasks/archive") + "/"
	active := path.Join(prefix, "docs/tasks.md")
	args := []string{"--literal-pathspecs"}
	if rev == "" {
		args = append(args, "ls-files", "--cached", "-z")
	} else {
		args = append(args, "ls-tree", "-rz", "--name-only", rev)
	}
	args = append(args, "--", dir)
	if prefix != "" {
		args = append(args, active)
	}
	names, e := repo{r.Root()}.output(args...)
	if e != nil {
		if parent, ok := strings.CutSuffix(rev, "^1"); ok {
			commit, err := repo{r.Root()}.output("cat-file", "commit", parent)
			if h, _, ok := strings.Cut(string(commit), "\n\n"); err == nil && ok && !strings.Contains(h, "\nparent ") {
				return nil, ErrNoCommits
			}
		}
		if rev == "HEAD" {
			if _, err := r.MergeBase(rev); errors.Is(err, ErrNoCommits) {
				return nil, err
			}
		}
		return nil, e
	}
	var list []string
	for file := range strings.SplitSeq(string(names), "\x00") {
		leaf, inside := strings.CutPrefix(file, dir)
		match, _ := path.Match("release-*.md", leaf)
		if file == active || inside && match {
			list = append(list, file)
		}
	}
	return list, nil
}
func TaskFiles(r Repo, root, rev string) (map[string][]byte, error) {
	if r == nil {
		return nil, ErrNotRepo
	}
	location, e := filepath.Abs(root)
	if e != nil {
		return nil, e
	}
	location, e = filepath.EvalSymlinks(location)
	if e != nil {
		return nil, e
	}
	base, e := filepath.EvalSymlinks(r.Root())
	if e != nil {
		return nil, e
	}
	rel, e := filepath.Rel(base, location)
	if e != nil || !filepath.IsLocal(rel) {
		return nil, fmt.Errorf("项目目录不在 Git 仓库内：%s", root)
	}
	rel = filepath.ToSlash(rel)
	names, e := taskList(r, rev, rel)
	if e != nil {
		return nil, e
	}
	result := make(map[string][]byte, len(names))
	for _, name := range names {
		data, err := r.FileAt(rev, name)
		if err != nil {
			return nil, fmt.Errorf("读取 %s:%s 失败：%w", rev, name, err)
		}
		local := strings.TrimPrefix(name, rel+"/")
		if _, exists := result[local]; exists {
			return nil, fmt.Errorf("任务文件尚有合并冲突：%s", name)
		}
		result[local] = data
	}
	return result, nil
}
