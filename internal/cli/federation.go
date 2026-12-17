package cli

import (
	"fmt"
	"io"

	"github.com/donkeydluffy/harness/internal/app"
)

// workspaceCmd：harness workspace trace [--format md|json] | harness workspace check [--json]（IF-084，AC-081-3）。
func workspaceCmd(root string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "harness workspace: 用法：harness workspace trace [--format md|json] | harness workspace check [--json]")
		return ExitInternal
	}
	switch args[0] {
	case "trace":
		format, ok := parseFormatFlag("harness workspace trace", args[1:], stderr)
		if !ok {
			return ExitInternal
		}
		out, err := app.WorkspaceTrace(root, format)
		if err != nil {
			fmt.Fprintln(stderr, "harness workspace trace:", err)
			return ExitViolated
		}
		_, _ = stdout.Write(out)
		return ExitOK
	case "check":
		asJSON := false
		for _, a := range args[1:] {
			if a == "--json" {
				asJSON = true
				continue
			}
			fmt.Fprintf(stderr, "harness workspace check: 未知参数 %q（用法：harness workspace check [--json]）\n", a)
			return ExitInternal
		}
		rep, err := app.WorkspaceCheck(root)
		if err != nil {
			fmt.Fprintln(stderr, "harness workspace check:", err)
			return ExitViolated
		}
		if asJSON {
			if code := writeIndentedJSON("harness workspace check", rep, stdout, stderr); code != ExitOK {
				return code
			}
		} else if len(rep.Issues) == 0 {
			fmt.Fprintf(stdout, "跨仓契约兼容性检查通过（%d 个仓库，0 条不一致）\n", len(rep.Repos))
		} else {
			fmt.Fprintf(stdout, "跨仓契约兼容性检查发现 %d 条问题：\n", len(rep.Issues))
			for _, it := range rep.Issues {
				fmt.Fprintf(stdout, "- [%s -> %s] %s: %s\n", it.Consumer, it.Provider, it.ID, it.Message)
			}
		}
		if len(rep.Issues) > 0 {
			return ExitViolated
		}
		return ExitOK
	default:
		fmt.Fprintf(stderr, "harness workspace: 未知子命令 %q（用法：harness workspace trace [--format md|json] | harness workspace check [--json]）\n", args[0])
		return ExitInternal
	}
}
