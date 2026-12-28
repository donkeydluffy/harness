package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestHistoricalScriptsV2_AC_114_1_N1_AC_114_1_E1_AC_114_1_B1(t *testing.T) {
	t.Parallel()
	evidenceProject(t)
	const rev = "f334515afae5dc9c5a22ba60f32bf30fda94869f"
	for _, kind := range []string{"rebind", "wrapped", "ordinary"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			fixturePath := filepath.Join("internal/app/testdata/evidence264", rev[:7]+"-"+kind+".json")
			rawFixture := readFile(t, repoRoot, fixturePath)
			var files map[string]string
			if e := json.Unmarshal([]byte(rawFixture), &files); e != nil || files["revision"] != rev {
				t.Fatalf("加载历史样本失败 %s: %v", fixturePath, e)
			}
			rec := workspace.IntegrationPath("go")
			var r workspace.IntegrationRun
			if e := json.Unmarshal([]byte(files[rec]), &r); e != nil || r.RunID == "" || !r.Complete || r.SourceHash == "" || r.CommandHash == "" || r.ConfigHash == "" || r.TestHash == "" || len(r.Reports) != 1 || r.Reports[0].Hash != workspace.Digest([]byte(files[goOutput])) {
				t.Fatalf("历史样本结构不完整 %s: %v %+v", kind, e, r)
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
				// N1：普通测试命令的历史有效记录升级后继续直接通过。
				wantPass(t, checkJSON(t, d, "test.02", "task.08"))
				wantPass(t, checkJSON(t, d))
				if res := runHarnessShard(t, dst, "check", "collect"); res.Code != 0 {
					t.Fatal(res)
				}
				wantPass(t, checkJSON(t, dst))
			} else {
				// E1：scripts-v1 历史重绑/包装记录在脚本字节未变时，本地 test.02、task.08、全量检查与独立检出 collect 均须拒绝。
				checkEvidenceBlocked(t, d, "输入或命令已变化")
				full := checkJSON(t, d)
				wantViolation(t, full, "test.02", "输入或命令已变化")
				wantViolation(t, full, "task.08", "输入或命令已变化")
				if c := runHarnessShard(t, dst, "check", "collect"); c.Code == 0 || !strings.Contains(c.Stdout+c.Stderr, "分片运行记录失效") || exists(dst, goOutput) {
					t.Fatalf("collect 应拒绝 scripts-v1 分片 %s: %+v exists=%v", kind, c, exists(dst, goOutput))
				}

				// B1：清空或手工改写摘要（configHash/commandHash）不可绕过跨版本 scripts-v2 校验。
				for _, mutate := range []func(*workspace.IntegrationRun){
					func(x *workspace.IntegrationRun) { x.ConfigHash = "" },
					func(x *workspace.IntegrationRun) { x.ConfigHash = "sha256:" + strings.Repeat("0", 64) },
					func(x *workspace.IntegrationRun) { x.CommandHash = "" },
				} {
					tampered := r
					mutate(&tampered)
					tb, _ := json.MarshalIndent(tampered, "", "  ")
					writeFile(t, d, rec, string(tb))
					checkEvidenceBlocked(t, d, "输入或命令已变化")
					writeFile(t, dst, shardRoot+"/harness-reports-go/"+rec, string(tb))
					if c := runHarnessShard(t, dst, "check", "collect"); c.Code == 0 || exists(dst, goOutput) {
						t.Fatalf("篡改摘要后 collect 仍须拒绝 %s: %+v", kind, c)
					}
				}
				// 恢复历史样本原字节并核对原样本文件未被改写。
				writeFile(t, d, rec, files[rec])
				writeFile(t, dst, shardRoot+"/harness-reports-go/"+rec, files[rec])
			}

			// 原始历史记录与分片副本字节保持不变。
			if readFile(t, repoRoot, fixturePath) != rawFixture {
				t.Fatalf("离线历史样本被改写 %s", fixturePath)
			}
			for _, p := range []string{goOutput, rec} {
				if readFile(t, d, p) != files[p] || readFile(t, dst, shardRoot+"/harness-reports-go/"+p) != files[p] {
					t.Fatalf("样本字节发生变化 %s", p)
				}
			}

			// N1：重跑后生成 scripts-v2 绑定，在独立检出完成分片汇总与全量验收。
			for _, k := range []string{"integration", "lint", "unit"} {
				if res := runHarnessShard(t, d, "check", k); res.Code != 0 {
					t.Fatal(k, res)
				}
			}
			if kind != "ordinary" {
				var updated workspace.IntegrationRun
				if e := json.Unmarshal([]byte(readFile(t, d, rec)), &updated); e != nil || updated.ConfigHash == r.ConfigHash || !updated.Complete {
					t.Fatalf("重跑后 scripts-v2 摘要应与旧版 scripts-v1 不同: old=%s new=%+v err=%v", r.ConfigHash, updated, e)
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
