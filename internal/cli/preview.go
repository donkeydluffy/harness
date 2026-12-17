package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/preview"
)

var (
	makeTerminal       = func(out io.Writer) app.Terminal { return newTerminal(out) }
	buildPreview       = preview.Build
	previewInteractive = defaultPreviewInteractive
)

func defaultPreviewInteractive() bool {
	if strings.EqualFold(os.Getenv("CI"), "true") || os.Getenv("CI") == "1" || strings.EqualFold(os.Getenv("HEADLESS"), "true") {
		return false
	}
	return isTerminal(os.Stdin.Fd()) && isTerminal(os.Stdout.Fd())
}

func previewCmd(root string, args []string, stdout, stderr io.Writer) int {
	var opt preview.Options
	var openFlag, noOpenFlag bool
	var targets []string
	for _, a := range args {
		switch {
		case a == "--open":
			openFlag = true
		case a == "--no-open":
			noOpenFlag = true
		case a == "--cascade":
			opt.Cascade = true
		case strings.HasPrefix(a, "-"):
			fmt.Fprintln(stderr, "用法：harness preview [目标] [--open] [--no-open] [--cascade]")
			return ExitInternal
		default:
			targets = append(targets, a)
		}
	}
	if openFlag && noOpenFlag {
		fmt.Fprintln(stderr, "harness preview: --open 与 --no-open 不能同时使用")
		return ExitInternal
	}
	if len(targets) > 1 {
		fmt.Fprintln(stderr, "用法：harness preview [目标] [--open] [--no-open] [--cascade]")
		return ExitInternal
	}
	if len(targets) == 1 {
		opt.Target = targets[0]
	}
	switch {
	case openFlag:
		opt.Open = true
	case noOpenFlag:
		opt.Open = false
	default:
		opt.Open = previewInteractive()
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
