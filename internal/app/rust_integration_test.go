package app_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/lang/rust"
)

// Release 7 Rust 语言支持（FR-059）。cargo、cargo-llvm-cov、cargo-mutants 用 PATH 上的替身脚本，
// PATH 中只有替身目录与系统目录，本机装有真实工具时也不使用它们。

const rustCfg = `{"languages": ["rust"], "sourcePaths": ["src/**", "tests/**", "crates/**"]}`

// rustStubs 在临时目录写入替身脚本（名称 -> 脚本正文，自动加 #!/bin/sh），返回只含该目录与系统目录的 PATH。
func rustStubs(t *testing.T, scripts map[string]string) string {
	t.Helper()
	bin := t.TempDir()
	for name, body := range scripts {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return bin + ":" + noTools
}

// ---- AC-059-1 init --lang rust ----

func TestInit_AC_059_1_N1(t *testing.T) {
	t.Parallel()
	dir := initDir(t, "rust")
	for _, f := range []string{"rustfmt.toml", ".config/nextest.toml", "docs/lang/rust.md"} {
		if !exists(dir, f) {
			t.Errorf("应生成 %s", f)
		}
	}
	if !strings.Contains(readFile(t, dir, ".config/nextest.toml"), `path = "../../../.harness/reports/rust.xml"`) {
		t.Error("nextest 的 ci 配置应把 JUnit 报告写到 .harness/reports/rust.xml")
	}
	var cfg struct {
		Languages   []string
		SourcePaths []string
		Tools       map[string]map[string]string
	}
	json.Unmarshal([]byte(readFile(t, dir, "harness.json")), &cfg)
	if strings.Join(cfg.Languages, ",") != "rust" || !strings.Contains(strings.Join(cfg.SourcePaths, ","), "src/**") ||
		!strings.HasPrefix(cfg.Tools["rust"]["format"], "cargo fmt") || !strings.HasPrefix(cfg.Tools["rust"]["lint"], "cargo clippy") {
		t.Fatalf("项目配置：%+v", cfg)
	}
}

func TestInit_AC_059_1_N2(t *testing.T) {
	t.Parallel()
	dir := initDir(t, "rust")
	ci := readFile(t, dir, ".github/workflows/harness.yml")
	cmd := ciTestCommand(t, dir, ci, "rust")
	if cmd != "cargo nextest run --profile ci" || !before(ci, "cargo-nextest,cargo-llvm-cov", "harness check integration") || strings.Contains(ci, "get.nexte.st/latest/linux") {
		t.Fatalf("测试步骤应先安装 cargo-nextest 再运行 nextest：\n%s", ci)
	}
}

func TestInit_AC_059_1_N3(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if r := runHarness(t, dir, "init", "--lang", "rust", "--ci-version", "0.2.900", "--ci", "gitlab"); r.Code != 0 {
		t.Fatalf("init：%d %s", r.Code, r.Stderr)
	}
	ci := readFile(t, dir, ".gitlab-ci.yml")
	if !before(ci, "harness check integration", "harness check unit") {
		t.Fatal(ci)
	}
	cmd := ciTestCommand(t, dir, ci, "rust")
	if cmd != "cargo nextest run --profile ci" {
		t.Fatal(cmd)
	}
	last := -1
	for _, s := range []string{"if ! command -v cargo", "sh.rustup.rs", "llvm-tools-preview", "Linux x86_64", "cargo-llvm-cov-x86_64-unknown-linux-gnu", "harness check integration"} {
		i := strings.Index(ci, s)
		if i <= last {
			t.Fatalf("测试步骤应在没有 cargo 时安装含 llvm-tools-preview 的工具链，并在运行测试前安装 cargo-llvm-cov，%q 的位置不对：\n%s", s, ci)
		}
		last = i
	}
}

func TestInit_AC_059_1_B1(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	own := "# 项目自己的配置\nmax_width = 80\nhard_tabs = true\n"
	writeFile(t, dir, "rustfmt.toml", own)
	if r := runHarness(t, dir, "init", "--lang", "rust", "--ci-version", "0.2.900"); r.Code != 0 {
		t.Fatalf("init：%d %s", r.Code, r.Stderr)
	}
	if got := readFile(t, dir, "rustfmt.toml"); got != own {
		t.Fatalf("已有的 rustfmt.toml 不应改动：%q", got)
	}
}

// ---- AC-059-2 cargo fmt 与 clippy ----

// rustLint 运行 harness check lint；cargo 替身对 fmt 输出 fmtOut，对 clippy 输出 clippyOut，有输出时退出码非 0。
func rustLint(t *testing.T, fmtOut, clippyOut string) []lintIssue {
	t.Helper()
	dir := writeTree(t, map[string]string{"harness.json": rustCfg, "Cargo.toml": "[package]\nname = \"demo\"\n", "src/lib.rs": "pub fn a() {}\n"})
	script := `case "$1" in
fmt) out="` + fmtOut + `";;
clippy) out="` + clippyOut + `";;
esac
[ -z "$out" ] && exit 0
echo "$out" | sed "s#ROOT#$PWD#"
exit 1
`
	runWithPath(t, dir, rustStubs(t, map[string]string{"cargo": script}), "check", "lint")
	return lintIssues(t, dir)
}

func TestLint_AC_059_2_N1(t *testing.T) {
	t.Parallel()
	issues := rustLint(t, "ROOT/src/lib.rs", "")
	if len(issues) != 1 || hasIssue(issues, "src/lib.rs", "cargo fmt") == nil {
		t.Fatalf("cargo fmt 输出的绝对路径应转为 src/lib.rs：%+v", issues)
	}
}

func TestLint_AC_059_2_N2(t *testing.T) {
	t.Parallel()
	is := hasIssue(rustLint(t, "", "src/lib.rs:3:9: warning: unused variable: x"), "src/lib.rs", "cargo clippy")
	if is == nil || is.Line != 3 || !strings.Contains(is.Msg, "unused variable") {
		t.Fatalf("clippy 的警告应带文件与行号：%+v", is)
	}
}

func TestLint_AC_059_2_E1(t *testing.T) {
	t.Parallel()
	dir := writeTree(t, map[string]string{"harness.json": rustCfg, "src/lib.rs": "pub fn a() {}\n"})
	r := runWithPath(t, dir, noTools, "check", "lint")
	if r.Code != 1 || !strings.Contains(r.Stderr, "cargo") || !strings.Contains(r.Stderr, "https://sh.rustup.rs") {
		t.Fatalf("未安装 cargo 时应失败并给出 rustup 的安装命令：%d %s", r.Code, r.Stderr)
	}
}

// ---- AC-059-3 注释识别 ----

func rustDebt(t *testing.T, lib string) checked {
	t.Helper()
	return checkJSON(t, writeTree(t, map[string]string{"harness.json": rustCfg, "src/lib.rs": lib}), "debt")
}

func TestCheck_AC_059_3_N1(t *testing.T) {
	t.Parallel()
	c := rustDebt(t, "/// 文档 TODO 补充示例\npub fn a() {}\n\n/* 外层 /* 内层 */ FIXME 仍在注释中 */\npub fn b() {}\n")
	var lines []int
	for _, v := range c.vs {
		if v.Rule == "debt.02" && v.File == "src/lib.rs" {
			lines = append(lines, v.Line)
		}
	}
	if len(lines) != 2 || lines[0] != 1 || lines[1] != 4 {
		t.Fatalf("文档注释与嵌套块注释中的待办应报告：%+v", c.vs)
	}
}

func TestCheck_AC_059_3_B1(t *testing.T) {
	t.Parallel()
	wantPass(t, rustDebt(t, "pub const A: &str = \"// TODO 不是注释\";\npub const B: &str = r#\"/* TODO \" 仍是字符串\"#;\n"))
}

func TestCheck_AC_059_3_B2(t *testing.T) {
	t.Parallel()
	v := wantViolation(t, rustDebt(t, "pub fn f<'a>(x: &'a str) -> &'a str { x } // TODO 以后再说\n"), "debt.02", "TODO")
	if v.File != "src/lib.rs" || v.Line != 1 {
		t.Fatalf("位置：%+v", v)
	}
}

// ---- AC-059-4 测试识别与追溯 ----

const rustInitTest = "use demo::*;\n\n#[test]\n#[allow(non_snake_case)]\nfn init_AC_001_1_N1() {\n    assert_eq!(demo::run(), 1);\n}\n"

func rustJUnit(cases ...string) string {
	s := `<testsuites name="nextest-run"><testsuite name="demo::init">`
	for _, c := range cases {
		s += `<testcase name="` + c + `" classname="demo::init"/>`
	}
	return s + "</testsuite></testsuites>"
}

func TestCheck_AC_059_4_N1(t *testing.T) {
	t.Parallel()
	files := covered()
	files["harness.json"] = `{"languages": ["go", "rust"], "sourcePaths": ["internal/**", "tests/**"]}`
	files["internal/a_integration_test.go"] = goTests(caseTests[1:]...)
	files[".harness/reports/go.jsonl"] = goReport(allPass(caseTests[1:]...)...)
	files["tests/init.rs"] = rustInitTest
	files[".harness/reports/rust.xml"] = rustJUnit("init::init_AC_001_1_N1")
	wantPass(t, checkTests(t, files))
	// 对照：报告中没有这个 Rust 测试时 AC-001-1/N1 未覆盖。
	files[".harness/reports/rust.xml"] = rustJUnit()
	wantViolation(t, checkTests(t, files), "test.02", "AC-001-1/N1")
}

// 引用不存在的用例时 test.01 报告测试的文件与行号，说明文件被识别为测试、函数名被识别为测试名。
func rustStatic(t *testing.T, files map[string]string) checked {
	t.Helper()
	files["harness.json"] = rustCfg
	files["docs/PRD.md"] = basePRD
	return checkJSON(t, writeTree(t, files), "test.01")
}

func TestCheck_AC_059_4_N2(t *testing.T) {
	t.Parallel()
	v := wantViolation(t, rustStatic(t, map[string]string{
		"src/store/tests.rs": "use super::*;\n\n#[tokio::test]\nasync fn save_AC_009_1_N1() {}\n",
	}), "test.01", "save_AC_009_1_N1", "AC-009-1/N1 不存在")
	if v.File != "src/store/tests.rs" || v.Line != 4 {
		t.Fatalf("位置：%+v", v)
	}
}

func TestCheck_AC_059_4_B1(t *testing.T) {
	t.Parallel()
	wantPass(t, rustStatic(t, map[string]string{
		"tests/common/mod.rs": "#[allow(non_snake_case)]\npub fn setup_AC_009_1_N1() {}\n",
	}))
}

// rustArch 返回 MOD-01 为 src/api.rs、MOD-02 为 src/store.rs 的 Rust 项目（MOD-01 依赖 MOD-02，IF-001、IF-002 为 Rust 签名）；
// extra 中的文件覆盖或追加。
func rustArch(t *testing.T, extra map[string]string) string {
	t.Helper()
	files := traced(t, basePRD,
		"overview.md", "- Paths: internal/api/**\n- Public: internal/api/api.go", "- Paths: src/api.rs\n- Public: src/api.rs",
		"overview.md", "- Paths: internal/store/**\n- Public: internal/store/store.go", "- Paths: src/store.rs\n- Public: src/store.rs",
		"overview.md", "internal/store/<实现>/**", "src/store/<实现>/**",
		"modules/modules.md", "```go\n// IF-001\nfunc Serve() error", "```rust\n// IF-001\npub fn serve() -> Result<(), Error>",
		"modules/modules.md", "```go\n// IF-002\nfunc Save(b []byte) error", "```rust\n// IF-002\npub fn save(&self, item: Item) -> Result<(), Error>")
	files["harness.json"] = rustCfg
	files["Cargo.toml"] = "[package]\nname = \"demo\"\n"
	files["src/lib.rs"] = "pub mod api;\npub mod store;\n"
	files["src/api.rs"] = rustAPI
	files["src/store.rs"] = rustStore
	for k, v := range extra {
		files[k] = v
	}
	return writeTree(t, files)
}

const (
	rustAPI   = "use std::fmt;\nuse crate::store::Store;\n\n// harness:IF-001\npub fn serve() -> Result<(), Error> {\n    Ok(())\n}\n"
	rustStore = "pub struct Store;\n\nimpl Store {\n    // harness:IF-002\n    pub fn save(&self, item: Item) -> Result<(), Error> {\n        Ok(())\n    }\n}\n"
)

// 源文件内联的 #[cfg(test)] mod tests 不改变分类：锚点照常提取，其中的 use 参与依赖检查。
func TestCheck_AC_059_4_B2(t *testing.T) {
	t.Parallel()
	dir := rustArch(t, map[string]string{"src/store.rs": rustStore +
		"\n#[cfg(test)]\nmod tests {\n    use super::*;\n    use crate::api::serve;\n\n    #[test]\n    fn t() {}\n}\n"})
	wantPass(t, checkJSON(t, dir, "if.01"))
	v := wantViolation(t, checkJSON(t, dir, "deps.01"), "deps.01", "MOD-02 import 了 MOD-01")
	if v.File != "src/store.rs" || v.Line != 13 {
		t.Fatalf("位置：%+v", v)
	}
}

// ---- AC-059-5 use 与 mod 解析、接口签名 ----

func TestDeps_AC_059_5_N1(t *testing.T) {
	t.Parallel()
	// MOD-01 的 Depends 声明了 MOD-02：deps.01 通过；deps.03 不报告过时声明，说明 use crate::store::Store 解析到了 src/store.rs。
	dir := rustArch(t, nil)
	wantPass(t, checkJSON(t, dir, "deps.01"))
	wantPass(t, checkJSON(t, dir, "deps.03"))
}

func TestDeps_AC_059_5_E1(t *testing.T) {
	t.Parallel()
	dir := rustArch(t, map[string]string{"src/store.rs": "use crate::api::serve;\n\n" + rustStore})
	v := wantViolation(t, checkJSON(t, dir, "deps.01"), "deps.01", "MOD-02 import 了 MOD-01", "不在 MOD-02 的 Depends 中")
	if v.File != "src/store.rs" || v.Line != 1 {
		t.Fatalf("位置：%+v", v)
	}
}

func TestDeps_AC_059_5_B1(t *testing.T) {
	t.Parallel()
	// api 只 use 标准库与第三方 crate：不产生模块依赖，MOD-01 对 MOD-02 的声明成为过时声明。
	dir := rustArch(t, map[string]string{"src/api.rs": "use std::fmt;\nuse serde::Serialize;\n\npub fn serve() {}\n"})
	wantPass(t, checkJSON(t, dir, "deps.01"))
	wantViolation(t, checkJSON(t, dir, "deps.03"), "deps.03", "MOD-01 的 Depends 声明了 MOD-02")
}

const rustWorkspaceOverview = "# 架构总览\n\n- Status: Draft\n\n" +
	"### MOD-01 api\n- Status: Active\n- Paths: crates/api/**\n- Public: crates/api/src/lib.rs\n- Depends: MOD-02\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 60\n\n" +
	"### MOD-02 core\n- Status: Active\n- Paths: crates/core/**\n- Public: crates/core/src/lib.rs\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 60\n"

func TestDeps_AC_059_5_N2(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"harness.json":                  rustCfg,
		"docs/architecture/overview.md": rustWorkspaceOverview,
		"Cargo.toml":                    "[workspace]\nmembers = [\"crates/*\"]\n",
		"crates/api/Cargo.toml":         "[package]\nname = \"api\"\n\n[dependencies]\ncore_lib = { path = \"../core\" }\n",
		"crates/api/src/lib.rs":         "use core_lib::X;\n",
		"crates/core/Cargo.toml":        "[package]\nname = \"core_lib\"\n",
		"crates/core/src/lib.rs":        "pub struct X;\n",
	}
	dir := writeTree(t, files)
	wantPass(t, checkJSON(t, dir, "deps.01"))
	wantPass(t, checkJSON(t, dir, "deps.03"))
	// 对照：MOD-01 不声明 MOD-02 时，use core_lib::X 被报告。
	writeFile(t, dir, "docs/architecture/overview.md", strings.Replace(rustWorkspaceOverview, "- Depends: MOD-02\n", "- Depends:\n", 1))
	if v := wantViolation(t, checkJSON(t, dir, "deps.01"), "deps.01", "MOD-01 import 了 MOD-02"); v.File != "crates/api/src/lib.rs" || v.Line != 1 {
		t.Fatalf("位置：%+v", v)
	}
}

func TestSnapshot_AC_059_5_N3(t *testing.T) {
	t.Parallel()
	dir := rustArch(t, nil)
	if got := snapshotOK(t, dir); !strings.Contains(got, "IF-002\npub fn save(&self, item: Item) -> Result<(), Error>\n") {
		t.Fatalf("快照应记录 IF-002 的签名：\n%s", got)
	}
	wantPass(t, checkJSON(t, dir, "if.03"))
	editFile(t, dir, "src/store.rs", "item: Item)", "item: Item, n: u32)")
	snapshotOK(t, dir)
	wantViolation(t, checkJSON(t, dir, "if.03"), "if.03", "IF-002", "代码为 pub fn save(&self, item: Item, n: u32) -> Result<(), Error>")
}

// ---- AC-059-6 Cargo.toml 依赖白名单与 crates.io 审计 ----

const rustBaseCargo = "[package]\nname = \"demo\"\n\n[dependencies]\n"

// rustDepRepo 在 main 上提交 Cargo.toml、依赖白名单与 ADR-003，再切到 feature 分支；baseline 为 main。
func rustDepRepo(t *testing.T, rows ...string) string {
	t.Helper()
	return mutRepo(t, `{"languages": ["rust"], "sourcePaths": ["src/**"], "baseline": "main"}`, map[string]string{
		"Cargo.toml":            rustBaseCargo,
		"docs/dependencies.md":  allowlist(rows...),
		"docs/adr/ADR-003-y.md": adr003,
	})
}

func TestPkg_AC_059_6_N1(t *testing.T) {
	t.Parallel()
	dir := rustDepRepo(t, "serde|crates|MIT|ADR-003")
	writeFile(t, dir, "Cargo.toml", rustBaseCargo+"serde = { version = \"1.0\", features = [\"derive\"] }\n")
	wantPass(t, checkJSON(t, dir, "pkg.01"))
}

func TestPkg_AC_059_6_E1(t *testing.T) {
	t.Parallel()
	dir := rustDepRepo(t, "serde|crates|MIT|ADR-003")
	writeFile(t, dir, "Cargo.toml", rustBaseCargo+"serde = \"1.0\"\n\n[dev-dependencies]\nanyhow = \"1\"\n")
	v := wantViolation(t, checkJSON(t, dir, "pkg.01"), "pkg.01", "anyhow", "没有登记在依赖白名单")
	if v.File != "Cargo.toml" || v.Line != 8 {
		t.Fatalf("应给出 Cargo.toml 中该依赖的行号：%+v", v)
	}
}

func TestPkg_AC_059_6_B1(t *testing.T) {
	t.Parallel()
	dir := rustDepRepo(t)
	writeFile(t, dir, "Cargo.toml", rustBaseCargo+"core_lib = { path = \"../core\" }\ntokio = { workspace = true }\n")
	wantPass(t, checkJSON(t, dir, "pkg.01"))
}

func TestAudit_AC_059_6_E2(t *testing.T) {
	t.Parallel()
	dir := writeTree(t, map[string]string{
		"harness.json":         rustCfg,
		"docs/dependencies.md": allowlist("serde|crates|MIT|ADR-003", "ghost-crate|crates|MIT|ADR-003"),
	})
	var asked []string
	fetch := func(_ context.Context, u string) ([]byte, bool, error) {
		asked = append(asked, u)
		if u == rust.CratesURL+"/serde" {
			return []byte(`{"crate":{"id":"serde","created_at":"2014-12-05T20:20:39.487502+00:00"}}`), true, nil
		}
		return nil, false, nil
	}
	res, err := app.AuditDeps(dir, fetch)
	if err != nil {
		t.Fatal(err)
	}
	if a := res["crates:ghost-crate"]; a.OK || a.Exists || !strings.Contains(a.Reason, "不存在") {
		t.Fatalf("crates.io 中不存在的包应未通过：%+v", a)
	}
	if !res["crates:serde"].OK {
		t.Fatalf("对照：serde 存在且发布已久，通过：%+v", res["crates:serde"])
	}
	if !strings.Contains(strings.Join(asked, " "), rust.CratesURL+"/ghost-crate") {
		t.Fatalf("应查询 crates.io：%v", asked)
	}
}

// ---- AC-059-7 cargo-llvm-cov 覆盖率 ----

const rustUnitStore = "pub struct Item;\npub struct Error;\n\n// harness:IF-002\npub fn save(item: Item) -> Result<(), Error> {\n    let _ = item;\n    Ok(())\n}\n"

// rustUnitRepo 返回 Go 的 MOD-01（带 IF-001 的测试）与 Rust 的 MOD-02 混合的项目。cargo 替身把 .stub/junit.xml
// 复制到 nextest 默认的 JUnit 位置（工作区根下的 target/nextest/ci），并输出 save 函数（第 5 ~ 8 行）执行 count 次的 llvm-cov JSON。
func rustUnitRepo(t *testing.T, count string) string {
	t.Helper()
	return anchorRepo(t, map[string]string{
		"harness.json":             `{"languages": ["go", "rust"], "sourcePaths": ["internal/**"]}`,
		"Cargo.toml":               "[package]\nname = \"demo\"\n",
		"internal/store/store.go":  "",
		"internal/store/store.rs":  rustUnitStore,
		"internal/api/api_test.go": apiTest,
		".stub/junit.xml":          `<testsuites><testsuite name="demo"><testcase name="store::tests::save_IF_002" classname="demo"/></testsuite></testsuites>`,
		".stub/llvm.json":          `{"data":[{"files":[{"filename":"ROOT/internal/store/store.rs","segments":[[5,45,` + count + `,true,true,false],[8,2,0,false,false,false]]}]}]}`,
	})
}

// rustCovPath 返回含 cargo、cargo-llvm-cov 替身与 go 的 PATH；llvmCov 为 false 时不放 cargo-llvm-cov。
func rustCovPath(t *testing.T, llvmCov bool) string {
	stubs := map[string]string{"cargo": `cfg=""
prev=""
for arg in "$@"; do
  if [ "$prev" = "--config-file" ]; then cfg="$arg"; fi
  prev="$arg"
done
if [ -n "$cfg" ] && [ -f "$cfg" ]; then
  sdir=$(sed -n 's/^dir = "\(.*\)"/\1/p' "$cfg" | head -n 1)
  if [ -n "$sdir" ]; then
    mkdir -p "$sdir/ci" && cp .stub/junit.xml "$sdir/ci/junit.xml"
  fi
else
  out="$PWD/target/nextest/ci"
  mkdir -p "$out" && cp .stub/junit.xml "$out/junit.xml"
fi
sed "s#ROOT#$PWD#" .stub/llvm.json
`}
	if llvmCov {
		stubs["cargo-llvm-cov"] = ""
	}
	return rustStubs(t, stubs) + ":" + filepath.Dir(goBin(t))
}

func rustUnit(t *testing.T, dir string, llvmCov bool) result {
	t.Helper()
	runGoTests(t, dir)
	return runWithPath(t, dir, rustCovPath(t, llvmCov), "check", "unit")
}

func TestUnit_AC_059_7_N1(t *testing.T) {
	t.Parallel()
	dir := rustUnitRepo(t, "1")
	rustUnit(t, dir, true)
	var rep struct {
		Interfaces map[string]struct {
			Tests    []string
			EntryHit bool
		}
	}
	json.Unmarshal([]byte(readFile(t, dir, ".harness/reports/unit.json")), &rep)
	if r := rep.Interfaces["IF-002"]; !r.EntryHit || strings.Join(r.Tests, ",") != "store::tests::save_IF_002" {
		t.Fatalf("unit 报告应记录 IF-002 的入口行已执行：%+v", rep.Interfaces)
	}
	wantPass(t, checkJSON(t, dir, "unit.02"))
}

func TestUnit_AC_059_7_E1(t *testing.T) {
	t.Parallel()
	dir := rustUnitRepo(t, "0")
	rustUnit(t, dir, true)
	v := wantViolation(t, checkJSON(t, dir, "unit.02"), "unit.02", "IF-002 的单元测试 store::tests::save_IF_002 没有调用 IF-002")
	if v.File != "internal/store/store.rs" {
		t.Fatalf("应指向锚点：%+v", v)
	}
}

func TestUnit_AC_059_7_E2(t *testing.T) {
	t.Parallel()
	r := rustUnit(t, rustUnitRepo(t, "1"), false)
	if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "cargo install --locked cargo-llvm-cov") {
		t.Fatalf("未安装 cargo-llvm-cov 时应失败并给出安装命令：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
}

func TestUnit_AC_059_7_B1(t *testing.T) {
	t.Parallel()
	dir := rustUnitRepo(t, "1")
	rustUnit(t, dir, true)
	var rep struct{ Modules map[string]float64 }
	json.Unmarshal([]byte(readFile(t, dir, ".harness/reports/unit.json")), &rep)
	if rep.Modules["MOD-01"] <= 0 || rep.Modules["MOD-02"] != 100 {
		t.Fatalf("Go 的 MOD-01 与 Rust 的 MOD-02 都应计入覆盖率：%v", rep.Modules)
	}
}

// ---- AC-059-8 cargo-mutants ----

func rustMutRepo(t *testing.T) string {
	t.Helper()
	dir := mutRepo(t, `{"languages": ["rust"], "sourcePaths": ["src/**"], "baseline": "main"}`, map[string]string{
		"Cargo.toml": "[package]\nname = \"demo\"\n",
		"src/a.rs":   "pub fn a() -> i32 { 1 }\n",
		"src/b.rs":   "pub fn b() -> i32 { 2 }\n",
	})
	writeFile(t, dir, "src/a.rs", "pub fn a() -> i32 { 3 }\n")
	return dir
}

// cargo-mutants 替身以非 0 退出（有存活的变异体），输出随告警显示。
func TestMutation_AC_059_8_N1(t *testing.T) {
	t.Parallel()
	dir := rustMutRepo(t)
	r := runWithPath(t, dir, rustStubs(t, map[string]string{"cargo-mutants": "echo \"mutating $*\"\nexit 1\n"}), "check", "mutation")
	out := r.Stdout + r.Stderr
	if r.Code != 0 || !strings.Contains(out, "mutating mutants -f src/a.rs") || strings.Contains(out, "b.rs") {
		t.Fatalf("应只对改动的 src/a.rs 运行 cargo-mutants：%d\n%s", r.Code, out)
	}
}

func TestMutation_AC_059_8_E1(t *testing.T) {
	t.Parallel()
	r := runWithPath(t, rustMutRepo(t), noTools, "check", "mutation")
	if out := r.Stdout + r.Stderr; r.Code != 0 || !strings.Contains(out, "rust: 未安装 cargo-mutants") || !strings.Contains(out, "cargo install --locked cargo-mutants") {
		t.Fatalf("未安装 cargo-mutants 时应说明并给出安装命令，退出码 0：%d\n%s", r.Code, out)
	}
}
