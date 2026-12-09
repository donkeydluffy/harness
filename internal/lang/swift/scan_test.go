package swift

import (
	"strings"
	"testing"
)

func TestComments_IF_003(t *testing.T) {
	src := `// line comment
/// doc comment
let a = "// TODO not a comment"
let b = """
// TODO in multiline
/* not a block comment */
"""
let c = #"// TODO in raw "quote" string"#
let d = ##"""
/* TODO in raw multiline */
"""##
/* outer
   /* nested TODO */
   still outer */
func f() {}
`
	cs := (Lang{}).Comments([]byte(src))
	if len(cs) != 3 {
		t.Fatalf("want 3 comments, got %d: %+v", len(cs), cs)
	}
	if cs[0].Line != 1 || cs[1].Line != 2 || cs[2].Line != 12 {
		t.Fatalf("unexpected comment lines: %+v", cs)
	}
	if !strings.Contains(cs[2].Text, "nested TODO") {
		t.Fatalf("nested block comment not captured: %q", cs[2].Text)
	}
	stripped := code([]byte(src))
	if strings.Contains(stripped, "TODO") {
		t.Fatalf("stripped code should blank comments and strings:\n%s", stripped)
	}
	if !strings.Contains(stripped, "func f()") {
		t.Fatalf("stripped code lost func declaration:\n%s", stripped)
	}
}
