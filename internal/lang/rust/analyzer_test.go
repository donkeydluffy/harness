package rust

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func TestImports_IF_035(t *testing.T) {
	src := `use std::fmt;
use crate::store::Db;
pub use self::model::{Item as It, Kind};
use super::{
    api::{self, Handler},
    util::*,
    self,
};
use ::core_lib::X;
// use crate::commented::Y;
const S: &str = "use crate::in_string::Z;";
mod config;
pub(crate) mod http;
mod inline { use crate::inner::W; }
fn f() { use crate::local::V; }
`
	got := Lang{}.Imports([]byte(src))
	want := []spec.Import{
		{Path: "std::fmt", Line: 1},
		{Path: "crate::store::Db", Line: 2},
		{Path: "self::model::Item", Line: 3},
		{Path: "self::model::Kind", Line: 3},
		{Path: "super::api", Line: 5},
		{Path: "super::util", Line: 6},
		{Path: "super", Line: 7},
		{Path: "core_lib::X", Line: 9},
		{Path: "mod:config", Line: 12},
		{Path: "mod:http", Line: 13},
		{Path: "crate::inner::W", Line: 14},
		{Path: "crate::local::V", Line: 15},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Imports:\n got  %v\n want %v", got, want)
	}
}

// 内联模块中的 self、super 换算为相对文件模块的路径（T-153）。
func TestImportsInlineMod_IF_035(t *testing.T) {
	src := `use super::outer::A;

#[cfg(test)]
mod tests {
    use super::*;
    use super::store::Db;
    use super::super::api::Handler;
    use self::helper::H;
    const S: &str = "}";

    mod deep {
        use super::super::X;
        use super::Y;
    }
}

use super::after::B;
`
	got := Lang{}.Imports([]byte(src))
	want := []spec.Import{
		{Path: "super::outer::A", Line: 1},
		{Path: "self", Line: 5},
		{Path: "self::store::Db", Line: 6},
		{Path: "super::api::Handler", Line: 7},
		{Path: "self", Line: 8},
		{Path: "self::X", Line: 12},
		{Path: "self", Line: 13},
		{Path: "super::after::B", Line: 17},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Imports:\n got  %v\n want %v", got, want)
	}
}

func TestImportsAndResolve_InlineModDecl(t *testing.T) {
	src := `mod top;
mod tests {
    mod helper;
    pub mod deep {
        mod nested;
    }
}
`
	got := Lang{}.Imports([]byte(src))
	want := []spec.Import{
		{Path: "mod:top", Line: 1},
		{Path: "mod:tests/helper", Line: 3},
		{Path: "mod:tests/deep/nested", Line: 5},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("inline mod Imports:\n got  %v\n want %v", got, want)
	}
	root := writeTree(t, map[string]string{
		"Cargo.toml":                     "[package]\nname = \"demo\"\n",
		"src/store.rs":                   src,
		"src/store/helper.rs":            "// 同级同名文件，不应被内联模块误匹配\n",
		"src/store/tests/helper.rs":      "",
		"src/store/tests/deep/nested.rs": "",
		"src/store/tests/sub/mod.rs":     "",
	})
	for _, tc := range []struct {
		imp, want string
		ok        bool
	}{
		{"mod:tests/helper", "src/store/tests/helper.rs", true},
		{"mod:tests/deep/nested", "src/store/tests/deep/nested.rs", true},
		{"mod:tests/sub", "src/store/tests/sub/mod.rs", true},
		{"mod:tests/missing", "", false},
	} {
		gotPath, ok := (Lang{}).Resolve(root, "src/store.rs", tc.imp)
		if ok != tc.ok || gotPath != tc.want {
			t.Errorf("Resolve(%q) = (%q, %v), want (%q, %v)", tc.imp, gotPath, ok, tc.want, tc.ok)
		}
	}
	// 当仅存在同级 src/store/helper.rs 而不存在 src/store/tests/helper.rs 时，绝不能误解析为 src/store/helper.rs
	onlySibling := writeTree(t, map[string]string{
		"Cargo.toml":          "[package]\nname = \"demo\"\n",
		"src/store.rs":        src,
		"src/store/helper.rs": "",
	})
	if gotPath, ok := (Lang{}).Resolve(onlySibling, "src/store.rs", "mod:tests/helper"); ok {
		t.Fatalf("内联模块 mod helper; 不应误匹配同级文件：%s", gotPath)
	}
}

func TestModuleDecl_IF_035(t *testing.T) {
	src := "[workspace]\nmembers = [\"crates/*\"]\n\n[package]\nversion = \"0.1.0\"\nname = \"my-app\"\n\n[dependencies]\nname = \"x\"\n"
	if mod, line, ok := (Lang{}).ModuleDecl("crates/app/Cargo.toml", []byte(src)); !ok || mod != "my-app" || line != 6 {
		t.Errorf("ModuleDecl = %q %d %v", mod, line, ok)
	}
	if _, _, ok := (Lang{}).ModuleDecl("src/lib.rs", []byte(src)); ok {
		t.Error("非 Cargo.toml 不应返回模块声明")
	}
	if _, _, ok := (Lang{}).ModuleDecl("Cargo.toml", []byte("[workspace]\nmembers = []\n")); ok {
		t.Error("只有 [workspace] 的 Cargo.toml 没有模块声明")
	}
}

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, c := range files {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestResolve_IF_035(t *testing.T) {
	root := writeTree(t, map[string]string{
		"Cargo.toml":                   "[workspace]\nmembers = [\"crates/*\"]\n\n[workspace.dependencies]\nshared = { path = \"crates/shared\" }\nserde = \"1\"\n",
		"crates/api/Cargo.toml":        "[package]\nname = \"api\"\n\n[dependencies]\ncore-lib = { path = \"../core\", version = \"0.1\" }\nshared = { workspace = true }\nserde = { workspace = true }\n\n[dev-dependencies.fixtures]\npath = \"../fixtures\"\n",
		"crates/api/src/lib.rs":        "",
		"crates/api/src/api.rs":        "",
		"crates/api/src/store.rs":      "",
		"crates/api/src/store/db.rs":   "",
		"crates/api/src/model/mod.rs":  "",
		"crates/api/src/model/item.rs": "",
		"crates/core/src/lib.rs":       "",
		"crates/core/src/x.rs":         "",
		"crates/shared/src/lib.rs":     "",
		"crates/fixtures/src/lib.rs":   "",
		"crates/bin/Cargo.toml":        "[package]\nname = \"bin\"\n",
		"crates/bin/src/main.rs":       "",
		"crates/bin/src/a.rs":          "",
		"crates/nomod/Cargo.toml":      "[package]\nname = \"nomod\"\n",
		"crates/nomod/src/a.rs":        "",
	})
	cases := []struct {
		from, imp, want string
	}{
		{"crates/api/src/api.rs", "crate::store::Db", "crates/api/src/store.rs"},
		{"crates/api/src/api.rs", "crate::store::db::Conn", "crates/api/src/store/db.rs"},
		{"crates/api/src/api.rs", "crate::model::item::Item", "crates/api/src/model/item.rs"},
		{"crates/api/src/api.rs", "crate::model", "crates/api/src/model/mod.rs"},
		{"crates/api/src/api.rs", "crate::Config", "crates/api/src/lib.rs"},
		{"crates/api/src/store.rs", "self", "crates/api/src/store.rs"},
		{"crates/api/src/store.rs", "super::Config", "crates/api/src/lib.rs"},
		{"crates/bin/src/a.rs", "crate::Config", "crates/bin/src/main.rs"},
		{"crates/nomod/src/a.rs", "crate::Config", "crates/nomod/src"},
		{"crates/api/src/store.rs", "self::db::Conn", "crates/api/src/store/db.rs"},
		{"crates/api/src/store/db.rs", "super::super::api::Handler", "crates/api/src/api.rs"},
		{"crates/api/src/model/item.rs", "super::Kind", "crates/api/src/model/mod.rs"},
		{"crates/api/src/lib.rs", "mod:store", "crates/api/src/store.rs"},
		{"crates/api/src/lib.rs", "mod:model", "crates/api/src/model/mod.rs"},
		{"crates/api/src/store.rs", "mod:db", "crates/api/src/store/db.rs"},
		{"crates/api/src/api.rs", "core_lib::X", "crates/core/src/lib.rs"},
		{"crates/api/src/api.rs", "core_lib::x::Y", "crates/core/src/x.rs"},
		{"crates/api/src/api.rs", "shared::S", "crates/shared/src/lib.rs"},
		{"crates/api/src/api.rs", "fixtures::F", "crates/fixtures/src/lib.rs"},
	}
	for _, c := range cases {
		if got, ok := (Lang{}).Resolve(root, c.from, c.imp); !ok || got != c.want {
			t.Errorf("Resolve(%s, %s) = %q %v, want %q", c.from, c.imp, got, ok, c.want)
		}
	}
	for _, imp := range []string{"std::fmt", "serde::Serialize", "core::mem", "super::X", "mod:missing"} {
		if got, ok := (Lang{}).Resolve(root, "crates/api/src/lib.rs", imp); ok {
			t.Errorf("Resolve(%s) = %q，标准库、第三方 crate 与不存在的模块不应解析", imp, got)
		}
	}
	if _, ok := (Lang{}).Resolve(t.TempDir(), "src/lib.rs", "crate::a"); ok {
		t.Error("没有 Cargo.toml 时不应解析")
	}
}

func TestAnchors_IF_035(t *testing.T) {
	src := `use crate::model::Item;

// harness:IF-002
/// 保存条目。
#[must_use]
#[cfg_attr(feature = "x", inline)]
pub fn save(&self, item: Item) -> Result<(), Error> {
    let buf: [u8; 4] = [0; 4];
    Ok(())
}

// harness:IF-003
pub(crate) trait Store: Send {
    fn get(&self) -> Item;
}

// harness:IF-004
pub struct Pair(pub [u8; 2], u32);

/// harness:IF-005
pub unsafe extern "C" fn raw(p: *const u8) { unsafe_body() }

// harness:IF-006
fn private() {}

// harness:IF-007
pub type Id = u64;
`
	got := Lang{}.Anchors("src/store.rs", []byte(src))
	want := []spec.Decl{
		{ID: "IF-002", File: "src/store.rs", Line: 3, EntryLine: 8, Signature: "pub fn save(&self, item: Item) -> Result<(), Error>"},
		{ID: "IF-003", File: "src/store.rs", Line: 12, Signature: "pub(crate) trait Store: Send"},
		{ID: "IF-004", File: "src/store.rs", Line: 17, Signature: "pub struct Pair(pub [u8; 2], u32)"},
		{ID: "IF-005", File: "src/store.rs", Line: 20, EntryLine: 21, Signature: `pub unsafe extern "C" fn raw(p: *const u8)`},
		{ID: "IF-006", File: "src/store.rs", Line: 23},
		{ID: "IF-007", File: "src/store.rs", Line: 26, Signature: "pub type Id = u64"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Anchors:\n got  %+v\n want %+v", got, want)
	}
}

func TestAnchors_DomainEvents_IF_035(t *testing.T) {
	src := `// harness:EVT-01
#[derive(Debug, Clone)]
pub struct OrderCreated<'a, T: Clone> where T: Send {
    pub order_id: &'a str, // 订单号
    pub payload: T,
}

// harness:EVT-02
pub enum OrderEvent {
    Created { id: String, amount: i64 },
    Cancelled(String),
}

// harness:EVT-03
pub struct OrderId(pub String);

// harness:EVT-04
struct PrivateEvent { x: i32 }
`
	got := Lang{}.Anchors("src/events.rs", []byte(src))
	want := []spec.Decl{
		{ID: "EVT-01", File: "src/events.rs", Line: 1, Signature: "pub struct OrderCreated<'a, T: Clone> where T: Send { pub order_id: &'a str, pub payload: T, }"},
		{ID: "EVT-02", File: "src/events.rs", Line: 8, Signature: "pub enum OrderEvent { Created { id: String, amount: i64 }, Cancelled(String), }"},
		{ID: "EVT-03", File: "src/events.rs", Line: 14, Signature: "pub struct OrderId(pub String)"},
		{ID: "EVT-04", File: "src/events.rs", Line: 17},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Rust EVT 锚点不符：\n got  %+v\n want %+v", got, want)
	}
	same := Lang{}.Anchors("src/events.rs", []byte("// harness:EVT-01\n#[derive(Debug, Clone)]\npub struct OrderCreated<'a, T: Clone> where T: Send { /* c */ pub order_id: &'a str, pub payload: T, }\n"))
	if same[0].Signature != want[0].Signature {
		t.Fatalf("仅改注释与空白签名不应变化：%q", same[0].Signature)
	}
	diff := Lang{}.Anchors("src/events.rs", []byte("// harness:EVT-01\npub struct OrderCreated<'a, T: Clone> where T: Send { pub order_id: &'a str, pub payload: T, pub seq: u64, }\n"))
	if diff[0].Signature == want[0].Signature {
		t.Fatalf("新增字段后签名必须变化：%q", diff[0].Signature)
	}
	eof := Lang{}.Anchors("src/events.rs", []byte("// harness:EVT-05"))
	if len(eof) != 1 || eof[0].ID != "EVT-05" || eof[0].Signature != "" {
		t.Fatalf("文件末尾无换行锚点不应越界并应返回空签名：%+v", eof)
	}
}
