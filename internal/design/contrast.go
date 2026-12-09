package design

import (
	"fmt"
	"math"
	"strconv"
)

// ContrastFailure 是不满足 WCAG 2.2 AA 的对比度组合。
// harness:IF-054
type ContrastFailure struct {
	Pair        ContrastPair
	Mode        string  // ""（均无深色值）、"light"（浅色）、"dark"（深色）
	Ratio, Need float64 // 实际对比度与要求（4.5 或 3）
}

// Ratio 返回两个不透明 sRGB 颜色的 WCAG 2.2 对比度。
func Ratio(fg, bg string) (float64, error) {
	l1, err := luminance(fg)
	if err != nil {
		return 0, err
	}
	l2, err := luminance(bg)
	if err != nil {
		return 0, err
	}
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05), nil
}

// CheckContrast 返回 t.Pairs 中不满足 AA 的组合，按声明顺序；任一 token 有深色值时分别按浅色与深色判定（AC-015-3、AC-064-2）。
func CheckContrast(t *Tokens) []ContrastFailure {
	var out []ContrastFailure
	check := func(p ContrastPair, fg, bg, mode string) {
		r, err := Ratio(fg, bg)
		if err != nil { // Parse 已保证组合中的颜色存在且不透明
			return
		}
		need := 4.5
		if p.Large {
			need = 3
		}
		if r < need {
			out = append(out, ContrastFailure{Pair: p, Mode: mode, Ratio: r, Need: need})
		}
	}
	for _, p := range t.Pairs {
		fg, _ := t.Get(p.Foreground)
		bg, _ := t.Get(p.Background)
		if fg.Dark == "" && bg.Dark == "" {
			check(p, fg.Value, bg.Value, "")
			continue
		}
		check(p, fg.Value, bg.Value, "light")
		check(p, fg.DarkValue(), bg.DarkValue(), "dark")
	}
	return out
}

// luminance 按 WCAG 2.2 计算 #rrggbb 颜色的相对亮度；带透明度的颜色返回错误。
func luminance(hex string) (float64, error) {
	if len(hex) != 7 || hex[0] != '#' {
		return 0, fmt.Errorf("颜色 %s 须为不透明的 #rrggbb", hex)
	}
	var l float64
	for i, w := range []float64{0.2126, 0.7152, 0.0722} {
		n, err := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		if err != nil {
			return 0, fmt.Errorf("颜色 %s 须为不透明的 #rrggbb", hex)
		}
		c := float64(n) / 255
		if c <= 0.04045 {
			c /= 12.92
		} else {
			c = math.Pow((c+0.055)/1.055, 2.4)
		}
		l += w * c
	}
	return l, nil
}
