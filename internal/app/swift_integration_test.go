package app_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
)

// Release 9 Swift 语言支持（FR-062）：swift、swiftlint、git 用 PATH 上的替身脚本，不依赖本机工具链。

const swiftCfg = `{"languages": ["swift"], "sourcePaths": ["Sources/**", "Tests/**"]}`

// ---- AC-062-1 init --lang swift ----

func TestSwift_AC_062_1_N1(t *testing.T) {
	dir := initDir(t, "swift")
	for _, f := range []string{".swift-format", ".swiftlint.yml", "docs/lang/swift.md"} {
		if !exists(dir, f) {
			t.Errorf("应生成 %s", f)
		}
	}
	var cfg struct {
		Languages   []string
		SourcePaths []string
	}
	json.Unmarshal([]byte(readFile(t, dir, "harness.json")), &cfg)
	if strings.Join(cfg.Languages, ",") != "swift" || !strings.Contains(strings.Join(cfg.SourcePaths, ","), "Sources/**") {
		t.Fatalf("Swift 项目配置：%+v", cfg)
	}
}

func TestSwift_AC_062_1_N2(t *testing.T) {
	dir := initDir(t, "swift")
	ci := readFile(t, dir, ".github/workflows/harness.yml")
	if !strings.Contains(ci, "runs-on: macos-latest\n") || !strings.Contains(ciTestCommand(t, dir, ci, "swift"), "swift test --xunit-output") {
		t.Fatalf("Swift GitHub Actions 应使用 macos-latest 并运行 swift test --xunit-output：\n%s", ci)
	}
}

func TestSwift_AC_062_1_B1(t *testing.T) {
	dir := t.TempDir()
	own := "# project custom\ndisabled_rules:\n  - line_length\n"
	writeFile(t, dir, ".swiftlint.yml", own)
	if r := runHarness(t, dir, "init", "--lang", "swift", "--ci-version", "0.2.900"); r.Code != 0 {
		t.Fatalf("init：%d %s", r.Code, r.Stderr)
	}
	if got := readFile(t, dir, ".swiftlint.yml"); got != own {
		t.Fatalf("已有 .swiftlint.yml 不应改动：%q", got)
	}
}

// ---- AC-062-2 swift format 与 swiftlint ----

func TestSwift_AC_062_2_N1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":             swiftCfg,
		"Sources/Core/Store.swift": "public func a() {}\n",
	})
	pathEnv := rustStubs(t, map[string]string{
		"swift":     "echo \"Sources/Core/Store.swift:1:1: warning: [Spacing] bad spacing\"\nexit 1\n",
		"swiftlint": "exit 0\n",
	})
	runWithPath(t, dir, pathEnv, "check", "lint")
	issues := lintIssues(t, dir)
	if len(issues) == 0 || issues[0].File != "Sources/Core/Store.swift" || !strings.Contains(issues[0].Tool, "swift format") || issues[0].Line != 1 {
		t.Fatalf("未格式化的 .swift 应列出文件与工具 swift format：%+v", issues)
	}
}

func TestSwift_AC_062_2_E1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":             swiftCfg,
		"Sources/Core/Store.swift": "public func a() {}\n",
	})
	pathEnv := rustStubs(t, map[string]string{"swift": "exit 0\n"})
	r := runWithPath(t, dir, pathEnv, "check", "lint")
	if r.Code == 0 || !strings.Contains(r.Stderr, "swiftlint") || !strings.Contains(r.Stderr, "brew install swiftlint") {
		t.Fatalf("未安装 swiftlint 应失败并给出安装命令：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
}

// ---- AC-062-3 注释与字符串 ----

func TestSwift_AC_062_3_N1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":             swiftCfg,
		"Sources/Core/Store.swift": "/* outer\n  /* TODO fix */\n*/\npublic func a() {}\n",
	})
	v := wantViolation(t, checkJSON(t, dir, "debt.02"), "debt.02", "TODO")
	if v.File != "Sources/Core/Store.swift" {
		t.Fatalf("应报告 Sources/Core/Store.swift：%+v", v)
	}
}

func TestSwift_AC_062_3_B1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":             swiftCfg,
		"Sources/Core/Store.swift": "let a = \"\"\"\n// TODO in multiline\n\"\"\"\nlet b = #\"// TODO in raw\"#\n",
	})
	wantPass(t, checkJSON(t, dir, "debt.02"))
}

// ---- AC-062-4 测试分类与追溯 ----

func TestSwift_AC_062_4_N1(t *testing.T) {
	files := traced(t, "# PRD\n\n- Current-Release: 1\n\n### FR-001 初始化\n- Status: Active\n- Release: 1\n- AC-001-1: 生成骨架\n  - AC-001-1/N1: 正常\n")
	files["harness.json"] = swiftCfg
	files["Tests/AppIntegrationTests/AppTests.swift"] = "import XCTest\nfinal class AppTests: XCTestCase {\n    func test_AC_001_1_N1() {}\n}\n"
	files[".harness/reports/swift.xml"] = `<testsuites><testsuite name="AppIntegrationTests"><testcase classname="AppIntegrationTests.AppTests" name="AppIntegrationTests.AppTests.test_AC_001_1_N1"/></testsuite></testsuites>`
	dir := writeTree(t, files)
	wantPass(t, checkJSON(t, dir, "test.02"))
}

func TestSwift_AC_062_4_N2(t *testing.T) {
	files := traced(t, basePRD)
	files["harness.json"] = swiftCfg
	files["docs/architecture/overview.md"] = strings.Replace(archOverview, "internal/store/**", "Sources/Core/**", 1)
	files["Sources/Core/Store.swift"] = "// harness:IF-002\npublic func save() {}\n"
	files["Tests/CoreTests/StoreTests.swift"] = "import Testing\n@Test func save_IF_002() {}\n"
	files[".harness/reports/swift.xml"] = `<testsuites><testsuite name="CoreTests"><testcase classname="CoreTests" name="CoreTests.StoreTests.save_IF_002()"/></testsuite></testsuites>`
	dir := writeTree(t, files)
	wantPass(t, checkJSON(t, dir, "unit.01"))
}

func TestSwift_AC_062_4_B1(t *testing.T) {
	files := traced(t, "# PRD\n\n- Current-Release: 1\n\n### FR-001 初始化\n- Status: Active\n- Release: 1\n- AC-001-1: 生成骨架\n  - AC-001-1/N1: 正常\n")
	files["harness.json"] = swiftCfg
	files["Tests/CoreTests/StoreTests.swift"] = "import XCTest\nfinal class StoreTests: XCTestCase {\n    func test_AC_001_1_N1() {}\n}\n"
	files[".harness/reports/swift.xml"] = `<testsuites><testsuite name="CoreTests"><testcase classname="CoreTests.StoreTests" name="CoreTests.StoreTests.test_AC_001_1_N1"/></testsuite></testsuites>`
	dir := writeTree(t, files)
	wantViolation(t, checkJSON(t, dir, "test.02"), "test.02", "AC-001-1/N1")
}

// ---- AC-062-5 import 与依赖方向 ----

func swiftDepRepo(t *testing.T, viewSrc string) string {
	t.Helper()
	files := traced(t, basePRD)
	files["harness.json"] = swiftCfg
	ov := strings.Replace(archOverview, "internal/api/**", "Sources/App/**", 1)
	ov = strings.Replace(ov, "internal/store/**", "Sources/Core/**", 1)
	files["docs/architecture/overview.md"] = ov
	files["Package.swift"] = "// swift-tools-version: 6.0\nimport PackageDescription\nlet package = Package(name: \"Demo\", targets: [.target(name: \"App\", dependencies: [\"Core\"]), .target(name: \"Core\")])\n"
	files["Sources/App/View.swift"] = viewSrc
	files["Sources/Core/Store.swift"] = "public struct Store {}\n"
	return writeTree(t, files)
}

func TestSwift_AC_062_5_N1(t *testing.T) {
	// MOD-01（App）依赖 MOD-02（Core）在架构允许列表中，通过
	dir := swiftDepRepo(t, "import Core\npublic struct View {}\n")
	wantPass(t, checkJSON(t, dir, "deps.01"))
}

func TestSwift_AC_062_5_E1(t *testing.T) {
	// MOD-02（Core）反向 import App（MOD-01 不在 MOD-02 的 Depends 中），deps.01 报告该 import 所在行
	dir := swiftDepRepo(t, "public struct View {}\n")
	writeFile(t, dir, "Sources/Core/Store.swift", "import App\npublic struct Store {}\n")
	v := wantViolation(t, checkJSON(t, dir, "deps.01"), "deps.01", "MOD-02", "MOD-01")
	if v.File != "Sources/Core/Store.swift" || v.Line != 1 {
		t.Fatalf("应指向违规 import 行：%+v", v)
	}
}

func TestSwift_AC_062_5_B1(t *testing.T) {
	dir := swiftDepRepo(t, "import SwiftUI\nimport ArgumentParser\npublic struct View {}\n")
	wantPass(t, checkJSON(t, dir, "deps.01"))
}

// ---- AC-062-6 Package.swift 依赖白名单与审计 ----

func swiftPkgRepo(t *testing.T, newDep string) string {
	t.Helper()
	dir := mutRepo(t, `{"languages":["swift"],"sourcePaths":["Sources/**"],"baseline":"main"}`, map[string]string{
		"Package.swift":        "// swift-tools-version: 6.0\nimport PackageDescription\nlet package = Package(name: \"Demo\", dependencies: [])\n",
		"docs/dependencies.md": "# 依赖白名单\n\n| 包 | 生态 | License | ADR |\n|---|---|---|---|\n",
	})
	writeFile(t, dir, "Package.swift", "// swift-tools-version: 6.0\nimport PackageDescription\nlet package = Package(\n    name: \"Demo\",\n    dependencies: [\n        "+newDep+"\n    ]\n)\n")
	return dir
}

func TestSwift_AC_062_6_E1(t *testing.T) {
	dir := swiftPkgRepo(t, `.package(url: "https://github.com/apple/swift-argument-parser.git", from: "1.3.0")`)
	v := wantViolation(t, checkJSON(t, dir, "pkg.01"), "pkg.01", "github.com/apple/swift-argument-parser")
	if v.File != "Package.swift" || v.Line != 6 {
		t.Fatalf("应指向 Package.swift:6：%+v", v)
	}
}

func TestSwift_AC_062_6_B1(t *testing.T) {
	dir := swiftPkgRepo(t, `.package(path: "../core")`)
	wantPass(t, checkJSON(t, dir, "pkg.01"))
}

func TestSwift_AC_062_6_N1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":         swiftCfg,
		"docs/dependencies.md": "# 依赖白名单\n\n| 包 | 生态 | License | ADR |\n|---|---|---|---|\n| github.com/apple/swift-argument-parser | swiftpm | Apache-2.0 | ADR-001 |\n",
		"docs/adr/ADR-001.md":  "# ADR-001\n\n- Status: Accepted\n- Relates: FR-001\n\n## 背景\n\n文字\n\n## 决策\n\n文字\n\n## 后果\n\n文字\n",
	})
	bin := t.TempDir()
	fakeGit := "#!/bin/sh\nexit 0\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(fakeGit), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	res, err := app.AuditDeps(dir, func(context.Context, string) ([]byte, bool, error) { return nil, false, nil })
	if err != nil {
		t.Fatal(err)
	}
	if a := res["swiftpm:github.com/apple/swift-argument-parser"]; !a.OK || !a.Exists || !a.FirstPublished.IsZero() {
		t.Fatalf("SwiftPM 仓库存在应通过且冷却期不适用：%+v", a)
	}
}

// ---- AC-062-7 覆盖率与变异测试 ----

func TestSwift_AC_062_7_N1(t *testing.T) {
	files := traced(t, basePRD)
	files["harness.json"] = swiftCfg
	ov := strings.Replace(archOverview, "internal/store/**", "Sources/Core/**", 1)
	ov = strings.Replace(ov, "internal/api/**", "Sources/App/**", 1)
	files["docs/architecture/overview.md"] = ov
	files["Sources/Core/Store.swift"] = "// harness:IF-002\npublic func save() -> Bool {\n    return true\n}\n"
	files["Tests/CoreTests/StoreTests.swift"] = "import Testing\n@Test func save_IF_002() {}\n"
	dir := writeTree(t, files)

	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		realDir = dir
	}
	covFile := filepath.Join(realDir, ".build", "debug", "codecov", "Demo.json")
	os.MkdirAll(filepath.Dir(covFile), 0o755)
	covJSON := `{"data":[{"files":[{"filename":"` + filepath.Join(realDir, "Sources", "Core", "Store.swift") + `","segments":[[2,28,1,true,true,false],[4,2,0,false,false,false]]}]}]}`
	os.WriteFile(covFile, []byte(covJSON), 0o644)

	fakeSwift := `if [ "$2" = "--show-codecov-path" ]; then echo "` + covFile + `"; exit 0; fi
junit=""
while [ $# -gt 0 ]; do
  if [ "$1" = "--xunit-output" ]; then junit="$2"; shift 2; continue; fi
  shift
done
cat > "$junit" <<'EOF'
<testsuites><testsuite name="CoreTests"><testcase classname="CoreTests.StoreTests" name="CoreTests.StoreTests.save_IF_002"/></testsuite></testsuites>
EOF
`
	r := runWithPath(t, dir, rustStubs(t, map[string]string{"swift": fakeSwift}), "check", "unit")
	if r.Code == 2 {
		t.Fatalf("check unit 内部错误：%s", r.Stderr)
	}
	var rep struct {
		Interfaces map[string]struct {
			Tests    []string
			EntryHit bool
		}
	}
	json.Unmarshal([]byte(readFile(t, dir, ".harness/reports/unit.json")), &rep)
	if !rep.Interfaces["IF-002"].EntryHit {
		t.Fatalf("unit 报告应记录 IF-002 入口行已执行：%+v", rep.Interfaces)
	}
	wantPass(t, checkJSON(t, dir, "unit.02"))
}

func TestSwift_AC_062_7_B1(t *testing.T) {
	dir := mutRepo(t, `{"languages":["swift"],"sourcePaths":["Sources/**"],"baseline":"main"}`, map[string]string{
		"Sources/Core/Store.swift": "public func a() -> Int { 1 }\n",
	})
	writeFile(t, dir, "Sources/Core/Store.swift", "public func a() -> Int { 2 }\n")
	r := runWithPath(t, dir, noTools, "check", "mutation")
	if out := r.Stdout + r.Stderr; r.Code != 0 || !strings.Contains(out, "swift: 没有可用的变异测试工具") {
		t.Fatalf("Swift mutation 应说明没有可用工具且退出码 0：%d\n%s", r.Code, out)
	}
}
