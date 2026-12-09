// Package compose 把设计 token 生成为 Jetpack Compose Kotlin 常量文件 design/DesignTokens.kt（EXT-05，AC-064-1）。
package compose

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/donkeydluffy/harness/internal/design"
)

// Format 是 compose 输出格式。
type Format struct{}

func (Format) Name() string   { return "compose" }
func (Format) Output() string { return "design/DesignTokens.kt" }

// Generate 输出含 LightColors、DarkColors 与 Dimensions 的 Kotlin 文件。
func (Format) Generate(t *design.Tokens) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("// 由 harness ui build 从 design/tokens.json 生成，不要手改。\n")
	b.WriteString("package design\n\n")
	b.WriteString("import androidx.compose.ui.graphics.Color\n")
	b.WriteString("import androidx.compose.ui.unit.dp\n")
	b.WriteString("import androidx.compose.ui.unit.sp\n\n")
	b.WriteString("object DesignTokens {\n")
	for _, section := range []struct {
		name string
		dark bool
	}{{"LightColors", false}, {"DarkColors", true}} {
		fmt.Fprintf(&b, "    object %s {\n", section.name)
		for _, d := range t.List {
			if d.Type != "color" {
				continue
			}
			raw := d.Value
			if section.dark {
				raw = d.DarkValue()
			}
			hex, err := composeHex(raw)
			if err != nil {
				return nil, fmt.Errorf("%s：%w", d.Path, err)
			}
			fmt.Fprintf(&b, "        val %s = Color(%s)\n", camelIdent(d.Path), hex)
		}
		b.WriteString("    }\n")
	}
	b.WriteString("    object Dimensions {\n")
	for _, d := range t.List {
		if d.Type != "dimension" {
			continue
		}
		v, err := parseDimension(d.Value)
		if err != nil {
			return nil, fmt.Errorf("%s：%w", d.Path, err)
		}
		unit := "dp"
		low := strings.ToLower(d.Path)
		if strings.HasPrefix(low, "font-size.") || strings.HasPrefix(low, "fontsize.") || strings.HasPrefix(low, "font.size.") {
			unit = "sp"
		}
		fmt.Fprintf(&b, "        val %s = %s.%s\n", camelIdent(d.Path), strconv.FormatFloat(v, 'f', -1, 64), unit)
	}
	b.WriteString("    }\n")
	b.WriteString("}\n")
	return b.Bytes(), nil
}

// composeHex 把 #rrggbb 或 #rrggbbaa 转为 Compose 的 0xAARRGGBB。
func composeHex(hex string) (string, error) {
	if !strings.HasPrefix(hex, "#") || (len(hex) != 7 && len(hex) != 9) {
		return "", fmt.Errorf("颜色 %q 须为 #rrggbb 或 #rrggbbaa", hex)
	}
	u := strings.ToUpper(hex[1:])
	if len(u) == 6 {
		return "0xFF" + u, nil
	}
	return "0x" + u[6:8] + u[0:6], nil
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

func camelIdent(path string) string {
	var b strings.Builder
	for i, p := range strings.FieldsFunc(path, func(r rune) bool { return r == '.' || r == '-' || r == '_' }) {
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
