package builtin

import (
	"path/filepath"
	"sort"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// lint01：项目有需要 lint 的源文件时，经 LintView（IF-063）获取各语言未过期的报告（全量或分语言），
// 缺失或过期的语言按 gap 报告；合并后的问题全部报告（AC-014-5、AC-061-3）。只读报告，不运行外部工具（ADR-011）。
type lint01 struct{}

func (lint01) ID() string          { return "lint.01" }
func (lint01) Covers() []string    { return []string{"AC-014-5", "AC-061-3"} }
func (lint01) Needs() engine.Input { return engine.InputSources | engine.InputTests }
func (lint01) Fix() string {
	return "修复格式化与静态检查的问题后运行 harness check lint（或 harness check lint --lang <语言>）重新生成报告"
}

func (lint01) Check(s *workspace.Snapshot) []engine.Violation {
	var out []engine.Violation
	if s.LintErr != nil {
		out = append(out, engine.Violation{Cause: "lint_invalid", File: testreport.LintFile, Line: 1, Msg: "lint 报告无法读取：" + s.LintErr.Error()})
	}
	badLang := map[string]bool{}
	if len(s.LangLintErr) > 0 {
		var names []string
		for name := range s.LangLintErr {
			if s.OnlyLang == "" || s.OnlyLang == name {
				names = append(names, name)
				badLang[name] = true
			}
		}
		sort.Strings(names)
		for _, name := range names {
			out = append(out, engine.Violation{Cause: "lint_invalid", File: filepath.ToSlash(testreport.LintPath("", name)), Line: 1,
				Msg: "lint 报告无法读取（" + name + "）：" + s.LangLintErr[name].Error()})
		}
	}
	if s.LintErr != nil && len(badLang) == 0 && !perLangLintPath(s) {
		return out
	}
	rep, gaps := s.LintView()
	for _, g := range gaps {
		if badLang[g.Lang] {
			continue
		}
		v := gapViolation(g)
		v.File = lintGapFile(s, g)
		v.Cause = "lint_missing"
		if g.Stale {
			v.Cause = "lint_stale"
		}
		out = append(out, v)
	}
	if rep != nil {
		for _, is := range rep.Issues {
			file, line := is.File, is.Line
			if file == "" {
				file, line = testreport.LintFile, 1
			}
			out = append(out, engine.Violation{Cause: "lint_violation", File: file, Line: line, Msg: "[" + is.Tool + "] " + is.Msg})
		}
	}
	return out
}

func perLangLintPath(s *workspace.Snapshot) bool {
	return s.OnlyLang != "" || len(s.Config.Languages) > 1 || len(s.LangLint) > 0 || len(s.LangLintErr) > 0
}

func lintGapFile(s *workspace.Snapshot, g workspace.ReportGap) string {
	if g.Lang != "" && perLangLintPath(s) {
		if s.OnlyLang == "" && len(s.Config.Languages) <= 1 && s.Lint != nil && s.LangLint[g.Lang] == nil {
			return testreport.LintFile
		}
		return filepath.ToSlash(testreport.LintPath("", g.Lang))
	}
	return testreport.LintFile
}

func gapViolation(g workspace.ReportGap) engine.Violation {
	file := testreport.LintFile
	if g.Kind == "unit" {
		file = testreport.UnitFile
	}
	cmd := "harness check " + g.Kind + " --lang " + g.Lang
	if g.Stale {
		return engine.Violation{File: file, Line: 1,
			Msg: g.Kind + " 报告已过期（" + g.Lang + "）：生成报告后源码有改动；运行 " + cmd + " 重新生成"}
	}
	return engine.Violation{File: file, Line: 1,
		Msg: "没有 " + g.Kind + " 报告（" + g.Lang + "）；运行 " + cmd + " 生成"}
}
