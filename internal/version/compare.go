package version

import (
	"strconv"
	"strings"
)

// Compare 按主/次/修订号数值比较两个发布版本号（允许可选前缀 v），返回 -1（a < b）、0（a == b）或 +1（a > b）与 ok=true；
// 任一入参非合法 X.Y.Z 发布版本时返回 0, false（IF-089，AC-089-4）。
//
// harness:IF-089
func Compare(a, b string) (int, bool) {
	va, ok := parseRelease(a)
	if !ok {
		return 0, false
	}
	vb, ok := parseRelease(b)
	if !ok {
		return 0, false
	}
	for i := range 3 {
		if va[i] < vb[i] {
			return -1, true
		}
		if va[i] > vb[i] {
			return 1, true
		}
	}
	return 0, true
}

func parseRelease(v string) ([3]int, bool) {
	var out [3]int
	s := strings.TrimPrefix(strings.TrimSpace(v), "v")
	if !Release(s) {
		return out, false
	}
	parts := strings.Split(s, ".")
	for i := range 3 {
		n, err := strconv.Atoi(parts[i])
		if err != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
