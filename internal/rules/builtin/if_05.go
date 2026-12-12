package builtin

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/vcs"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// if05：模块对外导出面守卫（AC-068-1，ADR-040）：
// 在 git 仓库中对比 HEAD 增量检查模块 Public 路径下新增的公开导出（通过 MOD-14 的 IF-064 Exporter 提取，未实现的语言跳过）：
// Kind: fix 任务禁止向 MOD.Public 新增公开导出；普通任务新增公开导出必须带架构中存在的 harness:IF-n 锚点；
// HEAD 中已存在的存量导出与非 MOD.Public 路径下的导出不受影响。
type if05 struct{}

func (if05) ID() string          { return "if.05" }
func (if05) Covers() []string    { return []string{"AC-068-1"} }
func (if05) Needs() engine.Input { return engine.InputSources | engine.InputGit }
func (if05) Fix() string {
	return "先在架构设计中声明对应 IF-n 并在公开导出上方加 // harness:IF-n 锚点；Kind: fix 任务不得扩大模块公开导出面"
}

func (if05) Check(s *workspace.Snapshot) []engine.Violation {
	if s.Repo == nil {
		return nil
	}
	if s.CommitRange != "" {
		sets, missing := changeSets(s)
		if missing != nil {
			return []engine.Violation{*missing}
		}
		var out []engine.Violation
		for _, cs := range sets {
			out = append(out, checkPublicExports(s, cs.Files, cs.Before, cs.After, changeTask(s, cs))...)
		}
		return out
	}
	diffs, err := s.Repo.DiffFiles("HEAD")
	if err != nil {
		return nil // 尚无 HEAD 提交时跳过
	}
	before := func(p string) []byte {
		b, err := s.Repo.FileAt("HEAD", p)
		if err != nil {
			return nil
		}
		return b
	}
	after := func(p string) []byte {
		b, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(p)))
		if err != nil {
			return nil
		}
		return b
	}
	var curTask *model.Entity
	if s.Message != "" {
		curTask = commitTask(s, changeSet{Commit: &vcs.Commit{Message: s.Message, Trailers: vcs.ParseTrailers(s.Message)}})
	}
	if curTask == nil {
		curTask = changeTask(s, changeSet{})
	}
	return checkPublicExports(s, diffs, before, after, curTask)
}

func checkPublicExports(s *workspace.Snapshot, files []vcs.FileChange, before, after func(string) []byte, curTask *model.Entity) []engine.Violation {
	mods := liveArch(s, "MOD")
	fixTask := curTask != nil && strings.TrimSpace(curTask.Fields["Kind"]) == "fix"
	var out []engine.Violation
	for _, fc := range files {
		if fc.Status == "D" {
			continue
		}
		mod := publicOwner(mods, fc.Path)
		if mod == nil {
			continue
		}
		exp, ok := lang.ExporterFor(fc.Path)
		if !ok {
			continue
		}
		afterSrc := after(fc.Path)
		if len(afterSrc) == 0 {
			continue
		}
		had := map[string]bool{}
		if beforeSrc := before(fc.Path); len(beforeSrc) > 0 {
			for _, e := range exp.Exports(fc.Path, beforeSrc) {
				had[e.Kind+":"+e.Name] = true
			}
		}
		for _, e := range exp.Exports(fc.Path, afterSrc) {
			if had[e.Kind+":"+e.Name] {
				continue
			}
			switch {
			case fixTask:
				out = append(out, engine.Violation{
					File: fc.Path, Line: e.Line,
					Msg: fmt.Sprintf("Kind: fix 任务 %s 禁止向 %s 公开路径新增导出 %s", curTask.ID, mod.ID, e.Name),
				})
			case e.Anchor == "":
				out = append(out, engine.Violation{
					File: fc.Path, Line: e.Line,
					Msg: fmt.Sprintf("%s 公开路径新增导出 %s 缺少 // harness:IF-n 锚点", mod.ID, e.Name),
				})
			default:
				ent := s.Project.ByID[e.Anchor]
				if ent == nil || ent.Kind != "IF" {
					out = append(out, engine.Violation{
						File: fc.Path, Line: e.Line,
						Msg: fmt.Sprintf("%s 公开路径新增导出 %s 引用的 %s 不在架构设计中", mod.ID, e.Name, e.Anchor),
					})
				}
			}
		}
	}
	return out
}

func publicOwner(mods []*model.Entity, p string) *model.Entity {
	for _, m := range mods {
		if workspace.MatchAny(m.List("Public"), p) {
			return m
		}
	}
	return nil
}
