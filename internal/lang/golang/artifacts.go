package golang

import (
	"path"
	"strings"
)

// BuildDirs 返回 Go 生态的依赖/构建缓存目录名（IF-065）。
func (Lang) BuildDirs() []string { return []string{"vendor"} }

// Lockfiles 返回 Go 生态的依赖锁文件名（IF-065）。
func (Lang) Lockfiles() []string { return []string{"go.sum"} }

// NormalizeReportName 按 Go 子测试格式（TestFoo/Sub）裁剪子测试名与参数括号（IF-066）。
func (Lang) NormalizeReportName(name string) []string {
	top, _, _ := strings.Cut(name, "/")
	if i := strings.IndexByte(top, '('); i > 0 {
		top = top[:i]
	}
	if top == "" {
		return nil
	}
	return []string{top}
}

// MatchReportSuite 按 Go 包导入路径与测试文件所在目录匹配（IF-066）。
func (Lang) MatchReportSuite(suite, file string) bool {
	dir := path.Dir(file)
	return suite == dir || strings.HasSuffix(suite, "/"+dir)
}
