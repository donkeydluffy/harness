package python

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Analyzer = Lang{}

func TestImports_IF_035(t *testing.T) {
	src := []byte(`"""模块说明。

import not_an_import
"""
import os
import mod1.a, mod2 as m2
from mod1.a import f
from . import sibling
from ..pkg.x import (
    y,
    z,
)
# import commented
s = "from fake import x"
mod = importlib.import_module(name)


def g():
    import lazy.mod
`)
	var got []string
	var lines []int
	for _, im := range (Lang{}).Imports(src) {
		got = append(got, im.Path)
		lines = append(lines, im.Line)
	}
	want := []string{"os", "mod1.a", "mod2", "mod1.a", ".", "..pkg.x", "lazy.mod"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("imports %v, want %v", got, want)
	}
	if !reflect.DeepEqual(lines, []int{5, 6, 6, 7, 8, 9, 19}) {
		t.Fatalf("lines %v", lines)
	}
}

func TestResolve_IF_035(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"mod1/a.py", "mod1/__init__.py", "src/mod2/b.py", "src/mod3/c/__init__.py", "pkg/x/y.py"} {
		os.MkdirAll(filepath.Join(dir, filepath.Dir(f)), 0o755)
		os.WriteFile(filepath.Join(dir, f), []byte("\n"), 0o644)
	}
	from := "src/mod2/b.py"
	for in, want := range map[string]string{
		"mod1.a": "mod1", "mod1": "mod1", "mod2.b": "src/mod2", "mod3.c": "src/mod3/c", ".": "src/mod2", ".b": "src/mod2", "..mod3.c": "src/mod3/c",
	} {
		if got, ok := (Lang{}).Resolve(dir, from, in); !ok || got != want {
			t.Errorf("Resolve(%q) = %q %v，want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"os", "requests.api", "...outside", "mod1.missing"} {
		if got, ok := (Lang{}).Resolve(dir, from, in); ok {
			t.Errorf("%s 不应解析为仓库内路径：%q", in, got)
		}
	}
}

func TestAnchors_IF_035(t *testing.T) {
	src := []byte(`import os


# harness:IF-001
def save(data: bytes,
         path: str = "a:b") -> dict[str, int]:
    """说明。"""
    return {}


# harness:IF-002
# 第二行说明
@dataclass(frozen=True)
class Record(Base):
    id: str


class Svc:
    # harness:IF-003
    async def fetch(self, n: int) -> None: return None

# harness:IF-004

x = 1
`)
	got := (Lang{}).Anchors("src/a.py", src)
	want := []spec.Decl{
		{ID: "IF-001", File: "src/a.py", Line: 4, EntryLine: 7, Signature: `def save(data: bytes, path: str = "a:b") -> dict[str, int]`},
		{ID: "IF-002", File: "src/a.py", Line: 11, Signature: "@dataclass(frozen=True) class Record(Base)"},
		{ID: "IF-003", File: "src/a.py", Line: 19, EntryLine: 20, Signature: "async def fetch(self, n: int) -> None"},
		{ID: "IF-004", File: "src/a.py", Line: 22},
	}
	if !reflect.DeepEqual(got, want) {
		for _, d := range got {
			t.Logf("%+v", d)
		}
		t.Fatal("anchors 不符")
	}
}

func TestAnchors_DomainEvents_IF_035(t *testing.T) {
	src := []byte(`# harness:EVT-01
@dataclass(frozen=True)
class OrderCreated:
    """订单已创建事件。
详细说明顶格写也不应截断字段体。
    """
    order_id: str  # 订单号
    meta: dict[
        str,
        int,
    ]
    currency: str = "CNY"


# harness:EVT-02
class Heartbeat: pass

# harness:EVT-03
class RawDocEvent(TypedDict):
    r"""原始文档字符串不应进入签名。"""
    event_id: str

def unrelated():
    return 1
`)
	got := (Lang{}).Anchors("src/events.py", src)
	want := []spec.Decl{
		{ID: "EVT-01", File: "src/events.py", Line: 1, Signature: `@dataclass(frozen=True) class OrderCreated: order_id: str; meta: dict[ str, int, ]; currency: str = "CNY"`},
		{ID: "EVT-02", File: "src/events.py", Line: 15, Signature: "class Heartbeat: pass"},
		{ID: "EVT-03", File: "src/events.py", Line: 18, Signature: "class RawDocEvent(TypedDict): event_id: str"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Python EVT 锚点不符：\n got %+v\nwant %+v", got, want)
	}
	// 仅改注释、文档字符串、空行与字段内空白签名不变；新增字段签名变化。
	same := (Lang{}).Anchors("src/events.py", []byte("# harness:EVT-01\n@dataclass(frozen=True)\nclass OrderCreated:\n    order_id:   str\n\n    meta: dict[\n        str,\n        int,\n    ]\n    currency: str = \"CNY\"\n"))
	if same[0].Signature != want[0].Signature {
		t.Fatalf("仅改注释、docstring 与空白签名不应变化：\n got %q\nwant %q", same[0].Signature, want[0].Signature)
	}
	diff := (Lang{}).Anchors("src/events.py", []byte("# harness:EVT-01\n@dataclass(frozen=True)\nclass OrderCreated:\n    order_id: str\n    amount: int\n"))
	if diff[0].Signature == want[0].Signature {
		t.Fatalf("字段变更后签名必须变化：%q", diff[0].Signature)
	}
}
