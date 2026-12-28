package builtin

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestLint01MultiLangAttribution_IF_014(t *testing.T) {
	dir := t.TempDir()
	writeRV(t, dir, "harness.json", `{"languages":["go","python"],"sourcePaths":["internal/**"]}`)
	writeRV(t, dir, "internal/a.go", "package a\nfunc A() {}\n")
	writeRV(t, dir, "internal/b.py", "def b():\n    return 1\n")

	load := func() *workspace.Snapshot {
		s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true, WithTests: true})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	// 两门语言分语言报告同时损坏：必须逐份指向实际分语言路径，不得合并为 lint.json
	writeRV(t, dir, ".harness/reports/lint-go.json", "{")
	writeRV(t, dir, ".harness/reports/lint-python.json", "{")
	vs := (lint01{}).Check(load())
	if len(vs) != 2 {
		t.Fatalf("期望 2 条独立损坏违规，实际 %+v", vs)
	}
	wantFiles := map[string]string{
		filepath.ToSlash(testreport.LintPath("", "go")):     "go",
		filepath.ToSlash(testreport.LintPath("", "python")): "python",
	}
	for _, v := range vs {
		lang, ok := wantFiles[v.File]
		if !ok || v.Cause != "lint_invalid" || !strings.Contains(v.Msg, lang) {
			t.Fatalf("分语言损坏归因错误：%+v", v)
		}
		delete(wantFiles, v.File)
	}
	if len(wantFiles) != 0 {
		t.Fatalf("缺失分语言损坏违规：%v", wantFiles)
	}

	// go 损坏 + python 过期：不能因 go 损坏而提前中断 python 的缺口检查
	s := load()
	if err := (&testreport.LintReport{SourceHash: "sha256:stale"}).Write(testreport.LintPath(dir, "python")); err != nil {
		t.Fatal(err)
	}
	vs = (lint01{}).Check(load())
	if len(vs) != 2 {
		t.Fatalf("期望 go 损坏 + python 过期共 2 条违规，实际 %+v", vs)
	}
	got := map[string]string{}
	for _, v := range vs {
		got[v.File] = v.Cause
	}
	if got[".harness/reports/lint-go.json"] != "lint_invalid" || got[".harness/reports/lint-python.json"] != "lint_stale" {
		t.Fatalf("go 损坏 + python 过期归因错误：%v %+v", got, vs)
	}

	// go 正常 + python 有效含违规：仅报告 python 源码实际违规
	if err := (&testreport.LintReport{SourceHash: s.LangSourceHash("go")}).Write(testreport.LintPath(dir, "go")); err != nil {
		t.Fatal(err)
	}
	if err := (&testreport.LintReport{
		SourceHash: s.LangSourceHash("python"),
		Issues:     []testreport.LintIssue{{File: "internal/b.py", Line: 2, Tool: "ruff", Msg: "E001"}},
	}).Write(testreport.LintPath(dir, "python")); err != nil {
		t.Fatal(err)
	}
	vs = (lint01{}).Check(load())
	if len(vs) != 1 || vs[0].Cause != "lint_violation" || vs[0].File != "internal/b.py" {
		t.Fatalf("有效报告合并检查异常：%+v", vs)
	}
}
