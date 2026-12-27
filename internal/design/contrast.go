package design

import (
	"fmt"
	"math"
	"strconv"
)

// harness:IF-054
type ContrastFailure struct {
	Pair        ContrastPair
	Mode        string
	Ratio, Need float64
}

func Ratio(fg, bg string) (float64, error) {
	var levels [2]float64
	for i, color := range []string{fg, bg} {
		if len(color) != 7 || !hexValue.MatchString(color) {
			return 0, fmt.Errorf("颜色 %s 须为不透明的 #rrggbb", color)
		}
		for channel, weight := range [...]float64{.2126, .7152, .0722} {
			start := channel*2 + 1
			x, _ := strconv.ParseUint(color[start:start+2], 16, 8)
			s := float64(x) / 255
			linear := s / 12.92
			if s > .04045 {
				linear = math.Pow((s+.055)/1.055, 2.4)
			}
			levels[i] += linear * weight
		}
	}
	a, b := levels[0]+.05, levels[1]+.05
	return max(a, b) / min(a, b), nil
}
func CheckContrast(t *Tokens) []ContrastFailure {
	var failures []ContrastFailure
	for _, pair := range t.Pairs {
		a, _ := t.Get(pair.Foreground)
		b, _ := t.Get(pair.Background)
		need := 4.5
		if pair.Large {
			need = 3
		}
		modes := []string{""}
		if a.Dark != "" || b.Dark != "" {
			modes = []string{"light", "dark"}
		}
		for _, mode := range modes {
			x, y := a.Value, b.Value
			if mode == "dark" {
				x, y = a.DarkValue(), b.DarkValue()
			}
			if ratio, e := Ratio(x, y); e == nil && ratio < need {
				failures = append(failures, ContrastFailure{pair, mode, ratio, need})
			}
		}
	}
	return failures
}
