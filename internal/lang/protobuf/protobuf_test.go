package protobuf_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/lang/protobuf"
	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Analyzer = protobuf.Lang{}

// protobuf 按 EXT-01 注册：.proto 文件归属 protobuf，有 Analyzer，没有 Coverer 与语言配置包。
func TestRegistered_IF_003(t *testing.T) {
	l, ok := lang.ForPath("api/v1/user.proto")
	if !ok || l.Name() != "protobuf" {
		t.Fatalf("protobuf 未注册：%v", ok)
	}
	if _, ok := lang.AnalyzerFor("a.proto"); !ok {
		t.Fatal("应有 Analyzer")
	}
	if _, ok := lang.CovererFor("a.proto"); ok {
		t.Fatal("不应有 Coverer")
	}
	if _, ok := lang.PackFor("protobuf"); ok {
		t.Fatal("不应有语言配置包")
	}
	if l.TestKind("a.proto", nil) != spec.NotTest || l.TestNames([]byte("message A {}")) != nil {
		t.Fatal("proto 文件不是测试")
	}
	var lines []int
	for _, c := range l.Comments([]byte("syntax = \"proto3\"; // a\nstring s = 1 [default = \"// no\"];\n/* b */\n")) {
		lines = append(lines, c.Line)
	}
	if !reflect.DeepEqual(lines, []int{1, 3}) {
		t.Fatalf("注释行：%v", lines)
	}
}

func TestImports_IF_035(t *testing.T) {
	src := []byte("syntax = \"proto3\";\n\nimport \"google/protobuf/empty.proto\";\nimport public \"mod1/a.proto\";\n// import \"no.proto\";\nimport weak \"b.proto\";\n")
	var got []string
	var lines []int
	for _, im := range (protobuf.Lang{}).Imports(src) {
		got = append(got, im.Path)
		lines = append(lines, im.Line)
	}
	if !reflect.DeepEqual(got, []string{"google/protobuf/empty.proto", "mod1/a.proto", "b.proto"}) || !reflect.DeepEqual(lines, []int{3, 4, 6}) {
		t.Fatalf("imports %v %v", got, lines)
	}
}

func TestResolve_IF_035(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"proto/mod1/a.proto", "proto/mod2/b.proto"} {
		os.MkdirAll(filepath.Join(dir, filepath.Dir(f)), 0o755)
		os.WriteFile(filepath.Join(dir, f), []byte("\n"), 0o644)
	}
	from := "proto/mod2/b.proto"
	for in, want := range map[string]string{"b.proto": "proto/mod2", "proto/mod1/a.proto": "proto/mod1", "../mod1/a.proto": "proto/mod1"} {
		if got, ok := (protobuf.Lang{}).Resolve(dir, from, in); !ok || got != want {
			t.Errorf("Resolve(%q) = %q %v，want %q", in, got, ok, want)
		}
	}
	if _, ok := (protobuf.Lang{}).Resolve(dir, from, "google/protobuf/empty.proto"); ok {
		t.Error("仓库外的 proto 视为第三方")
	}
}

func TestAnchors_IF_035(t *testing.T) {
	src := []byte(`syntax = "proto3";

// harness:IF-001
service Users {
  // harness:IF-002
  rpc Get(GetRequest)
      returns (User);
  // harness:IF-003
  // 说明
  rpc Watch(stream WatchRequest) returns (stream Event) {
    option deprecated = true;
  }
}

// harness:IF-004
message User {
  string id = 1;
}

// harness:IF-005

option go_package = "x";
`)
	got := (protobuf.Lang{}).Anchors("api/u.proto", src)
	f := "api/u.proto"
	want := []spec.Decl{
		{ID: "IF-001", File: f, Line: 3, Signature: "service Users"},
		{ID: "IF-002", File: f, Line: 5, Signature: "rpc Get(GetRequest) returns (User)"},
		{ID: "IF-003", File: f, Line: 8, Signature: "rpc Watch(stream WatchRequest) returns (stream Event)"},
		{ID: "IF-004", File: f, Line: 15, Signature: "message User"},
		{ID: "IF-005", File: f, Line: 20},
	}
	if !reflect.DeepEqual(got, want) {
		for _, d := range got {
			t.Logf("%+v", d)
		}
		t.Fatal("anchors 不符")
	}
}
