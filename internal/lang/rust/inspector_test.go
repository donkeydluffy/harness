package rust

import (
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func TestInspector_IF_041(t *testing.T) {
	var l Lang
	var _ spec.Inspector = l
	if !l.InspectsInlineTests() {
		t.Fatal("expected Rust to declare InspectsInlineTests() == true")
	}

	t.Run("standalone_tests_assertions_trivial_skip_mock", func(t *testing.T) {
		src := []byte(`
use crate::store::mock::FakeStore;
use crate::store::MockDb;
use std::collections::HashMap;

#[test]
#[allow(non_snake_case)]
fn save_IF_002() {
    let got = run();
    assert_eq!(got, 42);
    assert_ne!(got, 0);
    debug_assert!(got > 0);
    assert_matches!(got, 42);
}

#[test]
fn trivial_AC_084_1_E1() {
    assert!(true);
    assert!(1 == 1);
    assert_eq!(1, 1);
    assert_eq!(got, got);
    debug_assert_ne!(x, x);
}

#[test]
#[should_panic(expected = "boom")]
fn panic_ok_AC_084_1_N1() {
    trigger();
}

#[tokio::test]
#[ignore = "flaky"]
async fn skipped_AC_084_1_E3() {
    // assert_eq!(a, b);
    let _ = "assert!(x)";
    let _ = r#"assert_eq!(a, b)"#;
}
`)
		got := l.Tests("src/store_test.rs", src)
		if len(got) != 4 {
			t.Fatalf("got %d tests, want 4: %+v", len(got), got)
		}
		// save_IF_002: 4 non-trivial assertions + 2 mock imports
		if got[0].Name != "save_IF_002" || len(got[0].Assertions) != 4 {
			t.Fatalf("test[0] = %+v", got[0])
		}
		for _, a := range got[0].Assertions {
			if a.Trivial {
				t.Errorf("expected non-trivial assertion, got %+v", a)
			}
		}
		wantMocks := []string{"crate::store::mock::FakeStore", "crate::store::MockDb"}
		if !reflect.DeepEqual(got[0].Mocks, wantMocks) {
			t.Errorf("mocks = %v, want %v", got[0].Mocks, wantMocks)
		}
		// trivial_AC_084_1_E1: 5 trivial assertions
		if got[1].Name != "trivial_AC_084_1_E1" || len(got[1].Assertions) != 5 {
			t.Fatalf("test[1] = %+v", got[1])
		}
		for _, a := range got[1].Assertions {
			if !a.Trivial {
				t.Errorf("expected trivial assertion, got %+v", a)
			}
		}
		// panic_ok_AC_084_1_N1: #[should_panic] counts as non-trivial assertion
		if got[2].Name != "panic_ok_AC_084_1_N1" || len(got[2].Assertions) != 1 || got[2].Assertions[0].Trivial {
			t.Fatalf("test[2] = %+v", got[2])
		}
		// skipped_AC_084_1_E3: skipped=true, 0 assertions (comments/strings ignored)
		if got[3].Name != "skipped_AC_084_1_E3" || !got[3].Skipped || len(got[3].Assertions) != 0 {
			t.Fatalf("test[3] = %+v", got[3])
		}
	})

	t.Run("inline_cfg_test_only_inside_cfg_block", func(t *testing.T) {
		src := []byte(`
pub fn normal_fn() {
    assert!(true);
}

#[test]
fn stray_outside_cfg_test() {
    assert_eq!(1, 1);
}

#[cfg(test)]
mod tests {
    use super::mock;

    #[test]
    #[allow(non_snake_case)]
    fn inline_IF_002() {
        let v = compute();
        assert_eq!(v, 7);
    }

    #[test]
    fn inline_empty_AC_084_1_E1() {}
}
`)
		got := l.Tests("src/store.rs", src)
		if len(got) != 2 {
			t.Fatalf("got %d inline tests, want 2: %+v", len(got), got)
		}
		if got[0].Name != "inline_IF_002" || len(got[0].Assertions) != 1 || got[0].Assertions[0].Trivial {
			t.Fatalf("inline[0] = %+v", got[0])
		}
		if !reflect.DeepEqual(got[0].Mocks, []string{"self::mock"}) {
			t.Errorf("inline mocks = %v, want [self::mock]", got[0].Mocks)
		}
		if got[1].Name != "inline_empty_AC_084_1_E1" || len(got[1].Assertions) != 0 {
			t.Fatalf("inline[1] = %+v", got[1])
		}
	})

	t.Run("non_test_source_without_cfg_test_returns_nil", func(t *testing.T) {
		src := []byte("pub fn add(a: i32, b: i32) -> i32 { a + b }\n")
		if got := l.Tests("src/lib.rs", src); len(got) != 0 {
			t.Fatalf("expected no tests, got %+v", got)
		}
	})

	t.Run("raw_string_and_top_level_cmp_regressions", func(t *testing.T) {
		src := []byte(`#![cfg(test)]

#[should_panic]
#[test]
fn bare_panic_AC_084_1_N1() {
    trigger();
}

#[ignore]
#[test]
fn bare_ignore_raw_valid_AC_084_1_N1() {
    assert!(r#"a"# == got || got == r#"b"#);
    assert!(r"prefix" == got || got == "suffix");
    assert_eq!(r#"hello "#.to_owned() + &name + "!", "hello world!");
    assert!(flag && ok == flag && ok);
}

#[test]
fn trivial_edge_cases_AC_084_1_E1() {
    assert!("a<b" == "a<b");
    assert!(foo::<i32>() == foo::<i32>());
    assert!(1 == 1 && 2 == 2);
    assert!(!false);
    assert_eq!((got), got);
    assert_eq!((1), 1);
    assert_matches!((42), 42);
    assert_eq!(r#"same"#, r#"same"#);
}
`)
		got := l.Tests("src/extra.rs", src)
		if len(got) != 3 {
			t.Fatalf("got %d tests, want 3: %+v", len(got), got)
		}
		if got[0].Name != "bare_panic_AC_084_1_N1" || len(got[0].Assertions) != 1 || got[0].Assertions[0].Trivial {
			t.Fatalf("got[0] = %+v", got[0])
		}
		if got[1].Name != "bare_ignore_raw_valid_AC_084_1_N1" || !got[1].Skipped || len(got[1].Assertions) != 4 {
			t.Fatalf("got[1] = %+v", got[1])
		}
		for _, a := range got[1].Assertions {
			if a.Trivial {
				t.Errorf("expected non-trivial assertion for raw string/logical expr, got %+v", a)
			}
		}
		if got[2].Name != "trivial_edge_cases_AC_084_1_E1" || len(got[2].Assertions) != 8 {
			t.Fatalf("got[2] = %+v", got[2])
		}
		for _, a := range got[2].Assertions {
			if !a.Trivial {
				t.Errorf("expected trivial assertion, got %+v", a)
			}
		}
	})
}
