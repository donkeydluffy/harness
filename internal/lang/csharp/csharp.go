// Package csharp 是 C#（含 WinUI 3 .xaml）语言包（FR-063，ADR-035）。
package csharp

import (
	"path"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// Lang 实现 spec.Language 与 spec.Packer。
type Lang struct{}

func (Lang) Name() string                       { return "csharp" }
func (Lang) Extensions() []string               { return []string{".cs", ".xaml", ".csproj"} }
func (Lang) Comments(src []byte) []spec.Comment { return comments(src) }

var (
	// testAttrRe 匹配 xUnit 的 [Fact]/[Theory] 与 MSTest 的 [TestMethod]（含命名空间前缀与可选参数）及其后的方法名。
	testAttrRe = regexp.MustCompile(`\[\s*(?:[\w.]+\.)?(?:Fact|Theory|TestMethod)\b[^\]]*\]` +
		`(?:\s*\[[^\]]*\])*` +
		`(?:\s+(?:public|internal|private|protected|static|async|virtual|override|sealed|new|unsafe))*` +
		`\s+[\w<>\[\].,?]+\s+(\w+)\s*\(`)
	hasTestAttrRe = regexp.MustCompile(`\[\s*(?:[\w.]+\.)?(?:Fact|Theory|TestMethod)\b[^\]]*\]`)
)

// TestKind 按 AC-063-4 判定：所在项目名或目录名以 IntegrationTests 结尾的 .cs 文件为集成测试，
// 其他测试项目（目录名以 Tests/Test 结尾、文件名以 Tests.cs/Test.cs 结尾或含测试属性）的 .cs 为单元测试；
// .xaml、.csproj 与普通源码文件为非测试文件。
func (Lang) TestKind(p string, src []byte) spec.TestKind {
	if !strings.EqualFold(path.Ext(p), ".cs") {
		return spec.NotTest
	}
	clean := path.Clean(strings.ReplaceAll(p, "\\", "/"))
	segs := strings.Split(clean, "/")
	for _, seg := range segs[:len(segs)-1] {
		if strings.HasSuffix(seg, "IntegrationTests") {
			return spec.Integration
		}
	}
	base := strings.TrimSuffix(segs[len(segs)-1], path.Ext(segs[len(segs)-1]))
	if strings.HasSuffix(base, "IntegrationTests") {
		return spec.Integration
	}
	for _, seg := range segs[:len(segs)-1] {
		if strings.HasSuffix(seg, "Tests") || strings.HasSuffix(seg, "Test") || seg == "tests" {
			return spec.Unit
		}
	}
	if strings.HasSuffix(base, "Tests") || strings.HasSuffix(base, "Test") || hasTestAttrRe.MatchString(code(src)) {
		return spec.Unit
	}
	return spec.NotTest
}

// TestNames 返回带 [Fact]、[Theory]、[TestMethod] 属性的测试方法名；注释与字符串中的内容不计入（AC-063-4）。
func (Lang) TestNames(src []byte) []string {
	if isXML(string(src)) {
		return nil
	}
	stripped := code(src)
	seen := map[string]bool{}
	var out []string
	for _, m := range testAttrRe.FindAllStringSubmatch(stripped, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

const dotnetInstall = "安装 .NET SDK（https://dotnet.microsoft.com/download）"

// Pack 返回 C# 语言配置包（IF-034，AC-063-1、AC-063-2、AC-063-7）。
func (Lang) Pack() spec.Pack {
	return spec.Pack{
		SourcePaths: []string{"src/**", "tests/**", "**/*.cs", "**/*.xaml", "**/*.csproj"},
		Test:        `dotnet test --logger "junit;LogFilePath=.harness/reports/csharp.xml"`,
		Format: spec.Tool{
			Cmd:     "dotnet format --verify-no-changes",
			Output:  "lines",
			Install: dotnetInstall,
		},
		Lint: spec.Tool{
			Cmd:     "dotnet build -warnaserror",
			Output:  "lines",
			Install: dotnetInstall,
		},
		Mutation: spec.Tool{
			Cmd:     "dotnet-stryker $(printf -- '-m %s ' {files})",
			Output:  "text",
			Install: "dotnet tool install -g dotnet-stryker",
		},
		Runner: "windows-latest",
	}
}
