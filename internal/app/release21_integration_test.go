package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkNoWarn(t *testing.T, dir string, rules ...string) {
	t.Helper()
	args := append([]string{"check"}, rules...)
	args = append(args, "--json")
	r := runHarness(t, dir, args...)
	var rep struct{ Violations, Warnings []violation }
	if err := json.Unmarshal([]byte(r.Stdout), &rep); err != nil || r.Code != 0 || len(rep.Violations) != 0 || len(rep.Warnings) != 0 {
		t.Fatalf("期望 0 违规 0 告警：code=%d err=%v violations=%+v warnings=%+v", r.Code, err, rep.Violations, rep.Warnings)
	}
}

func writeTSBin(t *testing.T, dir, name, script string) {
	t.Helper()
	p := filepath.Join(dir, "node_modules", ".bin", name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
}

// ---- FR-084 / AC-084-1: Rust 测试有效性检查器 ----

func r21RustRepo(t *testing.T, extra map[string]string) string {
	t.Helper()
	files := traced(t, basePRD,
		"overview.md", "- Paths: internal/api/**\n- Public: internal/api/api.go", "- Paths: src/api.rs\n- Public: src/api.rs",
		"overview.md", "- Paths: internal/store/**\n- Public: internal/store/store.go", "- Paths: src/store.rs, src/store_test.rs, src/mock.rs\n- Public: src/store.rs")
	files["harness.json"] = `{"languages": ["rust"], "sourcePaths": ["src/**", "tests/**"], "baseline": "main"}`
	files["Cargo.toml"] = "[package]\nname = \"demo\"\n"
	files["src/lib.rs"] = "pub mod api;\npub mod store;\npub mod mock;\n"
	files["src/api.rs"] = "pub fn serve() -> i32 { 1 }\n"
	files["src/mock.rs"] = "pub fn fake() -> i32 { 0 }\n"
	files["src/store.rs"] = "pub fn save(x: i32) -> i32 { x + 1 }\n"
	for k, v := range extra {
		files[k] = v
	}
	return writeTree(t, files)
}

func TestRelease21_AC_084_1_N1(t *testing.T) {
	dir := r21RustRepo(t, map[string]string{
		"tests/init.rs": "#[test]\n#[allow(non_snake_case)]\nfn init_AC_001_1_N1() {\n    assert_eq!(demo::api::serve(), 1);\n}\n",
		"src/store.rs": `pub fn save(x: i32) -> i32 { x + 1 }
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn save_IF_002() { assert_eq!(save(1), 2); }
    #[test]
    #[should_panic]
    fn panic_AC_001_1_E1() { panic!("bad"); }
}
`,
	})
	checkNoWarn(t, dir, "test.04", "test.05")
}

func TestRelease21_AC_084_1_E1(t *testing.T) {
	dir := r21RustRepo(t, map[string]string{
		"tests/init.rs": "#[test]\nfn empty_AC_001_1_N1() {}\n",
		"src/store.rs":  "pub fn save(x: i32) -> i32 { x }\n#[cfg(test)]\nmod tests {\n    #[test]\n    fn triv_IF_002() { assert!(true); assert_eq!(x, x); }\n}\n",
	})
	c := checkJSON(t, dir, "test.04")
	wantViolation(t, c, "test.04", "empty_AC_001_1_N1", "没有断言")
	wantViolation(t, c, "test.04", "triv_IF_002", "只有恒真断言")
}

func TestRelease21_AC_084_1_E2(t *testing.T) {
	dir := r21RustRepo(t, map[string]string{
		"src/store.rs": "pub fn save(x: i32) -> i32 { x }\n#[cfg(test)]\nmod tests {\n    use crate::mock;\n    #[test]\n    fn save_IF_002() { assert_eq!(mock::fake(), 0); }\n}\n",
	})
	wantViolation(t, checkJSON(t, dir, "test.05"), "test.05", "save_IF_002", "MOD-02", "crate::mock")
}

func TestRelease21_AC_084_1_E3(t *testing.T) {
	dir := r21RustRepo(t, map[string]string{
		"tests/init.rs": "#[test]\nfn init_AC_001_1_N1() {\n    assert_eq!(demo::api::serve(), 1);\n    assert_ne!(demo::api::serve(), 2);\n}\n",
	})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "init")
	git(t, dir, "checkout", "-q", "-b", "feat")

	// 减少断言数
	writeFile(t, dir, "tests/init.rs", "#[test]\nfn init_AC_001_1_N1() {\n    assert_eq!(demo::api::serve(), 1);\n}\n")
	wantViolation(t, checkJSON(t, dir, "test.06"), "test.06", "init_AC_001_1_N1", "从 2 个减到 1 个")
	// 新增 #[ignore] 跳过标记
	writeFile(t, dir, "tests/init.rs", "#[test]\n#[ignore]\nfn init_AC_001_1_N1() {\n    assert_eq!(demo::api::serve(), 1);\n    assert_ne!(demo::api::serve(), 2);\n}\n")
	wantViolation(t, checkJSON(t, dir, "test.06"), "test.06", "init_AC_001_1_N1", "新增了跳过标记")
	// 删除被追溯测试
	writeFile(t, dir, "tests/init.rs", "// removed\n")
	wantViolation(t, checkJSON(t, dir, "test.06"), "test.06", "init_AC_001_1_N1", "被删除")
}

func TestRelease21_AC_084_1_B1(t *testing.T) {
	dir := r21RustRepo(t, map[string]string{
		"tests/int.rs": "use crate::mock;\n#[test]\nfn save_IF_002() { assert_eq!(mock::fake(), 0); }\n#[test]\nfn plain_untraced() {}\n",
		"src/store.rs": "pub fn helper_AC_001_1_N1() { let _ = \"assert_eq!(a, b)\"; }\n// assert!(x)\n",
	})
	checkNoWarn(t, dir, "test.04", "test.05")
}

// ---- FR-084 / AC-084-2: Swift 测试有效性检查器 ----

func r21SwiftRepo(t *testing.T, extra map[string]string) string {
	t.Helper()
	files := traced(t, basePRD,
		"overview.md", "- Paths: internal/api/**\n- Public: internal/api/api.go", "- Paths: Sources/App/**\n- Public: Sources/App/App.swift",
		"overview.md", "- Paths: internal/store/**\n- Public: internal/store/store.go", "- Paths: Sources/Core/**, Sources/MockCore/**\n- Public: Sources/Core/Store.swift")
	files["harness.json"] = `{"languages": ["swift"], "sourcePaths": ["Sources/**", "Tests/**"], "baseline": "main"}`
	files["Package.swift"] = "// swift-tools-version: 6.0\nimport PackageDescription\nlet package = Package(name: \"Demo\", targets: [.target(name: \"App\"), .target(name: \"Core\"), .target(name: \"MockCore\")])\n"
	files["Sources/App/App.swift"] = "public func serve() -> Int { 1 }\n"
	files["Sources/Core/Store.swift"] = "public func save() -> Int { 2 }\n"
	files["Sources/MockCore/Mock.swift"] = "public func fake() -> Int { 0 }\n"
	for k, v := range extra {
		files[k] = v
	}
	return writeTree(t, files)
}

func TestRelease21_AC_084_2_N1(t *testing.T) {
	dir := r21SwiftRepo(t, map[string]string{
		"Tests/CoreTests/StoreTests.swift": `import XCTest
import Testing
@testable import Core

final class StoreTests: XCTestCase {
    func testInit_AC_001_1_N1() throws {
        let got = try XCTUnwrap(save())
        XCTAssertEqual(got, 2)
    }
}

@Test
func save_IF_002() {
    #expect(save() == 2)
}
`,
	})
	checkNoWarn(t, dir, "test.04", "test.05")
}

func TestRelease21_AC_084_2_E1(t *testing.T) {
	dir := r21SwiftRepo(t, map[string]string{
		"Tests/CoreTests/StoreTests.swift": `import XCTest
import Testing

final class StoreTests: XCTestCase {
    func testEmpty_AC_001_1_N1() {}
    func testTriv_AC_001_1_E1() { XCTAssertTrue(true) }
}

@Test
func save_IF_002() { #expect(got == got) }
`,
	})
	c := checkJSON(t, dir, "test.04")
	wantViolation(t, c, "test.04", "testEmpty_AC_001_1_N1", "没有断言")
	wantViolation(t, c, "test.04", "testTriv_AC_001_1_E1", "只有恒真断言")
	wantViolation(t, c, "test.04", "save_IF_002", "只有恒真断言")
}

func TestRelease21_AC_084_2_E2(t *testing.T) {
	dir := r21SwiftRepo(t, map[string]string{
		"Tests/CoreTests/StoreTests.swift": "import Testing\nimport MockCore\n@Test func save_IF_002() { #expect(fake() == 0) }\n",
	})
	wantViolation(t, checkJSON(t, dir, "test.05"), "test.05", "save_IF_002", "MOD-02", "MockCore")
}

func TestRelease21_AC_084_2_E3(t *testing.T) {
	dir := r21SwiftRepo(t, map[string]string{
		"Tests/CoreTests/StoreTests.swift": "import Testing\n@Test func save_IF_002() {\n    #expect(save() == 2)\n    #require(save() != 0)\n}\n",
	})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "init")
	git(t, dir, "checkout", "-q", "-b", "feat")

	writeFile(t, dir, "Tests/CoreTests/StoreTests.swift", "import Testing\n@Test func save_IF_002() {\n    #expect(save() == 2)\n}\n")
	wantViolation(t, checkJSON(t, dir, "test.06"), "test.06", "save_IF_002", "从 2 个减到 1 个")

	writeFile(t, dir, "Tests/CoreTests/StoreTests.swift", "import Testing\n@Test(.disabled(\"wip\")) func save_IF_002() {\n    #expect(save() == 2)\n    #require(save() != 0)\n}\n")
	wantViolation(t, checkJSON(t, dir, "test.06"), "test.06", "save_IF_002", "新增了跳过标记")

	writeFile(t, dir, "Tests/CoreTests/StoreTests.swift", "import Testing\n")
	wantViolation(t, checkJSON(t, dir, "test.06"), "test.06", "save_IF_002", "被删除")
}

func TestRelease21_AC_084_2_B1(t *testing.T) {
	dir := r21SwiftRepo(t, map[string]string{
		"Tests/AppIntegrationTests/FlowTests.swift": `import XCTest
import MockCore
final class FlowTests: XCTestCase {
    func testSave_IF_002() {
        // XCTSkip("fake")
        let _ = """
        XCTAssertTrue(false)
        """
        let _ = #"XCTSkip("raw")"#
        XCTAssertEqual(fake(), 0)
    }
}
`,
	})
	checkNoWarn(t, dir, "test.04", "test.05")
}

// ---- FR-085 / AC-085-1: TypeScript/JavaScript 单元测试覆盖率采集 ----

const tsUnitStore = "// harness:IF-002\nexport function save(x: number): number {\n  return x + 1;\n}\n"

func tsUnitRepo(t *testing.T, runner, cwd string, hit int, mixedGo bool) string {
	t.Helper()
	prefix := ""
	if cwd != "" {
		prefix = cwd + "/"
	}
	storePath := prefix + "src/store.ts"
	langs := `["typescript"]`
	if mixedGo {
		langs = `["go", "typescript"]`
	}
	tools := ""
	if cwd != "" {
		tools = `, "tools": {"typescript": {"cwd": "` + cwd + `"}}`
	}
	formal := `<testsuites><testsuite name="store.test.ts"><testcase name="serve IF_001" classname="store.test.ts"/><testcase name="save IF_002" classname="store.test.ts"/></testsuite></testsuites>`
	dir := anchorRepo(t, map[string]string{
		"harness.json":             `{"languages": ` + langs + `, "sourcePaths": ["internal/**", "src/**", "apps/**"]` + tools + `}`,
		"internal/store/store.go":  "",
		"internal/api/api_test.go": apiTest,
		storePath:                  tsUnitStore,
		prefix + "package.json":    `{"devDependencies":{"` + runner + `":"^2.0.0"}}`,
		".harness/reports/ts.xml":  formal,
	})
	editFile(t, dir, "docs/architecture/overview.md", "internal/store/**", prefix+"src/**")
	if !mixedGo {
		editFile(t, dir, "docs/architecture/overview.md", "- Core: true\n- Coverage: 80", "- Core: false")
		os.RemoveAll(filepath.Join(dir, "internal"))
	}
	hitStr := "0"
	if hit > 0 {
		hitStr = "1"
	}
	workDir := dir
	if cwd != "" {
		workDir = filepath.Join(dir, filepath.FromSlash(cwd))
	}
	if runner == "vitest" {
		writeTSBin(t, workDir, "vitest", `
cov=""
junit=""
for a in "$@"; do
  case "$a" in
    --coverage.reportsDirectory=*) cov="${a#*=}" ;;
    --outputFile=*) junit="${a#*=}" ;;
  esac
done
mkdir -p "$cov"
cat > "$junit" <<EOF
<testsuites><testsuite name="store.test.ts"><testcase name="save IF_002" classname="store.test.ts"/></testsuite></testsuites>
EOF
cat > "$cov/coverage-final.json" <<EOF
{"$PWD/src/store.ts":{"path":"$PWD/src/store.ts","statementMap":{"0":{"start":{"line":3}}},"s":{"0":`+hitStr+`}}}
EOF
`)
	} else {
		writeTSBin(t, workDir, "jest", `
cov=""
for a in "$@"; do
  case "$a" in
    --coverageDirectory=*) cov="${a#*=}" ;;
  esac
done
mkdir -p "$cov"
cat > "$JEST_JUNIT_OUTPUT_FILE" <<EOF
<testsuites><testsuite name="jest"><testcase name="save IF_002" classname="store.test.ts"/></testsuite></testsuites>
EOF
cat > "$cov/lcov.info" <<EOF
SF:$PWD/src/store.ts
DA:3,`+hitStr+`
end_of_record
EOF
`)
	}
	return dir
}

func TestRelease21_AC_085_1_N1(t *testing.T) {
	dir := tsUnitRepo(t, "vitest", "", 1, false)
	if r := runHarness(t, dir, "check", "unit"); r.Code != 0 {
		t.Fatalf("vitest harness check unit 失败：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	checkNoWarn(t, dir, "unit.02", "unit.03")
}

func TestRelease21_AC_085_1_N2(t *testing.T) {
	dir := tsUnitRepo(t, "jest", "", 1, false)
	if r := runHarness(t, dir, "check", "unit"); r.Code != 0 {
		t.Fatalf("jest harness check unit 失败：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	checkNoWarn(t, dir, "unit.02", "unit.03")
}

func TestRelease21_AC_085_1_E1(t *testing.T) {
	dir := tsUnitRepo(t, "vitest", "", 0, false)
	runHarness(t, dir, "check", "unit")
	wantViolation(t, checkJSON(t, dir, "unit.02"), "unit.02", "IF-002 的单元测试 save IF_002 没有调用 IF-002")
}

func TestRelease21_AC_085_1_E2(t *testing.T) {
	// 无 vitest/jest 配置
	dir1 := writeTree(t, map[string]string{
		"harness.json": `{"languages": ["typescript"], "sourcePaths": ["src/**"]}`,
		"package.json": `{"name":"demo"}`,
		"src/a.ts":     "export const a = 1;\n",
	})
	if r := runHarness(t, dir1, "check", "unit"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "@vitest/coverage-v8") {
		t.Fatalf("缺少运行器应非 0 并提示安装：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	// 缺少 @vitest/coverage-v8 插件
	dir2 := tsUnitRepo(t, "vitest", "", 1, false)
	writeTSBin(t, dir2, "vitest", "echo 'MISSING DEPENDENCY @vitest/coverage-v8' >&2\nexit 1\n")
	if r := runHarness(t, dir2, "check", "unit"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "@vitest/coverage-v8") {
		t.Fatalf("缺少覆盖率插件应非 0 并提示安装：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
}

func TestRelease21_AC_085_1_B1(t *testing.T) {
	dir := tsUnitRepo(t, "vitest", "", 1, true)
	formal := readFile(t, dir, ".harness/reports/ts.xml")
	runGoTests(t, dir)
	if r := runHarness(t, dir, "check", "unit"); r.Code != 0 {
		t.Fatalf("混合项目 harness check unit 失败：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	var rep struct{ Modules map[string]float64 }
	_ = json.Unmarshal([]byte(readFile(t, dir, ".harness/reports/unit.json")), &rep)
	if rep.Modules["MOD-01"] <= 0 || rep.Modules["MOD-02"] != 100 {
		t.Fatalf("Go MOD-01 与 TS MOD-02 均应计入覆盖率：%v", rep.Modules)
	}
	if got := readFile(t, dir, ".harness/reports/ts.xml"); got != formal {
		t.Fatalf("正式测试报告被覆盖：%q", got)
	}
	checkNoWarn(t, dir, "unit.02")
}

func TestRelease21_AC_085_1_B2(t *testing.T) {
	dir := tsUnitRepo(t, "vitest", "apps/web", 1, false)
	if r := runHarness(t, dir, "check", "unit"); r.Code != 0 {
		t.Fatalf("子目录 cwd harness check unit 失败：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	var rep struct {
		Interfaces map[string]struct{ EntryHit bool }
		Modules    map[string]float64
	}
	_ = json.Unmarshal([]byte(readFile(t, dir, ".harness/reports/unit.json")), &rep)
	if !rep.Interfaces["IF-002"].EntryHit || rep.Modules["MOD-02"] != 100 {
		t.Fatalf("子目录 apps/web 覆盖率应记录：%+v", rep)
	}
	checkNoWarn(t, dir, "unit.02", "unit.03")
}
