package rust

import (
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
