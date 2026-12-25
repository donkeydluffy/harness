package app_test

import (
	"os"
	"path/filepath"
	"slices"

	"testing"
)

func TestOutputBoundary_AC_108_2_E1(t *testing.T) {
	for _, wrapped := range []bool{false, true} {
		for _, existing := range []bool{true, false} {
			d, outside := shardProject(t), t.TempDir()
			const p = "out/nest/x.xml"
			writeFile(t, outside, "sub/file", "")
			if e := os.Symlink(filepath.Join(outside, "sub"), filepath.Join(d, "link")); e != nil {
				t.Fatal(e)
			}
			if existing {
				writeFile(t, d, p, "local")
			}
			writeFile(t, outside, p, "external")
			cmd := "touch started; echo changed > link/../" + p
			if wrapped {
				cmd = "env sh -c '" + cmd + "'"
			}
			recursiveConfig(t, d, cmd, []string{"out/**/*.xml"}, nil, "")
			r := runHarness(t, d, "check", "integration", "--lang", "go")
			if r.Code == 0 || exists(d, "started") || readFile(t, outside, p) != "external" || exists(d, p) != existing || existing && readFile(t, d, p) != "local" {
				t.Fatal(wrapped, existing, r)
			}
		}
	}
}
func TestOutputGroup_AC_108_2_N1_AC_108_2_B1(t *testing.T) {
	for _, ci := range []string{"github", "gitlab"} {
		repo, yaml := transportProject(t, ci, true, true)
		t.Setenv("HARNESS_SHARD_ID", "paths")
		shards := transportJobs(t, repo, ci, yaml)
		var first string
		for range 2 {
			d := restoreShards(t, repo, shards)
			r23MustRun(t, d, "check", "collect")
			got := ""
			for _, p := range []string{"out/results.jsonl", customOutput, deepGoOutput, deepPyOutput} {
				got += readFile(t, d, p)
			}
			if got == "" || first != "" && got != first {
				t.Fatal(ci)
			}
			first = got
			for _, kind := range []string{"link", "file", "alias"} {
				target := restoreShards(t, repo, shards)
				writeFile(t, target, ".harness/session/reports-prev/original", "keep")
				staged := shardRoot + "harness-reports-python/" + deepPyOutput
				before := readFile(t, target, staged)
				switch kind {
				case "file":
					writeFile(t, target, deepPyOutput, "old")
				case "link":
					if e := os.Symlink(t.TempDir(), filepath.Join(target, "out")); e != nil {
						t.Fatal(e)
					}
				case "alias":
					if e := os.Symlink(t.TempDir(), filepath.Join(target, "link")); e != nil {
						t.Fatal(e)
					}
					editFile(t, target, "harness.json", deepPyOutput, "link/../"+deepPyOutput)
				}
				if r := runHarness(t, target, "check", "collect"); r.Code == 0 || exists(target, customOutput) || exists(target, ".harness/reports/integration-go.json") || readFile(t, target, staged) != before || readFile(t, target, ".harness/session/reports-prev/original") != "keep" || kind == "file" && readFile(t, target, deepPyOutput) != "old" {
					t.Fatal(kind, r)
				}
			}
			slices.Reverse(shards)
		}
	}
}
