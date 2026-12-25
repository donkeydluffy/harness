package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestCollectGuide_AC_112_1_N1_AC_106_1_N1_AC_106_1_B1_AC_106_1_E1(t *testing.T) {
	help := r23MustRun(t, t.TempDir(), "help").Stdout
	for _, token := range []string{"harness check collect --json", "HARNESS_SHARD_ID", "HARNESS_SHARD_ROOT", shardRoot, "干净检出", "harness check smoke", "和 harness check"} {
		if !strings.Contains(help, token) {
			t.Fatal(token)
		}
	}
	repo, yaml := transportRepo(t, "github", true)
	const pipeline = "collect-cli"
	t.Setenv("HARNESS_SHARD_ID", pipeline)
	parts := transportJobs(t, repo, "github", yaml)
	// 在下载后才放置探针。汇总必须原样还原各片，不能调用执行器补结果。
	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			d := restoreShards(t, repo, parts)
			bin := t.TempDir()
			for _, tool := range []string{"go", "gofmt", "python", "python3", "pytest", "sh"} {
				r22Stub(t, bin, tool, "echo called > \"$MARKER\"\nexit 77\n")
			}
			marker := filepath.Join(d, "called")
			t.Setenv("MARKER", marker)
			old := os.Getenv("PATH")
			t.Setenv("PATH", bin+string(os.PathListSeparator)+old)
			args := []string{"check", "collect"}
			if format == "json" {
				args = append(args, "--json")
			}
			bad := runHarness(t, d, append(args, "--lang=go")...)
			if bad.Code == 0 || !strings.Contains(bad.Stderr, "--lang") || exists(d, customOutput) {
				t.Fatal(bad)
			}
			r := r23MustRun(t, d, args...)
			if format == "json" && !json.Valid([]byte(r.Stdout)) || format == "text" && !strings.Contains(r.Stdout, "0 条违规") || exists(d, "called") {
				t.Fatal(r)
			}
			t.Setenv("PATH", old)
			count := 0
			for _, part := range parts {
				for _, rel := range listFiles(t, filepath.Join(d, part.dest)) {
					if strings.HasSuffix(rel, ".manifest") {
						continue
					}
					if readFile(t, d, rel) != readFile(t, d, part.dest+rel) {
						t.Fatal(rel)
					}
					count++
				}
			}
			if count != 8 {
				t.Fatal(count)
			}
			r23MustRun(t, d, "check", "smoke")
			wantPass(t, checkJSON(t, d))
		})
	}
	for _, tc := range []struct{ name, id, want string }{{"missing-id", "", "HARNESS_SHARD_ID"}, {"wrong-id", "other", "清单"}, {"missing-shard", pipeline, "python"}, {"existing", pipeline, pyOutput}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HARNESS_SHARD_ID", tc.id)
			downloads := parts
			if tc.name == "missing-shard" {
				downloads = parts[:1]
			}
			d := restoreShards(t, repo, downloads)
			if tc.name == "existing" {
				writeFile(t, d, pyOutput, "preserve")
			}
			for _, args := range [][]string{{"check", "collect"}, {"check", "collect", "--json"}} {
				r := runHarness(t, d, args...)
				if r.Code != 1 || !strings.Contains(r.Stdout, tc.want) || !strings.Contains(r.Stdout, "干净检出") || !strings.Contains(r.Stdout, "harness check collect") || len(args) == 3 && !json.Valid([]byte(r.Stdout)) || exists(d, customOutput) || exists(d, workspace.IntegrationPath("go")) {
					t.Fatal(r)
				}
			}
			if tc.name == "existing" && readFile(t, d, pyOutput) != "preserve" {
				t.Fatal("overwritten")
			}
		})
	}
}

func TestCollectLocal_AC_106_2_B1(t *testing.T) {
	t.Setenv("HARNESS_SHARD_ID", "")
	t.Setenv("HARNESS_SHARD_ROOT", "")
	d := reportProject(t, goJSONCommand)
	if exists(d, shardRoot) {
		t.Fatal("unexpected local staging")
	}
	rec := workspace.IntegrationPath("go")
	if e := os.Remove(filepath.Join(d, rec)); e != nil {
		t.Fatal(e)
	}
	v := wantViolation(t, checkJSON(t, d, "test.02"), "test.02", "缺失运行记录")
	if !strings.Contains(v.Fix, "harness check integration") {
		t.Fatal(v)
	}
	runReport(t, d)
}
