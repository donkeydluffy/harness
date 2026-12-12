package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/preview"
)

var (
	makeTerminal = func(out io.Writer) app.Terminal { return newTerminal(out) }
	buildPreview = preview.Build
)

func previewCmd(root string, args []string, stdout, stderr io.Writer) int {
	var opt preview.Options
	var targets []string
	for _, a := range args {
		switch {
		case a == "--open":
			opt.Open = true
		case a == "--cascade":
			opt.Cascade = true
		case strings.HasPrefix(a, "-"):
			fmt.Fprintln(stderr, "用法：harness preview [目标] [--open] [--cascade]")
			return ExitInternal
		default:
			targets = append(targets, a)
		}
	}
	if len(targets) > 1 {
		fmt.Fprintln(stderr, "用法：harness preview [目标] [--open] [--cascade]")
		return ExitInternal
	}
	if len(targets) == 1 {
		opt.Target = targets[0]
	}
	res, err := buildPreview(root, opt)
	if err != nil {
		fmt.Fprintln(stderr, "harness preview:", err)
		return ExitViolated
	}
	fmt.Fprintln(stdout, res.Path)
	if res.OpenErr != nil {
		fmt.Fprintf(stderr, "harness preview: 无法自动打开浏览器（%v），请手动打开：%s\n", res.OpenErr, res.Path)
	}
	return ExitOK
}
