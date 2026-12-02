package metrics

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type fakeRule string

func (r fakeRule) ID() string                                   { return string(r) }
func (r fakeRule) Covers() []string                             { return nil }
func (r fakeRule) Fix() string                                  { return "改" }
func (r fakeRule) Check(*workspace.Snapshot) []engine.Violation { return nil }

func TestSummarize_IF_045(t *testing.T) {
	engine.Register(fakeRule("zz.01"))
	engine.Register(fakeRule("zz.02"))
	dir := project(t)
	os.WriteFile(filepath.Join(dir, "harness.json"), []byte(`{"rules": [{"id": "acme.01"}]}`), 0o644)
	now := t0.Add(40 * 24 * time.Hour)
	for _, e := range []Event{
		{At: now.Add(-time.Hour), Trigger: "check", Blocked: true, Rules: []string{"zz.01", "gate.write"}},
		{At: now.Add(-2 * time.Hour), Trigger: "check", Blocked: true, Rules: []string{"zz.01"}},
		{At: now.Add(-35 * 24 * time.Hour), Trigger: "check", Blocked: true, Rules: []string{"zz.02"}},
		{At: now.Add(-3 * time.Hour), Trigger: "pre-commit", Tasks: []string{"T-001"}},
		{At: now.Add(-4 * time.Hour), Trigger: "pre-commit", Blocked: true, Tasks: []string{"T-002"}},
		{At: now.Add(-time.Minute), Trigger: "pre-commit", Tasks: []string{"T-002"}},
	} {
		Append(dir, e)
	}
	st, err := Summarize(dir, 30, now)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, r := range st.Rules {
		got[r.Rule] = r.Blocks
	}
	if got["zz.01"] != 2 || got["gate.write"] != 1 || got["zz.02"] != 0 || got["acme.01"] != 0 {
		t.Fatalf("拦截次数：%v", got)
	}
	if st.FirstPass == nil || *st.FirstPass != 50 {
		t.Fatalf("首次通过率应为 50：%v", st.FirstPass)
	}
	silent := strings.Join(st.Silent, ",")
	if !strings.Contains(silent, "zz.02") || !strings.Contains(silent, "acme.01") || strings.Contains(silent, "zz.01") {
		t.Fatalf("从未触发：%s", silent)
	}
}

func TestSummarize_Empty_IF_045(t *testing.T) {
	st, err := Summarize(project(t), 30, t0)
	if err != nil || st.FirstPass != nil || len(st.Rules) == 0 {
		t.Fatalf("没有事件时首次通过率为 nil，规则仍全部列出：%+v %v", st, err)
	}
}
