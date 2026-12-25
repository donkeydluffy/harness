package app_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestActualPath_AC_108_1_N1_AC_108_1_E1_AC_108_1_B1(t *testing.T) {
	d := evidenceProject(t)
	writeFile(t, d, "run.sh", "exit 0")
	writeFile(t, d, "nested/run.sh", "exit 0")
	writeFile(t, d, "nested/sub/keep", "")
	writeFile(t, d, "real/keep", "")
	scriptConfig(t, d, "sh real/../run.sh && sh run.sh")
	runReport(t, d)
	link := filepath.Join(d, "link")
	if e := os.Symlink("nested/sub", link); e != nil {
		t.Fatal(e)
	}
	t.Setenv("SCRIPT", "link/../run.sh")
	for _, cmd := range []string{"env sh link/../run.sh", `env sh "$SCRIPT"`, "sh -c 'sh < link/../run.sh'"} {
		scriptConfig(t, d, "sh run.sh")
		runReport(t, d)
		scriptConfig(t, d, "touch started && "+cmd, "run.sh")
		wantViolation(t, checkJSON(t, d, "test.02"), "test.02", "integrationInputs")
		r := runHarness(t, d, "check", "integration")
		if r.Code == 0 || exists(d, "started") || !strings.Contains(r.Stdout+r.Stderr, "integrationInputs") {
			t.Fatal(cmd, r)
		}
		writeFile(t, d, "nested/run.sh", "exit 7")
	}
	scriptConfig(t, d, "touch started && sh real/../run.sh && touch ready && while ! test -f release; do sleep .02; done")
	c := exec.Command(harnessBin, "check", "integration")
	var b bytes.Buffer
	c.Dir, c.Stdout, c.Stderr = d, &b, &b
	if e := c.Start(); e != nil {
		t.Fatal(e)
	}
	defer writeFile(t, d, "release", "")
	waitFile(t, d, "ready")
	if e := os.Rename(filepath.Join(d, "real"), filepath.Join(d, "old")); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(t.TempDir(), filepath.Join(d, "real")); e != nil {
		t.Fatal(e)
	}
	writeFile(t, d, "release", "")
	if e := c.Wait(); e == nil {
		t.Fatal(b.String())
	}
	wantViolation(t, checkJSON(t, d, "test.02"), "test.02", "未完成或失败")
}
