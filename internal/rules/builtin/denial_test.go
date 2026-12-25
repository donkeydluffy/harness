package builtin

import (
	"errors"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
	"testing"
)

func TestFailureCauses_IF_014(t *testing.T) {
	d := t.TempDir()
	writeRV(t, d, "harness.json", `{"languages":["go"]}`)
	writeRV(t, d, "a.go", "package a")
	s, e := workspace.Load(d, workspace.LoadOptions{WithSources: true, WithTests: true})
	if e != nil {
		t.Fatal(e)
	}
	check := func(cause string) {
		t.Helper()
		vs := (lint01{}).Check(s)
		if len(vs) != 1 || vs[0].Cause != cause {
			t.Fatal(cause, vs)
		}
	}
	check("lint_missing")
	s.Lint = &testreport.LintReport{SourceHash: "stale"}
	check("lint_stale")
	s.LintErr = errors.New("private")
	check("lint_invalid")
	for _, sample := range samplesFor(t, "task.08") {
		if !sample.WantViolation {
			continue
		}
		vs := (task08{}).Check(sample.Snapshot)
		seen := false
		for _, v := range vs {
			if v.Cause == "task_progress" && v.Task != "" {
				seen = true
			}
		}
		if !seen {
			t.Fatal(vs)
		}
		sample.Snapshot.Reports = nil
		vs = (task08{}).Check(sample.Snapshot)
		if len(vs) == 0 || vs[0].Cause != "task_evidence" {
			t.Fatal(vs)
		}
	}
}
