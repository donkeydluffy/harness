package app

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func mgWrite(t *testing.T, dir, rel, content string) {
	t.Helper()
	defWrite(t, dir, rel, content)
}

func mgRepo(t *testing.T, cfg string) string {
	t.Helper()
	dir := t.TempDir()
	mgWrite(t, dir, "harness.json", cfg)
	mgWrite(t, dir, "docs/PRD.md", "# PRD\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 需求一\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 核心能力。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 异常\n")
	mgWrite(t, dir, "docs/architecture/overview.md", "# 架构\n\n- Status: Approved\n\n### MOD-01 api\n- Status: Active\n- Paths: internal/api/**\n- Public: internal/api/api.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Core: false\n- Coverage: 60\n")
	mgWrite(t, dir, "docs/architecture/modules/api.md", "# api\n\n- Status: Approved\n\n### IF-001 Serve\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\nfunc Serve() error\n```\n")
	mgWrite(t, dir, "docs/tasks.md", "# 任务列表\n\n- Status: Approved\n\n### T-001 实现\n- Status: InProgress\n- Covers: FR-001\n- Design: MOD-01, IF-001\n- Scope: internal/api/**\n\n实现。\n")
	mgWrite(t, dir, "internal/api/api.go", "package api\n\n// harness:IF-001\nfunc Serve() error { return nil }\n")
	return dir
}

// ---- AC-069-1: 统一文件忽略机制 ----

func mgWriteGate(dir, rel, content string) gate.Decision {
	return Gate(dir, gate.Request{Kind: gate.Write, Root: dir, Paths: []string{rel}, Content: content})
}

func TestMonorepoGov_AC_069_1_N1(t *testing.T) {
	dir := mgRepo(t, `{"languages":["go","rust","swift"],"sourcePaths":["internal/**","crates/**","apps/**"]}`)
	mgWrite(t, dir, ".gitignore", "gen_cache/\n")
	if d := mgWriteGate(dir, "crates/target/debug/out.rs", "fn main() {}"); !d.Allow {
		t.Fatalf("构建缓存目录 target/ 应放行：%s", d.Reason)
	}
	if d := mgWriteGate(dir, "apps/macos/.build/out.swift", "let x = 1"); !d.Allow {
		t.Fatalf("构建缓存目录 .build/ 应放行：%s", d.Reason)
	}
	if d := mgWriteGate(dir, "gen_cache/tmp.go", "package x"); !d.Allow {
		t.Fatalf(".gitignore 忽略目录应放行：%s", d.Reason)
	}
	if err := gate.Before(dir, "s1"); err != nil {
		t.Fatal(err)
	}
	mgWrite(t, dir, "crates/target/debug/new.rs", "fn gen() {}")
	mgWrite(t, dir, "gen_cache/new.go", "package x")
	changes, err := gate.After(dir, "s1", func(p string) bool { return mgWriteGate(dir, p, "").Allow })
	if err != nil || len(changes) != 0 {
		t.Fatalf("命令后快照应跳过忽略目录：%v %+v", err, changes)
	}
	if _, err := os.Stat(filepath.Join(dir, "crates/target/debug/new.rs")); err != nil {
		t.Fatal("target/ 下的文件不应被回滚删除")
	}
	if _, err := os.Stat(filepath.Join(dir, "gen_cache/new.go")); err != nil {
		t.Fatal(".gitignore 目录下的文件不应被回滚删除")
	}
}

func TestMonorepoGov_AC_069_1_N2(t *testing.T) {
	dir := mgRepo(t, `{"languages":["go","rust","typescript"],"sourcePaths":["internal/**","crates/**","apps/**"]}`)
	mgWrite(t, dir, ".gitignore", "tmp_ignored/\n")
	mgWrite(t, dir, "crates/target/debug/orphan.rs", "fn orphan() {}")
	mgWrite(t, dir, "apps/web/dist/app.css", ".a { color: #123456; }")
	mgWrite(t, dir, "apps/web/node_modules/pkg/index.ts", "export const x = 1;")
	mgWrite(t, dir, "tmp_ignored/orphan.go", "package x")
	mgWrite(t, dir, "design/tokens.json", `{"color":{"primary":{"$type":"color","$value":"#112233"}}}`)
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range s.Sources {
		if strings.Contains(f.Path, "target/") || strings.Contains(f.Path, "node_modules/") || strings.Contains(f.Path, "tmp_ignored/") {
			t.Fatalf("源码扫描应忽略构建与 .gitignore 目录，却扫到 %s", f.Path)
		}
	}
	if rep := runRules(t, dir, CheckOptions{}, "deps.02", "ui.03"); len(rep.Violations) != 0 {
		t.Fatalf("deps.02 与 ui.03 应全局忽略构建缓存目录：%v", rep.Violations)
	}
}

func TestMonorepoGov_AC_069_1_E1(t *testing.T) {
	dir := mgRepo(t, `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	mgWrite(t, dir, "internal/other/other.go", "package other\n")
	if d := mgWriteGate(dir, "internal/other/other.go", "package other\nvar x = 1\n"); d.Allow {
		t.Fatal("任务范围外的非忽略源码应被 gate.write 拦截")
	}
	if err := gate.Before(dir, "s2"); err != nil {
		t.Fatal(err)
	}
	mgWrite(t, dir, "internal/other/other.go", "package other\nvar hacked = 1\n")
	changes, err := gate.After(dir, "s2", func(p string) bool { return mgWriteGate(dir, p, "").Allow })
	if err != nil || len(changes) == 0 || !changes[0].Restored {
		t.Fatalf("任务范围外的非忽略源码改动应被命令后快照回滚：%v %+v", err, changes)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "internal/other/other.go"))
	if string(got) != "package other\n" {
		t.Fatalf("范围外源码应被恢复为原内容，实际：%q", string(got))
	}
}

func TestMonorepoGov_AC_069_1_B1(t *testing.T) {
	dir := mgRepo(t, `{"languages":["go","rust"],"sourcePaths":["internal/**","crates/**"]}`)
	// 不创建 .gitignore
	mgWrite(t, dir, "crates/target/debug/a.rs", "fn a() {}")
	mgWrite(t, dir, ".harness/tmp/a.go", "package tmp")
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if !s.Ignore.Ignored("crates/target/debug/a.rs", false) || !s.Ignore.Ignored(".harness/tmp/a.go", false) || !s.Ignore.Ignored(".git/config", false) {
		t.Fatal("无 .gitignore 时仍应跳过构建目录与工具元数据目录")
	}
	if s.Ignore.Ignored("internal/api/api.go", false) {
		t.Fatal("正常源码文件不应被忽略")
	}
}

// ---- AC-069-2: 覆盖率采集与正式测试报告隔离 ----

func fakeRustCargoBin(t *testing.T, dir string) string {
	t.Helper()
	binDir := t.TempDir()
	script := `#!/bin/sh
cfg=""
prev=""
for arg in "$@"; do
  if [ "$prev" = "--config-file" ]; then cfg="$arg"; fi
  prev="$arg"
done
if [ -n "$cfg" ] && [ -f "$cfg" ]; then
  sdir=$(sed -n 's/^dir = "\(.*\)"/\1/p' "$cfg" | head -n 1)
  if [ -n "$sdir" ]; then
    mkdir -p "$sdir/ci"
    printf '<testsuites><testsuite name="unit"><testcase classname="demo" name="test_IF_001"/></testsuite></testsuites>\n' > "$sdir/ci/junit.xml"
  fi
fi
printf '{"data":[{"files":[{"filename":"%s/src/lib.rs","segments":[[3,1,1,true,true,false],[4,1,0,false,false,false]]}]}]}\n' "$PWD"
`
	for _, name := range []string{"cargo", "cargo-llvm-cov", "cargo-nextest"} {
		if err := os.WriteFile(filepath.Join(binDir, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return binDir
}

func TestMonorepoGov_AC_069_2_N1(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell stub")
	}
	dir := mgRepo(t, `{"languages":["rust"],"sourcePaths":["src/**"],"testReports":[".harness/reports/rust.xml"]}`)
	mgWrite(t, dir, "docs/architecture/overview.md", "# 架构\n\n- Status: Approved\n\n### MOD-01 api\n- Status: Active\n- Paths: src/**\n- Public: src/lib.rs\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Core: false\n- Coverage: 50\n")
	mgWrite(t, dir, "Cargo.toml", "[package]\nname = \"demo\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	mgWrite(t, dir, "src/lib.rs", "// harness:IF-001\npub fn serve() {\n    let _x = 1;\n}\n")
	formal := `<testsuites><testsuite name="integration"><testcase classname="it" name="test_AC_001_1_N1"/><testcase classname="it" name="test_EXT_01"/></testsuite></testsuites>`
	mgWrite(t, dir, ".harness/reports/rust.xml", formal)

	t.Setenv("PATH", fakeRustCargoBin(t, dir)+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, err := Run(dir, "unit", "rust"); err != nil {
		t.Fatalf("Run unit rust: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dir, ".harness/reports/rust.xml"))
	if err != nil {
		t.Fatalf("正式测试报告不应被删除：%v", err)
	}
	if string(got) != formal {
		t.Fatalf("正式测试报告被篡改：\ngot:  %s\nwant: %s", string(got), formal)
	}
}

func TestMonorepoGov_AC_069_2_B1(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell stub")
	}
	dir := mgRepo(t, `{"languages":["rust"],"sourcePaths":["src/**"]}`)
	mgWrite(t, dir, "docs/architecture/overview.md", "# 架构\n\n- Status: Approved\n\n### MOD-01 api\n- Status: Active\n- Paths: src/**\n- Public: src/lib.rs\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Core: false\n- Coverage: 50\n")
	mgWrite(t, dir, "Cargo.toml", "[package]\nname = \"demo\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	mgWrite(t, dir, "src/lib.rs", "// harness:IF-001\npub fn serve() {\n    let _x = 1;\n}\n")

	t.Setenv("PATH", fakeRustCargoBin(t, dir)+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, err := Run(dir, "unit", "rust"); err != nil {
		t.Fatalf("无正式报告时应正常采集覆盖率：%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness/reports/unit-rust.json")); err != nil {
		t.Fatalf("应生成 unit-rust.json：%v", err)
	}
}

// ---- AC-069-3: 语言封装的测试报告匹配与集成测试归类 ----

// GoReportFixture 为合成的测试结果生成完整包与测试事件。
func GoReportFixture(pkg string, pairs ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `{"Action":"start","Package":%q}`+"\n", pkg)
	terminal := "pass"
	for i := 0; i < len(pairs); i += 2 {
		if pairs[i+1] == "fail" {
			terminal = "fail"
		}
		for _, action := range []string{"run", pairs[i+1]} {
			fmt.Fprintf(&b, `{"Action":%q,"Package":%q,"Test":%q}`+"\n", action, pkg, pairs[i])
		}
	}
	fmt.Fprintf(&b, `{"Action":%q,"Package":%q}`+"\n", terminal, pkg)
	return b.String()
}

// WriteReportFixture 只用于合成测试，在创建临时项目时同时生成报告和对应的运行记录。
func WriteReportFixture(t *testing.T, dir, language, path, body string) {
	t.Helper()
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.IntegrationRun(language)
	if err != nil {
		t.Fatal(err)
	}
	run.RunID = "fixture-" + run.Language
	run.Complete = true
	run.ExitCode = new(int)
	if strings.Contains(body, `"Action":"fail"`) || strings.Contains(body, "<failure") {
		*run.ExitCode = 1
	}
	run.Reports = []workspace.ReportDigest{{Path: path, Hash: workspace.Digest([]byte(body))}}
	b, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	mgWrite(t, dir, path, body)
	mgWrite(t, dir, workspace.IntegrationPath(language), string(b))
}

func mgTest02Repo(t *testing.T, langName, reportPath, reportContent, testFile, testSrc string) string {
	t.Helper()
	dir := t.TempDir()
	mgWrite(t, dir, "harness.json", fmt.Sprintf(`{"languages":[%q],"testReports":[%q],"tools":{"typescript":{"test":"vitest run"}}}`, langName, reportPath))
	mgWrite(t, dir, "docs/PRD.md", "# PRD\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 需求一\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 核心能力。\n  - AC-001-1/N1: 正常\n")
	if testFile != "" {
		mgWrite(t, dir, testFile, testSrc)
	}
	WriteReportFixture(t, dir, langName, reportPath, reportContent)
	return dir
}

func TestMonorepoGov_AC_069_3_N1(t *testing.T) {
	xml := `<testsuites><testsuite name="tests/integration/app.test.ts"><testcase classname="tests/integration/app.test.ts" name="suite &gt; AC_001_1_N1 manifest/sw"/></testsuite></testsuites>`
	src := "describe('suite', () => { it('AC_001_1_N1 manifest/sw', () => { expect(1).toBe(1); }); });\n"
	dir := mgTest02Repo(t, "typescript", ".harness/reports/ts.xml", xml, "tests/integration/app.test.ts", src)
	if rep := runRules(t, dir, CheckOptions{}, "test.02"); len(rep.Violations) != 0 {
		t.Fatalf("Vitest describe > test 且含 / 应通过 test.02：%v", rep.Violations)
	}
}

func TestMonorepoGov_AC_069_3_N2(t *testing.T) {
	xml := `<testsuites><testsuite name="AppIntegrationTests"><testcase classname="AppIntegrationTests" name="test_AC_001_1_N1()"/></testsuite></testsuites>`
	src := "import Testing\n@Test func test_AC_001_1_N1() {}\n"
	dir := mgTest02Repo(t, "swift", ".harness/reports/swift.xml", xml, "Tests/AppIntegrationTests/AppTests.swift", src)
	if rep := runRules(t, dir, CheckOptions{}, "test.02"); len(rep.Violations) != 0 {
		t.Fatalf("Swift 顶层 @Test 集成测试目标应通过 test.02：%v", rep.Violations)
	}
}

func TestMonorepoGov_AC_069_3_E1(t *testing.T) {
	xml := `<testsuites><testsuite name="AppTests"><testcase classname="AppTests" name="test_AC_001_1_N1()"/></testsuite></testsuites>`
	src := "import Testing\n@Test func test_AC_001_1_N1() {}\n"
	dir := mgTest02Repo(t, "swift", ".harness/reports/swift.xml", xml, "Tests/AppTests/AppTests.swift", src)
	if rep := runRules(t, dir, CheckOptions{}, "test.02"); len(rep.Violations) == 0 {
		t.Fatal("仅有非集成测试目标记录时 test.02 应报告缺失")
	}
}

func TestMonorepoGov_AC_069_3_B1(t *testing.T) {
	goJSONL := GoReportFixture("demo/app", "TestFoo/AC_001_1_N1", "pass")
	dirGo := mgTest02Repo(t, "go", ".harness/reports/go.jsonl", goJSONL, "app_integration_test.go", "package app\nimport \"testing\"\nfunc TestFoo(t *testing.T) {}\n")
	if rep := runRules(t, dirGo, CheckOptions{}, "test.02"); len(rep.Violations) != 0 {
		t.Fatalf("Go 子测试名应保持兼容：%v", rep.Violations)
	}
	rsXML := `<testsuites><testsuite name="demo::integration"><testcase classname="demo::integration" name="mod_a::test_AC_001_1_N1"/></testsuite></testsuites>`
	dirRs := mgTest02Repo(t, "rust", ".harness/reports/rust.xml", rsXML, "tests/integration.rs", "#[test] fn test_AC_001_1_N1() {}\n")
	if rep := runRules(t, dirRs, CheckOptions{}, "test.02"); len(rep.Violations) != 0 {
		t.Fatalf("Rust mod::fn 应保持兼容：%v", rep.Violations)
	}
}

// ---- AC-069-4: commit.03 豁免依赖锁文件与自动生成文件 ----

func mgCommit03Repo(t *testing.T) string {
	t.Helper()
	dir := mgRepo(t, `{"languages":["go","rust"],"sourcePaths":["internal/**"]}`)
	defInitGit(t, dir, true)
	return dir
}

func TestMonorepoGov_AC_069_4_N1(t *testing.T) {
	dir := mgCommit03Repo(t)
	mgWrite(t, dir, "Cargo.lock", strings.Repeat("[[package]]\nname = \"a\"\n", 250))
	mgWrite(t, dir, "internal/api/gen.go", "// Code generated by tool. DO NOT EDIT.\npackage api\n"+strings.Repeat("var g = 1\n", 450))
	mgWrite(t, dir, "internal/api/api.go", "package api\n\n// harness:IF-001\nfunc Serve() error { return nil }\nvar ok = 1\n")
	defGit(t, dir, "add", ".")
	if rep := runRules(t, dir, CheckOptions{}, "commit.03"); len(rep.Violations) != 0 {
		t.Fatalf("锁文件与首行生成文件应豁免 commit.03：%v", rep.Violations)
	}
}

func TestMonorepoGov_AC_069_4_E1(t *testing.T) {
	dir := mgCommit03Repo(t)
	mgWrite(t, dir, "internal/api/big.go", "package api\n"+strings.Repeat("var x = 1\n", 420))
	defGit(t, dir, "add", ".")
	if rep := runRules(t, dir, CheckOptions{}, "commit.03"); len(rep.Violations) == 0 {
		t.Fatal("普通手写源码超过 400 行时 commit.03 应失败")
	}
}

func TestMonorepoGov_AC_069_4_B1(t *testing.T) {
	dir := mgCommit03Repo(t)
	mgWrite(t, dir, "internal/api/note.go", "package api\n// DO NOT EDIT in body\n"+strings.Repeat("var y = 1\n", 420))
	defGit(t, dir, "add", ".")
	if rep := runRules(t, dir, CheckOptions{}, "commit.03"); len(rep.Violations) == 0 {
		t.Fatal("非首行出现 DO NOT EDIT 不应豁免 commit.03")
	}
}

// ---- AC-069-5: harness check smoke 自动管理常驻 start 进程组生命周期 ----

func mgAssertDead(t *testing.T, pidFile string) {
	t.Helper()
	b, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("读取子进程 PID 失败：%v", err)
	}
	pid := strings.TrimSpace(string(b))
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if exec.Command("kill", "-0", pid).Run() != nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("start 进程组子进程 %s 未终止", pid)
}

func TestMonorepoGov_AC_069_5_N1(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix pgid")
	}
	dir := mgRepo(t, `{"languages":["go"],"start":"sleep 30 & echo $! > child.pid; sleep 0.1; touch ready; wait","smoke":"test -f ready"}`)
	rep, err := Run(dir, "smoke", "")
	if err != nil || len(rep.Violations) != 0 {
		t.Fatalf("常驻 start 经重试成功应通过：%v %v", err, rep.Violations)
	}
	mgAssertDead(t, filepath.Join(dir, "child.pid"))
}

func TestMonorepoGov_AC_069_5_E1(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix pgid")
	}
	t.Parallel()
	dir := mgRepo(t, `{"languages":["go"],"start":"sleep 30 & echo $! > child.pid; wait","smoke":"test -f never"}`)
	rep, err := Run(dir, "smoke", "")
	if err != nil || len(rep.Violations) == 0 {
		t.Fatalf("smoke 超时应返回失败：%v %v", err, rep.Violations)
	}
	mgAssertDead(t, filepath.Join(dir, "child.pid"))
}

func TestMonorepoGov_AC_069_5_B1(t *testing.T) {
	dir := mgRepo(t, `{"languages":["go"],"start":"none: cli tool","smoke":"echo ok"}`)
	rep, err := Run(dir, "smoke", "")
	if err != nil || len(rep.Violations) != 0 {
		t.Fatalf("start=none: 应直接运行 smoke：%v %v", err, rep.Violations)
	}
}

// ---- AC-069-6: secret.entropy 区分代码标识符与值上下文 ----

func TestMonorepoGov_AC_069_6_N1(t *testing.T) {
	dir := mgRepo(t, `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	defInitGit(t, dir, true)
	tok := "xK9mP2vQ7nR4wL8j" + "B5tC3yF6hD1gN0sA"
	src := "package api\nfunc handle" + tok + "() {}\nfunc TestCase_AC_001_1_N1_" + tok + "() {}\n"
	if d := mgWriteGate(dir, "internal/api/api.go", src); !d.Allow {
		t.Fatalf("函数声明与追溯标识符不应触发 secret.entropy 误报：%s (%s)", d.Rule, d.Reason)
	}
}

func TestMonorepoGov_AC_069_6_E1(t *testing.T) {
	dir := mgRepo(t, `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	defInitGit(t, dir, true)
	tok := "xK9mP2vQ7nR4wL8j" + "B5tC3yF6hD1gN0sA9zW2eR5t"
	src := "package api\nconst apiKey = \"" + tok + "\"\n"
	if d := mgWriteGate(dir, "internal/api/api.go", src); d.Allow || d.Rule != "secret.entropy" {
		t.Fatalf("源码字符串字面量中的高熵密钥应被 secret.entropy 拦截，实际：%+v", d)
	}
}

func TestMonorepoGov_AC_069_6_B1(t *testing.T) {
	dir := mgRepo(t, `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	defInitGit(t, dir, true)
	tok := "xK9mP2vQ7nR4wL8j" + "B5tC3yF6hD1gN0sA9zW2eR5t"
	src := "package api\nimport \"testing\"\nfunc TestSecret(t *testing.T) { _ = \"" + tok + "\" }\n"
	if d := mgWriteGate(dir, "internal/api/api_test.go", src); d.Allow || d.Rule != "secret.entropy" {
		t.Fatalf("测试文件字符串字面量中的高熵密钥仍应被 secret.entropy 拦截，实际：%+v", d)
	}
}
