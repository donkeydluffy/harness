package openapi_test

import (
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/lang/openapi"
	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Analyzer = openapi.Lang{}

// ForPath 先按文件名模式匹配：只有 openapi*.yaml|yml|json 与 *.openapi.yaml|yml|json 是契约文件，其他 YAML/JSON 不是源文件。
func TestForPath_IF_004(t *testing.T) {
	for _, p := range []string{"api/openapi.yaml", "openapi-v2.yml", "docs/openapi.json", "api/users.openapi.yaml", "x/a.openapi.json"} {
		if l, ok := lang.ForPath(p); !ok || l.Name() != "openapi" {
			t.Errorf("%s 应归属 openapi：%v", p, ok)
		}
	}
	for _, p := range []string{"config.yaml", ".github/workflows/ci.yml", "package.json", "openapi.txt"} {
		if l, ok := lang.ForPath(p); ok {
			t.Errorf("%s 不应归属任何语言：%s", p, l.Name())
		}
	}
	if l, ok := lang.ForPath("a.ts"); !ok || l.Name() != "typescript" {
		t.Error("其余文件仍按扩展名匹配")
	}
	if _, ok := lang.CovererFor("openapi.yaml"); ok {
		t.Error("契约没有 Coverer")
	}
}

const yamlSpec = `openapi: 3.0.0
paths:
  /users/{id}:
    # 用户
    get:
      x-harness-interface: IF-001
      summary: 取用户   # 行尾注释
      parameters:
        - name: id
          in: path
      responses:
        "200":
          description: "ok # 不是注释"
    delete:
      responses:
        "204":
          description: gone
  /users:
    post:
      responses:
        "201":
          description: created
      x-harness-interface: IF-002
`

func TestAnchorsYAML_IF_035(t *testing.T) {
	got := (openapi.Lang{}).Anchors("api/openapi.yaml", []byte(yamlSpec))
	want := []spec.Decl{
		{ID: "IF-001", File: "api/openapi.yaml", Line: 6, Signature: `GET /users/{id} summary: 取用户 parameters: - name: id in: path responses: "200": description: "ok # 不是注释"`},
		{ID: "IF-002", File: "api/openapi.yaml", Line: 23, Signature: `POST /users responses: "201": description: created`},
	}
	if !reflect.DeepEqual(got, want) {
		for _, d := range got {
			t.Logf("%+v", d)
		}
		t.Fatal("anchors 不符")
	}
	var lines []int
	for _, c := range (openapi.Lang{}).Comments([]byte(yamlSpec)) {
		lines = append(lines, c.Line)
	}
	if !reflect.DeepEqual(lines, []int{4, 7}) {
		t.Fatalf("注释行：%v", lines)
	}
}

const jsonSpec = `{
  "openapi": "3.0.0",
  "paths": {
    "/users": {
      "post": {
        "x-harness-interface": "IF-003",
        "summary": "建用户 {不是括号}",
        "responses": {"201": {"description": "ok"}}
      }
    }
  }
}
`

func TestAnchorsJSON_IF_035(t *testing.T) {
	got := (openapi.Lang{}).Anchors("openapi.json", []byte(jsonSpec))
	want := []spec.Decl{{ID: "IF-003", File: "openapi.json", Line: 6,
		Signature: `POST /users { "summary": "建用户 {不是括号}", "responses": {"201": {"description": "ok"}} }`}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("anchors %+v", got)
	}
	if (openapi.Lang{}).Comments([]byte(jsonSpec)) != nil || (openapi.Lang{}).Imports([]byte(jsonSpec)) != nil {
		t.Fatal("JSON 没有注释与 import")
	}
}
