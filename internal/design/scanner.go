package design

import (
	"fmt"
	"sort"
	"strings"
)

// StyleExts 是已登记扫描器覆盖的文件扩展名列表，按字典序由 RegisterScanner 自动维护（AC-015-2、AC-064-3）。
// harness:IF-055
var StyleExts []string

// Scanner 扫描指定扩展名的规范外样式值；新增文件类型只需实现此接口并在登记表加一行（AC-064-3，ADR-037）。
type Scanner interface {
	Exts() []string
	Scan(ext string, src []byte) []Finding
}

var scanners = map[string]Scanner{}

// RegisterScanner 按扩展名登记扫描器（扩展名重复时 panic）并更新 StyleExts。
func RegisterScanner(sc Scanner) {
	for _, e := range sc.Exts() {
		ext := strings.ToLower(e)
		if _, exists := scanners[ext]; exists {
			panic(fmt.Sprintf("design: 样式扫描器扩展名 %s 重复登记", ext))
		}
		scanners[ext] = sc
		StyleExts = append(StyleExts, ext)
	}
	sort.Strings(StyleExts)
}

// Scan 按扩展名分派到对应扫描器，返回按行排序的规范外样式值。
func Scan(ext string, src []byte) []Finding {
	sc := scanners[strings.ToLower(ext)]
	if sc == nil {
		return nil
	}
	return sc.Scan(strings.ToLower(ext), src)
}

func init() {
	RegisterScanner(webScanner{})
	RegisterScanner(swiftScanner{})
	RegisterScanner(xamlScanner{})
	RegisterScanner(csharpScanner{})
	RegisterScanner(kotlinScanner{})
}
