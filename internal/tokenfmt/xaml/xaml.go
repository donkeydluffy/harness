package xaml

import (
	"bytes"
	"fmt"
	"github.com/donkeydluffy/harness/internal/design"
	"github.com/donkeydluffy/harness/internal/tokenfmt/native"
)

type Format struct{}

func (Format) Name() string                      { return "xaml" }
func (Format) Output() string                    { return "design/Tokens.xaml" }
func parseDimension(val string) (float64, error) { return native.Dimension(val) }
func xamlHex(hex string) (string, error)         { return native.ARGB(hex, "#") }
func (Format) Generate(t *design.Tokens) ([]byte, error) {
	buf := bytes.NewBufferString(`<!-- 由 harness ui build 从 design/tokens.json 生成，不要手改。 -->
<ResourceDictionary
    xmlns="http://schemas.microsoft.com/winfx/2006/xaml/presentation"
    xmlns:x="http://schemas.microsoft.com/winfx/2006/xaml">
  <ResourceDictionary.ThemeDictionaries>
`)
	for i, key := range []string{"Light", "Dark"} {
		fmt.Fprintf(buf, "    <ResourceDictionary x:Key=%q>\n", key)
		e := native.Colors(t, i == 1, xamlHex, func(path, hex string) {
			id := native.Ident(path, true)
			fmt.Fprintf(buf, `      <Color x:Key=%q>%s</Color>
      <SolidColorBrush x:Key="%[1]sBrush" Color="{StaticResource %[1]s}" />
`, id, hex)
		})
		if e != nil {
			return nil, e
		}
		buf.WriteString("    </ResourceDictionary>\n")
	}
	buf.WriteString("  </ResourceDictionary.ThemeDictionaries>\n")
	for _, token := range t.List {
		if token.Type == "dimension" || token.Type == "number" || token.Type == "fontWeight" {
			value, e := native.Numeric(token)
			if e != nil {
				return nil, e
			}
			fmt.Fprintf(buf, "  <x:Double x:Key=%q>%s</x:Double>\n", native.Ident(token.Path, true), value)
		}
	}
	buf.WriteString("</ResourceDictionary>\n")
	return buf.Bytes(), nil
}
