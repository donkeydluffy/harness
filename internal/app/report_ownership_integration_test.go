package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestGoogleTest_AC_100_2_N1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json": `{"languages":["go","cpp"],"tools":{"cpp":{"test":"sh runner.sh --gtest_output=xml:.harness/reports/gtest.xml"}}}`,
		"test.cc":      "int main(){}", "main.go": "package main",
		"runner.sh": `printf '%s' '<testsuite><testcase name="X"/></testsuite>' > "${1#*xml:}"`,
		goOutput:    "unchanged",
	})
	for i := 0; i < 2; i++ {
		r := runHarness(t, dir, "check", "integration", "--lang", "cpp")
		if r.Code != 0 {
			t.Fatal(r)
		}
		var rec workspace.IntegrationRun
		if e := json.Unmarshal([]byte(readFile(t, dir, workspace.IntegrationPath("cpp"))), &rec); e != nil || len(rec.Reports) != 1 || rec.Reports[0].Path != ".harness/reports/gtest.xml" || readFile(t, dir, goOutput) != "unchanged" {
			t.Fatal(rec, e)
		}
	}
}

func TestInputOwnership_AC_100_2_E1(t *testing.T) {
	for _, tc := range []struct{ name, cmd, pattern string }{
		{"pom.xml", "mvn -f pom.xml test", "*.xml"},
		{"config.json", "echo ran > ran && cat config.json", "*.json"},
		{"config.json", "echo ran > ran && echo x --config=config.json > result.json", "config.json"},
		{"other.xml", "echo ran > ran && echo x > ../escape.xml", "*.xml"},
	} {
		cfg, _ := json.Marshal(map[string]any{"languages": []string{"java"}, "testReports": []string{tc.pattern}, "tools": map[string]any{"java": map[string]string{"test": tc.cmd}}})
		dir := writeTree(t, map[string]string{"harness.json": string(cfg), "Main.java": "class Main {}", tc.name: "input"})
		r := runHarness(t, dir, "check", "integration")
		if r.Code == 0 || exists(dir, "ran") || !exists(dir, tc.name) || readFile(t, dir, tc.name) != "input" || !strings.Contains(r.Stdout+r.Stderr, "harness check integration") {
			t.Errorf("%s: %+v", tc.name, r)
		}
	}
}

func TestLateConflict_AC_100_2_B1(t *testing.T) {
	const last = ".harness/reports/z.xml"
	dir := writeTree(t, map[string]string{"harness.json": `{"languages":["go","python"],"tools":{"go":{"test":"echo started > ran && exit 7"}}}`, "app.go": "package a", "app.py": "pass", goOutput: "old", last: "unclaimed"})
	r := runHarness(t, dir, "check", "integration", "--lang", "go")
	if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, last) || !exists(dir, goOutput) || readFile(t, dir, goOutput) != "old" || exists(dir, "ran") {
		t.Fatal(r)
	}
	if e := os.Remove(filepath.Join(dir, last)); e != nil {
		t.Fatal(e)
	}
	r = runHarness(t, dir, "check", "integration", "--lang", "go")
	saved, _ := filepath.Glob(filepath.Join(dir, ".harness/session/reports-*", goOutput))
	if r.Code == 0 || len(saved) != 1 || !strings.Contains(r.Stdout+r.Stderr, ".harness/session/reports-") {
		t.Fatal(r, saved)
	}
}
