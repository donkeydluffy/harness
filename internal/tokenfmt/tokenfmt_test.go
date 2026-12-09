package tokenfmt

import (
	"testing"

	"github.com/donkeydluffy/harness/internal/design"
)

type fake struct{ name, out string }

func (f fake) Name() string                            { return f.name }
func (f fake) Output() string                          { return f.out }
func (f fake) Generate(*design.Tokens) ([]byte, error) { return []byte(f.name), nil }

func TestRegistry_IF_056(t *testing.T) {
	if all := All(); len(all) == 0 || all[0].Name() != "css" {
		t.Fatalf("内置格式应含 css：%v", all)
	}
	saved := formats
	defer func() { formats = saved }()
	formats = map[string]TokenFormat{}
	Register(fake{"b", "x/b"})
	Register(fake{"a", "x/a"})
	if all := All(); all[0].Name() != "a" || all[1].Name() != "b" {
		t.Errorf("All 应按 Name 排序：%v", all)
	}
	got, err := Build(&design.Tokens{})
	if err != nil || string(got["x/a"]) != "a" || string(got["x/b"]) != "b" || len(got) != 2 {
		t.Errorf("Build = %v, %v", got, err)
	}
	for _, dup := range []fake{{"a", "x/c"}, {"c", "x/a"}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("重复登记 %v 应 panic", dup)
				}
			}()
			Register(dup)
		}()
	}
}

type multiFake struct{ fake }

func (m multiFake) GenerateFiles(*design.Tokens) (map[string][]byte, error) {
	return map[string][]byte{m.out: []byte("main"), "x/extra": []byte("extra")}, nil
}

func TestMultiFormatAndSelect_IF_056(t *testing.T) {
	saved := formats
	defer func() { formats = saved }()
	formats = map[string]TokenFormat{}
	Register(fake{"css", "design/tokens.css"})
	Register(fake{"tailwind", "design/tailwind.theme.js"})
	Register(multiFake{fake{"multi", "x/main"}})

	if !Known("multi") || Known("unknown") {
		t.Fatalf("Known 判定错误")
	}
	if got, err := BuildFor(&design.Tokens{}, nil); err != nil || len(got) != 2 || got["x/main"] != nil {
		t.Fatalf("缺省 BuildFor 应只生成 css 与 tailwind：%v %v", got, err)
	}
	if got, err := BuildFor(&design.Tokens{}, []string{"multi", "multi"}); err != nil || len(got) != 2 || string(got["x/extra"]) != "extra" {
		t.Fatalf("多文件 BuildFor = %v, %v", got, err)
	}
	if _, err := BuildFor(&design.Tokens{}, []string{"bogus"}); err == nil {
		t.Fatal("未知格式应返回错误")
	}
}
