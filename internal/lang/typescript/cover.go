package typescript

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

const (
	vitestInstall = "npm install --save-dev vitest @vitest/coverage-v8"
	jestInstall   = "npm install --save-dev jest jest-junit"
)

// tsRunner 封装单个 TypeScript/JavaScript 测试运行器的覆盖率命令组装与依赖提示（ADR-051），
// 便于后续平滑接入 Bun 或 node --test 等运行器而无需改动 IF-040。
type tsRunner struct {
	name        string
	installHint string
	buildCmd    func(bin, root, pattern, covDir, junitPath string) *exec.Cmd
	pluginHint  func(output string) string
}

var (
	vitestWordRe = regexp.MustCompile(`\bvitest\b`)
	jestWordRe   = regexp.MustCompile(`\bjest\b`)
)

var tsRunners = []tsRunner{
	{
		name:        "vitest",
		installHint: vitestInstall,
		buildCmd: func(bin, root, pattern, covDir, junitPath string) *exec.Cmd {
			// Vitest CLI（cac/mri）若同时传裸 --coverage 与 --coverage.* 会抛 boolean 属性冲突，故仅传 --coverage.*。
			args := []string{
				"run", "--coverage.enabled=true",
				"--coverage.reporter=json", "--coverage.reporter=lcovonly",
				"--coverage.reportsDirectory=" + covDir,
				"--reporter=junit", "--outputFile=" + junitPath,
			}
			if pattern != "" {
				args = append(args, "-t", pattern)
			}
			cmd := exec.Command(bin, args...)
			cmd.Dir = root
			return cmd
		},
		pluginHint: func(out string) string {
			lo := strings.ToLower(out)
			if strings.Contains(lo, "@vitest/coverage") || strings.Contains(lo, "missing dependency") ||
				strings.Contains(lo, "cannot find dependency") || strings.Contains(lo, "coverage provider") {
				return vitestInstall
			}
			return ""
		},
	},
	{
		name:        "jest",
		installHint: jestInstall,
		buildCmd: func(bin, root, pattern, covDir, junitPath string) *exec.Cmd {
			args := []string{
				"--coverage", "--coverageReporters=json", "--coverageReporters=lcovonly",
				"--coverageDirectory=" + covDir,
				"--reporters=default", "--reporters=jest-junit",
			}
			if pattern != "" {
				args = append(args, "-t", pattern)
			}
			cmd := exec.Command(bin, args...)
			cmd.Dir = root
			// 显式覆盖 JEST_JUNIT_OUTPUT_FILE，防止继承宿主机/CI 环境变量击穿临时目录隔离。
			cmd.Env = append(filterEnv(os.Environ(), "JEST_JUNIT_OUTPUT_FILE", "JEST_JUNIT_OUTPUT_DIR", "JEST_JUNIT_OUTPUT_NAME", "JEST_JUNIT_UNIQUE_OUTPUT_NAME"),
				"JEST_JUNIT_OUTPUT_DIR="+filepath.Dir(junitPath),
				"JEST_JUNIT_OUTPUT_NAME="+filepath.Base(junitPath),
				"JEST_JUNIT_OUTPUT_FILE="+junitPath,
				"JEST_JUNIT_UNIQUE_OUTPUT_NAME=false",
			)
			return cmd
		},
		pluginHint: func(out string) string {
			if strings.Contains(strings.ToLower(out), "jest-junit") {
				return jestInstall
			}
			return ""
		},
	},
}

// Coverage 自动探测语言工作目录中的 Vitest（优先）或 Jest，在独立临时目录输出覆盖率与 JUnit XML
// 而不污染项目 .harness/reports/，解析 Istanbul JSON（优先）或 LCOV 行覆盖率（IF-040，AC-085-1，ADR-051）。
func (Lang) Coverage(root, pattern string) (bool, []string, map[string][]int, map[string][]int, error) {
	runner, bin, err := detectRunner(root)
	if err != nil {
		return false, nil, nil, nil, err
	}
	tmpDir, err := os.MkdirTemp("", "harness-ts-cov-*")
	if err != nil {
		return false, nil, nil, nil, fmt.Errorf("创建临时目录失败：%w", err)
	}
	defer os.RemoveAll(tmpDir)

	covDir, junitPath := filepath.Join(tmpDir, "coverage"), filepath.Join(tmpDir, "junit.xml")
	cmd := runner.buildCmd(bin, root, pattern, covDir, junitPath)
	var outBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &outBuf, &outBuf
	runErr := cmd.Run()
	output := outBuf.String()

	tests, failed, hasJUnit := tsJUnitCases(junitPath)
	executed, statements, hasCov := parseCoverageDir(root, covDir)

	// 仅在缺失必要报告时检查缺插件提示，避免业务测试日志触发误判。
	if !hasJUnit || !hasCov {
		if hint := runner.pluginHint(output); hint != "" {
			return false, nil, nil, nil, fmt.Errorf("%s 覆盖率采集缺少依赖插件；安装：%s；输出：%s", runner.name, hint, tailLines(output, 5))
		}
	}
	if runErr != nil && (!hasJUnit || !hasCov) {
		return false, nil, nil, nil, fmt.Errorf("%s 覆盖率采集失败（%v）；安装参考：%s；输出：%s", runner.name, runErr, runner.installHint, tailLines(output, 5))
	}
	if !hasJUnit {
		return false, nil, nil, nil, fmt.Errorf("%s 未生成 JUnit 测试报告；安装参考：%s；输出：%s", runner.name, runner.installHint, tailLines(output, 5))
	}
	if !hasCov {
		if len(tests) > 0 || pattern == "" {
			return false, nil, nil, nil, fmt.Errorf("%s 未生成覆盖率报告（coverage-final.json 或 lcov.info）；请确认已安装覆盖率插件：%s；输出：%s", runner.name, runner.installHint, tailLines(output, 5))
		}
		return false, []string{}, map[string][]int{}, map[string][]int{}, nil
	}
	return runErr == nil && !failed && len(tests) > 0, tests, executed, statements, nil
}

func detectRunner(root string) (tsRunner, string, error) {
	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
		Scripts         map[string]string `json:"scripts"`
	}
	if b, err := os.ReadFile(filepath.Join(root, "package.json")); err == nil {
		_ = json.Unmarshal(b, &pkg)
	}
	hasDep := func(names ...string) bool {
		for _, n := range names {
			if pkg.Dependencies[n] != "" || pkg.DevDependencies[n] != "" {
				return true
			}
		}
		return false
	}
	script := pkg.Scripts["test"]
	wantIdx := -1
	switch {
	case hasDep("vitest") || vitestWordRe.MatchString(script) || localBin(root, "vitest") != "":
		wantIdx = 0
	case hasDep("jest", "ts-jest") || jestWordRe.MatchString(script) || localBin(root, "jest") != "":
		wantIdx = 1
	default:
		return tsRunner{}, "", fmt.Errorf("未在 %s 探测到受支持的 TypeScript/JavaScript 测试运行器（Vitest 或 Jest）；安装：%s 或 %s", root, vitestInstall, jestInstall)
	}
	r := tsRunners[wantIdx]
	if bin := localBin(root, r.name); bin != "" {
		return r, bin, nil
	}
	if bin, err := exec.LookPath(r.name); err == nil {
		return r, bin, nil
	}
	return tsRunner{}, "", fmt.Errorf("未安装 %s 可执行文件，无法采集 TypeScript/JavaScript 覆盖率；安装：%s", r.name, r.installHint)
}

// localBin 在 root 及其祖先目录（兼容 monorepo hoisted node_modules）查找 node_modules/.bin/<name>。
func localBin(root, name string) string {
	cur, err := filepath.Abs(root)
	if err != nil {
		cur = root
	}
	for {
		cands := []string{filepath.Join(cur, "node_modules", ".bin", name)}
		if runtime.GOOS == "windows" {
			cands = append([]string{filepath.Join(cur, "node_modules", ".bin", name+".cmd")}, cands...)
		}
		for _, p := range cands {
			if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
				return p
			}
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return ""
		}
		cur = parent
	}
}

func filterEnv(env []string, drop ...string) []string {
	skip := map[string]bool{}
	for _, k := range drop {
		skip[k] = true
	}
	var out []string
	for _, kv := range env {
		if k, _, ok := strings.Cut(kv, "="); !ok || !skip[k] {
			out = append(out, kv)
		}
	}
	return out
}

func tsJUnitCases(file string) ([]string, bool, bool) {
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
	} else if single := (suite{}); xml.Unmarshal(b, &single) == nil {
		suites = []suite{single}
	} else {
		return nil, false, false
	}
	seen, failed := map[string]bool{}, false
	var out []string
	for _, s := range suites {
		for _, c := range s.Cases {
			if c.Skipped != nil {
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

func parseCoverageDir(root, covDir string) (map[string][]int, map[string][]int, bool) {
	roots := evalRoots(root)
	if b, err := os.ReadFile(filepath.Join(covDir, "coverage-final.json")); err == nil {
		if execMap, stmtMap, ok := parseIstanbulJSON(roots, root, b); ok {
			return execMap, stmtMap, true
		}
	}
	if b, err := os.ReadFile(filepath.Join(covDir, "lcov.info")); err == nil {
		execMap, stmtMap := parseLCOV(roots, root, b)
		return execMap, stmtMap, true
	}
	return map[string][]int{}, map[string][]int{}, false
}

func parseIstanbulJSON(roots []string, root string, data []byte) (map[string][]int, map[string][]int, bool) {
	var raw map[string]struct {
		Path         string                                        `json:"path"`
		StatementMap map[string]struct{ Start struct{ Line int } } `json:"statementMap"`
		S            map[string]int                                `json:"s"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, nil, false
	}
	execSet, stmtSet := map[string]map[int]bool{}, map[string]map[int]bool{}
	for key, entry := range raw {
		p := entry.Path
		if p == "" {
			p = key
		}
		rel, ok := relUnder(roots, root, p)
		if !ok {
			continue
		}
		for id, loc := range entry.StatementMap {
			if loc.Start.Line > 0 {
				markLine(stmtSet, rel, loc.Start.Line)
				if entry.S[id] > 0 {
					markLine(execSet, rel, loc.Start.Line)
				}
			}
		}
	}
	return sortedLineMap(execSet), sortedLineMap(stmtSet), true
}

func parseLCOV(roots []string, root string, data []byte) (map[string][]int, map[string][]int) {
	execSet, stmtSet := map[string]map[int]bool{}, map[string]map[int]bool{}
	curRel, curOK := "", false
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case strings.HasPrefix(line, "SF:"):
			curRel, curOK = relUnder(roots, root, strings.TrimSpace(strings.TrimPrefix(line, "SF:")))
		case line == "end_of_record":
			curRel, curOK = "", false
		case curOK && strings.HasPrefix(line, "DA:"):
			parts := strings.Split(strings.TrimPrefix(line, "DA:"), ",")
			if len(parts) < 2 {
				continue
			}
			ln, e1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			hits, e2 := strconv.Atoi(strings.TrimSpace(parts[1]))
			if e1 == nil && e2 == nil && ln > 0 {
				markLine(stmtSet, curRel, ln)
				if hits > 0 {
					markLine(execSet, curRel, ln)
				}
			}
		}
	}
	return sortedLineMap(execSet), sortedLineMap(stmtSet)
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

func relUnder(roots []string, root, p string) (string, bool) {
	if p = strings.TrimSpace(p); p == "" {
		return "", false
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, filepath.FromSlash(strings.ReplaceAll(p, "\\", "/")))
	}
	cands := evalRoots(p)
	for _, r := range roots {
		for _, c := range cands {
			rel, err := filepath.Rel(r, c)
			if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				continue
			}
			sl := filepath.ToSlash(rel)
			if sl == "node_modules" || strings.HasPrefix(sl, "node_modules/") || strings.Contains(sl, "/node_modules/") {
				return "", false
			}
			return sl, true
		}
	}
	return "", false
}

func markLine(m map[string]map[int]bool, file string, line int) {
	if m[file] == nil {
		m[file] = map[int]bool{}
	}
	m[file][line] = true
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

func tailLines(s string, n int) string {
	if s = strings.TrimSpace(s); s == "" {
		return ""
	}
	if lines := strings.Split(s, "\n"); len(lines) > n {
		return strings.Join(lines[len(lines)-n:], "\n")
	}
	return s
}
