package swift

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/design"
)

func TestGenerateFiles_Swift_IF_056(t *testing.T) {
	src := `{
  "color": {
    "$type": "color",
    "primary": {"$value": "#0a84ff", "$extensions": {"harness": {"dark": "#409cff"}}},
    "fixed": {"$value": "#11223380"}
  },
  "spacing": {"$type": "dimension", "md": {"$value": "16px"}, "lg": {"$value": "1.5rem"}},
  "font-weight": {"$type": "fontWeight", "bold": {"$value": 700}}
}`
	tk, errs := design.Parse([]byte(src))
	if errs != nil {
		t.Fatal(errs)
	}
	files, err := (Format{}).GenerateFiles(tk)
	if err != nil {
		t.Fatal(err)
	}
	swiftSrc := string(files["design/DesignTokens.swift"])
	for _, want := range []string{
		`public static let colorPrimary = "ColorPrimary"`,
		`public static let spacingMd: CGFloat = 16`,
		`public static let spacingLg: CGFloat = 24`,
		`public static let fontWeightBold: CGFloat = 700`,
	} {
		if !strings.Contains(swiftSrc, want) {
			t.Errorf("DesignTokens.swift 缺少 %s：\n%s", want, swiftSrc)
		}
	}
	if _, ok := files["design/Tokens.xcassets/Contents.json"]; !ok {
		t.Fatal("缺少 Tokens.xcassets/Contents.json")
	}
	var cs colorset
	if err := json.Unmarshal(files["design/Tokens.xcassets/ColorPrimary.colorset/Contents.json"], &cs); err != nil {
		t.Fatal(err)
	}
	if len(cs.Colors) != 2 || cs.Colors[0].Color.Components.Red != "0x0A" || cs.Colors[1].Color.Components.Red != "0x40" || cs.Colors[1].Appearances[0].Value != "dark" {
		t.Fatalf("ColorPrimary colorset 应含浅色与深色外观：%+v", cs)
	}
	var fixed colorset
	if err := json.Unmarshal(files["design/Tokens.xcassets/ColorFixed.colorset/Contents.json"], &fixed); err != nil {
		t.Fatal(err)
	}
	if fixed.Colors[0].Color.Components != fixed.Colors[1].Color.Components || fixed.Colors[0].Color.Components.Alpha == "1.000" {
		t.Fatalf("无深色值时深色外观应取浅色值且保留透明度：%+v", fixed)
	}
	if _, err := hexComponents("bad"); err == nil {
		t.Error("非法颜色应报错")
	}
	if _, err := parseDimension("12pt"); err == nil {
		t.Error("不支持的单位应报错")
	}
}
