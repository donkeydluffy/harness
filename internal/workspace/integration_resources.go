package workspace

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"

	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

type embedScope struct {
	pattern string
	all     bool
}

// parseEmbedScopes 只解析 Go 源码中真实 //go:embed 指令的规范化匹配范围，不把字符串示例当成指令。
func parseEmbedScopes(root fs.FS, name string) ([]embedScope, error) {
	b, err := fs.ReadFile(root, name)
	if err != nil {
		return nil, err
	}
	if !strings.Contains(string(b), "//go:embed") {
		return nil, nil
	}
	f, err := parser.ParseFile(token.NewFileSet(), name, b, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	var scopes []embedScope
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
						return nil, err
					}
					pattern, err = strconv.Unquote(q)
					if err != nil {
						return nil, err
					}
					rest = rest[len(q):]
				} else {
					rest = rest[len(pattern):]
				}
				glob, all := strings.CutPrefix(pattern, "all:")
				if !fs.ValidPath(glob) || glob == "." {
					return nil, fmt.Errorf("%s embed 路径无效 %q", name, pattern)
				}
				scopes = append(scopes, embedScope{pattern: path.Join(path.Dir(name), glob), all: all})
			}
		}
	}
	return scopes, nil
}

// 只读取实际指令注释，避免把测试字符串里的 go:embed 示例当成输入。
func embedFiles(root fs.FS, name string, files map[string]bool, outScopes *[]embedScope) error {
	scopes, err := parseEmbedScopes(root, name)
	if err != nil {
		return err
	}
	for _, sc := range scopes {
		matches, err := fs.Glob(root, sc.pattern)
		if err != nil {
			return err
		}
		count := 0
		for _, match := range matches {
			err = fs.WalkDir(root, match, func(p string, d fs.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if p != match && !sc.all && strings.ContainsAny(d.Name()[:1], "._") {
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
			return fmt.Errorf("%s embed 未匹配 %q", name, sc.pattern)
		}
		if outScopes != nil {
			*outScopes = append(*outScopes, sc)
		}
	}
	return nil
}

func segGlobMatch(pattern, target string, ci bool) bool {
	if ci {
		pattern, target = strings.ToLower(pattern), strings.ToLower(target)
	}
	ok, err := path.Match(pattern, target)
	return err == nil && ok
}

func hasHiddenEmbedSegment(rel string) bool {
	for _, seg := range strings.Split(rel, "/") {
		if seg != "" && (seg[0] == '.' || seg[0] == '_') {
			return true
		}
	}
	return false
}

func matchesEmbedScope(sc embedScope, p string, ci bool) bool {
	if segGlobMatch(sc.pattern, p, ci) {
		return true
	}
	for anc := path.Dir(p); anc != "." && anc != ""; anc = path.Dir(anc) {
		if segGlobMatch(sc.pattern, anc, ci) {
			rel := strings.TrimPrefix(p, anc+"/")
			if sc.all || !hasHiddenEmbedSegment(rel) {
				return true
			}
		}
	}
	return false
}

func inGoTestdataScope(packages map[string]bool, p string, ci bool) bool {
	pkgKeys := make(map[string]bool, len(packages))
	for pkg := range packages {
		pkgKeys[pathKey(pkg, ci)] = true
	}
	for cur := path.Dir(p); cur != "." && cur != ""; cur = path.Dir(cur) {
		base := path.Base(cur)
		if base == "testdata" || ci && strings.EqualFold(base, "testdata") {
			if pkgKeys[pathKey(path.Dir(cur), ci)] {
				return true
			}
		}
	}
	return false
}

func runnerInputs(root *os.Root, language string, set LangSetting, patterns []string, files map[string]bool, selections *[]string) error {
	resolve := func(name string) (string, error) { return checkedPath(root, set.Cwd, name, false) }
	if _, e := resolve("."); e != nil {
		return e
	}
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
		p, e := checkedPath(root, set.Cwd, ".config/nextest.toml", true)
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

// 只解析单个变量选择，不尝试模拟 shell 的分词、替换或通配展开；未加引号展开同时校验 IFS 分词风险。
func chosenScript(w *syntax.Word, get func(string) string, ifsKnown bool) string {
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
	if !quoted {
		if !ifsKnown || strings.ContainsAny(val, " \t\r\n*?[") {
			return ""
		}
		if ifs := get("IFS"); ifs != "" && strings.ContainsAny(val, ifs) {
			return ""
		}
	}
	return val
}

// hasUnsafeUnquoted 判断词中是否存在可能触发分词或通配歧义的未加引号动态展开。
func hasUnsafeUnquoted(w *syntax.Word, get func(string) string, ifsKnown bool) bool {
	for _, part := range w.Parts {
		switch part.(type) {
		case *syntax.Lit, *syntax.SglQuoted, *syntax.DblQuoted:
		case *syntax.ParamExp:
			if chosenScript(&syntax.Word{Parts: []syntax.WordPart{part}}, get, ifsKnown) == "" {
				return true
			}
		default:
			return true
		}
	}
	return false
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
			case *syntax.ParamExp, *syntax.CmdSubst, *syntax.ArithmExp, *syntax.ProcSubst, *syntax.ExtGlob, *syntax.BraceExp:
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
	ro := map[string]bool{}
	shellFD := newFDState()
	direct := map[*syntax.CallExpr]bool{}
	topLevel := map[*syntax.CallExpr]bool{}
	for _, stmt := range tree.Stmts {
		if c, ok := stmt.Cmd.(*syntax.CallExpr); ok && !stmt.Background {
			topLevel[c] = true
			if len(stmt.Redirs) == 0 {
				direct[c] = true
			}
		}
	}
	ifsKnown := func() bool { return !shadow["IFS"] && !shadow[""] }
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
	checkROMutate := func(name string) bool {
		if ro[""] || (name != "" && ro[name]) {
			err = errScript
			return true
		}
		return false
	}
	syntax.Walk(tree, func(n syntax.Node) bool {
		if err != nil {
			return false
		}
		switch v := n.(type) {
		case *syntax.Stmt:
			if c, ok := v.Cmd.(*syntax.CallExpr); ok {
				redirects[c] = v.Redirs
			} else if len(v.Redirs) > 0 {
				shellFD = applyRedirs(shellFD, v.Redirs, true)
			}
		case *syntax.DeclClause:
			variant := ""
			if v.Variant != nil {
				variant = v.Variant.Value
			}
			isRO := variant == "readonly"
			for _, a := range v.Args {
				if a.Name == nil && a.Value != nil {
					w := runnerWords([]*syntax.Word{a.Value})[0]
					if w == "" && (variant == "readonly" || variant == "declare" || variant == "typeset" || variant == "local") {
						ro[""] = true
					} else if strings.HasPrefix(w, "-") && !strings.HasPrefix(w, "--") && strings.Contains(w[1:], "r") {
						isRO = true
					}
				}
			}
			for _, a := range v.Args {
				if a.Name == nil {
					if a.Value != nil {
						w := runnerWords([]*syntax.Word{a.Value})[0]
						if strings.HasPrefix(w, "-") || strings.HasPrefix(w, "+") {
							continue
						}
					}
					if isRO {
						ro[""] = true
					}
					shadow[""] = true
					continue
				}
				name := a.Name.Value
				if a.Value != nil && checkROMutate(name) {
					return false
				}
				if isRO {
					ro[name] = true
				}
				shadow[name] = true
			}
		case *syntax.ForClause:
			if it, ok := v.Loop.(*syntax.WordIter); ok {
				if checkROMutate(it.Name.Value) {
					return false
				}
				shadow[it.Name.Value] = true
			} else {
				if ro[""] || len(ro) > 0 {
					err = errScript
					return false
				}
				shadow[""] = true
			}
		case *syntax.ArithmCmd, *syntax.ArithmExp, *syntax.LetClause:
			if len(ro) > 0 {
				err = errScript
				return false
			}
			shadow[""] = true
		case *syntax.ParamExp:
			if v.Exp != nil && v.Param != nil {
				if checkROMutate(v.Param.Value) {
					return false
				}
				shadow[v.Param.Value] = true
			}
		}
		call, ok := n.(*syntax.CallExpr)
		if ok && len(call.Args) == 0 {
			for _, a := range call.Assigns {
				if a.Name == nil {
					if len(ro) > 0 {
						err = errScript
						return false
					}
				} else if checkROMutate(a.Name.Value) {
					return false
				}
			}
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
			if checkROMutate(a.Name.Value) {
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
		sawExec := false
	forward:
		for len(words) > 0 {
			switch path.Base(words[0]) {
			case "command", "exec", "builtin":
				wrapped = true
				name := words[0]
				if name == "exec" {
					sawExec = true
				}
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
				w := call.Args[len(call.Args)-len(words)]
				if hasUnsafeUnquoted(w, lookup, ifsKnown()) {
					err = errScript
					return false
				}
				if a == "" {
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
			if sawExec && len(redirects[call]) > 0 {
				shellFD = applyRedirs(shellFD, redirects[call], !topLevel[call])
			}
			return true
		}
		bin := words[0]
		base := path.Base(bin)
		if base == "printf" && len(words) > 1 && (words[1] == "-v" || strings.HasPrefix(words[1], "-v") || words[1] == "") {
			// 只肯定无条件、无格式变换且参数个数明确的赋值，其他写入使旧选择失效。
			if len(words) < 3 || words[1] != "-v" || !syntax.ValidName(words[2]) {
				if len(ro) > 0 {
					err = errScript
					return false
				}
				shadow[""] = true
			} else {
				k := words[2]
				if checkROMutate(k) {
					return false
				}
				value := ""
				if direct[call] && len(call.Args) == len(words) && len(words) == 5 && words[3] == "%s" {
					value = words[4]
					if value == "" {
						value = chosenScript(call.Args[4], lookup, ifsKnown())
					}
					if strings.ContainsAny(value, "*?[") {
						value = ""
					}
				}
				shadow[k] = value == ""
				bound[k] = value
			}
		}
		if base == "unset" {
			for _, arg := range words[1:] {
				if strings.HasPrefix(arg, "-") {
					continue
				}
				if arg == "" && len(ro) > 0 || checkROMutate(arg) {
					return false
				}
			}
		}
		if base == "readonly" || base == "declare" || base == "typeset" || base == "local" || base == "export" {
			isRO := base == "readonly"
			unRO := false
			afterDash := false
			for _, arg := range words[1:] {
				if !afterDash && arg == "--" {
					afterDash = true
					continue
				}
				if !afterDash && strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && strings.Contains(arg[1:], "r") {
					isRO = true
				}
				if !afterDash && strings.HasPrefix(arg, "+") && strings.Contains(arg[1:], "r") {
					unRO = true
				}
			}
			afterDash = false
			for _, arg := range words[1:] {
				if !afterDash && arg == "--" {
					afterDash = true
					continue
				}
				if !afterDash && (strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "+")) {
					continue
				}
				if arg == "" {
					if isRO {
						ro[""] = true
					}
					if len(ro) > 0 {
						err = errScript
						return false
					}
					shadow[""] = true
					continue
				}
				name, _, hasEq := strings.Cut(arg, "=")
				name = strings.TrimSuffix(name, "+")
				name, _, _ = strings.Cut(name, "[")
				if (hasEq || unRO) && checkROMutate(name) {
					return false
				}
				if isRO && name != "" {
					ro[name] = true
				}
				if name != "" {
					shadow[name] = true
				} else {
					shadow[""] = true
				}
			}
			shadow[""] = true
		}
		if base == "read" || base == "unset" || base == "let" || base == "readarray" || base == "mapfile" {
			if base == "let" && len(ro) > 0 {
				err = errScript
				return false
			}
			if base == "read" || base == "readarray" || base == "mapfile" {
				hasVar := false
				for i := 1; i < len(words); i++ {
					arg := words[i]
					if arg == "--" {
						for _, v := range words[i+1:] {
							hasVar = true
							if v == "" && len(ro) > 0 || checkROMutate(v) {
								return false
							}
						}
						break
					}
					if strings.HasPrefix(arg, "-") {
						if (base == "readarray" || base == "mapfile") && len(arg) == 2 && strings.ContainsAny(arg[1:], "dnOsuCc") && i+1 < len(words) {
							i++
						}
						continue
					}
					hasVar = true
					if arg == "" && len(ro) > 0 || checkROMutate(arg) {
						return false
					}
				}
				if (base == "readarray" || base == "mapfile") && !hasVar && checkROMutate("MAPFILE") {
					return false
				}
			}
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
			curFD := applyRedirs(shellFD, redirects[call], false)
			if curFD.amb["0"] {
				err = errScript
				return false
			}
			input := curFD.files["0"]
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
					arg = chosenScript(w, lookup, ifsKnown())
				} else if fdNum, ok := fdDeviceNum(arg); ok {
					if curFD.amb[fdNum] || curFD.files[fdNum] == "" {
						err = errScript
						return false
					}
					arg = curFD.files[fdNum]
					wrapped = true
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
