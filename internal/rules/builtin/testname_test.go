package builtin

import (
	"testing"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/testreport"
)

// 报告中的测试名带 `::` 模块路径时按最后一段对应源码测试；Go 子测试按 `/` 前的顶层名（T-152，AC-059-4）。
func TestReportKindModulePath(t *testing.T) {
	tests := []staticTest{
		{Name: "init_AC_001_1_N1", File: "tests/init.rs", Kind: lang.Integration},
		{Name: "TestA_AC_001_1_N2", File: "internal/a_integration_test.go", Kind: lang.Integration},
		{Name: "test_AC_001_1_N3", File: "Tests/AppIntegrationTests/AppTests.swift", Kind: lang.Integration},
		{Name: "Init_AC_001_1_N4", File: "tests/App.IntegrationTests/InitTests.cs", Kind: lang.Integration},
	}
	for name, want := range map[string]string{
		"init::init_AC_001_1_N1":                                  "tests/init.rs",
		"a::b::init_AC_001_1_N1":                                  "tests/init.rs",
		"init_AC_001_1_N1":                                        "tests/init.rs",
		"TestA_AC_001_1_N2/sub":                                   "internal/a_integration_test.go",
		"TestA_AC_001_1_N2":                                       "internal/a_integration_test.go",
		"AppIntegrationTests.AppTests.test_AC_001_1_N3":           "Tests/AppIntegrationTests/AppTests.swift",
		"AppIntegrationTests.AppTests.test_AC_001_1_N3()":         "Tests/AppIntegrationTests/AppTests.swift",
		"App.IntegrationTests.InitTests.Init_AC_001_1_N4":         "tests/App.IntegrationTests/InitTests.cs",
		"App.IntegrationTests.InitTests.Init_AC_001_1_N4(x: 1.5)": "tests/App.IntegrationTests/InitTests.cs",
		"init::init_AC_001_1_N1_extra":                            "",
		"other::TestA_AC_001_1_N2x/sub":                           "",
	} {
		st, ok := reportKind(testreport.TestCase{Name: name}, tests)
		if ok != (want != "") || st.File != want {
			t.Errorf("reportKind(%q) = %q %v, want %q", name, st.File, ok, want)
		}
	}
	if got := moduleBase("a::b::f"); got != "f" {
		t.Errorf("moduleBase = %q", got)
	}
	if got := moduleBase("Mod.Cls.Method(a: 1.0)"); got != "Method" {
		t.Errorf("moduleBase dot+args = %q", got)
	}
	if got := moduleBase("TestX/sub"); got != "TestX/sub" {
		t.Errorf("不含 :: 与 . 的测试名应原样返回：%q", got)
	}
}
