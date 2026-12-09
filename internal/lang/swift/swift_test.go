package swift

import (
	"slices"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func TestSwiftLangAndPack_IF_003(t *testing.T) {
	l := Lang{}
	if l.Name() != "swift" || !slices.Equal(l.Extensions(), []string{".swift"}) {
		t.Fatalf("name/ext: %s %v", l.Name(), l.Extensions())
	}
	cases := []struct {
		path string
		want spec.TestKind
	}{
		{"Sources/App/View.swift", spec.NotTest},
		{"Package.swift", spec.NotTest},
		{"Tests/CoreTests/StoreTests.swift", spec.Unit},
		{"Tests/AppIntegrationTests/AppTests.swift", spec.Integration},
		{"apps/apple/Tests/AppIntegrationTests/Flow.swift", spec.Integration},
		{"apps/apple/Tests/UnitTests/CalcTests.swift", spec.Unit},
	}
	for _, tc := range cases {
		if got := l.TestKind(tc.path, nil); got != tc.want {
			t.Errorf("TestKind(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}

	src := `import Testing
import XCTest

final class AppTests: XCTestCase {
    // func testIgnoredInComment() {}
    func test_AC_001_1_N1() {
        let s = "func testIgnoredInString() {}"
        _ = s
    }
    func helper() {}
}

@Test("save interface")
@MainActor
public func save_IF_002() async throws {}

@Test
func anotherCase() {}
`
	names := l.TestNames([]byte(src))
	for _, want := range []string{"test_AC_001_1_N1", "save_IF_002", "anotherCase"} {
		if !slices.Contains(names, want) {
			t.Errorf("missing test name %q in %v", want, names)
		}
	}
	for _, bad := range []string{"testIgnoredInComment", "testIgnoredInString", "helper"} {
		if slices.Contains(names, bad) {
			t.Errorf("unexpected test name %q in %v", bad, names)
		}
	}

	p := l.Pack()
	if p.Runner != "macos-latest" || p.Mutation.Cmd != "" {
		t.Fatalf("Pack runner/mutation: %+v", p)
	}
	if !strings.Contains(p.Test, "swift test --xunit-output") ||
		!strings.Contains(p.Format.Cmd, "swift format lint --strict") ||
		!strings.Contains(p.Lint.Cmd, "swiftlint lint --strict") {
		t.Fatalf("Pack commands: %+v", p)
	}
}
