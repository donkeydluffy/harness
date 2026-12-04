// Package tailwind 把设计 token 生成为 Tailwind 主题 design/tailwind.theme.js（NFR-010 的示例扩展）。
package tailwind

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/donkeydluffy/harness/internal/design"
)

// Format 是 tailwind 输出格式。
type Format struct{}

func (Format) Name() string   { return "tailwind" }
func (Format) Output() string { return "design/tailwind.theme.js" }

var byType = map[string]string{"color": "colors", "shadow": "boxShadow", "fontFamily": "fontFamily", "fontWeight": "fontWeight"}

// dimension 按顶层组名映射，其他顶层组的 dimension 不写入主题（ADR-029）。
var byGroup = map[string]string{"spacing": "spacing", "radius": "borderRadius", "font-size": "fontSize"}

// Generate 输出 CommonJS 模块，值为解析别名后的字面量；主题键下的层级为去掉顶层组名后的路径。
func (Format) Generate(t *design.Tokens) ([]byte, error) {
	theme := map[string]any{}
	for _, d := range t.List {
		seg := strings.Split(d.Path, ".")
		key, ok := byType[d.Type]
		if d.Type == "dimension" {
			key, ok = byGroup[seg[0]]
		}
		if !ok {
			continue
		}
		if len(seg) > 1 {
			seg = seg[1:]
		}
		node, _ := theme[key].(map[string]any)
		if node == nil {
			node = map[string]any{}
			theme[key] = node
		}
		for i, s := range seg {
			if i == len(seg)-1 {
				if _, taken := node[s]; taken {
					return nil, fmt.Errorf("%s 与其他 token 在 Tailwind 主题 %s 中冲突", d.Path, key)
				}
				node[s] = d.Value
				break
			}
			next, isMap := node[s].(map[string]any)
			if _, taken := node[s]; taken && !isMap {
				return nil, fmt.Errorf("%s 与其他 token 在 Tailwind 主题 %s 中冲突", d.Path, key)
			}
			if next == nil {
				next = map[string]any{}
				node[s] = next
			}
			node = next
		}
	}
	b, err := json.MarshalIndent(theme, "", "  ")
	if err != nil {
		return nil, err
	}
	return []byte("// 由 harness ui build 从 design/tokens.json 生成，不要手改。\nmodule.exports = " + string(b) + ";\n"), nil
}
