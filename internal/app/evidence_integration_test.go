package app_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

const goOutput = ".harness/reports/go.jsonl"
const pingTests = "internal/core/core_integration_test.go"

var (
	evidenceCheckedMu sync.Mutex
	evidenceChecked   bool
	reportCacheMu     sync.Mutex
	reportCache       = map[string]string{}
)

func evidenceProject(t *testing.T) string {
	t.Helper()
	dir, _ := materializeUpgradeFixture(t, harnessBin, upgradeFixtureSpec{Name: "evidence", Agents: []string{"claudecode"}, CIVersion: "0.2.900", LockVersion: 3})
	evidenceCheckedMu.Lock()
	done := evidenceChecked
	evidenceCheckedMu.Unlock()
	if !done {
		wantPass(t, checkJSON(t, dir, "test.02", "task.08"))
		evidenceCheckedMu.Lock()
		evidenceChecked = true
		evidenceCheckedMu.Unlock()
	}
	return dir
}

func checkEvidenceBlocked(t *testing.T, dir, problem string) {
	t.Helper()
	c := checkJSON(t, dir, "test.02", "task.08")
	for _, id := range []string{"test.02", "task.08"} {
		v := wantViolation(t, c, id, problem)
		if !strings.Contains(v.Fix, "harness check integration") {
			t.Fatalf("缺重跑方法: %+v", v)
		}
	}
}

func rerunEvidence(t *testing.T, dir string) {
	t.Helper()
	if r := runHarness(t, dir, "check", "integration"); r.Code != 0 {
		t.Fatal(r)
	}
	wantPass(t, checkJSON(t, dir, "test.02", "task.08"))
}

func TestEvidence_AC_093_1_E1(t *testing.T) {
	t.Parallel()
	dir := evidenceProject(t)
	old := readFile(t, dir, goOutput)
	editFile(t, dir, pingTests, `!= "ok"`, `== "ok"`)
	cmd := exec.Command(goBin(t), "test", "-count=1", "./...")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "--- FAIL: TestPing_AC_001_1_N1") {
		t.Fatalf("应为同名测试失败: %v %s", err, out)
	}
	if readFile(t, dir, goOutput) != old {
		t.Fatal("旧报告被覆盖")
	}
	checkEvidenceBlocked(t, dir, "测试输入或命令已变化")
	if r := runHarness(t, dir, "check", "integration"); r.Code == 0 {
		t.Fatal("红测不应发布成功记录")
	}
	wantViolation(t, checkJSON(t, dir, "test.03"), "test.03", "TestPing_AC_001_1_N1", "失败")
	writeFile(t, dir, pingTests, fixtureGoTests)
	rerunEvidence(t, dir)
}

func TestEvidence_AC_093_2_E1(t *testing.T) {
	t.Parallel()
	dir := evidenceProject(t)
	lock := readFile(t, dir, "harness.lock")
	path := workspace.IntegrationPath("go")
	if err := os.Remove(filepath.Join(dir, path)); err != nil {
		t.Fatal(err)
	}
	checkEvidenceBlocked(t, dir, goOutput)
	rerunEvidence(t, dir)
	writeFile(t, dir, path, "{")
	checkEvidenceBlocked(t, dir, "运行记录损坏")
	rerunEvidence(t, dir)
	if readFile(t, dir, "harness.lock") != lock {
		t.Fatal("重跑修改了批准")
	}
}

// 以 Go 的退出状态决定是否输出 JUnit，两个格式使用相同的验收用例。
func reportProject(t *testing.T, command string) string {
	t.Helper()
	if testCacheDir != "" {
		sum := sha256.Sum256([]byte(command))
		key := hex.EncodeToString(sum[:8])
		tpl := func() string {
			reportCacheMu.Lock()
			defer reportCacheMu.Unlock()
			if cached := reportCache[key]; cached != "" {
				return cached
			}
			files := covered()
			delete(files, goOutput)
			files["go.mod"] = "module m\n\ngo 1.22\n"
			files["internal/a.go"] = "package a\n"
			files["harness.json"] = fmt.Sprintf(`{"languages":["go"],"tools":{"go":{"test":%q}}}`, command)
			dir := filepath.Join(testCacheDir, "report-projects", key)
			ok := false
			defer func() {
				if !ok {
					os.RemoveAll(dir)
				}
			}()
			for rel, content := range files {
				writeFile(t, dir, rel, content)
			}
			runReport(t, dir)
			reportCache[key] = dir
			ok = true
			return dir
		}()
		dst := t.TempDir()
		copyTreeWritable(t, tpl, dst)
		return dst
	}
	files := covered()
	delete(files, goOutput)
	files["go.mod"] = "module m\n\ngo 1.22\n"
	files["internal/a.go"] = "package a\n"
	files["harness.json"] = fmt.Sprintf(`{"languages":["go"],"tools":{"go":{"test":%q}}}`, command)
	dir := writeTree(t, files)
	runReport(t, dir)
	return dir
}

func runReport(t *testing.T, dir string) {
	t.Helper()
	if r := runHarness(t, dir, "check", "integration"); r.Code != 0 {
		t.Fatal(r)
	}
	wantPass(t, checkJSON(t, dir, "test.02"))
}

const goJSONCommand = "go test -count=1 -json ./... > .harness/reports/go.jsonl"

func junitCommand() string {
	xml := "<testsuite>"
	for _, name := range caseTests {
		xml += `<testcase classname="m/internal" name="` + name + `"/>`
	}
	return "printf '%s' '" + xml + "</testsuite>' > .harness/reports/junit.xml"
}

func TestEvidence_AC_093_1_N1(t *testing.T) {
	t.Parallel()
	for _, cmd := range []string{goJSONCommand, "go test -count=1 ./... && " + junitCommand()} {
		dir := reportProject(t, cmd)
		if !exists(dir, workspace.IntegrationPath("go")) {
			t.Fatal("没有记录")
		}
	}
}

func TestEvidence_AC_093_1_E2(t *testing.T) {
	t.Parallel()
	dir := reportProject(t, goJSONCommand)
	for _, tc := range []struct{ file, from, to, reason string }{
		{"internal/a.go", "package a", "package a\nconst answer=42", "测试输入或命令已变化"},
		{"harness.json", "-count=1", "-count=2", "测试输入或命令已变化"},
		{goOutput, `"Action":"output"`, `"Action": "output"`, "报告内容已变化"},
	} {
		editFile(t, dir, tc.file, tc.from, tc.to)
		wantViolation(t, checkJSON(t, dir, "test.02"), "test.02", goOutput, tc.reason)
		runReport(t, dir)
	}
}

func TestEvidence_AC_093_1_E3(t *testing.T) {
	t.Parallel()
	dir := reportProject(t, goJSONCommand)
	original := readFile(t, dir, "harness.json")
	for _, tc := range []struct{ cmd, reason string }{
		{"exit 7", "退出码 7"}, {"kill -TERM $$", "退出码"},
		{goJSONCommand + " && echo //changed >> internal/a.go", "执行期间测试输入已变化"},
		{"true", "未生成新报告"},
	} {
		editFile(t, dir, "harness.json", goJSONCommand, tc.cmd)
		if r := runHarness(t, dir, "check", "integration"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, tc.reason) {
			t.Fatal(tc, r)
		}
		writeFile(t, dir, "harness.json", original)
		writeFile(t, dir, "internal/a.go", "package a\n")
		wantViolation(t, checkJSON(t, dir, "test.02"), "test.02", "运行未完成或失败")
		runReport(t, dir)
	}
}

func TestEvidence_AC_093_1_B1(t *testing.T) {
	t.Parallel()
	dir := reportProject(t, goJSONCommand)
	before := readFile(t, dir, workspace.IntegrationPath("go"))
	for _, state := range []string{"InProgress", "Done"} {
		writeFile(t, dir, "docs/tasks.md", taskDoc(task("T-001", state, "FR-001", "MOD-01", "internal/**", "", "")))
		writeFile(t, dir, "docs/progress.md", record+state+"\n")
		wantPass(t, checkJSON(t, dir, "test.02"))
	}
	if before != readFile(t, dir, workspace.IntegrationPath("go")) {
		t.Fatal("无需重跑")
	}
}

func TestEvidence_AC_093_2_E2(t *testing.T) {
	t.Parallel()
	dir := reportProject(t, goJSONCommand+" && "+junitCommand())
	const xml = ".harness/reports/junit.xml"
	old := readFile(t, dir, xml)
	editFile(t, dir, "internal/a_integration_test.go", "TestX_AC_001_1_N1", "TestY_AC_001_1_N1")
	editFile(t, dir, "harness.json", "TestX_AC_001_1_N1", "TestY_AC_001_1_N1")
	runReport(t, dir)
	writeFile(t, dir, xml, old)
	v := wantViolation(t, checkJSON(t, dir, "test.02"), "test.02", xml, "报告内容已变化")
	if v.File != xml {
		t.Fatal(v)
	}
}

func TestEvidence_AC_093_2_B1(t *testing.T) {
	dir := lockedRepo(t, basePRD)
	wantPass(t, checkJSON(t, dir, "prd"))
	if r := runHarness(t, dir, "preflight", "prd"); r.Code != 0 {
		t.Fatal(r)
	}
	if exists(dir, goOutput) || exists(dir, workspace.IntegrationPath("go")) {
		t.Fatal("纯需求流程不运行测试")
	}
}

func TestRunVersion_AC_093_2_E1(t *testing.T) {
	t.Parallel()
	dir := reportProject(t, goJSONCommand)
	p := workspace.IntegrationPath("go")
	raw := readFile(t, dir, p)
	for _, key := range []string{"version", "runId"} {
		var rec map[string]any
		if err := json.Unmarshal([]byte(raw), &rec); err != nil {
			t.Fatal(err)
		}
		if key == "version" {
			rec[key] = 1
		} else {
			rec[key] = ""
		}
		data, _ := json.Marshal(rec)
		writeFile(t, dir, p, string(data))
		wantViolation(t, checkJSON(t, dir, "test.02"), "test.02", "harness check integration --lang go")
	}
	runReport(t, dir)
}
