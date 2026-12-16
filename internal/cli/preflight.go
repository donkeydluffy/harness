package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/donkeydluffy/harness/internal/app"
)

func preflightCmd(root string, args []string, stdout, stderr io.Writer) int {
	var cascade, asJSON bool
	var targets []string
	for _, a := range args {
		switch a {
		case "--cascade":
			cascade = true
			continue
		case "--json":
			asJSON = true
			continue
		}
		if strings.HasPrefix(a, "-") {
			fmt.Fprintln(stderr, "用法：harness preflight [--cascade] [--json] <产物或单位>")
			return ExitInternal
		}
		targets = append(targets, a)
	}
	if len(targets) != 1 {
		fmt.Fprintln(stderr, "用法：harness preflight [--cascade] [--json] <产物或单位>")
		return ExitInternal
	}
	rep, err := app.Preflight(root, targets[0], cascade)
	if err != nil {
		fmt.Fprintln(stderr, "harness preflight: 内部错误：", err)
		return ExitInternal
	}
	if asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintln(stderr, "harness preflight:", err)
			return ExitInternal
		}
	} else {
		fmt.Fprint(stdout, app.FormatPreflightText(rep))
	}
	if len(rep.Violations) > 0 {
		return ExitViolated
	}
	return ExitOK
}
