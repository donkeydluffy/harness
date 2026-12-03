package spec

import (
	"context"
	"time"
)

// Dependency 是依赖清单中的一条直接依赖（AC-026-1）。
type Dependency struct {
	Ecosystem, Name, Version string
	Line                     int
	Indirect                 bool // 如 go.mod 中标注 // indirect 的依赖，不检查（AC-026-1/B1）
}

// PackageInfo 是包仓库的查询结果（AC-026-3）。
type PackageInfo struct {
	Exists         bool
	FirstPublished time.Time // 零值：包仓库不提供发布时间（vcpkg、conan），冷却期不适用
}

// Fetch 取 url 的响应体；资源不存在（404、410）时 found 为 false，网络错误与其他状态返回错误。
// 语言包只经它访问包仓库，不引入网络包（NFR-001）；实现在 MOD-20（IF-051），测试中替换为本地数据。
type Fetch func(ctx context.Context, url string) (body []byte, found bool, err error)

// Manifester 是语言的可选接口：识别依赖清单文件、解析直接依赖、查询包仓库（IF-046，ADR-025）。
// Lookup 只在包仓库无法访问或返回意外结果时返回错误；包不存在时返回 Exists 为 false 与 nil 错误。
//
// harness:IF-046
type Manifester interface {
	Manifests() []string // 清单文件名模式，如 go.mod、package.json、requirements*.txt
	Ecosystems() []string
	Dependencies(path string, src []byte) []Dependency
	Lookup(ctx context.Context, fetch Fetch, ecosystem, name string) (PackageInfo, error)
}
