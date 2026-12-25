package workspace

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// 仅解释入口选项。返回的下标与原始参数一一对应，供变量及 -c 正文定位。
func interpreterArg(base string, words []string) (int, bool, error) {
	shell := base == "sh" || base == "bash"
	python := base == "python" || base == "python3"
	stdin, body := false, false
	for i := 1; i < len(words); i++ {
		a := words[i]
		if a == "--" {
			if i+1 == len(words) {
				break
			}
			if stdin {
				break
			}
			return i + 1, body, nil
		}
		if a == "-" && python {
			break
		}
		if !strings.HasPrefix(a, "-") && !(shell && strings.HasPrefix(a, "+")) {
			if stdin {
				break
			}
			return i, body, nil
		}
		switch {
		case shell && (a == "-o" || a == "+o" || a == "-O" || a == "+O"), python && (a == "-W" || a == "-X" || a == "--check-hash-based-pycs"):
			i++
			if i >= len(words) || words[i] == "" || strings.HasPrefix(words[i], "-") {
				return 0, false, errScript
			}
		case shell:
			if len(a) < 2 || strings.HasPrefix(a, "--") || strings.ContainsAny(a[1:], "oO") {
				return 0, false, errScript
			}
			body = body || strings.Contains(a, "c")
			stdin = stdin || strings.Contains(a, "s")
			if body && stdin {
				return 0, false, errScript
			}
		case python:
			if a == "-m" || a == "-c" {
				return -1, false, nil
			}
			if strings.HasPrefix(a, "--") || strings.ContainsAny(a[1:], "mc") {
				return 0, false, errScript
			}
		case a == "-m" || a == "-c" || a == "-s" || a == "-e":
			return -1, false, nil
		}
	}
	if body {
		return 0, false, errScript
	}
	return 0, false, nil
}

func redirectedInput(redirs []*syntax.Redirect) (string, error) {
	var name string
	for _, r := range redirs {
		if r.N != nil && r.N.Value != "0" {
			continue
		}
		switch r.Op {
		case syntax.RdrIn:
			if name != "" || r.Word == nil {
				return "", errScript
			}
			name = runnerWords([]*syntax.Word{r.Word})[0]
			if name == "" || strings.ContainsAny(name, "*?[") {
				return "", errScript
			}
		case syntax.DplIn, syntax.RdrInOut, syntax.Hdoc, syntax.DashHdoc, syntax.WordHdoc:
			return "", errScript
		}
	}
	return name, nil
}
