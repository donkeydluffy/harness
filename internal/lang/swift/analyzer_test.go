package swift

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func writeSwiftFile(t *testing.T, root, rel, content string) {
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
	src := `// import Fake
import SwiftUI
@testable import Core
import struct Core.Item
let s = "import NotImported"
public import Shared
`
	got := l.Imports([]byte(src))
	want := []spec.Import{
		{Path: "SwiftUI", Line: 2},
		{Path: "Core", Line: 3},
		{Path: "Core", Line: 4},
		{Path: "Shared", Line: 6},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Imports = %+v, want %+v", got, want)
	}

	pkg := `// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "MyApp",
    targets: [
        .target(name: "Core")
    ]
)
`
	name, line, ok := l.ModuleDecl("apps/apple/Package.swift", []byte(pkg))
	if !ok || name != "MyApp" || line != 5 {
		t.Fatalf("ModuleDecl = %q %d %v", name, line, ok)
	}
	if _, _, ok := l.ModuleDecl("Sources/Core/A.swift", []byte(pkg)); ok {
		t.Fatal("non-Package.swift should not match ModuleDecl")
	}
}

func TestResolve_IF_035(t *testing.T) {
	root := t.TempDir()
	writeSwiftFile(t, root, "apps/apple/Package.swift", `// swift-tools-version: 6.0
import PackageDescription
let package = Package(
    name: "AppPkg",
    dependencies: [
        .package(path: "../../libs/SharedKit"),
        .package(url: "https://github.com/apple/swift-log.git", from: "1.5.0")
    ],
    targets: [
        .target(name: "App", dependencies: ["Core", "CustomMod", "SharedLib"]),
        .target(name: "Core"),
        .target(name: "CustomMod", path: "CustomSrc/Mod")
    ]
)
`)
	writeSwiftFile(t, root, "apps/apple/Sources/App/View.swift", "import Core\n")
	writeSwiftFile(t, root, "apps/apple/Sources/Core/Store.swift", "public struct Store {}\n")
	writeSwiftFile(t, root, "apps/apple/CustomSrc/Mod/M.swift", "public struct M {}\n")
	writeSwiftFile(t, root, "libs/SharedKit/Package.swift", `// swift-tools-version: 6.0
import PackageDescription
let package = Package(
    name: "SharedKit",
    products: [
        .library(name: "SharedLib", targets: ["SharedImpl"])
    ],
    targets: [
        .target(name: "SharedImpl")
    ]
)
`)
	writeSwiftFile(t, root, "libs/SharedKit/Sources/SharedImpl/S.swift", "public struct S {}\n")

	l := Lang{}
	from := "apps/apple/Sources/App/View.swift"
	if got, ok := l.Resolve(root, from, "Core"); !ok || got != "apps/apple/Sources/Core" {
		t.Fatalf("same-package target: %q %v", got, ok)
	}
	if got, ok := l.Resolve(root, from, "CustomMod"); !ok || got != "apps/apple/CustomSrc/Mod" {
		t.Fatalf("custom path target: %q %v", got, ok)
	}
	if got, ok := l.Resolve(root, from, "SharedLib"); !ok || got != "libs/SharedKit/Sources/SharedImpl" {
		t.Fatalf("local path package product: %q %v", got, ok)
	}
	if got, ok := l.Resolve(root, from, "SwiftUI"); ok {
		t.Fatalf("system framework should not resolve: %q", got)
	}
	if got, ok := l.Resolve(root, from, "Logging"); ok {
		t.Fatalf("remote package should not resolve: %q", got)
	}
}

func TestAnchors_IF_035(t *testing.T) {
	src := `public struct Item {}

// harness:IF-001
@MainActor
public func save(
    item: Item
) async throws -> Bool {
    let ok = true
    return ok
}

// harness:IF-002
open class BaseController {
}

// harness:IF-003
public protocol StoreProtocol {
    func load()
}

// harness:IF-004
private func hidden() {}
`
	ds := (Lang{}).Anchors("Sources/Core/Store.swift", []byte(src))
	if len(ds) != 4 {
		t.Fatalf("want 4 anchors, got %d: %+v", len(ds), ds)
	}
	if ds[0].ID != "IF-001" || ds[0].Line != 3 || ds[0].EntryLine != 8 || ds[0].Signature != "public func save( item: Item ) async throws -> Bool" {
		t.Fatalf("IF-001: %+v", ds[0])
	}
	if ds[1].ID != "IF-002" || ds[1].EntryLine != 0 || ds[1].Signature != "open class BaseController" {
		t.Fatalf("IF-002: %+v", ds[1])
	}
	if ds[2].ID != "IF-003" || ds[2].EntryLine != 0 || ds[2].Signature != "public protocol StoreProtocol" {
		t.Fatalf("IF-003: %+v", ds[2])
	}
	if ds[3].ID != "IF-004" || ds[3].Signature != "" {
		t.Fatalf("private func should produce empty signature: %+v", ds[3])
	}
}

func TestAnchors_DomainEvents_IF_035(t *testing.T) {
	src := `// harness:EVT-01
@available(macOS 14, *)
public struct OrderCreated<T: Codable>: Codable {
    public let orderId: String // 订单号
    public var tag: String { get }
    public let payload: T
}

// harness:EVT-02
public enum OrderEvent {
    case created(id: String)
    case cancelled(reason: String)
}

// harness:EVT-03
public actor EventChannel {
    public var tag: String = "}"
    public var seq: Int = 0
}

// harness:EVT-04
private struct HiddenEvent { let x: Int }
`
	got := (Lang{}).Anchors("Sources/Core/Events.swift", []byte(src))
	want := []spec.Decl{
		{ID: "EVT-01", File: "Sources/Core/Events.swift", Line: 1, Signature: "public struct OrderCreated<T: Codable>: Codable { public let orderId: String public var tag: String { get } public let payload: T }"},
		{ID: "EVT-02", File: "Sources/Core/Events.swift", Line: 9, Signature: "public enum OrderEvent { case created(id: String) case cancelled(reason: String) }"},
		{ID: "EVT-03", File: "Sources/Core/Events.swift", Line: 15, Signature: `public actor EventChannel { public var tag: String = "}" public var seq: Int = 0 }`},
		{ID: "EVT-04", File: "Sources/Core/Events.swift", Line: 21},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Swift EVT 锚点不符：\n got %+v\nwant %+v", got, want)
	}
	same := (Lang{}).Anchors("Sources/Core/Events.swift", []byte("// harness:EVT-01\n@available(macOS 14, *)\npublic struct OrderCreated<T: Codable>: Codable { /* c */ public let orderId: String public var tag: String { get } public let payload: T }\n"))
	if same[0].Signature != want[0].Signature {
		t.Fatalf("仅改注释与空白签名不应变化：%q", same[0].Signature)
	}
	diff := (Lang{}).Anchors("Sources/Core/Events.swift", []byte("// harness:EVT-01\npublic struct OrderCreated<T: Codable>: Codable { public let orderId: String public let amount: Int }\n"))
	if diff[0].Signature == want[0].Signature {
		t.Fatalf("字段变更后签名必须变化：%q", diff[0].Signature)
	}
}
