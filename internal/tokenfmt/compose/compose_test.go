package compose

import (
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/design"
)

func TestGenerate_Compose_IF_056(t *testing.T) {
	src := `{
  "color": {
    "$type": "color",
    "primary": {"$value": "#0a84ff", "$extensions": {"harness": {"dark": "#409cff"}}},
    "overlay": {"$value": "#11223380"}
  },
  "spacing": {"$type": "dimension", "md": {"$value": "16px"}},
  "font-size": {"$type": "dimension", "body": {"$value": "1rem"}}
}`
	tk, errs := design.Parse([]byte(src))
	if errs != nil {
		t.Fatal(errs)
	}
	out, err := (Format{}).Generate(tk)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		`object LightColors {`,
		`val colorPrimary = Color(0xFF0A84FF)`,
		`object DarkColors {`,
		`val colorPrimary = Color(0xFF409CFF)`,
		`val colorOverlay = Color(0x80112233)`,
		`object Dimensions {`,
		`val spacingMd = 16.dp`,
		`val fontSizeBody = 16.sp`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("DesignTokens.kt 缺少 %s：\n%s", want, s)
		}
	}
	if strings.Count(s, `val colorOverlay = Color(0x80112233)`) != 2 {
		t.Errorf("无深色值时深色主题应取浅色值：\n%s", s)
	}
	if _, err := composeHex("bad"); err == nil {
		t.Error("非法颜色应报错")
	}
	if _, err := parseDimension("8pt"); err == nil {
		t.Error("非法单位应报错")
	}
}
