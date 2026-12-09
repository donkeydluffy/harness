// Package tokenfmt 由设计 token 生成各种 token 输出格式的主题文件（FR-015，TERM-032）。
// 每种格式一个子包，在 registry.go 中登记一行（EXT-05，NFR-010）。
package tokenfmt

import (
	"fmt"
	"sort"
	"strings"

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

// MultiFormat 是需要产出多个文件的输出格式（如 Swift 的 .xcassets 目录与 .swift 文件）实现的可选接口（ADR-037）。
type MultiFormat interface {
	GenerateFiles(t *design.Tokens) (map[string][]byte, error)
}

// DefaultFormats 是项目配置未声明 uiFormats 时默认生成与检查的格式（保持 Release 6 兼容，AC-064-1）。
var DefaultFormats = []string{"css", "tailwind"}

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

// Known 报告名称 name 是否已登记为 token 输出格式。
func Known(name string) bool { _, ok := formats[name]; return ok }

// Names 返回全部已登记输出格式的名称，按字典序排列。
func Names() []string {
	out := make([]string, 0, len(formats))
	for name := range formats {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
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

// Files 用单个输出格式生成全部文件（多文件格式调用 GenerateFiles，单文件格式调用 Generate）。
func Files(f TokenFormat, t *design.Tokens) (map[string][]byte, error) {
	if mf, ok := f.(MultiFormat); ok {
		return mf.GenerateFiles(t)
	}
	b, err := f.Generate(t)
	if err != nil {
		return nil, err
	}
	return map[string][]byte{f.Output(): b}, nil
}

// Select 按 names 返回要启用的输出格式；names 为空时取 DefaultFormats。遇到未登记格式时返回错误。
func Select(names []string) ([]TokenFormat, error) {
	if len(names) == 0 {
		names = DefaultFormats
	}
	seen := map[string]bool{}
	var out []TokenFormat
	for _, name := range names {
		if seen[name] {
			continue
		}
		f, ok := formats[name]
		if !ok {
			return nil, fmt.Errorf("不支持的 UI 输出格式 %q（可用：%s）", name, strings.Join(Names(), ", "))
		}
		seen[name] = true
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out, nil
}

// Build 用全部输出格式生成文件，返回输出路径到内容的映射。
func Build(t *design.Tokens) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, f := range All() {
		fs, err := Files(f, t)
		if err != nil {
			return nil, fmt.Errorf("%s：%w", f.Name(), err)
		}
		for p, b := range fs {
			out[p] = b
		}
	}
	return out, nil
}

// BuildFor 只用 names 指定的格式生成文件（names 为空时使用 DefaultFormats）。
func BuildFor(t *design.Tokens, names []string) (map[string][]byte, error) {
	fs, err := Select(names)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, f := range fs {
		gen, err := Files(f, t)
		if err != nil {
			return nil, fmt.Errorf("%s：%w", f.Name(), err)
		}
		for p, b := range gen {
			out[p] = b
		}
	}
	return out, nil
}
