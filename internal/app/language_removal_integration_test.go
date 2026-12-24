package app_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

const removedReport = ".harness/reports/python.xml"

func removedProject(t *testing.T) string {
	t.Helper()
	dir := concurrentProject(t)
	writeFile(t, dir, "run.sh", emitXML)
	if r := runHarness(t, dir, "check", "integration"); r.Code != 0 {
		t.Fatal(r)
	}
	editFile(t, dir, "harness.json", `["python","go"]`, `["go"]`)
	return dir
}

func TestRemoveLanguage_AC_100_3_N1(t *testing.T) {
	dir := removedProject(t)
	record := workspace.IntegrationPath("python")
	before := readFile(t, dir, record)
	writeFile(t, dir, ".harness/reports/notes.txt", "user")
	for i := 0; i < 2; i++ {
		r := runHarness(t, dir, "check", "integration")
		if r.Code != 0 || exists(dir, record) || exists(dir, removedReport) || i == 0 && !strings.Contains(r.Stderr, ".harness/session/") {
			t.Fatal(r)
		}
	}
	matches, _ := filepath.Glob(filepath.Join(dir, ".harness/session/reports-*/", record))
	if len(matches) != 1 || readFile(t, filepath.Dir(matches[0]), filepath.Base(record)) != before || readFile(t, dir, ".harness/reports/notes.txt") != "user" {
		t.Fatal(matches)
	}
}

func TestRemoveLanguage_AC_100_3_E1(t *testing.T) {
	dir := removedProject(t)
	record := workspace.IntegrationPath("python")
	writeFile(t, dir, removedReport, "user")
	r := runHarness(t, dir, "check", "integration")
	if r.Code == 0 || !strings.Contains(r.Stderr+r.Stdout, removedReport) || !exists(dir, record) || readFile(t, dir, removedReport) != "user" {
		t.Fatal(r)
	}
	writeFile(t, dir, record, "{}")
	r = runHarness(t, dir, "check", "integration")
	if r.Code == 0 || !strings.Contains(r.Stderr+r.Stdout, record) || readFile(t, dir, record) != "{}" {
		t.Fatal(r)
	}
}

func TestRemoveLanguageKeepsInvalidActive_AC_100_3_E1(t *testing.T) {
	dir := removedProject(t)
	record := workspace.IntegrationPath("go")
	editFile(t, dir, record, `"complete": true`, `"complete": false`)
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		t.Fatal(err)
	}
	problems := strings.Join(s.IntegrationProblems, "\n")
	if !strings.Contains(problems, record) || !strings.Contains(problems, "已移除语言") || strings.Contains(problems, "--lang python") {
		t.Fatal(problems)
	}
}
