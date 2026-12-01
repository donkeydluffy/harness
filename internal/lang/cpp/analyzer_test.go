package cpp

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Analyzer = Lang{}

func TestImports_IF_035(t *testing.T) {
	src := []byte(`#include <vector>
#include "mod1/a.h"
  #  include "local.h"
// #include "commented.h"
/* #include "blocked.h" */
const char* s = "#include \"fake.h\"";
#include MACRO_HEADER
`)
	var got []string
	var lines []int
	for _, im := range (Lang{}).Imports(src) {
		got = append(got, im.Path)
		lines = append(lines, im.Line)
	}
	if want := []string{"mod1/a.h", "local.h"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("imports %v, want %v", got, want)
	}
	if !reflect.DeepEqual(lines, []int{2, 3}) {
		t.Fatalf("lines %v", lines)
	}
}

func TestResolve_IF_035(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"src/mod1/a.h", "src/mod2/local.h", "src/mod2/b.cc", "include/shared.h"} {
		os.MkdirAll(filepath.Join(dir, filepath.Dir(f)), 0o755)
		os.WriteFile(filepath.Join(dir, f), []byte("\n"), 0o644)
	}
	from := "src/mod2/b.cc"
	for in, want := range map[string]string{"local.h": "src/mod2", "../mod1/a.h": "src/mod1", "src/mod1/a.h": "src/mod1", "include/shared.h": "include"} {
		if got, ok := (Lang{}).Resolve(dir, from, in); !ok || got != want {
			t.Errorf("Resolve(%q) = %q %v，want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"vector", "missing.h", "../../../x.h"} {
		if got, ok := (Lang{}).Resolve(dir, from, in); ok {
			t.Errorf("%s 不应解析为仓库内路径：%q", in, got)
		}
	}
}

func TestAnchors_IF_035(t *testing.T) {
	src := []byte(`#include "a.h"

// harness:IF-001
int save(const char* data,
         size_t n);

// harness:IF-002
// 说明
static std::vector<int> load(const std::string& id) {
    return {};
}

// harness:IF-003
struct Point {
    int x;
};

// harness:IF-004
typedef void (*Handler)(int code);

// harness:IF-005
template <typename T>
class Box : public Base {
};

// harness:IF-006

int x = 1;

// harness:IF-007
return compute(1);
`)
	got := (Lang{}).Anchors("src/a.cc", src)
	f := "src/a.cc"
	want := []spec.Decl{
		{ID: "IF-001", File: f, Line: 3, Signature: "int save(const char* data, size_t n)"},
		{ID: "IF-002", File: f, Line: 7, EntryLine: 10, Signature: "static std::vector<int> load(const std::string& id)"},
		{ID: "IF-003", File: f, Line: 13, Signature: "struct Point"},
		{ID: "IF-004", File: f, Line: 18, Signature: "typedef void (*Handler)(int code)"},
		{ID: "IF-005", File: f, Line: 21, Signature: "template <typename T> class Box : public Base"},
		{ID: "IF-006", File: f, Line: 26},
		{ID: "IF-007", File: f, Line: 30},
	}
	if !reflect.DeepEqual(got, want) {
		for _, d := range got {
			t.Logf("%+v", d)
		}
		t.Fatal("anchors 不符")
	}
}
