package typescript

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

var _ spec.Analyzer = Lang{}

func TestImports_IF_035(t *testing.T) {
	src := []byte(`import React from "react";
import { a,
  b } from '../mod1/a';
import "./side";
export { c } from "./c";
export * from './d';
const e = require("./e");
const f = await import('./f');
// import g from "./commented";
/* require("./blocked") */
const s = "import h from './in-string'";
const g = import(` + "`./dynamic/${x}`" + `);
obj.require("./member");
`)
	var got []string
	var lines []int
	for _, im := range (Lang{}).Imports(src) {
		got = append(got, im.Path)
		lines = append(lines, im.Line)
	}
	want := []string{"react", "../mod1/a", "./side", "./c", "./d", "./e", "./f"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("imports %v, want %v", got, want)
	}
	if !reflect.DeepEqual(lines, []int{1, 3, 4, 5, 6, 7, 8}) {
		t.Fatalf("lines %v", lines)
	}
}

func TestResolve_IF_035(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"src/mod1/a.ts", "src/mod1/index.tsx", "src/mod2/b.js", "src/mod3/c/index.js"} {
		os.MkdirAll(filepath.Join(dir, filepath.Dir(f)), 0o755)
		os.WriteFile(filepath.Join(dir, f), []byte("export {}\n"), 0o644)
	}
	for in, want := range map[string]string{
		"../mod1/a": "src/mod1", "../mod1": "src/mod1", "../mod2/b.js": "src/mod2", "../mod3/c": "src/mod3/c", "./x/../../mod1/a": "src/mod1",
	} {
		if got, ok := (Lang{}).Resolve(dir, "src/mod2/b.js", in); !ok || got != want {
			t.Errorf("Resolve(%q) = %q %v，want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"react", "@app/x", "../missing", "../../../outside"} {
		if got, ok := (Lang{}).Resolve(dir, "src/mod2/b.js", in); ok {
			t.Errorf("%s 不应解析为仓库内路径：%q", in, got)
		}
	}
}

func TestAnchors_IF_035(t *testing.T) {
	src := []byte(`import x from "y";

/**
 * 启动服务。
 */
// harness:IF-001
export async function serve(port: number,
    opts: { host: string }): Promise<void> {
  await listen(port);
}

// harness:IF-002
export interface Store<T> extends Base { get(id: string): T }

// harness:IF-003
export type Handler = (req: Request) =>
  Response;

// harness:IF-004
// 第二行说明
export class Api extends Base implements Svc {
}

// harness:IF-005
export const handle = (a: number): string => { return "" }

// harness:IF-006

serve(1);

// harness:IF-007
const local = 1;
`)
	got := (Lang{}).Anchors("src/a.ts", src)
	want := []spec.Decl{
		{ID: "IF-001", File: "src/a.ts", Line: 6, EntryLine: 9, Signature: "export async function serve(port: number, opts: { host: string }): Promise<void>"},
		{ID: "IF-002", File: "src/a.ts", Line: 12, Signature: "export interface Store<T> extends Base"},
		{ID: "IF-003", File: "src/a.ts", Line: 15, Signature: "export type Handler = (req: Request) => Response"},
		{ID: "IF-004", File: "src/a.ts", Line: 19, Signature: "export class Api extends Base implements Svc"},
		{ID: "IF-005", File: "src/a.ts", Line: 24, EntryLine: 25, Signature: "export const handle = (a: number): string =>"},
		{ID: "IF-006", File: "src/a.ts", Line: 27},
		{ID: "IF-007", File: "src/a.ts", Line: 31},
	}
	if !reflect.DeepEqual(got, want) {
		for _, d := range got {
			t.Logf("%+v", d)
		}
		t.Fatal("anchors 不符")
	}
	// 只改空白、注释与换行，签名不变。
	again := (Lang{}).Anchors("src/a.ts", []byte("// harness:IF-001\nexport async function serve(port: number, /* p */ opts: {   host: string }) : Promise<void>{}\n"))
	if again[0].Signature != "export async function serve(port: number, opts: { host: string }) : Promise<void>" {
		t.Fatalf("规范化：%q", again[0].Signature)
	}
}
