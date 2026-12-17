package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/donkeydluffy/harness/internal/app"
)

// doctorCmd 执行只读环境与配置诊断（IF-079，AC-077-1）：存在任一 fail 项退出码为 1，否则为 0。
func doctorCmd(root string, args []string, stdout, stderr io.Writer) int {
	asJSON := false
	for _, a := range args {
		switch a {
		case "--json":
			asJSON = true
		default:
			fmt.Fprintf(stderr, "harness doctor: 未知参数 %q（用法：harness doctor [--json]）\n", a)
			return ExitInternal
		}
	}
	rep, err := app.Doctor(root)
	if err != nil {
		fmt.Fprintln(stderr, "harness doctor: 内部错误：", err)
		return ExitInternal
	}
	if asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintln(stderr, "harness doctor:", err)
			return ExitInternal
		}
	} else {
		var b strings.Builder
		fmt.Fprintf(&b, "# 环境与配置诊断（通过 %d / 告警 %d / 失败 %d）\n\n", rep.Passed, rep.Warned, rep.Failed)
		for _, it := range rep.Items {
			fmt.Fprintf(&b, "- [%s] %s: %s\n", strings.ToUpper(it.Status), it.Name, it.Detail)
			if it.Fix != "" {
				fmt.Fprintf(&b, "  修复：%s\n", it.Fix)
			}
		}
		io.WriteString(stdout, b.String())
	}
	if rep.Failed > 0 {
		return ExitViolated
	}
	return ExitOK
}
