// Package swift 把设计 token 生成为 Swift 资源目录（design/Tokens.xcassets）与尺寸常量文件 design/DesignTokens.swift（EXT-05，AC-064-1）。
package swift

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/donkeydluffy/harness/internal/design"
)

// Format 是 swift 输出格式，实现 tokenfmt.TokenFormat 与 tokenfmt.MultiFormat。
type Format struct{}

func (Format) Name() string   { return "swift" }
func (Format) Output() string { return "design/DesignTokens.swift" }

const catalogRoot = "design/Tokens.xcassets"

// Generate 生成 Swift 常量文件（颜色资源名与尺寸/数值常量）。
func (Format) Generate(t *design.Tokens) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("// 由 harness ui build 从 design/tokens.json 生成，不要手改。\nimport CoreGraphics\n\npublic enum DesignTokens {\n")
	for _, d := range t.List {
		switch d.Type {
		case "color":
			fmt.Fprintf(&b, "    public static let %s = %q\n", camelIdent(d.Path), pascalIdent(d.Path))
		case "dimension":
			v, err := parseDimension(d.Value)
			if err != nil {
				return nil, fmt.Errorf("%s：%w", d.Path, err)
			}
			fmt.Fprintf(&b, "    public static let %s: CGFloat = %s\n", camelIdent(d.Path), formatNum(v))
		case "number", "fontWeight":
			fmt.Fprintf(&b, "    public static let %s: CGFloat = %s\n", camelIdent(d.Path), d.Value)
		}
	}
	b.WriteString("}\n")
	return b.Bytes(), nil
}

// GenerateFiles 生成 Swift 常量文件与完整的 Assets Catalog（每个颜色一个带浅色/深色外观的 .colorset）。
func (f Format) GenerateFiles(t *design.Tokens) (map[string][]byte, error) {
	swiftSrc, err := f.Generate(t)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{
		f.Output():                     swiftSrc,
		catalogRoot + "/Contents.json": []byte("{\n  \"info\": {\n    \"author\": \"harness\",\n    \"version\": 1\n  }\n}\n"),
	}
	for _, d := range t.List {
		if d.Type != "color" {
			continue
		}
		light, err := hexComponents(d.Value)
		if err != nil {
			return nil, fmt.Errorf("%s：%w", d.Path, err)
		}
		dark, err := hexComponents(d.DarkValue())
		if err != nil {
			return nil, fmt.Errorf("%s 深色值：%w", d.Path, err)
		}
		cs := colorset{
			Colors: []colorEntry{
				{Color: srgbColor{ColorSpace: "srgb", Components: light}, Idiom: "universal"},
				{
					Appearances: []appearance{{Appearance: "luminosity", Value: "dark"}},
					Color:       srgbColor{ColorSpace: "srgb", Components: dark},
					Idiom:       "universal",
				},
			},
			Info: catalogInfo{Author: "harness", Version: 1},
		}
		b, err := json.MarshalIndent(cs, "", "  ")
		if err != nil {
			return nil, err
		}
		out[catalogRoot+"/"+pascalIdent(d.Path)+".colorset/Contents.json"] = append(b, '\n')
	}
	return out, nil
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

type catalogInfo struct {
	Author  string `json:"author"`
	Version int    `json:"version"`
}

func hexComponents(hex string) (colorComponents, error) {
	if !strings.HasPrefix(hex, "#") || (len(hex) != 7 && len(hex) != 9) {
		return colorComponents{}, fmt.Errorf("颜色 %q 须为 #rrggbb 或 #rrggbbaa", hex)
	}
	u := strings.ToUpper(hex[1:])
	alpha := "1.000"
	if len(u) == 8 {
		a, err := strconv.ParseUint(u[6:8], 16, 8)
		if err != nil {
			return colorComponents{}, fmt.Errorf("非法透明度 %q", hex)
		}
		alpha = fmt.Sprintf("%.3f", float64(a)/255)
	}
	for _, pair := range []string{u[0:2], u[2:4], u[4:6]} {
		if _, err := strconv.ParseUint(pair, 16, 8); err != nil {
			return colorComponents{}, fmt.Errorf("非法颜色 %q", hex)
		}
	}
	return colorComponents{
		Alpha: alpha,
		Red:   "0x" + u[0:2],
		Green: "0x" + u[2:4],
		Blue:  "0x" + u[4:6],
	}, nil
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

func formatNum(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func splitParts(path string) []string {
	return strings.FieldsFunc(path, func(r rune) bool { return r == '.' || r == '-' || r == '_' })
}

func pascalIdent(path string) string {
	var b strings.Builder
	for _, p := range splitParts(path) {
		if p == "" {
			continue
		}
		rs := []rune(p)
		rs[0] = unicode.ToUpper(rs[0])
		b.WriteString(string(rs))
	}
	return b.String()
}

func camelIdent(path string) string {
	var b strings.Builder
	for i, p := range splitParts(path) {
		if p == "" {
			continue
		}
		rs := []rune(p)
		if i == 0 {
			rs[0] = unicode.ToLower(rs[0])
		} else {
			rs[0] = unicode.ToUpper(rs[0])
		}
		b.WriteString(string(rs))
	}
	return b.String()
}
