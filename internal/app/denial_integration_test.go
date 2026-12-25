package app_test

import (
	"github.com/donkeydluffy/harness/internal/metrics"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func latestDenial(t *testing.T, d string) metrics.Event {
	t.Helper()
	events, e := metrics.Read(d, time.Time{})
	if e != nil || len(events) == 0 {
		t.Fatal(e)
	}
	return events[len(events)-1]
}
func TestWriteHistory_AC_113_1_N1(t *testing.T) {
	const good = "internal/api/a.go"
	const outside = "other/b.go"
	for _, tc := range []struct {
		tasks                  string
		approved               bool
		cause, scope, approval string
		paths                  []string
	}{
		{activeTasks, true, "", "", "", []string{good}},
		{"", true, "no_task", "unknown", "unknown", []string{good}},
		{activeTasks, false, "approval_invalid", "matched", "invalid", []string{good}},
		{activeTasks, true, "outside_scope", "outside", "unknown", []string{good, outside, "third.go"}},
	} {
		d := gateDir(t, tc.approved, tc.tasks)
		in := codexPatch(d, tc.paths...)
		input := in["tool_input"].(map[string]any)
		input["command"] = strings.ReplaceAll(input["command"].(string), "改动", "private-sentinel")
		denied := codexDeny(agentHook(t, d, "codex", "PreToolUse", in)) != ""
		writeFile(t, d, "docs/tasks.md", strings.Replace(activeTasks, "internal/api/**", "other/**", 1))
		writeFile(t, d, "harness.lock", "{}")
		e := latestDenial(t, d)
		if denied != (tc.cause != "") || e.Blocked != denied || strings.Contains(readFile(t, d, metrics.EventsFile), "private-sentinel") {
			t.Fatal(e)
		}
		if !denied {
			if len(e.Denials) != 0 {
				t.Fatal(e)
			}
			continue
		}
		if len(e.Denials) != 1 {
			t.Fatal(e)
		}
		v := e.Denials[0]
		if v.Rule != "gate.write" || v.Cause != tc.cause || v.ScopeMatch != tc.scope || v.Approval != tc.approval || tc.tasks != "" && v.Task != "T-001" || v.Target != tc.paths[min(1, len(tc.paths)-1)] {
			t.Fatal(e)
		}
	}
}
func TestLinkedHistory_AC_113_1_E1_AC_113_1_B1(t *testing.T) {
	d := evidenceProject(t)
	const lint = ".harness/reports/lint.json"
	const src = "internal/core/core.go"
	const secret = "private-sentinel"
	writeFile(t, d, metrics.EventsFile, `{"at":"2020-01-01T00:00:00Z","blocked":true,"rules":["lint.01","task.08"],"files":["x","y"]}`+"\n")
	for i, cause := range []string{"lint_missing", "lint_invalid", "lint_stale", "lint_violation"} {
		switch i {
		case 0:
			if e := os.Rename(filepath.Join(d, lint), filepath.Join(d, "old")); e != nil {
				t.Fatal(e)
			}
		case 1:
			writeFile(t, d, lint, "{")
		case 2:
			writeFile(t, d, lint, `{"sourceHash":"old"}`)
		case 3:
			writeFile(t, d, src, readFile(t, d, src)+"\n  // "+secret+"\n")
			if r := runHarness(t, d, "check", "lint"); r.Code == 0 {
				t.Fatal(r)
			}
			runReport(t, d)
		}
		r := runHarness(t, d, "check", "lint.01", "task.08", "--json")
		if r.Code != 1 || strings.Contains(r.Stdout, `"cause"`) {
			t.Fatal(r)
		}
		ev := latestDenial(t, d)
		if len(ev.Rules) != 2 {
			t.Fatal(ev)
		}
		seen, linked := false, false
		for _, v := range ev.Denials {
			if v.Rule == "task.08" && v.Cause == "task_linked" && v.Task == "T-001" && v.Target == "docs/tasks.md" {
				linked = true
			}
			if v.Rule == "lint.01" && v.Cause == cause && ((i == 3 && v.Target == src) || (i != 3 && v.Target == lint)) {
				seen = true
			}
		}
		if !seen || !linked {
			t.Fatal(cause, ev)
		}
	}
	writeFile(t, d, "docs/progress.md", "# empty\n")
	runHarness(t, d, "check", "task.08")
	all, e := metrics.Read(d, time.Time{})
	if e != nil || len(all[0].Denials) > 0 || !strings.Contains(readFile(t, d, metrics.EventsFile), "task_progress") || strings.Contains(readFile(t, d, metrics.EventsFile), secret) {
		t.Fatal(e)
	}
	count := 0
	for _, v := range all[1:] {
		if v.Blocked && contains(v.Rules, "task.08") {
			count++
		}
	}
	stats, e := metrics.Summarize(d, 30, time.Now())
	if e != nil {
		t.Fatal(e)
	}
	for _, r := range stats.Rules {
		if r.Rule == "task.08" && r.Blocks == count && count >= 5 {
			return
		}
	}
	t.Fatal("event aggregation drift", count)
}
