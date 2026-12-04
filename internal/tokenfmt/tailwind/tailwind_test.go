package tailwind

import (
	"testing"

	"github.com/donkeydluffy/harness/internal/design"
)

func parse(t *testing.T, src string) *design.Tokens {
	t.Helper()
	tk, errs := design.Parse([]byte(src))
	if errs != nil {
		t.Fatal(errs)
	}
	return tk
}

func TestGenerate_IF_056(t *testing.T) {
	tk := parse(t, `{"color": {"$type": "color", "primary": {"$value": "#0a84ff"}, "text": {"muted": {"$value": "{color.primary}"}}},
	"spacing": {"$type": "dimension", "2": {"$value": "8px"}},
	"radius": {"$type": "dimension", "md": {"$value": "6px"}},
	"size": {"$type": "dimension", "icon": {"$value": "24px"}},
	"opacity": {"$type": "number", "half": {"$value": 0.5}}}`)
	got, err := Format{}.Generate(tk)
	want := `// 由 harness ui build 从 design/tokens.json 生成，不要手改。
module.exports = {
  "borderRadius": {
    "md": "6px"
  },
  "colors": {
    "primary": "#0a84ff",
    "text": {
      "muted": "#0a84ff"
    }
  },
  "spacing": {
    "2": "8px"
  }
};
`
	if err != nil || string(got) != want {
		t.Errorf("Generate = %s, %v\nwant %s", got, err, want)
	}
}

func TestGenerate_IF_056_Conflict(t *testing.T) {
	tk := parse(t, `{"color": {"$type": "color", "a": {"$value": "#000"}}, "brand": {"$type": "color", "a": {"$value": "#fff"}}}`)
	if _, err := (Format{}).Generate(tk); err == nil {
		t.Error("color.a 与 brand.a 都映射到 colors.a，应报冲突")
	}
	tk = parse(t, `{"color": {"$type": "color", "a": {"$value": "#000"}}, "brand": {"$type": "color", "a": {"b": {"$value": "#fff"}}}}`)
	if _, err := (Format{}).Generate(tk); err == nil {
		t.Error("colors.a 既是值又是对象，应报冲突")
	}
}
