package typescript

import (
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var (
	tsExportRe       = regexp.MustCompile(`^export\s+(?:default\s+)?(?:declare\s+)?(?:abstract\s+)?(?:async\s+)?(function|class|interface|type|enum|const|let|var)\s+([A-Za-z_$][\w$]*)\b`)
	tsExportAnchorRe = regexp.MustCompile(`^//\s*harness:(IF-\d+)\s*$`)
)

// Exports 提取 TypeScript/JavaScript 源文件中的顶层 export 声明及其上方锚点（IF-064）。
func (Lang) Exports(_ string, src []byte) []spec.Export {
	lines := strings.Split(string(src), "\n")
	var out []spec.Export
	for i, raw := range lines {
		if strings.HasPrefix(raw, " ") || strings.HasPrefix(raw, "\t") {
			continue
		}
		m := tsExportRe.FindStringSubmatch(strings.TrimSpace(raw))
		if m == nil {
			continue
		}
		anc := ""
		for j := i - 1; j >= 0; j-- {
			prev := strings.TrimSpace(lines[j])
			if prev == "" {
				continue
			}
			if am := tsExportAnchorRe.FindStringSubmatch(prev); am != nil {
				anc = am[1]
				break
			}
			if strings.HasPrefix(prev, "//") || strings.HasPrefix(prev, "@") {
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
