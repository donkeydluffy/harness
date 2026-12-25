package metrics

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const tasks = "# 任务\n\n### T-001 a\n- Status: Done\n\n### T-002 b\n- Status: InProgress\n- Covers: FR-001\n\n### T-003 c\n- Status: Todo\n"

func project(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
	os.WriteFile(filepath.Join(dir, "docs/tasks.md"), []byte(tasks), 0o644)
	return dir
}

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func TestEvents_IF_044(t *testing.T) {
	dir := project(t)
	if es, err := Read(dir, time.Time{}); err != nil || len(es) != 0 {
		t.Fatalf("文件不存在时应返回空列表：%v %v", es, err)
	}
	Append(dir, Event{At: t0, Trigger: "check"})
	Append(dir, Event{At: t0.Add(time.Hour), Trigger: "pre-commit", Tasks: []string{"T-009"}})
	es, err := Read(dir, t0.Add(time.Minute))
	if err != nil || len(es) != 1 || es[0].Trigger != "pre-commit" || strings.Join(es[0].Tasks, ",") != "T-009" {
		t.Fatalf("应只返回 since 之后的事件，Tasks 不被覆盖：%+v %v", es, err)
	}
	all, _ := Read(dir, time.Time{})
	if len(all) != 2 || strings.Join(all[0].Tasks, ",") != "T-002" {
		t.Fatalf("Tasks 为空时应填入 InProgress 的任务：%+v", all)
	}
}

func TestAppend_AC_028_2_N1(t *testing.T) {
	dir := project(t)
	err := Append(dir, Event{At: t0, Trigger: "gate:PreToolUse", Blocked: true, Rules: []string{"task.07"}, Files: []string{"docs/tasks.md"}, Millis: 42})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, EventsFile))
	line := string(b)
	for _, want := range []string{`"trigger":"gate:PreToolUse"`, `"blocked":true`, `"rules":["task.07"]`, `"millis":42`, `"tasks":["T-002"]`, `"at":"2026-12-01T10:00:00Z"`} {
		if !strings.Contains(line, want) {
			t.Fatalf("事件缺少 %s：%s", want, line)
		}
	}
	if strings.Count(line, "\n") != 1 {
		t.Fatalf("应追加一行：%q", line)
	}
}

func TestAppend_AC_028_2_E1(t *testing.T) {
	dir := project(t)
	os.WriteFile(filepath.Join(dir, ".harness"), []byte("不是目录"), 0o644)
	if err := Append(dir, Event{At: t0, Trigger: "check"}); err == nil {
		t.Fatal(".harness 不可写时应返回错误，由调用方输出警告")
	}
}

func TestAppend_AC_028_2_B1(t *testing.T) {
	dir := project(t)
	os.MkdirAll(filepath.Join(dir, ".harness"), 0o755)
	big := strings.Repeat(`{"at":"2026-11-01T00:00:00Z","trigger":"check"}`+"\n", MaxSize/40)
	os.WriteFile(filepath.Join(dir, EventsFile), []byte(big), 0o644)
	os.WriteFile(filepath.Join(dir, OldEventsFile), []byte("更早的旧文件\n"), 0o644)
	if err := Append(dir, Event{At: t0, Trigger: "check"}); err != nil {
		t.Fatal(err)
	}
	cur, _ := os.ReadFile(filepath.Join(dir, EventsFile))
	old, _ := os.ReadFile(filepath.Join(dir, OldEventsFile))
	if strings.Count(string(cur), "\n") != 1 || string(old) != big {
		t.Fatalf("应轮转：新文件 %d 字节，旧文件 %d 字节", len(cur), len(old))
	}
	es, err := Read(dir, time.Time{})
	if err != nil || len(es) != MaxSize/40+1 || !es[len(es)-1].At.Equal(t0) {
		t.Fatalf("Read 应含轮转的旧文件并按时间排序：%d %v", len(es), err)
	}
}

func TestAppend_GitIgnore_IF_044(t *testing.T) {
	dir := project(t)
	os.MkdirAll(filepath.Join(dir, ".harness"), 0o755)
	os.WriteFile(filepath.Join(dir, ".harness/.gitignore"), []byte("snap/\nsession/\n.gitignore\n"), 0o644)
	Append(dir, Event{At: t0, Trigger: "check"})
	Append(dir, Event{At: t0, Trigger: "check"})
	b, _ := os.ReadFile(filepath.Join(dir, ".harness/.gitignore"))
	if string(b) != "snap/\nsession/\n.gitignore\nevents*.jsonl\n" {
		t.Fatalf("应只补一次事件日志的忽略规则：%q", b)
	}
	dir2 := project(t)
	Append(dir2, Event{At: t0, Trigger: "check"})
	if b, _ := os.ReadFile(filepath.Join(dir2, ".harness/.gitignore")); string(b) != ".gitignore\nevents*.jsonl\n" {
		t.Fatalf("没有 .gitignore 时应新建并忽略它自身：%q", b)
	}
}

func TestAppend_ApproveComplete_IF_044(t *testing.T) {
	dir := project(t)
	if err := Append(dir, Event{At: t0, Trigger: "approve_complete", Approved: 3, Skipped: 1, Remaining: 2}); err != nil {
		t.Fatal(err)
	}
	es, err := Read(dir, time.Time{})
	if err != nil || len(es) != 1 {
		t.Fatalf("读取 approve_complete 事件失败：%v %+v", err, es)
	}
	if es[0].Trigger != "approve_complete" || es[0].Approved != 3 || es[0].Skipped != 1 || es[0].Remaining != 2 {
		t.Fatalf("approve_complete 计数字段异常：%+v", es[0])
	}
}

func TestDenialRoundTrip_IF_044(t *testing.T) {
	dir := project(t)
	const raw = `{"at":"2026-12-25T01:00:00Z","trigger":"check","blocked":true,"rules":["lint.01","task.08"],"files":["a.go","docs/tasks.md"],"denials":[{"rule":"lint.01","cause":"lint_stale","target":"a.go"},{"rule":"task.08","cause":"task_linked","target":"docs/tasks.md","task":"T-002"}]}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if err := Append(dir, ev); err != nil {
		t.Fatal(err)
	}
	b, e := os.ReadFile(filepath.Join(dir, EventsFile))
	if e != nil || !strings.Contains(string(b), `"cause":"task_linked","task":"T-002","target":"docs/tasks.md"`) {
		t.Fatal(e, string(b))
	}
}

func TestDenialBoundary_IF_044(t *testing.T) {
	dir := project(t)
	secret := "private-sentinel"
	d := Denial{Rule: "gate.write", Target: "../" + secret, Task: secret, Cause: secret, ScopeMatch: secret, Approval: secret}
	ev := Event{At: t0, Blocked: true, Rules: []string{d.Rule}, Denials: []Denial{d, d, {Rule: secret}}}
	if e := Append(dir, ev); e != nil {
		t.Fatal(e)
	}
	ev.Blocked = false
	if e := Append(dir, ev); e != nil {
		t.Fatal(e)
	}
	old := Event{At: t0, Blocked: true, Rules: []string{"task.08", "lint.01"}, Files: []string{"one", "two"}}
	if e := Append(dir, old); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dir, EventsFile))
	if e != nil || strings.Contains(string(b), secret) {
		t.Fatal(e)
	}
	got, e := Read(dir, time.Time{})
	if e != nil || len(got) != 3 || len(got[0].Denials) != 1 || got[0].Denials[0].Cause != "unknown" || len(got[1].Denials)+len(got[2].Denials) != 0 {
		t.Fatal(e, got)
	}
}
