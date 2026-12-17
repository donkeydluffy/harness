package builtin

import (
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestInspectInlineRustTests(t *testing.T) {
	dir := t.TempDir()
	writeRV(t, dir, "harness.json", `{"languages":["rust","typescript"],"sourcePaths":["src/**"]}`)
	writeRV(t, dir, "Cargo.toml", "[package]\nname = \"demo\"\n")
	writeRV(t, dir, "docs/architecture/overview.md", "# 总览\n\n### MOD-01 store\n- Status: Active\n- Paths: src/store.rs, src/mock.rs, src/web.ts\n- Public: src/store.rs\n- Depends:\n- Interfaces: IF-002\n- Covers: FR-001\n- Core: true\n- Coverage: 80\n")
	writeRV(t, dir, "docs/architecture/modules/store.md", "# store\n\n### IF-002 Save\n- Module: MOD-01\n- Covers: FR-001\n")
	writeRV(t, dir, "src/mock.rs", "pub fn fake() {}\n")
	// 非测试 TypeScript 业务文件含 regex.test("AC_001_1_N1")，不应被误扫描
	writeRV(t, dir, "src/web.ts", "export const ok = /AC/.test(\"AC_001_1_N1\");\n")

	t.Run("inline_valid_assertion_passes_without_warning", func(t *testing.T) {
		writeRV(t, dir, "src/store.rs", `pub fn save(x: i32) -> i32 { x + 1 }

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    #[allow(non_snake_case)]
    fn save_IF_002() {
        let got = save(1);
        assert_eq!(got, 2);
    }
}
`)
		s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
		if err != nil {
			t.Fatal(err)
		}
		if vs := (test04{}).Check(s); len(vs) != 0 {
			t.Fatalf("expected 0 violations/warnings for test.04, got %+v", vs)
		}
		if vs := (test05{}).Check(s); len(vs) != 0 {
			t.Fatalf("expected 0 violations/warnings for test.05, got %+v", vs)
		}
	})

	t.Run("inline_missing_and_trivial_assertions_fail_test04", func(t *testing.T) {
		writeRV(t, dir, "src/store.rs", `pub fn save(x: i32) -> i32 { x + 1 }

#[cfg(test)]
mod tests {
    #[test]
    fn empty_AC_084_1_E1() {}

    #[test]
    fn trivial_IF_002() {
        assert_eq!(1, 1);
    }
}
`)
		s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
		if err != nil {
			t.Fatal(err)
		}
		vs := (test04{}).Check(s)
		if len(vs) != 2 {
			t.Fatalf("got %d violations, want 2: %+v", len(vs), vs)
		}
		if !strings.Contains(vs[0].Msg, "empty_AC_084_1_E1") || !strings.Contains(vs[0].Msg, "没有断言") {
			t.Errorf("vs[0] = %+v", vs[0])
		}
		if !strings.Contains(vs[1].Msg, "trivial_IF_002") || !strings.Contains(vs[1].Msg, "只有恒真断言") {
			t.Errorf("vs[1] = %+v", vs[1])
		}
	})

	t.Run("inline_mock_of_same_module_fails_test05", func(t *testing.T) {
		writeRV(t, dir, "src/store.rs", `pub fn save(x: i32) -> i32 { x + 1 }

#[cfg(test)]
mod tests {
    use crate::mock;

    #[test]
    fn save_IF_002() {
        mock::fake();
        assert_eq!(super::save(1), 2);
    }
}
`)
		s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
		if err != nil {
			t.Fatal(err)
		}
		vs := (test05{}).Check(s)
		if len(vs) != 1 || vs[0].Warn || !strings.Contains(vs[0].Msg, "MOD-01") || !strings.Contains(vs[0].Msg, "crate::mock") {
			t.Fatalf("expected test.05 violation for MOD-01 crate::mock, got %+v", vs)
		}
	})
}
