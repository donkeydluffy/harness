package workspace

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// 只读取实际指令注释，避免把测试字符串里的 go:embed 示例当成输入。
func embedFiles(root fs.FS, name string, files map[string]bool) error {
	b, err := fs.ReadFile(root, name)
	if err != nil {
		return err
	}
	if !strings.Contains(string(b), "//go:embed") {
		return nil
	}
	f, err := parser.ParseFile(token.NewFileSet(), name, b, parser.ParseComments)
	if err != nil {
		return err
	}
	for _, group := range f.Comments {
		for _, c := range group.List {
			rest, found := strings.CutPrefix(c.Text, "//go:embed")
			if !found || !strings.HasPrefix(rest, " ") && !strings.HasPrefix(rest, "\t") {
				continue
			}
			for rest = strings.TrimSpace(rest); rest != ""; rest = strings.TrimSpace(rest) {
				pattern := strings.Fields(rest)[0]
				if rest[0] == '"' || rest[0] == 96 {
					q, err := strconv.QuotedPrefix(rest)
					if err != nil {
						return err
					}
					pattern, err = strconv.Unquote(q)
					if err != nil {
						return err
					}
					rest = rest[len(q):]
				} else {
					rest = rest[len(pattern):]
				}
				glob, all := strings.CutPrefix(pattern, "all:")
				if !fs.ValidPath(glob) || glob == "." {
					return fmt.Errorf("%s embed 路径无效 %q", name, pattern)
				}
				matches, err := fs.Glob(root, path.Join(path.Dir(name), glob))
				if err != nil {
					return err
				}
				count := 0
				for _, match := range matches {
					err = fs.WalkDir(root, match, func(p string, d fs.DirEntry, e error) error {
						if e != nil {
							return e
						}
						if p != match && !all && strings.ContainsAny(d.Name()[:1], "._") {
							if d.IsDir() {
								return fs.SkipDir
							}
							return nil
						}
						if d.Type().IsRegular() {
							files[p] = true
							count++
						}
						return nil
					})
					if err != nil {
						return err
					}
				}
				if count == 0 {
					return fmt.Errorf("%s embed 未匹配 %q", name, pattern)
				}
			}
		}
	}
	return nil
}

func inputPath(root, cwd, name string) (string, error) {
	p := filepath.FromSlash(name)
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, cwd, p)
	}
	rel, err := filepath.Rel(root, p)
	if name == "" || err != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("输入路径缺失或越界 %q", name)
	}
	return filepath.ToSlash(rel), nil
}

func runnerInputs(root *os.Root, language string, set LangSetting, patterns []string, files map[string]bool, selections *[]string) error {
	resolve := func(name string) (string, error) { return inputPath(root.Name(), set.Cwd, name) }
	add := func(name string, overlay bool) error {
		if name == "" {
			if len(patterns) > 0 {
				return nil
			}
			return fmt.Errorf("动态输入须显式声明")
		}
		p, e := resolve(name)
		if e != nil {
			return e
		}
		files[p] = true
		if !overlay {
			return nil
		}
		raw, e := root.ReadFile(p)
		if e != nil {
			return e
		}
		var obj struct{ Replace map[string]string }
		if e := json.Unmarshal(raw, &obj); e != nil {
			return e
		}
		for from, to := range obj.Replace {
			if _, e := resolve(from); e != nil {
				return e
			}
			if to == "" {
				continue
			}
			replacement, e := resolve(to)
			if e != nil {
				return e
			}
			files[replacement] = true
		}
		return nil
	}
	if language == "rust" {
		p, e := resolve(".config/nextest.toml")
		if e != nil {
			return e
		}
		if _, e := root.Stat(p); !os.IsNotExist(e) {
			files[p] = true
		}
	}
	cmd := set.Test
	if language == "go" && os.Getenv("GOFLAGS") != "" {
		cmd += "\ngo " + os.Getenv("GOFLAGS")
	}
	script := func(name string, dynamic, wrapped bool) error {
		if !dynamic && !wrapped {
			return add(name, false)
		}
		p, e := resolve(name)
		if e != nil || name == "" || strings.HasPrefix(name, "-") || dynamic && (!files[p] || !MatchAny(patterns, p)) {
			return errScript
		}
		info, e := root.Lstat(p)
		if e != nil || !info.Mode().IsRegular() {
			return errScript
		}
		files[p] = true
		*selections = append(*selections, p)
		return nil
	}
	return scanRunner(cmd, language, 0, add, script, os.Getenv, nil)
}

var errScript = fmt.Errorf("无法确认脚本选择，请改用明确调用并在本语言声明所选文件后重跑")

// 只解析单个变量选择，不尝试模拟 shell 的分词、替换或通配展开。
func chosenScript(w *syntax.Word, get func(string) string) string {
	if len(w.Parts) != 1 {
		return ""
	}
	part := w.Parts[0]
	q, quoted := part.(*syntax.DblQuoted)
	if quoted {
		if q.Dollar || len(q.Parts) != 1 {
			return ""
		}
		part = q.Parts[0]
	}
	v, ok := part.(*syntax.ParamExp)
	if !ok || v.Param == nil || !syntax.ValidName(v.Param.Value) {
		return ""
	}
	size := 1 + len(v.Param.Value)
	if !v.Short {
		size += 2
	}
	if int(v.End().Offset()-v.Pos().Offset()) != size {
		return ""
	}
	val := get(v.Param.Value)
	if !quoted && strings.ContainsAny(val, " \t\r\n*?[") {
		return ""
	}
	return val
}

func runnerWords(args []*syntax.Word) []string {
	words := make([]string, len(args))
	for i, w := range args {
		var b strings.Builder
		dynamic := false

		syntax.Walk(w, func(n syntax.Node) bool {
			switch v := n.(type) {
			case *syntax.DblQuoted:

				for _, part := range v.Parts {
					if lit, ok := part.(*syntax.Lit); ok {
						b.WriteString(lit.Value)
					} else {
						dynamic = true
					}
				}
				return false
			case *syntax.SglQuoted:
				b.WriteString(v.Value)
			case *syntax.Lit:
				b.WriteString(strings.ReplaceAll(v.Value, `\ `, " "))
			case *syntax.ParamExp, *syntax.CmdSubst, *syntax.ArithmExp:
				dynamic = true
				return false
			}
			return true
		})
		words[i] = b.String()
		if dynamic {
			words[i] = ""
			if k, _, ok := strings.Cut(b.String(), "="); ok && strings.HasPrefix(k, "-") {
				words[i] = k + "="
			}
		}
	}

	return words
}

func scanRunner(cmd, language string, depth int, add func(string, bool) error, script func(string, bool, bool) error, get func(string) string, reports func(*syntax.File, map[*syntax.Word]bool) error) error {
	if depth > 16 {
		return fmt.Errorf("包装命令嵌套过深")
	}
	tree, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil {
		return fmt.Errorf("无法解析测试命令，请改用明确的脚本调用")
	}
	var bodies map[*syntax.Word]bool
	if reports != nil {
		bodies = make(map[*syntax.Word]bool)
	}
	// 声明、循环和读入会改变当前 shell 的变量。只在实际选择脚本时拒绝
	// 无法确定的值，普通工具前的 export 不影响其余静态输入。
	redirects := map[*syntax.CallExpr][]*syntax.Redirect{}
	shadow := map[string]bool{}
	bound := map[string]string{}
	direct := map[*syntax.CallExpr]bool{}
	for _, stmt := range tree.Stmts {
		if c, ok := stmt.Cmd.(*syntax.CallExpr); ok && !stmt.Background && len(stmt.Redirs) == 0 {
			direct[c] = true
		}
	}
	lookup := func(k string) string {
		if shadow[k] || shadow[""] {
			return ""
		}
		if v, ok := bound[k]; ok {
			return v
		}
		return get(k)
	}
	invalidate := func(assigns []*syntax.Assign) {
		for _, a := range assigns {
			if a.Name == nil {
				shadow[""] = true
			} else {
				shadow[a.Name.Value] = true
			}
		}
	}
	syntax.Walk(tree, func(n syntax.Node) bool {
		if err != nil {
			return false
		}
		switch v := n.(type) {
		case *syntax.Stmt:
			if c, ok := v.Cmd.(*syntax.CallExpr); ok {
				redirects[c] = v.Redirs
			}
		case *syntax.DeclClause:
			invalidate(v.Args)
		case *syntax.ForClause:
			if it, ok := v.Loop.(*syntax.WordIter); ok {
				shadow[it.Name.Value] = true
			} else {
				shadow[""] = true
			}
		case *syntax.ArithmCmd, *syntax.ArithmExp:
			shadow[""] = true
		case *syntax.ParamExp:
			if v.Exp != nil && v.Param != nil {
				shadow[v.Param.Value] = true
			}
		}
		call, ok := n.(*syntax.CallExpr)
		if ok && len(call.Args) == 0 {
			invalidate(call.Assigns)
		}
		if err != nil || !ok || len(call.Args) == 0 {
			return err == nil
		}
		words := runnerWords(call.Args)
		// 外层先展开命令行参数，前置赋值只影响子 shell。
		overrides := map[string]string{}
		for _, a := range call.Assigns {
			if a.Name == nil || a.Append || a.Index != nil {
				err = errScript
				return false
			}
			value := ""
			if a.Value != nil {
				value = runnerWords([]*syntax.Word{a.Value})[0]
			}
			overrides[a.Name.Value] = value
		}
		inherit := true
		child := func(k string) string {
			if v, ok := overrides[k]; ok || !inherit {
				return v
			}
			return lookup(k)
		}
		wrapped := depth > 0
	forward:
		for len(words) > 0 {
			switch path.Base(words[0]) {
			case "command", "exec", "builtin":
				wrapped = true
				name := words[0]
				words = words[1:]
				for len(words) > 0 && strings.HasPrefix(words[0], "-") {
					opt := words[0]
					words = words[1:]
					if opt == "--" {
						break
					}
					if name == "command" && (opt == "-v" || opt == "-V") {
						return true
					}
					if name == "command" && opt == "-p" || name == "exec" && opt == "-l" {
						continue
					}
					err = errScript
					return false
				}
				continue
			case "env":
			default:
				break forward
			}
			wrapped = true
			words = words[1:]
			for len(words) > 0 {
				a := words[0]
				if a == "" {
					w := call.Args[len(call.Args)-len(words)]
					if lit, ok := w.Parts[0].(*syntax.Lit); ok {
						if k, _, eq := strings.Cut(lit.Value, "="); eq && syntax.ValidName(k) {
							// 只保留赋值名，未知值不能用来证明脚本选择。
							a = k + "="
						}
					}
				}
				if a == "-u" && len(words) > 1 {
					overrides[words[1]] = ""
					words = words[2:]
					continue
				}
				if a == "-i" || a == "-" {
					clear(overrides)
					inherit = false
				}
				if k, v, ok := strings.Cut(a, "="); ok && syntax.ValidName(k) {
					overrides[k] = v
				}
				if a == "--" || a == "-i" || a == "-" || strings.Contains(a, "=") && !strings.HasPrefix(a, "-") {
					words = words[1:]
					continue
				}
				if strings.HasPrefix(a, "-") || a == "" {
					err = fmt.Errorf("无法确定 env 启动的命令")
					return false
				}
				break
			}
		}
		if len(words) == 0 {
			return true
		}
		bin := words[0]
		base := path.Base(bin)
		if base == "printf" && len(words) > 1 && (words[1] == "-v" || strings.HasPrefix(words[1], "-v") || words[1] == "") {
			// 只肯定无条件、无格式变换且参数个数明确的赋值，其他写入使旧选择失效。
			if len(words) < 3 || words[1] != "-v" || !syntax.ValidName(words[2]) {
				shadow[""] = true
			} else {
				k := words[2]
				value := ""
				if direct[call] && len(call.Args) == len(words) && len(words) == 5 && words[3] == "%s" {
					value = words[4]
					if value == "" {
						value = chosenScript(call.Args[4], lookup)
					}
					if strings.ContainsAny(value, "*?[") {
						value = ""
					}
				}
				shadow[k] = value == ""
				bound[k] = value
			}
		}
		if base == "read" || base == "unset" || base == "export" || base == "let" || base == "readarray" {
			shadow[""] = true
		}
		if base == "eval" || base == "source" || base == "." {
			err = errScript
			return false
		}
		if base == "cd" || base == "pushd" || base == "popd" {
			err = fmt.Errorf("请通过 cwd 指明工作目录")
			return false
		}
		if bin == "" {
			err = errScript
			return false
		}
		if strings.Contains(bin, "/") {
			err = script(bin, false, wrapped)
			if err != nil {
				return false
			}
		}
		switch base {
		case "sh", "bash", "python", "python3", "node", "ruby", "pwsh":
			i, body, e := interpreterArg(base, words)
			if e != nil {
				err = e
				return false
			}
			input, e := redirectedInput(redirects[call])
			if e != nil {
				err = e
				return false
			}
			if input != "" {
				err = script(input, false, true)
				if err != nil {
					return false
				}
			}
			if i == 0 && input == "" {
				err = errScript
				return false
			}
			if i > 0 {
				arg := words[i]
				w := call.Args[len(call.Args)-len(words)+i]
				if body {
					if arg == "" {
						err = errScript
						return false
					}
					if reports != nil {
						bodies[w] = true
					}
					err = scanRunner(arg, language, depth+1, add, script, child, reports)
					return err == nil
				}
				dynamic := arg == ""
				if dynamic {
					arg = chosenScript(w, lookup)
				}
				err = script(arg, dynamic, wrapped || i > 1)
			}
		}
		for i := 1; err == nil && i < len(words); i++ {
			key, value, eq := strings.Cut(words[i], "=")
			overlay := language == "go" && (key == "-overlay" || key == "--overlay")
			if !overlay && !(language == "rust" && key == "--config-file") {
				continue
			}
			if !eq {
				i++
				if i >= len(words) {
					err = fmt.Errorf("%s 缺少文件", key)
					break
				}
				value = words[i]
			}
			err = add(value, overlay)
		}
		return err == nil
	})
	if err == nil && reports != nil {
		return reports(tree, bodies)
	}
	return err
}
