package swift

import (
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var swiftExportRe = regexp.MustCompile(`^(?:public|open)\s+(?:(?:final|indirect|static|class|override|mutating|nonmutating|nonisolated|distributed)\s+)*(func|protocol|struct|class|enum|actor|typealias|let|var)\s+([A-Za-z_]\w*)\b`)

// Exports 提取 Swift 源文件中的顶层 public/open 声明及其上方锚点（IF-064）。
func (Lang) Exports(_ string, src []byte) []spec.Export {
	lines := strings.Split(string(src), "\n")
	var out []spec.Export
	for i, raw := range lines {
		if strings.HasPrefix(raw, " ") || strings.HasPrefix(raw, "\t") {
			continue
		}
		m := swiftExportRe.FindStringSubmatch(strings.TrimSpace(raw))
		if m == nil {
			continue
		}
		anc := ""
		for j := i - 1; j >= 0; j-- {
			prev := strings.TrimSpace(lines[j])
			if prev == "" || strings.HasPrefix(prev, "@") {
				continue
			}
			if am := anchorRe.FindStringSubmatch(prev); am != nil {
				anc = am[1]
				break
			}
			if strings.HasPrefix(prev, "//") {
				continue
			}
			break
		}
		out = append(out, spec.Export{
			Name:   m[2],
			Kind:   m[1],
			Line:   i + 1,
			Anchor: anc,
		})
	}
	return out
}
