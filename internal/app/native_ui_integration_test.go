package app_test

import (
	"encoding/json"
	"strings"
	"testing"
)

const nativeDarkTokens = `{
  "color": {
    "$type": "color",
    "primary": {"$value": "#0a84ff", "$extensions": {"harness": {"dark": "#409cff"}}},
    "text": {"$value": "#111111", "$extensions": {"harness": {"dark": "#eeeeee"}}},
    "bg": {"$value": "#ffffff", "$extensions": {"harness": {"dark": "#111111"}}},
    "brand": {"$value": "#224466"}
  },
  "spacing": {"$type": "dimension", "md": {"$value": "16px"}},
  "font-size": {"$type": "dimension", "body": {"$value": "14px"}},
  "$extensions": {"harness": {"contrast": [{"foreground": "{color.text}", "background": "{color.bg}"}]}}
}
`

// ---- AC-064-1 原生输出格式与深色值 ----

func TestNativeUI_AC_064_1_N1(t *testing.T) {
	dir := uiProject(t, map[string]string{
		"harness.json":       `{"uiFormats": ["swift"]}`,
		"design/tokens.json": nativeDarkTokens,
	})
	if exists(dir, "design/Tokens.xaml") || exists(dir, "design/DesignTokens.kt") || exists(dir, "design/tokens.css") {
		t.Fatal("未声明的格式不应生成")
	}
	raw := readUI(t, dir, "design/Tokens.xcassets/ColorPrimary.colorset/Contents.json")
	var cs struct {
		Colors []struct {
			Appearances []struct{ Appearance, Value string }
			Color       struct {
				Components struct{ Red, Green, Blue string }
			}
		}
	}
	if err := json.Unmarshal([]byte(raw), &cs); err != nil {
		t.Fatalf("colorset JSON 非法：%v\n%s", err, raw)
	}
	if len(cs.Colors) != 2 || cs.Colors[0].Color.Components.Red != "0x0A" ||
		len(cs.Colors[1].Appearances) != 1 || cs.Colors[1].Appearances[0].Value != "dark" ||
		cs.Colors[1].Color.Components.Red != "0x40" {
		t.Fatalf("Swift colorset 应有浅色与深色两个外观：\n%s", raw)
	}
	if sw := readUI(t, dir, "design/DesignTokens.swift"); !strings.Contains(sw, "spacingMd: CGFloat = 16") {
		t.Fatalf("DesignTokens.swift 应含尺寸常量：\n%s", sw)
	}
	wantPass(t, checkJSON(t, dir, "ui"))
}

func TestNativeUI_AC_064_1_N2(t *testing.T) {
	dir := uiProject(t, map[string]string{
		"harness.json":       `{"uiFormats": ["xaml"]}`,
		"design/tokens.json": nativeDarkTokens,
	})
	s := readUI(t, dir, "design/Tokens.xaml")
	for _, want := range []string{
		`<ResourceDictionary x:Key="Light">`,
		`<Color x:Key="ColorPrimary">#FF0A84FF</Color>`,
		`<ResourceDictionary x:Key="Dark">`,
		`<Color x:Key="ColorPrimary">#FF409CFF</Color>`,
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("Tokens.xaml 缺少 %s：\n%s", want, s)
		}
	}
	wantPass(t, checkJSON(t, dir, "ui"))
}

func TestNativeUI_AC_064_1_E1(t *testing.T) {
	dir := uiProject(t, map[string]string{
		"harness.json":       `{"uiFormats": ["compose"]}`,
		"design/tokens.json": nativeDarkTokens,
	})
	editFile(t, dir, "design/DesignTokens.kt", "0xFF0A84FF", "0xFF000000")
	wantViolation(t, checkJSON(t, dir, "ui"), "ui.02", "design/DesignTokens.kt", "不一致")
}

func TestNativeUI_AC_064_1_B1(t *testing.T) {
	dir := uiProject(t, map[string]string{
		"harness.json":       `{"uiFormats": ["swift", "xaml", "compose"]}`,
		"design/tokens.json": nativeDarkTokens,
	})
	// color.brand 没有深色值，各格式的深色主题均取浅色值 #224466。
	if s := readUI(t, dir, "design/Tokens.xaml"); strings.Count(s, `<Color x:Key="ColorBrand">#FF224466</Color>`) != 2 {
		t.Fatalf("XAML 深色主题应取浅色值：\n%s", s)
	}
	if s := readUI(t, dir, "design/DesignTokens.kt"); strings.Count(s, `val colorBrand = Color(0xFF224466)`) != 2 {
		t.Fatalf("Compose 深色主题应取浅色值：\n%s", s)
	}
	if s := readUI(t, dir, "design/Tokens.xcassets/ColorBrand.colorset/Contents.json"); strings.Count(s, `"red": "0x22"`) != 2 {
		t.Fatalf("Swift 深色外观应取浅色值：\n%s", s)
	}
}

// ---- AC-064-2 双外观对比度判定 ----

func TestNativeUI_AC_064_2_N1(t *testing.T) {
	dir := uiProject(t, map[string]string{
		"harness.json":       `{"uiFormats": ["css"]}`,
		"design/tokens.json": nativeDarkTokens,
	})
	wantPass(t, checkJSON(t, dir, "ui.04"))
}

func TestNativeUI_AC_064_2_E1(t *testing.T) {
	badDark := `{
  "color": {
    "$type": "color",
    "text": {"$value": "#000000", "$extensions": {"harness": {"dark": "#444444"}}},
    "bg": {"$value": "#ffffff", "$extensions": {"harness": {"dark": "#222222"}}}
  },
  "$extensions": {"harness": {"contrast": [{"foreground": "{color.text}", "background": "{color.bg}"}]}}
}`
	dir := uiProject(t, map[string]string{
		"harness.json":       `{"uiFormats": ["css"]}`,
		"design/tokens.json": badDark,
	})
	wantViolation(t, checkJSON(t, dir, "ui.04"), "ui.04", "深色", "4.5:1")
}

// ---- AC-064-3 原生样式扫描 ----

func TestNativeUI_AC_064_3_N1(t *testing.T) {
	dir := uiProject(t, map[string]string{
		"harness.json":            `{"uiFormats": ["swift", "xaml", "compose"]}`,
		"design/tokens.json":      nativeDarkTokens,
		"Sources/App/View.swift":  "import SwiftUI\nlet v = Text(\"ok\").foregroundColor(Color(\"ColorPrimary\")).padding(DesignTokens.spacingMd)\n",
		"src/App/MainWindow.xaml": "<Grid Background=\"{ThemeResource ColorPrimaryBrush}\" Margin=\"0\" />\n",
		"src/App/MainWindow.cs":   "public class MainWindow { public void Reset() { var m = new Thickness(0); } }\n",
		"app/src/Screen.kt":       "val c = DesignTokens.LightColors.colorPrimary\nval p = DesignTokens.Dimensions.spacingMd\n",
	})
	wantPass(t, checkJSON(t, dir, "ui"))
}

func TestNativeUI_AC_064_3_E1(t *testing.T) {
	dir := uiProject(t, map[string]string{
		"harness.json":           `{"uiFormats": ["swift"]}`,
		"design/tokens.json":     nativeDarkTokens,
		"Sources/App/View.swift": "import SwiftUI\nlet v = Text(\"x\").foregroundColor(Color(red: 1, green: 0, blue: 0))\n",
	})
	v := wantViolation(t, checkJSON(t, dir, "ui.03"), "ui.03", "Color(red: 1, green: 0, blue: 0)")
	if v.File != "Sources/App/View.swift" || v.Line != 2 {
		t.Fatalf("应指向 Sources/App/View.swift:2：%+v", v)
	}
}

func TestNativeUI_AC_064_3_E2(t *testing.T) {
	dir := uiProject(t, map[string]string{
		"harness.json":            `{"uiFormats": ["xaml"]}`,
		"design/tokens.json":      nativeDarkTokens,
		"src/App/MainWindow.xaml": "<Grid>\n  <Button Margin=\"12\" />\n</Grid>\n",
	})
	v := wantViolation(t, checkJSON(t, dir, "ui.03"), "ui.03", "12")
	if v.File != "src/App/MainWindow.xaml" || v.Line != 2 {
		t.Fatalf("应指向 src/App/MainWindow.xaml:2：%+v", v)
	}
}

func TestNativeUI_AC_064_3_E3(t *testing.T) {
	dir := uiProject(t, map[string]string{
		"harness.json":       `{"uiFormats": ["compose"]}`,
		"design/tokens.json": nativeDarkTokens,
		"app/src/Screen.kt":  "val c = Color(0xFF123456)\n",
	})
	v := wantViolation(t, checkJSON(t, dir, "ui.03"), "ui.03", "Color(0xFF123456)")
	if v.File != "app/src/Screen.kt" || v.Line != 1 {
		t.Fatalf("应指向 app/src/Screen.kt:1：%+v", v)
	}
}

func TestNativeUI_AC_064_3_E4(t *testing.T) {
	dir := uiProject(t, map[string]string{
		"harness.json":          `{"uiFormats": ["xaml"]}`,
		"design/tokens.json":    nativeDarkTokens,
		"src/App/MainWindow.cs": "public class W {\n  void F() { var t = new Thickness(12); var c = Color.FromArgb(255, 255, 0, 0); }\n}\n",
	})
	c := checkJSON(t, dir, "ui.03")
	v1 := wantViolation(t, c, "ui.03", "new Thickness(12)")
	v2 := wantViolation(t, c, "ui.03", "Color.FromArgb(255, 255, 0, 0)")
	if v1.File != "src/App/MainWindow.cs" || v1.Line != 2 || v2.Line != 2 {
		t.Fatalf("应指向 src/App/MainWindow.cs:2：%+v %+v", v1, v2)
	}
}

func TestNativeUI_AC_064_3_B1(t *testing.T) {
	dir := uiProject(t, map[string]string{
		"harness.json":            `{"uiFormats": ["xaml"]}`,
		"design/tokens.json":      nativeDarkTokens,
		"src/App/MainWindow.xaml": "<Border Background=\"{ThemeResource AccentBrush}\" Margin=\"0\" />\n",
	})
	wantPass(t, checkJSON(t, dir, "ui.03"))
}

func TestNativeUI_AC_064_3_B2(t *testing.T) {
	// 生成的 DesignTokens.kt（含 Color(0xFF...) 与 16.dp）、Tokens.xaml（含 #FF...）、DesignTokens.swift 本身不扫描。
	dir := uiProject(t, map[string]string{
		"harness.json":       `{"uiFormats": ["swift", "xaml", "compose"]}`,
		"design/tokens.json": nativeDarkTokens,
	})
	wantPass(t, checkJSON(t, dir, "ui.03"))
}
