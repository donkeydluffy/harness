package vcs

import (
	"fmt"
	"strconv"
	"strings"
)

// CommitEntry 表示滑动窗口历史中的单条提交记录（IF-070，ADR-045）。
type CommitEntry struct {
	Hash     string
	Author   string // 规范化提交作者标识（邮箱优先，缺失时回退作者名）
	Message  string
	Trailers map[string][]string
	Changes  []FileChange
}

// HistoryReader 是 Repo 的可选扩展接口：单次调用 git log -n <limit> --numstat 批量返回最近 limit 条提交的
// 作者、尾注与文件增删行数，避免逐提交派生 git 进程导致的性能退化（NFR-003）。
type HistoryReader interface {
	RecentHistory(limit int) ([]CommitEntry, error)
}

// RecentHistory 从 Repo 读取最近 limit 条提交历史；若 r 实现 HistoryReader 则走批量路径，
// 否则返回错误；仓库尚无提交时返回 ErrNoCommits，limit <= 0 时返回参数错误。
//
// harness:IF-070
func RecentHistory(r Repo, limit int) ([]CommitEntry, error) {
	if r == nil {
		return nil, fmt.Errorf("仓库实例不能为空")
	}
	if limit <= 0 {
		return nil, fmt.Errorf("提交窗口 limit 必须大于 0，实际为 %d", limit)
	}
	hr, ok := r.(HistoryReader)
	if !ok {
		return nil, fmt.Errorf("当前仓库实现不支持批量历史读取（未实现 HistoryReader）")
	}
	return hr.RecentHistory(limit)
}

func normalizeAuthor(email, name string) string {
	if e := strings.ToLower(strings.TrimSpace(email)); e != "" {
		return e
	}
	return strings.ToLower(strings.TrimSpace(name))
}

func parseHistoryOutput(out []byte) []CommitEntry {
	var entries []CommitEntry
	for _, rec := range strings.Split(string(out), "\x1e") {
		header, statBlock, ok := strings.Cut(rec, "\x1f")
		if !ok {
			continue
		}
		parts := strings.SplitN(header, "\x00", 4)
		if len(parts) != 4 {
			continue
		}
		hash := strings.TrimSpace(parts[0])
		if hash == "" {
			continue
		}
		msg := strings.TrimRight(parts[3], "\r\n")
		entries = append(entries, CommitEntry{
			Hash:     hash,
			Author:   normalizeAuthor(parts[1], parts[2]),
			Message:  msg,
			Trailers: ParseTrailers(msg),
			Changes:  parseNumstat(statBlock),
		})
	}
	return entries
}

func parseNumstat(block string) []FileChange {
	var out []FileChange
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 3 {
			continue
		}
		path := f[len(f)-1]
		if strings.Contains(path, " => ") {
			path = renamed(path)
		}
		a, _ := strconv.Atoi(f[0])
		d, _ := strconv.Atoi(f[1])
		out = append(out, FileChange{Path: path, Added: a, Deleted: d})
	}
	return out
}
