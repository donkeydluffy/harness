package app_test

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHistoricalUpgrade_AC_112_2_N1_AC_112_2_E1_AC_112_2_B1(t *testing.T) {
	t.Parallel()
	f, e := os.Open(filepath.Join(repoRoot, "internal/app/testdata/upgrade263/projects.json.gz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	var old struct {
		Revision string
		Files    map[string]string
		Projects map[string]map[string]string
	}
	if e := json.NewDecoder(z).Decode(&old); e != nil || old.Revision != "be6c6387f8180eb0f62029a84dd053f50d362d2e" || len(old.Projects) != 6 {
		t.Fatal(e)
	}
	for key, project := range old.Projects {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			ci, mode, _ := strings.Cut(key, "/")
			d := t.TempDir()
			r23Git(t, d, "init", "-q", "-b", "main")
			for p, h := range project {
				b := old.Files[h]
				sum := sha256.Sum256([]byte(b))
				if !filepath.IsLocal(p) || hex.EncodeToString(sum[:]) != h {
					t.Fatal(p)
				}
				writeFile(t, d, p, b)
			}
			const lang = "docs/lang/go.md"
			custom := ""
			multi := mode == "go,python"
			if mode != "product" {
				custom = readFile(t, d, lang) + "\nproject-custom\n"
				writeFile(t, d, lang, custom)
			}
			if multi {
				// 使用与分片传输测试相同的最小应用，保留旧项目的 CI、清单、技能和语言说明。
				writeFile(t, d, "harness.json", `{"languages":["go","python"],"sourcePaths":["internal/**"],"start":"none: CI fixture","testReports":["out/nested/*.jsonl","out/nested/*.xml"],"tools":{"go":{"test":"mkdir -p out/nested && go test -json ./... > out/nested/results.jsonl"},"python":{"format":"true","lint":"true","test":"mkdir -p out/nested && printf '%s' '<testsuite><testcase name=\"good\"/></testsuite>' > out/nested/tests.xml"}}}`)
				for p, b := range map[string]string{"go.mod": "module fixture\n\ngo 1.22\n", "internal/core/core.go": "package core\n\n// harness:IF-001\nfunc Ping() string { return \"ok\" }\n", "internal/core/core_integration_test.go": fixtureGoTests, "internal/core/test_job.py": "def test_job():\n    assert True\n", "docs/PRD.md": fixtureStandardPRD, "docs/architecture/overview.md": fixtureArchOverview, "docs/architecture/modules/MOD-01-core.md": fixtureArchMod01, "docs/tasks.md": fixtureTasks, "docs/progress.md": "# 进度记录\n\n### 2026-12-01 T-001\n- 结论：Done。\n- 遗留：无。\n"} {
					writeFile(t, d, p, b)
				}
				r23MustRun(t, d, "snapshot")
				mustApprove(t, d, "prd", "MOD-01", "IF-001", "T-001")
			}
			r23CommitAll(t, d, "historical")
			preview := r23MustRun(t, d, "upgrade", "--ci-version", "0.23.0", "--dry-run", "--json")
			if strings.Contains(preview.Stdout, `"guidance"`) != multi || r24GitOut(t, d, "status", "--porcelain") != "" {
				t.Fatal(key)
			}
			for p, h := range project {
				if p != lang && p != "harness.json" && strings.Contains(p, "/skills/") && readFile(t, d, p) != old.Files[h] {
					t.Fatal("preview wrote", p)
				}
			}
			upgrade := func() string { return r23MustRun(t, d, "upgrade", "--ci-version", "0.23.0", "--json").Stdout }
			first := upgrade()
			if strings.Contains(first, `"guidance"`) != multi || custom != "" && readFile(t, d, lang) != custom {
				t.Fatal(key)
			}
			wantPass(t, checkJSON(t, d, "cfg.02"))
			if mode != "product" {
				for _, agent := range []string{".agents", ".claude"} {
					for _, name := range []string{"implement", "test"} {
						p := agent + "/skills/" + name + "/SKILL.md"
						if strings.Contains(old.Files[project[p]], "integration.manifest") || !strings.Contains(readFile(t, d, p), "integration.manifest") {
							t.Fatal(p)
						}
					}
				}
			}
			r23CommitAll(t, d, "updated")
			if strings.Contains(upgrade(), `"applied": true`) {
				t.Fatal("second upgrade applied")
			}
			if multi {
				wantPass(t, checkJSON(t, d, "approve"))
				file := r23CI
				if ci == "gitlab" {
					file = ".gitlab-ci.yml"
				}
				job := transportJobsEnv(t, d, ci, readFile(t, d, file), "historical-upgrade")
				target := restoreShardsNoEnv(t, d, job)
				env := []string{"HARNESS_SHARD_ID=historical-upgrade", "HARNESS_SHARD_ROOT=" + target}
				r23MustRunEnv(t, target, env, "check", "collect")
				r23MustRunEnv(t, target, env, "check", "smoke")
				wantPass(t, checkJSONEnv(t, target, env))
			}
			r23MustRun(t, d, "upgrade", "--rollback")
			if readFile(t, d, ".harness/manifest.json") != old.Files[project[".harness/manifest.json"]] || custom != "" && readFile(t, d, lang) != custom {
				t.Fatal("rollback")
			}
		})
	}
}
