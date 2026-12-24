package toolrun

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

const goResult = `printf '%s\n' '{"Action":"start","Package":"m"}
{"Action":"run","Package":"m","Test":"TestA"}
{"Action":"pass","Package":"m","Test":"TestA"}
{"Action":"pass","Package":"m"}' > .harness/reports/go.jsonl`
const xmlResult = `printf '%s\n' '<testsuite><testcase name="test_ok"/></testsuite>' > .harness/reports/python.xml`

func runFixture(t *testing.T, command string) *workspace.Snapshot {
	t.Helper()
	config, _ := json.Marshal(map[string]any{"languages": []string{"go", "python"}, "tools": map[string]any{"go": map[string]string{"test": command}, "python": map[string]string{"test": xmlResult}}})
	return snapshot(t, map[string]string{"harness.json": string(config), "a.go": "package a", "test_a.py": "pass"})
}

func TestIntegration_IF_097(t *testing.T) {
	s := runFixture(t, goResult)
	if err := Integration(s, ""); err != nil {
		t.Fatal(err)
	}
	load := func() *workspace.Snapshot {
		next, err := workspace.Load(s.Root, workspace.LoadOptions{WithSources: true, WithTests: true})
		if err != nil {
			t.Fatal(err)
		}
		return next
	}
	if x := load(); len(x.IntegrationProblems) != 0 || len(x.Tests) != 2 {
		t.Fatal(x.IntegrationProblems, x.Tests)
	}
	if err := Integration(load(), "go"); err != nil {
		t.Fatal(err)
	}
	if got := load().IntegrationProblems; len(got) != 0 {
		t.Fatal(got)
	}
	if err := Integration(s, "unknown"); err == nil {
		t.Fatal("unknown shard")
	}
}

func TestFailedIntegration_IF_097(t *testing.T) {
	for _, command := range []string{"exit 7", "kill -TERM $$", "true", goResult + "; echo drift >> a.go", "echo '{' > .harness/reports/go.jsonl", goResult + `; echo '{"Action":"run","Test":"pending"}' >> .harness/reports/go.jsonl`, xmlResult, "missing_r26_test_tool", "echo old > ../escape.xml"} {
		s := runFixture(t, command)
		root := filepath.Join(s.Root, ".harness/reports")
		if err := os.MkdirAll(root, 0755); err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{"go.jsonl", "integration-go.json"} {
			if err := os.WriteFile(filepath.Join(root, p), []byte("old"), 0644); err != nil {
				t.Fatal(err)
			}
		}
		if err := Integration(s, "go"); err == nil || !strings.Contains(err.Error(), "harness check integration") {
			t.Fatal(command, err)
		}
		raw, err := os.ReadFile(filepath.Join(root, "integration-go.json"))
		var run workspace.IntegrationRun
		if err != nil || json.Unmarshal(raw, &run) != nil || run.Complete || strings.Contains(string(raw), command) {
			t.Fatal(command, err, string(raw))
		}
	}
}

func TestIntegrationIsolation_IF_097(t *testing.T) {
	s := runFixture(t, goResult)
	dir := filepath.Join(s.Root, ".harness/reports")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "ambiguous.xml")
	if err := os.WriteFile(path, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Integration(s, "go"); err == nil || !strings.Contains(err.Error(), "ambiguous.xml") {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "original" {
		t.Fatal(err)
	}
	for _, invalid := range []string{`<testsuite tests="2"><testcase name="a"/></testsuite>`, `<testsuite><testcase name="a"/></testsuite>bad`, `<testsuite><testcase name="a"><failure/></testcase></testsuite>`, `<testsuite/>`} {
		if err := completeReport("x.xml", []byte(invalid)); err == nil {
			t.Fatal(invalid)
		}
	}
}

func TestReportPlan_IF_097(t *testing.T) {
	for _, command := range []string{"echo x > .harness/reports/integration-go.json", "echo x > .harness/reports/unmatched.json", "echo x > .harness/reports/python.xml", "echo x > ../a.jsonl", "echo x > $REPORT", "echo x > .harness/reports/linked/file.xml"} {
		s := runFixture(t, command)
		dir := filepath.Join(s.Root, ".harness/reports")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(t.TempDir(), filepath.Join(dir, "linked")); err != nil {
			t.Fatal(err)
		}
		if _, err := s.ReportOwners(nil); err == nil {
			t.Errorf("invalid report plan accepted: %s", command)
		}
	}
}

func TestRunGuard_IF_097(t *testing.T) {
	s := runFixture(t, goResult)
	root, err := os.OpenRoot(s.Root)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	blocked := func() error { t.Fatal("unexpected entry"); return nil }
	if err := withRunLock(root, "../go", blocked); err == nil {
		t.Fatal("invalid language")
	}
	err = withRunLock(root, "go", func() error {
		if e := withRunLock(root, "go", blocked); e == nil || !strings.Contains(e.Error(), "忙") {
			t.Fatal(e)
		}
		return withRunLock(root, "python", func() error { return nil })
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile(runMarker("go"), []byte("starting"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := withRunLock(root, "go", blocked); err == nil || !strings.Contains(err.Error(), runMarker("go")) {
		t.Fatal(err)
	}
	if err := root.Remove(runMarker("go")); err != nil {
		t.Fatal(err)
	}
	if err := Integration(s, "go"); err != nil {
		t.Fatal(err)
	}
}
