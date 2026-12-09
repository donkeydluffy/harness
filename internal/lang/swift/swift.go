// Package swift 是 Swift 语言包（FR-062，ADR-034）。
package swift

import (
	"path"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// Lang 实现 spec.Language 与 spec.Packer。
type Lang struct{}

func (Lang) Name() string                       { return "swift" }
func (Lang) Extensions() []string               { return []string{".swift"} }
func (Lang) Comments(src []byte) []spec.Comment { return comments(src) }

// TestKind 按 AC-062-4 判定：Tests 目录下名称以 IntegrationTests 结尾的测试目标为集成测试，
// 其余 Tests 下的测试目标为单元测试；Sources 等非 Tests 目录下的文件为非测试文件。
func (Lang) TestKind(p string, _ []byte) spec.TestKind {
	segs := strings.Split(path.Clean(strings.ReplaceAll(p, "\\", "/")), "/")
	for i, seg := range segs {
		if seg == "Tests" && i+1 < len(segs) {
			if i+2 < len(segs) && strings.HasSuffix(segs[i+1], "IntegrationTests") {
				return spec.Integration
			}
			if strings.HasSuffix(segs[len(segs)-1], "IntegrationTests.swift") {
				return spec.Integration
			}
			return spec.Unit
		}
	}
	return spec.NotTest
}

var (
	// swiftTestingRe 匹配带 @Test 属性的函数名（含可选参数列表、其他属性与访问修饰符）。
	swiftTestingRe = regexp.MustCompile(`@Test\b(?:\s*\([^)]*\))?(?:\s*@\w+(?:\([^)]*\))?)*` +
		`(?:\s+(?:public|internal|private|fileprivate|open|static|class|final|nonisolated|mutating))*\s+func\s+(\w+)\s*\(`)
	// xcTestRe 匹配 XCTestCase 子类中以 test 开头的方法。
	xcTestRe = regexp.MustCompile(`\bfunc\s+(test\w*)\s*\(`)
)

// TestNames 返回带 @Test 属性的函数名以及以 test 开头的 XCTest 方法名；注释与字符串中的内容不计入（AC-062-4）。
func (Lang) TestNames(src []byte) []string {
	stripped := code(src)
	seen := map[string]bool{}
	var out []string
	add := func(name string) {
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	for _, m := range swiftTestingRe.FindAllStringSubmatch(stripped, -1) {
		add(m[1])
	}
	for _, m := range xcTestRe.FindAllStringSubmatch(stripped, -1) {
		add(m[1])
	}
	return out
}

// Pack 返回 Swift 语言配置包（IF-034，AC-062-1、AC-062-2、AC-062-7）。
func (Lang) Pack() spec.Pack {
	return spec.Pack{
		SourcePaths: []string{"Sources/**", "Tests/**"},
		Test:        "mkdir -p .harness/reports && swift test --xunit-output .harness/reports/swift.xml",
		Format: spec.Tool{
			Cmd:     "swift format lint --strict --recursive .",
			Output:  "lines",
			Install: "安装 Xcode 或 Swift 6+ 工具链（内置 swift format）",
		},
		Lint: spec.Tool{
			Cmd:     "swiftlint lint --strict",
			Output:  "lines",
			Install: "brew install swiftlint",
		},
		Runner: "macos-latest",
	}
}
