package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/donkeydluffy/harness/internal/app"
)

func preflightCmd(root string, args []string, stdout, stderr io.Writer) int {
	var cascade, byUnit, asJSON bool
	var targets []string
	for _, a := range args {
		switch a {
		case "--cascade":
			cascade = true
			continue
		case "--by-unit":
			byUnit = true
			continue
		case "--json":
			asJSON = true
			continue
		}
		if strings.HasPrefix(a, "-") {
			fmt.Fprintln(stderr, "用法：harness preflight [--by-unit] [--cascade] [--json] [<产物或单位>]")
			return ExitInternal
		}
		targets = append(targets, a)
	}
	if len(targets) > 1 {
		fmt.Fprintln(stderr, "用法：harness preflight [--by-unit] [--cascade] [--json] [<产物或单位>]")
		return ExitInternal
	}
	if len(targets) == 0 {
		if cascade {
			fmt.Fprintln(stderr, "harness preflight: 无目标全量预检不支持 --cascade，请去掉 --cascade 或指定单个目标")
			return ExitInternal
		}
		rep, err := app.PreflightAll(root, byUnit)
		if err != nil {
			fmt.Fprintln(stderr, "harness preflight: 内部错误：", err)
			return ExitInternal
		}
		if asJSON {
			if err := encodeJSON(stdout, rep); err != nil {
				fmt.Fprintln(stderr, "harness preflight:", err)
				return ExitInternal
			}
		} else {
			fmt.Fprint(stdout, app.FormatGuidedPreflightText(rep))
		}
		if len(rep.Violations) > 0 {
			return ExitViolated
		}
		return ExitOK
	}
	if byUnit {
		fmt.Fprintln(stderr, "harness preflight: --by-unit 仅用于无目标全量预检")
		return ExitInternal
	}
	rep, err := app.Preflight(root, targets[0], cascade)
	if err != nil {
		fmt.Fprintln(stderr, "harness preflight: 内部错误：", err)
		return ExitInternal
	}
	if asJSON {
		if err := encodeJSON(stdout, rep); err != nil {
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

func encodeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
