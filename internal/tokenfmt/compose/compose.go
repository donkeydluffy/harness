package compose

import (
	"bytes"
	"fmt"
	"github.com/donkeydluffy/harness/internal/design"
	"github.com/donkeydluffy/harness/internal/tokenfmt/native"
	"strings"
)

type Format struct{}

func (Format) Name() string                      { return "compose" }
func (Format) Output() string                    { return "design/DesignTokens.kt" }
func parseDimension(val string) (float64, error) { return native.Dimension(val) }
func composeHex(hex string) (string, error)      { return native.ARGB(hex, "0x") }
func (Format) Generate(t *design.Tokens) ([]byte, error) {
	buf := bytes.NewBufferString(`// 由 harness ui build 从 design/tokens.json 生成，不要手改。
package design

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

object DesignTokens {
`)
	for i, key := range []string{"LightColors", "DarkColors"} {
		fmt.Fprintf(buf, "    object %s {\n", key)
		e := native.Colors(t, i == 1, composeHex, func(path, hex string) {
			fmt.Fprintf(buf, "        val %s = Color(%s)\n", native.Ident(path, false), hex)
		})
		if e != nil {
			return nil, e
		}
		buf.WriteString("    }\n")
	}
	buf.WriteString("    object Dimensions {\n")
	for _, token := range t.List {
		if token.Type == "dimension" {
			n, e := native.Numeric(token)
			if e != nil {
				return nil, e
			}
			suffix := "dp"
			for _, start := range []string{"font-size.", "fontsize.", "font.size."} {
				if strings.HasPrefix(strings.ToLower(token.Path), start) {
					suffix = "sp"
					break
				}
			}
			fmt.Fprintf(buf, "        val %s = %s.%s\n", native.Ident(token.Path, false), n, suffix)
		}
	}
	buf.WriteString("    }\n}\n")
	return buf.Bytes(), nil
}
