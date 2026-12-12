// Package lang 是语言注册表：文件归属、注释提取、测试分类（MOD-14）。新增语言是扩展点 EXT-01。
package lang

import (
	"path"
	"sort"
	"strings"
	"sync"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// 类型别名：语言实现依赖 spec，调用方使用 lang。
type (
	Language  = spec.Language
	Comment   = spec.Comment
	TestKind  = spec.TestKind
	Tool      = spec.Tool
	Pack      = spec.Pack
	Packer    = spec.Packer
	Patterner = spec.Patterner
	Analyzer  = spec.Analyzer
	Coverer   = spec.Coverer
	Inspector = spec.Inspector
	TestFunc  = spec.TestFunc
	Assertion = spec.Assertion
	Import    = spec.Import
	Decl      = spec.Decl
	Export    = spec.Export
	Exporter  = spec.Exporter

	Manifester  = spec.Manifester
	Dependency  = spec.Dependency
	PackageInfo = spec.PackageInfo
	Fetch       = spec.Fetch
)

const (
	NotTest     = spec.NotTest
	Unit        = spec.Unit
	Integration = spec.Integration
)

var (
	mu    sync.RWMutex
	langs = map[string]Language{}
)

// Register 注册语言；名称重复时 panic（IF-004）。
//
// harness:IF-004
func Register(l Language) {
	mu.Lock()
	defer mu.Unlock()
	if _, dup := langs[l.Name()]; dup {
		panic("lang: 语言重复注册 " + l.Name())
	}
	langs[l.Name()] = l
}

// ForPath 返回文件所属的语言：先按语言的文件名模式（Patterner）匹配，再按扩展名匹配（IF-004）。
func ForPath(p string) (Language, bool) {
	base := path.Base(p)
	for _, l := range All() {
		if pt, ok := l.(Patterner); ok {
			for _, pat := range pt.Patterns() {
				if m, _ := path.Match(pat, base); m {
					return l, true
				}
			}
		}
	}
	ext := strings.ToLower(path.Ext(p))
	for _, l := range All() {
		for _, e := range l.Extensions() {
			if e == ext {
				return l, true
			}
		}
	}
	return nil, false
}

// All 返回已注册的语言，按名称排序（IF-004）。
func All() []Language {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Language, 0, len(langs))
	for _, l := range langs {
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}

// PackFor 返回语言的配置包；语言未注册或没有配置包时 ok 为 false（IF-034）。
//
// harness:IF-034
func PackFor(name string) (Pack, bool) {
	mu.RLock()
	l, ok := langs[name]
	mu.RUnlock()
	if !ok {
		return Pack{}, false
	}
	p, ok := l.(Packer)
	if !ok {
		return Pack{}, false
	}
	return p.Pack(), true
}

// AnalyzerFor 返回文件所属语言的源码分析器；语言未注册或没有分析器时 ok 为 false（IF-035）。
func AnalyzerFor(p string) (Analyzer, bool) {
	l, ok := ForPath(p)
	if !ok {
		return nil, false
	}
	a, ok := l.(Analyzer)
	return a, ok
}

// CovererFor 返回文件所属语言的覆盖率采集器；语言未注册或不能采集覆盖率时 ok 为 false（IF-040）。
func CovererFor(p string) (Coverer, bool) {
	l, ok := ForPath(p)
	if !ok {
		return nil, false
	}
	c, ok := l.(Coverer)
	return c, ok
}

// InspectorFor 返回文件所属语言的测试检查器；语言未注册或没有检查器时 ok 为 false（IF-041）。
func InspectorFor(p string) (Inspector, bool) {
	l, ok := ForPath(p)
	if !ok {
		return nil, false
	}
	i, ok := l.(Inspector)
	return i, ok
}

// ExporterFor 返回文件所属语言的导出提取器；语言未注册或未实现时 ok 为 false（IF-064）。
func ExporterFor(p string) (Exporter, bool) {
	l, ok := ForPath(p)
	if !ok {
		return nil, false
	}
	e, ok := l.(Exporter)
	return e, ok
}

// AllBuildDirs 汇总所有已注册语言声明的构建/依赖缓存目录名（去重排序，IF-065）。
//
// harness:IF-065
func AllBuildDirs() []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range All() {
		a, ok := l.(Artifacts)
		if !ok {
			continue
		}
		for _, d := range a.BuildDirs() {
			if d != "" && !seen[d] {
				seen[d] = true
				out = append(out, d)
			}
		}
	}
	sort.Strings(out)
	return out
}

// IsLockfile 判断路径是否为任一已注册语言声明的依赖锁文件（IF-065）。
//
// harness:IF-065
func IsLockfile(p string) bool {
	base := path.Base(strings.ReplaceAll(p, "\\", "/"))
	for _, l := range All() {
		a, ok := l.(Artifacts)
		if !ok {
			continue
		}
		for _, lf := range a.Lockfiles() {
			if lf == base {
				return true
			}
		}
	}
	return false
}

// ReportMatcherFor 返回文件所属语言的测试报告匹配器；语言未注册或未实现时 ok 为 false（IF-066）。
//
// harness:IF-066
func ReportMatcherFor(path string) (ReportMatcher, bool) {
	l, ok := ForPath(path)
	if !ok {
		return nil, false
	}
	rm, ok := l.(ReportMatcher)
	return rm, ok
}

// ManifesterFor 返回能解析该依赖清单文件的语言（IF-046）：按文件名匹配语言的 Manifests 模式。
func ManifesterFor(p string) (Manifester, bool) {
	base := path.Base(p)
	for _, l := range All() {
		if m, ok := l.(Manifester); ok {
			for _, pat := range m.Manifests() {
				if ok, _ := path.Match(pat, base); ok {
					return m, true
				}
			}
		}
	}
	return nil, false
}

// ManifesterForEcosystem 返回负责该生态（go、npm、pypi、maven、vcpkg、conan）的语言（IF-046）。
func ManifesterForEcosystem(ecosystem string) (Manifester, bool) {
	for _, l := range All() {
		if m, ok := l.(Manifester); ok {
			for _, e := range m.Ecosystems() {
				if e == ecosystem {
					return m, true
				}
			}
		}
	}
	return nil, false
}

// harness:IF-065
type Artifacts = spec.Artifacts

// harness:IF-066
type ReportMatcher = spec.ReportMatcher
