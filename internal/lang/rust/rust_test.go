package rust

import (
	"reflect"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func TestTestKind_IF_003(t *testing.T) {
	inline := "// harness:IF-001\npub fn save() {}\n\n#[cfg(test)]\nmod tests {\n    #[test]\n    fn t() {}\n}\n"
	cases := []struct {
		path, src string
		want      spec.TestKind
	}{
		{"tests/init.rs", "", spec.Integration},
		{"tests/common/mod.rs", "pub fn helper() {}", spec.Integration},
		{"crates/api/tests/http.rs", "", spec.Integration},
		{"src/store/tests.rs", "", spec.Unit},
		{"src/store_test.rs", "", spec.Unit},
		{"crates/core/src/db_tests.rs", "", spec.Unit},
		{"src/fixtures.rs", "//! fixtures\n#![allow(dead_code)]\n#![ cfg( test ) ]\nuse super::*;\n", spec.Unit},
		{"src/store.rs", inline, spec.NotTest},
		{"src/tests/helpers.rs", "", spec.NotTest},
		{"src/lib.rs", "#![doc = \"#![cfg(test)]\"]\n", spec.NotTest},
		{"src/latest.rs", "", spec.NotTest},
		{"build.rs", "", spec.NotTest},
	}
	for _, c := range cases {
		if got := (Lang{}).TestKind(c.path, []byte(c.src)); got != c.want {
			t.Errorf("TestKind(%s) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestTestNames_IF_003(t *testing.T) {
	src := `use super::*;

#[test]
#[allow(non_snake_case)]
fn init_AC_001_1_N1() {}

#[tokio::test(flavor = "multi_thread")]
async fn save_IF_002() {}

#[test]
#[should_panic(expected = "]")]
pub(crate) fn panics() {}

// #[test]
// fn commented() {}
const S: &str = "#[test] fn in_string() {}";

#[cfg(test)]
fn not_a_test() {}

#[test_case(1)]
fn other_attr() {}

fn helper() {}
`
	got := Lang{}.TestNames([]byte(src))
	want := []string{"init_AC_001_1_N1", "save_IF_002", "panics"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TestNames = %v, want %v", got, want)
	}
	if n := (Lang{}).TestNames([]byte("pub fn helper() {}\n")); n != nil {
		t.Errorf("辅助模块不应产生测试名：%v", n)
	}
}

func TestPack_IF_034(t *testing.T) {
	p := Lang{}.Pack()
	if !reflect.DeepEqual(p.SourcePaths, []string{"src/**", "tests/**", "crates/**"}) {
		t.Errorf("SourcePaths = %v", p.SourcePaths)
	}
	if p.Format.Output != "files" || !strings.HasPrefix(p.Format.Cmd, "cargo fmt --check") || !strings.Contains(p.Format.Install, "rustup") {
		t.Errorf("Format = %+v", p.Format)
	}
	if p.Lint.Output != "lines" || p.Lint.Cmd != "cargo clippy --message-format=short -- -D warnings" || !strings.Contains(p.Lint.Install, "rustup") {
		t.Errorf("Lint = %+v", p.Lint)
	}
	last := -1
	for _, s := range []string{"if ! command -v cargo", "sh.rustup.rs", "llvm-tools-preview", `. "$HOME/.cargo/env"`,
		"elif command -v rustup", "rustup component add llvm-tools-preview", "get.nexte.st", "cargo-llvm-cov-x86_64-unknown-linux-gnu", "cargo nextest run --profile ci"} {
		i := strings.Index(p.Test, s)
		if i <= last {
			t.Errorf("Test 应依次准备工具链、llvm-tools、cargo-nextest、cargo-llvm-cov 再运行 nextest，%q 的位置不对：%s", s, p.Test)
		}
		last = i
	}
	if !strings.HasPrefix(p.Mutation.Cmd, "cargo-mutants ") || !strings.Contains(p.Mutation.Cmd, "{files}") || !strings.Contains(p.Mutation.Install, "cargo-mutants") {
		t.Errorf("Mutation = %+v", p.Mutation)
	}
}
