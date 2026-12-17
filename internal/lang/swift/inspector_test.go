package swift

import (
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func TestInspector_IF_041(t *testing.T) {
	var l Lang
	var _ spec.Inspector = l

	src := []byte(`
import XCTest
import Testing
@testable import Core
@testable import MockCore
import storeMock

protocol FakeClient {
    func testConnection() -> Bool
}

final class StoreTests: XCTestCase {
    func testSave_IF_002() throws {
        let got = try XCTUnwrap(run())
        XCTAssertEqual(got, 42)
        XCTAssertEqual("\(got)", "42")
        XCTAssertTrue(#"a"# == got || got == #"b"#)
        XCTAssertTrue(flag && ok == flag && ok)
        XCTAssertThrowsError(try bad())
        XCTFail("manual")
    }

    func testTrivial_AC_084_2_E1() {
        XCTAssertTrue(true)
        XCTAssertTrue(!false)
        XCTAssertEqual((got), got)
        XCTAssertEqual(1, 1)
        XCTAssertNil(nil)
        _ = try? XCTUnwrap(nil)
    }

    func testSkipAndFakeComments_AC_084_2_E3() throws {
        try XCTSkipIf(cond, "not ready")
        /* outer /* XCTAssertEqual(a, b) */ */
        // XCTSkip("fake")
        let _ = """
        XCTAssertTrue(ok)
        throw XCTSkip("in multiline")
        """
        let _ = #"XCTAssertEqual(a, b) XCTSkipUnless(x)"#
    }
}

@Test("valid swift testing", arguments: [UserStatus.disabled])
@MainActor
package func saveTesting_IF_002<T: Equatable>(_ x: T) async throws {
    let v = fetch()
    #expect(v == 1 && v != 0)
    #require(v != 0)
    #expect(throws: MyError.self) { try bad() }
}

@Test
func trivialTesting_AC_084_2_E1() {
    #expect(1 == 1)
    #expect(1 == 1 && 2 == 2)
    #expect(got == got)
    #expect("a<b" == "a<b")
}

@Test(.disabled("wip"))
func disabledTesting_AC_084_2_E3() {
    Issue.record("boom")
}

@Test
func testDedup_AC_084_2_N1() throws {
    try XCTSkipUnless(ready)
    XCTAssertNotNil(fetch())
}
`)
	got := l.Tests("Tests/CoreTests/StoreTests.swift", src)
	if len(got) != 7 {
		t.Fatalf("got %d tests, want 7 (protocol decl excluded, @Test+test* deduped): %+v", len(got), got)
	}
	wantMocks := []string{"MockCore", "storeMock"}
	if !reflect.DeepEqual(got[0].Mocks, wantMocks) {
		t.Fatalf("mocks = %v, want %v", got[0].Mocks, wantMocks)
	}
	if got[0].Name != "testSave_IF_002" || len(got[0].Assertions) != 7 {
		t.Fatalf("test[0] = %+v", got[0])
	}
	for _, a := range got[0].Assertions {
		if a.Trivial {
			t.Errorf("expected non-trivial assertion in testSave_IF_002, got %+v", a)
		}
	}
	if got[1].Name != "testTrivial_AC_084_2_E1" || len(got[1].Assertions) != 6 {
		t.Fatalf("test[1] = %+v", got[1])
	}
	for _, a := range got[1].Assertions {
		if !a.Trivial {
			t.Errorf("expected trivial assertion in testTrivial, got %+v", a)
		}
	}
	if got[2].Name != "testSkipAndFakeComments_AC_084_2_E3" || !got[2].Skipped || len(got[2].Assertions) != 0 {
		t.Fatalf("test[2] = %+v", got[2])
	}
	// saveTesting_IF_002: arguments: [UserStatus.disabled] must NOT mark Skipped
	if got[3].Name != "saveTesting_IF_002" || got[3].Skipped || len(got[3].Assertions) != 3 {
		t.Fatalf("test[3] = %+v", got[3])
	}
	for _, a := range got[3].Assertions {
		if a.Trivial {
			t.Errorf("expected non-trivial assertion in @Test, got %+v", a)
		}
	}
	if got[4].Name != "trivialTesting_AC_084_2_E1" || len(got[4].Assertions) != 4 {
		t.Fatalf("test[4] = %+v", got[4])
	}
	for _, a := range got[4].Assertions {
		if !a.Trivial {
			t.Errorf("expected trivial assertion in trivialTesting, got %+v", a)
		}
	}
	if got[5].Name != "disabledTesting_AC_084_2_E3" || !got[5].Skipped || len(got[5].Assertions) != 1 || got[5].Assertions[0].Trivial {
		t.Fatalf("test[5] = %+v", got[5])
	}
	if got[6].Name != "testDedup_AC_084_2_N1" || !got[6].Skipped || len(got[6].Assertions) != 1 || got[6].Assertions[0].Trivial {
		t.Fatalf("test[6] = %+v", got[6])
	}
}
