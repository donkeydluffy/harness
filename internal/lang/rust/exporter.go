package rust

import (
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var (
	rustExportRe       = regexp.MustCompile(`^pub\s+(?:async\s+|unsafe\s+|const\s+|extern\s+(?:"[^"]*"\s+)?)*(fn|struct|enum|trait|type|const|static)\s+([A-Za-z_]\w*)\b`)
	rustExportAnchorRe = regexp.MustCompile(`^///?\s*harness:(IF-\d+)\s*$`)
)

// Exports 提取 Rust 源文件中的顶层公开导出（pub，不含 pub(crate)/pub(super)）及其上方锚点（IF-064）。
func (Lang) Exports(_ string, src []byte) []spec.Export {
	lines := strings.Split(string(src), "\n")
	var out []spec.Export
	for i, raw := range lines {
		// 仅检查顶层声明（无前导缩进），避免匹配 impl 块或内部模块中的条目。
		if strings.HasPrefix(raw, " ") || strings.HasPrefix(raw, "\t") {
			continue
		}
		trimmed := strings.TrimSpace(raw)
		m := rustExportRe.FindStringSubmatch(trimmed)
		if m == nil {
			continue
		}
		anc := ""
		for j := i - 1; j >= 0; j-- {
			prev := strings.TrimSpace(lines[j])
			if prev == "" || strings.HasPrefix(prev, "#[") {
				continue
			}
			if am := rustExportAnchorRe.FindStringSubmatch(prev); am != nil {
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
