package css

import (
	"testing"

	"github.com/donkeydluffy/harness/internal/design"
)

func TestGenerate_IF_056(t *testing.T) {
	tk, errs := design.Parse([]byte(`{"color": {"$type": "color", "primary": {"$value": "#0A84FF"}, "link": {"$value": "{color.primary}"}},
	"spacing": {"$type": "dimension", "2": {"$value": "8px"}}}`))
	if errs != nil {
		t.Fatal(errs)
	}
	got, err := Format{}.Generate(tk)
	want := "/* 由 harness ui build 从 design/tokens.json 生成，不要手改。 */\n:root {\n" +
		"  --color-link: #0a84ff;\n  --color-primary: #0a84ff;\n  --spacing-2: 8px;\n}\n"
	if err != nil || string(got) != want {
		t.Errorf("Generate = %q, %v\nwant %q", got, err, want)
	}
}
