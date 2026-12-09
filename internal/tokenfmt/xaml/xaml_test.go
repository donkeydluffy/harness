package xaml

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/design"
)

func TestGenerate_XAML_IF_056(t *testing.T) {
	src := `{
  "color": {
    "$type": "color",
    "primary": {"$value": "#0a84ff", "$extensions": {"harness": {"dark": "#409cff"}}},
    "overlay": {"$value": "#11223380"}
  },
  "spacing": {"$type": "dimension", "md": {"$value": "16px"}, "lg": {"$value": "2rem"}},
  "font-weight": {"$type": "fontWeight", "bold": {"$value": 700}}
}`
	tk, errs := design.Parse([]byte(src))
	if errs != nil {
		t.Fatal(errs)
	}
	out, err := (Format{}).Generate(tk)
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := xml.Unmarshal(out, &doc); err != nil {
		t.Fatalf("输出应为合法 XML：%v\n%s", err, out)
	}
	s := string(out)
	for _, want := range []string{
		`<ResourceDictionary x:Key="Light">`,
		`<Color x:Key="ColorPrimary">#FF0A84FF</Color>`,
		`<SolidColorBrush x:Key="ColorPrimaryBrush" Color="{StaticResource ColorPrimary}" />`,
		`<ResourceDictionary x:Key="Dark">`,
		`<Color x:Key="ColorPrimary">#FF409CFF</Color>`,
		`<Color x:Key="ColorOverlay">#80112233</Color>`,
		`<x:Double x:Key="SpacingMd">16</x:Double>`,
		`<x:Double x:Key="SpacingLg">32</x:Double>`,
		`<x:Double x:Key="FontWeightBold">700</x:Double>`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("Tokens.xaml 缺少 %s：\n%s", want, s)
		}
	}
	// 无深色值的 ColorOverlay 在 Light 与 Dark 中各出现一次且值相同。
	if strings.Count(s, `<Color x:Key="ColorOverlay">#80112233</Color>`) != 2 {
		t.Errorf("ColorOverlay 应在 Light 与 Dark 中取同一颜色：\n%s", s)
	}
	if _, err := xamlHex("bad"); err == nil {
		t.Error("非法颜色应报错")
	}
	if _, err := parseDimension("4pt"); err == nil {
		t.Error("非法单位应报错")
	}
}
