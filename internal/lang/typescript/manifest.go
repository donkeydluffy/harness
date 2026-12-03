package typescript

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// RegistryURL 是 npm registry 的地址（AC-026-3）。
const RegistryURL = "https://registry.npmjs.org"

func (Lang) Manifests() []string  { return []string{"package.json"} }
func (Lang) Ecosystems() []string { return []string{"npm"} }

var (
	sectionStart = regexp.MustCompile(`^\s*"(dependencies|devDependencies)"\s*:\s*\{(.*)$`)
	depEntry     = regexp.MustCompile(`"((?:\\.|[^"\\])+)"\s*:\s*"((?:\\.|[^"\\])*)"`)
)

// Dependencies 解析 package.json 的 dependencies 与 devDependencies（AC-026-1）：
// 按行扫描两个对象中的 "名称": "版本"，行号为该条目所在行。
func (Lang) Dependencies(_ string, src []byte) []spec.Dependency {
	var out []spec.Dependency
	in := false
	for i, line := range strings.Split(string(src), "\n") {
		rest := line
		if !in {
			m := sectionStart.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			in, rest = true, m[2]
		}
		body, closed := rest, false
		if j := strings.Index(rest, "}"); j >= 0 {
			body, closed = rest[:j], true
		}
		for _, m := range depEntry.FindAllStringSubmatch(body, -1) {
			out = append(out, spec.Dependency{Ecosystem: "npm", Name: m[1], Version: m[2], Line: i + 1})
		}
		if closed {
			in = false
		}
	}
	return out
}

// Lookup 查询 npm registry 的包文档，首次发布时间取 time.created；包不存在时 Exists 为 false。
func (Lang) Lookup(ctx context.Context, fetch spec.Fetch, _ string, name string) (spec.PackageInfo, error) {
	u := RegistryURL + "/" + strings.Replace(name, "/", "%2f", 1) // 带作用域的包 @a/b 写作 @a%2fb
	b, found, err := fetch(ctx, u)
	if err != nil || !found {
		return spec.PackageInfo{}, err
	}
	var doc struct {
		Time struct {
			Created time.Time `json:"created"`
		} `json:"time"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return spec.PackageInfo{}, fmt.Errorf("%s 的响应无法解析：%w", u, err)
	}
	return spec.PackageInfo{Exists: true, FirstPublished: doc.Time.Created}, nil
}
