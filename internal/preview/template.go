package preview

import (
	"embed"
	"fmt"
	"html/template"
	"strings"
)

//go:embed template.html preview.js
var tmplFS embed.FS

var pageTmpl = template.Must(template.ParseFS(tmplFS, "template.html", "preview.js"))

func renderHTML(d pageData) ([]byte, error) {
	var b strings.Builder
	if err := pageTmpl.ExecuteTemplate(&b, "template.html", d); err != nil {
		return nil, fmt.Errorf("渲染预览页面失败：%w", err)
	}
	return []byte(b.String()), nil
}
