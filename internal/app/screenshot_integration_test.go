package app_test

import (
	"strings"
	"testing"
)

// screenshotRepo 返回一个有界面的项目：Playwright 截图验收脚本按验收用例编号命名测试，JUnit 报告写到 testReports 路径。
func screenshotRepo(t *testing.T, junit string) string {
	t.Helper()
	prd := "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n### FR-005 登录页\n- Status: Active\n- Release: 1\n- Priority: P0\n\n" +
		"- AC-005-1: 登录页与设计稿一致。\n  - AC-005-1/N1: 登录页截图与基准一致\n"
	return writeTree(t, map[string]string{
		"docs/PRD.md":  prd,
		"harness.json": `{"languages": ["typescript"], "sourcePaths": ["e2e/**"]}` + "\n",
		"e2e/login.spec.ts": "import { test, expect } from '@playwright/test';\n\n" +
			"test('AC_005_1_N1 登录页截图', async ({ page }) => {\n  await page.goto('/login');\n  await expect(page).toHaveScreenshot('login.png');\n});\n",
		".harness/reports/playwright.xml": junit,
	})
}

const junitHead = `<?xml version="1.0" encoding="UTF-8"?>
<testsuites name="" tests="1">
  <testsuite name="login.spec.ts" tests="1">
    <testcase name="AC_005_1_N1 登录页截图" classname="login.spec.ts" time="1.2">`

const junitTail = `
    </testcase>
  </testsuite>
</testsuites>
`

// ---- AC-027-3 截图验收 ----

func TestCheck_AC_027_3_N1(t *testing.T) {
	c := checkJSON(t, screenshotRepo(t, junitHead+junitTail), "test.02")
	for _, v := range c.vs {
		if strings.Contains(v.Msg, "AC-005-1/N1") {
			t.Fatalf("JUnit 报告中通过的截图测试应计为通过的集成测试：%+v", v)
		}
	}
	other := strings.Replace(junitHead, "AC_005_1_N1 登录页截图", "登录页截图", 1)
	wantViolation(t, checkJSON(t, screenshotRepo(t, other+junitTail), "test.02"), "test.02", "AC-005-1/N1")
}

func TestCheck_AC_027_3_E1(t *testing.T) {
	failed := junitHead + `
      <failure message="Screenshot comparison failed: 1024 pixels differ">login.png 与基准不一致</failure>` + junitTail
	wantViolation(t, checkJSON(t, screenshotRepo(t, failed), "test.02"), "test.02", "AC-005-1/N1", "集成测试失败", "AC_005_1_N1")
}
