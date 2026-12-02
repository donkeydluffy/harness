package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/metrics"
)

// statsCmd 输出规则统计（IF-045，AC-028-3）。
func statsCmd(root string, args []string, stdout, stderr io.Writer) int {
	days, modules, format := 30, false, "md"
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--modules":
			modules = true
		case args[i] == "--format" && i+1 < len(args):
			format, i = args[i+1], i+1
			if format != "md" && format != "json" {
				fmt.Fprintf(stderr, "harness stats: 不支持的格式 %q，支持的格式：md, json\n", format)
				return ExitInternal
			}
		case args[i] == "--days" && i+1 < len(args):
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n <= 0 {
				fmt.Fprintf(stderr, "harness stats: --days 需要正整数，得到 %q\n", args[i+1])
				return ExitInternal
			}
			days, i = n, i+1
		default:
			fmt.Fprintf(stderr, "harness stats: 未知参数 %q（用法：harness stats [--days N] [--modules] [--format md|json]）\n", args[i])
			return ExitInternal
		}
	}
	app.RegisterRules()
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
