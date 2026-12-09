package design

import (
	"strings"
	"testing"
)

const sample = `{
  "color": {
    "$type": "color",
    "black": {"$value": "#000"},
    "white": {"$value": {"colorSpace": "srgb", "components": [1, 1, 1]}},
    "primary": {"$value": "#0A84FF"},
    "text": {"$value": "{color.black}"},
    "overlay": {"$value": "#00000080"}
  },
  "spacing": {"$type": "dimension", "2": {"$value": "8px"}, "4": {"$value": {"value": 1, "unit": "rem"}}},
  "font": {
    "family": {"$type": "fontFamily", "$value": ["Inter", "Helvetica Neue", "sans-serif"]},
    "weight": {"$type": "fontWeight", "$value": 600}
  },
  "shadow": {"$type": "shadow", "card": {"$value": {"color": "{color.overlay}", "offsetX": "0", "offsetY": "1px", "blur": "{spacing.2}"}}},
  "$extensions": {"harness": {"contrast": [{"foreground": "{color.text}", "background": "{color.white}", "large": true}]}}
}`

func TestParse_IF_053(t *testing.T) {
	tk, errs := Parse([]byte(sample))
	if errs != nil {
		t.Fatalf("errs = %v", errs)
	}
	want := map[string]string{
		"color.black":   "#000000",
		"color.white":   "#ffffff",
		"color.primary": "#0a84ff",
		"color.text":    "#000000",
		"color.overlay": "#00000080",
		"spacing.2":     "8px",
		"spacing.4":     "1rem",
		"font.family":   `Inter, "Helvetica Neue", sans-serif`,
		"font.weight":   "600",
		"shadow.card":   "0 1px 8px #00000080",
	}
	if len(tk.List) != len(want) {
		t.Fatalf("got %d tokens: %v", len(tk.List), tk.List)
	}
	for i, d := range tk.List {
		if i > 0 && tk.List[i-1].Path >= d.Path {
			t.Errorf("List 未按 Path 排序：%s 在 %s 之后", d.Path, tk.List[i-1].Path)
		}
		if want[d.Path] != d.Value {
			t.Errorf("%s = %q, want %q", d.Path, d.Value, want[d.Path])
		}
	}
	if d, _ := tk.Get("color.text"); d.Type != "color" {
		t.Errorf("color.text 的类型 = %q，应从组继承 color", d.Type)
	}
	if len(tk.Pairs) != 1 || tk.Pairs[0] != (ContrastPair{Foreground: "color.text", Background: "color.white", Large: true}) {
		t.Errorf("Pairs = %v", tk.Pairs)
	}
}

func TestParse_IF_053_Errors(t *testing.T) {
	cases := []struct{ name, src, path, msg string }{
		{"json", `[`, TokenFile, "JSON"},
		{"无 $value", `{"color": {"$type": "color", "a": {"$description": "x"}}}`, "color.a", "缺少 $value"},
		{"无 $type", `{"a": {"$value": "#fff"}}`, "a", "缺少 $type"},
		{"不支持的类型", `{"a": {"$type": "gradient", "$value": []}}`, "a", "不受支持"},
		{"别名不存在", `{"color": {"$type": "color", "a": {"$value": "{color.missing}"}}}`, "color.a", "{color.missing} 引用的 token 不存在"},
		{"别名成环", `{"color": {"$type": "color", "a": {"$value": "{color.b}"}, "b": {"$value": "{color.a}"}}}`, "color.a", "成环"},
		{"别名类型", `{"a": {"$type": "dimension", "$value": "4px"}, "b": {"$type": "color", "$value": "{a}"}}`, "b", "类型为 dimension"},
		{"颜色", `{"a": {"$type": "color", "$value": "red"}}`, "a", "十六进制"},
		{"尺寸", `{"a": {"$type": "dimension", "$value": "4pt"}}`, "a", "px、rem、em"},
		{"对比度不存在", `{"a": {"$type": "color", "$value": "#fff"}, "$extensions": {"harness": {"contrast": [{"foreground": "{a}", "background": "{b}"}]}}}`, "$extensions.harness.contrast[0]", "{b} 不存在"},
		{"对比度非颜色", `{"a": {"$type": "color", "$value": "#fff"}, "d": {"$type": "dimension", "$value": "1px"}, "$extensions": {"harness": {"contrast": [{"foreground": "{a}", "background": "{d}"}]}}}`, "$extensions.harness.contrast[0]", "不是颜色"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tk, errs := Parse([]byte(c.src))
			if tk != nil {
				t.Fatalf("有错误时 Tokens 应为 nil")
			}
			for _, e := range errs {
				if e.Path == c.path && strings.Contains(e.Msg, c.msg) {
					return
				}
			}
			t.Errorf("errs = %v, want %s：…%s…", errs, c.path, c.msg)
		})
	}
}

func TestParse_IF_053_AllErrors(t *testing.T) {
	_, errs := Parse([]byte(`{"b": {"$value": "#fff"}, "a": {"$type": "color", "$value": "{x}"}}`))
	if len(errs) != 2 || errs[0].Path != "a" || errs[1].Path != "b" {
		t.Errorf("应按路径返回全部错误：%v", errs)
	}
}

func TestParse_DarkAndContrast_IF_054(t *testing.T) {
	src := `{
  "color": {
    "$type": "color",
    "ink": {"$value": "#111111", "$extensions": {"harness": {"dark": "#eeeeee"}}},
    "bg": {"$value": "#ffffff", "$extensions": {"harness": {"dark": "#111111"}}},
    "accentDark": {"$value": "#409cff"},
    "primary": {"$value": "#0a84ff", "$extensions": {"harness": {"dark": "{color.accentDark}"}}},
    "text": {"$value": "{color.ink}"},
    "fixed": {"$value": "#222222"}
  },
  "$extensions": {"harness": {"contrast": [
    {"foreground": "{color.text}", "background": "{color.bg}"},
    {"foreground": "{color.fixed}", "background": "{color.bg}"}
  ]}}
}`
	tk, errs := Parse([]byte(src))
	if errs != nil {
		t.Fatalf("errs = %v", errs)
	}
	if d, _ := tk.Get("color.primary"); d.Dark != "#409cff" || d.DarkValue() != "#409cff" {
		t.Errorf("别名深色值 = %+v", d)
	}
	if d, _ := tk.Get("color.text"); d.Dark != "#eeeeee" {
		t.Errorf("别名应继承目标深色值 = %+v", d)
	}
	if d, _ := tk.Get("color.fixed"); d.Dark != "" || d.DarkValue() != "#222222" {
		t.Errorf("无深色值应回落浅色值 = %+v", d)
	}
	fails := CheckContrast(tk)
	if len(fails) != 1 || fails[0].Pair.Foreground != "color.fixed" || fails[0].Mode != "dark" {
		t.Fatalf("应仅报告 color.fixed/color.bg 深色失败：%+v", fails)
	}
	// 无深色值的组合 Mode 为空。
	tk2, errs := Parse([]byte(`{"color":{"$type":"color","a":{"$value":"#777777"},"b":{"$value":"#ffffff"}},"$extensions":{"harness":{"contrast":[{"foreground":"{color.a}","background":"{color.b}"}]}}}`))
	if errs != nil {
		t.Fatal(errs)
	}
	if f2 := CheckContrast(tk2); len(f2) != 1 || f2[0].Mode != "" {
		t.Fatalf("无深色值组合 Mode 应为空：%+v", f2)
	}
}

func TestParse_DarkErrors(t *testing.T) {
	cases := []struct{ name, src, msg string }{
		{"非颜色", `{"s": {"$type": "dimension", "$value": "8px", "$extensions": {"harness": {"dark": "12px"}}}}`, "只有颜色"},
		{"别名不存在", `{"c": {"$type": "color", "$value": "#fff", "$extensions": {"harness": {"dark": "{missing}"}}}}`, "不存在"},
		{"非法颜色", `{"c": {"$type": "color", "$value": "#fff", "$extensions": {"harness": {"dark": "nope"}}}}`, "十六进制"},
		{"深色透明对比度", `{"color":{"$type":"color","a":{"$value":"#000000","$extensions":{"harness":{"dark":"#ffffff80"}}},"b":{"$value":"#ffffff"}},"$extensions":{"harness":{"contrast":[{"foreground":"{color.a}","background":"{color.b}"}]}}}`, "深色值"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if tk, errs := Parse([]byte(c.src)); tk != nil || len(errs) == 0 || !strings.Contains(errs[0].Msg, c.msg) {
				t.Fatalf("want %q error, got tk=%v errs=%v", c.msg, tk, errs)
			}
		})
	}
}
