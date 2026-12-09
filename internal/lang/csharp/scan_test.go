package csharp

import (
	"strings"
	"testing"
)

func TestCommentsCSAndXAML_IF_003(t *testing.T) {
	csSrc := `// line TODO
/// xml doc
var a = "// TODO in normal";
var b = @"// TODO in verbatim ""quoted""";
var c = $"// TODO in interpolated {a}";
var d = $@"// TODO in verbatim interpolated";
var e = """
// TODO in raw string
/* also not a comment */
""";
/* block
   comment */
`
	cs := (Lang{}).Comments([]byte(csSrc))
	if len(cs) != 3 || cs[0].Line != 1 || cs[1].Line != 2 || cs[2].Line != 11 {
		t.Fatalf("C# comments: %+v", cs)
	}
	stripped := code([]byte(csSrc))
	if strings.Contains(stripped, "TODO") {
		t.Fatalf("strings/comments should be blanked:\n%s", stripped)
	}

	xamlSrc := `<Window x:Class="App.MainWindow">
  <!-- TODO in xaml -->
  <Grid Margin="0" />
  <!-- multi
       line -->
</Window>
`
	xcs := (Lang{}).Comments([]byte(xamlSrc))
	if len(xcs) != 2 || xcs[0].Line != 2 || !strings.Contains(xcs[0].Text, "TODO in xaml") || xcs[1].Line != 4 {
		t.Fatalf("XAML comments: %+v", xcs)
	}
}
