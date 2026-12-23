package app_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestIntegrationCommand_IF_038(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":                             `{"languages":["go","python"],"tools":{"go":{"cwd":"backend"},"python":{"test":"printf '<testsuite><testcase name=\"ok\"/></testsuite>' > .harness/reports/python.xml && echo ran > proof"}}}`,
		"backend/go.mod":                           "module example\n\ngo 1.23\n",
		"backend/api_integration_test.go":          goTests("TestAPI"),
		"test_app.py":                              "pass\n",
		"backend/.harness/reports/go.jsonl":        "{",
		".harness/reports/integration-python.json": "{",
	})
	runHarness(t, dir, "check")
	if exists(dir, "proof") || exists(dir, workspace.IntegrationPath("go")) {
		t.Fatal("implicit execution")
	}
	r := runHarness(t, dir, "check", "integration", "--lang", "go", "--json")
	if r.Code != 0 || !exists(dir, workspace.IntegrationPath("go")) || exists(dir, "proof") {
		t.Fatal(r)
	}
	var record workspace.IntegrationRun
	if err := json.Unmarshal([]byte(readFile(t, dir, workspace.IntegrationPath("go"))), &record); err != nil || record.Cwd != "backend" || len(record.Reports) != 1 || record.Reports[0].Path != "backend/.harness/reports/go.jsonl" {
		t.Fatal(err, record)
	}
	if r = runHarness(t, dir, "check", "integration", "--lang=python"); r.Code != 0 || !exists(dir, "proof") {
		t.Fatal(r)
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{WithTests: true, WithSources: true})
	if err != nil || len(s.IntegrationProblems) > 0 || len(s.Tests) != 2 {
		t.Fatal(err, s)
	}
}

func TestIntegrationErrors_IF_038(t *testing.T) {
	dir := writeTree(t, map[string]string{"harness.json": `{"languages":["python"]}`, "test_a.py": "pass"})
	r := runHarness(t, dir, "check", "integration")
	if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "tools.python.test") {
		t.Fatal(r)
	}
	for _, arg := range []string{"--lang=go", "--lang="} {
		if r = runHarness(t, dir, "check", "integration", arg); r.Code == 0 {
			t.Fatal(arg, r)
		}
	}
}
