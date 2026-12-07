// Package rust 是 Rust 语言包（FR-059，ADR-031）。
package rust

import (
	"path"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// Lang 实现 spec.Language。
type Lang struct{}

func (Lang) Name() string                       { return "rust" }
func (Lang) Extensions() []string               { return []string{".rs"} }
func (Lang) Comments(src []byte) []spec.Comment { return comments(src) }

var (
	unitFile = regexp.MustCompile(`^(tests|.*_tests?)\.rs$`)
	innerRe  = regexp.MustCompile(`^\s*#!\[([^\]]*)\]`)
	spaceRe  = regexp.MustCompile(`\s+`)
)

// TestKind 按 AC-059-4 判定：src 目录外的 tests 目录下为集成测试；文件名为 tests.rs、以 _test.rs 或 _tests.rs 结尾、
// 或首个条目为 `#![cfg(test)]` 的为单元测试。含内联 `#[cfg(test)] mod tests` 的源文件仍为源文件。
func (Lang) TestKind(p string, src []byte) spec.TestKind {
	for _, seg := range strings.Split(path.Dir(p), "/") {
		if seg == "src" {
			break
		}
		if seg == "tests" {
			return spec.Integration
		}
	}
	if unitFile.MatchString(path.Base(p)) || cfgTest(code(src)) {
		return spec.Unit
	}
	return spec.NotTest
}

// cfgTest 判断文件开头的内部属性中是否有 `#![cfg(test)]`（整个文件只在测试时编译）。
func cfgTest(s string) bool {
	for {
		m := innerRe.FindStringSubmatchIndex(s)
		if m == nil {
			return false
		}
		if spaceRe.ReplaceAllString(s[m[2]:m[3]], "") == "cfg(test)" {
			return true
		}
		s = s[m[1]:]
	}
}

// testFn 匹配测试属性（#[test]，或路径以 ::test 结尾的属性如 #[tokio::test]）及其后的函数名；
// 中间可以有其他属性与 pub、async、unsafe 等修饰。
var testFn = regexp.MustCompile(`#\[\s*(?:\w+\s*::\s*)*test\s*(?:\([^\]]*\))?\s*\](?:\s*#\[[^\]]*\])*\s*` +
	`(?:pub(?:\s*\([^)]*\))?\s+)?(?:(?:const|async|unsafe|extern)\s+)*fn\s+(\w+)`)

// TestNames 返回带测试属性的函数名；注释与字符串中的内容不计入。
func (Lang) TestNames(src []byte) []string {
	var out []string
	for _, m := range testFn.FindAllStringSubmatch(code(src), -1) {
		out = append(out, m[1])
	}
	return out
}

const rustup = "安装 Rust 工具链：curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh"

// ciTest 是 CI 的测试命令（ADR-031）：没有 cargo 时用 rustup 安装最小工具链并在当前 shell 生效，
// 已有 rustup 时补装 llvm-tools-preview；再安装 cargo-nextest 与 cargo-llvm-cov 的 x86_64 Linux 预编译包。
const ciTest = `if ! command -v cargo >/dev/null 2>&1; then ` +
	`curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y --profile minimal --component clippy,rustfmt,llvm-tools-preview && . "$HOME/.cargo/env"; ` +
	`elif command -v rustup >/dev/null 2>&1; then rustup component add llvm-tools-preview; fi && ` +
	`curl -LsSf https://get.nexte.st/latest/linux | tar zxf - -C "${CARGO_HOME:-$HOME/.cargo}/bin" && ` +
	`curl -LsSf https://github.com/taiki-e/cargo-llvm-cov/releases/latest/download/cargo-llvm-cov-x86_64-unknown-linux-gnu.tar.gz | tar zxf - -C "${CARGO_HOME:-$HOME/.cargo}/bin" && ` +
	`cargo nextest run --profile ci`

// Pack 返回语言配置包（IF-034）。
func (Lang) Pack() spec.Pack {
	return spec.Pack{
		SourcePaths: []string{"src/**", "tests/**", "crates/**"},
		Test:        ciTest,
		Format:      spec.Tool{Cmd: "cargo fmt --check --message-format short", Output: "files", Install: rustup + "；rustup component add rustfmt"},
		Lint:        spec.Tool{Cmd: "cargo clippy --message-format=short -- -D warnings", Output: "lines", Install: rustup + "；rustup component add clippy"},
		Mutation:    spec.Tool{Cmd: "cargo-mutants mutants $(printf -- '-f %s ' {files})", Output: "text", Install: "cargo install --locked cargo-mutants"},
	}
}
