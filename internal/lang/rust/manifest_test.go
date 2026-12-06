package rust

import (
	"context"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func TestDependencies_IF_046(t *testing.T) {
	src := `[package]
name = "api"
version = "0.1.0"

[dependencies]
serde = { version = "1.0", features = ["derive"] } # 注释
anyhow = "1"
core_lib = { path = "../core" }
tokio = { workspace = true }
remote = { git = "https://example.com/r.git" }
json = { package = "serde_json", version = "1" }

[dependencies.reqwest]
version = "0.12"
default-features = false

[dependencies.local]
path = "../local"

[dev-dependencies]
proptest = "1.4"

[build-dependencies]
cc = "1"

[target.'cfg(unix)'.dependencies]
libc = "0.2"

[workspace.dependencies]
regex = "1.10"

[features]
default = ["x"]
`
	got := Lang{}.Dependencies("Cargo.toml", []byte(src))
	want := []spec.Dependency{
		{Ecosystem: "crates", Name: "serde", Version: "1.0", Line: 6},
		{Ecosystem: "crates", Name: "anyhow", Version: "1", Line: 7},
		{Ecosystem: "crates", Name: "serde_json", Version: "1", Line: 11},
		{Ecosystem: "crates", Name: "reqwest", Version: "0.12", Line: 13},
		{Ecosystem: "crates", Name: "proptest", Version: "1.4", Line: 21},
		{Ecosystem: "crates", Name: "cc", Version: "1", Line: 24},
		{Ecosystem: "crates", Name: "libc", Version: "0.2", Line: 27},
		{Ecosystem: "crates", Name: "regex", Version: "1.10", Line: 30},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Dependencies:\n got  %v\n want %v", got, want)
	}
	m, ok := Lang{}.Manifests(), Lang{}.Ecosystems()
	if !reflect.DeepEqual(m, []string{"Cargo.toml"}) || !reflect.DeepEqual(ok, []string{"crates"}) {
		t.Errorf("Manifests = %v, Ecosystems = %v", m, ok)
	}
}

func TestLookup_IF_046(t *testing.T) {
	routes := map[string]string{
		CratesURL + "/serde":   `{"crate":{"id":"serde","created_at":"2014-12-05T20:20:39.487502+00:00"},"versions":[]}`,
		CratesURL + "/garbled": "<html>",
	}
	fetch := func(_ context.Context, u string) ([]byte, bool, error) {
		b, ok := routes[u]
		return []byte(b), ok, nil
	}
	ctx := context.Background()
	if info, err := (Lang{}).Lookup(ctx, fetch, "crates", "serde"); err != nil || !info.Exists || info.FirstPublished.Year() != 2014 || info.FirstPublished.Day() != 5 {
		t.Fatalf("首次发布时间取 created_at：%+v %v", info, err)
	}
	if info, err := (Lang{}).Lookup(ctx, fetch, "crates", "missing"); err != nil || info.Exists {
		t.Fatalf("不存在的 crate：%+v %v", info, err)
	}
	if _, err := (Lang{}).Lookup(ctx, fetch, "crates", "garbled"); err == nil {
		t.Fatal("无法解析的响应应返回错误")
	}
}
