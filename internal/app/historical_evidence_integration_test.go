package app_test

import (
	"bytes"
	"encoding/json"
	"github.com/donkeydluffy/harness/internal/workspace"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runHarnessShard(t *testing.T, dir string, args ...string) result {
	t.Helper()
	cmd := exec.Command(harnessBin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "HARNESS_SHARD_ID=historical", "HARNESS_SHARD_ROOT=")
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return result{out.String(), errb.String(), code}
}

// 在两版 git archive 中使用各自的 materializeUpgradeFixture 和 CLI。
// 下列源文件、配置与脚本相同，HARNESS_SHARD_ID=historical，依次执行
// check integration、lint、unit。每个 JSON 保留完整分片的相对路径与原始文本。
func historicalProject(t *testing.T, files map[string]string) string {
	t.Helper()
	d := evidenceProject(t)
	writeFile(t, d, "run.sh", "exit 0")
	writeFile(t, d, "run.py", "raise SystemExit(0)")
	writeFile(t, d, "harness.json", files["harness.json"])
	addCHG(t, d, "| CHG-002 | 2026-12-25 | 修改 | harness.json | 历史样本 |")
	r23MustRun(t, d, "lock")
	if e := os.Rename(filepath.Join(d, ".harness/reports"), filepath.Join(d, ".harness/original")); e != nil {
		t.Fatal(e)
	}
	return d
}
func TestHistoricalEvidence_AC_107_3_N1_AC_107_3_E1_AC_107_3_B1(t *testing.T) {
	t.Parallel()
	// 预热共享模板，避免 6 个并行子测试首次同时物化。
	evidenceProject(t)
	for _, rev := range []string{"be6c6387f8180eb0f62029a84dd053f50d362d2e", "2f475717a86b29af286d4f5a691b1bd1c013c927"} {
		for _, kind := range []string{"stdin", "python", "ordinary"} {
			t.Run(rev[:7]+kind, func(t *testing.T) {
				t.Parallel()
				var files map[string]string
				if e := json.Unmarshal([]byte(readFile(t, repoRoot, "internal/app/testdata/evidence263/"+rev[:7]+"-"+kind+".json")), &files); e != nil || files["revision"] != rev {
					t.Fatal(e)
				}
				rec := workspace.IntegrationPath("go")
				var r workspace.IntegrationRun
				if e := json.Unmarshal([]byte(files[rec]), &r); e != nil || r.RunID == "" || !r.Complete || r.SourceHash == "" || r.CommandHash == "" || r.ConfigHash == "" || r.TestHash == "" || len(r.Reports) != 1 || r.Reports[0].Hash != workspace.Digest([]byte(files[goOutput])) {
					t.Fatal(e, r)
				}
				d, dst, fresh := historicalProject(t, files), historicalProject(t, files), historicalProject(t, files)
				for p, b := range files {
					if p == "revision" || p == "harness.json" {
						continue
					}
					if strings.HasPrefix(p, ".harness/reports/") {
						writeFile(t, d, p, b)
					}
					writeFile(t, dst, shardRoot+"/harness-reports-go/"+p, b)
				}
				if kind == "ordinary" {
					wantPass(t, checkJSON(t, d))
					if res := runHarnessShard(t, dst, "check", "collect"); res.Code != 0 {
						t.Fatal(res)
					}
					wantPass(t, checkJSON(t, dst))
				} else {
					checkEvidenceBlocked(t, d, "输入或命令已变化")
					if c := runHarnessShard(t, dst, "check", "collect"); c.Code == 0 || !strings.Contains(c.Stdout+c.Stderr, "分片运行记录失效") || exists(dst, goOutput) {
						t.Fatal(c)
					}
				}
				for _, p := range []string{goOutput, rec} {
					if readFile(t, d, p) != files[p] || readFile(t, dst, shardRoot+"/harness-reports-go/"+p) != files[p] {
						t.Fatal(p)
					}
				}
				for _, k := range []string{"integration", "lint", "unit"} {
					if res := runHarnessShard(t, d, "check", k); res.Code != 0 {
						t.Fatal(res)
					}
				}
				if e := os.CopyFS(filepath.Join(fresh, shardRoot), os.DirFS(filepath.Join(d, shardRoot))); e != nil {
					t.Fatal(e)
				}
				if res := runHarnessShard(t, fresh, "check", "collect"); res.Code != 0 {
					t.Fatal(res)
				}
				wantPass(t, checkJSON(t, fresh))
			})
		}
	}
}
