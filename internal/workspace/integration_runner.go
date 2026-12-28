package workspace

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// bashNoArgLong 只放行不带额外参数且不读取外部初始化文件的 Bash 长选项。
func bashNoArgLong(a string) bool {
	switch a {
	case "--noprofile", "--norc", "--posix", "--login", "--restricted", "--verbose", "--noediting":
		return true
	}
	return false
}

// pythonOption 解析单条 Python 选项参数。返回更新后的下标、是否已匹配 -m/-c（skip=-1）或错误。
func pythonOption(a string, words []string, i int) (int, bool, error) {
	if a == "--check-hash-based-pycs" {
		if i+1 >= len(words) || !validPycsMode(words[i+1]) {
			return i, false, errScript
		}
		return i + 1, false, nil
	}
	if mode, ok := strings.CutPrefix(a, "--check-hash-based-pycs="); ok {
		if !validPycsMode(mode) {
			return i, false, errScript
		}
		return i, false, nil
	}
	if strings.HasPrefix(a, "--") || len(a) < 2 {
		return i, false, errScript
	}
	if a == "-m" || a == "-c" {
		if i+1 >= len(words) || words[i+1] == "" || (a == "-m" && strings.HasPrefix(words[i+1], "-")) {
			return i, false, errScript
		}
		return i, true, nil
	}
	flags := a[1:]
	for k := 0; k < len(flags); k++ {
		switch flags[k] {
		case 'b', 'B', 'd', 'E', 'I', 'O', 'P', 'q', 's', 'S', 'u', 'v', 'x':
		case 'W', 'X':
			if k+1 < len(flags) {
				return i, false, nil
			}
			if i+1 >= len(words) || words[i+1] == "" || strings.HasPrefix(words[i+1], "-") {
				return i, false, errScript
			}
			return i + 1, false, nil
		default:
			return i, false, errScript
		}
	}
	return i, false, nil
}

func validPycsMode(m string) bool {
	return m == "default" || m == "always" || m == "never"
}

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
		case shell && (a == "-o" || a == "+o" || a == "-O" || a == "+O"):
			i++
			if i >= len(words) || words[i] == "" || strings.HasPrefix(words[i], "-") {
				return 0, false, errScript
			}
		case shell:
			if base == "bash" && bashNoArgLong(a) {
				continue
			}
			if len(a) < 2 || strings.HasPrefix(a, "--") || strings.ContainsAny(a[1:], "oO") {
				return 0, false, errScript
			}
			body = body || strings.Contains(a, "c")
			stdin = stdin || strings.Contains(a, "s")
			if body && stdin {
				return 0, false, errScript
			}
		case python:
			next, done, err := pythonOption(a, words, i)
			if err != nil {
				return 0, false, err
			}
			if done {
				return -1, false, nil
			}
			i = next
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
