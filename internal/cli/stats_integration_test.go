package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// statsIn 在只有事件日志的项目中进程内运行 harness stats。
func statsIn(t *testing.T, events []map[string]any, args ...string) (string, int) {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".harness"), 0o755)
	var b bytes.Buffer
	for _, e := range events {
		line, _ := json.Marshal(e)
		b.Write(append(line, '\n'))
	}
	os.WriteFile(filepath.Join(dir, ".harness/events.jsonl"), b.Bytes(), 0o644)
	t.Chdir(dir)
	var out, errb bytes.Buffer
	code := Main(append([]string{"stats"}, args...), &out, &errb)
	return out.String() + errb.String(), code
}

func ago(d time.Duration) string { return time.Now().UTC().Add(-d).Format(time.RFC3339) }

func TestStats_AC_028_3_N1(t *testing.T) {
	var es []map[string]any
	for i := 0; i < 3; i++ {
		es = append(es, map[string]any{"at": ago(time.Hour), "trigger": "check", "blocked": true, "rules": []string{"prd.01"}})
	}
	out, code := statsIn(t, es)
	if code != 0 || !strings.Contains(out, "| prd.01 | 3 |") {
		t.Fatalf("应输出 prd.01 拦截 3 次：%d\n%s", code, out)
	}
}

func TestStats_AC_028_3_N2(t *testing.T) {
	out, _ := statsIn(t, []map[string]any{
		{"at": ago(3 * time.Hour), "trigger": "pre-commit", "tasks": []string{"T-001"}},
		{"at": ago(2 * time.Hour), "trigger": "pre-commit", "blocked": true, "tasks": []string{"T-002"}},
		{"at": ago(time.Hour), "trigger": "pre-commit", "tasks": []string{"T-002"}},
	})
	if !strings.Contains(out, "任务首次检查通过率：50%") {
		t.Fatalf("首次通过率应为 50%%：\n%s", out)
	}
}

func TestStats_AC_028_3_B1(t *testing.T) {
	out, code := statsIn(t, nil)
	if code != 0 || !strings.Contains(out, "| prd.01 | 0 |") || !strings.Contains(out, "任务首次检查通过率：无数据") {
		t.Fatalf("事件日志为空时各规则为 0，通过率无数据：\n%s", out)
	}
}

func TestStats_AC_028_3_B2(t *testing.T) {
	out, _ := statsIn(t, []map[string]any{
		{"at": ago(8 * 24 * time.Hour), "trigger": "check", "blocked": true, "rules": []string{"prd.01"}},
		{"at": ago(time.Hour), "trigger": "check", "blocked": true, "rules": []string{"prd.02"}},
	}, "--days", "7")
	i := strings.Index(out, "从未触发的规则")
	if i < 0 || !strings.Contains(out[i:], "prd.01") || strings.Contains(out[i:], "prd.02") {
		t.Fatalf("--days 7 时只在 8 天前触发的规则应列为从未触发：\n%s", out)
	}
}

func TestStats_BadDays(t *testing.T) {
	if out, code := statsIn(t, nil, "--days", "x"); code != ExitInternal {
		t.Fatalf("--days 不是正整数时应失败：%d %s", code, out)
	}
}

// healthRepo 是一个模块 MOD-01 的项目：覆盖率阈值 80，1 条 Open 技术债，FR-001 的用例没有集成测试。
func healthRepo(t *testing.T, unit string, events []map[string]any) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":                        "module example.com/h\n\ngo 1.22\n",
		"harness.json":                  `{"languages": ["go"], "sourcePaths": ["internal/**"]}`,
		"docs/PRD.md":                   "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 a\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 做 a。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 失败\n",
		"docs/architecture/overview.md": "# 架构总览\n\n- Status: Draft\n\n### MOD-01 a\n- Status: Active\n- Paths: internal/a/**\n- Public: internal/a/a.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
		"docs/debt.md":                  "# 技术债\n\n### DEBT-001 x\n- Status: Open\n- Module: MOD-01\n\n说明。\n\n### DEBT-002 y\n- Status: Resolved\n- Module: MOD-01\n\n说明。\n",
		"internal/a/a.go":               "package a\n",
	}
	if unit != "" {
		files[".harness/reports/unit.json"] = unit
	}
	for rel, c := range files {
		p := filepath.Join(dir, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(c), 0o644)
	}
	var b bytes.Buffer
	for _, e := range events {
		line, _ := json.Marshal(e)
		b.Write(append(line, '\n'))
	}
	os.MkdirAll(filepath.Join(dir, ".harness"), 0o755)
	os.WriteFile(filepath.Join(dir, ".harness/events.jsonl"), b.Bytes(), 0o644)
	return dir
}

func runIn(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()
	t.Chdir(dir)
	var out, errb bytes.Buffer
	code := Main(args, &out, &errb)
	return out.String(), errb.String(), code
}

// ---- AC-032-1 模块健康报告 ----

func TestStats_AC_032_1_N1(t *testing.T) {
	dir := healthRepo(t, `{"sourceHash": "x", "modules": {"MOD-01": 82}}`, []map[string]any{
		{"at": ago(time.Hour), "trigger": "gate:PreToolUse", "blocked": true, "rules": []string{"gate.write"}, "files": []string{"internal/a/a.go"}},
		{"at": ago(40 * 24 * time.Hour), "trigger": "gate:PreToolUse", "blocked": true, "rules": []string{"gate.write"}, "files": []string{"internal/a/a.go"}},
		{"at": ago(time.Hour), "trigger": "check", "blocked": false, "files": []string{"internal/a/a.go"}},
	})
	out, errs, code := runIn(t, dir, "stats", "--modules")
	if code != 0 || !strings.Contains(out, "| MOD-01 | 82% | 80 | 0 | 0 | 1 | 2 | 1 |") {
		t.Fatalf("MOD-01 一行应给出覆盖率 82%%、阈值 80、0 条依赖违规、0 条无效测试、1 条 Open 技术债、2 个未通过用例、近 30 天 1 次拦截：%d\n%s%s", code, out, errs)
	}
}

func TestStats_AC_032_1_B1(t *testing.T) {
	out, errs, code := runIn(t, healthRepo(t, "", nil), "stats", "--modules")
	if code != 0 || !strings.Contains(out, "| MOD-01 | 无报告 | 80 |") {
		t.Fatalf("没有覆盖率报告时显示\"无报告\"且不失败：%d\n%s%s", code, out, errs)
	}
}

func TestStats_AC_032_1_B2(t *testing.T) {
	out, _, _ := runIn(t, healthRepo(t, "", nil), "stats", "--modules")
	if !strings.Contains(out, "| 1 | 2 | 0 |") {
		t.Fatalf("事件日志为空时拦截次数为 0：\n%s", out)
	}
}

// ---- AC-032-2 输出格式 ----

func TestStats_AC_032_2_N1(t *testing.T) {
	dir := healthRepo(t, `{"sourceHash": "x", "modules": {"MOD-01": 82}}`, nil)
	md, _, _ := runIn(t, dir, "stats", "--modules")
	js, errs, code := runIn(t, dir, "stats", "--modules", "--format", "json")
	var got []struct {
		Module           string   `json:"module"`
		Coverage         *float64 `json:"coverage"`
		Threshold        float64  `json:"threshold"`
		DepViolations    int      `json:"depViolations"`
		IneffectiveTests int      `json:"ineffectiveTests"`
		OpenDebts        int      `json:"openDebts"`
		FailingCases     int      `json:"failingCases"`
		Blocks           int      `json:"blocks"`
	}
	if code != 0 || json.Unmarshal([]byte(js), &got) != nil || len(got) != 1 {
		t.Fatalf("JSON 输出应可解析：%d %s%s", code, js, errs)
	}
	g := got[0]
	row := fmt.Sprintf("| %s | %g%% | %g | %d | %d | %d | %d | %d |", g.Module, *g.Coverage, g.Threshold, g.DepViolations, g.IneffectiveTests, g.OpenDebts, g.FailingCases, g.Blocks)
	if !strings.Contains(md, row) {
		t.Fatalf("JSON 与 Markdown 的数值应一致：%s\n%s", row, md)
	}
}

func TestStats_AC_032_2_E1(t *testing.T) {
	_, errs, code := runIn(t, healthRepo(t, "", nil), "stats", "--modules", "--format", "xml")
	if code != ExitInternal || !strings.Contains(errs, "md") || !strings.Contains(errs, "json") {
		t.Fatalf("不支持的格式应失败并列出支持的格式：%d %s", code, errs)
	}
}
