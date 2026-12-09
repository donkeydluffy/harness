package swift

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func TestManifest_IF_046(t *testing.T) {
	l := Lang{}
	if !reflect.DeepEqual(l.Manifests(), []string{"Package.swift"}) || !reflect.DeepEqual(l.Ecosystems(), []string{"swiftpm"}) {
		t.Fatalf("manifests/ecosystems: %v %v", l.Manifests(), l.Ecosystems())
	}
	pkg := `// swift-tools-version: 6.0
import PackageDescription
let package = Package(
    name: "Demo",
    dependencies: [
        .package(url: "https://github.com/apple/swift-argument-parser.git", from: "1.3.0"),
        .package(path: "../core"),
        // .package(url: "https://github.com/ignored/commented.git", from: "1.0.0"),
        .package(
            url: "git@github.com:org/tool.git",
            exact: "2.0.0"
        )
    ]
)
`
	got := l.Dependencies("Package.swift", []byte(pkg))
	want := []spec.Dependency{
		{Ecosystem: "swiftpm", Name: "github.com/apple/swift-argument-parser", Version: "1.3.0", Line: 6},
		{Ecosystem: "swiftpm", Name: "github.com/org/tool", Version: "2.0.0", Line: 10},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Dependencies = %+v, want %+v", got, want)
	}
	if got := l.Dependencies("Sources/A.swift", []byte(pkg)); len(got) != 0 {
		t.Fatalf("non-Package.swift: %+v", got)
	}
}

func TestLookup_IF_046(t *testing.T) {
	orig := lsRemote
	t.Cleanup(func() { lsRemote = orig })

	l := Lang{}
	var asked string
	lsRemote = func(_ context.Context, url string) (bool, error) {
		asked = url
		return true, nil
	}
	info, err := l.Lookup(context.Background(), nil, "swiftpm", "github.com/apple/swift-argument-parser")
	if err != nil || !info.Exists || !info.FirstPublished.IsZero() || asked != "https://github.com/apple/swift-argument-parser" {
		t.Fatalf("exists lookup: %+v %v asked=%q", info, err, asked)
	}

	lsRemote = func(_ context.Context, _ string) (bool, error) { return false, nil }
	info, err = l.Lookup(context.Background(), nil, "swiftpm", "github.com/no/such-repo")
	if err != nil || info.Exists {
		t.Fatalf("missing lookup: %+v %v", info, err)
	}

	lsRemote = func(_ context.Context, _ string) (bool, error) { return false, errors.New("network down") }
	if _, err := l.Lookup(context.Background(), nil, "swiftpm", "github.com/apple/swift-log"); err == nil {
		t.Fatal("network error should be returned")
	}

	if _, err := l.Lookup(context.Background(), nil, "npm", "x"); err == nil {
		t.Fatal("unsupported ecosystem should fail")
	}

	// 验证 defaultLsRemote 通过 PATH 上的 git 替身处理存在与不存在两种情况
	bin := t.TempDir()
	fakeGit := `#!/bin/sh
case "$*" in
  *good*) exit 0;;
  *missing*) echo "remote: Repository not found." >&2; exit 128;;
  *) echo "fatal: unable to access: Could not resolve host" >&2; exit 128;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(fakeGit), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if ok, err := defaultLsRemote(context.Background(), "https://example.com/good"); err != nil || !ok {
		t.Fatalf("defaultLsRemote good: %v %v", ok, err)
	}
	if ok, err := defaultLsRemote(context.Background(), "https://example.com/missing"); err != nil || ok {
		t.Fatalf("defaultLsRemote missing: %v %v", ok, err)
	}
	if _, err := defaultLsRemote(context.Background(), "https://example.com/neterr"); err == nil {
		t.Fatal("defaultLsRemote network error should fail")
	}
}
