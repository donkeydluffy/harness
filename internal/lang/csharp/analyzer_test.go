package csharp

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func writeCSFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestImportsAndModuleDecl_IF_035(t *testing.T) {
	l := Lang{}
	csSrc := `// using Ignored;
using System.Linq;
using Core.Storage;
using Alias = Core.Models;
using static Core.Helpers;
public class A {
    void M() {
        using (var d = Get()) {}
        using var x = Get();
    }
}
`
	got := l.Imports([]byte(csSrc))
	want := []spec.Import{
		{Path: "System.Linq", Line: 2},
		{Path: "Core.Storage", Line: 3},
		{Path: "Core.Models", Line: 4},
		{Path: "Core.Helpers", Line: 5},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("cs Imports = %+v, want %+v", got, want)
	}

	csproj := `<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <AssemblyName>MyApp</AssemblyName>
  </PropertyGroup>
  <ItemGroup>
    <!-- <ProjectReference Include="..\Commented\C.csproj" /> -->
    <ProjectReference Include="..\Core\Core.csproj" />
  </ItemGroup>
</Project>
`
	pGot := l.Imports([]byte(csproj))
	if len(pGot) != 1 || pGot[0].Path != `proj:..\Core\Core.csproj` || pGot[0].Line != 7 {
		t.Fatalf("csproj Imports = %+v", pGot)
	}
	mod, line, ok := l.ModuleDecl("src/App/App.csproj", []byte(csproj))
	if !ok || mod != "MyApp" || line != 3 {
		t.Fatalf("ModuleDecl = %q %d %v", mod, line, ok)
	}
	mod2, _, ok := l.ModuleDecl("src/Core/Core.csproj", []byte("<Project />"))
	if !ok || mod2 != "Core" {
		t.Fatalf("ModuleDecl fallback = %q %v", mod2, ok)
	}
}

func TestResolve_IF_035(t *testing.T) {
	root := t.TempDir()
	writeCSFile(t, root, "src/App/App.csproj", `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><RootNamespace>Acme.App</RootNamespace></PropertyGroup></Project>`)
	writeCSFile(t, root, "src/Core/Core.csproj", `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><RootNamespace>Core</RootNamespace></PropertyGroup></Project>`)
	writeCSFile(t, root, "src/CoreStorage/CoreStorage.csproj", `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><RootNamespace>Core.Storage</RootNamespace></PropertyGroup></Project>`)

	l := Lang{}
	if got, ok := l.Resolve(root, "src/App/View.cs", "Core.Models"); !ok || got != "src/Core" {
		t.Fatalf("RootNamespace match: %q %v", got, ok)
	}
	if got, ok := l.Resolve(root, "src/App/View.cs", "Core.Storage.Sql"); !ok || got != "src/CoreStorage" {
		t.Fatalf("longest RootNamespace prefix: %q %v", got, ok)
	}
	if got, ok := l.Resolve(root, "src/App/App.csproj", `proj:..\Core\Core.csproj`); !ok || got != "src/Core" {
		t.Fatalf("ProjectReference resolve: %q %v", got, ok)
	}
	if got, ok := l.Resolve(root, "src/App/View.cs", "System.Linq"); ok {
		t.Fatalf("System namespace should not resolve: %q", got)
	}
}

func TestAnchors_IF_035(t *testing.T) {
	src := `public class Store {
    // harness:IF-001
    [Obsolete]
    public async Task<bool> Save(
        string id
    ) {
        return id.Length > 0;
    }

    // harness:IF-002
    public int Count() =>
        42;

    // harness:IF-003
    public interface IRepo {
        void Load();
    }

    // harness:IF-004
    private void Hidden() {}
}
`
	ds := (Lang{}).Anchors("src/Core/Store.cs", []byte(src))
	if len(ds) != 4 {
		t.Fatalf("want 4 anchors, got %d: %+v", len(ds), ds)
	}
	if ds[0].ID != "IF-001" || ds[0].EntryLine != 7 || ds[0].Signature != "public async Task<bool> Save( string id )" {
		t.Fatalf("IF-001: %+v", ds[0])
	}
	if ds[1].ID != "IF-002" || ds[1].EntryLine != 12 || ds[1].Signature != "public int Count()" {
		t.Fatalf("IF-002: %+v", ds[1])
	}
	if ds[2].ID != "IF-003" || ds[2].EntryLine != 0 || ds[2].Signature != "public interface IRepo" {
		t.Fatalf("IF-003: %+v", ds[2])
	}
	if ds[3].ID != "IF-004" || ds[3].Signature != "" {
		t.Fatalf("private method should have empty signature: %+v", ds[3])
	}
}

func TestAnchors_DomainEvents_IF_035(t *testing.T) {
	src := `// harness:EVT-01
public record OrderCreated(string OrderId, decimal Amount);

// harness:EVT-02
[Serializable]
public class PaymentSettled<T> where T : class {
    public string PaymentId { get; set; } = "}"; // 支付号
    public T Payload { get; init; }
}

// harness:EVT-03
public enum OrderStatus {
    Created,
    Paid
}

// harness:EVT-04
private class HiddenEvent { public int X { get; set; } }
`
	got := (Lang{}).Anchors("src/Core/Events.cs", []byte(src))
	want := []spec.Decl{
		{ID: "EVT-01", File: "src/Core/Events.cs", Line: 1, Signature: "public record OrderCreated(string OrderId, decimal Amount)"},
		{ID: "EVT-02", File: "src/Core/Events.cs", Line: 4, Signature: `public class PaymentSettled<T> where T : class { public string PaymentId { get; set; } = "}"; public T Payload { get; init; } }`},
		{ID: "EVT-03", File: "src/Core/Events.cs", Line: 11, Signature: "public enum OrderStatus { Created, Paid }"},
		{ID: "EVT-04", File: "src/Core/Events.cs", Line: 17},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("C# EVT 锚点不符：\n got %+v\nwant %+v", got, want)
	}
	same := (Lang{}).Anchors("src/Core/Events.cs", []byte("// harness:EVT-02\n[Serializable]\npublic class PaymentSettled<T> where T : class { /* c */ public string PaymentId { get; set; } = \"}\"; public T Payload { get; init; } }\n"))
	if same[0].Signature != want[1].Signature {
		t.Fatalf("仅改注释与空白签名不应变化：%q", same[0].Signature)
	}
	diff := (Lang{}).Anchors("src/Core/Events.cs", []byte("// harness:EVT-01\npublic record OrderCreated(string OrderId, decimal Amount, string Currency);\n"))
	if diff[0].Signature == want[0].Signature {
		t.Fatalf("新增字段后签名必须变化：%q", diff[0].Signature)
	}
}
