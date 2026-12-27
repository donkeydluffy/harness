package tailwind

import (
	"encoding/json"
	"fmt"
	"github.com/donkeydluffy/harness/internal/design"
	"strings"
)

type Format struct{}

func (Format) Name() string   { return "tailwind" }
func (Format) Output() string { return "design/tailwind.theme.js" }

type branch map[string]any

func (b branch) insert(path, value string) bool {
	first, rest, more := strings.Cut(path, ".")
	v, taken := b[first]
	if !more {
		if taken {
			return false
		}
		b[first] = value
		return true
	}
	if !taken {
		v = branch{}
		b[first] = v
	}
	sub, ok := v.(branch)
	return ok && sub.insert(rest, value)
}
func (Format) Generate(t *design.Tokens) ([]byte, error) {
	theme := map[string]branch{}
	for _, token := range t.List {
		group, name, nested := strings.Cut(token.Path, ".")
		if !nested {
			name = group
		}
		key := map[string]string{"fontFamily": "fontFamily", "fontWeight": "fontWeight", "shadow": "boxShadow", "color": "colors"}[token.Type]
		if token.Type == "dimension" {
			key = map[string]string{"spacing": "spacing", "font-size": "fontSize", "radius": "borderRadius"}[group]
		}
		if key == "" {
			continue
		}
		if theme[key] == nil {
			theme[key] = branch{}
		}
		if !theme[key].insert(name, token.Value) {
			return nil, fmt.Errorf("%s 与其他 token 在 Tailwind 主题 %s 中冲突", token.Path, key)
		}
	}
	data, e := json.MarshalIndent(theme, "", "  ")
	if e != nil {
		return nil, e
	}
	return fmt.Appendf(nil, "// 由 harness ui build 从 design/tokens.json 生成，不要手改。\nmodule.exports = %s;\n", data), nil
}
