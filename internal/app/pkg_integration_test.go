package app_test

import (
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
)

const baseGoMod = "module example.com/app\n\ngo 1.22\n\nrequire github.com/old/a v1.0.0\n"

// allowlist 返回依赖白名单：每行为 包|生态|License|ADR。
func allowlist(rows ...string) string {
	s := "# 依赖白名单\n\n| 包 | 生态 | License | ADR |\n|---|---|---|---|\n"
	for _, r := range rows {
		s += "| " + strings.ReplaceAll(r, "|", " | ") + " |\n"
	}
	return s
}

const adr003 = "# ADR-003 引入 y\n\n- Status: Accepted\n- Relates: FR-001\n\n## 背景\n\n文字\n\n## 决策\n\n文字\n\n## 后果\n\n文字\n"

// depRepo 在 main 上提交 go.mod、依赖白名单与 ADR-003，再切到 feature 分支；baseline 为 main。
func depRepo(t *testing.T, rows ...string) string {
	t.Helper()
	dir := writeTree(t, map[string]string{
		"harness.json":          `{"languages": ["go", "typescript"], "sourcePaths": ["internal/**"], "baseline": "main"}` + "\n",
		"go.mod":                baseGoMod,
		"docs/dependencies.md":  allowlist(rows...),
		"docs/adr/ADR-003-y.md": adr003,
	})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "init")
	git(t, dir, "checkout", "-q", "-b", "feature")
	return dir
}

func addRequire(t *testing.T, dir, line string) {
	t.Helper()
	writeFile(t, dir, "go.mod", baseGoMod+"\nrequire "+line+"\n")
}

// ---- AC-026-1 新增依赖须登记白名单 ----

func TestPkg_AC_026_1_N1(t *testing.T) {
	dir := depRepo(t, "github.com/x/y|go|MIT|ADR-003")
	addRequire(t, dir, "github.com/x/y v1.2.3")
	wantPass(t, checkJSON(t, dir, "pkg.01"))
	// 对照：白名单中没有该包时失败，位置为 go.mod 中的 require 行。
	writeFile(t, dir, "docs/dependencies.md", allowlist())
	v := wantViolation(t, checkJSON(t, dir, "pkg.01"), "pkg.01", "github.com/x/y")
	if v.File != "go.mod" || v.Line != 7 {
		t.Fatalf("位置：%+v", v)
	}
}

func TestPkg_AC_026_1_E1(t *testing.T) {
	dir := depRepo(t, "github.com/x/y|go|MIT|ADR-003")
	writeFile(t, dir, "web/package.json", "{\n  \"name\": \"web\",\n  \"dependencies\": {\n    \"lodash\": \"^4.17.21\"\n  }\n}\n")
	v := wantViolation(t, checkJSON(t, dir, "pkg.01"), "pkg.01", "lodash", "没有登记在依赖白名单")
	if v.File != "web/package.json" || v.Line != 4 {
		t.Fatalf("应给出 package.json 中该依赖的行号：%+v", v)
	}
}

func TestPkg_AC_026_1_E2(t *testing.T) {
	dir := depRepo(t, "github.com/x/y|go|MIT|ADR-099")
	addRequire(t, dir, "github.com/x/y v1.2.3")
	v := wantViolation(t, checkJSON(t, dir, "pkg.01"), "pkg.01", "ADR-099 不存在", "github.com/x/y")
	if v.File != "docs/dependencies.md" || v.Line != 5 {
		t.Fatalf("位置应为白名单中该行：%+v", v)
	}
}

func TestPkg_AC_026_1_B1(t *testing.T) {
	dir := depRepo(t)
	addRequire(t, dir, "golang.org/x/sys v0.1.0 // indirect")
	wantPass(t, checkJSON(t, dir, "pkg.01"))
}

func TestPkg_AC_026_1_B2(t *testing.T) {
	dir := depRepo(t)
	writeFile(t, dir, "go.mod", strings.Replace(baseGoMod, "v1.0.0", "v1.5.0", 1))
	wantPass(t, checkJSON(t, dir, "pkg.01"))
}

// ---- AC-026-2 白名单记录 license ----

func licenseRepo(t *testing.T, licenses, license string) string {
	t.Helper()
	cfg := `{"languages": ["go"]` + licenses + "}\n"
	return writeTree(t, map[string]string{"harness.json": cfg, "docs/dependencies.md": allowlist("github.com/x/y|go|" + license + "|ADR-003"),
		"docs/adr/ADR-003-y.md": adr003})
}

func TestPkg_AC_026_2_N1(t *testing.T) {
	wantPass(t, checkJSON(t, licenseRepo(t, `, "licenses": ["MIT"]`, "MIT"), "pkg.02"))
}

func TestPkg_AC_026_2_E1(t *testing.T) {
	v := wantViolation(t, checkJSON(t, licenseRepo(t, `, "licenses": ["MIT", "Apache-2.0"]`, "GPL-3.0"), "pkg.02"), "pkg.02", "GPL-3.0", "MIT, Apache-2.0")
	if v.File != "docs/dependencies.md" || v.Line != 5 {
		t.Fatalf("应给出白名单行号：%+v", v)
	}
}

func TestPkg_AC_026_2_E2(t *testing.T) {
	wantViolation(t, checkJSON(t, licenseRepo(t, "", " "), "pkg.02"), "pkg.02", "github.com/x/y 没有填写 license")
}

func TestPkg_AC_026_2_B1(t *testing.T) {
	wantPass(t, checkJSON(t, licenseRepo(t, "", "GPL-3.0"), "pkg.02"))
}

// ---- AC-026-3 依赖须审计通过（pkg.03 只读锁文件） ----

func TestPkg_AC_026_3_N1(t *testing.T) {
	dir := auditRepo(t, "old|npm|MIT|ADR-003", "fmt|vcpkg|MIT|ADR-003")
	if _, err := app.AuditDeps(dir, registry); err != nil {
		t.Fatal(err)
	}
	wantPass(t, checkJSON(t, dir, "pkg.03"))
	// 对照：审计未通过的包失败并给出原因。
	writeFile(t, dir, "docs/dependencies.md", allowlist("old|npm|MIT|ADR-003", "ghost|npm|MIT|ADR-003"))
	if _, err := app.AuditDeps(dir, registry); err != nil {
		t.Fatal(err)
	}
	wantViolation(t, checkJSON(t, dir, "pkg.03"), "pkg.03", "npm:ghost 审计未通过", "不存在")
}

func TestPkg_AC_026_3_E3(t *testing.T) {
	dir := auditRepo(t, "old|npm|MIT|ADR-003")
	if _, err := app.AuditDeps(dir, registry); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "docs/dependencies.md", allowlist("old|npm|MIT|ADR-003", "fresh|npm|MIT|ADR-003"))
	v := wantViolation(t, checkJSON(t, dir, "pkg.03"), "pkg.03", "npm:fresh 没有审计结果", "harness audit deps")
	if v.File != "docs/dependencies.md" || v.Line != 6 {
		t.Fatalf("位置应为白名单中新增的行：%+v", v)
	}
}
