package rust

import (
	"path"
	"strings"
)

// BuildDirs 返回 Rust 生态的构建缓存目录名（IF-065）。
func (Lang) BuildDirs() []string { return []string{"target"} }

// Lockfiles 返回 Rust 生态的依赖锁文件名（IF-065）。
func (Lang) Lockfiles() []string { return []string{"Cargo.lock"} }

// NormalizeReportName 去掉 Rust 测试名中的模块路径（::）与参数括号（IF-066）。
func (Lang) NormalizeReportName(name string) []string {
	if i := strings.IndexByte(name, '('); i > 0 {
		name = name[:i]
	}
	if i := strings.LastIndex(name, "::"); i >= 0 {
		name = name[i+2:]
	}
	if name == "" {
		return nil
	}
	return []string{name}
}

// MatchReportSuite 按 Rust 测试套件名与文件目录/路径匹配（IF-066）。
func (Lang) MatchReportSuite(suite, file string) bool {
	dir := path.Dir(file)
	if suite == dir || strings.HasSuffix(suite, "/"+dir) {
		return true
	}
	if suite == "" {
		return false
	}
	modPath := strings.ReplaceAll(suite, "::", "/")
	return strings.HasSuffix(file, "/"+modPath+".rs") || file == modPath+".rs"
}
