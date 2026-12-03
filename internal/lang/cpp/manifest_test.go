package cpp

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func TestDependencies_IF_046(t *testing.T) {
	vcpkg := `{
  "name": "app",
  "dependencies": [
    "fmt",
    { "name": "boost-asio", "features": ["ssl"] },
    {
      "name": "zlib"
    }
  ]
}
`
	v := func(n string, line int) spec.Dependency {
		return spec.Dependency{Ecosystem: "vcpkg", Name: n, Line: line}
	}
	if got := (Lang{}).Dependencies("vcpkg.json", []byte(vcpkg)); !reflect.DeepEqual(got, []spec.Dependency{v("fmt", 4), v("boost-asio", 5), v("zlib", 7)}) {
		t.Fatalf("vcpkg.json：%+v", got)
	}
	c := func(n, ver string, line int) spec.Dependency {
		return spec.Dependency{Ecosystem: "conan", Name: n, Version: ver, Line: line}
	}
	txt := "[requires]\nfmt/10.1.0\nzlib/1.3@user/channel # 注释\n\n[generators]\nCMakeDeps\nx/1\n"
	if got := (Lang{}).Dependencies("conanfile.txt", []byte(txt)); !reflect.DeepEqual(got, []spec.Dependency{c("fmt", "10.1.0", 2), c("zlib", "1.3", 3)}) {
		t.Fatalf("conanfile.txt：%+v", got)
	}
	py := "class App(ConanFile):\n    name = \"app/1.0\"\n    requires = (\"fmt/10.1.0\",\n                \"spdlog/1.12.0\")\n\n    def requirements(self):\n        self.requires(\"boost/1.83.0\")\n"
	if got := (Lang{}).Dependencies("conanfile.py", []byte(py)); !reflect.DeepEqual(got, []spec.Dependency{c("fmt", "10.1.0", 3), c("spdlog", "1.12.0", 4), c("boost", "1.83.0", 7)}) {
		t.Fatalf("conanfile.py：%+v", got)
	}
}

func TestLookup_IF_046(t *testing.T) {
	fetch := func(_ context.Context, u string) ([]byte, bool, error) {
		switch u {
		case VcpkgPortsURL + "/fmt/vcpkg.json", ConanRecipesURL + "/zlib/config.yml":
			return []byte("{}"), true, nil
		case VcpkgPortsURL + "/broken/vcpkg.json":
			return nil, false, errors.New("500")
		}
		return nil, false, nil
	}
	ctx := context.Background()
	if info, err := (Lang{}).Lookup(ctx, fetch, "vcpkg", "fmt"); err != nil || !info.Exists || !info.FirstPublished.IsZero() {
		t.Fatalf("vcpkg 包存在，不取发布时间：%+v %v", info, err)
	}
	if info, err := (Lang{}).Lookup(ctx, fetch, "conan", "zlib"); err != nil || !info.Exists {
		t.Fatalf("conan 配方存在：%+v %v", info, err)
	}
	if info, err := (Lang{}).Lookup(ctx, fetch, "conan", "missing"); err != nil || info.Exists {
		t.Fatalf("不存在的配方：%+v %v", info, err)
	}
	if _, err := (Lang{}).Lookup(ctx, fetch, "vcpkg", "broken"); err == nil {
		t.Fatal("网络错误应返回")
	}
	if _, err := (Lang{}).Lookup(ctx, fetch, "npm", "x"); err == nil {
		t.Fatal("不支持的生态应返回错误")
	}
}
