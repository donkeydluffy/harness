package app_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPortableReports_AC_111_2_N1_AC_111_2_E1_AC_111_2_B1(t *testing.T) {
	for _, p := range []string{"out/x.xml", "out/x:1.xml"} {
		t.Run(p, func(t *testing.T) {
			project := func() string {
				d := shardProject(t)
				writeFile(t, d, "README.md", "text")
				if e := os.Symlink("README.md", filepath.Join(d, "NOTICE")); e != nil {
					t.Fatal(e)
				}
				recursiveConfig(t, d, "mkdir -p out && "+strings.Replace(emitXML, removedReport, p, 1), []string{"**/*.xml"}, nil, "")
				return d
			}
			d, target := project(), project()
			t.Setenv("HARNESS_SHARD_ID", "portable")
			t.Setenv("HARNESS_SHARD_ROOT", "")
			if runtime.GOOS == "windows" && strings.Contains(p, ":") {
				if r := runHarness(t, d, "check", "integration"); r.Code == 0 || exists(d, p) {
					t.Fatal(r)
				}
				return
			}
			for _, k := range []string{"integration", "lint", "unit"} {
				r23MustRun(t, d, "check", k)
			}
			if e := os.CopyFS(filepath.Join(target, shardRoot), os.DirFS(filepath.Join(d, shardRoot))); e != nil {
				t.Fatal(e)
			}
			r23MustRun(t, target, "check", "collect")
			if readFile(t, target, p) != readFile(t, d, p) {
				t.Fatal(p)
			}
			for name, dest := range map[string]string{"alias.xml": "README.md", "symlink": "out", "dangling": "missing"} {
				if e := os.Symlink(dest, filepath.Join(target, name)); e != nil {
					t.Fatal(e)
				}
				if r := runHarness(t, target, "check", "integration"); r.Code == 0 || readFile(t, target, p) != readFile(t, d, p) {
					t.Fatal(r)
				}
				if e := os.Remove(filepath.Join(target, name)); e != nil {
					t.Fatal(e)
				}
			}
		})
	}
}
