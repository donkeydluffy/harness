package app_test

import "testing"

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
