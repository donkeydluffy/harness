package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func recursiveConfig(t *testing.T, d, cmd string, patterns []string, inputs []string, other string) {
	t.Helper()
	tools := map[string]any{"go": map[string]string{"test": cmd}}
	langs := []string{"go"}
	if other != "" {
		langs = append(langs, "python")
		tools["python"] = map[string]string{"test": other}
	}
	cfg := map[string]any{"languages": langs, "tools": tools, "testReports": patterns}
	if inputs != nil {
		cfg["integrationInputs"] = map[string][]string{"go": inputs}
	}
	b, e := json.Marshal(cfg)
	if e != nil {
		t.Fatal(e)
	}
	writeFile(t, d, "harness.json", string(b))
}

func TestRecursiveLocal_AC_105_1_N1_AC_105_1_E1_AC_105_1_B1(t *testing.T) {
	for _, ext := range []string{".jsonl", ".xml"} {
		t.Run(ext, func(t *testing.T) {
			d := reportProject(t, goJSONCommand)
			first := "out/a" + ext
			mid := "out/b/a" + ext
			deep := "out/b/c/a" + ext
			emit := strings.Replace(goJSONCommand, goOutput, first, 1)
			if ext == ".xml" {
				emit = strings.Replace(junitCommand(), ".harness/reports/junit.xml", first, 1)
			}
			cmd := "mkdir -p out/b/c && " + emit + " && " + strings.Replace(emit, first, mid, 1) + " && " + strings.Replace(emit, first, deep, 1)
			patterns := []string{"out/**/*" + ext, "out/*" + ext, mid}
			recursiveConfig(t, d, cmd, patterns, nil, "")
			runReport(t, d)
			var rec workspace.IntegrationRun
			if e := json.Unmarshal([]byte(readFile(t, d, workspace.IntegrationPath("go"))), &rec); e != nil {
				t.Fatal(e)
			}
			var got []string
			for _, r := range rec.Reports {
				got = append(got, r.Path)
				if r.Hash != workspace.Digest([]byte(readFile(t, d, r.Path))) {
					t.Fatal(r)
				}
			}
			if !slices.Equal(got, []string{first, mid, deep}) {
				t.Fatal(got)
			}
			old := readFile(t, d, deep)
			if e := os.Remove(filepath.Join(d, deep)); e != nil {
				t.Fatal(e)
			}
			wantViolation(t, checkJSON(t, d, "test.02"), "test.02", deep)
			writeFile(t, d, deep, old+"\n")
			wantViolation(t, checkJSON(t, d, "test.02"), "test.02", deep)
			bad := strings.Replace(old, `"Action":"pass"`, `"Action":"fail"`, 1)
			if ext == ".xml" {
				bad = strings.Replace(old, "/>", "><failure/></testcase>", 1)
			}
			if bad == old {
				t.Fatal("unchanged fixture")
			}
			writeFile(t, d, deep, bad)
			wantViolation(t, checkJSON(t, d, "test.02"), "test.02", deep)
			recursiveConfig(t, d, "false && "+cmd+" || true", patterns, nil, "")
			if r := runHarness(t, d, "check", "integration"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "未生成新报告") {
				t.Fatal(r)
			}
			writeFile(t, d, deep, bad)
			recursiveConfig(t, d, "mkdir -p out && "+emit, []string{"out/*" + ext}, nil, "")
			runReport(t, d)
			if readFile(t, d, deep) != bad {
				t.Fatal("single star moved deep report")
			}
		})
	}
}

func TestNestedOutput_AC_105_1_N1(t *testing.T) {
	d := reportProject(t, goJSONCommand)
	cmd := "mkdir -p out/b/c && env sh -c 'exec " + strings.Replace(goJSONCommand, goOutput, "out/b/c/a.jsonl", 1) + "'"
	recursiveConfig(t, d, cmd, []string{"out/**/*.jsonl"}, nil, "")
	runReport(t, d)
}

func TestDeepConflict_AC_105_2_E1(t *testing.T) {
	for _, kind := range []string{"input", "script", "other", "link"} {
		t.Run(kind, func(t *testing.T) {
			d := reportProject(t, goJSONCommand)
			const a = "out/a.xml"
			const z = "out/z/b/z.xml"
			other, pre := "true", ""
			var inputs []string
			writeFile(t, d, a, "one")
			external := t.TempDir()
			writeFile(t, external, "z.xml", "keep")
			switch kind {
			case "input":
				inputs = []string{z}
			case "script":
				pre = "sh " + z + " && "
			case "other":
				other = "echo other > " + z
			case "link":
				if e := os.MkdirAll(filepath.Join(d, "out/z"), 0755); e != nil {
					t.Fatal(e)
				}
				if e := os.Symlink(external, filepath.Join(d, "out/z/b")); e != nil {
					t.Fatal(e)
				}
			}
			if kind != "link" {
				writeFile(t, d, z, "keep")
			}
			rec := workspace.IntegrationPath("python")
			writeFile(t, d, rec, "unrelated")
			cmd := "touch entered && " + pre + "echo ok > " + a + " && echo ok > " + z
			recursiveConfig(t, d, cmd, []string{"out/**/*.xml"}, inputs, other)
			r := runHarness(t, d, "check", "integration", "--lang", "go")
			if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "out/z") || exists(d, "entered") || readFile(t, d, a) != "one" || readFile(t, d, z) != "keep" || readFile(t, external, "z.xml") != "keep" || readFile(t, d, rec) != "unrelated" {
				t.Fatal(r)
			}
		})
	}
}
