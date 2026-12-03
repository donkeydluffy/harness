package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type event struct {
	Trigger string
	Blocked bool
	Rules   []string
	Files   []string
	Millis  int64
	Tasks   []string
}

func readEvents(t *testing.T, dir string) []event {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, ".harness/events.jsonl"))
	if err != nil {
		t.Fatalf("事件日志不存在：%v", err)
	}
	var out []event
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var e event
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("事件不是 JSON：%s", line)
		}
		out = append(out, e)
	}
	return out
}

// ---- AC-028-2 事件日志 ----

func TestGate_AC_028_2_N1(t *testing.T) {
	dir := gateDir(t, true, taskDoc(task("T-001", "Todo", "FR-001", "MOD-01", "internal/api/**", "", "")))
	os.Remove(filepath.Join(dir, ".harness/events.jsonl"))
	wantDeny(t, hook(t, dir, "PreToolUse", editTool(dir, "internal/api/a.go", "package api", "package api // x")), "gate.write")
	es := readEvents(t, dir)
	e := es[len(es)-1]
	if e.Trigger != "gate:PreToolUse" || !e.Blocked || strings.Join(e.Rules, ",") != "gate.write" ||
		strings.Join(e.Files, ",") != "internal/api/a.go" || e.Millis < 0 {
		t.Fatalf("拦截事件应含触发场合、规则编号、文件与耗时：%+v", e)
	}
}

func TestCheck_AC_028_2_N1(t *testing.T) {
	dir := writeTree(t, map[string]string{"docs/PRD.md": strings.Replace(basePRD, "- Priority: P0\n", "", 1),
		"docs/tasks.md": taskDoc(task("T-001", "InProgress", "FR-001", "MOD-01", "internal/api/**", "", ""))})
	r := runHarness(t, dir, "check", "prd")
	pre := runHarness(t, dir, "check", "pre-commit")
	es := readEvents(t, dir)
	if len(es) != 2 || es[0].Trigger != "check" || es[1].Trigger != "pre-commit" {
		t.Fatalf("check 与 pre-commit 各追加一条：%+v", es)
	}
	if r.Code != 1 || !es[0].Blocked || !contains(es[0].Rules, "prd.02") || !contains(es[0].Files, "docs/PRD.md") {
		t.Fatalf("事件应记录违规的规则与文件：%d %+v\n%s", r.Code, es[0], r.Stdout)
	}
	if pre.Code != 1 || strings.Join(es[1].Tasks, ",") != "T-001" {
		t.Fatalf("事件应记录 InProgress 的任务：%+v", es[1])
	}
}

func TestCheck_AC_028_2_E1(t *testing.T) {
	dir := writeTree(t, map[string]string{"docs/PRD.md": basePRD})
	want := runHarness(t, dir, "check", "prd")
	dir2 := writeTree(t, map[string]string{"docs/PRD.md": basePRD, ".harness": "不是目录"})
	got := runHarness(t, dir2, "check", "prd")
	if got.Code != want.Code || got.Stdout != want.Stdout {
		t.Fatalf("事件日志写入失败不应改变检查结果：\n%d %s\n---\n%d %s", want.Code, want.Stdout, got.Code, got.Stdout)
	}
	if !strings.Contains(got.Stderr, "事件日志") || strings.Count(strings.TrimSpace(got.Stderr), "\n") != 0 {
		t.Fatalf("应在标准错误输出一行警告：%q", got.Stderr)
	}
}

func contains(list []string, x string) bool {
	for _, v := range list {
		if v == x {
			return true
		}
	}
	return false
}

func TestCheck_AC_028_2_B1(t *testing.T) {
	dir := writeTree(t, map[string]string{"docs/PRD.md": basePRD})
	big := strings.Repeat(`{"at":"2026-11-01T00:00:00Z","trigger":"check"}`+"\n", (10<<20)/40)
	writeFile(t, dir, ".harness/events.jsonl", big)
	writeFile(t, dir, ".harness/events.1.jsonl", "更早的旧文件\n")
	runHarness(t, dir, "check", "prd")
	if es := readEvents(t, dir); len(es) != 1 || es[0].Trigger != "check" {
		t.Fatalf("轮转后新事件应写入新文件：%d", len(es))
	}
	if old, _ := os.ReadFile(filepath.Join(dir, ".harness/events.1.jsonl")); string(old) != big {
		t.Fatalf("旧文件应只保留一份，为轮转前的事件日志：%d 字节", len(old))
	}
}

func TestCheck_AC_028_2_B2(t *testing.T) {
	dir := gitRepo(t, map[string]string{"docs/PRD.md": basePRD})
	runHarness(t, dir, "check", "prd")
	readEvents(t, dir)
	if st := git(t, dir, "status", "--porcelain", "--untracked-files=all"); st != "" {
		t.Fatalf("新克隆的仓库运行检查后不应出现未跟踪文件：\n%s", st)
	}
}
