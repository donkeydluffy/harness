package app_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestUnrelatedInputs_AC_097_1_N1(t *testing.T) {
	t.Parallel()
	for _, cmd := range []string{goJSONCommand, "go test -count=1 ./... && " + junitCommand()} {
		dir := reportProject(t, cmd)
		path := workspace.IntegrationPath("go")
		old := readFile(t, dir, path)
		for name, body := range map[string]string{"internal/lib.py": "pass", "requirements.txt": "a", "docs/progress.md": record, "docs/tasks.md": taskDoc(task("T-001", "InProgress", "FR-001", "MOD-01", "internal/**", "", "")), ".harness/session/log": "x"} {
			writeFile(t, dir, name, body)
		}
		wantPass(t, checkJSON(t, dir, "test.02"))
		if old != readFile(t, dir, path) {
			t.Fatal("unexpected rerun")
		}
	}
}

func TestEmbedEvidence_AC_097_1_E1(t *testing.T) {
	t.Parallel()
	dir := evidenceProject(t)
	const resource = "internal/core/templates/skills/check.md"
	writeFile(t, dir, resource, "ok")
	writeFile(t, dir, "internal/core/core.go", `package core

import _ "embed"

//go:embed all:templates/skills/check.md
var text string

// harness:IF-001
func Ping() string { return text }
`)
	for _, rule := range []string{"unit", "lint"} {
		if r := runHarness(t, dir, "check", rule); r.Code != 0 {
			t.Fatal(r)
		}
	}
	rerunEvidence(t, dir)
	old := readFile(t, dir, goOutput)
	writeFile(t, dir, resource, "bad")
	cmd := exec.Command(goBin(t), "test", "-count=1", "./...")
	cmd.Dir = dir
	if b, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(b), "--- FAIL: TestPing_AC_001_1_N1") {
		t.Fatal(err, string(b))
	}
	if old != readFile(t, dir, goOutput) {
		t.Fatal("changed old report")
	}
	checkEvidenceBlocked(t, dir, "测试输入或命令已变化")
	full := checkJSON(t, dir)
	for _, rule := range []string{"test.02", "task.08"} {
		wantViolation(t, full, rule, "测试输入或命令已变化")
	}
	if r := runHarness(t, dir, "check", "integration"); r.Code == 0 {
		t.Fatal("red test published")
	}
	writeFile(t, dir, resource, "ok")
	rerunEvidence(t, dir)
}

func TestRunnerEvidence_AC_097_1_E2(t *testing.T) {
	t.Parallel()
	dir := reportProject(t, goJSONCommand)
	const cfg = `{"languages":["go"],"integrationInputs":{"go":["fixtures/**"]},"tools":{"go":{"test":"sh run.sh && go test -overlay cfg/overlay.json -json ./... > .harness/reports/go.jsonl"}}}`
	const overlay = `{"Replace":{"internal/a.go":"replacement.txt"}}`
	for name, body := range map[string]string{"harness.json": cfg, "fixtures/data": "x", "run.sh": "true", "cfg/overlay.json": overlay, "replacement.txt": "package a\n"} {
		writeFile(t, dir, name, body)
	}
	runReport(t, dir)
	for _, change := range [][2]string{{"cfg/overlay.json", overlay + " "}, {"replacement.txt", "package a\n// change\n"}, {"run.sh", "true\n"}, {"fixtures/data", "new"}, {"fixtures/added", "a"}} {
		writeFile(t, dir, change[0], change[1])
		wantViolation(t, checkJSON(t, dir, "test.02"), "test.02", "测试输入或命令已变化")
		runReport(t, dir)
	}
	if err := os.Remove(filepath.Join(dir, "replacement.txt")); err != nil {
		t.Fatal(err)
	}
	wantViolation(t, checkJSON(t, dir, "test.02"), "test.02", "replacement.txt", "integrationInputs")
}

func TestInputDisappears_AC_097_1_B1(t *testing.T) {
	t.Parallel()
	dir := reportProject(t, goJSONCommand)
	writeFile(t, dir, "run.sh", goJSONCommand+" && rm fixtures/value\n")
	writeFile(t, dir, "fixtures/value", "old")
	writeFile(t, dir, "harness.json", `{"languages":["go"],"integrationInputs":{"go":["fixtures/value"]},"tools":{"go":{"test":"sh run.sh"}}}`)
	if r := runHarness(t, dir, "check", "integration"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "输入已变化") {
		t.Fatal(r)
	}
	var rec workspace.IntegrationRun
	if err := json.Unmarshal([]byte(readFile(t, dir, workspace.IntegrationPath("go"))), &rec); err != nil || rec.Complete {
		t.Fatal(err, rec)
	}
	writeFile(t, dir, "fixtures/value", "old")
	writeFile(t, dir, "run.sh", goJSONCommand)
	wantViolation(t, checkJSON(t, dir, "test.02"), "test.02", "运行未完成或失败")
	runReport(t, dir)
}

func TestNextestInput_AC_097_1_E2(t *testing.T) {
	t.Parallel()
	dir := writeTree(t, map[string]string{
		"harness.json":         `{"languages":["rust"],"tools":{"rust":{"test":"printf '<testsuite><testcase name=\"case\"/></testsuite>' > .harness/reports/rust.xml"}}}`,
		"src/lib.rs":           "pub fn ping() {}",
		".config/nextest.toml": "[profile.ci]\n"})
	if r := runHarness(t, dir, "check", "integration"); r.Code != 0 {
		t.Fatal(r)
	}
	load := func() []string {
		s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true, WithTests: true})
		if err != nil {
			t.Fatal(err)
		}
		return s.IntegrationProblems
	}
	if p := load(); len(p) != 0 {
		t.Fatal(p)
	}
	writeFile(t, dir, ".config/nextest.toml", "[profile.ci]\nretries = 2\n")
	if p := load(); !strings.Contains(strings.Join(p, " "), "测试输入或命令已变化") {
		t.Fatal(p)
	}
}
