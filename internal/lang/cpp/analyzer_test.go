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

func TestAnchors_DomainEvents_IF_035(t *testing.T) {
	src := []byte(`// harness:EVT-01
struct OrderCreated {
    std::string order_id; // 订单号
    std::string tag = "a}b";
    int64_t amount;
};

// harness:EVT-02
typedef struct {
    const char* payment_id;
    int64_t cents;
} PaymentSettled;

// harness:EVT-03
template <typename T>
class Envelope : public Base<int> {
public:
    T payload;
};

// harness:EVT-04
using OrderId = std::string;
`)
	got := (Lang{}).Anchors("include/events.hpp", src)
	want := []spec.Decl{
		{ID: "EVT-01", File: "include/events.hpp", Line: 1, Signature: `struct OrderCreated { std::string order_id; std::string tag = "a}b"; int64_t amount; }`},
		{ID: "EVT-02", File: "include/events.hpp", Line: 8, Signature: "typedef struct { const char* payment_id; int64_t cents; } PaymentSettled"},
		{ID: "EVT-03", File: "include/events.hpp", Line: 14, Signature: "template <typename T> class Envelope : public Base<int> { public: T payload; }"},
		{ID: "EVT-04", File: "include/events.hpp", Line: 21, Signature: "using OrderId = std::string"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("C/C++ EVT 锚点不符：\n got %+v\nwant %+v", got, want)
	}
	same := (Lang{}).Anchors("include/events.hpp", []byte("// harness:EVT-01\nstruct OrderCreated { /* c */ std::string order_id; std::string tag = \"a}b\"; int64_t amount; };\n"))
	if same[0].Signature != want[0].Signature {
		t.Fatalf("仅改注释与空白签名不应变化：%q", same[0].Signature)
	}
	diff := (Lang{}).Anchors("include/events.hpp", []byte("// harness:EVT-01\nstruct OrderCreated { std::string order_id; double amount; };\n"))
	if diff[0].Signature == want[0].Signature {
		t.Fatalf("字段变更后签名必须变化：%q", diff[0].Signature)
	}
	nonDecl := (Lang{}).Anchors("include/events.hpp", []byte("// harness:EVT-05\nint x = 1;\n"))
	if len(nonDecl) != 1 || nonDecl[0].Signature != "" {
		t.Fatalf("非类型声明锚点应返回空签名：%+v", nonDecl)
	}
}
