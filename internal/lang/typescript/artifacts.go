package typescript

import (
	"path"
	"strings"
)

// BuildDirs 返回 TypeScript/JavaScript 生态的构建与依赖缓存目录名（IF-065）。
func (Lang) BuildDirs() []string {
	return []string{"node_modules", "dist", "build", ".vite", ".next", ".nuxt", "coverage"}
}

// Lockfiles 返回 TypeScript/JavaScript 生态的依赖锁文件名（IF-065）。
func (Lang) Lockfiles() []string {
	return []string{"package-lock.json", "pnpm-lock.yaml", "yarn.lock", "bun.lock", "bun.lockb"}
}

// NormalizeReportName 支持 Vitest/Jest 的 `<suite> > <testName>` 格式，不按 `/` 误切分测试名（IF-066）。
func (Lang) NormalizeReportName(name string) []string {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	if i := strings.LastIndex(name, " > "); i >= 0 {
		tail := strings.TrimSpace(name[i+3:])
		if tail != "" && tail != name {
			return []string{tail, name}
		}
	}
	return []string{name}
}

// MatchReportSuite 按 JUnit classname/testsuite 路径与测试文件匹配（IF-066）。
func (Lang) MatchReportSuite(suite, file string) bool {
	suite = strings.ReplaceAll(strings.TrimSpace(suite), "\\", "/")
	if suite == "" {
		return false
	}
	dir := path.Dir(file)
	return suite == file || strings.HasSuffix(file, "/"+suite) ||
		strings.HasSuffix(suite, "/"+file) || suite == dir || strings.HasSuffix(suite, "/"+dir)
}
