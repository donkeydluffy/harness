package swift

import (
	"bytes"
	base16 "encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/donkeydluffy/harness/internal/design"
	"github.com/donkeydluffy/harness/internal/tokenfmt/native"
	"strconv"
)

type Format struct{}

func (Format) Name() string                      { return "swift" }
func (Format) Output() string                    { return "design/DesignTokens.swift" }
func parseDimension(val string) (float64, error) { return native.Dimension(val) }

func (Format) Generate(t *design.Tokens) ([]byte, error) {
	buf := bytes.NewBufferString("// 由 harness ui build 从 design/tokens.json 生成，不要手改。\nimport CoreGraphics\n\npublic enum DesignTokens {\n")
	for _, v := range t.List {
		var declaration string
		switch v.Type {
		case "color":
			declaration = fmt.Sprintf(" = %q", native.Ident(v.Path, true))
		case "dimension", "number", "fontWeight":
			num, e := native.Numeric(v)
			if e != nil {
				return nil, e
			}
			declaration = ": CGFloat = " + num
		default:
			continue
		}
		fmt.Fprintf(buf, "    public static let %s%s\n", native.Ident(v.Path, false), declaration)
	}
	buf.WriteString("}\n")
	return buf.Bytes(), nil
}

type catalogInfo struct {
	Author  string `json:"author"`
	Version int    `json:"version"`
}
type colorset struct {
	Colors []colorEntry `json:"colors"`
	Info   catalogInfo  `json:"info"`
}
type colorEntry struct {
	Appearances []appearance `json:"appearances,omitempty"`
	Color       srgbColor    `json:"color"`
	Idiom       string       `json:"idiom"`
}
type appearance struct {
	Appearance string `json:"appearance"`
	Value      string `json:"value"`
}
type srgbColor struct {
	ColorSpace string          `json:"color-space"`
	Components colorComponents `json:"components"`
}
type colorComponents struct {
	Alpha string `json:"alpha"`
	Blue  string `json:"blue"`
	Green string `json:"green"`
	Red   string `json:"red"`
}

func hexComponents(hex string) (colorComponents, error) {
	value := hex
	var empty colorComponents
	s, e := native.ARGB(value, "")
	if e != nil {
		return empty, e
	}
	a, e := strconv.ParseUint(s[:2], 16, 8)
	if e != nil {
		return empty, fmt.Errorf("非法透明度 %q", value)
	}
	if _, e = base16.DecodeString(s[2:]); e != nil {
		return empty, fmt.Errorf("非法颜色 %q", value)
	}
	return colorComponents{fmt.Sprintf("%.3f", float64(a)/255), "0x" + s[6:], "0x" + s[4:6], "0x" + s[2:4]}, nil
}
func (f Format) GenerateFiles(t *design.Tokens) (map[string][]byte, error) {
	code, e := f.Generate(t)
	if e != nil {
		return nil, e
	}
	const base = "design/Tokens.xcassets/"
	files := map[string][]byte{f.Output(): code}
	info := catalogInfo{"harness", 1}
	add := func(folder string, data any) error {
		raw, e := json.MarshalIndent(data, "", "  ")
		if e == nil {
			files[base+folder+"Contents.json"] = append(raw, '\n')
		}
		return e
	}
	if e = add("", map[string]catalogInfo{"info": info}); e != nil {
		return nil, e
	}
	for _, v := range t.List {
		if v.Type != "color" {
			continue
		}
		set := colorset{Info: info}
		for i, raw := range []string{v.Value, v.DarkValue()} {
			values, e := hexComponents(raw)
			if e != nil {
				label := v.Path
				if i == 1 {
					label += " 深色值"
				}
				return nil, fmt.Errorf("%s：%w", label, e)
			}
			entry := colorEntry{Idiom: "universal", Color: srgbColor{"srgb", values}}
			if i == 1 {
				entry.Appearances = []appearance{{"luminosity", "dark"}}
			}
			set.Colors = append(set.Colors, entry)
		}
		if e = add(native.Ident(v.Path, true)+".colorset/", set); e != nil {
			return nil, e
		}
	}
	return files, nil
}
