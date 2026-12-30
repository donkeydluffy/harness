package app_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// integrationTestFuncs 通过 Go AST 扫描 internal/ 下全部 *_integration_test.go 的顶层 Test 函数名（排除指定台账文件自身）。
func integrationTestFuncs(t *testing.T, exclude ...string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	fset := token.NewFileSet()
	if err := filepath.WalkDir(filepath.Join(repoRoot, "internal"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), "_integration_test.go") || slices.Contains(exclude, d.Name()) {
			return err
		}
		af, e := parser.ParseFile(fset, p, nil, 0)
		if e != nil {
			return e
		}
		for _, decl := range af.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
				out[fn.Name.Name] = true
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestRelease262Workflow 在独立项目中串联包装脚本改选、递归输出、分片还原、旧证据阻断与修复重跑（AC-103..AC-106）。
func TestRelease262Workflow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell/pytest 模板串联在 Linux/WSL2 实跑；Windows 原生 6 例由 windows_tree/windows_recovery 验收")
	}
	t.Parallel()
	for _, ci := range []string{"github", "gitlab"} {
		t.Run(ci, func(t *testing.T) {
			t.Parallel()
			repo, yaml := transportProject(t, ci, true, true)
			writeFile(t, repo, "a.sh", "exit 0\n")
			writeFile(t, repo, "b.sh", "exit 0\n")
			editFile(t, repo, "harness.json", `"languages":[`, `"integrationInputs":{"go":["a.sh","b.sh"]},"languages":[`)
			editFile(t, repo, "harness.json", "mkdir -p out/nested/deep", `env SCRIPT=a.sh sh -c 'sh \"$SCRIPT\"' && mkdir -p out/nested/deep`)
			addCHG(t, repo, "| CHG-002 | 2026-12-29 | 修改 | harness.json | 包装脚本串联 |")
			r23MustRun(t, repo, "lock")
			r23MustRun(t, repo, "check", "integration")
			wantPass(t, checkJSON(t, repo, "test.02", "cfg.02"))

			// 1. 修改被包装脚本 a.sh 必须令旧证据失效，复跑反映真实退出码并在修复后恢复通过。
			writeFile(t, repo, "a.sh", "exit 7\n")
			wantViolation(t, checkJSON(t, repo, "test.02"), "test.02", "测试输入或命令已变化")
			if r := runHarness(t, repo, "check", "integration"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "退出码 7") {
				t.Fatalf("脚本退出 7 应阻断集成检查：%v", r)
			}
			writeFile(t, repo, "a.sh", "exit 0\n")
			r23MustRun(t, repo, "check", "integration")
			wantPass(t, checkJSON(t, repo, "test.02"))

			// 2. 改选包装脚本至 b.sh（修改命令），旧证据再次失效，修复重跑后进入分片传输与干净检出汇总。
			editFile(t, repo, "harness.json", "SCRIPT=a.sh", "SCRIPT=b.sh")
			addCHG(t, repo, "| CHG-003 | 2026-12-29 | 修改 | harness.json | 改选包装脚本 b.sh |")
			r23MustRun(t, repo, "lock")
			wantViolation(t, checkJSON(t, repo, "test.02"), "test.02", "测试输入或命令已变化")
			r23MustRun(t, repo, "check", "integration")
			_ = os.RemoveAll(filepath.Join(repo, "out"))
			_ = os.RemoveAll(filepath.Join(repo, ".harness/reports"))
			r23CommitAll(t, repo, "release262-workflow")

			// 3. 按生成 CI 分片命令产出递归报告与记录；修改 b.sh 后分片汇总整组拒绝且零写入；干净检出完整还原通过全量检查。
			parts := transportJobsEnv(t, repo, ci, yaml, "release262")
			stale := restoreShardsNoEnv(t, repo, parts)
			staleEnv := []string{"HARNESS_SHARD_ID=release262", "HARNESS_SHARD_ROOT=" + stale}
			writeFile(t, stale, "b.sh", "exit 7\n")
			if r := runHarnessEnv(t, stale, staleEnv, "check", "collect"); r.Code == 0 || exists(stale, deepPyOutput) || exists(stale, customOutput) {
				t.Fatalf("脚本过期分片应整组拒绝且零写入：%v", r)
			}

			clean := restoreShardsNoEnv(t, repo, parts)
			cleanEnv := []string{"HARNESS_SHARD_ID=release262", "HARNESS_SHARD_ROOT=" + clean}
			r23MustRunEnv(t, clean, cleanEnv, "check", "collect", "--json")
			r23MustRunEnv(t, clean, cleanEnv, "check", "smoke")
			wantPass(t, checkJSONEnv(t, clean, cleanEnv))
		})
	}
}

// TestRelease262ThreeBatchLedger 核对 Release 26（29）+ 26.1（50）+ 26.2（26）共 105 例静/动态追溯、doc.05、阈值不变量与近 200 次提交演进边界。
func TestRelease262ThreeBatchLedger(t *testing.T) {
	t.Parallel()
	snap, err := workspace.Load(repoRoot, workspace.LoadOptions{})
	if err != nil {
		t.Fatalf("加载仓库快照失败：%v", err)
	}
	if prd := snap.Doc("docs/PRD.md"); prd == nil {
		t.Fatalf("缺少 docs/PRD.md")
	} else if cur, err := strconv.Atoi(strings.TrimSpace(prd.Header["Current-Release"])); err != nil || cur < 26 {
		t.Fatalf("Current-Release 必须 >= 26：%+v", prd.Header["Current-Release"])
	}
	if snap.Config.Stability.MaxFanOut != 11 || snap.Config.StaleCommits != 10 {
		t.Fatalf("不得修改门禁阈值：maxFanOut=%d staleCommits=%d", snap.Config.Stability.MaxFanOut, snap.Config.StaleCommits)
	}
	for _, id := range []string{"T-401", "T-409", "T-431"} {
		if ent := snap.Project.ByID[id]; ent == nil || ent.Fields["Status"] != "Done" {
			t.Fatalf("前置与原生任务 %s 必须为 Done：%+v", id, ent)
		}
	}

	// 1. 统计三批需求全部活跃用例（29 + 50 + 26 = 105）并核对每条用例在源码中均有集成测试锚定。
	countBatch := func(from, to int) []string {
		var ids []string
		for n := from; n <= to; n++ {
			req := snap.Project.ByID[fmt.Sprintf("FR-%03d", n)]
			if req == nil || req.Fields["Status"] != "Active" {
				t.Fatalf("缺少 Active 需求 FR-%03d", n)
			}
			for _, it := range req.Items {
				for _, c := range it.Children {
					if !workspace.CaseRemoved(c.Text) {
						ids = append(ids, c.ID)
					}
				}
			}
		}
		return ids
	}
	r26, r261, r262 := countBatch(92, 95), countBatch(96, 102), countBatch(103, 106)
	if len(r26) != 29 || len(r261) != 50 || len(r262) != 26 {
		t.Fatalf("三批用例数异常：R26=%d(want 29) R26.1=%d(want 50) R26.2=%d(want 26)", len(r26), len(r261), len(r262))
	}
	all := make([]string, 0, 105)
	all = append(all, r26...)
	all = append(all, r261...)
	all = append(all, r262...)
	if len(all) != 105 {
		t.Fatalf("三批合计数异常：%d", len(all))
	}

	// 通过 AST 扫描全部 *_integration_test.go 的真实 Test 函数声明（排除自身），确认 105 例均有测试函数锚定。
	funcs := integrationTestFuncs(t, "release262_integration_test.go", "release263_acceptance_integration_test.go")
	var missing []string
	for _, id := range all {
		token := strings.NewReplacer("-", "_", "/", "_").Replace(id)
		found := false
		for fn := range funcs {
			if strings.Contains(fn, token) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("以下三批用例缺少集成测试函数声明：%v", missing)
	}

	// 2. 核对原生 Windows 台账证据（T-401 与 T-431 进度记录）及 doc.05 / cfg.02。
	progress := readFile(t, repoRoot, "docs/progress.md")
	for _, marker := range []string{"### 2026-12-29 T-401", "### 2026-12-29 T-431", "TestWindowsLate_AC_104_1", "RLDWKYQCH62PLAGDZFKLXLCBVH"} {
		if !strings.Contains(progress, marker) {
			t.Fatalf("docs/progress.md 缺少原生 Windows 验收证据标记 %q", marker)
		}
	}
	rep, err := app.Check(repoRoot, app.CheckOptions{Rules: []string{"doc.05", "cfg.02"}})
	if err != nil || len(rep.Violations) != 0 {
		t.Fatalf("doc.05/cfg.02 应 0 违规：err=%v v=%+v", err, rep.Violations)
	}
	for _, w := range rep.Warnings {
		if w.Rule == "doc.05" && (strings.Contains(w.File, "MOD-02") || strings.Contains(w.File, "MOD-09")) {
			t.Fatalf("MOD-02/MOD-09 不应残留未同步 doc.05 告警：%+v", w)
		}
	}
}
