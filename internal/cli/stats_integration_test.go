package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/rules/engine"
)

// statsIn 在只有事件日志的项目中进程内运行 harness stats。
func statsIn(t *testing.T, events []map[string]any, args ...string) (string, int) {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".harness"), 0o755)
	var b bytes.Buffer
	for _, e := range events {
		line, _ := json.Marshal(e)
		b.Write(append(line, '\n'))
	}
	os.WriteFile(filepath.Join(dir, ".harness/events.jsonl"), b.Bytes(), 0o644)
	t.Chdir(dir)
	var out, errb bytes.Buffer
	code := Main(append([]string{"stats"}, args...), &out, &errb)
	return out.String() + errb.String(), code
}

func ago(d time.Duration) string { return time.Now().UTC().Add(-d).Format(time.RFC3339) }

func TestStats_AC_028_3_N1(t *testing.T) {
	var es []map[string]any
	for i := 0; i < 3; i++ {
		es = append(es, map[string]any{"at": ago(time.Hour), "trigger": "check", "blocked": true, "rules": []string{"prd.01"}})
	}
	out, code := statsIn(t, es)
	if code != 0 || !strings.Contains(out, "| prd.01 | 3 |") {
		t.Fatalf("应输出 prd.01 拦截 3 次：%d\n%s", code, out)
	}
}

func TestStats_AC_028_3_N2(t *testing.T) {
	out, _ := statsIn(t, []map[string]any{
		{"at": ago(3 * time.Hour), "trigger": "pre-commit", "tasks": []string{"T-001"}},
		{"at": ago(2 * time.Hour), "trigger": "pre-commit", "blocked": true, "tasks": []string{"T-002"}},
		{"at": ago(time.Hour), "trigger": "pre-commit", "tasks": []string{"T-002"}},
	})
	if !strings.Contains(out, "任务首次检查通过率：50%") {
		t.Fatalf("首次通过率应为 50%%：\n%s", out)
	}
}

func TestStats_AC_028_3_B1(t *testing.T) {
	out, code := statsIn(t, nil)
	if code != 0 || !strings.Contains(out, "| prd.01 | 0 |") || !strings.Contains(out, "任务首次检查通过率：无数据") {
		t.Fatalf("事件日志为空时各规则为 0，通过率无数据：\n%s", out)
	}
}

func TestStats_AC_028_3_B2(t *testing.T) {
	out, _ := statsIn(t, []map[string]any{
		{"at": ago(8 * 24 * time.Hour), "trigger": "check", "blocked": true, "rules": []string{"prd.01"}},
		{"at": ago(time.Hour), "trigger": "check", "blocked": true, "rules": []string{"prd.02"}},
	}, "--days", "7")
	i := strings.Index(out, "从未触发的规则")
	if i < 0 || !strings.Contains(out[i:], "prd.01") || strings.Contains(out[i:], "prd.02") {
		t.Fatalf("--days 7 时只在 8 天前触发的规则应列为从未触发：\n%s", out)
	}
}

func TestStats_BadDays(t *testing.T) {
	if out, code := statsIn(t, nil, "--days", "x"); code != ExitInternal {
		t.Fatalf("--days 不是正整数时应失败：%d %s", code, out)
	}
}

// healthRepo 是一个模块 MOD-01 的项目：覆盖率阈值 80，1 条 Open 技术债，FR-001 的用例没有集成测试。
func healthRepo(t *testing.T, unit string, events []map[string]any) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":                        "module example.com/h\n\ngo 1.22\n",
		"harness.json":                  `{"languages": ["go"], "sourcePaths": ["internal/**"]}`,
		"docs/PRD.md":                   "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 a\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 做 a。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 失败\n",
		"docs/architecture/overview.md": "# 架构总览\n\n- Status: Draft\n\n### MOD-01 a\n- Status: Active\n- Paths: internal/a/**\n- Public: internal/a/a.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
		"docs/debt.md":                  "# 技术债\n\n### DEBT-001 x\n- Status: Open\n- Module: MOD-01\n\n说明。\n\n### DEBT-002 y\n- Status: Resolved\n- Module: MOD-01\n\n说明。\n",
		"internal/a/a.go":               "package a\n",
	}
	if unit != "" {
		files[".harness/reports/unit.json"] = unit
	}
	for rel, c := range files {
		p := filepath.Join(dir, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(c), 0o644)
	}
	var b bytes.Buffer
	for _, e := range events {
		line, _ := json.Marshal(e)
		b.Write(append(line, '\n'))
	}
	os.MkdirAll(filepath.Join(dir, ".harness"), 0o755)
	os.WriteFile(filepath.Join(dir, ".harness/events.jsonl"), b.Bytes(), 0o644)
	return dir
}

func runIn(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()
	t.Chdir(dir)
	var out, errb bytes.Buffer
	code := Main(args, &out, &errb)
	return out.String(), errb.String(), code
}

// ---- AC-032-1 模块健康报告 ----

func TestStats_AC_032_1_N1(t *testing.T) {
	dir := healthRepo(t, `{"sourceHash": "x", "modules": {"MOD-01": 82}}`, []map[string]any{
		{"at": ago(time.Hour), "trigger": "gate:PreToolUse", "blocked": true, "rules": []string{"gate.write"}, "files": []string{"internal/a/a.go"}},
		{"at": ago(40 * 24 * time.Hour), "trigger": "gate:PreToolUse", "blocked": true, "rules": []string{"gate.write"}, "files": []string{"internal/a/a.go"}},
		{"at": ago(time.Hour), "trigger": "check", "blocked": false, "files": []string{"internal/a/a.go"}},
	})
	out, errs, code := runIn(t, dir, "stats", "--modules")
	if code != 0 || !strings.Contains(out, "| MOD-01 | 82% | 80 | 0 | 0 | 1 | 2 | 1 |") {
		t.Fatalf("MOD-01 一行应给出覆盖率 82%%、阈值 80、0 条依赖违规、0 条无效测试、1 条 Open 技术债、2 个未通过用例、近 30 天 1 次拦截：%d\n%s%s", code, out, errs)
	}
}

func TestStats_AC_032_1_B1(t *testing.T) {
	out, errs, code := runIn(t, healthRepo(t, "", nil), "stats", "--modules")
	if code != 0 || !strings.Contains(out, "| MOD-01 | 无报告 | 80 |") {
		t.Fatalf("没有覆盖率报告时显示\"无报告\"且不失败：%d\n%s%s", code, out, errs)
	}
}

func TestStats_AC_032_1_B2(t *testing.T) {
	out, _, _ := runIn(t, healthRepo(t, "", nil), "stats", "--modules")
	if !strings.Contains(out, "| 1 | 2 | 0 |") {
		t.Fatalf("事件日志为空时拦截次数为 0：\n%s", out)
	}
}

// ---- AC-032-2 输出格式 ----

func TestStats_AC_032_2_N1(t *testing.T) {
	dir := healthRepo(t, `{"sourceHash": "x", "modules": {"MOD-01": 82}}`, nil)
	md, _, _ := runIn(t, dir, "stats", "--modules")
	js, errs, code := runIn(t, dir, "stats", "--modules", "--format", "json")
	var got []struct {
		Module           string   `json:"module"`
		Coverage         *float64 `json:"coverage"`
		Threshold        float64  `json:"threshold"`
		DepViolations    int      `json:"depViolations"`
		IneffectiveTests int      `json:"ineffectiveTests"`
		OpenDebts        int      `json:"openDebts"`
		FailingCases     int      `json:"failingCases"`
		Blocks           int      `json:"blocks"`
	}
	if code != 0 || json.Unmarshal([]byte(js), &got) != nil || len(got) != 1 {
		t.Fatalf("JSON 输出应可解析：%d %s%s", code, js, errs)
	}
	g := got[0]
	row := fmt.Sprintf("| %s | %g%% | %g | %d | %d | %d | %d | %d |", g.Module, *g.Coverage, g.Threshold, g.DepViolations, g.IneffectiveTests, g.OpenDebts, g.FailingCases, g.Blocks)
	if !strings.Contains(md, row) {
		t.Fatalf("JSON 与 Markdown 的数值应一致：%s\n%s", row, md)
	}
}

func TestStats_AC_032_2_E1(t *testing.T) {
	_, errs, code := runIn(t, healthRepo(t, "", nil), "stats", "--modules", "--format", "xml")
	if code != ExitInternal || !strings.Contains(errs, "md") || !strings.Contains(errs, "json") {
		t.Fatalf("不支持的格式应失败并列出支持的格式：%d %s", code, errs)
	}
}

// ---- FR-073 演进耦合与模块认知负载观测（AC-073-1 ~ AC-073-3） ----

func gitRun(t *testing.T, dir, author string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME="+author, "GIT_AUTHOR_EMAIL="+author+"@example.com",
		"GIT_COMMITTER_NAME="+author, "GIT_COMMITTER_EMAIL="+author+"@example.com",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func putFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func evoBaseRepo(t *testing.T, overview, extraCfg string) string {
	t.Helper()
	dir := t.TempDir()
	gitRun(t, dir, "alice", "init", "-q", "-b", "main")
	cfg := `{"languages":["go"],"sourcePaths":["internal/**"]` + extraCfg + `}`
	putFile(t, dir, "harness.json", cfg)
	putFile(t, dir, "docs/architecture/overview.md", overview)
	putFile(t, dir, "docs/tasks.md", "# Tasks\n- Status: Draft\n\n### T-099 机械重构\n- Status: Done\n- Kind: mechanical\n- Covers: FR-001\n- Design: MOD-01\n- Scope: internal/**\n- Depends:\n")
	return dir
}

const twoModOverview = "# 架构总览\n- Status: Draft\n\n" +
	"### MOD-01 alpha\n- Status: Active\n- Paths: internal/a/**\n- Public: internal/a/a.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Owner: @team-a\n- Core: false\n- Coverage: 80\n\n" +
	"### MOD-02 beta\n- Status: Active\n- Paths: internal/b/**\n- Public: internal/b/b.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Owner: @team-b\n- Core: false\n- Coverage: 80\n\n" +
	"### MOD-03 gamma\n- Status: Active\n- Paths: internal/c/**\n- Public: internal/c/c.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Owner: @team-a\n- Core: false\n- Coverage: 80\n"

func commitPair(t *testing.T, dir, author, msg string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		putFile(t, dir, rel, body)
	}
	gitRun(t, dir, author, "add", "-A")
	gitRun(t, dir, author, "commit", "-q", "-m", msg)
}

func TestEvolution_AC_073_1_N1_AC_073_1_N2(t *testing.T) {
	dir := evoBaseRepo(t, twoModOverview, "")
	for i := 1; i <= 10; i++ {
		author := "alice"
		if i%2 == 0 {
			author = "bob"
		}
		commitPair(t, dir, author, fmt.Sprintf("feat: step %d\n\nTask: T-%03d", i, i), map[string]string{
			"internal/a/a.go": fmt.Sprintf("package a\n// v%d\nfunc A() int { return %d }\n", i, i),
			"internal/b/b.go": fmt.Sprintf("package b\n// v%d\nfunc B() int { return %d }\n", i, i),
		})
	}
	// AC-073-1/N2: 机械改动提交应被自动排除
	for i := 1; i <= 2; i++ {
		commitPair(t, dir, "bot", fmt.Sprintf("chore: mech %d\n\nTask: T-099", i), map[string]string{
			"internal/a/a.go": fmt.Sprintf("package a\n// mech %d\nfunc A() int { return 99 }\n", i),
			"internal/b/b.go": fmt.Sprintf("package b\n// mech %d\nfunc B() int { return 99 }\n", i),
		})
	}

	md, errs, code := runIn(t, dir, "stats", "--evolution")
	if code != ExitOK || errs != "" {
		t.Fatalf("stats --evolution md failed: code=%d err=%s", code, errs)
	}
	js, errs, code := runIn(t, dir, "stats", "--evolution", "--format", "json")
	if code != ExitOK || errs != "" {
		t.Fatalf("stats --evolution json failed: code=%d err=%s", code, errs)
	}
	var rep metrics.EvolutionReport
	if err := json.Unmarshal([]byte(js), &rep); err != nil {
		t.Fatalf("unmarshal json: %v\n%s", err, js)
	}
	if rep.Samples != 10 || rep.InsufficientReason != "" || len(rep.Modules) != 3 {
		t.Fatalf("unexpected report summary: %+v", rep)
	}
	m1 := rep.Modules[0]
	if m1.Module != "MOD-01" || m1.Commits != 10 || m1.Tasks != 10 || m1.Authors != 2 {
		t.Fatalf("MOD-01 should exclude mechanical commits and keep 10 commits / 2 authors: %+v", m1)
	}
	if len(rep.Couplings) != 1 || rep.Couplings[0].CoChanges != 10 || rep.Couplings[0].Coupling != 1 {
		t.Fatalf("mechanical commits should also be excluded from co-changes: %+v", rep.Couplings)
	}
	for _, m := range rep.Modules {
		owners := "—"
		if len(m.Owners) > 0 {
			owners = strings.Join(m.Owners, ", ")
		}
		row := fmt.Sprintf("| %s | %d | %d | %d | %d | %d | %d | %d | %d | %.2f | %s | %d | %d |",
			m.Module, m.Commits, m.Tasks, m.LinesChanged, m.NonTestFiles, m.LOC, m.Interfaces,
			m.FanIn, m.FanOut, m.Instability, owners, m.Authors, m.Blocks30d)
		if !strings.Contains(md, row) {
			t.Fatalf("Markdown 与 JSON 模块行不一致:\nwant row: %s\nmd:\n%s", row, md)
		}
	}
	c0 := rep.Couplings[0]
	cRow := fmt.Sprintf("| %s | %s | %d | %.2f | %t | %t |", c0.ModuleA, c0.ModuleB, c0.CoChanges, c0.Coupling, c0.Implicit, c0.CrossOwner)
	if !strings.Contains(md, cRow) {
		t.Fatalf("Markdown 与 JSON 共现行不一致:\nwant row: %s\nmd:\n%s", cRow, md)
	}
	// 验证合法 --commits N 透传至 IF-071
	jsWin, errs, code := runIn(t, dir, "stats", "--evolution", "--commits", "15", "--format=json")
	var repWin metrics.EvolutionReport
	if code != ExitOK || errs != "" || json.Unmarshal([]byte(jsWin), &repWin) != nil || repWin.WindowCommits != 15 {
		t.Fatalf("--commits 15 passthrough mismatch: code=%d err=%s rep=%+v", code, errs, repWin)
	}
}

func TestEvolution_AC_073_1_B1(t *testing.T) {
	// 1) 非 git 目录
	nonGit := t.TempDir()
	putFile(t, nonGit, "docs/architecture/overview.md", twoModOverview)
	for _, args := range [][]string{{"stats", "--evolution"}, {"stats", "--evolution", "--format", "json"}} {
		out, errs, code := runIn(t, nonGit, args...)
		if code != ExitOK || errs != "" {
			t.Fatalf("non-git %v: code=%d err=%s", args, code, errs)
		}
		if args[len(args)-1] == "json" {
			var rep metrics.EvolutionReport
			if err := json.Unmarshal([]byte(out), &rep); err != nil || rep.InsufficientReason == "" || len(rep.Modules) != 0 || len(rep.Couplings) != 0 {
				t.Fatalf("non-git json mismatch: %+v %v", rep, err)
			}
		} else if !strings.Contains(out, "不是 git 仓库") {
			t.Fatalf("non-git md missing reason:\n%s", out)
		}
	}

	// 2) 空 git 仓库（无提交）
	emptyGit := evoBaseRepo(t, twoModOverview, "")
	js, _, code := runIn(t, emptyGit, "stats", "--evolution", "--format=json")
	var rep metrics.EvolutionReport
	if code != ExitOK || json.Unmarshal([]byte(js), &rep) != nil || rep.InsufficientReason == "" || len(rep.Modules) != 0 {
		t.Fatalf("empty git mismatch: code=%d rep=%+v", code, rep)
	}

	// 3) 样本不足 minSamples(10)
	for i := 1; i <= 3; i++ {
		commitPair(t, emptyGit, "alice", fmt.Sprintf("feat: c%d", i), map[string]string{
			"internal/a/a.go": fmt.Sprintf("package a\nconst V = %d\n", i),
		})
	}
	md, _, code := runIn(t, emptyGit, "stats", "--evolution")
	if code != ExitOK || !strings.Contains(md, "样本不足") {
		t.Fatalf("low samples md mismatch: code=%d\n%s", code, md)
	}
}

func TestEvolution_AC_073_1_E1(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"stats", "--evolution", "--format", "xml"},
		{"stats", "--evolution", "--by", "author"},
		{"stats", "--evolution", "--commits", "0"},
		{"stats", "--evolution", "--commits", "-3"},
		{"stats", "--evolution", "--commits"},
		{"stats", "--evolution", "--by"},
		{"stats", "--evolution", "--format"},
		{"stats", "--modules", "--evolution"},
		{"stats", "--commits", "10"},
		{"stats", "--by", "commit"},
	} {
		_, errs, code := runIn(t, dir, args...)
		if code == ExitOK || errs == "" {
			t.Fatalf("args=%v 应返回非 0 与错误说明：code=%d err=%q", args, code, errs)
		}
	}
}

func TestEvolution_AC_073_2_N1_AC_073_2_N2(t *testing.T) {
	// N1: 两个无静态依赖模块共现 8 次、各自变更 10 次 -> 耦合度 0.80，implicit: true，且不同 Owner -> crossOwner: true
	dir := evoBaseRepo(t, twoModOverview, "")
	for i := 1; i <= 8; i++ {
		commitPair(t, dir, "alice", fmt.Sprintf("feat: co %d\n\nTask: T-%03d", i, i), map[string]string{
			"internal/a/a.go": fmt.Sprintf("package a\nconst V = %d\n", i),
			"internal/b/b.go": fmt.Sprintf("package b\nconst V = %d\n", i),
		})
	}
	for i := 9; i <= 10; i++ {
		commitPair(t, dir, "alice", fmt.Sprintf("feat: a %d\n\nTask: T-%03d", i, i), map[string]string{
			"internal/a/a.go": fmt.Sprintf("package a\nconst V = %d\n", i),
		})
		commitPair(t, dir, "bob", fmt.Sprintf("feat: b %d\n\nTask: T-%03d", i, i+10), map[string]string{
			"internal/b/b.go": fmt.Sprintf("package b\nconst V = %d\n", i),
		})
	}
	js, errs, code := runIn(t, dir, "stats", "--evolution", "--format", "json")
	if code != ExitOK || errs != "" {
		t.Fatalf("json failed: %d %s", code, errs)
	}
	var rep metrics.EvolutionReport
	if err := json.Unmarshal([]byte(js), &rep); err != nil || len(rep.Couplings) != 1 {
		t.Fatalf("want 1 coupling, got %+v err=%v", rep.Couplings, err)
	}
	c := rep.Couplings[0]
	if c.ModuleA != "MOD-01" || c.ModuleB != "MOD-02" || c.CoChanges != 8 || c.Coupling != 0.80 || !c.Implicit || !c.CrossOwner {
		t.Fatalf("coupling mismatch: %+v", c)
	}
}

func TestEvolution_AC_073_2_B1_AC_073_2_B2(t *testing.T) {
	// B1: 仅共现 2 次（即使耦合度 1.00）因低于默认 minCoChanges=5 不进入共现报告
	dir1 := evoBaseRepo(t, twoModOverview, "")
	for i := 1; i <= 2; i++ {
		commitPair(t, dir1, "alice", fmt.Sprintf("feat: pair %d\n\nTask: T-%03d", i, i), map[string]string{
			"internal/a/a.go": fmt.Sprintf("package a\nconst V = %d\n", i),
			"internal/b/b.go": fmt.Sprintf("package b\nconst V = %d\n", i),
		})
	}
	for i := 3; i <= 10; i++ {
		commitPair(t, dir1, "alice", fmt.Sprintf("feat: c %d\n\nTask: T-%03d", i, i), map[string]string{
			"internal/c/c.go": fmt.Sprintf("package c\nconst V = %d\n", i),
		})
	}
	js1, _, code := runIn(t, dir1, "stats", "--evolution", "--format", "json")
	var rep1 metrics.EvolutionReport
	if code != ExitOK || json.Unmarshal([]byte(js1), &rep1) != nil || rep1.InsufficientReason != "" || rep1.Samples != 10 || len(rep1.Couplings) != 0 {
		t.Fatalf("B1: 10 样本下 2 次共现应被 minCoChanges=5 过滤：code=%d rep=%+v", code, rep1)
	}

	// B2: 默认 --by task 合并同一 Task 拆分提交计算共现，--by commit 按单提交独立计算
	dir2 := evoBaseRepo(t, twoModOverview, "")
	for i := 1; i <= 5; i++ {
		commitPair(t, dir2, "alice", fmt.Sprintf("feat: t%d-a\n\nTask: T-%03d", i, i), map[string]string{
			"internal/a/a.go": fmt.Sprintf("package a\nconst V = %d\n", i),
		})
		commitPair(t, dir2, "alice", fmt.Sprintf("feat: t%d-b\n\nTask: T-%03d", i, i), map[string]string{
			"internal/b/b.go": fmt.Sprintf("package b\nconst V = %d\n", i),
		})
	}
	for i := 6; i <= 10; i++ {
		commitPair(t, dir2, "alice", fmt.Sprintf("feat: c%d\n\nTask: T-%03d", i, i), map[string]string{
			"internal/c/c.go": fmt.Sprintf("package c\nconst V = %d\n", i),
		})
	}
	jsTask, _, code := runIn(t, dir2, "stats", "--evolution", "--format", "json")
	var repTask metrics.EvolutionReport
	if code != ExitOK || json.Unmarshal([]byte(jsTask), &repTask) != nil || len(repTask.Couplings) != 1 || repTask.Couplings[0].CoChanges != 5 {
		t.Fatalf("B2 task mode should merge split commits into 5 co-changes: code=%d %+v", code, repTask.Couplings)
	}
	jsCommit, _, code := runIn(t, dir2, "stats", "--evolution", "--by", "commit", "--format", "json")
	var repCommit metrics.EvolutionReport
	if code != ExitOK || json.Unmarshal([]byte(jsCommit), &repCommit) != nil || len(repCommit.Couplings) != 0 {
		t.Fatalf("B2 commit mode should not report co-changes across separate commits: code=%d %+v", code, repCommit.Couplings)
	}
}

func TestEvolution_AC_073_3_N1_AC_073_3_N2_AC_073_3_B1(t *testing.T) {
	// N1 & N2: evo.01 隐性共现告警 + evo.02 热点（8 次变更 + 15 个非测试源文件 + 5 次近 30 天拦截），退出码均为 0
	dir := evoBaseRepo(t, twoModOverview, "")
	for i := 1; i <= 15; i++ {
		putFile(t, dir, fmt.Sprintf("internal/a/f%02d.go", i), fmt.Sprintf("package a\nconst F%d = %d\n", i, i))
	}
	for i := 1; i <= 10; i++ {
		commitPair(t, dir, "alice", fmt.Sprintf("feat: hot %d\n\nTask: T-%03d", i, i), map[string]string{
			"internal/a/f01.go": fmt.Sprintf("package a\nconst F1 = %d\n", i+100),
			"internal/b/b.go":   fmt.Sprintf("package b\nconst B = %d\n", i),
		})
	}
	for i := 0; i < 5; i++ {
		if err := metrics.Append(dir, metrics.Event{At: time.Now().UTC().Add(-time.Hour), Trigger: "check", Blocked: true, Rules: []string{"deps.01"}, Files: []string{"internal/a/f01.go"}}); err != nil {
			t.Fatal(err)
		}
	}

	out1, errs1, code1 := runIn(t, dir, "check", "evo.01", "--json")
	var r1 engine.Report
	if code1 != ExitOK || errs1 != "" || json.Unmarshal([]byte(out1), &r1) != nil || len(r1.Violations) != 0 || len(r1.Warnings) != 1 || !r1.Warnings[0].Warn || !strings.Contains(r1.Warnings[0].Msg, "无静态依赖") {
		t.Fatalf("AC-073-3/N1 evo.01 mismatch: code=%d err=%s rep=%+v", code1, errs1, r1)
	}

	out2, errs2, code2 := runIn(t, dir, "check", "evo.02", "--json")
	var r2 engine.Report
	if code2 != ExitOK || errs2 != "" || json.Unmarshal([]byte(out2), &r2) != nil || len(r2.Violations) != 0 || len(r2.Warnings) != 1 || !r2.Warnings[0].Warn ||
		!strings.Contains(r2.Warnings[0].Msg, "非测试源文件 15 >= 15") || !strings.Contains(r2.Warnings[0].Msg, "近 30 天拦截 5 >= 5") {
		t.Fatalf("AC-073-3/N2 evo.02 mismatch: code=%d err=%s rep=%+v", code2, errs2, r2)
	}

	// B1: 非 git 目录与样本不足 git 仓库静默跳过
	nonGit := t.TempDir()
	putFile(t, nonGit, "docs/architecture/overview.md", twoModOverview)
	outB1, _, codeB1 := runIn(t, nonGit, "check", "evo", "--json")
	var rB1 engine.Report
	if codeB1 != ExitOK || json.Unmarshal([]byte(outB1), &rB1) != nil || len(rB1.Ran) != 2 || len(rB1.Violations) != 0 || len(rB1.Warnings) != 0 {
		t.Fatalf("AC-073-3/B1 non-git should run evo.01/evo.02 and skip silently: code=%d rep=%+v", codeB1, rB1)
	}
	lowGit := evoBaseRepo(t, twoModOverview, "")
	commitPair(t, lowGit, "alice", "feat: one", map[string]string{"internal/a/a.go": "package a\n"})
	outB2, _, codeB2 := runIn(t, lowGit, "check", "evo", "--json")
	var rB2 engine.Report
	if codeB2 != ExitOK || json.Unmarshal([]byte(outB2), &rB2) != nil || len(rB2.Ran) != 2 || len(rB2.Violations) != 0 || len(rB2.Warnings) != 0 {
		t.Fatalf("AC-073-3/B1 low samples should run evo.01/evo.02 and skip silently: code=%d rep=%+v", codeB2, rB2)
	}
}
