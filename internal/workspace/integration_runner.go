package workspace

import (
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// bashNoArgLong 只放行不带额外参数且不读取外部初始化文件的 Bash 长选项。
func bashNoArgLong(a string) bool {
	switch a {
	case "--noprofile", "--norc", "--posix", "--restricted", "--verbose", "--noediting":
		return true
	}
	return false
}

// shellShortOptions 仅放行不加载外部配置、不跳过脚本执行的 sh/bash 短选项组合。
func shellShortOptions(base, a string) (body, stdin, ok bool) {
	if len(a) < 2 || strings.HasPrefix(a, "--") || (a[0] != '-' && a[0] != '+') {
		return false, false, false
	}
	for i := 1; i < len(a); i++ {
		switch a[i] {
		case 'c':
			if a[0] != '-' {
				return false, false, false
			}
			body = true
		case 's':
			if a[0] != '-' {
				return false, false, false
			}
			stdin = true
		case 'a', 'b', 'C', 'e', 'f', 'h', 'm', 'p', 'u', 'v', 'x', 'B', 'H', 'P', 'T':
		case 'r':
			if base != "bash" || a[0] != '-' {
				return false, false, false
			}
		default:
			return false, false, false
		}
	}
	return body, stdin, !(body && stdin)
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
			if i >= len(words) || words[i] == "" || strings.HasPrefix(words[i], "-") || ((a == "-o" || a == "+o") && words[i] == "noexec") {
				return 0, false, errScript
			}
		case shell:
			if base == "bash" && bashNoArgLong(a) {
				continue
			}
			b, s, ok := shellShortOptions(base, a)
			if !ok {
				return 0, false, errScript
			}
			body = body || b
			stdin = stdin || s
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

type fdState struct {
	files map[string]string
	amb   map[string]bool
}

func newFDState() fdState {
	return fdState{files: map[string]string{}, amb: map[string]bool{}}
}

func (s fdState) clone() fdState {
	out := newFDState()
	for k, v := range s.files {
		out.files[k] = v
	}
	for k, v := range s.amb {
		out.amb[k] = v
	}
	return out
}

func normalizeFD(s string) (string, bool) {
	if s == "" {
		return "", false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return "", false
		}
	}
	s = strings.TrimLeft(s, "0")
	if s == "" {
		return "0", true
	}
	return s, true
}

func invalidateFD(cur *fdState, fd string) {
	cur.amb[fd] = true
	delete(cur.files, fd)
}

func invalidateAllFDs(cur *fdState) {
	for k := range cur.files {
		cur.amb[k] = true
		delete(cur.files, k)
	}
	cur.amb["0"] = true
}

func redirTargetFD(r *syntax.Redirect) (string, bool) {
	if r.N != nil && r.N.Value != "" {
		return normalizeFD(r.N.Value)
	}
	switch r.Op {
	case syntax.RdrIn, syntax.DplIn, syntax.RdrInOut, syntax.Hdoc, syntax.DashHdoc, syntax.WordHdoc:
		return "0", true
	default:
		return "1", true
	}
}

func isInputRedirOp(op syntax.RedirOperator) bool {
	switch op {
	case syntax.RdrIn, syntax.DplIn, syntax.RdrInOut, syntax.Hdoc, syntax.DashHdoc, syntax.WordHdoc:
		return true
	}
	return false
}

// applyRedirs 按 POSIX 从左到右顺序合并输入文件描述符绑定，统一规范化前导零 FD，
// 同步失效移动关闭源 FD、&>/&>> 的 fd 2 与命名变量 FD 关闭，避免重定向绕行。
func applyRedirs(base fdState, redirs []*syntax.Redirect, markAllInputAmbiguous bool) fdState {
	cur := base.clone()
	seen := map[string]bool{}
	for _, r := range redirs {
		dupWord := ""
		if (r.Op == syntax.DplIn || r.Op == syntax.DplOut) && r.Word != nil {
			dupWord = runnerWords([]*syntax.Word{r.Word})[0]
			if dupWord == "" {
				invalidateAllFDs(&cur)
			} else if srcRaw, moved := strings.CutSuffix(dupWord, "-"); moved && srcRaw != "" {
				if src, ok := normalizeFD(srcRaw); ok {
					invalidateFD(&cur, src)
				} else {
					invalidateAllFDs(&cur)
				}
			}
		}
		target, ok := redirTargetFD(r)
		if !ok {
			invalidateAllFDs(&cur)
			continue
		}
		if r.Op == syntax.RdrAll || r.Op == syntax.AppAll {
			invalidateFD(&cur, "1")
			invalidateFD(&cur, "2")
			continue
		}
		if !isInputRedirOp(r.Op) {
			invalidateFD(&cur, target)
			continue
		}
		if markAllInputAmbiguous {
			invalidateFD(&cur, target)
			continue
		}
		switch r.Op {
		case syntax.RdrIn:
			if seen[target] || cur.files[target] != "" || r.Word == nil {
				invalidateFD(&cur, target)
			} else {
				name := runnerWords([]*syntax.Word{r.Word})[0]
				if name == "" || strings.ContainsAny(name, "*?[") {
					invalidateFD(&cur, target)
				} else {
					cur.files[target] = name
					delete(cur.amb, target)
				}
			}
		case syntax.DplIn:
			src, srcOK := normalizeFD(dupWord)
			if seen[target] || cur.files[target] != "" || !srcOK || cur.amb[src] || cur.files[src] == "" {
				invalidateFD(&cur, target)
			} else {
				cur.files[target] = cur.files[src]
				delete(cur.amb, target)
			}
		case syntax.RdrInOut, syntax.Hdoc, syntax.DashHdoc, syntax.WordHdoc:
			invalidateFD(&cur, target)
		}
		seen[target] = true
	}
	return cur
}

func fdDeviceNum(arg string) (string, bool) {
	if arg == "/dev/stdin" {
		return "0", true
	}
	for _, prefix := range []string{"/dev/fd/", "/proc/self/fd/"} {
		if rest, ok := strings.CutPrefix(arg, prefix); ok {
			if norm, ok := normalizeFD(rest); ok {
				return norm, true
			}
		}
	}
	return "", false
}
