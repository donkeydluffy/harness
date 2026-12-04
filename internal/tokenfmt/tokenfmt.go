// Package tokenfmt 由设计 token 生成各种 token 输出格式的主题文件（FR-015，TERM-032）。
// 每种格式一个子包，在 registry.go 中登记一行（EXT-05，NFR-010）。
package tokenfmt

import (
	"fmt"
	"sort"

	"github.com/donkeydluffy/harness/internal/design"
)

// TokenFormat 是一种 token 输出格式。
// harness:IF-056
type TokenFormat interface {
	Name() string   // 如 css、tailwind
	Output() string // 生成文件的仓库相对路径，如 design/tokens.css
	// Generate 生成文件内容；相同输入的输出逐字节相同。
	Generate(t *design.Tokens) ([]byte, error)
}

var formats = map[string]TokenFormat{}

// Register 登记输出格式，名称或输出路径重复时 panic。
func Register(f TokenFormat) {
	for _, g := range formats {
		if g.Name() == f.Name() || g.Output() == f.Output() {
			panic(fmt.Sprintf("tokenfmt: 输出格式 %s 与 %s 的名称或输出路径重复", f.Name(), g.Name()))
		}
	}
	formats[f.Name()] = f
}

// All 返回全部输出格式，按 Name 排序。
func All() []TokenFormat {
	out := make([]TokenFormat, 0, len(formats))
	for _, f := range formats {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}

// Build 用全部输出格式生成文件，返回输出路径到内容的映射。
func Build(t *design.Tokens) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, f := range All() {
		b, err := f.Generate(t)
		if err != nil {
			return nil, fmt.Errorf("%s：%w", f.Name(), err)
		}
		out[f.Output()] = b
	}
	return out, nil
}
