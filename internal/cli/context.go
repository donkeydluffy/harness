package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/donkeydluffy/harness/internal/app"
)

func indexCmd(root string, args []string, stdout, stderr io.Writer) int {
	format := "md"
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--format" || strings.HasPrefix(a, "--format="):
			if strings.Contains(a, "=") {
				_, format, _ = strings.Cut(a, "=")
			} else {
				if i+1 >= len(args) {
					fmt.Fprintln(stderr, "harness index: --format 需要参数（支持：md, json）")
					return ExitInternal
				}
				i++
				format = args[i]
			}
		default:
			fmt.Fprintf(stderr, "harness index: 未知参数 %q（用法：harness index [--format md|json]）\n", a)
			return ExitInternal
		}
	}
	out, err := app.Index(root, format)
	if err != nil {
		fmt.Fprintln(stderr, "harness index:", err)
		return ExitInternal
	}
	stdout.Write(out)
	return ExitOK
}

func contextCmd(root string, args []string, stdout, stderr io.Writer) int {
	format := "md"
	var ids []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--format" || strings.HasPrefix(a, "--format="):
			if strings.Contains(a, "=") {
				_, format, _ = strings.Cut(a, "=")
			} else {
				if i+1 >= len(args) {
					fmt.Fprintln(stderr, "harness context: --format 需要参数（支持：md, json）")
					return ExitInternal
				}
				i++
				format = args[i]
			}
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(stderr, "harness context: 未知参数 %q（用法：harness context <实体编号> [--format md|json]）\n", a)
			return ExitInternal
		default:
			ids = append(ids, a)
		}
	}
	if len(ids) != 1 {
		fmt.Fprintln(stderr, "用法：harness context <实体编号> [--format md|json]")
		return ExitInternal
	}
	out, err := app.Context(root, ids[0], format)
	if err != nil {
		fmt.Fprintln(stderr, "harness context:", err)
		return ExitViolated
	}
	stdout.Write(out)
	return ExitOK
}
