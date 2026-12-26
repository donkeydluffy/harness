package version

import (
	"slices"
	"strconv"
	"strings"
)

// harness:IF-089
func Compare(a, b string) (int, bool) {
	var nums [2][3]int
	for i, s := range []string{a, b} {
		s = strings.TrimPrefix(strings.TrimSpace(s), "v")
		if !Release(s) {
			return 0, false
		}
		for j, part := range strings.Split(s, ".") {
			value, e := strconv.Atoi(part)
			if e != nil {
				return 0, false
			}
			nums[i][j] = value
		}
	}
	return slices.Compare(nums[0][:], nums[1][:]), true
}
