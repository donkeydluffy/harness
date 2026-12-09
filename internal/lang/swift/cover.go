package swift

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// SwiftInstall 是 Swift 工具链的安装提示。
const SwiftInstall = "安装 Xcode 或 Swift 工具链（https://www.swift.org/install/）"

// Coverage 用 swift test --enable-code-coverage 运行测试并采集行覆盖率（IF-040，AC-062-7，ADR-034）：
// pattern 非空时加 --filter <pattern>；测试名与是否通过取同一次运行的 --xunit-output JUnit 报告，
// 行覆盖率读取 swift test --show-codecov-path 指向的 llvm-cov JSON 导出。
func (Lang) Coverage(root, pattern string) (bool, []string, map[string][]int, map[string][]int, error) {
	if _, err := exec.LookPath("swift"); err != nil {
		return false, nil, nil, nil, fmt.Errorf("未安装 swift，无法采集 Swift 覆盖率；安装：%s", SwiftInstall)
	}
	tmp, err := os.MkdirTemp("", "harness-swift-*")
	if err != nil {
		return false, nil, nil, nil, err
	}
	defer os.RemoveAll(tmp)
	junit := filepath.Join(tmp, "junit.xml")

	args := []string{"test", "--enable-code-coverage", "--xunit-output", junit}
	if pattern != "" {
		args = append(args, "--filter", pattern)
	}
	cmd := exec.Command("swift", args...)
	cmd.Dir = root
	var outBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &outBuf, &outBuf
	testErr := cmd.Run()

	tests, failed, hasJUnit := junitCases(junit)
	if testErr != nil && !hasJUnit {
		return false, nil, nil, nil, fmt.Errorf("swift %s 失败（%v）：%s", strings.Join(args, " "), testErr, tail(outBuf.String(), 5))
	}

	pathCmd := exec.Command("swift", "test", "--show-codecov-path")
	pathCmd.Dir = root
	pathOut, err := pathCmd.Output()
	if err != nil {
		msg := ""
		if ee, ok := err.(*exec.ExitError); ok {
			msg = "：" + tail(string(ee.Stderr), 5)
		}
		return false, nil, nil, nil, fmt.Errorf("swift test --show-codecov-path 失败（%v）%s", err, msg)
	}
	covPath := strings.TrimSpace(string(pathOut))
	if !filepath.IsAbs(covPath) {
		covPath = filepath.Join(root, covPath)
	}
	covBytes, err := os.ReadFile(covPath)
	if err != nil {
		return false, nil, nil, nil, fmt.Errorf("读取 Swift 覆盖率文件 %s 失败：%w", covPath, err)
	}
	executed, statements := llvmLines(root, covBytes)
	return testErr == nil && !failed && len(tests) > 0, tests, executed, statements, nil
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// junitCases 解析 JUnit XML（兼容 <testsuites> 与顶层 <testsuite>），返回去重排序后的测试名、是否有失败、是否读到报告。
func junitCases(file string) ([]string, bool, bool) {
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

// llvmLines 解析 llvm-cov 导出的 JSON，按 LLVM 行覆盖率规则返回已执行行与含语句行（相对 root 的路径 -> 升序行号）。
func llvmLines(root string, out []byte) (map[string][]int, map[string][]int) {
	executed, statements := map[string][]int{}, map[string][]int{}
	var doc struct {
		Data []struct {
			Files []struct {
				Filename string  `json:"filename"`
				Segments [][]any `json:"segments"`
			} `json:"files"`
		} `json:"data"`
	}
	if json.Unmarshal(out, &doc) != nil {
		return executed, statements
	}
	roots := []string{root}
	if real, err := filepath.EvalSymlinks(root); err == nil && real != root {
		roots = append(roots, real)
	}
	for _, d := range doc.Data {
		for _, f := range d.Files {
			rel, ok := under(roots, f.Filename)
			if !ok || len(f.Segments) == 0 {
				continue
			}
			type seg struct {
				line            int
				count           float64
				has, entry, gap bool
			}
			segs := make([]seg, 0, len(f.Segments))
			for _, s := range f.Segments {
				if len(s) >= 6 {
					line, _ := s[0].(float64)
					count, _ := s[2].(float64)
					has, _ := s[3].(bool)
					entry, _ := s[4].(bool)
					gap, _ := s[5].(bool)
					segs = append(segs, seg{int(line), count, has, entry, gap})
				}
			}
			var wrapped *seg
			i := 0
			for line := segs[0].line; line <= segs[len(segs)-1].line; line++ {
				var count float64
				mapped := wrapped != nil && wrapped.has
				if mapped {
					count = wrapped.count
				}
				skipped := i < len(segs) && segs[i].line == line && !segs[i].has && segs[i].entry
				for ; i < len(segs) && segs[i].line == line; i++ {
					if s := segs[i]; s.has && s.entry && !s.gap {
						mapped, count = true, max(count, s.count)
					}
					wrapped = &segs[i]
				}
				if mapped && !skipped {
					statements[rel] = append(statements[rel], line)
					if count > 0 {
						executed[rel] = append(executed[rel], line)
					}
				}
			}
		}
	}
	return executed, statements
}

func under(roots []string, p string) (string, bool) {
	for _, r := range roots {
		if rel, err := filepath.Rel(r, p); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return filepath.ToSlash(rel), true
		}
	}
	return "", false
}
