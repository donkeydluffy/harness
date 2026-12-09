package csharp

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Coverage 用 dotnet test 配合 coverlet（Cobertura XML）与 JUnit logger 运行测试并采集行覆盖率（IF-040，AC-063-7，ADR-035）。
// pattern 非空时把正则转为字面量传给 --filter "FullyQualifiedName~<token>"，再按原正则过滤 JUnit 测试名。
func (Lang) Coverage(root, pattern string) (bool, []string, map[string][]int, map[string][]int, error) {
	if _, err := exec.LookPath("dotnet"); err != nil {
		return false, nil, nil, nil, fmt.Errorf("未安装 dotnet，无法采集 C# 覆盖率；安装：%s", dotnetInstall)
	}
	tmp, err := os.MkdirTemp("", "harness-csharp-*")
	if err != nil {
		return false, nil, nil, nil, err
	}
	defer os.RemoveAll(tmp)
	junit := filepath.Join(tmp, "junit.xml")

	args := []string{
		"test",
		"--collect:XPlat Code Coverage",
		"--results-directory", tmp,
		"--logger", "junit;LogFilePath=" + junit,
	}
	if tok := filterToken(pattern); tok != "" {
		args = append(args, "--filter", "FullyQualifiedName~"+tok)
	}
	cmd := exec.Command("dotnet", args...)
	cmd.Dir = root
	var outBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &outBuf, &outBuf
	testErr := cmd.Run()

	var re *regexp.Regexp
	if pattern != "" {
		re, _ = regexp.Compile(pattern)
	}
	tests, failed, hasJUnit := junitCases(junit, re)
	executed, statements := collectCobertura(root, tmp)
	if testErr != nil && !hasJUnit && len(statements) == 0 {
		return false, nil, nil, nil, fmt.Errorf("dotnet %s 失败（%v）：%s", strings.Join(args, " "), testErr, tail(outBuf.String(), 5))
	}
	return testErr == nil && !failed && len(tests) > 0, tests, executed, statements, nil
}

// filterToken 把 toolrun 的正则 pattern（如 "IF_002([^0-9]|$)"）转为 dotnet test --filter 支持的字面量前缀。
func filterToken(pattern string) string {
	if pattern == "" {
		return ""
	}
	if i := strings.IndexAny(pattern, "([\\^$*+?{|"); i >= 0 {
		return pattern[:i]
	}
	return pattern
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func junitCases(file string, filter *regexp.Regexp) ([]string, bool, bool) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, false, false
	}
	type tc struct {
		Name    string    `xml:"name,attr"`
		Failure *struct{} `xml:"failure"`
		Error   *struct{} `xml:"error"`
		Skipped *struct{} `xml:"skipped"`
	}
	type suite struct {
		Cases []tc `xml:"testcase"`
	}
	var suites []suite
	var multi struct {
		Suites []suite `xml:"testsuite"`
	}
	if xml.Unmarshal(b, &multi) == nil && len(multi.Suites) > 0 {
		suites = multi.Suites
	} else {
		var single suite
		if xml.Unmarshal(b, &single) != nil {
			return nil, false, false
		}
		suites = []suite{single}
	}
	seen, failed := map[string]bool{}, false
	var out []string
	for _, s := range suites {
		for _, c := range s.Cases {
			if c.Skipped != nil {
				continue
			}
			if filter != nil && !filter.MatchString(c.Name) {
				continue
			}
			failed = failed || c.Failure != nil || c.Error != nil
			if !seen[c.Name] {
				seen[c.Name] = true
				out = append(out, c.Name)
			}
		}
	}
	sort.Strings(out)
	return out, failed, true
}

func collectCobertura(root, resultsDir string) (map[string][]int, map[string][]int) {
	execSet := map[string]map[int]bool{}
	stmtSet := map[string]map[int]bool{}
	_ = filepath.WalkDir(resultsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), "cobertura.xml") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		parseCobertura(root, b, execSet, stmtSet)
		return nil
	})
	return sortedMap(execSet), sortedMap(stmtSet)
}

func parseCobertura(root string, data []byte, execSet, stmtSet map[string]map[int]bool) {
	var doc struct {
		Sources  []string `xml:"sources>source"`
		Packages []struct {
			Classes []struct {
				Filename string `xml:"filename,attr"`
				Lines    []struct {
					Number int `xml:"number,attr"`
					Hits   int `xml:"hits,attr"`
				} `xml:"lines>line"`
			} `xml:"classes>class"`
		} `xml:"packages>package"`
	}
	if xml.Unmarshal(data, &doc) != nil {
		return
	}
	roots := []string{root}
	if real, err := filepath.EvalSymlinks(root); err == nil && real != root {
		roots = append(roots, real)
	}
	for _, pkg := range doc.Packages {
		for _, cls := range pkg.Classes {
			rel, ok := resolveCoberturaPath(roots, doc.Sources, cls.Filename)
			if !ok {
				continue
			}
			if stmtSet[rel] == nil {
				stmtSet[rel] = map[int]bool{}
			}
			if execSet[rel] == nil {
				execSet[rel] = map[int]bool{}
			}
			for _, ln := range cls.Lines {
				if ln.Number <= 0 {
					continue
				}
				stmtSet[rel][ln.Number] = true
				if ln.Hits > 0 {
					execSet[rel][ln.Number] = true
				}
			}
		}
	}
}

func resolveCoberturaPath(roots, sources []string, file string) (string, bool) {
	f := strings.TrimSpace(file)
	if f == "" {
		return "", false
	}
	// 先按绝对路径（或 Windows 风格路径）尝试相对 root 换算
	if filepath.IsAbs(f) {
		return under(roots, f)
	}
	for _, src := range sources {
		s := strings.TrimSpace(src)
		if s == "" {
			continue
		}
		joined := filepath.Join(s, filepath.FromSlash(strings.ReplaceAll(f, "\\", "/")))
		if rel, ok := under(roots, joined); ok {
			return rel, true
		}
	}
	clean := filepath.ToSlash(filepath.Clean(strings.ReplaceAll(f, "\\", "/")))
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", false
	}
	return clean, true
}

func under(roots []string, p string) (string, bool) {
	for _, r := range roots {
		if rel, err := filepath.Rel(r, p); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return filepath.ToSlash(rel), true
		}
	}
	return "", false
}

func sortedMap(in map[string]map[int]bool) map[string][]int {
	out := make(map[string][]int, len(in))
	for k, set := range in {
		if len(set) == 0 {
			continue
		}
		lines := make([]int, 0, len(set))
		for n := range set {
			lines = append(lines, n)
		}
		sort.Ints(lines)
		out[k] = lines
	}
	return out
}
