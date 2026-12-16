package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/model"
)

// LockTextsFile 是锁文件 v3 的受保护已批正文压缩快照路径（相对项目根，ADR-047）。
const LockTextsFile = lock.TextStoreFile

// TaskArchiveGlob 是只读历史任务归档文件的匹配模式（相对项目根，ADR-047）。
const TaskArchiveGlob = "docs/tasks/archive/release-*.md"

// ArchivedTask 记录归档目录中已归档任务的轻量索引，供唯一性校验与演进统计复用而不载入活跃批准单位。
type ArchivedTask struct {
	ID     string
	Kind   string
	Covers []string
	File   string
}

func loadArchivedTasks(root string) (map[string]ArchivedTask, error) {
	out := map[string]ArchivedTask{}
	matches, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(TaskArchiveGlob)))
	sort.Strings(matches)
	for _, m := range matches {
		rel, err := filepath.Rel(root, m)
		if err != nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		src, err := os.ReadFile(m)
		if err != nil {
			return nil, fmt.Errorf("读取归档任务 %s：%w", rel, err)
		}
		d, _ := model.ParseMarkdown(rel, src)
		for _, e := range d.Entities {
			if e.Kind != "T" || e.ID == "" {
				continue
			}
			if _, exists := out[e.ID]; exists {
				continue
			}
			out[e.ID] = ArchivedTask{
				ID:     e.ID,
				Kind:   e.Fields["Kind"],
				Covers: e.List("Covers"),
				File:   rel,
			}
		}
	}
	return out, nil
}
