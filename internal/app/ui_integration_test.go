package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/tokenfmt"
)

// uiTokens 是含颜色、字号、间距、圆角、阴影与别名的 token 文件。
const uiTokens = `{
  "color": {"$type": "color", "text": {"$value": "#000"}, "bg": {"$value": "#fff"}, "link": {"$value": "{color.text}"}},
  "font-size": {"$type": "dimension", "body": {"$value": "16px"}},
  "spacing": {"$type": "dimension", "2": {"$value": "8px"}},
  "radius": {"$type": "dimension", "md": {"$value": "6px"}},
  "shadow": {"$type": "shadow", "card": {"$value": {"color": "#00000026", "offsetX": "0", "offsetY": "1px", "blur": "3px"}}},
  "$extensions": {"harness": {"contrast": [{"foreground": "{color.text}", "background": "{color.bg}"}]}}
}
`

// uiProject 建立含 files 的项目；有 design/tokens.json 时先运行 harness ui build。
func uiProject(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for p, c := range files {
		writeFile(t, dir, p, c)
	}
	if _, ok := files["design/tokens.json"]; ok {
		if r := runHarness(t, dir, "ui", "build"); r.Code != 0 {
			t.Fatalf("ui build：%d %s%s", r.Code, r.Stdout, r.Stderr)
		}
	}
	return dir
}

func readUI(t *testing.T, dir, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// ---- AC-015-1 设计 token 与生成文件 ----

func TestUI_AC_015_1_N1(t *testing.T) {
	dir := uiProject(t, map[string]string{"design/tokens.json": uiTokens})
	css := readUI(t, dir, "design/tokens.css")
	for _, want := range []string{"--color-text: #000000;", "--font-size-body: 16px;", "--spacing-2: 8px;", "--radius-md: 6px;", "--shadow-card: 0 1px 3px #00000026;"} {
		if !strings.Contains(css, want) {
			t.Errorf("tokens.css 缺少 %s：\n%s", want, css)
		}
	}
	tw := readUI(t, dir, "design/tailwind.theme.js")
	for _, want := range []string{`"colors"`, `"fontSize"`, `"spacing"`, `"borderRadius"`, `"boxShadow"`} {
		if !strings.Contains(tw, want) {
			t.Errorf("tailwind.theme.js 缺少 %s：\n%s", want, tw)
		}
	}
	wantPass(t, checkJSON(t, dir, "ui"))
}

func TestUI_AC_015_1_E1(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "design/tokens.json", `{"color": {"$type": "color", "link": {"$value": "{color.missing}"}}}`)
	r := runHarness(t, dir, "ui", "build")
	if r.Code != 1 || !strings.Contains(r.Stderr, "color.link") || !strings.Contains(r.Stderr, "{color.missing}") {
		t.Fatalf("ui build 应失败并给出 token 路径：%d %s", r.Code, r.Stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "design/tokens.css")); !os.IsNotExist(err) {
		t.Error("token 文件有错误时不应生成文件")
	}
	wantViolation(t, checkJSON(t, dir, "ui"), "ui.01", "color.link", "{color.missing}")
}

func TestUI_AC_015_1_E2(t *testing.T) {
	dir := uiProject(t, map[string]string{"design/tokens.json": uiTokens})
	writeFile(t, dir, "design/tokens.css", strings.Replace(readUI(t, dir, "design/tokens.css"), "#000000", "#111111", 1))
	wantViolation(t, checkJSON(t, dir, "ui"), "ui.02", "design/tokens.css", "不一致")
}

func TestUI_AC_015_1_B1(t *testing.T) {
	dir := uiProject(t, map[string]string{"web/a.css": ".a { color: #ff0000; padding: 13px; }\n"})
	wantPass(t, checkJSON(t, dir, "ui"))
}

func TestUI_AC_015_1_B2(t *testing.T) {
	dir := uiProject(t, map[string]string{"design/tokens.json": uiTokens})
	if css := readUI(t, dir, "design/tokens.css"); !strings.Contains(css, "--color-link: #000000;") {
		t.Errorf("别名 token 的 CSS 变量应取被引用 token 的值：\n%s", css)
	}
	if tw := readUI(t, dir, "design/tailwind.theme.js"); !strings.Contains(tw, `"link": "#000000"`) {
		t.Errorf("别名 token 的 Tailwind 主题应取被引用 token 的值：\n%s", tw)
	}
}

// ---- AC-015-2 规范外样式 ----

const uiDebts = "# 技术债清单\n\n- Status: Draft\n\n### DEBT-001 第三方组件\n- Status: Open\n- Module: MOD-01\n\n固定尺寸。\n\n" +
	"### DEBT-002 已修复\n- Status: Resolved\n- Module: MOD-01\n\n已修复。\n"

func uiCheck(t *testing.T, path, content string) checked {
	t.Helper()
	return checkJSON(t, uiProject(t, map[string]string{"design/tokens.json": uiTokens, "docs/debt.md": uiDebts, path: content}), "ui")
}

func TestUI_AC_015_2_N1(t *testing.T) {
	wantPass(t, uiCheck(t, "web/a.css", ".a { color: var(--color-text); padding: var(--spacing-2); }\n"))
	wantPass(t, uiCheck(t, "web/b.tsx", `export const B = () => <div className="bg-bg text-text p-2 rounded-md" />;`+"\n"))
}

func TestUI_AC_015_2_E1(t *testing.T) {
	v := wantViolation(t, uiCheck(t, "web/a.css", ".a {\n  color: #ff0000;\n}\n"), "ui.03", "#ff0000")
	if v.File != "web/a.css" || v.Line != 2 {
		t.Errorf("位置 = %s:%d，应为 web/a.css:2", v.File, v.Line)
	}
}

func TestUI_AC_015_2_E2(t *testing.T) {
	wantViolation(t, uiCheck(t, "web/b.tsx", `export const B = () => <div className="bg-[#123456]" />;`+"\n"), "ui.03", "Tailwind 任意值", "bg-[#123456]")
}

func TestUI_AC_015_2_E3(t *testing.T) {
	wantViolation(t, uiCheck(t, "web/b.tsx", `export const B = () => <div style={{ padding: '13px' }} />;`+"\n"), "ui.03", "长度值 13px")
}

func TestUI_AC_015_2_B1(t *testing.T) {
	wantPass(t, uiCheck(t, "web/a.css", ".a { margin: 0; color: transparent; border-color: currentColor; background: inherit; }\n"))
}

func TestUI_AC_015_2_B2(t *testing.T) {
	wantPass(t, uiCheck(t, "web/b.tsx", `<div className="w-[317px] p-[13px]" /> {/* harness:ignore-ui DEBT-001 */}`+"\n"))
	wantViolation(t, uiCheck(t, "web/b.tsx", `<div className="p-[13px]" /> {/* harness:ignore-ui DEBT-002 */}`+"\n"), "ui.03", "DEBT-002")
	wantViolation(t, uiCheck(t, "web/b.tsx", `<div className="p-[13px]" /> {/* harness:ignore-ui DEBT-009 */}`+"\n"), "ui.03", "DEBT-009")
}

// ---- AC-015-3 对比度 ----

func contrastTokens(fg string, large bool) string {
	l := "false"
	if large {
		l = "true"
	}
	return `{"color": {"$type": "color", "fg": {"$value": "` + fg + `"}, "bg": {"$value": "#ffffff"}},
	"$extensions": {"harness": {"contrast": [{"foreground": "{color.fg}", "background": "{color.bg}", "large": ` + l + `}]}}}`
}

func TestUI_AC_015_3_N1(t *testing.T) {
	wantPass(t, checkJSON(t, uiProject(t, map[string]string{"design/tokens.json": contrastTokens("#000000", false)}), "ui"))
}

func TestUI_AC_015_3_E1(t *testing.T) {
	c := checkJSON(t, uiProject(t, map[string]string{"design/tokens.json": contrastTokens("#777777", false)}), "ui")
	wantViolation(t, c, "ui.04", "{color.fg} / {color.bg}", "4.48:1", "4.5:1")
}

func TestUI_AC_015_3_E2(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "design/tokens.json", strings.Replace(contrastTokens("#000000", false), "{color.bg}\"", "{color.missing}\"", 1))
	wantViolation(t, checkJSON(t, dir, "ui"), "ui.01", "{color.missing} 不存在")
}

func TestUI_AC_015_3_B1(t *testing.T) {
	wantPass(t, checkJSON(t, uiProject(t, map[string]string{"design/tokens.json": contrastTokens("#777777", true)}), "ui"))
}

// ---- AC-015-4 init --ui ----

func TestInit_AC_015_4_N1(t *testing.T) {
	dir := t.TempDir()
	if r := runHarness(t, dir, "init", "--lang", "typescript", "--ui", "--ci-version", "0.2.900"); r.Code != 0 {
		t.Fatalf("init --ui：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	for _, p := range []string{"design/tokens.json", "design/tokens.css", "design/tailwind.theme.js", ".claude/skills/ui/SKILL.md"} {
		if _, err := os.Stat(filepath.Join(dir, p)); err != nil {
			t.Errorf("init --ui 应生成 %s", p)
		}
	}
	wantPass(t, checkJSON(t, dir, "ui"))
}

func TestInit_AC_015_4_B1(t *testing.T) {
	dir := initDir(t, "go")
	if _, err := os.Stat(filepath.Join(dir, "design/tokens.json")); !os.IsNotExist(err) {
		t.Error("不带 --ui 时不应生成 design/tokens.json")
	}
	writeFile(t, dir, "web/a.css", ".a { color: #ff0000; }\n")
	wantPass(t, checkJSON(t, dir, "ui"))
}

// ---- AC-N010-1 新增 token 输出格式 ----

// tailwindExt 是以 Tailwind 主题为示例的输出格式扩展：生成器子包与生成器注册表文件（EXT-05）。
var tailwindExt = map[string]string{
	"internal/tokenfmt/tailwind/tailwind.go": "package tailwind\n\n// Format 是 tailwind 输出格式。\ntype Format struct{}\n",
	"internal/tokenfmt/registry.go":          "package tokenfmt\n\n// Register(tailwind.Format{})\n",
}

const tailwindScope = "internal/tokenfmt/tailwind/**, internal/tokenfmt/registry.go"

func TestCheck_AC_N010_1_N1(t *testing.T) {
	wantPass(t, checkJSON(t, extDemoRepo(t, "EXT-05", tailwindScope, tailwindExt), "commits", "HEAD~1..HEAD", "commit.04"))
}

func TestCheck_AC_N010_1_E1(t *testing.T) {
	files := map[string]string{"internal/rules/builtin/ui_03.go": "package builtin\n\n// 为 tailwind 加特例\n"}
	for k, v := range tailwindExt {
		files[k] = v
	}
	c := checkJSON(t, extDemoRepo(t, "EXT-05", tailwindScope, files), "commits", "HEAD~1..HEAD", "commit.04")
	wantViolation(t, c, "commit.04", "internal/rules/builtin/ui_03.go")
}

// 演示 EXT-05：tailwind 输出格式只实现 TokenFormat 并在 tokenfmt 的 registry.go 登记一行，
// harness ui build 与 ui.02 经 All() 自动覆盖它的生成文件。
func TestExample_EXT_05(t *testing.T) {
	names := []string{}
	for _, f := range tokenfmt.All() {
		names = append(names, f.Name()+"="+f.Output())
	}
	if strings.Join(names, ",") != "compose=design/DesignTokens.kt,css=design/tokens.css,swift=design/DesignTokens.swift,tailwind=design/tailwind.theme.js,xaml=design/Tokens.xaml" {
		t.Fatalf("内置输出格式：%v", names)
	}
	dir := t.TempDir()
	written, err := app.UIBuild(dir, true)
	if err != nil || !strings.Contains(strings.Join(written, ","), "design/tailwind.theme.js") {
		t.Fatalf("UIBuild = %v, %v", written, err)
	}
	wantPass(t, checkJSON(t, dir, "ui"))
	writeFile(t, dir, "design/tailwind.theme.js", "module.exports = {};\n")
	wantViolation(t, checkJSON(t, dir, "ui"), "ui.02", "design/tailwind.theme.js")
}
