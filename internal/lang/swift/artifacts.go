package swift

import (
	"path"
	"strings"
)

// BuildDirs 返回 SwiftPM/Xcode 生态的构建与缓存目录名（IF-065）。
func (Lang) BuildDirs() []string { return []string{".build", ".swiftpm", "DerivedData"} }

// Lockfiles 返回 SwiftPM 生态的依赖锁文件名（IF-065）。
func (Lang) Lockfiles() []string { return []string{"Package.resolved"} }

// NormalizeReportName 去掉 Swift 测试名的参数括号与套件前缀（IF-066）。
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

// MatchReportSuite 按 Swift 测试目标名匹配：支持 XCTest/套件形式（TargetName.SuiteName）与 Swift Testing 顶层 @Test（仅 TargetName）（IF-066）。
func (Lang) MatchReportSuite(suite, file string) bool {
	suite = strings.TrimSpace(suite)
	if suite == "" {
		return false
	}
	target := suite
	if i := strings.IndexByte(suite, '.'); i > 0 {
		target = suite[:i]
	}
	if strings.Contains("/"+file, "/Tests/"+target+"/") {
		return true
	}
	dir := path.Dir(file)
	return suite == dir || strings.HasSuffix(suite, "/"+dir)
}
