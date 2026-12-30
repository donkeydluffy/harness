package app_test

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestRelease264_AC_118_2_N1_AC_118_2_E1_AC_118_2_B1(t *testing.T) {
	t.Run("N1_design_alignment", func(t *testing.T) {
		// 1. AST 与 Exporter 核验 MOD-11 的 denialDetail 保持包内私有，未暴露出模块公开导出面
		gateSrc := readFile(t, repoRoot, "internal/gate/gate.go")
		fset := token.NewFileSet()
		af, err := parser.ParseFile(fset, "internal/gate/gate.go", gateSrc, 0)
		if err != nil {
			t.Fatalf("解析 internal/gate/gate.go 失败：%v", err)
		}
		var sawPrivate, sawExported, sawDetailField bool
		for _, decl := range af.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				switch ts.Name.Name {
				case "denialDetail":
					sawPrivate = !ast.IsExported(ts.Name.Name)
				case "DenialDetail":
					sawExported = true
				case "Decision":
					st, ok := ts.Type.(*ast.StructType)
					if !ok {
						continue
					}
					for _, fld := range st.Fields.List {
						for _, nm := range fld.Names {
							if nm.Name != "Detail" {
								continue
							}
							se, ok := fld.Type.(*ast.StarExpr)
							id, ok2 := se.X.(*ast.Ident)
							if ok && ok2 && id.Name == "denialDetail" && fld.Tag != nil && fld.Tag.Value == "`json:\"-\"`" {
								sawDetailField = true
							}
						}
					}
				}
			}
		}
		if !sawPrivate || sawExported || !sawDetailField {
			t.Fatalf("MOD-11 denialDetail 私有边界不符：private=%v exported=%v detailField=%v", sawPrivate, sawExported, sawDetailField)
		}
		exp, ok := lang.ExporterFor("internal/gate/gate.go")
		if !ok {
			t.Fatal("缺少 Go Exporter")
		}
		for _, sym := range exp.Exports("internal/gate/gate.go", []byte(gateSrc)) {
			if strings.EqualFold(sym.Name, "DenialDetail") {
				t.Fatalf("MOD-11 公开导出面不得暴露 %s", sym.Name)
			}
		}

		// 2. 核验 MOD-11、MOD-02、FLOW-49、FLOW-50 与 formats.md 契约同步一致且静态规则零违规
		mod11 := readFile(t, repoRoot, "docs/architecture/modules/MOD-11-gate.md")
		for _, want := range []string{"*denialDetail", "type denialDetail struct", `json:"-"`, "AC-117-1"} {
			if !strings.Contains(mod11, want) {
				t.Fatalf("MOD-11-gate.md 缺少同步描述 %q", want)
			}
		}
		if strings.Contains(mod11, "type DenialDetail") {
			t.Fatal("MOD-11-gate.md 不应将私有 denialDetail 写作公开 DenialDetail")
		}
		mod02 := readFile(t, repoRoot, "docs/architecture/modules/MOD-02-app.md")
		for _, want := range []string{"HARNESS_SHARD_ID", "HARNESS_SHARD_ROOT", "AC-118-1", "scripts-v2", "私有拒绝诊断"} {
			if !strings.Contains(mod02, want) {
				t.Fatalf("MOD-02-app.md 缺少同步描述 %q", want)
			}
		}
		flows := readFile(t, repoRoot, "docs/architecture/flows.md")
		for _, want := range []string{"### FLOW-49", "### FLOW-50", "AC-118-1", "denialDetail", "10,000+"} {
			if !strings.Contains(flows, want) {
				t.Fatalf("flows.md 缺少同步描述 %q", want)
			}
		}
		wantPass(t, checkJSON(t, repoRoot, "arch.01", "arch.02", "arch.03", "arch.04", "if", "trace", "doc"))

		// 3. 在隔离 Git 仓库验证 doc.05：超过默认 10 次代码提交后告警，实质同步设计文档后告警立即消除（不放宽 staleCommits）
		d := writeTree(t, map[string]string{
			"harness.json":                             `{"languages":["go"],"sourcePaths":["internal/**"]}`,
			"docs/PRD.md":                              "# PRD\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 核心\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 行为。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 异常\n",
			"docs/architecture/overview.md":            "# 架构\n\n- Status: Approved\n\n### MOD-01 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Core: false\n- Coverage: 60\n",
			"docs/architecture/modules/MOD-01-core.md": "# MOD-01 core\n\n- Status: Approved\n\n### IF-001 Run\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\nfunc Run() error\n```\n",
			"internal/core/core.go":                    "package core\n\n// harness:IF-001\nfunc Run() error { return nil }\n",
		})
		r23Git(t, d, "init", "-q", "-b", "main")
		r23CommitAll(t, d, "init")
		for i := 1; i <= 11; i++ {
			writeFile(t, d, "internal/core/core.go", fmt.Sprintf("package core\n\n// v%d\n// harness:IF-001\nfunc Run() error { return nil }\n", i))
			r23CommitAll(t, d, fmt.Sprintf("touch %d", i))
		}
		repBefore, err := app.Check(d, app.CheckOptions{Rules: []string{"doc.05"}})
		if err != nil || len(repBefore.Violations) != 0 || len(repBefore.Warnings) != 1 || repBefore.Warnings[0].Rule != "doc.05" {
			t.Fatalf("同步设计前应出现 1 条 doc.05 告警，实际：%v %+v", err, repBefore)
		}
		writeFile(t, d, "docs/architecture/modules/MOD-01-core.md", readFile(t, d, "docs/architecture/modules/MOD-01-core.md")+"\n同步最新运行与语义校验契约。\n")
		r23CommitAll(t, d, "sync design")
		repAfter, err := app.Check(d, app.CheckOptions{Rules: []string{"doc.05"}})
		if err != nil || len(repAfter.Violations) != 0 || len(repAfter.Warnings) != 0 {
			t.Fatalf("实质同步设计文档后 doc.05 告警应消除，实际：%v %+v", err, repAfter)
		}
	})

	t.Run("E1_block_export", func(t *testing.T) {
		const baseGate = `package gate

type denialDetail struct{ Cause, Task, Target string }

type Decision struct {
	Detail *denialDetail ` + "`json:\"-\"`" + `
	Allow  bool
}

// harness:IF-017
func Decide() Decision { return Decision{Allow: true} }
`
		d := writeTree(t, map[string]string{
			"harness.json":                             `{"languages":["go"],"sourcePaths":["internal/**"]}`,
			"docs/PRD.md":                              "# PRD\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 门禁\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 门禁。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 异常\n",
			"docs/architecture/overview.md":            "# 架构\n\n- Status: Approved\n\n### MOD-11 gate\n- Status: Active\n- Paths: internal/gate/**\n- Public: internal/gate/gate.go\n- Depends:\n- Interfaces: IF-017\n- Covers: FR-001\n- Core: true\n- Coverage: 90\n",
			"docs/architecture/modules/MOD-11-gate.md": "# MOD-11 gate\n\n- Status: Approved\n\n### IF-017 Decide\n- Module: MOD-11\n- Covers: FR-001\n\n```go\n// IF-017\ntype denialDetail struct{ Cause, Task, Target string }\ntype Decision struct {\n\tDetail *denialDetail `json:\"-\"`\n\tAllow  bool\n}\nfunc Decide() Decision\n```\n",
			"docs/tasks.md":                            "# 任务列表\n\n- Status: Approved\n\n### T-001 修复门禁\n- Status: InProgress\n- Covers: FR-001\n- Design: MOD-11, IF-017\n- Scope: internal/gate/**\n\n保持私有边界。\n",
			"internal/gate/gate.go":                    baseGate,
		})
		r23Git(t, d, "init", "-q", "-b", "main")
		r23MustRun(t, d, "snapshot")
		r23CommitAll(t, d, "base")
		wantPass(t, checkJSON(t, d, "if"))

		// 1. 未登记契约即将私有 denialDetail 导出为 DenialDetail -> if.05 必须阻断
		exported := strings.ReplaceAll(baseGate, "denialDetail", "DenialDetail")
		writeFile(t, d, "internal/gate/gate.go", exported)
		wantViolation(t, checkJSON(t, d, "if.05"), "if.05", "DenialDetail")

		// 2. Kind: fix 任务即使附加锚点也禁止扩大 Public 导出面 -> if.05 必须阻断
		writeFile(t, d, "docs/tasks.md", strings.Replace(readFile(t, d, "docs/tasks.md"), "- Status: InProgress", "- Status: InProgress\n- Kind: fix", 1))
		writeFile(t, d, "internal/gate/gate.go", strings.Replace(exported, "type DenialDetail", "// harness:IF-017\ntype DenialDetail", 1))
		wantViolation(t, checkJSON(t, d, "if.05"), "if.05", "DenialDetail")

		// 3. 修改受锚定接口签名以暴露 *DenialDetail -> if.02（快照漂移）与快照刷新后的 if.03（设计签名漂移）均须阻断
		mutSig := strings.Replace(exported, "func Decide() Decision { return Decision{Allow: true} }", "func Decide() (Decision, *DenialDetail) { return Decision{Allow: true}, nil }", 1)
		writeFile(t, d, "internal/gate/gate.go", mutSig)
		wantViolation(t, checkJSON(t, d, "if.02"), "if.02", "IF-017")
		r23MustRun(t, d, "snapshot")
		wantViolation(t, checkJSON(t, d, "if.03"), "if.03", "IF-017")
	})

	t.Run("B1_evolution_window", func(t *testing.T) {
		snap, err := workspace.Load(repoRoot, workspace.LoadOptions{})
		if err != nil {
			t.Fatalf("加载当前仓库失败：%v", err)
		}
		if snap.Config.Stability.MaxFanOut != 11 || snap.Config.StaleCommits != 10 {
			t.Fatalf("不得调高结构或过期阈值：maxFanOut=%d staleCommits=%d", snap.Config.Stability.MaxFanOut, snap.Config.StaleCommits)
		}
		if prd := snap.Doc("docs/PRD.md"); prd == nil {
			t.Fatalf("缺少 docs/PRD.md")
		} else if cur, err := strconv.Atoi(strings.TrimSpace(prd.Header["Current-Release"])); err != nil || cur < 26 {
			t.Fatalf("Current-Release 应 >= 26，实际：%+v", prd.Header["Current-Release"])
		}
		if t401 := snap.Project.ByID["T-401"]; t401 == nil || (t401.Fields["Status"] != "Blocked" && t401.Fields["Status"] != "InProgress" && t401.Fields["Status"] != "Done") {
			t.Fatalf("原生 Windows 任务 T-401 状态异常：%+v", t401)
		}
		for _, id := range []string{"T-410", "T-431", "T-432"} {
			if ent := snap.Project.ByID[id]; ent == nil || (ent.Fields["Status"] != "Todo" && ent.Fields["Status"] != "InProgress" && ent.Fields["Status"] != "Done") {
				t.Fatalf("原生后续任务 %s 状态异常：%+v", id, ent)
			}
		}

		evPath := filepath.Join(repoRoot, filepath.FromSlash(metrics.EventsFile))
		beforeInfo, _ := os.Stat(evPath)

		rEvo := runHarness(t, repoRoot, "stats", "--evolution", "--commits", "200", "--format", "json")
		if rEvo.Code != 0 {
			t.Fatalf("stats --evolution 失败：%+v", rEvo)
		}
		var evo metrics.EvolutionReport
		if err := json.Unmarshal([]byte(rEvo.Stdout), &evo); err != nil {
			t.Fatalf("解析演进 JSON 失败：%v\n%s", err, rEvo.Stdout)
		}
		if evo.WindowCommits != 200 || evo.Samples < 10 {
			t.Fatalf("200 提交窗口演进样本异常：window=%d samples=%d", evo.WindowCommits, evo.Samples)
		}
		byMod := map[string]metrics.ModuleEvolution{}
		for _, m := range evo.Modules {
			byMod[m.Module] = m
		}
		for _, id := range []string{"MOD-01", "MOD-02", "MOD-05", "MOD-09", "MOD-11", "MOD-13", "MOD-14", "MOD-16"} {
			if _, ok := byMod[id]; !ok {
				t.Fatalf("演进报告缺少基线复评模块 %s", id)
			}
		}
		if byMod["MOD-02"].FanOut > 11 || byMod["MOD-05"].FanOut > 11 {
			t.Fatalf("MOD-02/MOD-05 扇出不得超过上限 11：MOD-02=%d MOD-05=%d", byMod["MOD-02"].FanOut, byMod["MOD-05"].FanOut)
		}
		for _, cp := range evo.Couplings {
			if cp.Implicit || cp.CrossOwner {
				t.Fatalf("出现未预期的隐性或跨 Owner 耦合：%+v", cp)
			}
		}

		rQual := runHarness(t, repoRoot, "trace", "--quality", "--format", "json")
		if rQual.Code != 0 {
			t.Fatalf("trace --quality 失败：%+v", rQual)
		}
		var qual struct {
			Groups []struct {
				Attribute string `json:"attribute"`
				Items     []struct {
					ID      string   `json:"id"`
					Fitness []string `json:"fitness"`
					Status  string   `json:"status"`
				} `json:"items"`
			} `json:"groups"`
		}
		if err := json.Unmarshal([]byte(rQual.Stdout), &qual); err != nil {
			t.Fatalf("解析质量场景 JSON 失败：%v", err)
		}
		totalNFR := 0
		for _, g := range qual.Groups {
			if g.Attribute == "" || g.Attribute == "Uncategorized" {
				t.Fatalf("存在未分类质量场景分组：%q", g.Attribute)
			}
			for _, it := range g.Items {
				if len(it.Fitness) == 0 || it.Status == "unbound" || it.Status == "manual" {
					t.Fatalf("质量场景 %s 缺少有效适应度函数绑定：status=%s fitness=%v", it.ID, it.Status, it.Fitness)
				}
				// 绑定 test.02 或 arch.05 的质量场景读取正在写入中的 .harness/reports/go.jsonl，
				// 在 check integration 自身执行期间可呈 fail；未依赖运行中测试报告的场景恒为 pass。
				if !contains(it.Fitness, "test.02") && !contains(it.Fitness, "arch.05") && it.Status != "pass" {
					t.Fatalf("静态质量场景 %s 状态非 pass：%s", it.ID, it.Status)
				}
				totalNFR++
			}
		}
		if totalNFR < 9 {
			t.Fatalf("质量场景总数不足预期（>=9）：%d", totalNFR)
		}

		wantPass(t, checkJSON(t, repoRoot, "evo"))
		if beforeInfo != nil {
			afterInfo, err := os.Stat(evPath)
			if err != nil || afterInfo.Size() < beforeInfo.Size() {
				t.Fatalf("事件日志不得被清空或截断：before=%d after=%v err=%v", beforeInfo.Size(), afterInfo, err)
			}
		}
	})
}

// TestRelease264Workflow 串联验证 Release 26.4 非原生核心链路（FLOW-47 至 FLOW-51）。
func TestRelease264Workflow(t *testing.T) {
	// 1. FLOW-47 / AC-114-1：真实旧版 scripts-v1 样本在本地与汇总均被拒绝，重跑生成 scripts-v2 后独立检出通过
	var sample map[string]string
	if err := json.Unmarshal([]byte(readFile(t, repoRoot, "internal/app/testdata/evidence264/f334515-rebind.json")), &sample); err != nil {
		t.Fatal(err)
	}
	dHist, freshHist := historicalProject(t, sample), historicalProject(t, sample)
	for p, b := range sample {
		if strings.HasPrefix(p, ".harness/reports/") {
			writeFile(t, dHist, p, b)
		}
	}
	checkEvidenceBlocked(t, dHist, "输入或命令已变化")
	for _, k := range []string{"integration", "lint", "unit"} {
		if r := runHarnessShard(t, dHist, "check", k); r.Code != 0 {
			t.Fatalf("重跑 %s 失败：%+v", k, r)
		}
	}
	if err := os.CopyFS(filepath.Join(freshHist, shardRoot), os.DirFS(filepath.Join(dHist, shardRoot))); err != nil {
		t.Fatal(err)
	}
	if r := runHarnessShard(t, freshHist, "check", "collect"); r.Code != 0 {
		t.Fatalf("scripts-v2 分片汇总失败：%+v", r)
	}
	wantPass(t, checkJSON(t, freshHist))

	// 2. FLOW-47 / AC-115-1：强制覆盖重定向 >| 符号链接越界与缺失目录前缀折叠在工具启动前拒绝，零哨兵且仓外原件不变
	extDir := t.TempDir()
	writeFile(t, extDir, "go.jsonl", "untouched")
	dClob := reportProject(t, goJSONCommand)
	if err := os.Symlink(extDir, filepath.Join(dClob, "link")); err != nil {
		t.Fatal(err)
	}
	for _, badCmd := range []string{
		"echo ran > sentinel.txt; go test -json ./... >| link/go.jsonl",
		"echo ran > sentinel.txt; go test -json ./... >| missing/../.harness/reports/go.jsonl",
	} {
		cfgBytes, err := json.Marshal(map[string]any{
			"languages": []string{"go"},
			"tools":     map[string]any{"go": map[string]string{"test": badCmd}},
		})
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, dClob, "harness.json", string(cfgBytes))
		if r := runHarness(t, dClob, "check", "integration"); r.Code == 0 || exists(dClob, "sentinel.txt") || readFile(t, extDir, "go.jsonl") != "untouched" {
			t.Fatalf("非法 >| 重定向应在启动前拒绝(%s)：%+v", badCmd, r)
		}
	}

	// 3. FLOW-50 / AC-117-1 & AC-117-3：BSD sed 敏感替换文本不落盘 + 万级路径事件可读可统计
	const sedSentinel = "rollup-sed-privacy-marker"
	dGate := gateDir(t, true, activeTasks)
	code, stdout, stderr := runGateRaw(t, dGate, "claudecode", "PreToolUse", claudeBash(dGate, `sed -i '' 's/old/`+sedSentinel+`/g' other/b.go`))
	if code != 0 || !strings.Contains(stdout, `"permissionDecision":"deny"`) || !strings.Contains(stderr, "[gate.write]") {
		t.Fatalf("BSD sed 越界应拒绝：code=%d out=%s err=%s", code, stdout, stderr)
	}
	if strings.Contains(readFile(t, dGate, metrics.EventsFile), sedSentinel) {
		t.Fatal("拒绝日志泄漏了 BSD sed 替换文本")
	}
	if ev := latestDenial(t, dGate); len(ev.Denials) != 1 || ev.Denials[0].Target != "other/b.go" {
		t.Fatalf("BSD sed 拒绝目标应为 other/b.go：%+v", ev)
	}
	paths := make([]string, 10000)
	for i := range paths {
		paths[i] = fmt.Sprintf("internal/api/mod_%02d/file_%05d.go", i%20, i)
	}
	if err := metrics.Append(dGate, metrics.Event{At: time.Now().UTC(), Trigger: "gate:PreToolUse", Blocked: true, Rules: []string{"gate.write"}, Files: paths, Millis: 5}); err != nil {
		t.Fatalf("追加万级路径事件失败：%v", err)
	}
	evs, err := metrics.Read(dGate, time.Time{})
	if err != nil || len(evs) < 2 || len(evs[len(evs)-1].Files) != 10000 {
		t.Fatalf("万级路径事件读取异常：err=%v len=%d", err, len(evs))
	}

	// 4. FLOW-49 / AC-118-1：升级预演检出变量用途交换且不覆盖用户语言文档
	dUpg := initMultiLangUpgradeRepo(t, "github")
	origDoc := readFile(t, dUpg, "docs/lang/go.md")
	swapped := strings.Replace(origDoc,
		"所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。",
		"所有作业共用流水线标识 `HARNESS_SHARD_ROOT`。可选的 `HARNESS_SHARD_ID` 仅限定暂存分片的检出根目录。", 1)
	writeFile(t, dUpg, "docs/lang/go.md", swapped)
	r23CommitAll(t, dUpg, "swap-vars")
	rDry := r23MustRun(t, dUpg, "upgrade", "--ci-version", "0.23.0", "--dry-run", "--json")
	g := decodeUpgradeGuidance(t, rDry.Stdout)
	if len(g.Guidance) == 0 || g.Guidance[0].Path != "docs/lang/go.md" || readFile(t, dUpg, "docs/lang/go.md") != swapped {
		t.Fatalf("升级预演应检出变量互换并保留用户文档：%+v", g)
	}

	// 5. FLOW-51 / AC-119-1：本仓库接口快照与源码锚点零漂移
	snap, err := workspace.Load(repoRoot, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if string(workspace.FormatInterfaces(snap.ExtractInterfaces())) != readFile(t, repoRoot, "docs/architecture/interfaces.txt") {
		t.Fatal("docs/architecture/interfaces.txt 与当前源码锚点存在未登记漂移")
	}
}
