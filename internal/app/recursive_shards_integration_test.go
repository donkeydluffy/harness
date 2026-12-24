package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 两片分别在各自检出生成，汇总前注入只影响最后一片的冲突。
func TestDeepShardConflict_AC_105_2_E1_AC_105_2_B1(t *testing.T) {
	t.Setenv("HARNESS_SHARD_ID", "recursive")
	t.Setenv("HARNESS_SHARD_ROOT", "")
	const py = "out/last/deep/python.xml"
	const stagedPy = shardRoot + "harness-reports-python/"
	const stale = "out/deep/old/python.xml"
	project := func() string {
		d := shardProject(t)
		writeFile(t, d, "x.py", "pass\n")
		recursiveConfig(t, d, "mkdir -p out/nested && go test -json ./... > "+customOutput, []string{"out/**/*.jsonl", "out/**/*.xml"}, nil, "mkdir -p out/last/deep && "+strings.Replace(emitXML, removedReport, py, 1))
		editFile(t, d, "harness.json", `"python":{"test"`, `"python":{"format":"true","lint":"true","test"`)
		return d
	}
	jobs := map[string]string{}
	for _, name := range []string{"go", "python"} {
		d := project()
		jobs[name] = d
		r23Git(t, d, "init", "-q")
		writeFile(t, d, ".harness/session/reports-old/"+py, "backup")
		if name == "python" {
			r22Stub(t, d, ".venv/bin/pytest", r22PyStub("1", ""))
			writeFile(t, d, py, "tracked")
			r23Git(t, d, "add", "-f", py)
		}
		for _, k := range []string{"integration", "lint", "unit"} {
			r23MustRun(t, d, "check", k, "--lang", name)
		}
		stage := shardRoot + "harness-reports-" + name + "/"
		if exists(d, stage+".harness/session") {
			t.Fatal("recursive staging")
		}
		if name == "python" && readFile(t, d, stage+py) == "tracked" {
			t.Fatal("tracked copy shipped")
		}
		before := readFile(t, d, stage+"integration.manifest")
		if r := runHarness(t, d, "check", "integration", "--lang", name); r.Code == 0 || readFile(t, d, stage+"integration.manifest") != before {
			t.Fatal("reused stage", r)
		}
	}
	for _, kind := range []string{"extra", "link", "escape", "nested", "target"} {
		t.Run(kind, func(t *testing.T) {
			d := project()
			for name, job := range jobs {
				sub := shardRoot + "harness-reports-" + name
				if e := os.CopyFS(filepath.Join(d, sub), os.DirFS(filepath.Join(job, sub))); e != nil {
					t.Fatal(e)
				}
			}
			external := t.TempDir()
			switch kind {
			case "extra":
				writeFile(t, d, stale, "existing")
			case "link":
				if e := os.MkdirAll(filepath.Join(d, "out"), 0755); e != nil {
					t.Fatal(e)
				}
				if e := os.Symlink(external, filepath.Join(d, "out/last")); e != nil {
					t.Fatal(e)
				}
			case "escape":
				editFile(t, d, stagedPy+"integration.manifest", py, "../outside.xml")
			case "nested":
				writeFile(t, d, stagedPy+goShard+customOutput, "nested")
			case "target":
				writeFile(t, d, py, "existing")
			}
			r := runHarness(t, d, "check", "collect")
			if r.Code == 0 || exists(d, customOutput) || exists(d, ".harness/reports/lint-go.json") || exists(external, "deep/python.xml") {
				t.Fatal(kind, r)
			}
			if kind == "target" && readFile(t, d, py) != "existing" || kind == "extra" && readFile(t, d, stale) != "existing" {
				t.Fatal("overwrote checkout")
			}
		})
	}
}

func TestNestedJUnitShard_AC_105_2_B1(t *testing.T) {
	d := shardProject(t)
	t.Setenv("HARNESS_SHARD_ID", "nested")
	t.Setenv("HARNESS_SHARD_ROOT", d)
	const rel = "out/nested/deep/a.xml"
	writeFile(t, d, "write.sh", `mkdir -p out/nested/deep
printf '%s' '<testsuite><testcase name="ok"/></testsuite>' > "${1#--junitxml=}"`)
	recursiveConfig(t, d, "env sh -ec 'sh write.sh --junitxml="+rel+"'", []string{"out/**/*.xml"}, nil, "")
	r23MustRun(t, d, "check", "integration", "--lang", "go")
	if readFile(t, d, goShard+rel) != readFile(t, d, rel) {
		t.Fatal("staged bytes differ")
	}
}
