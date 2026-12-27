package tokenfmt

import (
	"fmt"
	"github.com/donkeydluffy/harness/internal/design"
	"maps"
	"slices"
	"strings"
)

// harness:IF-056
type TokenFormat interface {
	Name() string
	Output() string
	Generate(t *design.Tokens) ([]byte, error)
}
type MultiFormat interface {
	GenerateFiles(t *design.Tokens) (map[string][]byte, error)
}

var DefaultFormats = []string{"css", "tailwind"}
var formats = make(map[string]TokenFormat)

func Register(f TokenFormat) {
	name := f.Name()
	for _, old := range formats {
		if name == old.Name() || f.Output() == old.Output() {
			panic(fmt.Sprintf("tokenfmt: 输出格式 %s 与 %s 的名称或输出路径重复", name, old.Name()))
		}
	}
	formats[name] = f
}
func Known(name string) bool { _, found := formats[name]; return found }
func Names() []string {
	keys := slices.AppendSeq([]string{}, maps.Keys(formats))
	slices.Sort(keys)
	return keys
}
func All() []TokenFormat {
	list := make([]TokenFormat, 0, len(formats))
	for _, name := range Names() {
		list = append(list, formats[name])
	}
	return list
}
func Select(names []string) ([]TokenFormat, error) {
	if len(names) == 0 {
		names = DefaultFormats
	}
	wanted := map[string]bool{}
	for _, key := range names {
		if !Known(key) {
			return nil, fmt.Errorf("不支持的 UI 输出格式 %q（可用：%s）", key, strings.Join(Names(), ", "))
		}
		wanted[key] = true
	}
	var list []TokenFormat
	for _, key := range slices.Sorted(maps.Keys(wanted)) {
		list = append(list, formats[key])
	}
	return list, nil
}
func Files(f TokenFormat, t *design.Tokens) (map[string][]byte, error) {
	if many, ok := f.(MultiFormat); ok {
		return many.GenerateFiles(t)
	}
	data, e := f.Generate(t)
	if e != nil {
		return nil, e
	}
	return map[string][]byte{f.Output(): data}, nil
}
func render(t *design.Tokens, list []TokenFormat) (map[string][]byte, error) {
	result := make(map[string][]byte)
	for _, format := range list {
		data, e := Files(format, t)
		if e != nil {
			return nil, fmt.Errorf("%s：%w", format.Name(), e)
		}
		maps.Copy(result, data)
	}
	return result, nil
}
func Build(t *design.Tokens) (map[string][]byte, error) { return render(t, All()) }
func BuildFor(t *design.Tokens, names []string) (map[string][]byte, error) {
	list, e := Select(names)
	if e != nil {
		return nil, e
	}
	return render(t, list)
}
