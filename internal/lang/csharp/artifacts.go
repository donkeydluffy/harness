package csharp

import (
	"path"
	"strings"
)

// BuildDirs 返回 C#/.NET 生态的构建缓存目录名（IF-065）。
func (Lang) BuildDirs() []string { return []string{"bin", "obj"} }

// Lockfiles 返回 C#/.NET 生态的依赖锁文件名（IF-065）。
func (Lang) Lockfiles() []string { return []string{"packages.lock.json"} }

// NormalizeReportName 去掉 C# 测试名中的命名空间/类前缀与参数括号（IF-066）。
func (Lang) NormalizeReportName(name string) []string {
	if i := strings.IndexByte(name, '('); i > 0 {
		name = name[:i]
	}
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		name = name[i+1:]
	}
	if name == "" {
		return nil
	}
	return []string{name}
}

// MatchReportSuite 按 C# 命名空间/项目目录匹配测试文件（IF-066）。
func (Lang) MatchReportSuite(suite, file string) bool {
	dir := path.Dir(file)
	if suite == dir || strings.HasSuffix(suite, "/"+dir) {
		return true
	}
	base := path.Base(dir)
	return suite == base || strings.HasPrefix(suite, base+".")
}
