package python

import (
	"context"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

func dep(name, ver string, line int) spec.Dependency {
	return spec.Dependency{Ecosystem: "pypi", Name: name, Version: ver, Line: line}
}

func TestDependencies_IF_046(t *testing.T) {
	req := "# 注释\nrequests[socks]>=2.0 ; python_version < \"3.8\"\n-r base.txt\n\nflask==3.0.0  # web\n"
	if got := (Lang{}).Dependencies("requirements-dev.txt", []byte(req)); !reflect.DeepEqual(got, []spec.Dependency{dep("requests", ">=2.0", 2), dep("flask", "==3.0.0", 5)}) {
		t.Fatalf("requirements：%+v", got)
	}
	pyproject := `[project]
name = "app"
dependencies = [
  "httpx>=0.27",
  'pydantic',
]
optional = ["x"]

[tool.poetry.dependencies]
python = "^3.11"
rich = "^13.0"

[tool.poetry.group.dev.dependencies]
pytest = { version = "^8.0" }
`
	want := []spec.Dependency{dep("httpx", ">=0.27", 4), dep("pydantic", "", 5), dep("rich", "^13.0", 11), dep("pytest", "{ version = \"^8.0\" }", 14)}
	if got := (Lang{}).Dependencies("pyproject.toml", []byte(pyproject)); !reflect.DeepEqual(got, want) {
		t.Fatalf("pyproject：%+v", got)
	}
	inline := "[project]\ndependencies = [\"a>=1\", \"b\"]\n"
	if got := (Lang{}).Dependencies("pyproject.toml", []byte(inline)); !reflect.DeepEqual(got, []spec.Dependency{dep("a", ">=1", 2), dep("b", "", 2)}) {
		t.Fatalf("单行数组：%+v", got)
	}
}

func TestLookup_IF_046(t *testing.T) {
	routes := map[string]string{
		PyPIURL + "/requests/json": `{"releases":{"2.0.0":[{"upload_time_iso_8601":"2013-09-24T00:00:00.000000Z"}],` +
			`"0.2.0":[{"upload_time_iso_8601":"2011-02-14T00:00:00.000000Z"},{"upload_time_iso_8601":"2011-02-15T00:00:00.000000Z"}],"9.0":[]}}`,
		PyPIURL + "/garbled/json": "<html>",
	}
	fetch := func(_ context.Context, u string) ([]byte, bool, error) {
		b, ok := routes[u]
		return []byte(b), ok, nil
	}
	ctx := context.Background()
	if info, err := (Lang{}).Lookup(ctx, fetch, "pypi", "requests"); err != nil || !info.Exists || info.FirstPublished.Year() != 2011 || info.FirstPublished.Day() != 14 {
		t.Fatalf("取最早的上传时间：%+v %v", info, err)
	}
	if info, err := (Lang{}).Lookup(ctx, fetch, "pypi", "missing"); err != nil || info.Exists {
		t.Fatalf("不存在的包：%+v %v", info, err)
	}
	if _, err := (Lang{}).Lookup(ctx, fetch, "pypi", "garbled"); err == nil {
		t.Fatal("无法解析的响应应返回错误")
	}
}
