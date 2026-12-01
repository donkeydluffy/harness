package java

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Analyzer = Lang{}

func TestImports_IF_035(t *testing.T) {
	src := []byte(`package com.acme.mod2;

import java.util.List;
import com.acme.mod1.A;
import com.acme.mod3.*;
import static com.acme.mod1.A.helper;
// import com.acme.commented.X;
/* import com.acme.blocked.Y; */
String s = "import com.acme.fake.Z;";
import com.acme.kt.Fn as F
`)
	var got []string
	var lines []int
	for _, im := range (Lang{}).Imports(src) {
		got = append(got, im.Path)
		lines = append(lines, im.Line)
	}
	want := []string{"java.util.List", "com.acme.mod1.A", "com.acme.mod3.*", "com.acme.mod1.A.helper", "com.acme.kt.Fn"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("imports %v, want %v", got, want)
	}
	if !reflect.DeepEqual(lines, []int{3, 4, 5, 6, 10}) {
		t.Fatalf("lines %v", lines)
	}
}

func TestResolve_IF_035(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"src/main/java/com/acme/mod1/A.java", "src/main/java/com/acme/mod3/C.java", "src/main/kotlin/com/acme/kt/util.kt", "lib/x/B.java"} {
		os.MkdirAll(filepath.Join(dir, filepath.Dir(f)), 0o755)
		os.WriteFile(filepath.Join(dir, f), []byte("\n"), 0o644)
	}
	from := "src/main/java/com/acme/mod2/B.java"
	for in, want := range map[string]string{
		"com.acme.mod1.A":        "src/main/java/com/acme/mod1",
		"com.acme.mod1.A.Inner":  "src/main/java/com/acme/mod1",
		"com.acme.mod1.A.helper": "src/main/java/com/acme/mod1",
		"com.acme.mod3.*":        "src/main/java/com/acme/mod3",
		"com.acme.kt.fn":         "src/main/kotlin/com/acme/kt",
		"lib.x.B":                "lib/x",
	} {
		if got, ok := (Lang{}).Resolve(dir, from, in); !ok || got != want {
			t.Errorf("Resolve(%q) = %q %v，want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"java.util.List", "com.google.Foo", "com.acme.missing.*", "com.Foo"} {
		if got, ok := (Lang{}).Resolve(dir, from, in); ok {
			t.Errorf("%s 不应解析为仓库内路径：%q", in, got)
		}
	}
}

func TestAnchors_IF_035(t *testing.T) {
	src := []byte(`package com.acme;

public class Api {
    // harness:IF-001
    @Override
    public List<String> find(String id,
                             Map<String, Integer> opts)
            throws IOException {
        return List.of();
    }

    // harness:IF-002
    // 说明
    public interface Store extends Base<String> {
        void save(byte[] b);
    }

    // harness:IF-003
    abstract int size();

    // harness:IF-004

    int x = 1;

    // harness:IF-005
    return compute(1);
}
`)
	got := (Lang{}).Anchors("src/main/java/com/acme/Api.java", src)
	f := "src/main/java/com/acme/Api.java"
	want := []spec.Decl{
		{ID: "IF-001", File: f, Line: 4, EntryLine: 9, Signature: "@Override public List<String> find(String id, Map<String, Integer> opts) throws IOException"},
		{ID: "IF-002", File: f, Line: 12, Signature: "public interface Store extends Base<String>"},
		{ID: "IF-003", File: f, Line: 18, Signature: "abstract int size()"},
		{ID: "IF-004", File: f, Line: 21},
		{ID: "IF-005", File: f, Line: 25},
	}
	if !reflect.DeepEqual(got, want) {
		for _, d := range got {
			t.Logf("%+v", d)
		}
		t.Fatal("anchors 不符")
	}
	kt := []byte(`// harness:IF-006
data class Point(val x: Int, val y: Int)

// harness:IF-007
suspend fun load(id: String): Point =
    Point(1, 2)

// harness:IF-008
fun <T> keep(v: T): T {
    return v
}
`)
	got = (Lang{}).Anchors("a.kt", kt)
	want = []spec.Decl{
		{ID: "IF-006", File: "a.kt", Line: 1, Signature: "data class Point(val x: Int, val y: Int)"},
		{ID: "IF-007", File: "a.kt", Line: 4, Signature: "suspend fun load(id: String): Point"},
		{ID: "IF-008", File: "a.kt", Line: 8, EntryLine: 10, Signature: "fun <T> keep(v: T): T"},
	}
	if !reflect.DeepEqual(got, want) {
		for _, d := range got {
			t.Logf("%+v", d)
		}
		t.Fatal("kotlin anchors 不符")
	}
}
