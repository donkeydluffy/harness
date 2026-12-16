package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ArchiveOptions 控制历史任务与进度归档行为（IF-075，ADR-047）。
type ArchiveOptions struct {
	Release  int
	OnlyDone bool
	DryRun   bool
}

// ArchiveResult 描述归档结果或 DryRun 预演结果（IF-075）。
type ArchiveResult struct {
	Release             int      `json:"release"`
	Tasks               []string `json:"tasks"`
	ProgressCount       int      `json:"progressCount"`
	TaskArchiveFile     string   `json:"taskArchiveFile,omitempty"`
	ProgressArchiveFile string   `json:"progressArchiveFile,omitempty"`
}

var (
	releaseHeadingRe = regexp.MustCompile(`^##\s+Release\s+(\d+)\b`)
	progressEntryRe  = regexp.MustCompile(`^###\s+\d{4}-\d{2}-\d{2}\s+(T-\d+)\b`)
)

type taskBlock struct {
	id       string
	status   string
	startLn  int // 1-based inclusive
	endLn    int // 1-based inclusive
	raw      string
	maxRel   int
	hasRange bool
}

// Archive 筛选目标 Release 范围内已 Done 且覆盖需求版本不大于 Release 的任务及其进度条目，
// 迁入 docs/tasks/archive/release-<R>.md 与 docs/progress/archive/release-<R>.md，
// 并升级写出 version: 3 锁文件与裁剪后的正文快照（IF-075，AC-075-1、AC-075-2）。
//
// harness:IF-075
func Archive(root string, opt ArchiveOptions) (ArchiveResult, error) {
	if opt.Release <= 0 {
		return ArchiveResult{}, fmt.Errorf("--release 须为正整数，实际为 %d", opt.Release)
	}
	s, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return ArchiveResult{}, err
	}
	res := ArchiveResult{Release: opt.Release, Tasks: []string{}}
	tasksDoc := s.Doc("docs/tasks.md")
	if tasksDoc == nil {
		return res, nil
	}

	reqRelease := buildReqReleaseMap(s)
	headingRel := map[int]int{}
	curRel := 0
	for i, line := range tasksDoc.Lines {
		if m := releaseHeadingRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			curRel, _ = strconv.Atoi(m[1])
		}
		headingRel[i+1] = curRel
	}

	var matched []taskBlock
	var unfinished []string
	for _, e := range tasksDoc.Entities {
		if e.Kind != "T" {
			continue
		}
		maxRel := maxCoverRelease(e.List("Covers"), reqRelease)
		if maxRel == 0 {
			maxRel = headingRel[e.Line]
		}
		if maxRel == 0 || maxRel > opt.Release {
			continue
		}
		st := strings.TrimSpace(e.Fields["Status"])
		if st != "Done" {
			unfinished = append(unfinished, fmt.Sprintf("%s(%s)", e.ID, st))
			continue
		}
		rawLines := strings.Split(strings.TrimRight(e.Raw, "\n"), "\n")
		matched = append(matched, taskBlock{
			id:       e.ID,
			status:   st,
			startLn:  e.Line,
			endLn:    e.Line + len(rawLines) - 1,
			raw:      strings.TrimRight(e.Raw, "\n"),
			maxRel:   maxRel,
			hasRange: true,
		})
	}
	if len(unfinished) > 0 && !opt.OnlyDone {
		return ArchiveResult{}, fmt.Errorf("Release <= %d 存在未完成任务：%s（如需仅归档已完成任务请加 --only-done）",
			opt.Release, strings.Join(unfinished, ", "))
	}
	if len(matched) == 0 {
		return res, nil
	}

	taskArchRel := fmt.Sprintf("docs/tasks/archive/release-%d.md", opt.Release)
	progArchRel := fmt.Sprintf("docs/progress/archive/release-%d.md", opt.Release)
	matchedSet := make(map[string]bool, len(matched))
	for _, tb := range matched {
		res.Tasks = append(res.Tasks, tb.id)
		matchedSet[tb.id] = true
	}
	res.TaskArchiveFile = taskArchRel

	progPath := filepath.Join(root, "docs", "progress.md")
	var remainingProg string
	var movedProg []string
	if progRaw, rerr := os.ReadFile(progPath); rerr == nil {
		remainingProg, movedProg = splitProgressEntries(string(progRaw), matchedSet)
		res.ProgressCount = len(movedProg)
		if res.ProgressCount > 0 {
			res.ProgressArchiveFile = progArchRel
		}
	}
	if opt.DryRun {
		return res, nil
	}

	// 1. 写入/追加任务归档文件并改写 docs/tasks.md
	taskArchPath := filepath.Join(root, filepath.FromSlash(taskArchRel))
	var taskBlocks []string
	removeLines := map[int]bool{}
	for _, tb := range matched {
		taskBlocks = append(taskBlocks, tb.raw)
		for ln := tb.startLn; ln <= tb.endLn; ln++ {
			removeLines[ln] = true
		}
	}
	if err := appendArchiveFile(taskArchPath, fmt.Sprintf("# 归档任务 Release %d\n\n- Status: Approved\n", opt.Release), taskBlocks); err != nil {
		return ArchiveResult{}, err
	}
	newTasks := removeLineSet(tasksDoc.Lines, removeLines)
	if err := os.WriteFile(filepath.Join(root, "docs", "tasks.md"), []byte(newTasks), 0o644); err != nil {
		return ArchiveResult{}, err
	}

	// 2. 写入/追加进度归档文件并改写 docs/progress.md
	if len(movedProg) > 0 {
		progArchPath := filepath.Join(root, filepath.FromSlash(progArchRel))
		if err := appendArchiveFile(progArchPath, fmt.Sprintf("# 归档进度 Release %d\n", opt.Release), movedProg); err != nil {
			return ArchiveResult{}, err
		}
		if err := os.WriteFile(progPath, []byte(remainingProg), 0o644); err != nil {
			return ArchiveResult{}, err
		}
	}

	// 3. 重新加载工作区，合并已有正文并经 WriteV3 裁剪已归档任务写出 v3 锁文件与正文快照（AC-075-2）
	s2, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return ArchiveResult{}, err
	}
	l := s2.Lock
	if !l.ByUnit() {
		migrate(s2, l)
	}
	l.Items = s2.LockItems()
	archived := make(map[string]bool, len(s2.ArchivedTasks)+len(matchedSet))
	for id := range s2.ArchivedTasks {
		archived[id] = true
	}
	for id := range matchedSet {
		archived[id] = true
	}
	if err := writeSlimLock(root, l, archived); err != nil {
		return ArchiveResult{}, err
	}
	return res, nil
}

func buildReqReleaseMap(s *workspace.Snapshot) map[string]int {
	out := map[string]int{}
	for _, d := range s.PRDDocs() {
		for _, e := range d.Entities {
			if e.Kind != "FR" && e.Kind != "NFR" {
				continue
			}
			rel, err := strconv.Atoi(strings.TrimSpace(e.Fields["Release"]))
			if err != nil || rel <= 0 {
				continue
			}
			out[e.ID] = rel
			for _, it := range e.Items {
				out[it.ID] = rel
				for _, c := range it.Children {
					out[c.ID] = rel
				}
			}
		}
	}
	return out
}

func maxCoverRelease(covers []string, reqRel map[string]int) int {
	maxR := 0
	for _, c := range covers {
		if r := reqRel[c]; r > maxR {
			maxR = r
		}
	}
	return maxR
}

func splitProgressEntries(content string, target map[string]bool) (remaining string, moved []string) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var keep []string
	inMoved := false
	var cur []string
	flushMoved := func() {
		if len(cur) > 0 {
			blk := strings.TrimRight(strings.Join(cur, "\n"), "\n")
			if blk != "" {
				moved = append(moved, blk)
			}
			cur = nil
		}
	}
	for _, line := range lines {
		if m := progressEntryRe.FindStringSubmatch(line); m != nil {
			flushMoved()
			if target[m[1]] {
				inMoved = true
				cur = []string{line}
				continue
			}
			inMoved = false
		} else if strings.HasPrefix(line, "## ") && inMoved {
			flushMoved()
			inMoved = false
		}
		if inMoved {
			cur = append(cur, line)
		} else {
			keep = append(keep, line)
		}
	}
	flushMoved()
	return collapseBlankLines(keep), moved
}

func appendArchiveFile(path, header string, blocks []string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	existing, err := os.ReadFile(path)
	var b strings.Builder
	if err == nil && strings.TrimSpace(string(existing)) != "" {
		b.WriteString(strings.TrimRight(string(existing), "\n"))
		b.WriteString("\n\n")
	} else {
		b.WriteString(strings.TrimRight(header, "\n"))
		b.WriteString("\n\n")
	}
	b.WriteString(strings.Join(blocks, "\n\n"))
	b.WriteString("\n")
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func removeLineSet(lines []string, remove map[int]bool) string {
	var keep []string
	for i, l := range lines {
		if !remove[i+1] {
			keep = append(keep, l)
		}
	}
	return collapseBlankLines(keep)
}

func collapseBlankLines(lines []string) string {
	var out []string
	blanks := 0
	for _, l := range lines {
		if strings.TrimSpace(l) == "" {
			blanks++
			if blanks > 2 {
				continue
			}
		} else {
			blanks = 0
		}
		out = append(out, l)
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
}

// writeSlimLock 合并既有压缩正文快照与内存正文、移除已归档单位，并通过 IF-074 WriteV3 写出 version: 3 锁文件。
func writeSlimLock(root string, l *lock.Lock, archived map[string]bool) error {
	lockPath := filepath.Join(root, lock.File)
	textPath := filepath.Join(root, filepath.FromSlash(lock.TextStoreFile))
	if l.Units == nil {
		l.Units = map[string]lock.UnitApproval{}
	}
	if existing, err := lock.ReadTexts(textPath); err == nil {
		for id, u := range l.Units {
			if u.Text == "" && existing[id] != "" {
				u.Text = existing[id]
				l.Units[id] = u
			}
		}
	}
	for id := range archived {
		delete(l.Units, id)
	}
	return l.WriteV3(lockPath, textPath, archived)
}
