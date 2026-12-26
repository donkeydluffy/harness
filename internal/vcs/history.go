package vcs

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type CommitEntry struct {
	Hash, Author, Message string
	Trailers              map[string][]string
	Changes               []FileChange
}
type HistoryReader interface {
	RecentHistory(limit int) ([]CommitEntry, error)
}

func window(n int) error { return fmt.Errorf("提交窗口 limit 必须大于 0，实际为 %d", n) }

// harness:IF-070
func RecentHistory(r Repo, limit int) ([]CommitEntry, error) {
	switch reader, ok := r.(HistoryReader); {
	case r == nil:
		return nil, errors.New("仓库实例不能为空")
	case limit < 1:
		return nil, window(limit)
	case ok:
		return reader.RecentHistory(limit)
	default:
		return nil, errors.New("当前仓库实现不支持批量历史读取（未实现 HistoryReader）")
	}
}
func (r *repo) RecentHistory(limit int) ([]CommitEntry, error) {
	if limit < 1 {
		return nil, window(limit)
	}
	data, e := r.output("log", "-n", strconv.Itoa(limit), "--numstat", "-M", "--format=%x1e%H%x00%aE%x00%aN%x00%B%x1f")
	if e != nil {
		if r.headError() == ErrNoCommits {
			return nil, ErrNoCommits
		}
		return nil, e
	}
	var history []CommitEntry
	for chunk := range strings.SplitSeq(string(data), "\x1e") {
		head, lines, ok := strings.Cut(chunk, "\x1f")
		fields := strings.SplitN(head, "\x00", 4)
		if !ok || len(fields) != 4 || strings.TrimSpace(fields[0]) == "" {
			continue
		}
		who := strings.TrimSpace(fields[1])
		if who == "" {
			who = strings.TrimSpace(fields[2])
		}
		body := strings.TrimRight(fields[3], "\r\n")
		history = append(history, CommitEntry{strings.TrimSpace(fields[0]), strings.ToLower(who), body, ParseTrailers(body), stats(lines, nil)})
	}
	return history, nil
}
