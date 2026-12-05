// Package toolrun 运行外部工具（格式化与静态检查、单元测试与覆盖率、冒烟测试）并写报告（MOD-16）。
// 全量检查不调用本模块，只读取报告（ADR-011）。
package toolrun

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// MissingTool 是工具未安装时的错误；Hint 为安装命令，项目覆盖的命令没有内置提示时给出命令名（AC-014-2）。
type MissingTool struct{ Language, Command, Hint string }

func (e *MissingTool) Error() string {
	return fmt.Sprintf("%s 的工具 %s 未安装：%s", e.Language, e.Command, e.Hint)
}

// Lint 对项目声明且存在源文件的每种语言，运行格式化检查与静态检查（项目配置的 tools 优先，否则用语言配置包的默认值），
// 把问题与源码哈希写入 .harness/reports/lint.json（AC-014-3、AC-014-4）。快照须以 WithSources 加载。
//
// harness:IF-030
func Lint(s *workspace.Snapshot) (*testreport.LintReport, error) {
	rep := &testreport.LintReport{SourceHash: s.SourceHash(), Issues: []testreport.LintIssue{}}
	for _, name := range s.Config.Languages {
		pack, ok := lang.PackFor(name)
		if !ok || !hasSources(s, name) {
			continue // 没有该语言的源文件时不运行它的工具（AC-014-4/B1）
		}
		for _, which := range []string{"format", "lint"} {
			t := pack.Format
			if which == "lint" {
				t = pack.Lint
			}
			if cmd := s.Config.Tools[name][which]; cmd != "" {
				t = configured(pack, cmd)
			}
			if _, err := exec.LookPath(firstWord(t.Cmd)); err != nil {
				return nil, &MissingTool{Language: name, Command: firstWord(t.Cmd), Hint: t.Install}
			}
			out, code := run(s.Root, t.Cmd)
			rep.Issues = append(rep.Issues, parse(s.Root, t, out, code)...)
		}
	}
	return rep, rep.Write(filepath.Join(s.Root, testreport.LintFile))
}

// configured 返回项目配置的命令对应的工具：与语言配置包的默认命令相同时沿用配置包的输出格式与安装提示
// （harness init 把默认命令写入 tools），否则按行解析"文件:行: 消息"。
func configured(pack lang.Pack, cmd string) lang.Tool {
	for _, t := range []lang.Tool{pack.Format, pack.Lint} {
		if strings.Join(strings.Fields(t.Cmd), " ") == strings.Join(strings.Fields(cmd), " ") {
			return t
		}
	}
	return lang.Tool{Cmd: cmd, Output: "lines", Install: "安装 " + firstWord(cmd) + " 后重试"}
}

// Smoke 运行项目配置的冒烟测试命令，返回退出码与输出的最后 50 行（AC-027-4）。没有声明命令时返回错误。
//
// harness:IF-032
func Smoke(s *workspace.Snapshot) (exit int, tail []string, err error) {
	cmd := strings.TrimSpace(s.Config.Smoke)
	if cmd == "" {
		return 0, nil, fmt.Errorf("项目配置没有声明冒烟测试命令（harness.json 的 smoke）")
	}
	out, code := run(s.Root, cmd)
	return code, lastLines(out, 50), nil
}

func hasSources(s *workspace.Snapshot, name string) bool {
	for _, f := range s.Sources {
		if f.Lang != nil && f.Lang.Name() == name {
			return true
		}
	}
	return false
}

// run 在 root 以 sh -c 运行命令，返回合并的标准输出与标准错误、退出码。
func run(root, cmd string) (string, int) {
	c := exec.Command("sh", "-c", cmd)
	c.Dir = root
	var buf bytes.Buffer
	c.Stdout, c.Stderr = &buf, &buf
	err := c.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		code = -1
		buf.WriteString(err.Error())
	}
	return buf.String(), code
}

func firstWord(cmd string) string {
	if f := strings.Fields(cmd); len(f) > 0 {
		return f[0]
	}
	return ""
}

// toolName 取命令开头直到第一个参数（以 - . / $ 开头或含 /）的词，如 "go vet"、"gofmt"、"ruff check"。
func toolName(cmd string) string {
	var words []string
	for _, w := range strings.Fields(cmd) {
		if strings.ContainsAny(w[:1], "-./$") || strings.Contains(w, "/") {
			break
		}
		words = append(words, w)
	}
	if len(words) == 0 {
		return firstWord(cmd)
	}
	return strings.Join(words, " ")
}

var lineRe = regexp.MustCompile(`^(?:vet: )?(\S+?):(\d+)(?::\d+)?:\s*(.*)$`)

// parse 按工具的输出格式解析问题；退出码非 0 而没有解析出问题时，记一条不带文件的问题，消息为输出的最后 20 行。
// .harness/ 下的文件（门禁快照等运行时副本）丢弃，不进入报告（AC-014-4）。
// parse 解析工具输出；项目根 root 下的绝对路径转为仓库相对路径（cargo fmt 只输出绝对路径，AC-059-2）。
func parse(root string, t lang.Tool, out string, code int) []testreport.LintIssue {
	clean := func(p string) string { return relPath(root, p) }
	name := toolName(t.Cmd)
	var issues []testreport.LintIssue
	dropped := 0
	add := func(is testreport.LintIssue) {
		if is.File == ".harness" || strings.HasPrefix(is.File, ".harness/") {
			dropped++
			return
		}
		issues = append(issues, is)
	}
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		switch t.Output {
		case "files":
			f := strings.TrimPrefix(l, "Would reformat: ")
			if strings.ContainsAny(f, " \t") {
				continue // 汇总行，不是文件名
			}
			add(testreport.LintIssue{File: clean(f), Tool: name, Msg: "未按 " + name + " 的要求格式化"})
		default:
			if m := lineRe.FindStringSubmatch(l); m != nil {
				n, _ := strconv.Atoi(m[2])
				add(testreport.LintIssue{File: clean(m[1]), Line: n, Tool: name, Msg: m[3]})
			}
		}
	}
	if code != 0 && len(issues) == 0 && dropped == 0 {
		issues = append(issues, testreport.LintIssue{Tool: name, Msg: fmt.Sprintf("退出码 %d：%s", code, strings.Join(lastLines(out, 20), "\n"))})
	}
	return issues
}

// relPath 规范化工具输出的路径：去掉开头的 ./；位于 root 下的绝对路径（含 root 经符号链接解析后的形式）转为相对路径，
// root 外的绝对路径保持原样。
func relPath(root, p string) string {
	p = filepath.Clean(strings.TrimPrefix(p, "./"))
	if filepath.IsAbs(p) && root != "" {
		roots := []string{root}
		if real, err := filepath.EvalSymlinks(root); err == nil && real != root {
			roots = append(roots, real)
		}
		for _, r := range roots {
			if rel, err := filepath.Rel(r, p); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				p = rel
				break
			}
		}
	}
	return filepath.ToSlash(p)
}

func lastLines(out string, n int) []string {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}
