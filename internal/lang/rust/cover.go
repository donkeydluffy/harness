package rust

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// LLVMCovInstall 是 cargo-llvm-cov 的安装命令（AC-059-7/E2）。
const LLVMCovInstall = "cargo install --locked cargo-llvm-cov（另需 rustup component add llvm-tools-preview）"

// Coverage 用 cargo-llvm-cov 配合 nextest 运行测试并采集行覆盖率（IF-040，ADR-031）：pattern 非空时加 nextest
// 过滤表达式 test(/pattern/)；--ignore-run-fail 让测试失败时也生成覆盖率报告并以 0 退出，是否通过与测试名取同一次
// 运行的 JUnit 报告；退出码非 0 表示 cargo-llvm-cov 本身失败（如缺少 llvm-tools），返回错误。
// cargo-llvm-cov 自动收集测试启动的同一工作区二进制的覆盖率，不需要 HARNESS_COVERDIR。
func (Lang) Coverage(root, pattern string) (bool, []string, map[string][]int, map[string][]int, error) {
	if _, err := exec.LookPath("cargo-llvm-cov"); err != nil {
		return false, nil, nil, nil, fmt.Errorf("未安装 cargo-llvm-cov，无法采集 Rust 覆盖率；安装：%s", LLVMCovInstall)
	}
	junit := junitPath(root)
	os.Remove(junit) // 避免读到上一次运行的报告
	args := []string{"llvm-cov", "nextest", "--profile", "ci", "--json", "--ignore-run-fail"}
	if pattern != "" {
		args = append(args, "-E", "test(/"+pattern+"/)")
	}
	cmd := exec.Command("cargo", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		msg := ""
		if ee, ok := err.(*exec.ExitError); ok {
			msg = "：" + tail(string(ee.Stderr), 5)
		}
		return false, nil, nil, nil, fmt.Errorf("cargo %s 失败（%v）%s", strings.Join(args, " "), err, msg)
	}
	tests, failed := junitCases(junit)
	executed, statements := llvmLines(root, out)
	return !failed && len(tests) > 0, tests, executed, statements, nil
}

// tail 返回 s 去掉首尾空白后的最后 n 行。
func tail(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// junitPath 返回 cargo llvm-cov nextest 写出的 JUnit 报告：nextest 配置中 [profile.ci.junit] 的 path 相对于
// store 目录下的 ci 目录。store 目录默认为工作区根下的 target/nextest，可由 [store] 的 dir 改写（相对于工作区根），
// 与 CARGO_TARGET_DIR 及 cargo-llvm-cov 的 llvm-cov-target 无关。
func junitPath(root string) string {
	store, rel := filepath.Join("target", "nextest"), "junit.xml"
	b, _ := os.ReadFile(filepath.Join(root, ".config", "nextest.toml"))
	section := ""
	for _, l := range strings.Split(string(b), "\n") {
		if m := sectionRe.FindStringSubmatch(l); m != nil {
			section = strings.TrimSpace(m[1])
			continue
		}
		m := keyRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		v := strValRe.FindStringSubmatch(m[2])
		switch {
		case v == nil:
		case section == "profile.ci.junit" && m[1] == "path":
			rel = filepath.FromSlash(v[1])
		case section == "store" && m[1] == "dir":
			store = filepath.FromSlash(v[1])
		}
	}
	if filepath.IsAbs(rel) {
		return rel
	}
	if !filepath.IsAbs(store) {
		store = filepath.Join(root, store)
	}
	return filepath.Join(store, "ci", rel)
}

// junitCases 返回 JUnit 报告中的测试名（排序、去重）与是否有失败；报告不存在时为空。
func junitCases(file string) ([]string, bool) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, false
	}
	var doc struct {
		Suites []struct {
			Cases []struct {
				Name    string    `xml:"name,attr"`
				Failure *struct{} `xml:"failure"`
				Error   *struct{} `xml:"error"`
				Skipped *struct{} `xml:"skipped"`
			} `xml:"testcase"`
		} `xml:"testsuite"`
	}
	if xml.Unmarshal(b, &doc) != nil {
		return nil, false
	}
	seen, failed := map[string]bool{}, false
	var out []string
	for _, s := range doc.Suites {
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
	return out, failed
}

// llvmLines 解析 llvm-cov 导出的 JSON，按 LLVM 的行覆盖率规则返回已执行的行与含计数的行（仓库相对路径 -> 升序行号）：
// 一行的计数取该行之前延续下来的区段与本行开始的区域入口区段（非 gap）中的最大值；项目根外的文件忽略。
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

// under 把项目根（含经符号链接解析后的形式）下的绝对路径转为仓库相对路径。
func under(roots []string, p string) (string, bool) {
	for _, r := range roots {
		if rel, err := filepath.Rel(r, p); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return filepath.ToSlash(rel), true
		}
	}
	return "", false
}
