package app_test

import (
	"strings"
	"testing"
)

const depsOverview = "# 架构总览\n\n- Status: Draft\n\n" +
	"### MOD-01 api\n- Status: Active\n- Paths: internal/api/**\n- Public: internal/api/api.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 60\n\n" +
	"### MOD-02 store\n- Status: Active\n- Paths: internal/store/**\n- Public: internal/store/store.go\n- Depends: MOD-01\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 60\n\n" +
	"### MOD-03 cache\n- Status: Active\n- Paths: internal/cache/**\n- Public: internal/cache/cache.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 60\n"

// depsRepo 返回三个模块的 Go 项目：MOD-02 store import MOD-01 api 的公开包；extra 中的文件覆盖或追加。
func depsRepo(t *testing.T, extra map[string]string) string {
	t.Helper()
	files := map[string]string{
		"harness.json":                  `{"languages": ["go"], "sourcePaths": ["internal/**"]}`,
		"go.mod":                        "module demo\n\ngo 1.21\n",
		"docs/architecture/overview.md": depsOverview,
		"internal/api/api.go":           "package api\n\nfunc Serve() {}\n",
		"internal/api/route/route.go":   "package route\n\nfunc R() {}\n",
		"internal/store/store.go":       "package store\n\nimport \"demo/internal/api\"\n\nfunc Save() { api.Serve() }\n",
		"internal/cache/cache.go":       "package cache\n",
	}
	for k, v := range extra {
		files[k] = v
	}
	return writeTree(t, files)
}

func importing(pkg string, paths ...string) string {
	return "package " + pkg + "\n\nimport (\n\t\"" + strings.Join(paths, "\"\n\t\"") + "\"\n)\n"
}

// ---- AC-053-1 跨模块 import 须在 Depends 中 ----

func TestDeps_AC_053_1_N1(t *testing.T) {
	wantPass(t, checkJSON(t, depsRepo(t, nil), "deps.01"))
}

func TestDeps_AC_053_1_E1(t *testing.T) {
	dir := depsRepo(t, map[string]string{"internal/api/api.go": "package api\n\nimport _ \"demo/internal/store\"\n\nfunc Serve() {}\n"})
	v := wantViolation(t, checkJSON(t, dir, "deps.01"), "deps.01", "MOD-01 import 了 MOD-02", "不在 MOD-01 的 Depends 中")
	if v.File != "internal/api/api.go" || v.Line != 3 {
		t.Fatalf("应给出文件与行号：%+v", v)
	}
}

// TypeScript 的相对 import 跨模块引用未声明的模块（T-088）。
func TestDeps_AC_008_1_E1(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"internal/store/a.ts": "export const a = 1;\n",
		"internal/api/web.ts": "// 页面\nimport { a } from \"../store/a\";\nimport React from \"react\";\n",
	})
	v := wantViolation(t, checkJSON(t, dir, "deps.01"), "deps.01", "MOD-01 import 了 MOD-02", "不在 MOD-01 的 Depends 中")
	if v.File != "internal/api/web.ts" || v.Line != 2 {
		t.Fatalf("应给出文件与行号：%+v", v)
	}
}

// Python 的 from import 跨模块引用未声明的模块（T-089）。
func TestDeps_AC_008_1_E2(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"internal/store/a.py": "def f():\n    return 1\n",
		"internal/api/web.py": "import os\nfrom internal.store.a import f\n",
	})
	v := wantViolation(t, checkJSON(t, dir, "deps.01"), "deps.01", "MOD-01 import 了 MOD-02", "不在 MOD-01 的 Depends 中")
	if v.File != "internal/api/web.py" || v.Line != 2 {
		t.Fatalf("应给出文件与行号：%+v", v)
	}
}

// sourcePaths 内的 Python 文件不在任何模块的路径内（T-089）。
func TestDeps_AC_008_2_E1(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"harness.json": `{"languages": ["go", "python"], "sourcePaths": ["internal/**", "src/**"]}`,
		"src/x/y.py":   "x = 1\n",
	})
	if v := wantViolation(t, checkJSON(t, dir, "deps.02"), "deps.02", "src/x/y.py", "不属于任何模块"); v.File != "src/x/y.py" {
		t.Fatalf("应列出该文件：%+v", v)
	}
}

// MOD-02 声明依赖 MOD-03，其 Python 代码从未引用 MOD-03（T-089）。
func TestDeps_AC_008_4_E1(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"docs/architecture/overview.md": strings.Replace(depsOverview, "- Depends: MOD-01\n", "- Depends: MOD-01, MOD-03\n", 1),
		"internal/cache/c.py":           "x = 1\n",
		"internal/store/s.py":           "import os\n",
	})
	wantViolation(t, checkJSON(t, dir, "deps.03"), "deps.03", "MOD-02 的 Depends 声明了 MOD-03", "过时声明")
}

// 对 MOD-03 的 Python 引用只出现在测试文件中，仍是过时声明（T-089）。
func TestDeps_AC_008_4_B1(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"docs/architecture/overview.md": strings.Replace(depsOverview, "- Depends: MOD-01\n", "- Depends: MOD-01, MOD-03\n", 1),
		"internal/cache/c.py":           "x = 1\n",
		"internal/store/test_s.py":      "from internal.cache.c import x\n",
	})
	wantViolation(t, checkJSON(t, dir, "deps.03"), "deps.03", "MOD-02 的 Depends 声明了 MOD-03")
}

// Java 测试文件中的跨模块 import 不检查（T-090）。
func TestDeps_AC_008_1_B2(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"internal/store/S.java":     "package internal.store;\n\npublic class S {}\n",
		"internal/api/Api.java":     "package internal.api;\n\nimport java.util.List;\n\npublic class Api {}\n",
		"internal/api/ApiTest.java": "package internal.api;\n\nimport internal.store.S;\n\nclass ApiTest {}\n",
	})
	wantPass(t, checkJSON(t, dir, "deps.01"))
}

// MOD-02 声明的 MOD-01、MOD-03 都被使用：MOD-03 由 Java import 引用（T-090）。
func TestDeps_AC_008_4_N1(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"docs/architecture/overview.md": strings.Replace(depsOverview, "- Depends: MOD-01\n", "- Depends: MOD-01, MOD-03\n", 1),
		"internal/cache/C.java":         "package internal.cache;\n\npublic class C {}\n",
		"internal/store/Store.java":     "package internal.store;\n\nimport internal.cache.C;\n\npublic class Store {}\n",
	})
	wantPass(t, checkJSON(t, dir, "deps.03"))
}

// polyglot 返回 internal/<from> 中五种语言各一个引用 internal/<to> 的文件，以及被引用的目标文件（T-091）。
func polyglot(from, to string) map[string]string {
	d, f := "internal/"+to+"/", "internal/"+from+"/"
	return map[string]string{
		d + "t.ts": "export const t = 1;\n", d + "t.py": "t = 1\n", d + "T.java": "package internal." + to + ";\n\npublic class T {}\n", d + "t.h": "int t(void);\n",
		f + "r.go":   "package " + from + "\n\nimport _ \"demo/internal/" + to + "\"\n",
		f + "r.ts":   "import { t } from \"../" + to + "/t\";\n",
		f + "r.py":   "from internal." + to + ".t import t\n",
		f + "R.java": "package internal." + from + ";\n\nimport internal." + to + ".T;\n\npublic class R {}\n",
		f + "r.cc":   "#include \"../" + to + "/t.h\"\n",
	}
}

// violationFiles 返回某条规则的违规所在的文件。
func violationFiles(c checked, rule string) map[string]bool {
	out := map[string]bool{}
	for _, v := range c.vs {
		if v.Rule == rule {
			out[v.File] = true
		}
	}
	return out
}

// 五种语言各有一个从 MOD-02 到 MOD-01 的引用，MOD-01 在 MOD-02 的 Depends 中。
func TestDeps_AC_008_1_N1(t *testing.T) {
	wantPass(t, checkJSON(t, depsRepo(t, polyglot("store", "api")), "deps.01"))
}

// Java import 与 C++ include 跨模块引用未声明的模块，各报告一处违规。
func TestDeps_AC_008_1_E3(t *testing.T) {
	files := map[string]string{}
	for k, v := range polyglot("api", "store") {
		if !strings.HasSuffix(k, "r.go") && !strings.HasSuffix(k, "r.ts") && !strings.HasSuffix(k, "r.py") {
			files[k] = v
		}
	}
	c := checkJSON(t, depsRepo(t, files), "deps.01")
	if got := violationFiles(c, "deps.01"); len(got) != 2 || !got["internal/api/R.java"] || !got["internal/api/r.cc"] {
		t.Fatalf("应只报告 Java 与 C++ 各一处：%+v", c.vs)
	}
}

// 模块内部引用、标准库与第三方包不算跨模块引用。
func TestDeps_AC_008_1_B1(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"internal/api/x.ts":   "export const x = 1;\n",
		"internal/api/r.ts":   "import React from \"react\";\nimport { x } from \"./x\";\n",
		"internal/api/r.py":   "import os\nimport requests\n",
		"internal/api/r.cc":   "#include <vector>\n#include \"r.h\"\n",
		"internal/api/r.h":    "int r(void);\n",
		"internal/api/R.java": "package internal.api;\n\nimport java.util.List;\n\npublic class R {}\n",
	})
	wantPass(t, checkJSON(t, dir, "deps.01"))
}

// TypeScript 的 paths 别名与 Python 的动态 import 认不出来，按第三方处理。
func TestDeps_AC_008_1_B3(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"internal/store/x.ts": "export const x = 1;\n",
		"internal/api/r.ts":   "import { x } from \"@app/x\";\n",
		"internal/api/r.py":   "import importlib\nmod = importlib.import_module(\"internal.store.x\")\n",
	})
	wantPass(t, checkJSON(t, dir, "deps.01"))
}

func TestDeps_AC_008_2_N1(t *testing.T) {
	wantPass(t, checkJSON(t, depsRepo(t, polyglot("store", "api")), "deps.02"))
}

func TestDeps_AC_008_2_B1(t *testing.T) {
	wantPass(t, checkJSON(t, depsRepo(t, map[string]string{"scripts/a.ts": "export {};\n"}), "deps.02"))
}

func TestDeps_AC_008_2_B2(t *testing.T) {
	wantPass(t, checkJSON(t, depsRepo(t, map[string]string{"internal/x/ci.yaml": "on: push\n"}), "deps.02"))
}

// 五种语言混合的项目，harness check deps 对每种语言都报告依赖违规。
func TestDeps_AC_008_3_N1(t *testing.T) {
	c := checkJSON(t, depsRepo(t, polyglot("api", "store")), "deps")
	got := violationFiles(c, "deps.01")
	for _, f := range []string{"r.go", "r.ts", "r.py", "R.java", "r.cc"} {
		if !got["internal/api/"+f] {
			t.Errorf("没有报告 %s：%+v", f, c.vs)
		}
	}
}

// .kt 与 .java、.js 与 .ts、.h/.cpp 与 .cc 按同一种语言的规则解析。
func TestDeps_AC_008_3_B1(t *testing.T) {
	files := polyglot("api", "store")
	for _, k := range []string{"r.go", "r.ts", "r.py", "R.java", "r.cc"} {
		delete(files, "internal/api/"+k)
	}
	files["internal/api/R.kt"] = "package internal.api\n\nimport internal.store.T\n"
	files["internal/api/r.js"] = "const t = require(\"../store/t\");\n"
	files["internal/api/r.cpp"] = "#include \"../store/t.h\"\n"
	files["internal/api/r.h"] = "#include \"../store/t.h\"\n"
	c := checkJSON(t, depsRepo(t, files), "deps.01")
	got := violationFiles(c, "deps.01")
	for _, f := range []string{"R.kt", "r.js", "r.cpp", "r.h"} {
		if !got["internal/api/"+f] {
			t.Errorf("没有报告 %s：%+v", f, c.vs)
		}
	}
}

func TestDeps_AC_053_1_B1(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"internal/store/disk/disk.go": "package disk\n",
		"internal/store/extra.go":     importing("store", "fmt", "github.com/google/uuid", "demo/internal/store/disk"),
	})
	wantPass(t, checkJSON(t, dir, "deps.01"))
}

func TestDeps_AC_053_1_B2(t *testing.T) {
	dir := depsRepo(t, map[string]string{"internal/api/api_test.go": importing("api", "testing", "demo/internal/store")})
	wantPass(t, checkJSON(t, dir, "deps.01"))
}

// ---- AC-053-2 未归属文件 ----

func TestDeps_AC_053_2_N1(t *testing.T) {
	wantPass(t, checkJSON(t, depsRepo(t, nil), "deps.02"))
}

func TestDeps_AC_053_2_E1(t *testing.T) {
	dir := depsRepo(t, map[string]string{"internal/x/y.go": "package x\n"})
	if v := wantViolation(t, checkJSON(t, dir, "deps.02"), "deps.02", "internal/x/y.go", "不属于任何模块"); v.File != "internal/x/y.go" {
		t.Fatalf("应列出该文件：%+v", v)
	}
}

func TestDeps_AC_053_2_B1(t *testing.T) {
	wantPass(t, checkJSON(t, depsRepo(t, map[string]string{"scripts/a.go": "package main\n"}), "deps.02"))
}

// ---- AC-053-3 过时的 Depends ----

func TestDeps_AC_053_3_N1(t *testing.T) {
	wantPass(t, checkJSON(t, depsRepo(t, nil), "deps.03"))
}

func TestDeps_AC_053_3_E1(t *testing.T) {
	dir := depsRepo(t, map[string]string{"docs/architecture/overview.md": strings.Replace(depsOverview, "- Depends: MOD-01\n", "- Depends: MOD-01, MOD-03\n", 1)})
	wantViolation(t, checkJSON(t, dir, "deps.03"), "deps.03", "MOD-02 的 Depends 声明了 MOD-03", "过时声明")
}

func TestDeps_AC_053_3_B1(t *testing.T) {
	dir := depsRepo(t, map[string]string{
		"docs/architecture/overview.md": strings.Replace(depsOverview, "- Depends: MOD-01\n", "- Depends: MOD-01, MOD-03\n", 1),
		"internal/store/store_test.go":  importing("store", "testing", "demo/internal/cache"),
	})
	wantViolation(t, checkJSON(t, dir, "deps.03"), "deps.03", "MOD-02 的 Depends 声明了 MOD-03")
}

// ---- AC-035-2 跨模块 import 指向 Public ----

func TestDeps_AC_035_2_N1(t *testing.T) {
	wantPass(t, checkJSON(t, depsRepo(t, nil), "deps.04"))
}

func TestDeps_AC_035_2_E1(t *testing.T) {
	dir := depsRepo(t, map[string]string{"internal/store/route.go": importing("store", "demo/internal/api/route")})
	v := wantViolation(t, checkJSON(t, dir, "deps.04"), "deps.04", "demo/internal/api/route", "不在 MOD-01 的 Public")
	if v.File != "internal/store/route.go" || v.Line != 4 {
		t.Fatalf("应给出文件与行号：%+v", v)
	}
}

func TestDeps_AC_035_2_B1(t *testing.T) {
	dir := depsRepo(t, map[string]string{"internal/api/use.go": importing("api", "demo/internal/api/route")})
	wantPass(t, checkJSON(t, dir, "deps.04"))
}

func TestDeps_AC_035_2_B2(t *testing.T) {
	dir := depsRepo(t, map[string]string{"internal/store/store_test.go": importing("store", "testing", "demo/internal/api/route")})
	wantPass(t, checkJSON(t, dir, "deps.04"))
}

// ---- AC-035-1 模块声明 Public ----

func TestArch_AC_035_1_N1(t *testing.T) {
	wantPass(t, checkJSON(t, depsRepo(t, nil), "arch.01"))
}

func TestArch_AC_035_1_E1(t *testing.T) {
	dir := depsRepo(t, map[string]string{"docs/architecture/overview.md": strings.Replace(depsOverview, "- Public: internal/store/store.go\n", "", 1)})
	wantViolation(t, checkJSON(t, dir, "arch.01"), "arch.01", "MOD-02", "Public")
}
