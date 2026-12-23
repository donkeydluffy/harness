package builtin

import (
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/testreport"
)

func TestReportKind_VitestAndSwiftTesting_AC_069_3(t *testing.T) {
	// TypeScript/Vitest：支持 <suite> > <testName>，且不按 "/" 误切分测试名
	tsStatics := []staticTest{
		{File: "apps/web/src/pwa.integration.test.ts", Name: "AC_001_1_N1 manifest/sw", Line: 10, Kind: lang.Integration},
	}
	st, ok := reportKind(testreport.TestCase{
		Name:   "PWA > AC_001_1_N1 manifest/sw",
		Suite:  "apps/web/src/pwa.integration.test.ts",
		Status: testreport.Passed,
	}, tsStatics)
	if !ok || st.Kind != lang.Integration || st.Name != "AC_001_1_N1 manifest/sw" {
		t.Fatalf("Vitest describe 前缀 + 含 / 测试名应正确匹配，实际：%v %+v", ok, st)
	}

	// Swift Testing：顶层 @Test func 的 classname 仅为目标名（不含 .SuiteName），按目标目录消歧
	swStatics := []staticTest{
		{File: "apps/macos/Tests/AppTests/UnitTests.swift", Name: "verify_AC_001_1_N1", Line: 5, Kind: lang.Unit},
		{File: "apps/macos/Tests/AppIntegrationTests/MainTests.swift", Name: "verify_AC_001_1_N1", Line: 8, Kind: lang.Integration},
	}
	st, ok = reportKind(testreport.TestCase{
		Name:   "verify_AC_001_1_N1()",
		Suite:  "AppIntegrationTests",
		Status: testreport.Passed,
	}, swStatics)
	if !ok || st.Kind != lang.Integration {
		t.Fatalf("Swift Testing 顶层 @Test 应识别为集成测试，实际：%v %+v", ok, st)
	}
	st, ok = reportKind(testreport.TestCase{
		Name:   "verify_AC_001_1_N1()",
		Suite:  "AppTests",
		Status: testreport.Passed,
	}, swStatics)
	if !ok || st.Kind != lang.Unit {
		t.Fatalf("Swift Testing 非集成目标应识别为单元测试，实际：%v %+v", ok, st)
	}

	// Go：保留 "/" 子测试切分向后兼容
	goStatics := []staticTest{
		{File: "internal/app/app_integration_test.go", Name: "TestFlow", Line: 12, Kind: lang.Integration},
	}
	st, ok = reportKind(testreport.TestCase{
		Name:   "TestFlow/AC_001_1_N1",
		Suite:  "example.com/p/internal/app",
		Status: testreport.Passed,
	}, goStatics)
	if !ok || st.Kind != lang.Integration {
		t.Fatalf("Go 子测试 / 切分应保持向后兼容，实际：%v %+v", ok, st)
	}
}

func TestEvidenceFixtures(t *testing.T) {
	for _, id := range []string{"test.02", "task.08"} {
		for _, sample := range samplesFor(t, id) {
			s := sample.Snapshot
			problems := s.IntegrationProblems
			if id == "test.02" && sample.WantViolation {
				if !strings.Contains(strings.Join(problems, " "), "运行未完成或失败") {
					t.Errorf("失败记录: %v", problems)
				}
			} else if len(problems) != 0 {
				t.Errorf("%s/%s: %v", id, sample.Name, problems)
			}
			if !sample.WantViolation {
				continue
			}
			vs, want := (test02{}).Check(s), "AC-001-1/E1"
			if id == "task.08" {
				vs, want = (task08{}).Check(s), "缺少：遗留"
			}
			found := false
			for _, v := range vs {
				found = found || strings.Contains(v.Msg, want)
			}
			if !found {
				t.Errorf("%s 未报告 %s: %v", id, want, vs)
			}
		}
	}
}
