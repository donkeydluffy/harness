package app_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/lang/csharp"
)

// Release 9 C#（含 WinUI 3 .xaml）语言支持（FR-063）：dotnet 与 dotnet-stryker 用 PATH 替身，不依赖本机工具链。

const csharpCfg = `{"languages": ["csharp"], "sourcePaths": ["src/**", "tests/**", "**/*.cs", "**/*.xaml", "**/*.csproj"]}`

// ---- AC-063-1 init --lang csharp ----

func TestCSharp_AC_063_1_N1(t *testing.T) {
	dir := initDir(t, "csharp")
	for _, f := range []string{".editorconfig", "docs/lang/csharp.md"} {
		if !exists(dir, f) {
			t.Errorf("应生成 %s", f)
		}
	}
	var cfg struct{ Languages []string }
	json.Unmarshal([]byte(readFile(t, dir, "harness.json")), &cfg)
	if strings.Join(cfg.Languages, ",") != "csharp" {
		t.Fatalf("languages 应含 csharp：%+v", cfg)
	}
}

func TestCSharp_AC_063_1_N2(t *testing.T) {
	dir := initDir(t, "csharp")
	ci := readFile(t, dir, ".github/workflows/harness.yml")
	if !strings.Contains(ci, "runs-on: windows-latest\n") || !strings.Contains(ciTestCommand(t, dir, ci, "csharp"), "dotnet test --logger \"junit;") {
		t.Fatalf("C# GitHub Actions 应使用 windows-latest 并带 junit logger：\n%s", ci)
	}
}

func TestCSharp_AC_063_1_B1(t *testing.T) {
	dir := writeTree(t, map[string]string{".editorconfig": "# custom\nroot = true\n"})
	runHarness(t, dir, "init", "--lang", "csharp", "--ci-version", "v0.2.900")
	if got := readFile(t, dir, ".editorconfig"); got != "# custom\nroot = true\n" {
		t.Fatalf("已有 .editorconfig 不应被改动：%q", got)
	}
}

// ---- AC-063-2 dotnet format 与 dotnet build ----

func TestCSharp_AC_063_2_N1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":   csharpCfg,
		"src/App/App.cs": "public class App {}\n",
	})
	fakeDotnet := `case "$1" in
format) exit 0;;
build) echo "src/App/App.cs(12,5): error CS0168: unused var"; exit 1;;
esac
`
	runWithPath(t, dir, rustStubs(t, map[string]string{"dotnet": fakeDotnet}), "check", "lint")
	issues := lintIssues(t, dir)
	if is := hasIssue(issues, "src/App/App.cs", "dotnet build"); is == nil || is.Line != 12 {
		t.Fatalf("分析器警告应带文件与行号写入 lint 报告：%+v", issues)
	}
}

func TestCSharp_AC_063_2_E1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":   csharpCfg,
		"src/App/App.cs": "public class App {}\n",
	})
	// ubuntu-latest 预装了 /usr/bin/dotnet，不能用含 /usr/bin 的 noTools；空目录 PATH 才能模拟未安装 dotnet。
	r := runWithPath(t, dir, t.TempDir(), "check", "lint")
	if r.Code == 0 || !strings.Contains(r.Stderr, "dotnet") {
		t.Fatalf("未安装 dotnet 应失败并给出安装说明：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
}

// ---- AC-063-3 .cs 与 .xaml 注释 ----

func TestCSharp_AC_063_3_N1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":            csharpCfg,
		"src/App/MainWindow.xaml": "<Window>\n  <!-- TODO fix layout -->\n  <Grid />\n</Window>\n",
	})
	v := wantViolation(t, checkJSON(t, dir, "debt.02"), "debt.02", "TODO")
	if v.File != "src/App/MainWindow.xaml" || v.Line != 2 {
		t.Fatalf("应报告 MainWindow.xaml:2：%+v", v)
	}
}

func TestCSharp_AC_063_3_B1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":   csharpCfg,
		"src/App/App.cs": "public class App { string s = @\"// TODO not a comment\"; }\n",
	})
	wantPass(t, checkJSON(t, dir, "debt.02"))
}

// ---- AC-063-4 测试分类与追溯 ----

func TestCSharp_AC_063_4_N1(t *testing.T) {
	files := traced(t, "# PRD\n\n- Current-Release: 1\n\n### FR-001 初始化\n- Status: Active\n- Release: 1\n- AC-001-1: 生成骨架\n  - AC-001-1/N1: 正常\n")
	files["harness.json"] = csharpCfg
	files["tests/App.IntegrationTests/InitTests.cs"] = "using Xunit;\npublic class InitTests {\n    [Fact] public void Init_AC_001_1_N1() {}\n}\n"
	files[".harness/reports/csharp.xml"] = `<testsuites><testsuite name="App.IntegrationTests"><testcase classname="App.IntegrationTests.InitTests" name="App.IntegrationTests.InitTests.Init_AC_001_1_N1"/></testsuite></testsuites>`
	dir := writeTree(t, files)
	wantPass(t, checkJSON(t, dir, "test.02"))
}

func TestCSharp_AC_063_4_N2(t *testing.T) {
	files := traced(t, basePRD)
	files["harness.json"] = csharpCfg
	files["docs/architecture/overview.md"] = strings.Replace(archOverview, "internal/store/**", "src/Core/**", 1)
	files["src/Core/Store.cs"] = "public class Store {\n    // harness:IF-002\n    public void Save() {}\n}\n"
	files["tests/Core.Tests/StoreTests.cs"] = "using Microsoft.VisualStudio.TestTools.UnitTesting;\npublic class StoreTests {\n    [TestMethod] public void Save_IF_002() {}\n}\n"
	files[".harness/reports/csharp.xml"] = `<testsuites><testsuite name="Core.Tests"><testcase classname="Core.Tests.StoreTests" name="Core.Tests.StoreTests.Save_IF_002"/></testsuite></testsuites>`
	dir := writeTree(t, files)
	wantPass(t, checkJSON(t, dir, "unit.01"))
}

func TestCSharp_AC_063_4_B1(t *testing.T) {
	files := traced(t, "# PRD\n\n- Current-Release: 1\n\n### FR-001 初始化\n- Status: Active\n- Release: 1\n- AC-001-1: 生成骨架\n  - AC-001-1/N1: 正常\n")
	files["harness.json"] = csharpCfg
	files["tests/Core.Tests/InitTests.cs"] = "using Xunit;\npublic class InitTests {\n    [Fact] public void Init_AC_001_1_N1() {}\n}\n"
	files[".harness/reports/csharp.xml"] = `<testsuites><testsuite name="Core.Tests"><testcase classname="Core.Tests.InitTests" name="Core.Tests.InitTests.Init_AC_001_1_N1"/></testsuite></testsuites>`
	dir := writeTree(t, files)
	wantViolation(t, checkJSON(t, dir, "test.02"), "test.02", "AC-001-1/N1")
}

// ---- AC-063-5 using 与依赖方向 ----

func csharpDepRepo(t *testing.T, appCS, coreCS string) string {
	t.Helper()
	files := traced(t, basePRD)
	files["harness.json"] = csharpCfg
	ov := strings.Replace(archOverview, "internal/api/**", "src/App/**", 1)
	ov = strings.Replace(ov, "internal/store/**", "src/Core/**", 1)
	files["docs/architecture/overview.md"] = ov
	files["src/App/App.csproj"] = `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><RootNamespace>App</RootNamespace></PropertyGroup></Project>`
	files["src/Core/Core.csproj"] = `<Project Sdk="Microsoft.NET.Sdk"><PropertyGroup><RootNamespace>Core</RootNamespace></PropertyGroup></Project>`
	files["src/App/View.cs"] = appCS
	files["src/Core/Store.cs"] = coreCS
	return writeTree(t, files)
}

func TestCSharp_AC_063_5_N1(t *testing.T) {
	dir := csharpDepRepo(t, "using Core.Storage;\npublic class View {}\n", "public class Store {}\n")
	wantPass(t, checkJSON(t, dir, "deps.01"))
}

func TestCSharp_AC_063_5_E1(t *testing.T) {
	dir := csharpDepRepo(t, "public class View {}\n", "using App;\npublic class Store {}\n")
	v := wantViolation(t, checkJSON(t, dir, "deps.01"), "deps.01", "MOD-02", "MOD-01")
	if v.File != "src/Core/Store.cs" || v.Line != 1 {
		t.Fatalf("应指向违规 using 行：%+v", v)
	}
}

func TestCSharp_AC_063_5_B1(t *testing.T) {
	dir := csharpDepRepo(t, "using System.Linq;\npublic class View {}\n", "public class Store {}\n")
	wantPass(t, checkJSON(t, dir, "deps.01"))
}

// ---- AC-063-6 PackageReference 与 NuGet 审计 ----

func TestCSharp_AC_063_6_E1(t *testing.T) {
	dir := mutRepo(t, `{"languages":["csharp"],"sourcePaths":["src/**"],"baseline":"main"}`, map[string]string{
		"src/App/App.csproj":   "<Project Sdk=\"Microsoft.NET.Sdk\">\n  <ItemGroup>\n  </ItemGroup>\n</Project>\n",
		"docs/dependencies.md": "# 依赖白名单\n\n| 包 | 生态 | License | ADR |\n|---|---|---|---|\n",
	})
	writeFile(t, dir, "src/App/App.csproj", "<Project Sdk=\"Microsoft.NET.Sdk\">\n  <ItemGroup>\n    <PackageReference Include=\"Newtonsoft.Json\" Version=\"13.0.3\" />\n  </ItemGroup>\n</Project>\n")
	v := wantViolation(t, checkJSON(t, dir, "pkg.01"), "pkg.01", "Newtonsoft.Json")
	if v.File != "src/App/App.csproj" || v.Line != 3 {
		t.Fatalf("应指向 src/App/App.csproj:3：%+v", v)
	}
}

func TestCSharp_AC_063_6_E2(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":         csharpCfg,
		"docs/dependencies.md": "# 依赖白名单\n\n| 包 | 生态 | License | ADR |\n|---|---|---|---|\n| Ghost.Package | nuget | MIT | ADR-001 |\n| Newtonsoft.Json | nuget | MIT | ADR-001 |\n",
		"docs/adr/ADR-001.md":  "# ADR-001\n\n- Status: Accepted\n- Relates: FR-001\n\n## 背景\n\n文字\n\n## 决策\n\n文字\n\n## 后果\n\n文字\n",
	})
	fetch := func(_ context.Context, u string) ([]byte, bool, error) {
		if u == csharp.NuGetURL+"/newtonsoft.json/index.json" {
			return []byte(`{"items":[{"items":[{"catalogEntry":{"published":"2011-01-10T12:00:00Z"}}]}]}`), true, nil
		}
		return nil, false, nil
	}
	res, err := app.AuditDeps(dir, fetch)
	if err != nil {
		t.Fatal(err)
	}
	if a := res["nuget:Ghost.Package"]; a.OK || a.Exists || !strings.Contains(a.Reason, "不存在") {
		t.Fatalf("NuGet 不存在的包应失败：%+v", a)
	}
	if !res["nuget:Newtonsoft.Json"].OK {
		t.Fatalf("对照组 Newtonsoft.Json 应通过：%+v", res["nuget:Newtonsoft.Json"])
	}
}

func TestCSharp_AC_063_6_N1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json":         csharpCfg,
		"docs/dependencies.md": "# 依赖白名单\n\n| 包 | 生态 | License | ADR |\n|---|---|---|---|\n| Newtonsoft.Json | nuget | MIT | ADR-001 |\n",
		"docs/adr/ADR-001.md":  "# ADR-001\n\n- Status: Accepted\n- Relates: FR-001\n\n## 背景\n\n文字\n\n## 决策\n\n文字\n\n## 后果\n\n文字\n",
	})
	fetch := func(_ context.Context, u string) ([]byte, bool, error) {
		if u == csharp.NuGetURL+"/newtonsoft.json/index.json" {
			return []byte(`{"items":[{"items":[{"catalogEntry":{"published":"2011-01-10T12:00:00Z"}}]}]}`), true, nil
		}
		return nil, false, nil
	}
	res, err := app.AuditDeps(dir, fetch)
	if err != nil {
		t.Fatal(err)
	}
	if a := res["nuget:Newtonsoft.Json"]; !a.OK || !a.Exists || a.FirstPublished.IsZero() {
		t.Fatalf("白名单中存在且过冷却期的 NuGet 包应审计通过：%+v", a)
	}
}

// ---- AC-063-7 Cobertura 覆盖率与 Stryker.NET ----

func TestCSharp_AC_063_7_N1(t *testing.T) {
	files := traced(t, basePRD)
	files["harness.json"] = csharpCfg
	ov := strings.Replace(archOverview, "internal/store/**", "src/Core/**", 1)
	ov = strings.Replace(ov, "internal/api/**", "src/App/**", 1)
	files["docs/architecture/overview.md"] = ov
	files["src/Core/Store.cs"] = "public class Store {\n    // harness:IF-002\n    public bool Save() {\n        return true;\n    }\n}\n"
	files["tests/Core.Tests/StoreTests.cs"] = "public class StoreTests {\n    [TestMethod] public void Save_IF_002() {}\n}\n"
	dir := writeTree(t, files)

	fakeDotnet := `resdir=""
junit=""
while [ $# -gt 0 ]; do
  case "$1" in
    --results-directory) resdir="$2"; shift 2 ;;
    --logger) junit="${2#junit;LogFilePath=}"; shift 2 ;;
    *) shift ;;
  esac
done
mkdir -p "$resdir/r1"
cat > "$resdir/r1/coverage.cobertura.xml" <<EOF
<coverage><sources><source>` + dir + `</source></sources><packages><package name="Core"><classes><class name="Store" filename="src/Core/Store.cs"><lines><line number="4" hits="1" /></lines></class></classes></package></packages></coverage>
EOF
cat > "$junit" <<'EOF'
<testsuites><testsuite name="Core.Tests"><testcase classname="Core.Tests.StoreTests" name="Core.Tests.StoreTests.Save_IF_002"/></testsuite></testsuites>
EOF
`
	r := runWithPath(t, dir, rustStubs(t, map[string]string{"dotnet": fakeDotnet}), "check", "unit")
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

func TestCSharp_AC_063_7_E1(t *testing.T) {
	dir := mutRepo(t, `{"languages":["csharp"],"sourcePaths":["src/**"],"baseline":"main"}`, map[string]string{
		"src/Core/Store.cs": "public class Store { public int A() => 1; }\n",
	})
	writeFile(t, dir, "src/Core/Store.cs", "public class Store { public int A() => 2; }\n")
	r := runWithPath(t, dir, noTools, "check", "mutation")
	if out := r.Stdout + r.Stderr; r.Code != 0 || !strings.Contains(out, "csharp: 未安装 dotnet-stryker") || !strings.Contains(out, "dotnet tool install -g dotnet-stryker") {
		t.Fatalf("未安装 dotnet-stryker 应输出说明与安装命令且退出码 0：%d\n%s", r.Code, out)
	}
}
