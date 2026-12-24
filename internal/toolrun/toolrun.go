// Package toolrun 运行外部工具（格式化与静态检查、单元测试与覆盖率、冒烟测试）并写报告（MOD-16）。
// 全量检查不调用本模块，只读取报告（ADR-011）。
package toolrun

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/shell"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// MissingTool 是工具未安装时的错误；Hint 为安装命令，项目覆盖的命令没有内置提示时给出命令名（AC-014-2）。
type MissingTool struct{ Language, Command, Hint string }

func (e *MissingTool) Error() string {
	return fmt.Sprintf("%s 的工具 %s 未安装：%s", e.Language, e.Command, e.Hint)
}

// Lint 对项目声明且存在源文件的每种语言（only 非空时只对该语言），在该语言的 cwd（IF-062）下运行格式化检查与静态检查
// （项目配置的 tools 优先，否则用语言配置包的默认值），把问题与源码哈希写入 lint.json；only 非空时写入 lint-<only>.json，
// 源码哈希为该语言的 LangSourceHash（AC-014-3、AC-014-4、AC-061-2、AC-061-3）。快照须以 WithSources 加载。
//
// harness:IF-030
func Lint(s *workspace.Snapshot, only string) (*testreport.LintReport, error) {
	langs, err := selectLangs(s, only)
	if err != nil {
		return nil, err
	}
	hash := s.SourceHash()
	if only != "" {
		hash = s.LangSourceHash(only)
	}
	rep := &testreport.LintReport{SourceHash: hash, Issues: []testreport.LintIssue{}}
	for _, name := range langs {
		pack, ok := lang.PackFor(name)
		cwdRel, cwdAbs := langCwd(s, name)
		if !ok || !hasSourcesInCwd(s, name, cwdRel) {
			continue // cwd 下没有该语言的源文件时不运行它的工具（AC-014-4/B1、AC-061-2/B1）
		}
		set := s.Config.Lang(name)
		for _, cmd := range []string{set.Format, set.Lint} {
			if strings.TrimSpace(cmd) == "" {
				continue
			}
			t := configured(pack, cmd)
			if _, err := exec.LookPath(firstWord(t.Cmd)); err != nil {
				return nil, &MissingTool{Language: name, Command: firstWord(t.Cmd), Hint: t.Install}
			}
			out, code := run(cwdAbs, t.Cmd)
			rep.Issues = append(rep.Issues, parse(s.Root, cwdRel, t, out, code)...)
		}
	}
	if e := rep.Write(testreport.LintPath(s.Root, only)); e != nil {
		return rep, e
	}
	return rep, stageTool(s, only, "lint", testreport.LintPath("", only))
}

func selectLangs(s *workspace.Snapshot, only string) ([]string, error) {
	if only == "" {
		return s.Config.Languages, nil
	}
	if !slices.Contains(s.Config.Languages, only) {
		return nil, fmt.Errorf("语言 %s 未在项目配置的 languages 中声明（已声明：%s）", only, strings.Join(s.Config.Languages, ", "))
	}
	return []string{only}, nil
}

func langCwd(s *workspace.Snapshot, name string) (rel, abs string) {
	raw := strings.ReplaceAll(s.Config.Lang(name).Cwd, "\\", "/")
	rel = path.Clean(raw)
	if rel == "" || rel == "." {
		return ".", s.Root
	}
	return rel, filepath.Join(s.Root, filepath.FromSlash(rel))
}

func inCwd(filePath, cwdRel string) (string, bool) {
	if cwdRel == "." {
		return filePath, true
	}
	if rest, ok := strings.CutPrefix(filePath, cwdRel+"/"); ok {
		return rest, true
	}
	return "", false
}

func hasSourcesInCwd(s *workspace.Snapshot, name, cwdRel string) bool {
	for _, f := range s.Sources {
		if f.Lang != nil && f.Lang.Name() == name {
			if _, ok := inCwd(f.Path, cwdRel); ok {
				return true
			}
		}
	}
	return false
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
// 当 harness.json 的 start 非空且不以 none: 开头时，在独立进程组中后台启动 start，
// 按重试间隔循环执行 smoke 直到成功或超时（默认 15s），退出前可靠终止整个 start 进程组（AC-069-5）。
//
// harness:IF-032
func Smoke(s *workspace.Snapshot) (exit int, tail []string, err error) {
	cmd := strings.TrimSpace(s.Config.Smoke)
	if cmd == "" {
		return 0, nil, fmt.Errorf("项目配置没有声明冒烟测试命令（harness.json 的 smoke）")
	}
	return runSmoke(s.Root, s.Config.Start, cmd)
}

// run 在 dir 经 shell.Command 运行命令，返回合并的标准输出与标准错误、退出码。
func run(dir, cmd string) (string, int) {
	c := shell.Command(context.Background(), dir, cmd)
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

var (
	lineRe    = regexp.MustCompile(`^(?:vet: )?(\S+?):(\d+)(?::\d+)?:\s*(.*)$`)
	msbuildRe = regexp.MustCompile(`^(.+?)\((\d+)(?:,\d+)?\):\s*(.*)$`)
)

// parse 解析工具输出；退出码非 0 而没有解析出问题时，记一条不带文件的问题，消息为输出的最后 20 行。
// .harness/ 下的文件（门禁快照等运行时副本）丢弃，不进入报告（AC-014-4）。
// 项目根 root 下的绝对路径按 root 转为相对路径，相对路径按 cwd 换算为仓库相对路径（AC-059-2、AC-061-2）。
func parse(root, cwd string, t lang.Tool, out string, code int) []testreport.LintIssue {
	clean := func(p string) string { return relPath(root, cwd, p) }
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
			} else if m := msbuildRe.FindStringSubmatch(l); m != nil {
				n, _ := strconv.Atoi(m[2])
				add(testreport.LintIssue{File: clean(strings.TrimSpace(m[1])), Line: n, Tool: name, Msg: m[3]})
			}
		}
	}
	if code != 0 && len(issues) == 0 && dropped == 0 {
		issues = append(issues, testreport.LintIssue{Tool: name, Msg: fmt.Sprintf("退出码 %d：%s", code, strings.Join(lastLines(out, 20), "\n"))})
	}
	return issues
}

// relPath 规范化工具输出的路径：绝对路径若在 root 下（含符号链接解析后）转为相对 root 的路径，root 外保持原样；
// 相对路径按 cwd 换算为仓库相对路径。
func relPath(root, cwd, p string) string {
	p = filepath.Clean(strings.TrimPrefix(p, "./"))
	if filepath.IsAbs(p) {
		if root != "" {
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
	s := filepath.ToSlash(p)
	if cwd != "" && cwd != "." {
		s = path.Join(cwd, s)
	}
	return s
}

func lastLines(out string, n int) []string {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}
