package workspace

import (
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/testreport"
)

// LangSetting 是一种语言合并后的设置（AC-061-1，ADR-033）。
type LangSetting struct {
	Format, Lint, Test, Mutation string            // 命令
	Cwd                          string            // 相对项目根的工作目录，缺省为 "."
	Runner                       string            // CI 运行该语言任务的机器，缺省为语言配置包的 Runner，再缺省为 ubuntu-latest
	PlatformTests                map[string]string // 可选的按目标平台补充集成测试命令（FR-120，ADR-062）
}

// Lang 返回语言 name 的设置：项目配置 tools.<name> 中非空的字段优先，其余取语言配置包（IF-034）的默认值。
// 不校验 Cwd，由规则 cfg.03 报告不存在或越出项目根的目录。
//
// harness:IF-062
func (c *Config) Lang(name string) LangSetting {
	var set LangSetting
	if pack, ok := lang.PackFor(name); ok {
		set.Format = pack.Format.Cmd
		set.Lint = pack.Lint.Cmd
		set.Test = pack.Test
		set.Mutation = pack.Mutation.Cmd
		set.Runner = pack.Runner
	}
	if c != nil {
		if ov := c.Tools[name]; ov != nil {
			if v := strings.TrimSpace(ov["format"]); v != "" {
				set.Format = v
			}
			if v := strings.TrimSpace(ov["lint"]); v != "" {
				set.Lint = v
			}
			if v := strings.TrimSpace(ov["test"]); v != "" {
				set.Test = v
			}
			if v := strings.TrimSpace(ov["mutation"]); v != "" {
				set.Mutation = v
			}
			if v := strings.TrimSpace(ov["cwd"]); v != "" {
				set.Cwd = v
			}
			if v := strings.TrimSpace(ov["runner"]); v != "" {
				set.Runner = v
			}
		}
		if pm := c.PlatformTests[name]; len(pm) > 0 {
			set.PlatformTests = map[string]string{}
			for plat, cmd := range pm {
				if v := strings.TrimSpace(cmd); v != "" {
					set.PlatformTests[plat] = v
				}
			}
		}
	}
	if set.Cwd == "" {
		set.Cwd = "."
	}
	if set.Runner == "" {
		set.Runner = "ubuntu-latest"
	}
	return set
}

// ReportGap 是一种语言没有可用报告：Kind 为 lint 或 unit，Stale 为 true 表示有报告但已过期（IF-063）。
type ReportGap struct {
	Kind, Lang string
	Stale      bool
}

// LintView 对每种声明了、有语言配置包且有源文件的语言选一份未过期的报告：全量报告（源码哈希等于 SourceHash）优先，
// 其次该语言的报告（源码哈希等于 LangSourceHash）；把选中的报告合并（IF-033 的 MergeLint）后返回，
// 选不到的语言列入 gaps（AC-061-3）。没有需要报告的语言时返回 nil 与空的 gaps。
//
// harness:IF-063
func (s *Snapshot) LintView() (*testreport.LintReport, []ReportGap) {
	langs := s.lintLangs()
	if len(langs) == 0 {
		return nil, nil
	}
	if s.Lint != nil && s.Lint.SourceHash == s.SourceHash() {
		return testreport.MergeLint(s.Lint), nil
	}
	var selected []*testreport.LintReport
	var gaps []ReportGap
	for _, name := range langs {
		rep := s.LangLint[name]
		if rep != nil && rep.SourceHash == s.LangSourceHash(name) {
			selected = append(selected, rep)
			continue
		}
		gaps = append(gaps, ReportGap{Kind: "lint", Lang: name, Stale: rep != nil || s.Lint != nil})
	}
	if len(selected) == 0 {
		return nil, gaps
	}
	return testreport.MergeLint(selected...), gaps
}

// UnitView 对每种声明了、有语言配置包且有可采集覆盖率非测试源文件的语言选一份未过期的报告：全量报告优先，
// 其次该语言的报告；把选中的报告合并（IF-033 的 MergeUnit）后返回，选不到的语言列入 gaps（AC-061-3）。
// 没有需要报告的语言时返回 nil 与空的 gaps。
func (s *Snapshot) UnitView() (*testreport.UnitReport, []ReportGap) {
	langs := s.unitLangs()
	if len(langs) == 0 {
		return nil, nil
	}
	if s.Unit != nil && s.Unit.SourceHash == s.SourceHash() {
		return testreport.MergeUnit(s.Unit), nil
	}
	var selected []*testreport.UnitReport
	var gaps []ReportGap
	for _, name := range langs {
		rep := s.LangUnit[name]
		if rep != nil && rep.SourceHash == s.LangSourceHash(name) {
			selected = append(selected, rep)
			continue
		}
		gaps = append(gaps, ReportGap{Kind: "unit", Lang: name, Stale: rep != nil || s.Unit != nil})
	}
	if len(selected) == 0 {
		return nil, gaps
	}
	return testreport.MergeUnit(selected...), gaps
}

func (s *Snapshot) lintLangs() []string {
	var out []string
	seen := map[string]bool{}
	for _, name := range s.Config.Languages {
		if seen[name] || (s.OnlyLang != "" && s.OnlyLang != name) {
			continue
		}
		seen[name] = true
		if _, ok := lang.PackFor(name); !ok {
			continue
		}
		if s.hasLangSource(name, false) {
			out = append(out, name)
		}
	}
	return out
}

func (s *Snapshot) unitLangs() []string {
	var out []string
	seen := map[string]bool{}
	for _, name := range s.Config.Languages {
		if seen[name] || (s.OnlyLang != "" && s.OnlyLang != name) {
			continue
		}
		seen[name] = true
		if _, ok := lang.PackFor(name); !ok {
			continue
		}
		if s.hasLangSource(name, true) {
			out = append(out, name)
		}
	}
	return out
}

func (s *Snapshot) hasLangSource(name string, coverableOnly bool) bool {
	for _, f := range s.Sources {
		if f.Lang == nil || f.Lang.Name() != name {
			continue
		}
		if !coverableOnly {
			return true
		}
		if f.Kind == lang.NotTest {
			if _, ok := lang.CovererFor(f.Path); ok {
				return true
			}
		}
	}
	return false
}
