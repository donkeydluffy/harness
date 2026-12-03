package golang

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// ProxyURL 是 Go module proxy 的地址（AC-026-3）。
const ProxyURL = "https://proxy.golang.org"

func (Lang) Manifests() []string  { return []string{"go.mod"} }
func (Lang) Ecosystems() []string { return []string{"go"} }

// Dependencies 解析 go.mod 的 require（单行与块）；标注 // indirect 的依赖 Indirect 为 true（AC-026-1）。
func (Lang) Dependencies(_ string, src []byte) []spec.Dependency {
	var out []spec.Dependency
	block := false
	for i, raw := range strings.Split(string(src), "\n") {
		line := strings.TrimSpace(raw)
		code, comment, _ := strings.Cut(line, "//")
		f := strings.Fields(code)
		switch {
		case block && len(f) == 1 && f[0] == ")":
			block = false
			continue
		case !block && len(f) >= 2 && f[0] == "require" && f[1] == "(":
			block = true
			continue
		case !block && len(f) == 3 && f[0] == "require":
			f = f[1:]
		case !block:
			continue
		}
		if len(f) != 2 {
			continue
		}
		out = append(out, spec.Dependency{Ecosystem: "go", Name: f[0], Version: f[1], Line: i + 1,
			Indirect: strings.TrimSpace(comment) == "indirect"})
	}
	return out
}

// Lookup 经 Go module proxy 查询模块：列出全部版本，取各版本发布时间中最早的一个；
// 模块不存在（404、410）时 Exists 为 false。
func (Lang) Lookup(ctx context.Context, fetch spec.Fetch, _ string, name string) (spec.PackageInfo, error) {
	esc := escapePath(name)
	list, found, err := fetch(ctx, ProxyURL+"/"+esc+"/@v/list")
	if err != nil || !found {
		return spec.PackageInfo{}, err
	}
	versions := strings.Fields(string(list))
	if len(versions) == 0 {
		versions = []string{"latest"} // 只有伪版本的模块：list 为空，取 @latest
	}
	info := spec.PackageInfo{Exists: true}
	for _, v := range versions {
		u := ProxyURL + "/" + esc + "/@v/" + v + ".info"
		if v == "latest" {
			u = ProxyURL + "/" + esc + "/@latest"
		}
		b, ok, err := fetch(ctx, u)
		if err != nil {
			return spec.PackageInfo{}, err
		}
		var vi struct{ Time time.Time }
		if !ok || json.Unmarshal(b, &vi) != nil || vi.Time.IsZero() {
			continue
		}
		if info.FirstPublished.IsZero() || vi.Time.Before(info.FirstPublished) {
			info.FirstPublished = vi.Time
		}
	}
	return info, nil
}

// escapePath 按 module proxy 协议转义模块路径：大写字母写作 ! 加小写。
func escapePath(p string) string {
	var b strings.Builder
	for _, r := range p {
		if unicode.IsUpper(r) {
			b.WriteByte('!')
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}
