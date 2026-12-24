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

func runnerInputs(root *os.Root, language string, set LangSetting, declared bool, files map[string]bool) error {
	resolve := func(name string) (string, error) { return inputPath(root.Name(), set.Cwd, name) }
	add := func(name string, overlay bool) error {
		if name == "" {
			if declared {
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
	return scanRunner(cmd, language, 0, add)
}

func scanRunner(cmd, language string, depth int, add func(string, bool) error) error {
	if depth > 16 {
		return fmt.Errorf("包装命令嵌套过深")
	}
	tree, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil {
		return fmt.Errorf("无法解析测试命令，请改用明确的脚本调用")
	}
	syntax.Walk(tree, func(n syntax.Node) bool {
		call, ok := n.(*syntax.CallExpr)
		if err != nil || !ok || len(call.Args) == 0 {
			return err == nil
		}
		words := make([]string, len(call.Args))
		for i, w := range call.Args {
			var b strings.Builder
			dynamic := false
			syntax.Walk(w, func(n syntax.Node) bool {
				switch v := n.(type) {
				case *syntax.SglQuoted:
					b.WriteString(v.Value)
				case *syntax.Lit:
					b.WriteString(v.Value)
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
		for len(words) > 0 && path.Base(words[0]) == "env" {
			words = words[1:]
			for len(words) > 0 {
				a := words[0]
				if a == "-u" && len(words) > 1 {
					words = words[2:]
					continue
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
		if base == "cd" || base == "pushd" || base == "popd" {
			err = fmt.Errorf("请通过 cwd 指明工作目录")
			return false
		}
		if strings.Contains(bin, "/") || bin == "" {
			err = add(bin, false)
			if err != nil {
				return false
			}
		}
		switch base {
		case "sh", "bash", "python", "python3", "node", "ruby", "pwsh":
			for i, arg := range words[1:] {
				if base == "sh" || base == "bash" {
					if strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && strings.Contains(arg, "c") {
						if i+2 >= len(words) || words[i+2] == "" {
							err = fmt.Errorf("无法确认命令字符串")
							return false
						}
						err = scanRunner(words[i+2], language, depth+1, add)
						return err == nil
					}
					if arg == "-s" {
						break
					}
				} else if arg == "-m" || arg == "-c" || arg == "-s" || arg == "-e" {
					break
				}
				if !strings.HasPrefix(arg, "-") {
					err = add(arg, false)
					break
				}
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
	return err
}
