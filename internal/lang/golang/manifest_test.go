package golang

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

const goMod = `module example.com/app

go 1.22

require github.com/single/dep v1.0.0

require (
	github.com/x/y v1.2.3
	golang.org/x/sys v0.1.0 // indirect
	// 注释行
)
`

func TestDependencies_IF_046(t *testing.T) {
	got := Lang{}.Dependencies("go.mod", []byte(goMod))
	want := []spec.Dependency{
		{Ecosystem: "go", Name: "github.com/single/dep", Version: "v1.0.0", Line: 5},
		{Ecosystem: "go", Name: "github.com/x/y", Version: "v1.2.3", Line: 8},
		{Ecosystem: "go", Name: "golang.org/x/sys", Version: "v0.1.0", Line: 9, Indirect: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}

// localFetch 按 URL 路径返回本地数据；值为 "500" 时返回错误，没有的路径视为不存在。
func localFetch(routes map[string]string) spec.Fetch {
	return func(_ context.Context, u string) ([]byte, bool, error) {
		p := strings.TrimPrefix(u, ProxyURL)
		body, ok := routes[p]
		if body == "500" {
			return nil, false, errors.New(u + " 返回 500")
		}
		return []byte(body), ok, nil
	}
}

func TestLookup_IF_046(t *testing.T) {
	c := localFetch(map[string]string{
		"/github.com/!x/y/@v/list":        "v1.1.0\nv1.0.0\n",
		"/github.com/!x/y/@v/v1.0.0.info": `{"Version":"v1.0.0","Time":"2024-01-02T00:00:00Z"}`,
		"/github.com/!x/y/@v/v1.1.0.info": `{"Version":"v1.1.0","Time":"2024-03-01T00:00:00Z"}`,
		"/example.com/pseudo/@v/list":     "",
		"/example.com/pseudo/@latest":     `{"Version":"v0.0.0-2026","Time":"2026-11-30T00:00:00Z"}`,
		"/example.com/broken/@v/list":     "500",
	})
	ctx := context.Background()
	info, err := Lang{}.Lookup(ctx, c, "go", "github.com/X/y")
	if err != nil || !info.Exists || !info.FirstPublished.Equal(time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("取最早版本的时间：%+v %v", info, err)
	}
	if info, err := (Lang{}).Lookup(ctx, c, "go", "example.com/pseudo"); err != nil || !info.Exists || info.FirstPublished.Year() != 2026 {
		t.Fatalf("没有正式版本时取 @latest：%+v %v", info, err)
	}
	if info, err := (Lang{}).Lookup(ctx, c, "go", "example.com/missing"); err != nil || info.Exists {
		t.Fatalf("不存在的模块：%+v %v", info, err)
	}
	if _, err := (Lang{}).Lookup(ctx, c, "go", "example.com/broken"); err == nil {
		t.Fatal("包仓库返回 500 时应返回错误")
	}
}
