package typescript

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

const packageJSON = `{
  "name": "app",
  "dependencies": {
    "lodash": "^4.17.21",
    "@scope/pkg": "1.0.0"
  },
  "scripts": { "test": "vitest" },
  "devDependencies": { "vitest": "^1.0.0" }
}
`

func TestDependencies_IF_046(t *testing.T) {
	got := Lang{}.Dependencies("package.json", []byte(packageJSON))
	want := []spec.Dependency{
		{Ecosystem: "npm", Name: "lodash", Version: "^4.17.21", Line: 4},
		{Ecosystem: "npm", Name: "@scope/pkg", Version: "1.0.0", Line: 5},
		{Ecosystem: "npm", Name: "vitest", Version: "^1.0.0", Line: 8},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}

func TestLookup_IF_046(t *testing.T) {
	routes := map[string]string{
		RegistryURL + "/lodash":       `{"name":"lodash","time":{"created":"2012-04-23T16:37:11.912Z","modified":"2024-01-01T00:00:00Z"}}`,
		RegistryURL + "/@scope%2fpkg": `{"time":{"created":"2026-11-25T00:00:00Z"}}`,
		RegistryURL + "/broken":       "500",
		RegistryURL + "/garbled":      "<html>",
	}
	fetch := func(_ context.Context, u string) ([]byte, bool, error) {
		b, ok := routes[u]
		if b == "500" {
			return nil, false, errors.New("500")
		}
		return []byte(b), ok, nil
	}
	ctx := context.Background()
	if info, err := (Lang{}).Lookup(ctx, fetch, "npm", "lodash"); err != nil || !info.Exists || info.FirstPublished.Year() != 2012 {
		t.Fatalf("lodash：%+v %v", info, err)
	}
	if info, err := (Lang{}).Lookup(ctx, fetch, "npm", "@scope/pkg"); err != nil || info.FirstPublished.Day() != 25 {
		t.Fatalf("带作用域的包：%+v %v", info, err)
	}
	if info, err := (Lang{}).Lookup(ctx, fetch, "npm", "missing"); err != nil || info.Exists {
		t.Fatalf("不存在的包：%+v %v", info, err)
	}
	for _, n := range []string{"broken", "garbled"} {
		if _, err := (Lang{}).Lookup(ctx, fetch, "npm", n); err == nil {
			t.Fatalf("%s 应返回错误", n)
		}
	}
}
