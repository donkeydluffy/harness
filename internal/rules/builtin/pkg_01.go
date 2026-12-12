package builtin

import (
	"errors"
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

// pkg01：依赖清单中相对基线合并基点新增的直接依赖须登记在依赖白名单中，且该行引用存在的 ADR（AC-026-1）。
// 标注为间接的依赖不检查，只升级版本不算新增；testdata、vendor、node_modules 下的清单是样本或第三方代码，不检查。
type pkg01 struct{}

func (pkg01) ID() string       { return "pkg.01" }
func (pkg01) Covers() []string { return []string{"AC-026-1", "AC-060-1"} }
func (pkg01) Fix() string {
	return "在 " + model.DependenciesFile + " 登记新增的依赖（包、生态、License、ADR），并新增或引用说明引入理由的 ADR；不需要该依赖时从清单中删除"
}

func (pkg01) Check(s *workspace.Snapshot) []engine.Violation {
	if s.Repo == nil {
		return nil
	}
	base, err := s.Repo.MergeBase(s.Config.Baseline)
	if errors.Is(err, vcs.ErrNoCommits) {
		return []engine.Violation{{File: workspace.ConfigFile, Line: 1, Warn: true, Msg: "仓库还没有提交，跳过相对基线的比较"}}
	}
	if err != nil {
		return []engine.Violation{{File: workspace.ConfigFile, Line: 1,
			Msg: fmt.Sprintf("基线分支 %s 不存在或与 HEAD 没有合并基点，无法找出新增的依赖：在 harness.json 配置 baseline", s.Config.Baseline)}}
	}
	changed, err := s.Repo.DiffFiles(base)
	if err != nil {
		return []engine.Violation{{File: ".", Line: 1, Msg: "读取相对基线的改动失败：" + err.Error()}}
	}
	allowed := map[string]model.Dependency{}
	for _, d := range s.Project.Dependencies {
		allowed[d.Ecosystem+" "+d.Package] = d
	}
	var out []engine.Violation
	reported := map[string]bool{} // 白名单行的 ADR 问题只报告一次
	for _, fc := range changed {
		m, ok := lang.ManifesterFor(fc.Path)
		if !ok || fc.Status == "D" || thirdParty(s, fc.Path) {
			continue
		}
		src, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(fc.Path)))
		if err != nil {
			continue
		}
		had := map[string]bool{}
		if old, err := s.Repo.FileAt(base, fc.Path); err == nil {
			for _, d := range m.Dependencies(fc.Path, old) {
				had[d.Ecosystem+" "+d.Name] = true
			}
		}
		for _, d := range m.Dependencies(fc.Path, src) {
			key := d.Ecosystem + " " + d.Name
			if d.Indirect || had[key] {
				continue
			}
			row, ok := allowed[key]
			switch {
			case !ok:
				out = append(out, engine.Violation{File: fc.Path, Line: d.Line,
					Msg: fmt.Sprintf("新增依赖 %s（%s）没有登记在依赖白名单 %s 中", d.Name, d.Ecosystem, model.DependenciesFile)})
			case reported[key]:
			case !isADR(s, row.ADR):
				reported[key] = true
				what := "没有引用 ADR"
				if row.ADR != "" {
					what = "引用的 " + row.ADR + " 不存在"
				}
				out = append(out, engine.Violation{File: row.File, Line: row.Line,
					Msg: fmt.Sprintf("依赖白名单中 %s 的行%s（%s:%d 新增了该依赖）", d.Name, what, fc.Path, d.Line)})
			case !adrApproved(s, row.ADR):
				reported[key] = true
				out = append(out, engine.Violation{File: row.File, Line: row.Line,
					Msg: fmt.Sprintf("依赖白名单中 %s 引用的 %s 未批准或批准已失效，请先执行 harness approve %s（%s:%d 新增了该依赖）", d.Name, row.ADR, row.ADR, fc.Path, d.Line)})
			}
		}
	}
	return out
}

func isADR(s *workspace.Snapshot, id string) bool {
	e := s.Project.ByID[strings.TrimSpace(id)]
	return e != nil && e.Kind == "ADR"
}

// thirdParty 判断路径是否在 testdata 或统一忽略器（IF-067，含语言依赖/构建缓存目录与 .gitignore）范围内。
func thirdParty(s *workspace.Snapshot, p string) bool {
	if s.Ignore != nil && s.Ignore.Ignored(p, false) {
		return true
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "testdata" {
			return true
		}
	}
	return false
}
