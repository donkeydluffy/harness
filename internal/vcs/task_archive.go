package vcs

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

// TaskArchivePaths 仅枚举指定树或暂存区中的任务归档，不读取工作目录。
func TaskArchivePaths(r Repo, rev string) ([]string, error) {
	if r == nil {
		return nil, ErrNotRepo
	}
	const dir = "docs/tasks/archive/"
	args := []string{"ls-files", "--cached", "-z", "--", dir}
	if rev != "" {
		if strings.HasPrefix(rev, "-") {
			return nil, fmt.Errorf("无效版本 %q", rev)
		}
		args = []string{"ls-tree", "-rz", "--name-only", rev, "--", dir}
	}
	data, err := run(r.Root(), args...)
	if err != nil {
		if rev == "HEAD" {
			if _, e := r.MergeBase("HEAD"); errors.Is(e, ErrNoCommits) {
				return nil, e
			}
		}
		return nil, err
	}
	var paths []string
	for _, p := range strings.Split(string(data), "\x00") {
		if ok, _ := path.Match(dir+"release-*.md", p); ok {
			paths = append(paths, p)
		}
	}
	return paths, nil
}
