package design

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var hexRe = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

// color 接受十六进制字符串与 colorSpace 为 srgb 的 DTCG 颜色对象，输出小写十六进制。
func color(v any) (string, error) {
	switch c := v.(type) {
	case string:
		if !hexRe.MatchString(c) {
			return "", fmt.Errorf("颜色 %q 不是十六进制颜色", c)
		}
		h := strings.ToLower(c[1:])
		if len(h) <= 4 {
			var b strings.Builder
			for _, r := range h {
				b.WriteRune(r)
				b.WriteRune(r)
			}
			h = b.String()
		}
		return "#" + h[:6] + alphaSuffix(h), nil
	case map[string]any:
		if cs, _ := c["colorSpace"].(string); cs != "srgb" {
			return "", fmt.Errorf("颜色对象的 colorSpace 须为 srgb")
		}
		comps, _ := c["components"].([]any)
		if len(comps) != 3 {
			return "", fmt.Errorf("颜色对象的 components 须为 3 个 0~1 的数")
		}
		out := "#"
		for _, x := range comps {
			f, ok := num(x)
			if !ok || f < 0 || f > 1 {
				return "", fmt.Errorf("颜色对象的 components 须为 3 个 0~1 的数")
			}
			out += fmt.Sprintf("%02x", int(math.Round(f*255)))
		}
		if a, ok := c["alpha"]; ok {
			f, ok := num(a)
			if !ok || f < 0 || f > 1 {
				return "", fmt.Errorf("颜色对象的 alpha 须为 0~1 的数")
			}
			if f < 1 {
				out += fmt.Sprintf("%02x", int(math.Round(f*255)))
			}
		}
		return out, nil
	}
	return "", fmt.Errorf("颜色须为十六进制字符串或颜色对象")
}

// alphaSuffix 返回 8 位十六进制中不为 ff 的透明度部分。
func alphaSuffix(h string) string {
	if len(h) == 8 && h[6:] != "ff" {
		return h[6:]
	}
	return ""
}

func num(v any) (float64, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	f, err := n.Float64()
	return f, err == nil
}

var dimRe = regexp.MustCompile(`^(-?\d+(?:\.\d+)?)(px|rem|em)$`)

// dimension 接受 "16px" 字符串与 {"value": 16, "unit": "px"} 对象，单位限 px、rem、em。
func dimension(v any) (string, error) {
	switch d := v.(type) {
	case string:
		if d == "0" || dimRe.MatchString(d) {
			return d, nil
		}
	case map[string]any:
		f, ok := num(d["value"])
		unit, _ := d["unit"].(string)
		if ok && (unit == "px" || unit == "rem" || unit == "em") {
			return strconv.FormatFloat(f, 'f', -1, 64) + unit, nil
		}
	}
	return "", fmt.Errorf("尺寸须为带 px、rem、em 单位的数值")
}

func fontFamily(v any) (string, error) {
	var names []string
	switch f := v.(type) {
	case string:
		names = []string{f}
	case []any:
		for _, x := range f {
			s, ok := x.(string)
			if !ok {
				return "", fmt.Errorf("字体族须为字符串或字符串数组")
			}
			names = append(names, s)
		}
	}
	if len(names) == 0 {
		return "", fmt.Errorf("字体族须为字符串或字符串数组")
	}
	for i, n := range names {
		if strings.ContainsAny(n, " ") {
			names[i] = `"` + n + `"`
		}
	}
	return strings.Join(names, ", "), nil
}

func number(v any, keyword bool) (string, error) {
	if n, ok := v.(json.Number); ok {
		return n.String(), nil
	}
	if s, ok := v.(string); ok && keyword && s != "" {
		return s, nil
	}
	return "", fmt.Errorf("值须为数字")
}
