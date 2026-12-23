package app_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestNestedReports_AC_100_1_N1(t *testing.T) {
	xml := strings.TrimSuffix(strings.TrimPrefix(junitCommand(), "printf '%s' '"), "' > .harness/reports/junit.xml")
	run := fmt.Sprintf(`printf '%%s' '<testsuites tests="%d"><testsuite>%s</testsuite></testsuites>' > .harness/reports/junit.xml`, len(caseTests), xml)
	reportProject(t, run)
	body := goReport(allPass(caseTests...)...) + `{"Action":"start","Package":"noTests"}
{"Action":"skip","Package":"noTests"}
`
	reportProject(t, "printf '%s' '"+body+"' > "+goOutput)
}

// 同一组合成字节分别经过执行器发布和带匹配内容摘要的读取入口。
func invalidReport(t *testing.T, path, body, location string) {
	t.Helper()
	files := covered()
	delete(files, goOutput)
	command := "printf '%s' '" + body + "' > " + path
	cfg, _ := json.Marshal(map[string]any{"languages": []string{"go"}, "tools": map[string]any{"go": map[string]string{"test": command}}})
	files["harness.json"] = string(cfg)
	dir := writeTree(t, files)
	r := runHarness(t, dir, "check", "integration")
	if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, location) || !strings.Contains(r.Stdout+r.Stderr, path) {
		t.Errorf("publish: %+v", r)
	}
	var rec workspace.IntegrationRun
	if err := json.Unmarshal([]byte(readFile(t, dir, workspace.IntegrationPath("go"))), &rec); err != nil || rec.Complete {
		t.Errorf("accepted: %+v %v", rec, err)
	}
	app.WriteReportFixture(t, dir, "go", path, body)
	wantViolation(t, checkJSON(t, dir, "test.02"), "test.02", path, location)
}

func TestNestedCount_AC_100_1_E1(t *testing.T) {
	for _, counts := range []string{`tests="3" failures="1"`, `errors="1"`, `skipped="1"`} {
		body := `<testsuites tests="2"><testsuite name="inner" ` + counts + `><testcase name="one"/><testcase name="two"/></testsuite></testsuites>`
		invalidReport(t, ".harness/reports/junit.xml", body, "inner")
	}
}

func TestGoSequence_AC_100_1_E2(t *testing.T) {
	valid := goReport("TestA", "pass")
	lines := strings.Split(valid, "\n")
	for _, raw := range []string{lines[2], strings.Join(lines[:3], "\n"), strings.Join([]string{lines[0], lines[1], lines[3]}, "\n"), strings.Replace(valid, `"pass"`, `"fail"`, 1), valid + "{"} {
		location := "m/internal"
		if strings.HasSuffix(raw, "{") {
			location = "JSONL"
		}
		invalidReport(t, goOutput, raw, location)
	}
}
