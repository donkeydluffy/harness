package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/metrics"
)

// statsCmd 输出规则统计、模块健康、演进耦合观测或单模块文件共现剖析（IF-045、IF-071、IF-078）。
func statsCmd(root string, args []string, stdout, stderr io.Writer) int {
	days, commits, modules, evolution, format, by, xray := 30, 0, false, false, "md", "", ""
	const statsUsage = "harness stats [--days N] [--modules] [--evolution [--commits N] [--by task|commit] [--xray <MOD-n>]] [--format md|json]"
	nextVal := func(flag string, i *int) (string, bool) {
		if strings.Contains(args[*i], "=") {
			_, v, _ := strings.Cut(args[*i], "=")
			return v, true
		}
		if *i+1 >= len(args) {
			fmt.Fprintf(stderr, "harness stats: %s 需要参数\n", flag)
			return "", false
		}
		*i++
		return args[*i], true
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--modules":
			modules = true
		case a == "--evolution":
			evolution = true
		case a == "--format" || strings.HasPrefix(a, "--format="):
			v, ok := nextVal("--format", &i)
			if !ok {
				return ExitInternal
			}
			if v != "md" && v != "json" {
				fmt.Fprintf(stderr, "harness stats: 不支持的格式 %q，支持的格式：md, json\n", v)
				return ExitInternal
			}
			format = v
		case a == "--days" || strings.HasPrefix(a, "--days="):
			v, ok := nextVal("--days", &i)
			if !ok {
				return ExitInternal
			}
			n, err := strconv.Atoi(v)
			if err != nil || n <= 0 {
				fmt.Fprintf(stderr, "harness stats: --days 需要正整数，得到 %q\n", v)
				return ExitInternal
			}
			days = n
		case a == "--commits" || strings.HasPrefix(a, "--commits="):
			v, ok := nextVal("--commits", &i)
			if !ok {
				return ExitInternal
			}
			n, err := strconv.Atoi(v)
			if err != nil || n <= 0 {
				fmt.Fprintf(stderr, "harness stats: --commits 需要正整数，得到 %q\n", v)
				return ExitInternal
			}
			commits = n
		case a == "--by" || strings.HasPrefix(a, "--by="):
			v, ok := nextVal("--by", &i)
			if !ok {
				return ExitInternal
			}
			if v != "task" && v != "commit" {
				fmt.Fprintf(stderr, "harness stats: 不支持的聚合维度 %q，支持：task, commit\n", v)
				return ExitInternal
			}
			by = v
		case a == "--xray" || strings.HasPrefix(a, "--xray="):
			v, ok := nextVal("--xray", &i)
			if !ok {
				return ExitInternal
			}
			if strings.TrimSpace(v) == "" {
				fmt.Fprintln(stderr, "harness stats: --xray 需要指定模块编号（如 MOD-01）")
				return ExitInternal
			}
			xray = strings.TrimSpace(v)
		default:
			fmt.Fprintf(stderr, "harness stats: 未知参数 %q（用法：%s）\n", a, statsUsage)
			return ExitInternal
		}
	}
	if modules && evolution {
		fmt.Fprintln(stderr, "harness stats: --modules 与 --evolution 不能同时使用")
		return ExitInternal
	}
	if !evolution && (commits > 0 || by != "" || xray != "") {
		fmt.Fprintln(stderr, "harness stats: --commits、--by 与 --xray 仅与 --evolution 配合使用")
		return ExitInternal
	}
	app.RegisterRules()
	if evolution {
		if xray != "" {
			return xrayReport(root, xray, commits, by, format, stdout, stderr)
		}
		return evolutionReport(root, commits, by, format, stdout, stderr)
	}
	if modules {
		return modulesReport(root, format, stdout, stderr)
	}
	st, err := metrics.Summarize(root, days, time.Now().UTC())
	if err != nil {
		fmt.Fprintln(stderr, "harness stats: 内部错误：", err)
		return ExitInternal
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 规则统计（近 %d 天）\n\n| 规则 | 拦截次数 |\n|---|---|\n", days)
	for _, r := range st.Rules {
		fmt.Fprintf(&b, "| %s | %d |\n", r.Rule, r.Blocks)
	}
	if st.FirstPass == nil {
		b.WriteString("\n任务首次检查通过率：无数据\n")
	} else {
		fmt.Fprintf(&b, "\n任务首次检查通过率：%s%%\n", strings.TrimSuffix(strconv.FormatFloat(*st.FirstPass, 'f', 1, 64), ".0"))
	}
	silent := "无"
	if len(st.Silent) > 0 {
		silent = strings.Join(st.Silent, ", ")
	}
	fmt.Fprintf(&b, "\n从未触发的规则：%s\n", silent)
	io.WriteString(stdout, b.String())
	return ExitOK
}

// modulesReport 输出模块健康报告（IF-045 Modules，AC-032-1、AC-032-2）：Markdown 与 JSON 取自同一份结果。
func modulesReport(root, format string, stdout, stderr io.Writer) int {
	hs, err := metrics.Modules(root, time.Now().UTC())
	if err != nil {
		fmt.Fprintln(stderr, "harness stats: 内部错误：", err)
		return ExitInternal
	}
	if format == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(hs); err != nil {
			fmt.Fprintln(stderr, "harness stats:", err)
			return ExitInternal
		}
		return ExitOK
	}
	var b strings.Builder
	b.WriteString("# 模块健康报告\n\n| 模块 | 行覆盖率 | 阈值 | 依赖违规 | 无效测试 | Open 技术债 | 未通过的验收用例 | 近 30 天拦截 |\n|---|---|---|---|---|---|---|---|\n")
	for _, h := range hs {
		cov := "无报告"
		if h.Coverage != nil {
			cov = fmt.Sprintf("%g%%", *h.Coverage)
		}
		fmt.Fprintf(&b, "| %s | %s | %g | %d | %d | %d | %d | %d |\n", h.Module, cov, h.Threshold, h.DepViolations, h.IneffectiveTests, h.OpenDebts, h.FailingCases, h.Blocks)
	}
	io.WriteString(stdout, b.String())
	return ExitOK
}

// evolutionReport 输出演进耦合与模块认知负载观测报告（IF-071，AC-073-1、AC-073-2）：Markdown 与 JSON 取自同一份结构体。
func evolutionReport(root string, commits int, by, format string, stdout, stderr io.Writer) int {
	rep, err := metrics.Evolution(root, metrics.EvolutionOptions{Commits: commits, By: by, Now: time.Now().UTC()})
	if err != nil {
		fmt.Fprintln(stderr, "harness stats:", err)
		return ExitInternal
	}
	if format == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintln(stderr, "harness stats:", err)
			return ExitInternal
		}
		return ExitOK
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 模块演进与耦合观测（近 %d 次提交，维度：%s，有效样本：%d）\n", rep.WindowCommits, rep.By, rep.Samples)
	if rep.InsufficientReason != "" {
		fmt.Fprintf(&b, "\n原因：%s\n\n模块列表：空\n变更共现对：空\n", rep.InsufficientReason)
		io.WriteString(stdout, b.String())
		return ExitOK
	}
	b.WriteString("\n## 模块演进与结构事实\n\n| 模块 | 变更数 | 任务数 | 增删行 | 非测试文件 | 代码行 | 接口数 | Fan-In | Fan-Out | 不稳定度 I | Owner | 作者数 | 近 30 天拦截 |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, m := range rep.Modules {
		owners := "—"
		if len(m.Owners) > 0 {
			owners = strings.Join(m.Owners, ", ")
		}
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d | %d | %d | %d | %.2f | %s | %d | %d |\n",
			m.Module, m.Commits, m.Tasks, m.LinesChanged, m.NonTestFiles, m.LOC, m.Interfaces,
			m.FanIn, m.FanOut, m.Instability, owners, m.Authors, m.Blocks30d)
	}
	b.WriteString("\n## 模块变更共现对\n\n")
	if len(rep.Couplings) == 0 {
		b.WriteString("无满足阈值的变更共现对\n")
	} else {
		b.WriteString("| 模块 A | 模块 B | 共现次数 | 耦合度 | 隐性耦合 (implicit) | 跨 Owner (crossOwner) |\n|---|---|---|---|---|---|\n")
		for _, c := range rep.Couplings {
			fmt.Fprintf(&b, "| %s | %s | %d | %.2f | %t | %t |\n", c.ModuleA, c.ModuleB, c.CoChanges, c.Coupling, c.Implicit, c.CrossOwner)
		}
	}
	hasRuleBlocks := false
	for _, m := range rep.Modules {
		if len(m.BlocksByRule) > 0 {
			hasRuleBlocks = true
			break
		}
	}
	if hasRuleBlocks {
		b.WriteString("\n## 近 30 天拦截规则分布\n\n| 模块 | 规则 | 拦截次数 |\n|---|---|---|\n")
		for _, m := range rep.Modules {
			if len(m.BlocksByRule) == 0 {
				continue
			}
			rules := make([]string, 0, len(m.BlocksByRule))
			for r := range m.BlocksByRule {
				rules = append(rules, r)
			}
			sort.Strings(rules)
			for _, r := range rules {
				fmt.Fprintf(&b, "| %s | %s | %d |\n", m.Module, r, m.BlocksByRule[r])
			}
		}
	}
	io.WriteString(stdout, b.String())
	return ExitOK
}

// xrayReport 输出单模块文件级变更热点与文件共现簇（IF-078，AC-076-1）：Markdown 与 JSON 取自同一份结构体。
func xrayReport(root, moduleID string, commits int, by, format string, stdout, stderr io.Writer) int {
	rep, err := metrics.XRay(root, moduleID, metrics.EvolutionOptions{Commits: commits, By: by, Now: time.Now().UTC()})
	if err != nil {
		fmt.Fprintln(stderr, "harness stats:", err)
		return ExitInternal
	}
	if format == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintln(stderr, "harness stats:", err)
			return ExitInternal
		}
		return ExitOK
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 模块文件共现剖析（%s，近 %d 次提交，维度：%s，有效样本：%d）\n", rep.Module, rep.WindowCommits, rep.By, rep.Samples)
	if rep.InsufficientReason != "" {
		fmt.Fprintf(&b, "\n原因：%s\n\n文件热点：空\n文件共现对：空\n", rep.InsufficientReason)
		io.WriteString(stdout, b.String())
		return ExitOK
	}
	b.WriteString("\n## 文件变更热点\n\n| 文件 | 变更数 | 增删行 | 作者数 |\n|---|---|---|---|\n")
	for _, f := range rep.Files {
		fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", f.File, f.Commits, f.LinesChanged, f.Authors)
	}
	b.WriteString("\n## 文件变更共现对\n\n")
	if len(rep.Couplings) == 0 {
		b.WriteString("无满足阈值的文件变更共现对\n")
	} else {
		b.WriteString("| 文件 A | 文件 B | 共现次数 | 耦合度 |\n|---|---|---|---|\n")
		for _, c := range rep.Couplings {
			fmt.Fprintf(&b, "| %s | %s | %d | %.2f |\n", c.FileA, c.FileB, c.CoChanges, c.Coupling)
		}
	}
	io.WriteString(stdout, b.String())
	return ExitOK
}
