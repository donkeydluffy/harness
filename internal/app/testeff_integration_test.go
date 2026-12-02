package app_test

import (
	"fmt"
	"testing"
)

// ---- AC-022-1、AC-022-2 测试有效性（T-097：Go）----

// effRepo 返回示例项目，并写入 internal/api 下的测试文件 api_test.go。
func effRepo(t *testing.T, test string) string {
	t.Helper()
	return anchorRepo(t, map[string]string{
		"internal/api/api_test.go":    "package api\n\nimport (\n\t\"testing\"\n\n\t\"github.com/stretchr/testify/assert\"\n\t\"demo/internal/api/mock\"\n\tstoremock \"demo/internal/store/mock\"\n)\n\n" + test,
		"internal/api/mock/mock.go":   "package mock\n\nvar X int\n",
		"internal/store/mock/mock.go": "package mock\n\nvar X int\n",
	})
}

func TestTestEff_AC_022_1_E1(t *testing.T) {
	dir := effRepo(t, "func TestInit_AC_001_1_N1(t *testing.T) {\n\t_ = Serve()\n}\n")
	v := wantViolation(t, checkJSON(t, dir, "test.04"), "test.04", "TestInit_AC_001_1_N1", "没有断言")
	if v.File != "internal/api/api_test.go" || v.Line != 11 {
		t.Fatalf("位置：%+v", v)
	}
}

// 断言写在同目录另一个文件的辅助函数中，沿调用计入（ADR-020）。
func TestTestEff_AC_022_1_E1_Helper(t *testing.T) {
	dir := effRepo(t, "func TestInit_AC_001_1_N1(t *testing.T) {\n\tok(t, Serve())\n}\n")
	writeFile(t, dir, "internal/api/helper_test.go", "package api\n\nimport \"testing\"\n\nfunc ok(t *testing.T, err error) { must(t, err) }\n\nfunc must(tb testing.TB, err error) {\n\tif err != nil {\n\t\ttb.Fatal(err)\n\t}\n}\n")
	wantPass(t, checkJSON(t, dir, "test.04"))
}

func TestTestEff_AC_022_1_B1(t *testing.T) {
	wantPass(t, checkJSON(t, effRepo(t, "func TestServeSmoke(t *testing.T) {\n\t_ = Serve()\n}\n"), "test.04"))
}

func TestTestEff_AC_022_1_B2(t *testing.T) {
	dir := effRepo(t, "func TestServe_IF_001(t *testing.T) {\n\tgot := Serve()\n\tassert.Equal(t, got, got)\n}\n")
	wantViolation(t, checkJSON(t, dir, "test.04"), "test.04", "TestServe_IF_001", "只有恒真断言")
}

func TestTestEff_AC_022_2_N1(t *testing.T) {
	dir := effRepo(t, "func TestServe_IF_001(t *testing.T) {\n\t_ = storemock.X\n\tassert.NoError(t, Serve())\n}\n")
	wantPass(t, checkJSON(t, dir, "test.05"))
}

// Go 写法的 AC-022-2/E1：IF-001 属于 MOD-01，其单元测试使用 MOD-01 路径下的 mock 包。
func TestTestEff_AC_022_2_E1_Go(t *testing.T) {
	dir := effRepo(t, "func TestServe_IF_001(t *testing.T) {\n\t_ = mock.X\n\tassert.NoError(t, Serve())\n}\n")
	wantViolation(t, checkJSON(t, dir, "test.05"), "test.05", "TestServe_IF_001 是 IF-001 的单元测试", "MOD-01", "demo/internal/api/mock")
}

func TestTestEff_AC_022_2_B1(t *testing.T) {
	dir := effRepo(t, "")
	writeFile(t, dir, "internal/api/api_integration_test.go", "package api\n\nimport (\n\t\"testing\"\n\n\t\"demo/internal/api/mock\"\n)\n\nfunc TestServe_IF_001(t *testing.T) {\n\t_ = mock.X\n\tif Serve() != nil {\n\t\tt.Fatal(1)\n\t}\n}\n")
	wantPass(t, checkJSON(t, dir, "test.05"))
}

// ---- AC-022-1、AC-022-2 其余语言（T-098）----

func TestTestEff_AC_022_1_N1(t *testing.T) {
	dir := depsRepo(t, map[string]string{"internal/api/serve.test.ts": "import { serve } from \"./serve\";\n\ntest(\"AC_022_1_N1 serves\", () => {\n  const x = serve();\n  expect(x).toBe(1);\n});\n"})
	wantPass(t, checkJSON(t, dir, "test.04"))
}

func TestTestEff_AC_022_1_E2(t *testing.T) {
	dir := depsRepo(t, map[string]string{"internal/api/test_serve.py": "def test_serve_AC_022_1_E2():\n    assert True\n"})
	v := wantViolation(t, checkJSON(t, dir, "test.04"), "test.04", "test_serve_AC_022_1_E2", "只有恒真断言")
	if v.File != "internal/api/test_serve.py" || v.Line != 1 {
		t.Fatalf("位置：%+v", v)
	}
}

func TestTestEff_AC_022_2_E1(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"internal/api/a.ts":                       "export const a = 1;\n",
		"internal/store/b.ts":                     "export const b = 1;\n",
		"docs/architecture/modules/MOD-01-api.md": "# MOD-01 api\n\n### IF-001 Serve\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\nfunc Serve()\n```\n",
		"internal/store/serve.test.ts":            "jest.mock(\"../api/a\");\n\ntest(\"IF_001 serves\", () => {\n  expect(serve()).toBe(1);\n});\n",
	})
	wantViolation(t, checkJSON(t, dir, "test.05"), "test.05", "IF_001 serves 是 IF-001 的单元测试", "MOD-01", "../api/a")
	writeFile(t, dir, "internal/store/serve.test.ts", "jest.mock(\"./b\");\n\ntest(\"IF_001 serves\", () => {\n  expect(serve()).toBe(1);\n});\n")
	wantPass(t, checkJSON(t, dir, "test.05"))
}

// ---- AC-022-3 测试相对基线不被削弱（T-099）----

func asserting(n int, skip bool) string {
	b := "package api\n\nimport \"testing\"\n\nfunc TestInit_AC_001_1_N1(t *testing.T) {\n"
	if skip {
		b += "\tt.Skip(\"later\")\n"
	}
	for i := 0; i < n; i++ {
		b += fmt.Sprintf("\tif Serve() != nil {\n\t\tt.Fatal(%d)\n\t}\n", i)
	}
	return b + "}\n"
}

// baselineRepo 在 main 上提交含 3 个断言的被追溯测试，再切到 feature 分支；baseline 为 main。
func baselineRepo(t *testing.T, baseline string) string {
	t.Helper()
	dir := anchorRepo(t, map[string]string{"internal/api/init_test.go": asserting(3, false)})
	writeFile(t, dir, "harness.json", `{"baseline": "`+baseline+`"}`+"\n")
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "init")
	git(t, dir, "checkout", "-q", "-b", "feature")
	return dir
}

func TestTestEff_AC_022_3_N1(t *testing.T) {
	dir := baselineRepo(t, "main")
	writeFile(t, dir, "internal/api/init_test.go", asserting(3, false)+"\n// 注释改动\n")
	wantPass(t, checkJSON(t, dir, "test.06"))
}

func TestTestEff_AC_022_3_E1(t *testing.T) {
	dir := baselineRepo(t, "main")
	writeFile(t, dir, "internal/api/init_test.go", asserting(2, false))
	v := wantViolation(t, checkJSON(t, dir, "test.06"), "test.06", "TestInit_AC_001_1_N1 的断言从 3 个减到 2 个", "AC-001-1/N1")
	if v.File != "internal/api/init_test.go" || v.Line != 5 {
		t.Fatalf("位置：%+v", v)
	}

	// 引用该用例的 CHG 在合并基点版本的 PRD 中已经存在，不算新 CHG
	old := baselineRepo(t, "main")
	git(t, old, "checkout", "-q", "main")
	addCHG(t, old, "| CHG-002 | 2026-12-01 | 修改 | FR-001 | 调整 AC-001-1/N1 |")
	git(t, old, "commit", "-q", "-am", "chg")
	git(t, old, "checkout", "-q", "feature")
	git(t, old, "merge", "-q", "main")
	writeFile(t, old, "internal/api/init_test.go", asserting(2, false))
	wantViolation(t, checkJSON(t, old, "test.06"), "test.06", "TestInit_AC_001_1_N1 的断言从 3 个减到 2 个")
}

func TestTestEff_AC_022_3_E2(t *testing.T) {
	dir := baselineRepo(t, "main")
	writeFile(t, dir, "internal/api/init_test.go", "package api\n")
	wantViolation(t, checkJSON(t, dir, "test.06"), "test.06", "TestInit_AC_001_1_N1 被删除")
}

func TestTestEff_AC_022_3_E3(t *testing.T) {
	dir := baselineRepo(t, "main")
	writeFile(t, dir, "internal/api/init_test.go", asserting(3, true))
	wantViolation(t, checkJSON(t, dir, "test.06"), "test.06", "TestInit_AC_001_1_N1 新增了跳过标记")
}

func TestTestEff_AC_022_3_N2(t *testing.T) {
	dir := baselineRepo(t, "main")
	writeFile(t, dir, "internal/api/init_test.go", asserting(2, false))
	addCHG(t, dir, "| CHG-002 | 2026-12-01 | 修改 | FR-001 | 合并 AC-001-1/N1 中重复的断言 |")
	wantPass(t, checkJSON(t, dir, "test.06"))

	// 提交前锁定：CHG 进入锁文件，但合并基点版本的 PRD 中没有它，仍算新 CHG
	writeFile(t, dir, "harness.lock", `{"items": {"CHG-002": "sha256:0"}, "version": 2}`+"\n")
	wantPass(t, checkJSON(t, dir, "test.06"))
}

func TestTestEff_AC_022_3_B1(t *testing.T) {
	dir := baselineRepo(t, "origin/nope")
	v := wantViolation(t, checkJSON(t, dir, "test.06"), "test.06", "基线分支 origin/nope 不存在", "配置 baseline")
	if v.File != "harness.json" {
		t.Fatalf("位置：%+v", v)
	}
}
