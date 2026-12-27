package native

import (
	"fmt"
	"github.com/donkeydluffy/harness/internal/design"
	"strconv"
	"strings"
	"unicode"
)

func Ident(path string, pascal bool) string {
	var result strings.Builder
	first := true
	for _, ch := range path {
		if ch == '.' || ch == '_' || ch == '-' {
			first = true
			continue
		}
		if first {
			if pascal || result.Len() > 0 {
				ch = unicode.ToUpper(ch)
			} else {
				ch = unicode.ToLower(ch)
			}
			first = false
		}
		result.WriteRune(ch)
	}
	return result.String()
}
func Dimension(value string) (float64, error) {
	for _, unit := range []string{"px", "rem", "em"} {
		if num, ok := strings.CutSuffix(value, unit); ok {
			v, e := strconv.ParseFloat(num, 64)
			if unit != "px" {
				v *= 16
			}
			return v, e
		}
	}
	return 0, fmt.Errorf("不支持的尺寸值 %q", value)
}
func Numeric(d design.DesignToken) (string, error) {
	if d.Type != "dimension" {
		return d.Value, nil
	}
	n, e := Dimension(d.Value)
	if e != nil {
		return "", fmt.Errorf("%s：%w", d.Path, e)
	}
	return strconv.FormatFloat(n, 'f', -1, 64), nil
}
func ARGB(raw, prefix string) (string, error) {
	s, ok := strings.CutPrefix(raw, "#")
	if !ok || len(s) != 6 && len(s) != 8 {
		return "", fmt.Errorf("颜色 %q 须为 #rrggbb 或 #rrggbbaa", raw)
	}
	if len(s) == 6 {
		s += "ff"
	}
	return prefix + strings.ToUpper(s[6:]+s[:6]), nil
}
func Colors(t *design.Tokens, dark bool, format func(string) (string, error), emit func(string, string)) error {
	for _, v := range t.List {
		if v.Type != "color" {
			continue
		}
		value := v.Value
		if dark {
			value = v.DarkValue()
		}
		argb, e := format(value)
		if e != nil {
			return fmt.Errorf("%s：%w", v.Path, e)
		}
		emit(v.Path, argb)
	}
	return nil
}
