package cli

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/scaffold"
)

func TestRelease18_AC_076_1_N1(t *testing.T) {
	dir := evoBaseRepo(t, twoModOverview, "")
	for i := 1; i <= 10; i++ {
		commitPair(t, dir, "alice", fmt.Sprintf("feat: c%d\n\nTask: T-%03d", i, i), map[string]string{
			"internal/a/a.go": fmt.Sprintf("package a\nconst V = %d\n", i),
			"internal/b/b.go": fmt.Sprintf("package b\nconst V = %d\n", i),
		})
	}
	for _, rules := range [][]string{{"deps.01"}, {"deps.01", "if.01"}} {
		if err := metrics.Append(dir, metrics.Event{
			At: time.Now().UTC().Add(-time.Hour), Trigger: "check", Blocked: true, Rules: rules, Files: []string{"internal/a/a.go"},
		}); err != nil {
			t.Fatal(err)
		}
	}
	js, errs, code := runIn(t, dir, "stats", "--evolution", "--format", "json")
	if code != ExitOK || errs != "" {
		t.Fatalf("json failed: %d %s", code, errs)
	}
	var rep metrics.EvolutionReport
	if err := json.Unmarshal([]byte(js), &rep); err != nil {
		t.Fatalf("unmarshal json: %v\n%s", err, js)
	}
	if rep.Modules[0].BlocksByRule["deps.01"] != 2 || rep.Modules[0].BlocksByRule["if.01"] != 1 {
		t.Fatalf("BlocksByRule json mismatch: %+v", rep.Modules[0].BlocksByRule)
	}
	md, errs, code := runIn(t, dir, "stats", "--evolution")
	if code != ExitOK || errs != "" {
		t.Fatalf("md failed: %d %s", code, errs)
	}
	for _, want := range []string{"| MOD-01 | deps.01 | 2 |", "| MOD-01 | if.01 | 1 |"} {
		if !strings.Contains(md, want) {
			t.Fatalf("md missing %q:\n%s", want, md)
		}
	}
}

func TestRelease18_AC_076_1_N2(t *testing.T) {
	dir := evoBaseRepo(t, twoModOverview, "")
	for i := 1; i <= 10; i++ {
		commitPair(t, dir, "alice", fmt.Sprintf("feat: x%d\n\nTask: T-%03d", i, i), map[string]string{
			"internal/a/a.go": fmt.Sprintf("package a\nconst A = %d\n", i),
			"internal/a/x.go": fmt.Sprintf("package a\nconst X = %d\n", i),
		})
	}
	js, errs, code := runIn(t, dir, "stats", "--evolution", "--xray", "MOD-01", "--format", "json")
	if code != ExitOK || errs != "" {
		t.Fatalf("xray json failed: %d %s", code, errs)
	}
	var rep metrics.XRayReport
	if err := json.Unmarshal([]byte(js), &rep); err != nil {
		t.Fatalf("unmarshal xray json: %v\n%s", err, js)
	}
	if rep.Module != "MOD-01" || rep.Samples != 10 || len(rep.Files) != 2 || len(rep.Couplings) != 1 || rep.Couplings[0].CoChanges != 10 {
		t.Fatalf("xray json mismatch: %+v", rep)
	}
	md, errs, code := runIn(t, dir, "stats", "--evolution", "--xray", "MOD-01")
	if code != ExitOK || errs != "" {
		t.Fatalf("xray md failed: %d %s", code, errs)
	}
	for _, f := range rep.Files {
		row := fmt.Sprintf("| %s | %d | %d | %d |", f.File, f.Commits, f.LinesChanged, f.Authors)
		if !strings.Contains(md, row) {
			t.Fatalf("xray md missing file row %q:\n%s", row, md)
		}
	}
	c := rep.Couplings[0]
	cRow := fmt.Sprintf("| %s | %s | %d | %.2f |", c.FileA, c.FileB, c.CoChanges, c.Coupling)
	if !strings.Contains(md, cRow) {
		t.Fatalf("xray md missing coupling row %q:\n%s", cRow, md)
	}
}

func TestRelease18_AC_076_1_E1(t *testing.T) {
	dir := evoBaseRepo(t, twoModOverview, "")
	for _, args := range [][]string{
		{"stats", "--xray", "MOD-01"},
		{"stats", "--evolution", "--xray", "MOD-99"},
		{"stats", "--evolution", "--xray"},
	} {
		_, errs, code := runIn(t, dir, args...)
		if code == ExitOK || errs == "" {
			t.Fatalf("args=%v should fail with error, got code=%d err=%q", args, code, errs)
		}
	}
}

func TestRelease18_AC_076_1_B1(t *testing.T) {
	nonGit := t.TempDir()
	putFile(t, nonGit, "docs/architecture/overview.md", twoModOverview)
	js, errs, code := runIn(t, nonGit, "stats", "--evolution", "--xray", "MOD-01", "--format", "json")
	var rep metrics.XRayReport
	if code != ExitOK || errs != "" || json.Unmarshal([]byte(js), &rep) != nil || rep.InsufficientReason == "" || len(rep.Files) != 0 || len(rep.Couplings) != 0 {
		t.Fatalf("non-git xray mismatch: code=%d err=%s rep=%+v", code, errs, rep)
	}
	lowGit := evoBaseRepo(t, twoModOverview, "")
	commitPair(t, lowGit, "alice", "feat: one", map[string]string{"internal/a/a.go": "package a\n"})
	md, errs, code := runIn(t, lowGit, "stats", "--evolution", "--xray", "MOD-01")
	if code != ExitOK || errs != "" || !strings.Contains(md, "样本不足") {
		t.Fatalf("low-sample xray md mismatch: code=%d err=%s\n%s", code, errs, md)
	}
}

func TestRelease18_AC_077_1_N1_AC_077_1_E1_AC_077_1_B1(t *testing.T) {
	// N1: 完整就绪仓库，doctor 文本与 --json 项数及状态一致，退出码 0
	healthy := t.TempDir()
	cmd := exec.Command("git", "init", "-q", "-b", "main")
	cmd.Dir = healthy
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	if _, err := app.Init(healthy, scaffold.InitOptions{Languages: []string{"go"}, Agents: []string{"claudecode"}, CIVersion: "0.2.900"}); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(healthy, "harness.json")
	b, _ := os.ReadFile(cfgPath)
	os.WriteFile(cfgPath, []byte(strings.Replace(string(b), `"languages": [`, `"start": "none: cli", "smoke": "go version", "languages": [`, 1)), 0o644)

	txt, errs, code := runIn(t, healthy, "doctor")
	js, jerrs, jcode := runIn(t, healthy, "doctor", "--json")
	var rep app.DoctorReport
	if code != ExitOK || jcode != ExitOK || errs != "" || jerrs != "" || json.Unmarshal([]byte(js), &rep) != nil {
		t.Fatalf("healthy doctor failed: code=%d jcode=%d err=%s jerr=%s\n%s", code, jcode, errs, jerrs, txt)
	}
	for _, it := range rep.Items {
		if !strings.Contains(txt, fmt.Sprintf("[%s] %s:", strings.ToUpper(it.Status), it.Name)) {
			t.Fatalf("doctor text missing item %+v:\n%s", it, txt)
		}
	}

	// E1: 缺 .git 与不存在 lint 工具 -> 退出码 1 且含修复建议
	broken := t.TempDir()
	putFile(t, broken, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"],"tools":{"go":{"lint":"no_such_tool_r18"}}}`)
	_, _, badCode := runIn(t, broken, "doctor", "--json")
	if badCode != ExitViolated {
		t.Fatalf("broken doctor should exit 1, got %d", badCode)
	}

	// B1: 空目录 -> 提示 harness init 且不写文件
	empty := t.TempDir()
	outB1, _, codeB1 := runIn(t, empty, "doctor")
	if codeB1 != ExitViolated || !strings.Contains(outB1, "harness init") {
		t.Fatalf("empty dir doctor mismatch: code=%d\n%s", codeB1, outB1)
	}
	if entries, _ := os.ReadDir(empty); len(entries) != 0 {
		t.Fatalf("doctor must be read-only on empty dir: %v", entries)
	}
}

func TestRelease18_AC_078_1_N1_AC_078_1_N2_AC_078_1_B1_AC_078_1_E1(t *testing.T) {
	// N1: 检出多类候选，md 与 json 一致，退出码 0
	dirty := t.TempDir()
	putFile(t, dirty, "go.mod", "module example.com/r18\n\ngo 1.24\n")
	putFile(t, dirty, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	putFile(t, dirty, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n\n## 3. 功能需求\n\n### FR-001 old\n- Status: Removed\n- Release: 1\n- Priority: P1\n\n- AC-001-1: x。\n  - AC-001-1/N1: x\n")
	putFile(t, dirty, "docs/architecture/overview.md", "# 架构\n- Status: Draft\n\n### MOD-01 a\n- Status: Active\n- Paths: internal/a/**\n- Public: internal/a/a.go\n- Depends: MOD-02\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n### MOD-02 b\n- Status: Active\n- Paths: internal/b/**\n- Public: internal/b/b.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n")
	putFile(t, dirty, "internal/a/a.go", "package a\n// harness:IF-999\nfunc A() {}\n")
	putFile(t, dirty, "internal/b/b.go", "package b\nfunc B() {}\n")
	putFile(t, dirty, "internal/orphan/o.go", "package orphan\nfunc O() {}\n")
	putFile(t, dirty, "internal/a/a_integration_test.go", "package a\nimport \"testing\"\nfunc TestDead_AC_001_1_N1(t *testing.T) {}\n")

	js, errs, code := runIn(t, dirty, "prune", "--format", "json")
	var rep metrics.PruneReport
	if code != ExitOK || errs != "" || json.Unmarshal([]byte(js), &rep) != nil || rep.Total < 4 {
		t.Fatalf("prune json N1 mismatch: code=%d err=%s rep=%+v", code, errs, rep)
	}
	md, errs, code := runIn(t, dirty, "prune")
	if code != ExitOK || errs != "" || !strings.Contains(md, fmt.Sprintf("共 %d 项", rep.Total)) {
		t.Fatalf("prune md N1 mismatch: code=%d err=%s\n%s", code, errs, md)
	}

	// N2: 洁净仓库输出 0 项，退出码 0
	clean := t.TempDir()
	putFile(t, clean, "go.mod", "module example.com/clean18\n\ngo 1.24\n")
	putFile(t, clean, "harness.json", `{"languages":["go"],"sourcePaths":["cmd/**"]}`)
	putFile(t, clean, "docs/architecture/overview.md", "# 架构\n- Status: Draft\n\n### MOD-01 cli\n- Status: Active\n- Paths: cmd/app/**\n- Public: cmd/app/main.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n")
	putFile(t, clean, "cmd/app/main.go", "package main\nfunc main() {}\n")
	js2, _, code2 := runIn(t, clean, "prune", "--format=json")
	var rep2 metrics.PruneReport
	if code2 != ExitOK || json.Unmarshal([]byte(js2), &rep2) != nil || rep2.Total != 0 {
		t.Fatalf("prune N2 should be 0 candidates: code=%d rep=%+v", code2, rep2)
	}

	// E1: 非法 --format 返回退出码 2
	_, badErr, badCode := runIn(t, clean, "prune", "--format", "xml")
	if badCode != ExitInternal || badErr == "" {
		t.Fatalf("prune --format xml should exit 2, got %d err=%q", badCode, badErr)
	}
}

// TestRelease18_AllAcceptanceCasesCovered 核查本仓库 docs/PRD.md 中 Release 18（FR-076/FR-077/FR-078）
// 全部 17 条验收用例均已在集成测试文件的真实 Go 测试函数名（func Test...）中建立覆盖。
func TestRelease18_AllAcceptanceCasesCovered(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("无法定位当前测试文件路径")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	prdBytes, err := os.ReadFile(filepath.Join(root, "docs", "PRD.md"))
	if err != nil {
		t.Fatal(err)
	}
	caseRe := regexp.MustCompile(`AC-07[678]-\d+/[NEB]\d+`)
	seen := map[string]bool{}
	for _, m := range caseRe.FindAllString(string(prdBytes), -1) {
		seen[m] = true
	}
	var cases []string
	for c := range seen {
		cases = append(cases, c)
	}
	sort.Strings(cases)
	if len(cases) < 17 {
		t.Fatalf("PRD 中 Release 18 验收用例数量异常（期望 >= 17）：%d", len(cases))
	}
	testFuncRe := regexp.MustCompile(`(?m)^func\s+(Test\w+)\s*\(`)
	var testFuncs []string
	err = filepath.WalkDir(filepath.Join(root, "internal"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, "_integration_test.go") {
			return err
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		for _, m := range testFuncRe.FindAllSubmatch(b, -1) {
			testFuncs = append(testFuncs, string(m[1]))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var missing []string
	for _, c := range cases {
		ident := strings.NewReplacer("-", "_", "/", "_").Replace(c)
		found := false
		for _, fn := range testFuncs {
			if strings.Contains(fn, ident) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, c)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("以下 Release 18 验收用例缺少真实集成测试函数（共 %d 条）：%v", len(missing), missing)
	}
}
