package app_test

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// TestRelease263FiveBatchAcceptance 在同一候选提交上核对 Release 26 至 26.4 五批 189 例（原四批 147 + 26.4 新增 42）及 26.5 FR-120 6 例，
// 覆盖 T-453..T-458 评审整改回归、原生 Windows/WSL2 台账、阈值与 Current-Release 不变量。
func TestRelease263FiveBatchAcceptance(t *testing.T) {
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
		t.Fatalf("不得调高门禁阈值：maxFanOut=%d staleCommits=%d", snap.Config.Stability.MaxFanOut, snap.Config.StaleCommits)
	}
	if strings.TrimSpace(snap.Config.Lang("go").PlatformTests["windows"]) == "" {
		t.Fatal("harness.json 必须启用 tools.go.platformTests.windows 以汇总原生 Windows 证据")
	}

	// 1. 核对全部前置、原生验收、评审整改与跨平台分片任务均为 Done。
	for _, id := range []string{
		"T-401", "T-410", "T-430", "T-431", "T-452",
		"T-453", "T-454", "T-455", "T-456", "T-457", "T-458",
		"T-459", "T-460", "T-461", "T-462",
	} {
		if ent := snap.Project.ByID[id]; ent == nil || ent.Fields["Status"] != "Done" {
			t.Fatalf("前置/回归任务 %s 必须为 Done：%+v", id, ent)
		}
	}

	// 2. 按五批 + FR-120 精确核对 PRD 用例数（29 + 50 + 26 + 42 = 147；+ 42 = 189；+ FR-120 6 = 195）。
	collectCases := func(from, to int) []string {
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
	r26 := collectCases(92, 95)
	r261 := collectCases(96, 102)
	r262 := collectCases(103, 106)
	r263 := collectCases(107, 113)
	r264 := collectCases(114, 119)
	r265 := collectCases(120, 120)
	if len(r26) != 29 || len(r261) != 50 || len(r262) != 26 || len(r263) != 42 || len(r264) != 42 || len(r265) != 6 {
		t.Fatalf("各批次用例数异常：R26=%d R26.1=%d R26.2=%d R26.3=%d R26.4=%d R26.5=%d",
			len(r26), len(r261), len(r262), len(r263), len(r264), len(r265))
	}
	fourBatches := len(r26) + len(r261) + len(r262) + len(r263)
	fiveBatches := fourBatches + len(r264)
	if fourBatches != 147 || fiveBatches != 189 {
		t.Fatalf("汇总口径异常：four=%d(want 147) five=%d(want 189)", fourBatches, fiveBatches)
	}

	// 3. 通过 AST 扫描真实 Test 函数声明（排除台账文件自身），核对全部 195 例锚定并严防恒真自匹配地保留两个活跃 Release 1 用例。
	funcs := integrationTestFuncs(t, "release263_acceptance_integration_test.go", "release262_integration_test.go")
	all := append(append(append(append(append(append([]string{}, r26...), r261...), r262...), r263...), r264...), r265...)
	var missing []string
	for _, id := range all {
		tok := strings.NewReplacer("-", "_", "/", "_").Replace(id)
		found := false
		for fn := range funcs {
			if strings.Contains(fn, tok) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("以下用例缺少集成测试函数声明：%v", missing)
	}
	for _, keep := range []string{"TestCheck_AC_003_2_B1", "TestCheck_AC_007_1_B2"} {
		if !funcs[keep] {
			t.Fatalf("不得删除活跃用例函数 %s", keep)
		}
	}

	// 4. 覆核 T-453..T-458 关键整改防护符号与原生 Windows/WSL2 进度台账均真实在位。
	for file, symbols := range map[string][]string{
		"internal/workspace/integration_runner.go":    {"normalizeFD", "invalidateFD", "shellShortOptions"},
		"internal/workspace/integration_resources.go": {"LetClause", "mapfile"},
		"internal/gate/command.go":                    {"hasAmbiguousBSDExt", "scanSedTail", "isSimpleSedCommand"},
		"internal/app/upgrade_guidance.go":            {"checkCommandSequenceOrder", "splitDualVarSegments"},
	} {
		body := readFile(t, repoRoot, file)
		for _, sym := range symbols {
			if !strings.Contains(body, sym) {
				t.Fatalf("%s 缺少评审整改防护符号 %s", file, sym)
			}
		}
	}
	progress := readFile(t, repoRoot, "docs/progress.md")
	for _, mark := range []string{"### 2026-12-29 T-401", "### 2026-12-29 T-431", "### 2026-12-30 T-410", "### 2026-12-29 T-462"} {
		if !strings.Contains(progress, mark) {
			t.Fatalf("docs/progress.md 缺少里程碑台账 %q", mark)
		}
	}
}

// TestRelease263EndToEndRegression 在隔离项目中复核 T-453..T-458 关键防绕过与 FR-120 跨平台伪造拒绝。
func TestRelease263EndToEndRegression(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX/CLI 回归子集在 Linux/WSL2 实跑；Windows 原生 13 例由 windows_tree/windows_recovery/windows_handoff 验收")
	}
	t.Parallel()
	d := evidenceProject(t)

	// 1. T-454/T-457：sed -i '1d' -- harness.lock 必须被 gate.protect 拦截且不泄漏敏感替换文本。
	wantDeny(t, hook(t, d, "PreToolUse", bashTool("sed -i '1d' -- harness.lock")), "gate.protect")
	wantDeny(t, hook(t, d, "PreToolUse", bashTool("sed -i bak '1c\\TOPSECRET_R263_SENTINEL' internal/core/core.go")), "gate.write")
	if evLog := readFile(t, d, ".harness/events.jsonl"); strings.Contains(evLog, "TOPSECRET_R263_SENTINEL") {
		t.Fatal("拒绝日志泄漏了 BSD sed 敏感替换哨兵")
	}

	// 2. T-453/T-456：sh -l（登录 shell 短选项）在集成命令预检阶段即失败关闭，绝不执行 run.sh。
	writeFile(t, d, "run.sh", "touch ran-sentinel\nexit 0\n")
	writeFile(t, d, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"],"integrationInputs":{"go":["run.sh"]},"tools":{"go":{"test":"sh -l run.sh && go test -json ./... > .harness/reports/go.jsonl"}}}`)
	if r := runHarness(t, d, "check", "integration"); r.Code == 0 || exists(d, "ran-sentinel") || !strings.Contains(r.Stdout+r.Stderr, "无法确认") {
		t.Fatalf("T-456 sh -l 应在运行前阻断且不触发哨兵：ran=%v out=%v", exists(d, "ran-sentinel"), r)
	}

	// 3. FR-120：已配置 platformTests.<otherOS> 时，在非目标 OS 伪造执行必须命中跨 OS 不一致校验而非缺配置。
	otherOS := "windows"
	if runtime.GOOS == "windows" {
		otherOS = "darwin"
	}
	writeFile(t, d, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"],"tools":{"go":{"test":"go test -json ./... > .harness/reports/go.jsonl","platformTests":{"`+otherOS+`":"go test -json ./... > .harness/reports/go-`+otherOS+`.jsonl"}}}}`)
	if r := runHarness(t, d, "check", "integration", "--lang", "go", "--platform", otherOS); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "不一致") {
		t.Fatalf("跨 OS 伪造执行 --platform %s 应命中不一致拦截：%v", otherOS, r)
	}
}
