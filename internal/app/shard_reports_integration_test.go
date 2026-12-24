package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const shardRoot = ".harness/session/shards/"
const goShard = shardRoot + "harness-reports-go/"
const customOutput = "out/nested/results.jsonl"

func shardProject(t *testing.T) string {
	return writeTree(t, map[string]string{
		"harness.json":          `{"languages":["go","python"],"testReports":["out/nested/*.jsonl",".harness/reports/*.xml"],"tools":{"go":{"test":"mkdir -p out/nested && go test -json ./... > out/nested/results.jsonl"}}}`,
		"go.mod":                "module demo\n\ngo 1.22\n",
		"api.go":                "package a\n",
		"x_integration_test.go": strings.TrimSpace(goTests("TestGood")) + "\n",
		"x.py":                  "pass\n",
	})
}

func TestShardIsolation_AC_093_2_N1(t *testing.T) {
	dir := shardProject(t)
	t.Setenv("HARNESS_SHARD_ID", "run-1")
	r23Git(t, dir, "init", "-q")
	old := ".harness/reports/integration-python.json"
	writeFile(t, dir, old, "old")
	r23Git(t, dir, "add", "-f", old)
	for _, kind := range []string{"integration", "lint", "unit"} {
		r23MustRun(t, dir, "check", kind, "--lang", "go")
	}
	for _, p := range []string{customOutput, ".harness/reports/integration-go.json", ".harness/reports/unit-go.json", ".harness/reports/lint-go.json"} {
		if !exists(dir, goShard+p) || readFile(t, dir, goShard+p) != readFile(t, dir, p) {
			t.Fatal(p)
		}
	}
	if exists(dir, goShard+old) || readFile(t, dir, old) != "old" {
		t.Fatal(old)
	}
	other := shardProject(t)
	if e := os.CopyFS(filepath.Join(other, shardRoot), os.DirFS(filepath.Join(dir, shardRoot))); e != nil {
		t.Fatal(e)
	}
	reject := func(want string) {
		t.Helper()
		r := runHarness(t, other, "check", "collect")
		if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, want) || exists(other, customOutput) {
			t.Fatal(r)
		}
	}
	reject("python")
	key := goShard + "integration.manifest"
	original := readFile(t, other, key)
	editFile(t, other, key, ".harness/reports/integration-go.json", customOutput)
	reject("重复")
	writeFile(t, other, key, original)
	t.Setenv("HARNESS_SHARD_ID", "other")
	reject("清单")
	t.Setenv("HARNESS_SHARD_ID", "run-1")
	writeFile(t, other, shardRoot+"unknown/file", "junk")
	reject("unknown")
}

func TestShardUnknown_AC_093_2_E1(t *testing.T) {
	dir := shardProject(t)
	t.Setenv("HARNESS_SHARD_ID", "run-2")
	writeFile(t, dir, goShard+"old", "keep")
	r := runHarness(t, dir, "check", "integration", "--lang", "go")
	if r.Code == 0 || readFile(t, dir, goShard+"old") != "keep" {
		t.Fatal(r)
	}
}
