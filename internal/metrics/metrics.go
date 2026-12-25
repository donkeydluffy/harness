// Package metrics 记录事件日志并据此计算规则统计与模块健康报告（MOD-19，FR-028、FR-032，ADR-024）。
package metrics

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// EventsFile 是事件日志相对项目根的路径；OldEventsFile 是轮转后的旧文件（formats.md 第 12 节）。
const (
	EventsFile    = ".harness/events.jsonl"
	OldEventsFile = ".harness/events.1.jsonl"
	MaxSize       = 10 << 20
)

// Event 是一次门禁、全量检查、提交前检查或批准完成的结果。
type Event struct {
	Denials   []Denial  `json:"denials,omitempty"`
	At        time.Time `json:"at"`
	Trigger   string    `json:"trigger"` // gate:<事件> / check / pre-commit / approve_complete
	Blocked   bool      `json:"blocked"`
	Rules     []string  `json:"rules,omitempty"`
	Files     []string  `json:"files,omitempty"`
	Millis    int64     `json:"millis"`
	Tasks     []string  `json:"tasks,omitempty"`
	Approved  int       `json:"approved,omitempty"`
	Skipped   int       `json:"skipped,omitempty"`
	Remaining int       `json:"remaining,omitempty"`
}

// Append 把事件追加为一行 JSON；文件超过 MaxSize 时先轮转为 OldEventsFile（只保留一份旧文件）。
// Tasks 为空时读取 docs/tasks.md 填入 InProgress 的任务。事件日志不提交：.harness/.gitignore 中没有它时补上一行。调用方忽略返回的错误，只输出警告（AC-028-2）。
//
// harness:IF-044
func Append(root string, e Event) error {
	e.Denials = cleanDenials(e)
	if len(e.Tasks) == 0 {
		e.Tasks = inProgress(root)
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	p := filepath.Join(root, filepath.FromSlash(EventsFile))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := ignore(filepath.Dir(p)); err != nil {
		return err
	}
	if st, err := os.Stat(p); err == nil && st.Size() >= MaxSize {
		if err := os.Rename(p, filepath.Join(root, filepath.FromSlash(OldEventsFile))); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Read 按时间顺序返回 since 之后的事件，含轮转的旧文件；文件不存在时返回空列表，无法解析的行跳过。
func Read(root string, since time.Time) ([]Event, error) {
	var out []Event
	for _, rel := range []string{OldEventsFile, EventsFile} {
		f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1024*1024), 1024*1024)
		for sc.Scan() {
			var e Event
			if json.Unmarshal(sc.Bytes(), &e) == nil && e.At.After(since) {
				e.Denials = cleanDenials(e)
				out = append(out, e)
			}
		}
		err = sc.Err()
		f.Close()
		if err != nil {
			return nil, err
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out, nil
}

var taskHeadRe = regexp.MustCompile(`^###\s+(T-\d+)\b`)

// inProgress 从 docs/tasks.md 取 Status 为 InProgress 的任务编号；只做行扫描，不依赖产物解析。
func inProgress(root string) []string {
	b, err := os.ReadFile(filepath.Join(root, "docs", "tasks.md"))
	if err != nil {
		return nil
	}
	var out []string
	cur := ""
	for _, line := range strings.Split(string(b), "\n") {
		if m := taskHeadRe.FindStringSubmatch(line); m != nil {
			cur = m[1]
			continue
		}
		if strings.HasPrefix(line, "#") {
			cur = ""
		}
		if cur != "" && strings.TrimSpace(line) == "- Status: InProgress" {
			out = append(out, cur)
		}
	}
	return out
}

const ignoreLine = "events*.jsonl"

// ignore 确保 dir/.gitignore 含事件日志的忽略规则，新建的文件也忽略它自身；init 生成的 .gitignore 早于事件日志，已有项目不必重新 init。
func ignore(dir string) error {
	p := filepath.Join(dir, ".gitignore")
	b, err := os.ReadFile(p)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == ignoreLine {
			return nil
		}
	}
	if len(b) == 0 {
		// 新建时同 init 模板一样忽略它自身，否则新克隆的仓库运行检查后出现未跟踪的 .harness/。
		b = []byte(".gitignore\n")
	}
	if len(b) > 0 && b[len(b)-1] != '\n' {
		b = append(b, '\n')
	}
	return os.WriteFile(p, append(b, ignoreLine+"\n"...), 0o644)
}
