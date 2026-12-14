package preview

import (
	"embed"
	"fmt"
	"html/template"
	"strings"
	"sync"

	designassets "github.com/donkeydluffy/harness/design"
	"github.com/donkeydluffy/harness/internal/design"
)

//go:embed template.html preview_render.js preview.js
var tmplFS embed.FS

var (
	pageTmpl      = template.Must(template.ParseFS(tmplFS, "template.html", "preview_render.js", "preview.js"))
	tokensCSSOnce sync.Once
	tokensCSSVal  template.CSS
)

func embeddedTokensCSS() template.CSS {
	tokensCSSOnce.Do(func() {
		var b strings.Builder
		b.WriteString(designassets.TokensCSS)
		if toks, errs := design.Parse(designassets.TokensJSON); len(errs) == 0 && toks != nil {
			b.WriteString("\nhtml[data-theme=\"dark\"] {\n")
			for _, tk := range toks.List {
				if tk.Dark != "" {
					fmt.Fprintf(&b, "  --%s: %s;\n", strings.ReplaceAll(tk.Path, ".", "-"), tk.Dark)
				}
			}
			b.WriteString("}\n")
		}
		tokensCSSVal = template.CSS(b.String())
	})
	return tokensCSSVal
}

func renderHTML(d pageData) ([]byte, error) {
	if d.TokensCSS == "" {
		d.TokensCSS = embeddedTokensCSS()
	}
	var b strings.Builder
	if err := pageTmpl.ExecuteTemplate(&b, "template.html", d); err != nil {
		return nil, fmt.Errorf("渲染预览页面失败：%w", err)
	}
	return []byte(b.String()), nil
}
