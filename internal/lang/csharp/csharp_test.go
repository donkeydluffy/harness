package csharp

import (
	"slices"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func TestCSharpLangAndPack_IF_003(t *testing.T) {
	l := Lang{}
	if l.Name() != "csharp" || !slices.Equal(l.Extensions(), []string{".cs", ".xaml", ".csproj"}) {
		t.Fatalf("name/ext: %s %v", l.Name(), l.Extensions())
	}

	cases := []struct {
		path string
		src  string
		want spec.TestKind
	}{
		{"src/App/MainWindow.cs", "class MainWindow {}", spec.NotTest},
		{"src/App/MainWindow.xaml", "<Window />", spec.NotTest},
		{"src/App/App.csproj", "<Project />", spec.NotTest},
		{"tests/App.IntegrationTests/InitTests.cs", "[Fact] public void Init_AC_001_1_N1() {}", spec.Integration},
		{"tests/Core.Tests/StoreTests.cs", "[TestMethod] public void Save_IF_002() {}", spec.Unit},
		{"Custom/Checks.cs", "[Fact] public void HelperCheck() {}", spec.Unit},
		{"Custom/NUnitChecks.cs", "[NUnit.Framework.Test] public void NUnitCheck() {}", spec.Unit},
		{"Custom/FixtureOnly.cs", "[TestFixture] public class HelperClass {}", spec.NotTest},
	}
	for _, tc := range cases {
		if got := l.TestKind(tc.path, []byte(tc.src)); got != tc.want {
			t.Errorf("TestKind(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}

	src := `using Xunit;
public class StoreTests {
    // [Fact] public void IgnoredComment() {}
    [Fact]
    public void Init_AC_001_1_N1() {
        var s = "[Fact] public void IgnoredString() {}";
    }

    [Theory]
    [InlineData(1)]
    public async Task<bool> Save_IF_002(int x) { return true; }

    [TestMethod("ms")]
    public void Load_IF_003() {}

    [DataTestMethod]
    [DataRow(1)]
    public void Row_IF_004(int x) {}

    [NUnit.Framework.Test]
    public void NUnit_AC_086_1_N1() {}

    [TestAttribute]
    public void NUnitAttr_AC_086_1_N2() {}

    [TestCase(1)]
    [TestCase(2)]
    public void NUnitCase_AC_086_1_N3(int n) {}

    [TestCaseSource(nameof(Cases))]
    public void NUnitSource_AC_086_1_N4(int n) {}

    [FactAttribute]
    public void FactAttr_AC_086_1_N5() {}

    [global::Xunit.Fact]
    public void GlobalFact_AC_086_1_N6() {}

    [Theory]
    [InlineData(new[] { 1, 2 })]
    public async Task<(int, int)> ArrayTuple_AC_086_1_N7(int[] arr) { return (1, 2); }

    [Category(nameof(StoreTests)), Test]
    public void Combined_AC_086_1_N8() {}

    public void Helper() {}
}
`
	names := l.TestNames([]byte(src))
	want := []string{
		"Init_AC_001_1_N1", "Save_IF_002", "Load_IF_003", "Row_IF_004",
		"NUnit_AC_086_1_N1", "NUnitAttr_AC_086_1_N2", "NUnitCase_AC_086_1_N3", "NUnitSource_AC_086_1_N4", "FactAttr_AC_086_1_N5",
		"GlobalFact_AC_086_1_N6", "ArrayTuple_AC_086_1_N7", "Combined_AC_086_1_N8",
	}
	if !slices.Equal(names, want) {
		t.Fatalf("TestNames = %v, want %v", names, want)
	}
	if got := l.TestKind("src/App/Lookup.cs", []byte("public class Lookup { int F(int[] a, int Test) => a[Test]; }\n")); got != spec.NotTest {
		t.Fatalf("indexer [Test] should be NotTest, got %v", got)
	}

	p := l.Pack()
	if p.Runner != "windows-latest" || !strings.Contains(p.Test, "junit") ||
		!strings.Contains(p.Format.Cmd, "dotnet format --verify-no-changes") ||
		!strings.Contains(p.Lint.Cmd, "dotnet build -warnaserror") ||
		!strings.HasPrefix(p.Mutation.Cmd, "dotnet-stryker") {
		t.Fatalf("Pack: %+v", p)
	}
}
