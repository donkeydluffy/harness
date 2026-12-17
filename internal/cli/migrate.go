package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/donkeydluffy/harness/internal/app"
)

func parseFormatFlag(cmd string, args []string, stderr io.Writer) (string, bool) {
	format := "md"
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--format":
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "%s: --format 需要参数（支持：md, json）\n", cmd)
				return "", false
			}
			i++
			format = args[i]
		case strings.HasPrefix(a, "--format="):
			format = strings.TrimPrefix(a, "--format=")
		default:
			fmt.Fprintf(stderr, "%s: 未知参数 %q（用法：%s [--format md|json]）\n", cmd, a, cmd)
			return "", false
		}
	}
	if format != "md" && format != "json" {
		fmt.Fprintf(stderr, "%s: 不支持的格式 %q，支持：md, json\n", cmd, format)
		return "", false
	}
	return format, true
}

func writeIndentedJSON(cmd string, v any, stdout, stderr io.Writer) int {
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", cmd, err)
		return ExitInternal
	}
	return ExitOK
}

// migrateCmd：harness migrate scan [--format md|json]（IF-082，AC-079-1）。
func migrateCmd(root string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "scan" {
		fmt.Fprintln(stderr, "harness migrate: 用法：harness migrate scan [--format md|json]")
		return ExitInternal
	}
	format, ok := parseFormatFlag("harness migrate scan", args[1:], stderr)
	if !ok {
		return ExitInternal
	}
	rep, err := app.MigrateScan(root)
	if err != nil {
		fmt.Fprintln(stderr, "harness migrate scan: 内部错误：", err)
		return ExitInternal
	}
	if format == "json" {
		return writeIndentedJSON("harness migrate scan", rep, stdout, stderr)
	}
	var b strings.Builder
	langs := strings.Join(rep.Languages, ", ")
	if langs == "" {
		langs = "无"
	}
	fmt.Fprintf(&b, "# 老工程存量纳管评估报告\n\n- 语言分布：%s\n- 源文件数：%d\n- 总违规数：%d（可冻结噪音 %d / 不可冻结红线 %d）\n\n",
		langs, rep.SourceCount, rep.TotalViolations, rep.FreezableCount, rep.RedlineCount)
	if len(rep.Rules) == 0 {
		b.WriteString("当前无存量违规。\n")
	} else {
		b.WriteString("| 规则 | 违规数 | 分类 |\n|---|---|---|\n")
		for _, r := range rep.Rules {
			kind := "不可冻结红线"
			if r.Freezable {
				kind = "可冻结噪音"
			}
			fmt.Fprintf(&b, "| %s | %d | %s |\n", r.Rule, r.Count, kind)
		}
	}
	io.WriteString(stdout, b.String())
	return ExitOK
}

// baselineCmd：harness baseline freeze | shrink（IF-082，AC-079-1）。
func baselineCmd(root string, args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || (args[0] != "freeze" && args[0] != "shrink") {
		fmt.Fprintln(stderr, "harness baseline: 用法：harness baseline freeze | shrink")
		return ExitInternal
	}
	if args[0] == "freeze" {
		res, err := app.BaselineFreeze(root)
		if err != nil {
			fmt.Fprintln(stderr, "harness baseline freeze:", err)
			return ExitInternal
		}
		fmt.Fprintf(stdout, "已写入违规基线 %s（原有 %d 条 → 当前 %d 条，仅冻结白名单噪音规则）\n", res.File, res.Before, res.After)
		return ExitOK
	}
	res, err := app.BaselineShrink(root)
	if err != nil {
		fmt.Fprintln(stderr, "harness baseline shrink:", err)
		return ExitViolated
	}
	fmt.Fprintf(stdout, "已收缩违规基线 %s（原有 %d 条 → 当前 %d 条，移除 %d 条）\n", res.File, res.Before, res.After, res.Removed)
	return ExitOK
}
