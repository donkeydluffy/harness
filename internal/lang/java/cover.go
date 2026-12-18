package java

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

const (
	mvnHint = "安装 Maven 或在项目中添加 mvnw"
	grdHint = "安装 Gradle 或在项目中添加 gradlew"
)

// Coverage 自动探测 root 内的 Maven（pom.xml）或 Gradle（build.gradle / build.gradle.kts）构建工具，
// 清理过期报告后运行测试与 JaCoCo XML 覆盖率采集，不改动 .harness/reports/（IF-040，AC-087-2，ADR-052）。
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
	isMaven, bin, err := detectBuildTool(absRoot)
	if err != nil {
		return false, nil, nil, nil, err
	}
	walkRoot, _ := filepath.EvalSymlinks(absRoot)
	if walkRoot == "" {
		walkRoot = absRoot
	}
	// 清理遗留 JUnit XML、JaCoCo XML 与 jacoco*.exec，防止同秒内连续按接口采集复用过期产物或追加覆盖数据。
	walkProject(walkRoot, func(rel, full string) {
		if kind, _ := classifyReport(isMaven, rel); kind != "" {
			_ = os.Remove(full)
		}
	})
	tok := pattern
	if i := strings.IndexAny(pattern, "([\\^$*+?{|"); i >= 0 {
		tok = pattern[:i]
	}
	// Maven：-Dtest=*#*<tok>* 匹配方法名，-Dmaven.test.failure.ignore=true 让单测失败后仍执行 jacoco:report；
	// Gradle：--tests 必须紧跟 test 任务之后，再用 --rerun-tasks --continue 确保采集与报告执行。
	var args []string
	if isMaven {
		args = []string{"test", "jacoco:report", "-DfailIfNoTests=false", "-Dmaven.test.failure.ignore=true"}
		if tok != "" {
			args = append(args, "-Dtest=*#*"+tok+"*")
		}
	} else {
		args = []string{"test"}
		if tok != "" {
			args = append(args, "--tests", "*"+tok+"*")
		}
		args = append(args, "jacocoTestReport", "--rerun-tasks", "--continue")
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = absRoot
	var outBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &outBuf, &outBuf
	runErr := cmd.Run()
	lo, tail := strings.ToLower(outBuf.String()), tailLines(outBuf.String(), 5)
	tests, failed, anyFailed, hasJUnit, executed, statements, hasCov := collectReports(walkRoot, isMaven, re)
	name, instHint, jacoHint := "gradle", grdHint, "请在 build.gradle 或 build.gradle.kts 中启用 id 'jacoco' 并配置 jacocoTestReport { reports { xml.required = true } }"
	if isMaven {
		name, instHint, jacoHint = "maven", mvnHint, "请在 pom.xml 中配置 org.jacoco:jacoco-maven-plugin（包含 prepare-agent 与 report 目标以生成 XML 报告）"
	}
	if runErr != nil && (!hasJUnit || !hasCov) {
		noJaCoCo := containsAny(lo,
			"no plugin found for prefix 'jacoco'",
			"could not find goal",
			"unknown lifecycle phase \"jacoco:report\"",
			"task 'jacocotestreport' not found",
			"task jacocotestreport not found",
			"cannot locate tasks that match 'jacocotestreport'",
		)
		if !isMaven && pattern != "" && !failed && strings.Contains(lo, "no tests found for given includes") && !noJaCoCo {
			return false, []string{}, map[string][]int{}, map[string][]int{}, nil
		}
		if noJaCoCo {
			return false, nil, nil, nil, fmt.Errorf("%s 覆盖率采集未配置 JaCoCo 插件或 XML 报告；%s；输出：%s", name, jacoHint, tail)
		}
		return false, nil, nil, nil, fmt.Errorf("%s 覆盖率采集失败（%v）；%s；%s；输出：%s", name, runErr, instHint, jacoHint, tail)
	}
	if pattern != "" && runErr == nil && !failed && len(tests) == 0 &&
		((hasJUnit && !hasCov) || (!hasJUnit && (hasCov || containsAny(lo, "no tests to run", "skipping jacoco execution due to missing execution data", "no-source", "skipping task ':jacocotestreport'", "no tests found for given includes")))) {
		return false, []string{}, map[string][]int{}, map[string][]int{}, nil
	}
	if !hasJUnit {
		return false, nil, nil, nil, fmt.Errorf("%s 未生成 JUnit 测试报告；%s；输出：%s", name, instHint, tail)
	}
	if !hasCov {
		return false, nil, nil, nil, fmt.Errorf("%s 未生成 JaCoCo XML 覆盖率报告；%s；输出：%s", name, jacoHint, tail)
	}
	// 允许单测失败（含粗过滤命中的其他失败用例）或多模块 Gradle 未匹配子模块触发 no tests found 退出，其余非 0 视为异常失败。
	if runErr != nil && !failed && !anyFailed && !(!isMaven && pattern != "" && strings.Contains(lo, "no tests found for given includes")) {
		return false, nil, nil, nil, fmt.Errorf("%s 覆盖率采集异常退出（%v）；输出：%s", name, runErr, tail)
	}
	return !failed && len(tests) > 0, tests, executed, statements, nil
}

func detectBuildTool(absRoot string) (bool, string, error) {
	isMaven, wrap, win, fb, hint := false, "gradlew", "gradlew.bat", "gradle", grdHint
	if hasFile(filepath.Join(absRoot, "pom.xml"), false) {
		isMaven, wrap, win, fb, hint = true, "mvnw", "mvnw.cmd", "mvn", mvnHint
	} else if !hasFile(filepath.Join(absRoot, "build.gradle"), false) && !hasFile(filepath.Join(absRoot, "build.gradle.kts"), false) {
		return false, "", fmt.Errorf("未在 %s 中探测到 pom.xml、build.gradle 或 build.gradle.kts，无法采集 Java/Kotlin 覆盖率", absRoot)
	}
	if runtime.GOOS == "windows" {
		wrap = win
	}
	if p := filepath.Join(absRoot, wrap); hasFile(p, true) {
		return isMaven, p, nil
	}
	if bin, err := exec.LookPath(fb); err == nil {
		return isMaven, bin, nil
	}
	return false, "", fmt.Errorf("未探测到 %s 或 %s，无法采集 Java/Kotlin 覆盖率；%s", wrap, fb, hint)
}

func classifyReport(isMaven bool, rel string) (kind, modDir string) {
	dir, base := "/"+path.Dir(rel), path.Base(rel)
	jDir, modCut, exDir, exPre, j1, j2 := "/build/test-results/test", "/build/reports/jacoco", "/build/jacoco", "", "/build/reports/jacoco/test/jacocoTestReport.xml", "/build/reports/jacoco/jacocoTestReport/jacocoTestReport.xml"
	if isMaven {
		jDir, modCut, exDir, exPre, j1, j2 = "/target/surefire-reports", "/target/site/jacoco", "/target", "jacoco.exec", "/target/site/jacoco/jacoco.xml", "/target/site/jacoco-aggregate/jacoco.xml"
	}
	if strings.HasSuffix(dir, jDir) && strings.HasPrefix(base, "TEST-") && strings.HasSuffix(base, ".xml") {
		return "junit", ""
	}
	if strings.HasSuffix("/"+rel, j1) || strings.HasSuffix("/"+rel, j2) {
		mod := ""
		if i := strings.LastIndex(rel, modCut); i >= 0 {
			mod = rel[:i]
		}
		return "jacoco", mod
	}
	if strings.HasSuffix(dir, exDir) && strings.HasPrefix(base, exPre) && strings.HasSuffix(base, ".exec") {
		return "exec", ""
	}
	return "", ""
}

func collectReports(walkRoot string, isMaven bool, filter *regexp.Regexp) ([]string, bool, bool, bool, map[string][]int, map[string][]int, bool) {
	seenTests, tests, failed, anyFailed, hasJUnit := map[string]bool{}, []string{}, false, false, false
	execSet, stmtSet, hasCov := map[string]map[int]bool{}, map[string]map[int]bool{}, false
	exists, files := map[string]bool{}, []string{}
	var jacocos [][2]string
	walkProject(walkRoot, func(rel, full string) {
		switch kind, modDir := classifyReport(isMaven, rel); kind {
		case "junit":
			hasJUnit = parseJUnitFile(full, filter, seenTests, &tests, &failed, &anyFailed) || hasJUnit
		case "jacoco":
			jacocos = append(jacocos, [2]string{full, modDir})
		default:
			if (strings.HasSuffix(rel, ".java") || strings.HasSuffix(rel, ".kt")) && !isBuildArtifact(rel) && !exists[rel] {
				exists[rel], files = true, append(files, rel)
			}
		}
	})
	for _, j := range jacocos {
		hasCov = parseJaCoCoFile(j[0], j[1], exists, files, execSet, stmtSet) || hasCov
	}
	sort.Strings(tests)
	return tests, failed, anyFailed, hasJUnit, sortedLineMap(execSet), sortedLineMap(stmtSet), hasCov
}

// isBuildArtifact 判断路径是否位于 Maven target/ 或 Gradle build/ 构建目录下（不误伤包名含 build/target 的 src/** 源码）。
func isBuildArtifact(rel string) bool {
	for _, seg := range strings.Split(rel, "/") {
		if seg == "src" {
			return false
		}
		if seg == "target" || seg == "build" {
			return true
		}
	}
	return false
}

func parseJUnitFile(file string, filter *regexp.Regexp, seen map[string]bool, out *[]string, failed, anyFailed *bool) bool {
	b, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	type jSuite struct {
		Cases []struct {
			Name    string    `xml:"name,attr"`
			Failure *struct{} `xml:"failure"`
			Error   *struct{} `xml:"error"`
			Skipped *struct{} `xml:"skipped"`
		} `xml:"testcase"`
		Suites []jSuite `xml:"testsuite"`
	}
	var doc struct {
		XMLName xml.Name
		jSuite
	}
	if xml.Unmarshal(b, &doc) != nil || (doc.XMLName.Local != "testsuites" && doc.XMLName.Local != "testsuite") {
		return false
	}
	for stack := []jSuite{doc.jSuite}; len(stack) > 0; {
		s := stack[len(stack)-1]
		stack = append(stack[:len(stack)-1], s.Suites...)
		for _, c := range s.Cases {
			if c.Skipped != nil {
				continue
			}
			isFail := c.Failure != nil || c.Error != nil
			*anyFailed = *anyFailed || isFail
			if filter == nil || filter.MatchString(c.Name) {
				*failed = *failed || isFail
				if c.Name != "" && !seen[c.Name] {
					seen[c.Name], *out = true, append(*out, c.Name)
				}
			}
		}
	}
	return true
}

func parseJaCoCoFile(file, modDir string, exists map[string]bool, files []string, execSet, stmtSet map[string]map[int]bool) bool {
	b, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	type jPkg struct {
		Name        string `xml:"name,attr"`
		Sourcefiles []struct {
			Name  string `xml:"name,attr"`
			Lines []struct {
				Nr int `xml:"nr,attr"`
				MI int `xml:"mi,attr"`
				CI int `xml:"ci,attr"`
			} `xml:"line"`
		} `xml:"sourcefile"`
	}
	type jGroup struct {
		Name     string `xml:"name,attr"`
		Packages []jPkg `xml:"package"`
	}
	var doc struct {
		XMLName  xml.Name `xml:"report"`
		Packages []jPkg   `xml:"package"`
		Groups   []jGroup `xml:"group"`
	}
	if xml.Unmarshal(b, &doc) != nil {
		return false
	}
	for _, g := range append(doc.Groups, jGroup{"", doc.Packages}) {
		var mods []string
		if g.Name != "" && !strings.Contains(g.Name, "..") {
			mods = append(mods, g.Name)
			if modDir != "" {
				mods = append(mods, path.Join(modDir, g.Name))
			}
		}
		if modDir != "" {
			mods = append(mods, modDir)
		}
		mods = append(mods, "")
		for _, pkg := range g.Packages {
			for _, sf := range pkg.Sourcefiles {
				if rel, ok := resolveSource(exists, files, mods, pkg.Name, sf.Name); ok {
					for _, ln := range sf.Lines {
						if ln.Nr > 0 && ln.MI+ln.CI > 0 {
							if stmtSet[rel] == nil {
								stmtSet[rel], execSet[rel] = map[int]bool{}, map[int]bool{}
							}
							stmtSet[rel][ln.Nr] = true
							if ln.CI > 0 {
								execSet[rel][ln.Nr] = true
							}
						}
					}
				}
			}
		}
	}
	return true
}

func resolveSource(exists map[string]bool, files []string, modDirs []string, pkgName, sfName string) (string, bool) {
	pkg, sf := strings.ReplaceAll(strings.TrimSpace(pkgName), "\\", "/"), strings.ReplaceAll(strings.TrimSpace(sfName), "\\", "/")
	if sf == "" || sf == "." || strings.HasPrefix(pkg, "/") || strings.HasPrefix(sf, "/") || strings.Contains(sf, ":") || strings.Contains("/"+pkg+"/"+sf+"/", "/../") {
		return "", false
	}
	pkgFile := path.Clean(path.Join(strings.Trim(pkg, "/"), sf))
	for _, d := range modDirs {
		for _, pre := range []string{"src/main/java", "src/main/kotlin", "src", ""} {
			if cand := path.Join(d, pre, pkgFile); exists[cand] {
				return cand, true
			}
		}
	}
	var fb string
	for _, rel := range files {
		if rel == pkgFile || strings.HasSuffix(rel, "/"+pkgFile) {
			if containsAny(rel, "/src/main/java/", "/src/main/kotlin/") {
				return rel, true
			}
			if fb == "" || (strings.Contains(rel, "/src/") && !strings.Contains(fb, "/src/")) {
				fb = rel
			}
		}
	}
	return fb, fb != ""
}

func walkProject(walkRoot string, fn func(rel, full string)) {
	_ = filepath.WalkDir(walkRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p != walkRoot && containsAny("/"+d.Name()+"/", "/.git/", "/.harness/", "/node_modules/", "/.gradle/") {
				return filepath.SkipDir
			}
			return nil
		}
		target := p
		if d.Type()&fs.ModeSymlink != 0 {
			if real, err := filepath.EvalSymlinks(p); err == nil {
				target = real
			}
		}
		if rel, err := filepath.Rel(walkRoot, target); err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			if sl := filepath.ToSlash(rel); !containsAny("/"+sl+"/", "/.git/", "/.harness/", "/node_modules/", "/.gradle/") {
				fn(sl, p)
			}
		}
		return nil
	})
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func hasFile(p string, execOnly bool) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir() && (!execOnly || runtime.GOOS == "windows" || fi.Mode()&0o111 != 0)
}

func tailLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func sortedLineMap(in map[string]map[int]bool) map[string][]int {
	out := make(map[string][]int, len(in))
	for f, set := range in {
		if len(set) > 0 {
			lines := make([]int, 0, len(set))
			for n := range set {
				lines = append(lines, n)
			}
			sort.Ints(lines)
			out[f] = lines
		}
	}
	return out
}
