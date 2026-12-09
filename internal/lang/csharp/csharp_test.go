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

    public void Helper() {}
}
`
	names := l.TestNames([]byte(src))
	want := []string{"Init_AC_001_1_N1", "Save_IF_002", "Load_IF_003"}
	if !slices.Equal(names, want) {
		t.Fatalf("TestNames = %v, want %v", names, want)
	}

	p := l.Pack()
	if p.Runner != "windows-latest" || !strings.Contains(p.Test, "junit") ||
		!strings.Contains(p.Format.Cmd, "dotnet format --verify-no-changes") ||
		!strings.Contains(p.Lint.Cmd, "dotnet build -warnaserror") ||
		!strings.HasPrefix(p.Mutation.Cmd, "dotnet-stryker") {
		t.Fatalf("Pack: %+v", p)
	}
}
