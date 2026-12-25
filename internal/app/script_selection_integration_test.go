package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRebind_AC_107_2_N1_AC_107_2_E1_AC_107_2_B1(t *testing.T) {
	t.Setenv("SCRIPT", "declared.sh")
	const cmd = `bash -c 'printf -v SCRIPT %s run.sh; env sh "$SCRIPT"'`
	d := evidenceProject(t)
	for _, p := range []string{"declared.sh", "run.sh"} {
		writeFile(t, d, p, "exit 0")
	}
	scriptConfig(t, d, cmd, "*.sh")
	runReport(t, d)
	t.Setenv("NOISE", "private-sentinel")
	wantPass(t, checkJSON(t, d, "test.02"))
	scriptConfig(t, d, cmd, "declared.sh")
	wantViolation(t, checkJSON(t, d, "test.02"), "test.02", "integrationInputs.go")
	for _, prefix := range []string{"printf -v SCRIPT %s run.sh", "if true; then printf -v SCRIPT %s run.sh; fi", "while false; do SCRIPT=run.sh; done", "read SCRIPT </dev/null", "SCRIPT=$(touch sentinel; echo run.sh)"} {
		scriptConfig(t, d, `bash -c '`+prefix+`; env sh "$SCRIPT"'`, "declared.sh")
		r := runHarness(t, d, "check", "integration")
		if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "integrationInputs.go") || strings.Contains(r.Stdout+r.Stderr, "private-sentinel") || exists(d, "sentinel") {
			t.Fatal(prefix, r)
		}
	}
	t.Setenv("SELECT", "run.sh")
	scriptConfig(t, d, `bash -c 'printf -v SCRIPT %s "$SELECT"; env sh "$SCRIPT"'`, "*.sh")
	runReport(t, d)
	t.Setenv("SELECT", "declared.sh")
	checkEvidenceBlocked(t, d, "输入或命令已变化")
	t.Setenv("HARNESS_SHARD_ID", "choice")
	t.Setenv("HARNESS_SHARD_ROOT", "")
	project := func() string {
		p := writeTree(t, map[string]string{"harness.json": `{"languages":["go"]}`, "go.mod": "module m\n\ngo 1.22\n", "a.go": "package a\n", "a_integration_test.go": strings.TrimSpace(goTests("TestGood")) + "\n", "declared.sh": "exit 0", "run.sh": "exit 0"})
		scriptConfig(t, p, `bash -c 'printf -v SCRIPT %s "$SELECT"; env sh "$SCRIPT"'`, "*.sh")
		return p
	}
	t.Setenv("SELECT", "run.sh")
	src, dst := project(), project()
	for _, k := range []string{"integration", "lint", "unit"} {
		r23MustRun(t, src, "check", k)
	}
	if e := os.CopyFS(filepath.Join(dst, shardRoot), os.DirFS(filepath.Join(src, shardRoot))); e != nil {
		t.Fatal(e)
	}
	t.Setenv("SELECT", "declared.sh")

	if r := runHarness(t, dst, "check", "collect"); r.Code == 0 || exists(dst, goOutput) {
		t.Fatal(r)
	}
	t.Setenv("SELECT", "run.sh")
	r23MustRun(t, dst, "check", "collect")
}
