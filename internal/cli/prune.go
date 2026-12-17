package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/donkeydluffy/harness/internal/metrics"
)

// pruneCmd 执行只读 7 类无用代码与冗余依赖候选审计（IF-080，AC-078-1）：有或无候选退出码均为 0，非法格式退出码 2。
func pruneCmd(root string, args []string, stdout, stderr io.Writer) int {
	format := "md"
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--format" || strings.HasPrefix(a, "--format="):
			if strings.Contains(a, "=") {
				_, format, _ = strings.Cut(a, "=")
			} else {
				if i+1 >= len(args) {
					fmt.Fprintln(stderr, "harness prune: --format 需要参数（支持：md, json）")
					return ExitInternal
				}
				i++
				format = args[i]
			}
		default:
			fmt.Fprintf(stderr, "harness prune: 未知参数 %q（用法：harness prune [--format md|json]）\n", a)
			return ExitInternal
		}
	}
	if format != "md" && format != "json" {
		fmt.Fprintf(stderr, "harness prune: 不支持的格式 %q，支持：md, json\n", format)
		return ExitInternal
	}
	rep, err := metrics.Prune(root)
	if err != nil {
		fmt.Fprintln(stderr, "harness prune: 内部错误：", err)
		return ExitInternal
	}
	if format == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintln(stderr, "harness prune:", err)
			return ExitInternal
		}
		return ExitOK
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 无用代码与冗余依赖候选审计（共 %d 项）\n\n", rep.Total)
	if rep.Total == 0 {
		b.WriteString("未发现无用代码或冗余依赖候选。\n")
	} else {
		b.WriteString("| 类别 | 文件 | 行号 | 关联编号 | 原因 | 建议动作 |\n|---|---|---|---|---|---|\n")
		for _, c := range rep.Candidates {
			ref := "—"
			if c.Ref != "" {
				ref = c.Ref
			}
			fmt.Fprintf(&b, "| %s | %s | %d | %s | %s | %s |\n", c.Category, c.File, c.Line, ref, c.Reason, c.Action)
		}
	}
	io.WriteString(stdout, b.String())
	return ExitOK
}
