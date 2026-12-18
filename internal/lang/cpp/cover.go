package cpp

import (
	"bufio"
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	cmakeInstall = "brew install cmake 或 apt install cmake"
	gcovrInstall = "pip install gcovr"
	lcovInstall  = "brew install lcov 或 apt install lcov"
)

// Coverage 校验 root 内的 CMakeLists.txt 与工具链，在独立临时构建目录注入 --coverage 配置编译并运行 CTest，
// 优先使用 gcovr（Cobertura XML）或回退 lcov（LCOV）采集行覆盖率，不改动项目 build/ 与 .harness/reports/（IF-040，AC-087-3，ADR-052）。
func (Lang) Coverage(root, pattern string) (bool, []string, map[string][]int, map[string][]int, error) {
	var re *regexp.Regexp
	if pattern != "" {
		var err error
		if re, err = regexp.Compile(pattern); err != nil {
			return false, nil, nil, nil, fmt.Errorf("无效测试匹配模式 %q：%w", pattern, err)
		}
	}
	roots := evalRoots(root)
	absRoot := roots[0]
	cmakeBin, ctestBin, colName, colBin, colHint, err := detectTools(absRoot)
	if err != nil {
		return false, nil, nil, nil, err
	}
	tmpDir, err := os.MkdirTemp("", "harness-cpp-cov-*")
	if err != nil {
		return false, nil, nil, nil, fmt.Errorf("创建临时目录失败：%w", err)
	}
	defer os.RemoveAll(tmpDir)
	buildDir, junitXML := filepath.Join(tmpDir, "build"), filepath.Join(tmpDir, "junit.xml")
	if out, err := runCmd(absRoot, cmakeBin, "-S", absRoot, "-B", buildDir, "-DCMAKE_C_FLAGS=--coverage",
		"-DCMAKE_CXX_FLAGS=--coverage", "-DCMAKE_EXE_LINKER_FLAGS=--coverage", "-DCMAKE_SHARED_LINKER_FLAGS=--coverage"); err != nil {
		return false, nil, nil, nil, fmt.Errorf("cmake 配置失败（%v）；安装参考：%s；输出：%s", err, cmakeInstall, tailLines(out, 5))
	}
	if out, err := runCmd(absRoot, cmakeBin, "--build", buildDir); err != nil {
		return false, nil, nil, nil, fmt.Errorf("cmake 构建失败（%v）；输出：%s", err, tailLines(out, 5))
	}
	ctestArgs := []string{"--test-dir", buildDir, "--output-on-failure", "--output-junit", junitXML}
	if pattern != "" {
		ctestArgs = append(ctestArgs, "-R", pattern)
	}
	ctestOut, ctestErr := runCmd(absRoot, ctestBin, ctestArgs...)
	tests, failed, hasJUnit := cppJUnitCases(junitXML, re)
	if pattern != "" && ctestErr == nil && len(tests) == 0 && !failed &&
		(hasJUnit || strings.Contains(strings.ToLower(ctestOut), "no tests were found")) {
		return false, []string{}, map[string][]int{}, map[string][]int{}, nil
	}
	if !hasJUnit {
		return false, nil, nil, nil, fmt.Errorf("ctest 未生成 JUnit 测试报告（需 CMake/CTest >= 3.21 支持 --output-junit，%v）；安装：%s；输出：%s", ctestErr, cmakeInstall, tailLines(ctestOut, 5))
	}
	if ctestErr != nil && !failed {
		return false, nil, nil, nil, fmt.Errorf("ctest 异常退出（%v）；输出：%s", ctestErr, tailLines(ctestOut, 5))
	}
	scope := pathScope{roots: roots, tmpRoots: evalRoots(tmpDir), absRoot: absRoot}
	outFile := filepath.Join(tmpDir, "lcov.info")
	colArgs, parseFn := []string{"--capture", "--directory", buildDir, "--output-file", outFile}, scope.parseLCOV
	if colName == "gcovr" {
		outFile = filepath.Join(tmpDir, "coverage.xml")
		colArgs, parseFn = []string{"--root", absRoot, "--xml", outFile, buildDir}, scope.parseCobertura
	}
	covOut, covErr := runCmd(absRoot, colBin, colArgs...)
	if covErr != nil {
		return false, nil, nil, nil, fmt.Errorf("%s 覆盖率采集失败（%v）；安装：%s；输出：%s", colName, covErr, colHint, tailLines(covOut, 5))
	}
	executed, statements, hasCov := parseFn(outFile)
	if !hasCov {
		return false, nil, nil, nil, fmt.Errorf("%s 未生成有效覆盖率报告；安装：%s；输出：%s", colName, colHint, tailLines(covOut, 5))
	}
	return ctestErr == nil && !failed && len(tests) > 0, tests, executed, statements, nil
}

func detectTools(absRoot string) (cmakeBin, ctestBin, colName, colBin, colHint string, err error) {
	if fi, stErr := os.Stat(filepath.Join(absRoot, "CMakeLists.txt")); stErr != nil || fi.IsDir() {
		return "", "", "", "", "", fmt.Errorf("未在 %s 中探测到 CMakeLists.txt，C/C++ 覆盖率采集需要 CMakeLists.txt 工程配置", absRoot)
	}
	if cmakeBin, err = exec.LookPath("cmake"); err != nil {
		return "", "", "", "", "", fmt.Errorf("未安装 cmake，无法采集 C/C++ 覆盖率；安装：%s", cmakeInstall)
	}
	if ctestBin, err = exec.LookPath("ctest"); err != nil {
		return "", "", "", "", "", fmt.Errorf("未安装 ctest，无法采集 C/C++ 覆盖率；安装：%s", cmakeInstall)
	}
	for _, c := range []struct{ name, hint string }{{"gcovr", gcovrInstall}, {"lcov", lcovInstall}} {
		if bin, e := exec.LookPath(c.name); e == nil {
			return cmakeBin, ctestBin, c.name, bin, c.hint, nil
		}
	}
	return "", "", "", "", "", fmt.Errorf("未安装 gcovr 或 lcov，无法采集 C/C++ 覆盖率；安装：%s 或 %s", gcovrInstall, lcovInstall)
}

func runCmd(dir, bin string, args ...string) (string, error) {
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func tailLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func cppJUnitCases(file string, filter *regexp.Regexp) ([]string, bool, bool) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, false, false
	}
	type suite struct {
		Cases []struct {
			Name    string    `xml:"name,attr"`
			Status  string    `xml:"status,attr"`
			Failure *struct{} `xml:"failure"`
			Error   *struct{} `xml:"error"`
			Skipped *struct{} `xml:"skipped"`
		} `xml:"testcase"`
		Suites []suite `xml:"testsuite"`
	}
	var doc struct {
		XMLName xml.Name
		suite
	}
	if xml.Unmarshal(b, &doc) != nil || (doc.XMLName.Local != "testsuites" && doc.XMLName.Local != "testsuite") {
		return nil, false, false
	}
	seen, failed, out := map[string]bool{}, false, []string{}
	for stack := []suite{doc.suite}; len(stack) > 0; {
		s := stack[len(stack)-1]
		stack = append(stack[:len(stack)-1], s.Suites...)
		for _, c := range s.Cases {
			st := strings.ToLower(c.Status)
			if c.Skipped != nil || st == "disabled" || st == "notrun" || st == "skipped" || (filter != nil && !filter.MatchString(c.Name)) {
				continue
			}
			failed = failed || c.Failure != nil || c.Error != nil || st == "fail"
			if c.Name != "" && !seen[c.Name] {
				seen[c.Name], out = true, append(out, c.Name)
			}
		}
	}
	sort.Strings(out)
	return out, failed, true
}

type pathScope struct {
	roots, tmpRoots []string
	absRoot         string
}

func (s pathScope) parseCobertura(file string) (map[string][]int, map[string][]int, bool) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, false
	}
	var doc struct {
		XMLName xml.Name `xml:"coverage"`
		Sources []string `xml:"sources>source"`
		Classes []struct {
			Filename string `xml:"filename,attr"`
			Lines    []struct {
				Number int `xml:"number,attr"`
				Hits   int `xml:"hits,attr"`
			} `xml:"lines>line"`
		} `xml:"packages>package>classes>class"`
	}
	if xml.Unmarshal(b, &doc) != nil || doc.XMLName.Local != "coverage" {
		return nil, nil, false
	}
	execSet, stmtSet := map[string]map[int]bool{}, map[string]map[int]bool{}
	for _, cls := range doc.Classes {
		if rel, ok := s.resolve(doc.Sources, cls.Filename); ok {
			for _, ln := range cls.Lines {
				addCovLine(stmtSet, execSet, rel, ln.Number, ln.Hits)
			}
		}
	}
	return sortedLineMap(execSet), sortedLineMap(stmtSet), true
}

func (s pathScope) parseLCOV(file string) (map[string][]int, map[string][]int, bool) {
	b, err := os.ReadFile(file)
	if err != nil || len(bytes.TrimSpace(b)) == 0 {
		return nil, nil, false
	}
	execSet, stmtSet := map[string]map[int]bool{}, map[string]map[int]bool{}
	curRel, curOK, hasRecord := "", false, false
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "end_of_record" || strings.HasPrefix(line, "TN:"):
			hasRecord = true
			if line == "end_of_record" {
				curRel, curOK = "", false
			}
		case strings.HasPrefix(line, "SF:"):
			hasRecord = true
			curRel, curOK = s.resolve(nil, line[3:])
		case curOK && strings.HasPrefix(line, "DA:"):
			hasRecord = true
			if a, b, ok := strings.Cut(line[3:], ","); ok {
				b, _, _ = strings.Cut(b, ",")
				ln, e1 := strconv.Atoi(strings.TrimSpace(a))
				hits, e2 := strconv.Atoi(strings.TrimSpace(b))
				if e1 == nil && e2 == nil {
					addCovLine(stmtSet, execSet, curRel, ln, hits)
				}
			}
		}
	}
	if sc.Err() != nil || !hasRecord {
		return nil, nil, false
	}
	return sortedLineMap(execSet), sortedLineMap(stmtSet), true
}

func (s pathScope) resolve(sources []string, file string) (string, bool) {
	fNative, ok := normalizePath(file)
	if !ok {
		return "", false
	}
	if filepath.IsAbs(fNative) {
		return s.under(fNative)
	}
	hasSource := false
	for _, src := range sources {
		if strings.TrimSpace(src) == "" {
			continue
		}
		hasSource = true
		if sNative, ok := normalizePath(src); ok {
			if !filepath.IsAbs(sNative) {
				sNative = filepath.Join(s.absRoot, sNative)
			}
			if rel, ok := s.under(filepath.Join(sNative, fNative)); ok {
				return rel, true
			}
		}
	}
	if hasSource {
		return "", false
	}
	return s.under(filepath.Join(s.absRoot, fNative))
}

func normalizePath(file string) (string, bool) {
	f := strings.TrimSpace(file)
	if f == "" {
		return "", false
	}
	native := filepath.FromSlash(strings.ReplaceAll(f, "\\", "/"))
	isWin := len(f) >= 2 && f[1] == ':' && (f[0]|0x20 >= 'a' && f[0]|0x20 <= 'z') || strings.HasPrefix(f, `\\`)
	return native, !isWin || filepath.IsAbs(native)
}

func evalRoots(root string) []string {
	abs, err := filepath.Abs(root)
	if err != nil {
		abs = root
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil && real != abs {
		return []string{abs, real}
	}
	return []string{abs}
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
		tail, cur = filepath.Join(filepath.Base(cur), tail), parent
	}
}

func relUnder(base, target string) (string, bool) {
	rel, err := filepath.Rel(base, target)
	return rel, err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (s pathScope) under(p string) (string, bool) {
	target := resolveExisting(p)
	for _, tr := range s.tmpRoots {
		if _, ok := relUnder(tr, target); ok {
			return "", false
		}
	}
	for _, r := range s.roots {
		if rel, ok := relUnder(r, target); ok && rel != "." {
			sl := filepath.ToSlash(rel)
			return sl, !strings.Contains("/"+sl+"/", "/CMakeFiles/")
		}
	}
	return "", false
}

func addCovLine(stmt, exec map[string]map[int]bool, rel string, ln, hits int) {
	if ln <= 0 {
		return
	}
	for _, m := range []map[string]map[int]bool{stmt, exec} {
		if m[rel] == nil {
			m[rel] = map[int]bool{}
		}
		m[rel][ln] = true
		if hits <= 0 {
			break
		}
	}
}

func sortedLineMap(in map[string]map[int]bool) map[string][]int {
	out := make(map[string][]int, len(in))
	for f, set := range in {
		lines := make([]int, 0, len(set))
		for n := range set {
			lines = append(lines, n)
		}
		sort.Ints(lines)
		out[f] = lines
	}
	return out
}
