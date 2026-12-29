package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/toolrun"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// MissingTool 是工具未安装时 Run 返回的错误，供 cli 给出安装提示（AC-014-2）。
type MissingTool = toolrun.MissingTool

// ToolKinds 是由 Run 分派的工具检查和分片汇总（IF-038）。
var ToolKinds = []string{"lint", "unit", "smoke", "mutation", "perf", "integration", "collect"}

// Run 按检查种类分派。collect 只验证并还原分片，不启动语言工具。
// 常规工具检查写入本次报告（IF-030 ~ IF-032、IF-043、IF-048），
// 然后重新加载快照、运行同名区域的规则（lint.*、unit.*、smoke.*、mutation.*、perf.*）并返回结果（IF-038）。
// lang 非空时只对该语言运行（只对 lint、unit、integration 有效，其他 kind 给出 lang 时返回错误），规则按 IF-063 只检查该语言（AC-061-3）。
// 工具未安装时返回 *toolrun.MissingTool。
//
// harness:IF-038
func Run(root, kind, lang string) (engine.Report, error) {
	return RunPlatform(root, kind, lang, "")
}

// RunPlatform 为 IF-038 的跨平台补充配套入口（FLOW-52，ADR-062）：
// platform 非空时仅允许与 kind == "integration" 及非空 lang 组合，并透传至 toolrun.IntegrationPlatform。
func RunPlatform(root, kind, lang, platform string) (engine.Report, error) {
	registerRules()
	if lang != "" && kind != "lint" && kind != "unit" && kind != "integration" {
		return engine.Report{}, fmt.Errorf("--lang 只对 lint、unit、integration 有效，%s 不支持 --lang", kind)
	}
	if platform != "" {
		if kind != "integration" {
			return engine.Report{}, fmt.Errorf("--platform 只对 integration 有效，%s 不支持 --platform", kind)
		}
		if lang == "" {
			return engine.Report{}, fmt.Errorf("--platform 需要同时指定 --lang")
		}
		if !workspace.ValidPlatform(platform) {
			return engine.Report{}, fmt.Errorf("平台标识无效 %q", platform)
		}
	}
	opt := workspace.LoadOptions{WithSources: true, WithTests: kind != "integration" && kind != "collect"}
	s, err := workspace.Load(root, opt)
	if err != nil {
		return engine.Report{}, err
	}
	if lang != "" && !slices.Contains(s.Config.Languages, lang) {
		return engine.Report{}, fmt.Errorf("语言 %s 未在项目配置的 languages 中声明（已声明：%s）", lang, strings.Join(s.Config.Languages, ", "))
	}
	if platform != "" && strings.TrimSpace(s.Config.Lang(lang).PlatformTests[platform]) == "" {
		return engine.Report{}, fmt.Errorf("未配置 tools.%s.platformTests.%s", lang, platform)
	}
	var extra []engine.Violation
	switch kind {
	case "collect":
		if e := toolrun.Collect(s); e != nil {
			return engine.Report{Violations: []engine.Violation{{Rule: kind, File: workspace.ConfigFile, Line: 1, Msg: e.Error(), Fix: "在干净检出重新运行各语言分片后执行 harness check collect"}}}, nil
		}
		return engine.Report{}, nil
	case "integration":
		if err := toolrun.IntegrationPlatform(s, lang, platform); err != nil {
			return engine.Report{Violations: []engine.Violation{{Rule: kind, File: workspace.ConfigFile, Line: 1, Msg: err.Error(), Fix: "检查测试命令及报告路径，重新运行 harness check integration"}}}, nil
		}
		// IF-097 已核对本轮分片的产物。只有全语言执行才复核合并后的报告。
		if lang != "" {
			return engine.Report{}, nil
		}
		opt.WithTests = true
	case "lint":
		_, err = toolrun.Lint(s, lang)
	case "unit":
		_, err = toolrun.Unit(s, lang)
	case "mutation":
		_, err = toolrun.Mutation(s)
	case "perf":
		_, err = toolrun.Perf(s)
	case "smoke":
		if strings.TrimSpace(s.Config.Smoke) == "" {
			break // 未声明冒烟测试命令：是否必须声明由 smoke.01 判定（AC-027-1）
		}
		var code int
		var tail []string
		code, tail, err = toolrun.Smoke(s)
		if err == nil && code != 0 {
			extra = append(extra, engine.Violation{Rule: "smoke", File: workspace.ConfigFile, Line: 1,
				Msg: fmt.Sprintf("冒烟测试命令 %s 失败，退出码 %d，输出的最后几行：\n%s", s.Config.Smoke, code, strings.Join(tail, "\n")),
				Fix: "修复启动或冒烟测试失败的原因后重新运行 harness check smoke"})
		}
	default:
		return engine.Report{}, fmt.Errorf("不支持的检查 %s（可用：%s）", kind, strings.Join(ToolKinds, ", "))
	}
	if err != nil {
		return engine.Report{}, err
	}
	if s, err = workspace.Load(root, opt); err != nil {
		return engine.Report{}, err
	}
	if kind == "integration" {
		var report engine.Report
		for _, msg := range s.IntegrationProblems {
			report.Violations = append(report.Violations, engine.Violation{Rule: kind, File: workspace.ConfigFile, Line: 1, Msg: msg, Fix: "重新运行 harness check integration"})
		}
		return report, nil
	}
	s.OnlyLang = lang
	rep := engine.Run(s, engine.Selector{Prefixes: []string{kind}})
	if len(rep.Errors) > 0 {
		return rep, rep.Errors[0]
	}
	rep.Violations = append(rep.Violations, extra...)
	return rep, nil
}
