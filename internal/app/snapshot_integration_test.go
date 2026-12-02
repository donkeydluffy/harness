package app_test

import (
	"strings"
	"testing"
)

const (
	apiGo   = "package api\n\n// Serve 启动服务。\n//\n// harness:IF-001\nfunc Serve() error {\n\treturn nil\n}\n"
	storeGo = "package store\n\n// harness:IF-002\nfunc Save(b []byte) error {\n\treturn nil\n}\n"
)

// anchorRepo 返回带架构设计与 Go 源码的项目；extra 中的文件覆盖或追加，值为空串时删除。
func anchorRepo(t *testing.T, extra map[string]string) string {
	t.Helper()
	files := traced(t, basePRD)
	files["go.mod"] = "module demo\n\ngo 1.21\n"
	files["internal/api/api.go"] = apiGo
	files["internal/store/store.go"] = storeGo
	for k, v := range extra {
		if v == "" {
			delete(files, k)
		} else {
			files[k] = v
		}
	}
	return writeTree(t, files)
}

func snapshotOK(t *testing.T, dir string) string {
	t.Helper()
	if r := runHarness(t, dir, "snapshot"); r.Code != 0 {
		t.Fatalf("harness snapshot 失败：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	return readFile(t, dir, "docs/architecture/interfaces.txt")
}

// ---- AC-009-5（Go）接口锚点 ----

func TestCheckGo_AC_009_5_N1(t *testing.T) {
	wantPass(t, checkJSON(t, anchorRepo(t, nil), "if.01"))
}

func TestCheckGo_AC_009_5_E1(t *testing.T) {
	dir := anchorRepo(t, map[string]string{"internal/store/store.go": "package store\n\nfunc Save(b []byte) error { return nil }\n"})
	wantViolation(t, checkJSON(t, dir, "if.01"), "if.01", "IF-002", "没有锚点")
}

func TestCheckGo_AC_009_5_E2(t *testing.T) {
	dir := anchorRepo(t, map[string]string{"internal/api/b.go": "package api\n\n// harness:IF-001\nfunc Other() {}\n"})
	v := wantViolation(t, checkJSON(t, dir, "if.01"), "if.01", "IF-001 有 2 个锚点")
	if !strings.Contains(v.Msg, "internal/api/api.go:5") || !strings.Contains(v.Msg, "internal/api/b.go:3") {
		t.Fatalf("应给出两处位置：%s", v.Msg)
	}
}

func TestCheckGo_AC_009_5_E3(t *testing.T) {
	dir := anchorRepo(t, map[string]string{"internal/api/api.go": "package api\n",
		"internal/store/serve.go": "package store\n\n// harness:IF-001\nfunc Serve() error { return nil }\n"})
	if v := wantViolation(t, checkJSON(t, dir, "if.01"), "if.01", "IF-001 属于 MOD-01"); v.File != "internal/store/serve.go" {
		t.Fatalf("位置：%+v", v)
	}
}

// ---- AC-018-1、AC-018-2（Go）harness snapshot ----

func TestSnapshotGo_AC_018_1_N1(t *testing.T) {
	if got := snapshotOK(t, anchorRepo(t, nil)); !strings.Contains(got, "IF-001\nfunc Serve() error\n") {
		t.Fatalf("快照应包含 IF-001 的签名：\n%s", got)
	}
}

func TestSnapshotGo_AC_018_2_N1(t *testing.T) {
	dir := anchorRepo(t, nil)
	if a, b := snapshotOK(t, dir), snapshotOK(t, dir); a != b {
		t.Fatalf("两次提取应逐字节一致：\n%s\n----\n%s", a, b)
	}
}

func TestSnapshotGo_AC_018_2_B1(t *testing.T) {
	dir := anchorRepo(t, nil)
	before := snapshotOK(t, dir)
	editFile(t, dir, "internal/api/api.go", "// Serve 启动服务。", "// Serve 启动 HTTP 服务。", "return nil", "return fmt.Errorf(\"x\")")
	if after := snapshotOK(t, dir); after != before {
		t.Fatalf("只改函数体与注释时快照不应变化：\n%s", after)
	}
	wantPass(t, checkJSON(t, dir, "if.02"))
}

// ---- AC-009-4（Go）设计签名与快照一致 ----

func TestCheckGo_AC_009_4_N1(t *testing.T) {
	dir := anchorRepo(t, nil)
	snapshotOK(t, dir)
	wantPass(t, checkJSON(t, dir, "if.03"))
}

func TestCheckGo_AC_009_4_E1(t *testing.T) {
	dir := anchorRepo(t, map[string]string{"internal/store/store.go": strings.Replace(storeGo, "b []byte", "b []byte, n int", 1)})
	snapshotOK(t, dir)
	wantViolation(t, checkJSON(t, dir, "if.03"), "if.03", "IF-002", "设计为 func Save(b []byte) error", "代码为 func Save(b []byte, n int) error")
}

func TestCheckGo_AC_009_4_B1(t *testing.T) {
	dir := anchorRepo(t, nil)
	snapshotOK(t, dir)
	editFile(t, dir, "docs/architecture/modules/modules.md", "func Save(b []byte) error", "// Save 保存数据。\nfunc Save(\n\tb  []byte, // 数据\n) error")
	wantPass(t, checkJSON(t, dir, "if.03"))
}

// ---- AC-009-1、AC-009-3（Go）签名变化须登记 ----

// lockedAnchors 返回已生成快照、登记过 CHG-002 并执行过 harness lock 的项目，随后把 IF-002 的签名改为 Save(b []byte, n int) 并重新生成快照。
func lockedAnchors(t *testing.T) string {
	t.Helper()
	dir := anchorRepo(t, nil)
	snapshotOK(t, dir)
	addCHG(t, dir, "| CHG-002 | 2026-11-25 | 新增 | IF-002 | 锁定之前登记的变更不能说明之后的变化 |")
	lockOK(t, dir)
	editFile(t, dir, "internal/store/store.go", "b []byte", "b []byte, n int")
	snapshotOK(t, dir)
	return dir
}

func TestCheckGo_AC_009_3_N1(t *testing.T) {
	dir := lockedAnchors(t)
	addCHG(t, dir, "| CHG-003 | 2026-11-26 | 修改 | IF-002 | Breaking: Save 增加参数 n |")
	wantPass(t, checkJSON(t, dir, "if.04"))
}

func TestCheckGo_AC_009_1_E1(t *testing.T) {
	wantViolation(t, checkJSON(t, lockedAnchors(t), "if.04"), "if.04", "IF-002 签名有变化", "没有引用它的新 CHG", "MOD-01")
}

func TestCheckGo_AC_009_3_E1(t *testing.T) {
	dir := lockedAnchors(t)
	addCHG(t, dir, "| CHG-003 | 2026-11-26 | 修改 | IF-002 | Save 增加参数 n |")
	wantViolation(t, checkJSON(t, dir, "if.04"), "if.04", "IF-002", "Breaking:")
}

func TestCheckGo_AC_009_3_B1(t *testing.T) {
	dir := anchorRepo(t, nil)
	snapshotOK(t, dir)
	lockOK(t, dir)
	writeFile(t, dir, "internal/store/load.go", "package store\n\n// harness:IF-009\nfunc Load() ([]byte, error) { return nil, nil }\n")
	snapshotOK(t, dir)
	wantViolation(t, checkJSON(t, dir, "if.04"), "if.04", "IF-009 是新增的接口")
	addCHG(t, dir, "| CHG-002 | 2026-11-26 | 新增 | IF-009 | 新增 Load |")
	wantPass(t, checkJSON(t, dir, "if.04"))
}

// ---- AC-009-5、AC-018-1 TypeScript 锚点（T-088）----

func TestCheck_AC_009_5_E2(t *testing.T) {
	dir := anchorRepo(t, map[string]string{"internal/api/web.ts": "// harness:IF-001\nexport function serve(): void {}\n"})
	v := wantViolation(t, checkJSON(t, dir, "if.01"), "if.01", "IF-001 有 2 个锚点")
	if !strings.Contains(v.Msg, "internal/api/api.go:5") || !strings.Contains(v.Msg, "internal/api/web.ts:1") {
		t.Fatalf("应给出 Go 与 TypeScript 两处位置：%s", v.Msg)
	}
}

func TestCheck_AC_018_1_E1(t *testing.T) {
	dir := anchorRepo(t, map[string]string{
		"internal/api/api.go": "package api\n\nfunc Serve() error { return nil }\n",
		"internal/api/web.ts": "import { x } from \"./x\";\n\n// harness:IF-001\n\nserve();\n",
	})
	v := wantViolation(t, checkJSON(t, dir, "if.01"), "if.01", "IF-001 的锚点下一行不是声明")
	if v.File != "internal/api/web.ts" || v.Line != 3 {
		t.Fatalf("应给出锚点位置：%+v", v)
	}
}

// ---- AC-009-5 Python 锚点（T-089）----

func TestCheck_AC_009_5_N1(t *testing.T) {
	dir := anchorRepo(t, map[string]string{
		"internal/api/api.go":   "package api\n",
		"internal/api/serve.py": "# harness:IF-001\ndef serve() -> None:\n    return None\n",
	})
	wantPass(t, checkJSON(t, dir, "if.01"))
}

// ---- AC-009-5、AC-018-1 C/C++ 与多语言锚点（T-091）----

func TestCheck_AC_009_5_E1(t *testing.T) {
	dir := anchorRepo(t, map[string]string{"internal/store/store.cc": "int save(const char* b);\n", "internal/store/store.go": ""})
	wantViolation(t, checkJSON(t, dir, "if.01"), "if.01", "IF-002", "没有锚点")
}

func TestCheck_AC_009_5_E3(t *testing.T) {
	dir := anchorRepo(t, map[string]string{"internal/api/api.go": "package api\n",
		"internal/store/serve.cc": "// harness:IF-001\nint serve(void);\n"})
	if v := wantViolation(t, checkJSON(t, dir, "if.01"), "if.01", "IF-001 属于 MOD-01"); v.File != "internal/store/serve.cc" {
		t.Fatalf("位置：%+v", v)
	}
}

func TestSnapshot_AC_018_1_N1(t *testing.T) {
	dir := anchorRepo(t, map[string]string{
		"internal/api/api.go":     "package api\n",
		"internal/store/store.go": "package store\n",
		"internal/api/web.ts":     "// harness:IF-001\nexport function serve(port: number): void {\n}\n",
		"internal/store/save.py":  "# harness:IF-002\ndef save(b: bytes) -> None:\n    pass\n",
		"internal/api/Api.java":   "package internal.api;\n\npublic class Api {\n    // harness:IF-003\n    public int size() { return 0; }\n}\n",
		"internal/store/load.cc":  "// harness:IF-004\nint load(const char* id) {\n  return 0;\n}\n",
	})
	got := snapshotOK(t, dir)
	for _, want := range []string{"IF-001\nexport function serve(port: number): void\n", "IF-002\ndef save(b: bytes) -> None\n",
		"IF-003\npublic int size()\n", "IF-004\nint load(const char* id)\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("快照缺少 %q：\n%s", want, got)
		}
	}
}

// ---- AC-009-4 非 Go 接口的设计签名与快照（T-093）----

// tsDesignRepo 返回 IF-001 的设计签名为 TypeScript、实现在 web.ts 的项目；design 为设计代码块正文，code 为实现文件。
func tsDesignRepo(t *testing.T, design, code string) string {
	t.Helper()
	files := arch(t, "modules/modules.md", "```go\n// IF-001\nfunc Serve() error\n```", "```ts\n// IF-001\n"+design+"\n```")
	mods := files["docs/architecture/modules/modules.md"]
	dir := anchorRepo(t, map[string]string{
		"docs/architecture/modules/modules.md": mods,
		"internal/api/api.go":                  "package api\n",
		"internal/api/web.ts":                  code,
	})
	snapshotOK(t, dir)
	return dir
}

const webTS = "// harness:IF-001\nexport function serve(port: number): void {\n}\n"

func TestCheck_AC_009_4_N1(t *testing.T) {
	wantPass(t, checkJSON(t, tsDesignRepo(t, "export function serve(port: number): void", webTS), "if.03"))
}

func TestCheck_AC_009_4_E1(t *testing.T) {
	code := strings.Replace(webTS, "port: number", "port: number, host: string", 1)
	dir := tsDesignRepo(t, "export function serve(port: number): void", code)
	wantViolation(t, checkJSON(t, dir, "if.03"), "if.03", "IF-001",
		"设计为 export function serve(port: number): void", "代码为 export function serve(port: number, host: string): void")
}

func TestCheck_AC_009_4_B1(t *testing.T) {
	design := "// 启动服务。\nexport function serve(\n  port: number /* 端口 */\n): void"
	wantPass(t, checkJSON(t, tsDesignRepo(t, design, webTS), "if.03"))
}

// ---- AC-018-1、AC-018-2 契约文件与快照（T-093）----

const (
	userProto   = "syntax = \"proto3\";\n\nservice Users {\n  // harness:IF-001\n  rpc Get(GetRequest) returns (User);\n}\n"
	openapiYAML = "openapi: 3.0.0\npaths:\n  /items:\n    # 列表\n    get:\n      x-harness-interface: IF-002\n      responses:\n        \"200\":\n          description: ok\n"
)

func contractRepo(t *testing.T, extra map[string]string) string {
	t.Helper()
	files := map[string]string{
		"internal/api/api.go":         "package api\n",
		"internal/store/store.go":     "package store\n",
		"internal/api/users.proto":    userProto,
		"internal/store/openapi.yaml": openapiYAML,
		"internal/store/config.yaml":  "x-harness-interface: IF-009\n",
		"internal/store/save.ts":      "// harness:IF-003\nexport function save(b: string): void {\n  return;\n}\n",
	}
	for k, v := range extra {
		files[k] = v
	}
	return anchorRepo(t, files)
}

func TestSnapshot_AC_018_1_N2(t *testing.T) {
	got := snapshotOK(t, contractRepo(t, nil))
	for _, want := range []string{"IF-001\nrpc Get(GetRequest) returns (User)\n", "IF-002\nGET /items responses: \"200\": description: ok\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("快照缺少 %q：\n%s", want, got)
		}
	}
}

func TestSnapshot_AC_018_1_B1(t *testing.T) {
	if got := snapshotOK(t, contractRepo(t, nil)); strings.Contains(got, "IF-009") {
		t.Fatalf("config.yaml 不是契约文件，不应提取：\n%s", got)
	}
}

func TestSnapshot_AC_018_2_N1(t *testing.T) {
	dir := contractRepo(t, nil)
	first := snapshotOK(t, dir)
	if second := snapshotOK(t, dir); second != first {
		t.Fatalf("两次提取不一致：\n%s\n---\n%s", first, second)
	}
}

func TestSnapshot_AC_018_2_B1(t *testing.T) {
	before := snapshotOK(t, contractRepo(t, nil))
	after := snapshotOK(t, contractRepo(t, map[string]string{
		"internal/store/save.ts":      "// harness:IF-003\n// 保存。\nexport function save(b: string): void {\n  console.log(b);\n}\n",
		"internal/store/openapi.yaml": strings.Replace(openapiYAML, "# 列表", "# 列出全部条目", 1) + "# 文件末尾的注释\n",
		"internal/api/users.proto":    strings.Replace(userProto, "  // harness:IF-001\n", "  // harness:IF-001\n  // 取用户\n", 1),
	}))
	if after != before {
		t.Fatalf("只改函数体与注释，快照应不变：\n%s\n---\n%s", before, after)
	}
}

// ---- AC-009-1 ~ AC-009-3 接口变更登记与通知清单（T-095）----

func TestCheck_AC_009_1_N1(t *testing.T) {
	dir := lockedAnchors(t)
	addCHG(t, dir, "| CHG-003 | 2026-11-26 | 修改 | IF-002 | Breaking: Save 增加参数 n |")
	wantPass(t, checkJSON(t, dir, "if.04"))
}

func TestCheck_AC_009_1_E1(t *testing.T) {
	wantViolation(t, checkJSON(t, lockedAnchors(t), "if.04"), "if.04", "IF-002 签名有变化", "没有引用它的新 CHG 条目或 ADR")
}

func TestCheck_AC_009_1_B1(t *testing.T) {
	dir := lockedAnchors(t)
	writeFile(t, dir, "docs/adr/ADR-001-save.md", sprintf(adr, "Accepted", "IF-002", ""))
	wantPass(t, checkJSON(t, dir, "if.04"))
}

func TestCheck_AC_009_2_N1(t *testing.T) {
	dir := lockedAnchors(t)
	editFile(t, dir, "docs/architecture/overview.md", "- Paths: internal/api/**\n", "- Paths: internal/api/**\n- Owner: @alice, @acme/api\n")
	wantViolation(t, checkJSON(t, dir, "if.04"), "if.04", "受影响的下游模块：MOD-01（@alice, @acme/api）")
}

func TestCheck_AC_009_2_B1(t *testing.T) {
	wantViolation(t, checkJSON(t, lockedAnchors(t), "if.04"), "if.04", "受影响的下游模块：MOD-01（无负责人）")
}

func TestCheck_AC_009_3_N1(t *testing.T) {
	dir := lockedAnchors(t)
	addCHG(t, dir, "| CHG-003 | 2026-11-26 | 修改 | IF-002 | Breaking: Save 增加参数 n |")
	wantPass(t, checkJSON(t, dir, "if.04"))
}

func TestCheck_AC_009_3_E1(t *testing.T) {
	dir := lockedAnchors(t)
	addCHG(t, dir, "| CHG-003 | 2026-11-26 | 修改 | IF-002 | Save 增加参数 n |")
	wantViolation(t, checkJSON(t, dir, "if.04"), "if.04", "IF-002", "Breaking:")
}

func TestCheck_AC_009_3_E2(t *testing.T) {
	dir := anchorRepo(t, nil)
	snapshotOK(t, dir)
	addCHG(t, dir, "| CHG-002 | 2026-11-25 | 新增 | IF-002 | 锁定之前的登记 |")
	lockOK(t, dir)
	writeFile(t, dir, "internal/store/store.go", "package store\n\nfunc Save(b []byte) error { return nil }\n")
	snapshotOK(t, dir)
	addCHG(t, dir, "| CHG-003 | 2026-11-26 | 删除 | IF-002 | 不再提供 Save |")
	wantViolation(t, checkJSON(t, dir, "if.04"), "if.04", "IF-002 已删除", "Breaking:")
}

func TestCheck_AC_009_3_B1(t *testing.T) {
	dir := anchorRepo(t, nil)
	snapshotOK(t, dir)
	lockOK(t, dir)
	writeFile(t, dir, "internal/store/load.go", "package store\n\n// harness:IF-009\nfunc Load() ([]byte, error) { return nil, nil }\n")
	snapshotOK(t, dir)
	addCHG(t, dir, "| CHG-002 | 2026-11-26 | 新增 | IF-009 | 新增 Load |")
	wantPass(t, checkJSON(t, dir, "if.04"))
}

// 设计阶段登记的 CHG 在实现前已被锁定，新增接口的快照随后出现，仍算已登记（T-119）。
func TestCheck_AC_009_3_B1_LockedBeforeImpl(t *testing.T) {
	dir := anchorRepo(t, nil)
	snapshotOK(t, dir)
	addCHG(t, dir, "| CHG-002 | 2026-11-26 | 新增 | IF-009 | 设计阶段登记 Load |")
	lockOK(t, dir)
	writeFile(t, dir, "internal/store/load.go", "package store\n\n// harness:IF-009\nfunc Load() ([]byte, error) { return nil, nil }\n")
	snapshotOK(t, dir)
	wantPass(t, checkJSON(t, dir, "if.04"))
}

// 新增接口没有任何引用它的 CHG 或 ADR 时仍失败（T-119）。
func TestCheck_AC_009_1_E1_NewWithoutRecord(t *testing.T) {
	dir := anchorRepo(t, nil)
	snapshotOK(t, dir)
	lockOK(t, dir)
	writeFile(t, dir, "internal/store/load.go", "package store\n\n// harness:IF-009\nfunc Load() ([]byte, error) { return nil, nil }\n")
	snapshotOK(t, dir)
	wantViolation(t, checkJSON(t, dir, "if.04"), "if.04", "IF-009 是新增的接口", "没有引用它的")
}
