package app_test

import (
	"strings"
	"testing"
)

// mutRepo 在 main 上提交 files，再切到 feature 分支；baseline 为 main。
func mutRepo(t *testing.T, cfg string, files map[string]string) string {
	t.Helper()
	files["harness.json"] = cfg
	dir := gitRepo(t, files)
	git(t, dir, "checkout", "-q", "-b", "feature")
	return dir
}

const mutGoCfg = `{"languages": ["go"], "sourcePaths": ["internal/**"], "baseline": "main",
 "tools": {"go": {"mutation": "echo mutating {files}; exit 1"}}}`

func goMutFiles() map[string]string {
	return map[string]string{
		"go.mod":               "module demo\n\ngo 1.21\n",
		"internal/a/a.go":      "package a\n\nfunc A() int { return 1 }\n",
		"internal/a/a_test.go": "package a\n",
		"internal/b/b.go":      "package b\n\nfunc B() int { return 2 }\n",
	}
}

func TestMutation_AC_023_1_N1(t *testing.T) {
	dir := mutRepo(t, mutGoCfg, goMutFiles())
	writeFile(t, dir, "internal/a/a.go", "package a\n\nfunc A() int { return 3 }\n")
	writeFile(t, dir, "internal/a/a_test.go", "package a\n\n// 改动测试文件不送入变异测试\n")
	r := runHarness(t, dir, "check", "mutation")
	out := r.Stdout + r.Stderr
	if r.Code != 0 || !strings.Contains(out, "mutation.01") || !strings.Contains(out, "mutating internal/a/a.go") {
		t.Fatalf("应只把 a.go 送入工具并以告警输出，退出码 0：%d\n%s", r.Code, out)
	}
	if strings.Contains(out, "b.go") || strings.Contains(out, "a_test.go") {
		t.Fatalf("未改动的文件与测试文件不应送入工具：\n%s", out)
	}
	if !strings.Contains(readFile(t, dir, ".harness/reports/mutation.json"), `"exit": 1`) {
		t.Fatal("报告应记录工具退出码")
	}
}

func TestMutation_AC_023_1_B1(t *testing.T) {
	dir := mutRepo(t, mutGoCfg, goMutFiles())
	r := runHarness(t, dir, "check", "mutation")
	if out := r.Stdout + r.Stderr; r.Code != 0 || !strings.Contains(out, "没有改动的源文件") || strings.Contains(out, "mutating") {
		t.Fatalf("没有改动时不运行工具并说明：%d\n%s", r.Code, out)
	}
}

func TestMutation_AC_023_2_N1(t *testing.T) {
	cfg := `{"languages": ["cpp"], "sourcePaths": ["src/**"], "baseline": "main"}`
	dir := mutRepo(t, cfg, map[string]string{"src/a.cc": "int a() { return 1; }\n"})
	writeFile(t, dir, "src/a.cc", "int a() { return 2; }\n")
	r := runHarness(t, dir, "check", "mutation")
	if out := r.Stdout + r.Stderr; r.Code != 0 || !strings.Contains(out, "cpp: 没有可用的变异测试工具") {
		t.Fatalf("C++ 应说明没有工具并跳过：%d\n%s", r.Code, out)
	}
}

func TestMutation_AC_023_2_E1(t *testing.T) {
	cfg := `{"languages": ["python"], "sourcePaths": ["src/**"], "baseline": "main"}`
	dir := mutRepo(t, cfg, map[string]string{"src/a.py": "def a():\n    return 1\n"})
	writeFile(t, dir, "src/a.py", "def a():\n    return 2\n")
	r := runWithPath(t, dir, noTools, "check", "mutation")
	if out := r.Stdout + r.Stderr; r.Code != 0 || !strings.Contains(out, "python: 未安装 mutmut") || !strings.Contains(out, "pip install mutmut") {
		t.Fatalf("未安装 mutmut 时应说明并给出安装命令：%d\n%s", r.Code, out)
	}
}
