package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAutomaticInputs_AC_109_1_E1_AC_109_1_E2(t *testing.T) {
	for _, kind := range []string{"testdata", "wrapped", "embed", "overlay", "script", "explicit"} {
		t.Run(kind, func(t *testing.T) {
			d := shardProject(t)
			p := "data/in.xml"
			cmd := "true"
			var inputs []string
			switch kind {
			case "testdata", "wrapped":
				p = "testdata/a/in.xml"
			case "embed":
				writeFile(t, d, "resources.go", "package a\nimport _ \"embed\"\n//go:embed data/in.xml\nvar xml string\n")
			case "overlay":
				cmd = "go test -overlay=overlay.json"
				writeFile(t, d, "overlay.json", `{"Replace":{"api.go":"data/in.xml"}}`)
			case "script":
				cmd = "sh " + p
			case "explicit":
				inputs = []string{p}
			}
			py := "touch started && " + strings.Replace(emitXML, removedReport, p, 1)
			if kind == "wrapped" {
				py = "env sh -c 'touch started; echo changed > " + p + "'"
			}
			recursiveConfig(t, d, cmd, []string{"**/*.xml"}, inputs, py)
			writeFile(t, d, p, "fixture")
			writeFile(t, d, ".harness/reports/integration-go.json", "original")
			for _, job := range []string{"", "cross"} {
				t.Setenv("HARNESS_SHARD_ID", job)
				t.Setenv("HARNESS_SHARD_ROOT", "")
				r := runHarness(t, d, "check", "integration", "--lang", "python")
				if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "go") || exists(d, "started") || readFile(t, d, p) != "fixture" || readFile(t, d, ".harness/reports/integration-go.json") != "original" || exists(d, shardRoot+"harness-reports-python/integration.manifest") {
					t.Fatal(r)
				}
			}
		})
	}
}
func TestSeparateInputs_AC_109_1_N1_AC_109_1_B1(t *testing.T) {
	d := shardProject(t)
	writeFile(t, d, "testdata/tools/tests.xml", "fixture")
	recursiveConfig(t, d, "mkdir -p out/nested && go test -json ./... > "+customOutput, []string{"out/**/*.xml", "out/**/*.jsonl"}, nil, "mkdir -p out/nested && "+strings.Replace(emitXML, removedReport, pyOutput, 1))
	for _, l := range []string{"python", "go", "go", "python"} {
		r23MustRun(t, d, "check", "integration", "--lang", l)
	}
	if readFile(t, d, "testdata/tools/tests.xml") != "fixture" {
		t.Fatal("moved input")
	}
	d = concurrentProject(t)
	writeFile(t, d, "run.sh", "touch started; while ! test -f release; do sleep .02; done\n"+emitXML)
	cmd, b := holdRunner(t, d)
	r23MustRun(t, d, "check", "integration", "--lang", "go")
	writeFile(t, d, "release", "")
	if e := cmd.Wait(); e != nil {
		t.Fatal(e, b.String())
	}
	// 独立检出中补入冲突夹具，完整分片也不能还原。
	repo, y := transportRepo(t, "github", true)
	t.Setenv("HARNESS_SHARD_ID", "inputs")
	jobs := transportJobs(t, repo, "github", y)
	target := restoreShards(t, repo, jobs)
	writeFile(t, target, "out/nested/keep", "")
	editFile(t, target, "harness.json", "printf", "sh "+customOutput+" && printf")
	if r := runHarness(t, target, "check", "collect"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "重合") || exists(target, pyOutput) {
		t.Fatal(r)
	}
	if _, e := os.Stat(filepath.Join(target, customOutput)); !os.IsNotExist(e) {
		t.Fatal(e)
	}
}
