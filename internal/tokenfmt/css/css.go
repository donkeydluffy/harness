// Package css 把设计 token 生成为 CSS 自定义属性 design/tokens.css。
package css

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/donkeydluffy/harness/internal/design"
)

// Format 是 css 输出格式。
type Format struct{}

func (Format) Name() string   { return "css" }
func (Format) Output() string { return "design/tokens.css" }

// Var 返回 token 路径对应的 CSS 变量名，如 color.primary → --color-primary。
func Var(path string) string { return "--" + strings.ReplaceAll(path, ".", "-") }

// Generate 每个 token 一行，值为解析别名后的值（AC-015-1/B2）。
func (Format) Generate(t *design.Tokens) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("/* 由 harness ui build 从 design/tokens.json 生成，不要手改。 */\n:root {\n")
	for _, d := range t.List {
		fmt.Fprintf(&b, "  %s: %s;\n", Var(d.Path), d.Value)
	}
	b.WriteString("}\n")
	return b.Bytes(), nil
}
