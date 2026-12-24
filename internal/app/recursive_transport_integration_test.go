package app_test

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

const deepGoOutput = "out/nested/deep/results.jsonl"
const deepPyOutput = "out/nested/deep/tests.xml"

func recursiveHashes(t *testing.T, d string, multi bool) []string {
	t.Helper()
	expected := map[string][]string{"go": {deepGoOutput, customOutput, "out/results.jsonl"}}
	if multi {
		expected["python"] = []string{deepPyOutput}
	}
	var hashes []string
	for lang, want := range expected {
		var rec workspace.IntegrationRun
		if e := json.Unmarshal([]byte(readFile(t, d, workspace.IntegrationPath(lang))), &rec); e != nil {
			t.Fatal(e)
		}
		var got []string
		for _, r := range rec.Reports {
			got = append(got, r.Path)
			sum := workspace.Digest([]byte(readFile(t, d, r.Path)))
			if sum != r.Hash || readFile(t, d, r.Path) != readFile(t, d, shardRoot+"harness-reports-"+lang+"/"+r.Path) {
				t.Fatal(r.Path)
			}
			hashes = append(hashes, r.Path+" "+sum)
		}
		if !slices.Equal(got, want) {
			t.Fatal(lang, got, want)
		}
	}
	if paths := listFiles(t, filepath.Join(d, "out")); len(paths) != len(hashes) {
		t.Fatal(paths)
	}
	slices.Sort(hashes)
	t.Log(hashes)
	return hashes
}

func TestRecursiveTransport_AC_105_2_N1(t *testing.T) {
	for _, ci := range []string{"github", "gitlab"} {
		t.Run(ci, func(t *testing.T) {
			repo, yaml := transportProject(t, ci, true, true)
			t.Setenv("HARNESS_SHARD_ID", "recursive-"+ci)
			parts := transportJobs(t, repo, ci, yaml)
			var baseline []string
			for i := 0; i < 2; i++ {
				d := restoreShards(t, repo, parts)
				var steps []string
				for _, m := range transportCommands.FindAllStringSubmatch(yaml, -1) {
					if strings.Contains(m[1], "--lang") {
						continue
					}
					steps = append(steps, m[1])
					r23MustRun(t, d, strings.Fields(m[1])...)
				}
				if strings.Join(steps, ",") != "check collect,check smoke,check" {
					t.Fatal(steps)
				}
				current := recursiveHashes(t, d, true)
				if i > 0 && !slices.Equal(current, baseline) {
					t.Fatal(current, baseline)
				}
				baseline = current
				slices.Reverse(parts)
			}
			bad := restoreShards(t, repo, parts)
			writeFile(t, bad, goShard+deepGoOutput, "damaged")
			r := runHarness(t, bad, "check", "collect")
			if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, deepGoOutput) || exists(bad, deepPyOutput) || exists(bad, customOutput) {
				t.Fatal(r)
			}

			t.Setenv("HARNESS_SHARD_ID", "")
			single, body := transportProject(t, ci, false, true)
			d := transportClone(t, single)
			t.Setenv("HARNESS_SHARD_ID", "single-"+ci)
			t.Setenv("HARNESS_SHARD_ROOT", d)
			for _, m := range transportCommands.FindAllStringSubmatch(body, -1) {
				if m[1] == "check collect" {
					t.Fatal("unexpected collection")
				}
				r23MustRun(t, d, strings.Fields(m[1])...)
			}
			recursiveHashes(t, d, false)
		})
	}
}
