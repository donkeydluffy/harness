package app

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func buildPlatformEmitter(t *testing.T, dir string) (string, string) {
	t.Helper()
	src := filepath.Join(t.TempDir(), "emit.go")
	code := `package main
import (
	"fmt"
	"os"
)
func main() {
	switch os.Args[1] {
	case "main":
		fmt.Print("<testsuite><testcase name='TestA_IF_001'/><testcase name='TestMain_AC_001_1_N1'/><testcase name='TestPlat_AC_001_1_E1'><skipped/></testcase><testcase name='TestBoth_AC_001_1_B1'/></testsuite>")
	case "plat":
		fmt.Print("<testsuite><testcase name='TestMain_AC_001_1_N1'><skipped/></testcase><testcase name='TestPlat_AC_001_1_E1'/><testcase name='TestBoth_AC_001_1_B1'><skipped/></testcase></testsuite>")
	case "main-skip":
		fmt.Print("<testsuite><testcase name='TestA_IF_001'/><testcase name='TestMain_AC_001_1_N1'/><testcase name='TestPlat_AC_001_1_E1'><skipped/></testcase><testcase name='TestBoth_AC_001_1_B1'><skipped/></testcase></testsuite>")
	case "all":
		fmt.Print("<testsuite><testcase name='TestA_IF_001'/><testcase name='TestMain_AC_001_1_N1'/><testcase name='TestPlat_AC_001_1_E1'/><testcase name='TestBoth_AC_001_1_B1'/></testsuite>")
	case "fail":
		fmt.Print("<testsuite><testcase name='TestPlat_AC_001_1_E1'><failure message='boom'/></testcase></testsuite>")
		os.Exit(1)
	}
}`
	if err := os.WriteFile(src, []byte(code), 0o644); err != nil {
		t.Fatal(err)
	}
	name := "emit"
	if runtime.GOOS == "windows" {
		name = "emit.exe"
	}
	bin := filepath.Join(dir, name)
	if out, err := exec.Command("go", "build", "-o", bin, src).CombinedOutput(); err != nil {
		t.Fatalf("build emitter: %v\n%s", err, out)
	}
	if _, err := exec.LookPath("sh"); err == nil {
		return "./" + name, name
	}
	return name, name
}

func makePlatformRepo(t *testing.T, emit, binName string, binBytes []byte, plat, mainMode, platMode, platOut string) string {
	t.Helper()
	dir := approvedRepo(t, "func A() error", "func A() error", "### T-001 实现核心\n- Status: Done\n- Covers: AC-001-1\n- Design: MOD-01, IF-001\n- Scope: internal/a/**\n- Depends:\n")
	tools := map[string]any{"test": emit + " " + mainMode + " > .harness/reports/go.xml"}
	if plat != "" && platMode != "" {
		tools["platformTests"] = map[string]string{plat: emit + " " + platMode + " > " + platOut}
	}
	cfg, _ := json.Marshal(map[string]any{
		"languages": []string{"go"}, "sourcePaths": []string{"internal/**"},
		"start": "none: fixture", "tools": map[string]any{"go": tools},
	})
	prdRaw, _ := os.ReadFile(filepath.Join(dir, "docs/PRD.md"))
	prd := strings.Replace(string(prdRaw), "- Release: 2", "- Release: 1", 1)
	prd = strings.Replace(prd, "- AC-001-1/E1: 非法输入，给出错误提示", "- AC-001-1/E1: 非法输入，给出错误提示\n  - AC-001-1/B1: 边界输入，得到期望结果", 1)
	prd = strings.TrimRight(prd, "\r\n") + "\n| CHG-001 | 2026-12-29 | 修改 | FR-001, harness.json | 平台补充测试配置 |\n"
	files := map[string]string{
		"harness.json":                     string(cfg),
		"docs/PRD.md":                      prd,
		"docs/progress.md":                 "# 进度\n\n### 2026-12-29 T-001\n- 结论：Done。\n- 遗留：无。\n",
		"internal/a/a_integration_test.go": "package a\n\nimport \"testing\"\n\nfunc TestMain_AC_001_1_N1(t *testing.T) {\n\tif err := A(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\nfunc TestPlat_AC_001_1_E1(t *testing.T) {\n\tif err := A(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\nfunc TestBoth_AC_001_1_B1(t *testing.T) {\n\tif err := A(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
		"internal/a/a_test.go":             "package a\n\nimport \"testing\"\n\nfunc TestA_IF_001(t *testing.T) {\n\tif err := A(); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	}
	for rel, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, binName), binBytes, 0o755); err != nil {
		t.Fatal(err)
	}
	if snap, err := workspace.Load(dir, workspace.LoadOptions{}); err == nil {
		if exp, err := scaffold.Expected(snap); err == nil {
			if ci, ok := exp[".github/workflows/harness.yml"]; ok {
				_ = os.WriteFile(filepath.Join(dir, ".github/workflows/harness.yml"), ci, 0o644)
			}
		}
	}
	if err := Lock(dir); err != nil {
		if ve, ok := err.(*ViolationsError); ok {
			t.Fatalf("Lock 违规：%+v", ve.Report.Violations)
		}
		t.Fatal(err)
	}
	for _, target := range []string{"prd", "docs/architecture/overview.md", "docs/architecture/modules/MOD-01-a.md", "docs/tasks.md"} {
		if err := Approve(dir, target, yesTTY{}); err != nil && err != ErrNothingPending {
			t.Fatalf("批准 %s：%v", target, err)
		}
	}
	return dir
}

func TestPlatformIntegration_AC_120_1_N1_AC_120_1_E1_AC_120_1_B1(t *testing.T) {
	plat, otherOS := runtime.GOOS, "darwin"
	if plat == "darwin" {
		otherOS = "windows"
	}
	binDir := t.TempDir()
	emit, binName := buildPlatformEmitter(t, binDir)
	binBytes, err := os.ReadFile(filepath.Join(binDir, binName))
	if err != nil {
		t.Fatal(err)
	}
	setup := func(p, mainMode, platMode, platOut string) string {
		return makePlatformRepo(t, emit, binName, binBytes, p, mainMode, platMode, platOut)
	}
	// AC-120-1/N1：主平台跳过 E1、补充平台通过 E1；仅主平台时阻断，补跑目标平台后合并通过，重跑主平台不误删补充报告。
	t.Setenv("HARNESS_SHARD_ID", "")
	dir := setup(plat, "main", "plat", ".harness/reports/go-"+plat+".xml")
	if rep, err := RunPlatform(dir, "integration", "go", ""); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("主平台运行失败：%v %+v", err, rep)
	}
	if rep, err := Check(dir, CheckOptions{Rules: []string{"test.02"}}); err != nil || len(rep.Violations) == 0 {
		t.Fatalf("仅主平台时 E1 为 skipped 应阻断 test.02：%v %+v", err, rep)
	}
	if rep, err := RunPlatform(dir, "integration", "go", plat); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("补充平台运行失败：%v %+v", err, rep)
	}
	if rep, err := Run(dir, "lint", ""); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("lint 失败：%v %+v", err, rep)
	}
	if rep, err := Run(dir, "unit", ""); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("unit 失败：%v %+v", err, rep)
	}
	if rep, err := Check(dir, CheckOptions{}); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("跨平台合并后全量检查应 0 违规：%v %+v", err, rep.Violations)
	}
	platBefore, _ := os.ReadFile(filepath.Join(dir, ".harness/reports/go-"+plat+".xml"))
	if rep, err := RunPlatform(dir, "integration", "go", ""); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("重跑主平台失败：%v %+v", err, rep)
	}
	if platAfter, err := os.ReadFile(filepath.Join(dir, ".harness/reports/go-"+plat+".xml")); err != nil || string(platAfter) != string(platBefore) {
		t.Fatalf("重跑主平台误删或改写了平台报告：%v", err)
	}

	// AC-120-1/E1：非目标 OS 伪造执行、报告路径重叠、任一平台失败、改源码后仅重跑单侧均阻断。
	badOS := setup(otherOS, "main", "plat", ".harness/reports/go-"+otherOS+".xml")
	if rep, err := RunPlatform(badOS, "integration", "go", otherOS); err != nil || len(rep.Violations) == 0 || !strings.Contains(rep.Violations[0].Msg, "不一致") {
		t.Fatalf("非目标 OS 执行应阻断：%v %+v", err, rep)
	}
	overlap := setup(plat, "main", "plat", ".harness/reports/go.xml")
	if rep, err := RunPlatform(overlap, "integration", "go", plat); err != nil || len(rep.Violations) == 0 || !strings.Contains(rep.Violations[0].Msg, "冲突") {
		t.Fatalf("报告路径重叠应阻断：%v %+v", err, rep)
	}
	failDir := setup(plat, "main", "fail", ".harness/reports/go-"+plat+".xml")
	if rep, err := RunPlatform(failDir, "integration", "go", plat); err != nil || len(rep.Violations) == 0 || !strings.Contains(rep.Violations[0].Msg, "platformTests."+plat) {
		t.Fatalf("补充平台失败应阻断并指明 platformTests.%s：%v %+v", plat, err, rep)
	}
	if rep, err := Check(failDir, CheckOptions{Rules: []string{"test.02"}}); err != nil || len(rep.Violations) == 0 {
		t.Fatalf("补充平台失败后只读验收亦须阻断：%v %+v", err, rep)
	}
	_ = os.WriteFile(filepath.Join(dir, "internal/a/a.go"), []byte("package a\n\n// harness:IF-001\nfunc A() error { return nil }\n// changed\n"), 0o644)
	if rep, err := RunPlatform(dir, "integration", "go", ""); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("改源码后重跑主平台失败：%v %+v", err, rep)
	}
	if rep, err := Check(dir, CheckOptions{Rules: []string{"test.02"}}); err != nil || len(rep.Violations) == 0 || !strings.Contains(rep.Violations[0].Msg, "--platform "+plat) {
		t.Fatalf("仅重跑单侧后另一平台记录过期应阻断并提示 --platform %s：%v %+v", plat, err, rep)
	}

	// AC-120-1/B1：全平台均 skipped 仍阻断；未配置 platformTests 的默认单平台保持原行为。
	skipDir := setup(plat, "main-skip", "plat", ".harness/reports/go-"+plat+".xml")
	_, _ = RunPlatform(skipDir, "integration", "go", "")
	_, _ = RunPlatform(skipDir, "integration", "go", plat)
	if rep, err := Check(skipDir, CheckOptions{Rules: []string{"test.02"}}); err != nil || len(rep.Violations) == 0 || !strings.Contains(rep.Violations[0].Msg, "AC-001-1/B1") {
		t.Fatalf("全平台均为 skipped 时应阻断 AC-001-1/B1：%v %+v", err, rep)
	}
	singleDir := setup("", "all", "", "")
	if rep, err := Run(singleDir, "integration", ""); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("单平台默认运行失败：%v %+v", err, rep)
	}
	if rep, err := Check(singleDir, CheckOptions{Rules: []string{"test.02"}}); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("单平台默认验收应 0 违规：%v %+v", err, rep)
	}
}

func TestPlatformCollect_AC_120_2_N1_AC_120_2_E1_AC_120_2_B1(t *testing.T) {
	plat := runtime.GOOS
	binDir := t.TempDir()
	emit, binName := buildPlatformEmitter(t, binDir)
	binBytes, err := os.ReadFile(filepath.Join(binDir, binName))
	if err != nil {
		t.Fatal(err)
	}
	makeClean := func() string {
		return makePlatformRepo(t, emit, binName, binBytes, plat, "main", "plat", ".harness/reports/go-"+plat+".xml")
	}

	// AC-120-2/N1：启用 HARNESS_SHARD_ID，平台分片仅写 integration.manifest；正反序还原 collect 与全量验收一致。
	src := makeClean()
	t.Setenv("HARNESS_SHARD_ID", "pipe-r265-1")
	t.Setenv("HARNESS_SHARD_ROOT", src)
	for _, step := range []struct{ k, l, p string }{
		{"integration", "go", ""}, {"integration", "go", plat}, {"lint", "go", ""}, {"unit", "go", ""},
	} {
		if rep, err := RunPlatform(src, step.k, step.l, step.p); err != nil || len(rep.Violations) != 0 {
			t.Fatalf("step %+v 失败：%v %+v", step, err, rep)
		}
	}
	platShard := filepath.Join(src, ".harness/session/shards/harness-reports-go--"+plat)
	if _, err := os.Stat(filepath.Join(platShard, "integration.manifest")); err != nil {
		t.Fatalf("缺少平台分片清单：%v", err)
	}
	for _, unwanted := range []string{"lint.manifest", "unit.manifest"} {
		if _, err := os.Stat(filepath.Join(platShard, unwanted)); !os.IsNotExist(err) {
			t.Fatalf("平台补充分片不应包含 %s", unwanted)
		}
	}
	copyShards := func(dst string, order []string) {
		for _, name := range order {
			if err := os.CopyFS(filepath.Join(dst, ".harness/session/shards", name), os.DirFS(filepath.Join(src, ".harness/session/shards", name))); err != nil {
				t.Fatal(err)
			}
		}
	}
	fwd, rev := makeClean(), makeClean()
	copyShards(fwd, []string{"harness-reports-go", "harness-reports-go--" + plat})
	copyShards(rev, []string{"harness-reports-go--" + plat, "harness-reports-go"})
	digests := func(root string) map[string]string {
		out := map[string]string{}
		entries, _ := os.ReadDir(filepath.Join(root, ".harness/reports"))
		for _, e := range entries {
			b, _ := os.ReadFile(filepath.Join(root, ".harness/reports", e.Name()))
			out[e.Name()] = workspace.Digest(b)
		}
		return out
	}
	for _, d := range []string{fwd, rev} {
		if rep, err := Run(d, "collect", ""); err != nil || len(rep.Violations) != 0 {
			t.Fatalf("collect 失败：%v %+v", err, rep)
		}
		if rep, err := Check(d, CheckOptions{}); err != nil || len(rep.Violations) != 0 {
			t.Fatalf("collect 后全量检查应 0 违规：%v %+v", err, rep.Violations)
		}
	}
	df, dr := digests(fwd), digests(rev)
	if len(df) != len(dr) {
		t.Fatalf("正反序还原文件数不一致：%v vs %v", df, dr)
	}
	for k, v := range df {
		if dr[k] != v {
			t.Fatalf("正反序还原摘要不一致 %s", k)
		}
	}

	// AC-120-2/E1：标识不符、非法平台目录、输入过期、重复 RunID 与报告路径重叠均拒绝且目标零写入。
	assertZeroWrite := func(name, d, wantErr string) {
		t.Helper()
		rep, err := Run(d, "collect", "")
		if err != nil || len(rep.Violations) == 0 || !strings.Contains(rep.Violations[0].Msg, wantErr) {
			t.Fatalf("%s 应拒绝 collect 且包含 %q：err=%v rep=%+v", name, wantErr, err, rep)
		}
		if entries, err := os.ReadDir(filepath.Join(d, ".harness/reports")); err == nil && len(entries) > 0 {
			t.Fatalf("%s 失败后不得写入报告目录：%v", name, entries)
		}
	}
	badID := makeClean()
	copyShards(badID, []string{"harness-reports-go", "harness-reports-go--" + plat})
	t.Setenv("HARNESS_SHARD_ID", "other-pipe")
	assertZeroWrite("wrong-id", badID, "分片清单不匹配")
	t.Setenv("HARNESS_SHARD_ID", "pipe-r265-1")

	badPlat := makeClean()
	copyShards(badPlat, []string{"harness-reports-go"})
	_ = os.MkdirAll(filepath.Join(badPlat, ".harness/session/shards/harness-reports-go--Bad_OS"), 0o755)
	assertZeroWrite("bad-platform-dir", badPlat, "未知分片")

	stale := makeClean()
	copyShards(stale, []string{"harness-reports-go", "harness-reports-go--" + plat})
	_ = os.WriteFile(filepath.Join(stale, "internal/a/a.go"), []byte("package a\n\n// harness:IF-001\nfunc A() error { return nil }\n// stale\n"), 0o644)
	assertZeroWrite("stale-input", stale, "失效")

	// A-M1：同步刷新平台分片 integration.manifest 的 RunID 与记录摘要，确保命中 Collect 的“重复运行”分支。
	dupRun := makeClean()
	copyShards(dupRun, []string{"harness-reports-go", "harness-reports-go--" + plat})
	var mainRec, platRec workspace.IntegrationRun
	rawMain, _ := os.ReadFile(filepath.Join(dupRun, ".harness/session/shards/harness-reports-go/.harness/reports/integration-go.json"))
	_ = json.Unmarshal(rawMain, &mainRec)
	platShardDir := filepath.Join(dupRun, ".harness/session/shards/harness-reports-go--"+plat)
	platRecRel := ".harness/reports/integration-go--" + plat + ".json"
	platRecPath := filepath.Join(platShardDir, filepath.FromSlash(platRecRel))
	rawPlat, _ := os.ReadFile(platRecPath)
	_ = json.Unmarshal(rawPlat, &platRec)
	platRec.RunID = mainRec.RunID
	patched, _ := json.Marshal(platRec)
	_ = os.WriteFile(platRecPath, patched, 0o644)
	manPath := filepath.Join(platShardDir, "integration.manifest")
	var man struct {
		Job, Language, RunID string
		Platform             string `json:"platform,omitempty"`
		Files                []workspace.ReportDigest
	}
	rawMan, _ := os.ReadFile(manPath)
	_ = json.Unmarshal(rawMan, &man)
	man.RunID = mainRec.RunID
	for i := range man.Files {
		if man.Files[i].Path == platRecRel {
			man.Files[i].Hash = workspace.Digest(patched)
		}
	}
	patchedMan, _ := json.Marshal(man)
	_ = os.WriteFile(manPath, patchedMan, 0o644)
	assertZeroWrite("dup-run-id", dupRun, "重复运行")

	// A-M3：平台分片报告路径与主分片重叠时 Collect 整组拒绝且零写入。
	ovShard := makeClean()
	copyShards(ovShard, []string{"harness-reports-go", "harness-reports-go--" + plat})
	ovPlatDir := filepath.Join(ovShard, ".harness/session/shards/harness-reports-go--"+plat)
	_ = os.WriteFile(filepath.Join(ovPlatDir, ".harness/reports/go.xml"), []byte("<testsuite><testcase name='TestPlat_AC_001_1_E1'/></testsuite>"), 0o644)
	assertZeroWrite("overlap-shard", ovShard, "未声明")

	// AC-120-2/B1：缺少 platformTests 命令、collect --platform、缺 --lang 及产品模式兼容。
	noPlat := makePlatformRepo(t, emit, binName, binBytes, "", "all", "", "")
	if _, err := RunPlatform(noPlat, "integration", "go", plat); err == nil || !strings.Contains(err.Error(), "platformTests") {
		t.Fatalf("缺少 platformTests 应在执行前报错：%v", err)
	}
	if _, err := os.Stat(filepath.Join(noPlat, ".harness/reports")); !os.IsNotExist(err) {
		t.Fatalf("未配置 platformTests 时不得创建报告目录：%v", err)
	}
	if _, err := RunPlatform(noPlat, "collect", "", plat); err == nil {
		t.Fatal("collect 传入 --platform 应报错")
	}
	if _, err := RunPlatform(noPlat, "integration", "", plat); err == nil {
		t.Fatal("缺少 --lang 传入 --platform 应报错")
	}
	prdBytes, _ := os.ReadFile(filepath.Join(noPlat, "docs/PRD.md"))
	prod := tree(t, map[string]string{"harness.json": `{"mode":"product"}`, "docs/PRD.md": string(prdBytes)})
	if rep, err := Check(prod, CheckOptions{Rules: []string{"prd"}}); err != nil || len(rep.Violations) != 0 || slices.Contains(rep.Ran, "test.02") {
		t.Fatalf("产品模式不应受影响：%v %+v", err, rep)
	}

	// T-465：配置 platformTests 时生成的 GitHub/GitLab CI 模板产出跨 OS 矩阵与分片汇总，且 cfg.02 一致。
	prevBuilds := scaffold.VerifiedCIBuilds
	scaffold.VerifiedCIBuilds = "0.2.900:2"
	t.Cleanup(func() { scaffold.VerifiedCIBuilds = prevBuilds })
	ciRepo := makeClean()
	if _, err := scaffold.Generate(ciRepo, scaffold.InitOptions{Languages: []string{"go"}, CI: "github", CIVersion: "0.2.900"}); err != nil {
		t.Fatalf("生成跨平台 GitHub CI 失败：%v", err)
	}
	ghText, err := os.ReadFile(filepath.Join(ciRepo, ".github/workflows/harness.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"go-" + plat + ":", "harness check integration --lang go --platform " + plat, "harness-reports-go--" + plat, "needs: [go, go-" + plat + "]", "harness check collect"} {
		if !strings.Contains(string(ghText), want) {
			t.Fatalf("跨平台 CI 模板缺少 %q：\n%s", want, string(ghText))
		}
	}
	if rep, err := Check(ciRepo, CheckOptions{Rules: []string{"cfg.02"}}); err != nil || len(rep.Violations) != 0 {
		t.Fatalf("跨平台 CI 模板 cfg.02 应 0 违规：%v %+v", err, rep)
	}
}
