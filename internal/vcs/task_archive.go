package vcs

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// TaskArchivePaths 仅枚举指定树或暂存区中的任务归档，不读取工作目录。
func TaskArchivePaths(r Repo, rev string) ([]string, error) {
	if r == nil {
		return nil, ErrNotRepo
	}
	return taskPaths(r, rev, ".", false)
}

func taskPaths(r Repo, rev, prefix string, active bool) ([]string, error) {
	dir := path.Join(prefix, "docs/tasks/archive") + "/"
	main := path.Join(prefix, "docs/tasks.md")
	args := []string{"ls-files", "--cached", "-z", "--", dir}
	if rev != "" {
		if strings.HasPrefix(rev, "-") {
			return nil, fmt.Errorf("无效版本 %q", rev)
		}
		args = []string{"ls-tree", "-rz", "--name-only", rev, "--", dir}
	}
	if active {
		args = append(args, main)
	}
	data, err := run(r.Root(), append([]string{"--literal-pathspecs"}, args...)...)
	if err != nil {
		if strings.HasSuffix(rev, "^1") {
			// 浅克隆也会把缺父对象显示成根，直接核对原始提交头。
			raw, e := run(r.Root(), "cat-file", "commit", strings.TrimSuffix(rev, "^1"))
			header, _, ok := bytes.Cut(raw, []byte("\n\n"))
			if e == nil && ok && !bytes.Contains(header, []byte("\nparent ")) {
				return nil, ErrNoCommits
			}
		}
		if rev == "HEAD" {
			if _, e := r.MergeBase("HEAD"); errors.Is(e, ErrNoCommits) {
				return nil, e
			}
		}
		return nil, err
	}
	var paths []string
	for _, p := range strings.Split(string(data), "\x00") {
		if ok, _ := path.Match("release-*.md", strings.TrimPrefix(p, dir)); (strings.HasPrefix(p, dir) && ok) || p == main {
			paths = append(paths, p)
		}
	}
	return paths, nil
}

// TaskFiles 按项目根枚举版本中的任务文件，区分文件不存在与读取失败。
func TaskFiles(r Repo, root, rev string) (map[string][]byte, error) {
	if r == nil {
		return nil, ErrNotRepo
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}
	top, err := filepath.EvalSymlinks(r.Root())
	if err != nil {
		return nil, err
	}
	prefix, err := filepath.Rel(top, real)
	if err != nil || !filepath.IsLocal(prefix) {
		return nil, fmt.Errorf("项目目录不在 Git 仓库内：%s", root)
	}
	paths, err := taskPaths(r, rev, filepath.ToSlash(prefix), true)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for _, p := range paths {
		b, e := r.FileAt(rev, p)
		if e != nil {
			return nil, fmt.Errorf("读取 %s:%s 失败：%w", rev, p, e)
		}
		key := strings.TrimPrefix(p, filepath.ToSlash(prefix)+"/")
		if _, ok := files[key]; ok {
			return nil, fmt.Errorf("任务文件尚有合并冲突：%s", p)
		}
		files[key] = b
	}
	return files, nil
}
