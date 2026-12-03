package cpp

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// 包仓库中端口与配方的地址；vcpkg、conan 不提供可靠的发布时间，只确认包存在（AC-026-3/B1）。
const (
	VcpkgPortsURL   = "https://raw.githubusercontent.com/microsoft/vcpkg/master/ports"
	ConanRecipesURL = "https://raw.githubusercontent.com/conan-io/conan-center-index/master/recipes"
)

func (Lang) Manifests() []string {
	return []string{"vcpkg.json", "conanfile.txt", "conanfile.py"}
}
func (Lang) Ecosystems() []string { return []string{"vcpkg", "conan"} }

var (
	vcpkgStr = regexp.MustCompile(`^\s*"([a-z0-9][a-z0-9-]*)"\s*,?\s*$`)
	vcpkgKey = regexp.MustCompile(`"name"\s*:\s*"([a-z0-9][a-z0-9-]*)"`)
	conanRef = regexp.MustCompile(`["']?([A-Za-z0-9_.+-]+)/([^@"'\s,#]+)`)
	conanPy  = regexp.MustCompile(`requires\s*(?:=|\()`)
)

// Dependencies 解析 vcpkg.json 的 dependencies（字符串或含 name 的对象），conanfile.txt 的 [requires] 段，
// conanfile.py 中 requires = ... 与 self.requires(...) 的引用（AC-026-1）。
func (Lang) Dependencies(p string, src []byte) []spec.Dependency {
	var out []spec.Dependency
	lines := strings.Split(string(src), "\n")
	switch path.Base(p) {
	case "vcpkg.json":
		depth := 0 // dependencies 数组内的嵌套层数；0 表示不在数组中
		for i, l := range lines {
			if depth == 0 {
				if strings.Contains(l, `"dependencies"`) && strings.Contains(l, "[") {
					depth = 1
				}
				continue
			}
			m := vcpkgKey.FindStringSubmatch(l) // 对象项 { "name": "x", ... }
			if m == nil && depth == 1 {
				m = vcpkgStr.FindStringSubmatch(l) // 字符串项 "x"
			}
			if m != nil {
				out = append(out, spec.Dependency{Ecosystem: "vcpkg", Name: m[1], Line: i + 1})
			}
			depth += strings.Count(l, "{") + strings.Count(l, "[") - strings.Count(l, "}") - strings.Count(l, "]")
		}
	case "conanfile.txt":
		section := ""
		for i, l := range lines {
			l = strings.TrimSpace(strings.SplitN(l, "#", 2)[0])
			if strings.HasPrefix(l, "[") {
				section = l
				continue
			}
			if m := conanRef.FindStringSubmatch(l); section == "[requires]" && m != nil {
				out = append(out, spec.Dependency{Ecosystem: "conan", Name: m[1], Version: m[2], Line: i + 1})
			}
		}
	case "conanfile.py":
		in := false
		for i, l := range lines {
			code := strings.SplitN(l, "#", 2)[0]
			if conanPy.MatchString(code) {
				in = true
			}
			if !in {
				continue
			}
			for _, m := range conanRef.FindAllStringSubmatch(code, -1) {
				out = append(out, spec.Dependency{Ecosystem: "conan", Name: m[1], Version: m[2], Line: i + 1})
			}
			in = strings.Count(code, "(")+strings.Count(code, "[") > strings.Count(code, ")")+strings.Count(code, "]")
		}
	}
	return out
}

// Lookup 确认端口（vcpkg）或配方（conan）在仓库中存在；FirstPublished 为零值，冷却期不适用。
func (Lang) Lookup(ctx context.Context, fetch spec.Fetch, ecosystem, name string) (spec.PackageInfo, error) {
	var u string
	switch ecosystem {
	case "vcpkg":
		u = VcpkgPortsURL + "/" + name + "/vcpkg.json"
	case "conan":
		u = ConanRecipesURL + "/" + name + "/config.yml"
	default:
		return spec.PackageInfo{}, fmt.Errorf("C/C++ 不支持生态 %s", ecosystem)
	}
	_, found, err := fetch(ctx, u)
	return spec.PackageInfo{Exists: found}, err
}
