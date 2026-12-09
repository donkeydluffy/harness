// Package xaml 把设计 token 生成为 WinUI 3 ResourceDictionary design/Tokens.xaml（EXT-05，AC-064-1）。
package xaml

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/donkeydluffy/harness/internal/design"
)

// Format 是 xaml 输出格式。
type Format struct{}

func (Format) Name() string   { return "xaml" }
func (Format) Output() string { return "design/Tokens.xaml" }

// Generate 输出含 Light 与 Dark 两套 ThemeDictionaries 颜色资源及尺寸资源的 ResourceDictionary XML。
func (Format) Generate(t *design.Tokens) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("<!-- 由 harness ui build 从 design/tokens.json 生成，不要手改。 -->\n")
	b.WriteString("<ResourceDictionary\n")
	b.WriteString("    xmlns=\"http://schemas.microsoft.com/winfx/2006/xaml/presentation\"\n")
	b.WriteString("    xmlns:x=\"http://schemas.microsoft.com/winfx/2006/xaml\">\n")
	b.WriteString("  <ResourceDictionary.ThemeDictionaries>\n")
	for _, theme := range []struct {
		key  string
		dark bool
	}{{"Light", false}, {"Dark", true}} {
		fmt.Fprintf(&b, "    <ResourceDictionary x:Key=%q>\n", theme.key)
		for _, d := range t.List {
			if d.Type != "color" {
				continue
			}
			raw := d.Value
			if theme.dark {
				raw = d.DarkValue()
			}
			hex, err := xamlHex(raw)
			if err != nil {
				return nil, fmt.Errorf("%s：%w", d.Path, err)
			}
			name := pascalIdent(d.Path)
			fmt.Fprintf(&b, "      <Color x:Key=%q>%s</Color>\n", name, hex)
			fmt.Fprintf(&b, "      <SolidColorBrush x:Key=\"%sBrush\" Color=\"{StaticResource %s}\" />\n", name, name)
		}
		b.WriteString("    </ResourceDictionary>\n")
	}
	b.WriteString("  </ResourceDictionary.ThemeDictionaries>\n")
	for _, d := range t.List {
		switch d.Type {
		case "dimension":
			v, err := parseDimension(d.Value)
			if err != nil {
				return nil, fmt.Errorf("%s：%w", d.Path, err)
			}
			fmt.Fprintf(&b, "  <x:Double x:Key=%q>%s</x:Double>\n", pascalIdent(d.Path), strconv.FormatFloat(v, 'f', -1, 64))
		case "number", "fontWeight":
			fmt.Fprintf(&b, "  <x:Double x:Key=%q>%s</x:Double>\n", pascalIdent(d.Path), d.Value)
		}
	}
	b.WriteString("</ResourceDictionary>\n")
	return b.Bytes(), nil
}

// xamlHex 把 #rrggbb 或 #rrggbbaa 转为 XAML 的 #AARRGGBB。
func xamlHex(hex string) (string, error) {
	if !strings.HasPrefix(hex, "#") || (len(hex) != 7 && len(hex) != 9) {
		return "", fmt.Errorf("颜色 %q 须为 #rrggbb 或 #rrggbbaa", hex)
	}
	u := strings.ToUpper(hex[1:])
	if len(u) == 6 {
		return "#FF" + u, nil
	}
	return "#" + u[6:8] + u[0:6], nil
}

func parseDimension(val string) (float64, error) {
	switch {
	case strings.HasSuffix(val, "px"):
		return strconv.ParseFloat(strings.TrimSuffix(val, "px"), 64)
	case strings.HasSuffix(val, "rem"):
		n, err := strconv.ParseFloat(strings.TrimSuffix(val, "rem"), 64)
		return n * 16, err
	case strings.HasSuffix(val, "em"):
		n, err := strconv.ParseFloat(strings.TrimSuffix(val, "em"), 64)
		return n * 16, err
	default:
		return 0, fmt.Errorf("不支持的尺寸值 %q", val)
	}
}

func pascalIdent(path string) string {
	var b strings.Builder
	for _, p := range strings.FieldsFunc(path, func(r rune) bool { return r == '.' || r == '-' || r == '_' }) {
		if p == "" {
			continue
		}
		rs := []rune(p)
		rs[0] = unicode.ToUpper(rs[0])
		b.WriteString(string(rs))
	}
	return b.String()
}
