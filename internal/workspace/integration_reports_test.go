package workspace

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReportDepth_IF_096(t *testing.T) {
	d := t.TempDir()
	write(t, d, "harness.json", `{"languages":["go"],"tools":{"go":{"cwd":"sub"}}}`)
	s, e := Load(d, LoadOptions{})
	if e != nil {
		t.Fatal(e)
	}
	want := []string{"out/a.jsonl", "out/b/x.xml", "out/c/d/z.jsonl", "sub/.harness/reports/go.xml"}
	for _, p := range append(slices.Clone(want), ".git/old.xml", ".harness/session/reports-X/old.xml", ".harness/session/shards/old.jsonl", ".harness/reports/integration-go.json", ".harness/reports/unit.json", "harness.lock", ".harness/approved-texts.json.gz") {
		write(t, d, p, "x")
	}
	check := func(want []string, patterns ...string) {
		t.Helper()
		s.Config.TestReports = patterns
		got, e := s.ReportPaths()
		if e != nil || !slices.Equal(got, want) {
			t.Errorf("%v got %v want %v: %v", patterns, got, want, e)
		}
	}
	check(want, "out/**/*.jsonl", "out/**/*.xml", "out/*/*.xml", "out/b/x.xml", ".harness/reports/*.xml")
	check(want, "**/*.jsonl", "**/*.xml", "**/.harness/**/*.json", "**/*.gz", "**/*.lock")
	check(want[:1], "out/*.jsonl")
	check(want[1:2], "out/*/*.xml")
}

func TestUnsafeReportDepth_IF_096(t *testing.T) {
	d := t.TempDir()
	s := &Snapshot{Root: d, Config: &Config{}}
	write(t, d, "out/a.xml", "ok")
	for _, g := range []string{"../bad.xml", "out/../other.xml", "out/[bad", "/bad.xml"} {
		s.Config.TestReports = []string{g}
		if p, e := s.ReportPaths(); e == nil || p != nil {
			t.Error(g, p, e)
		}
	}
	if e := os.Symlink(t.TempDir(), filepath.Join(d, "out", "link")); e != nil {
		t.Fatal(e)
	}
	for _, g := range []string{"out/**/z.xml", "out/link/*.xml"} {
		s.Config.TestReports = []string{g}
		if p, e := s.ReportPaths(); e == nil || p != nil || !strings.Contains(e.Error(), "link") {
			t.Error(g, p, e)
		}
	}
}
