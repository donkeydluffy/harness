package design

import (
	"fmt"
	"slices"
	"strings"
)

// harness:IF-055
var StyleExts []string

type Scanner interface {
	Exts() []string
	Scan(ext string, src []byte) []Finding
}
type webScanner struct{}
type swiftScanner struct{}
type xamlScanner struct{}
type csharpScanner struct{}
type kotlinScanner struct{}

func (webScanner) Exts() []string {
	return []string{".css", ".scss", ".less", ".html", ".jsx", ".tsx", ".vue", ".svelte"}
}
func (swiftScanner) Exts() []string  { return []string{".swift"} }
func (xamlScanner) Exts() []string   { return []string{".xaml"} }
func (csharpScanner) Exts() []string { return []string{".cs"} }
func (kotlinScanner) Exts() []string { return []string{".kt"} }

var registry = map[string]Scanner{}

func RegisterScanner(sc Scanner) {
	for _, raw := range sc.Exts() {
		key := strings.ToLower(raw)
		if _, taken := registry[key]; taken {
			panic(fmt.Sprintf("design: 样式扫描器扩展名 %s 重复登记", key))
		}
		registry[key] = sc
		StyleExts = append(StyleExts, key)
	}
	slices.Sort(StyleExts)
}
func init() {
	for _, s := range []Scanner{webScanner{}, swiftScanner{}, xamlScanner{}, csharpScanner{}, kotlinScanner{}} {
		RegisterScanner(s)
	}
}
func Scan(ext string, src []byte) []Finding {
	key := strings.ToLower(ext)
	if sc := registry[key]; sc != nil {
		return sc.Scan(key, src)
	}
	return nil
}
