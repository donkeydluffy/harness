package cli

import (
	"bytes"
	"encoding/json"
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
