package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/workspace"
)

const emitXML = `printf '%s' '<testsuite><testcase name="good"/></testsuite>' > .harness/reports/python.xml`

func concurrentProject(t *testing.T) string {
	ensureWinHarnessBin(t)
	cfg, _ := json.Marshal(map[string]any{"languages": []string{"python", "go"}, "tools": map[string]any{"python": map[string]string{"test": "sh run.sh"}}})
	return writeTree(t, map[string]string{"harness.json": string(cfg), "test_x.py": "pass", "go.mod": "module sample\n\ngo 1.22\n", "x_integration_test.go": goTests("TestX"), "run.sh": `touch started
while ! test -f release; do sleep .02; done
` + emitXML + `
touch finished
exit 7
`})
}
func waitFile(t *testing.T, dir, name string) {
	t.Helper()
	end := time.Now().Add(12 * time.Second)
	for !exists(dir, name) {
		if time.Now().After(end) {
			t.Fatal("timeout", name)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func holdRunner(t *testing.T, dir string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, harnessBin, "check", "integration", "--lang", "python")
	buf := new(bytes.Buffer)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, buf, buf
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { writeFile(t, dir, "release", "") })
	waitFile(t, dir, "started")
	return cmd, buf
}

func TestRunBusy_AC_097_2_E1(t *testing.T) {
	dir := concurrentProject(t)
	first, out := holdRunner(t, dir)
	before := readFile(t, dir, workspace.IntegrationPath("python"))
	editFile(t, dir, "harness.json", "sh run.sh", "touch second")
	writeFile(t, dir, "test_x.py", "pass\n")
	r := runHarness(t, dir, "check", "integration", "--lang", "python")
	if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "忙") || exists(dir, "second") || before != readFile(t, dir, workspace.IntegrationPath("python")) {
		t.Error("second started", r)
	}
	writeFile(t, dir, "release", "")
	if err := first.Wait(); err == nil || !strings.Contains(out.String(), "退出码 7") {
		t.Fatal(err, out.String())
	}
	if r := runHarness(t, dir, "check", "integration", "--lang", "python"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "未生成新报告") {
		t.Fatal(r)
	}
}

func TestRunCrash_AC_097_2_B1(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX process group")
	}
	dir := concurrentProject(t)
	first, _ := holdRunner(t, dir)
	if err := first.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := first.Wait(); err == nil {
		t.Fatal("not interrupted")
	}
	editFile(t, dir, "harness.json", "sh run.sh", "touch second")
	if r := runHarness(t, dir, "check", "integration", "--lang", "python"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "忙") || exists(dir, "second") {
		t.Error(r)
	}
	writeFile(t, dir, "release", "")
	waitFile(t, dir, "finished")
	end := time.Now().Add(5 * time.Second)
	for {
		r := runHarness(t, dir, "check", "integration", "--lang", "python")
		if r.Code == 0 {
			t.Fatal("reused stale output")
		}
		if strings.Contains(r.Stdout+r.Stderr, "未生成新报告") {
			break
		}
		if !strings.Contains(r.Stdout+r.Stderr, "忙") || time.Now().After(end) {
			t.Fatal(r)
		}
		time.Sleep(30 * time.Millisecond)
	}
	writeFile(t, dir, "run.sh", emitXML)
	editFile(t, dir, "harness.json", "touch second", "sh run.sh")
	if r := runHarness(t, dir, "check", "integration", "--lang", "python"); r.Code != 0 {
		t.Fatal(r)
	}
}

func TestParallelLanguages_IF_097(t *testing.T) {
	dir := concurrentProject(t)
	editFile(t, dir, "run.sh", "exit 7", "exit 0")
	cmd, b := holdRunner(t, dir)
	if r := runHarness(t, dir, "check", "integration", "--lang", "go"); r.Code != 0 {
		t.Fatal(r)
	}
	writeFile(t, dir, "release", "")
	if e := cmd.Wait(); e != nil {
		t.Fatal(e, b.String())
	}
	for _, lang := range []string{"python", "go"} {
		if !exists(dir, filepath.ToSlash(workspace.IntegrationPath(lang))) {
			t.Fatal(lang)
		}
	}
}

func TestSeparateRuns_AC_097_2_N1(t *testing.T) {
	a, b := concurrentProject(t), concurrentProject(t)
	for _, dir := range []string{a, b} {
		editFile(t, dir, "run.sh", "exit 7", "exit 0")
	}
	first, firstOut := holdRunner(t, a)
	second, secondOut := holdRunner(t, b)
	readID := func(dir string, complete bool) string {
		var rec struct {
			Version  int
			RunID    string
			Complete bool
		}
		if e := json.Unmarshal([]byte(readFile(t, dir, workspace.IntegrationPath("python"))), &rec); e != nil || rec.Version != 2 || rec.RunID == "" || rec.Complete != complete {
			t.Errorf("run identity: %+v %v", rec, e)
		}
		return rec.RunID
	}
	x, y := readID(a, false), readID(b, false)
	writeFile(t, a, "release", "")
	writeFile(t, b, "release", "")
	if e := first.Wait(); e != nil {
		t.Fatal(e, firstOut.String())
	}
	if e := second.Wait(); e != nil {
		t.Fatal(e, secondOut.String())
	}
	if x == y || x != readID(a, true) || y != readID(b, true) {
		t.Fatal("reused or changed id")
	}
	if r := runHarness(t, a, "check", "integration", "--lang", "python"); r.Code != 0 || readID(a, true) == x {
		t.Fatal(r)
	}
}

func TestReplacedMarker_AC_097_2_B1(t *testing.T) {
	dir := concurrentProject(t)
	editFile(t, dir, "run.sh", "exit 7", "exit 0")
	first, b := holdRunner(t, dir)
	writeFile(t, dir, workspace.IntegrationPath("python"), "{}")
	writeFile(t, dir, "release", "")
	if e := first.Wait(); e == nil || !strings.Contains(b.String(), "运行标识") {
		t.Fatal(e, b.String())
	}
	if readFile(t, dir, workspace.IntegrationPath("python")) != "{}" {
		t.Fatal("foreign marker overwritten")
	}
}
