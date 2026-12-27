package css

import (
	"github.com/donkeydluffy/harness/internal/design"
	"strings"
)

type Format struct{}

func (Format) Name() string   { return "css" }
func (Format) Output() string { return "design/tokens.css" }
func Var(path string) string  { return "--" + strings.ReplaceAll(path, ".", "-") }
func (Format) Generate(t *design.Tokens) ([]byte, error) {
	var css strings.Builder
	css.WriteString("/* 由 harness ui build 从 design/tokens.json 生成，不要手改。 */\n:root {\n")
	for _, v := range t.List {
		css.WriteString("  " + Var(v.Path) + ": " + v.Value + ";\n")
	}
	css.WriteString("}\n")
	return []byte(css.String()), nil
}
