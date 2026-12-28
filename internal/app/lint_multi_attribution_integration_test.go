package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func multiLangLintProject(t *testing.T) string {
	t.Helper()
	d := evidenceProject(t)
	writeFile(t, d, "harness.json", `{
  "languages": ["go", "python"],
  "sourcePaths": ["internal/**"],
  "start": "none: fixture",
  "testReports": [".harness/reports/go.jsonl", ".harness/reports/python.xml"],
  "tools": {
    "go": {"format": "true", "lint": "true", "test": "go test -json ./... > .harness/reports/go.jsonl"},
    "python": {"format": "true", "lint": "true", "test": "printf '<testsuite><testcase name=\"py_ok\"/></testsuite>' > .harness/reports/python.xml"}
  }
}`)
	writeFile(t, d, "internal/core/helper.py", "def helper():\n    return 1\n")
	// 清理单语言全局 lint.json，改用分语言报告
	_ = os.Remove(filepath.Join(d, filepath.FromSlash(testreport.LintFile)))
	if r := runHarness(t, d, "check", "integration"); r.Code != 0 {
		t.Fatalf("integration setup failed: %+v", r)
	}
	return d
}

func TestLintMultiAttribution_AC_117_2_N1_AC_117_2_E1_AC_117_2_B1(t *testing.T) {
	t.Run("N1_valid_and_single_report_attribution", func(t *testing.T) {
		d := multiLangLintProject(t)
		s, err := workspace.Load(d, workspace.LoadOptions{WithSources: true})
		if err != nil {
			t.Fatal(err)
		}
		goLint := testreport.LintPath(d, "go")
		pyLint := testreport.LintPath(d, "python")
		if err := (&testreport.LintReport{SourceHash: s.LangSourceHash("go")}).Write(goLint); err != nil {
			t.Fatal(err)
		}
		if err := (&testreport.LintReport{SourceHash: s.LangSourceHash("python")}).Write(pyLint); err != nil {
			t.Fatal(err)
		}
		if r := runHarness(t, d, "check", "lint.01", "--json"); r.Code != 0 {
			t.Fatalf("多语言有效 lint 报告应通过：%+v", r)
		}

		// 单份 python 报告过期：准确定位 python 与实际路径 .harness/reports/lint-python.json
		if err := (&testreport.LintReport{SourceHash: "sha256:old"}).Write(pyLint); err != nil {
			t.Fatal(err)
		}
		r := runHarness(t, d, "check", "lint.01", "--json")
		if r.Code != 1 || !strings.Contains(r.Stdout, ".harness/reports/lint-python.json") || !strings.Contains(r.Stdout, "python") {
			t.Fatalf("单份过期报告未定位 python 实际路径：%+v", r)
		}
		ev := latestDenial(t, d)
		if len(ev.Denials) != 1 || ev.Denials[0].Cause != "lint_stale" || ev.Denials[0].Target != ".harness/reports/lint-python.json" {
			t.Fatalf("单份过期拒绝明细异常：%+v", ev)
		}

		// 单份 go 报告损坏：准确定位 go 与实际路径 .harness/reports/lint-go.json
		if err := (&testreport.LintReport{SourceHash: s.LangSourceHash("python")}).Write(pyLint); err != nil {
			t.Fatal(err)
		}
		writeFile(t, d, ".harness/reports/lint-go.json", "{corrupt")
		r = runHarness(t, d, "check", "lint.01", "--json")
		if r.Code != 1 || !strings.Contains(r.Stdout, ".harness/reports/lint-go.json") || !strings.Contains(r.Stdout, "go") {
			t.Fatalf("单份损坏报告未定位 go 实际路径：%+v", r)
		}
		ev = latestDenial(t, d)
		if len(ev.Denials) != 1 || ev.Denials[0].Cause != "lint_invalid" || ev.Denials[0].Target != ".harness/reports/lint-go.json" {
			t.Fatalf("单份损坏拒绝明细异常：%+v", ev)
		}
	})

	t.Run("E1_B1_multi_corrupt_and_missing_with_task08_linked_single_event_count", func(t *testing.T) {
		d := multiLangLintProject(t)
		_ = os.Remove(filepath.Join(d, filepath.FromSlash(metrics.EventsFile)))

		// 场景 1：go 与 python 分语言报告同时损坏 + task.08 联动
		writeFile(t, d, ".harness/reports/lint-go.json", "{bad-go")
		writeFile(t, d, ".harness/reports/lint-python.json", "{bad-py")
		r := runHarness(t, d, "check", "lint.01", "task.08", "--json")
		if r.Code != 1 {
			t.Fatalf("双份损坏应以退出码 1 阻断：%+v", r)
		}
		if !strings.Contains(r.Stdout, ".harness/reports/lint-go.json") || !strings.Contains(r.Stdout, ".harness/reports/lint-python.json") {
			t.Fatalf("JSON 输出必须同时包含两份分语言实际路径：%s", r.Stdout)
		}
		ev1 := latestDenial(t, d)
		hasGo, hasPy, hasLinked := false, false, false
		for _, dn := range ev1.Denials {
			switch {
			case dn.Rule == "lint.01" && dn.Cause == "lint_invalid" && dn.Target == ".harness/reports/lint-go.json":
				hasGo = true
			case dn.Rule == "lint.01" && dn.Cause == "lint_invalid" && dn.Target == ".harness/reports/lint-python.json":
				hasPy = true
			case dn.Rule == "task.08" && dn.Cause == "task_linked" && dn.Task == "T-001" && dn.Target == "docs/tasks.md":
				hasLinked = true
			}
		}
		if !hasGo || !hasPy || !hasLinked {
			t.Fatalf("双份损坏联动拒绝明细缺失（go=%v py=%v linked=%v）：%+v", hasGo, hasPy, hasLinked, ev1)
		}

		// 场景 2：go 损坏 + python 缺失 + task.08 联动（不得因 go 损坏中断 python 缺口）
		if err := os.Remove(filepath.Join(d, ".harness/reports/lint-python.json")); err != nil {
			t.Fatal(err)
		}
		r = runHarness(t, d, "check", "lint.01", "task.08", "--json")
		if r.Code != 1 {
			t.Fatalf("损坏+缺失应以退出码 1 阻断：%+v", r)
		}
		ev2 := latestDenial(t, d)
		hasGoInvalid, hasPyMissing, hasLinked2 := false, false, false
		for _, dn := range ev2.Denials {
			switch {
			case dn.Rule == "lint.01" && dn.Cause == "lint_invalid" && dn.Target == ".harness/reports/lint-go.json":
				hasGoInvalid = true
			case dn.Rule == "lint.01" && dn.Cause == "lint_missing" && dn.Target == ".harness/reports/lint-python.json":
				hasPyMissing = true
			case dn.Rule == "task.08" && dn.Cause == "task_linked" && dn.Task == "T-001" && dn.Target == "docs/tasks.md":
				hasLinked2 = true
			}
		}
		if !hasGoInvalid || !hasPyMissing || !hasLinked2 {
			t.Fatalf("损坏+缺失联动拒绝明细缺失（goInvalid=%v pyMissing=%v linked=%v）：%+v", hasGoInvalid, hasPyMissing, hasLinked2, ev2)
		}

		// B1：两次检查外层事件分别恒计为 1 次（总计 2 次事件，lint.01=2、task.08=2）
		all, err := metrics.Read(d, time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		if len(all) != 2 {
			t.Fatalf("两次 check 应仅产生 2 条外层事件，实际 %d：%+v", len(all), all)
		}
		st, err := metrics.Summarize(d, 30, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		blocks := map[string]int{}
		for _, rs := range st.Rules {
			blocks[rs.Rule] = rs.Blocks
		}
		if blocks["lint.01"] != 2 || blocks["task.08"] != 2 {
			t.Fatalf("聚合统计口径异常（期望 lint.01=2, task.08=2）：%+v", blocks)
		}
	})
}
