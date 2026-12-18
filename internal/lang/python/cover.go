package python

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

const pytestCovInstall = "pip install pytest pytest-cov"

// Coverage 自动探测 root 内的 Python 测试运行环境，在独立临时目录隔离 COVERAGE_FILE、JUnit XML 与
// Cobertura XML 采集测试结果与行覆盖率（IF-040，AC-087-1，ADR-052）。
func (Lang) Coverage(root, pattern string) (bool, []string, map[string][]int, map[string][]int, error) {
	absRoot := root
	if a, err := filepath.Abs(root); err == nil {
		absRoot = a
	}
	var re *regexp.Regexp
	if pattern != "" {
		var err error
		if re, err = regexp.Compile(pattern); err != nil {
			return false, nil, nil, nil, fmt.Errorf("无效测试匹配模式 %q：%w", pattern, err)
		}
	}
	bin, baseArgs, err := detectRunner(absRoot)
	if err != nil {
		return false, nil, nil, nil, err
	}
	tmpDir, err := os.MkdirTemp("", "harness-py-cov-*")
	if err != nil {
		return false, nil, nil, nil, fmt.Errorf("创建临时目录失败：%w", err)
	}
	defer os.RemoveAll(tmpDir)

	covXML, junitXML := filepath.Join(tmpDir, "coverage.xml"), filepath.Join(tmpDir, "junit.xml")
	args := append(append([]string{}, baseArgs...), "--cov=.", "--cov-report=xml:"+covXML, "--junitxml="+junitXML)
	if tok := filterToken(pattern); tok != "" {
		args = append(args, "-k", tok)
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = absRoot
	cmd.Env = []string{"COVERAGE_FILE=" + filepath.Join(tmpDir, ".coverage")}
	for _, kv := range os.Environ() {
		if k, _, ok := strings.Cut(kv, "="); !ok || !strings.EqualFold(k, "COVERAGE_FILE") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	var outBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &outBuf, &outBuf
	runErr := cmd.Run()
	output := outBuf.String()

	tests, failed, hasJUnit := pyJUnitCases(junitXML, re)
	executed, statements, hasCov := parsePyCobertura(absRoot, covXML)
	code := cmdExitCode(runErr)
	zeroMatch := pattern != "" && hasJUnit && len(tests) == 0 && !failed && (code == 0 || code == 5)

	if !hasJUnit || !hasCov {
		lo := strings.ToLower(output)
		for _, kw := range []string{"unrecognized arguments: --cov", "pytest-cov", "pytest_cov", "no module named pytest", "no module named 'pytest'"} {
			if strings.Contains(lo, kw) {
				return false, nil, nil, nil, fmt.Errorf("pytest 覆盖率采集缺少依赖；安装：%s；输出：%s", pytestCovInstall, tailLines(output, 5))
			}
		}
		if runErr != nil && !zeroMatch {
			return false, nil, nil, nil, fmt.Errorf("pytest 覆盖率采集失败（%v）；安装参考：%s；输出：%s", runErr, pytestCovInstall, tailLines(output, 5))
		}
	}
	// pytest 退出码 0=通过、1=测试失败、5=无匹配用例；2/3/4 等为收集/内部/参数错误，不得静默吞错。
	if runErr != nil && code != 1 && !zeroMatch {
		return false, nil, nil, nil, fmt.Errorf("pytest 覆盖率采集异常退出（%v）；安装参考：%s；输出：%s", runErr, pytestCovInstall, tailLines(output, 5))
	}
	if !hasJUnit {
		return false, nil, nil, nil, fmt.Errorf("pytest 未生成 JUnit 测试报告；安装参考：%s；输出：%s", pytestCovInstall, tailLines(output, 5))
	}
	if !hasCov {
		if zeroMatch {
			return false, []string{}, map[string][]int{}, map[string][]int{}, nil
		}
		return false, nil, nil, nil, fmt.Errorf("pytest 未生成 Cobertura 覆盖率报告（coverage.xml）；安装参考：%s；输出：%s", pytestCovInstall, tailLines(output, 5))
	}
	return !failed && len(tests) > 0, tests, executed, statements, nil
}

func cmdExitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return -1
}

func detectRunner(absRoot string) (string, []string, error) {
	subDir, pytestName, pythonNames := "bin", "pytest", []string{"python", "python3"}
	if runtime.GOOS == "windows" {
		subDir, pytestName, pythonNames = "Scripts", "pytest.exe", []string{"python.exe", "python3.exe"}
	}
	for _, venv := range []string{".venv", "venv"} {
		binDir := filepath.Join(absRoot, venv, subDir)
		if p := filepath.Join(binDir, pytestName); hasFile(p, true) {
			return p, nil, nil
		}
		for _, py := range pythonNames {
			if p := filepath.Join(binDir, py); hasFile(p, true) {
				return p, []string{"-m", "pytest"}, nil
			}
		}
	}
	for _, mgr := range []string{"uv", "poetry"} {
		if hasFile(filepath.Join(absRoot, mgr+".lock"), false) {
			if bin, err := exec.LookPath(mgr); err == nil {
				return bin, []string{"run", "pytest"}, nil
			}
		}
	}
	if bin, err := exec.LookPath("pytest"); err == nil {
		return bin, nil, nil
	}
	for _, py := range []string{"python3", "python"} {
		if bin, err := exec.LookPath(py); err == nil {
			return bin, []string{"-m", "pytest"}, nil
		}
	}
	return "", nil, fmt.Errorf("未探测到 pytest 或 Python 运行环境，无法采集 Python 覆盖率；安装：%s", pytestCovInstall)
}

func hasFile(p string, execOnly bool) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir() && (!execOnly || runtime.GOOS == "windows" || fi.Mode()&0o111 != 0)
}

func filterToken(pattern string) string {
	if i := strings.IndexAny(pattern, "([\\^$*+?{|"); i >= 0 {
		return pattern[:i]
	}
	return pattern
}

func tailLines(s string, n int) string {
	if s = strings.TrimSpace(s); s == "" {
		return ""
	}
	if lines := strings.Split(s, "\n"); len(lines) > n {
		return strings.Join(lines[len(lines)-n:], "\n")
	}
	return s
}

func pyJUnitCases(file string, filter *regexp.Regexp) ([]string, bool, bool) {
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
		Cases  []tc    `xml:"testcase"`
		Suites []suite `xml:"testsuite"`
	}
	var doc struct {
		XMLName xml.Name
		Cases   []tc    `xml:"testcase"`
		Suites  []suite `xml:"testsuite"`
	}
	if xml.Unmarshal(b, &doc) != nil || (doc.XMLName.Local != "testsuites" && doc.XMLName.Local != "testsuite") {
		return nil, false, false
	}
	seen, failed, out := map[string]bool{}, false, []string{}
	var walk func([]tc, []suite)
	walk = func(cases []tc, suites []suite) {
		for _, c := range cases {
			if c.Skipped != nil || (filter != nil && !filter.MatchString(c.Name)) {
				continue
			}
			failed = failed || c.Failure != nil || c.Error != nil
			if c.Name != "" && !seen[c.Name] {
				seen[c.Name] = true
				out = append(out, c.Name)
			}
		}
		for _, s := range suites {
			walk(s.Cases, s.Suites)
		}
	}
	walk(doc.Cases, doc.Suites)
	sort.Strings(out)
	return out, failed, true
}

func parsePyCobertura(absRoot, file string) (map[string][]int, map[string][]int, bool) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, false
	}
	var doc struct {
		XMLName  xml.Name `xml:"coverage"`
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
	if xml.Unmarshal(b, &doc) != nil {
		return nil, nil, false
	}
	roots := []string{absRoot}
	if real := resolveExisting(absRoot); real != absRoot {
		roots = append(roots, real)
	}
	execSet, stmtSet := map[string]map[int]bool{}, map[string]map[int]bool{}
	for _, pkg := range doc.Packages {
		for _, cls := range pkg.Classes {
			rel, ok := resolveCoberturaPath(roots, absRoot, doc.Sources, cls.Filename)
			if !ok {
				continue
			}
			if stmtSet[rel] == nil {
				stmtSet[rel], execSet[rel] = map[int]bool{}, map[int]bool{}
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
	return sortedLineMap(execSet), sortedLineMap(stmtSet), true
}

func resolveCoberturaPath(roots []string, absRoot string, sources []string, file string) (string, bool) {
	f := strings.TrimSpace(file)
	if f == "" {
		return "", false
	}
	toNative := func(s string) string { return filepath.FromSlash(strings.ReplaceAll(s, "\\", "/")) }
	fileNative := toNative(f)
	if filepath.IsAbs(fileNative) {
		return under(roots, fileNative)
	}
	hasSource := false
	for _, src := range sources {
		if s := strings.TrimSpace(src); s != "" {
			hasSource = true
			sNative := toNative(s)
			if !filepath.IsAbs(sNative) {
				sNative = filepath.Join(absRoot, sNative)
			}
			if rel, ok := under(roots, filepath.Join(sNative, fileNative)); ok {
				return rel, true
			}
		}
	}
	if hasSource {
		return "", false
	}
	return under(roots, filepath.Join(absRoot, fileNative))
}

func resolveExisting(p string) string {
	clean := filepath.Clean(p)
	for cur, tail := clean, ""; ; {
		if real, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(real, tail)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return clean
		}
		tail = filepath.Join(filepath.Base(cur), tail)
		cur = parent
	}
}

func under(roots []string, p string) (string, bool) {
	target := resolveExisting(p)
	for _, r := range roots {
		rel, err := filepath.Rel(r, target)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		sl := filepath.ToSlash(rel)
		for _, seg := range strings.Split(sl, "/") {
			if seg == ".venv" || seg == "venv" || seg == "site-packages" {
				return "", false
			}
		}
		return sl, true
	}
	return "", false
}

func sortedLineMap(in map[string]map[int]bool) map[string][]int {
	out := make(map[string][]int, len(in))
	for f, set := range in {
		if len(set) == 0 {
			continue
		}
		lines := make([]int, 0, len(set))
		for n := range set {
			lines = append(lines, n)
		}
		sort.Ints(lines)
		out[f] = lines
	}
	return out
}
