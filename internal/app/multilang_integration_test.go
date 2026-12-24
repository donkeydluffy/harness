package app_test

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Release 8 多语言项目与子工程（FR-061）：tools.<语言> 的 test/cwd/runner、在 cwd 运行工具与路径换算、
// --lang 分语言报告与视图合并、多语言 CI 任务、按平台选择 shell。

// multiLangRepo 构造 Rust（cwd crates）与 Go（项目根）混合的项目。
func multiLangRepo(t *testing.T, extra map[string]string) string {
	t.Helper()
	files := map[string]string{
		"harness.json": `{
  "languages": ["go", "rust"],
  "sourcePaths": ["internal/**", "crates/**"],
  "tools": {
    "rust": {"cwd": "crates"}
  }
}`,
		"go.mod":                   "module demo\n\ngo 1.21\n",
		"internal/api/api.go":      apiGo,
		"internal/api/api_test.go": apiTest,
		"crates/Cargo.toml":        "[package]\nname = \"core\"\n",
		"crates/src/store.rs":      rustUnitStore,
	}
	for k, v := range extra {
		if v == "" {
			delete(files, k)
		} else {
			files[k] = v
		}
	}
	return writeTree(t, files)
}

// ---- AC-061-1 tools.<语言> 的 test、cwd、runner 与校验 ----

func TestMultiLang_AC_061_1_N1(t *testing.T) {
	dir := multiLangRepo(t, nil)
	// cargo 替身把自己的工作目录写到标记文件，证明 cargo fmt --check 是在 crates 目录下运行的
	script := `if [ "$1" = "fmt" ]; then pwd -P > .fmt_cwd; fi
exit 0
`
	pathEnv := rustStubs(t, map[string]string{"cargo": script}) + ":" + filepath.Dir(goBin(t))
	r := runWithPath(t, dir, pathEnv, "check", "lint", "--lang", "rust")
	if r.Code != 0 {
		t.Fatalf("lint --lang rust 失败：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	got := strings.TrimSpace(readFile(t, dir, "crates/.fmt_cwd"))
	want, err := filepath.EvalSymlinks(filepath.Join(dir, "crates"))
	if err != nil {
		want = filepath.Join(dir, "crates")
	}
	if got != want {
		t.Fatalf("cargo fmt 应在 crates 下运行：got %q, want %q", got, want)
	}
}

func TestMultiLang_AC_061_1_N2(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "harness.json", `{"languages":["go"],"tools":{"go":{"test":"go test -race -json ./... > .harness/reports/go.jsonl"}}}`)
	initOK(t, dir, "--lang", "go", "--ci-version", "0.2.900")
	ci := readFile(t, dir, ".github/workflows/harness.yml")
	if ciTestCommand(t, dir, ci, "go") != "go test -race -json ./... > .harness/reports/go.jsonl" || strings.Contains(ci, "go test -race") {
		t.Fatalf("CI 测试步骤应运行 tools.go.test：\n%s", ci)
	}
	wantPass(t, checkJSON(t, dir, "cfg.02"))
}

func TestMultiLang_AC_061_1_E1(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json": `{"languages":["rust"],"tools":{"rust":{"cwd":"apps/missing"}}}`,
	})
	wantViolation(t, checkJSON(t, dir, "cfg.03"), "cfg.03", "tools.rust.cwd", "apps/missing")
}

func TestMultiLang_AC_061_1_E2(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"harness.json": `{"languages":["rust"],"tools":{"rust":{"cwd":"../core"}}}`,
	})
	wantViolation(t, checkJSON(t, dir, "cfg.03"), "cfg.03", "tools.rust.cwd", "..")
}

// ---- AC-061-2 按语言在 cwd 下运行工具并换算路径 ----

func TestMultiLang_AC_061_2_N1(t *testing.T) {
	dir := multiLangRepo(t, nil)
	script := `case "$1" in
fmt) echo "src/store.rs"; exit 1;;
clippy) exit 0;;
esac
`
	pathEnv := rustStubs(t, map[string]string{"cargo": script}) + ":" + filepath.Dir(goBin(t))
	runWithPath(t, dir, pathEnv, "check", "lint")
	issues := lintIssues(t, dir)
	if hasIssue(issues, "crates/src/store.rs", "cargo fmt") == nil {
		t.Fatalf("crates 下未格式化文件的路径应以 crates/ 开头：%+v", issues)
	}
}

func TestMultiLang_AC_061_2_N2(t *testing.T) {
	dir := anchorRepo(t, map[string]string{
		"harness.json": `{
  "languages": ["go", "rust"],
  "sourcePaths": ["internal/**", "crates/**"],
  "tools": {"rust": {"cwd": "crates"}}
}`,
		"internal/store/store.go":       "",
		"internal/api/api_test.go":      apiTest,
		"crates/Cargo.toml":             "[package]\nname = \"core\"\n",
		"crates/src/store.rs":           rustUnitStore,
		"crates/.stub/junit.xml":        `<testsuites><testsuite name="core"><testcase name="store::tests::save_IF_002" classname="core"/></testsuite></testsuites>`,
		"crates/.stub/llvm.json":        `{"data":[{"files":[{"filename":"ROOT/src/store.rs","segments":[[5,45,1,true,true,false],[8,2,0,false,false,false]]}]}]}`,
		"docs/architecture/overview.md": strings.Replace(archOverview, "internal/store/**", "crates/**", 1),
	})
	runGoTests(t, dir)
	pathEnv := rustCovPath(t, true)
	r := runWithPath(t, dir, pathEnv, "check", "unit")
	if r.Code == 2 {
		t.Fatalf("check unit 内部错误：%s", r.Stderr)
	}
	var rep struct {
		Interfaces map[string]struct {
			EntryHit bool
		}
		Modules map[string]float64
	}
	if err := json.Unmarshal([]byte(readFile(t, dir, ".harness/reports/unit.json")), &rep); err != nil {
		t.Fatal(err)
	}
	if !rep.Interfaces["IF-001"].EntryHit || !rep.Interfaces["IF-002"].EntryHit {
		t.Fatalf("Go 与 Rust 两个接口的入口行都应记录为已执行：%+v", rep.Interfaces)
	}
	if rep.Modules["MOD-01"] <= 0 || rep.Modules["MOD-02"] != 100 {
		t.Fatalf("Go 的 MOD-01 与 Rust 的 MOD-02 覆盖率都应记录：%+v", rep.Modules)
	}
}

func TestMultiLang_AC_061_2_B1(t *testing.T) {
	// 声明了 Rust，但 crates 目录下没有 .rs 源文件：不运行 cargo（即使 PATH 中没有 cargo 也能通过）
	dir := multiLangRepo(t, map[string]string{
		"crates/src/store.rs": "",
		"crates/.keep":        "",
	})
	pathEnv := noTools + ":" + filepath.Dir(goBin(t))
	r := runWithPath(t, dir, pathEnv, "check", "lint")
	if r.Code != 0 {
		t.Fatalf("cwd 下没有 .rs 源文件时不应运行 Rust 工具：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
}

// ---- AC-061-3 --lang 分语言报告与视图合并 ----

func TestMultiLang_AC_061_3_N1(t *testing.T) {
	dir := multiLangRepo(t, nil)
	script := `case "$1" in
fmt) echo "src/store.rs"; exit 1;;
clippy) exit 0;;
esac
`
	pathEnv := rustStubs(t, map[string]string{"cargo": script}) + ":" + filepath.Dir(goBin(t))
	r := runWithPath(t, dir, pathEnv, "check", "lint", "--lang", "rust")
	if r.Code != 1 {
		t.Fatalf("应报告 Rust 格式问题并返回 1：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	if !exists(dir, ".harness/reports/lint-rust.json") || exists(dir, ".harness/reports/lint.json") {
		t.Fatal("应只生成 lint-rust.json，不生成 lint.json")
	}
	if !strings.Contains(readFile(t, dir, ".harness/reports/lint-rust.json"), "crates/src/store.rs") {
		t.Fatalf("lint-rust.json 应含 crates/src/store.rs：%s", readFile(t, dir, ".harness/reports/lint-rust.json"))
	}
}

func TestMultiLang_AC_061_3_N2(t *testing.T) {
	dir := multiLangRepo(t, nil)
	pathEnv := rustStubs(t, map[string]string{"cargo": "exit 0\n"}) + ":" + filepath.Dir(goBin(t))
	if r := runWithPath(t, dir, pathEnv, "check", "lint", "--lang", "go"); r.Code != 0 {
		t.Fatalf("lint --lang go：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	if r := runWithPath(t, dir, pathEnv, "check", "lint", "--lang", "rust"); r.Code != 0 {
		t.Fatalf("lint --lang rust：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	if exists(dir, ".harness/reports/lint.json") {
		t.Fatal("不应存在全量 lint.json")
	}
	wantPass(t, checkJSON(t, dir, "lint.01"))
}

func TestMultiLang_AC_061_3_E1(t *testing.T) {
	dir := multiLangRepo(t, nil)
	pathEnv := rustStubs(t, map[string]string{"cargo": "exit 0\n"}) + ":" + filepath.Dir(goBin(t))
	if r := runWithPath(t, dir, pathEnv, "check", "lint", "--lang", "go"); r.Code != 0 {
		t.Fatalf("lint --lang go：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	wantViolation(t, checkJSON(t, dir, "lint.01"), "lint.01", "harness check lint --lang rust")
}

// ---- AC-061-4 按语言生成 CI 任务 ----

func TestMultiLang_AC_061_4_N1(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "harness.json", `{
  "languages": ["rust", "go", "python"],
  "tools": {
    "go": {"runner": "macos-latest"},
    "python": {"runner": "windows-latest"}
  }
}`)
	initOK(t, dir, "--lang", "rust,go,python", "--ci-version", "0.2.900")
	ci := readFile(t, dir, ".github/workflows/harness.yml")
	for _, want := range []string{
		"  rust:\n    runs-on: ubuntu-latest\n",
		"  go:\n    runs-on: macos-latest\n",
		"  python:\n    runs-on: windows-latest\n",
		"needs: [rust, go, python]",
		"harness check lint --lang rust",
		"harness check unit --lang go",
	} {
		if !strings.Contains(ci, want) {
			t.Fatalf("多语言 GitHub Actions 缺少 %q：\n%s", want, ci)
		}
	}
	wantPass(t, checkJSON(t, dir, "cfg.02"))
}

func TestMultiLang_AC_061_4_N2(t *testing.T) {
	dir := t.TempDir()
	initOK(t, dir, "--lang", "rust,go", "--ci", "gitlab", "--ci-version", "0.2.900")
	ci := readFile(t, dir, ".gitlab-ci.yml")
	for _, want := range []string{"harness-rust:\n", "harness-go:\n", "needs: [harness-rust, harness-go]", "- harness check\n"} {
		if !strings.Contains(ci, want) {
			t.Fatalf("多语言 GitLab CI 缺少 %q：\n%s", want, ci)
		}
	}
	wantPass(t, checkJSON(t, dir, "cfg.02"))
}

func TestMultiLang_AC_061_4_B1(t *testing.T) {
	dir := initDir(t, "go")
	ci := readFile(t, dir, ".github/workflows/harness.yml")
	if strings.Contains(ci, "needs:") || strings.Count(ci, "runs-on:") != 1 {
		t.Fatalf("单语言项目应保持单任务：\n%s", ci)
	}
}

// ---- AC-061-5 按平台选择 shell 运行命令 ----

func TestShell_AC_061_5_N1(t *testing.T) {
	// 非 Windows 上经 shell.Command 在工作目录运行命令，并验证 Windows 有 sh 分支单元测试通过
	dir := multiLangRepo(t, nil)
	pathEnv := rustStubs(t, map[string]string{"cargo": "exit 0\n"}) + ":" + filepath.Dir(goBin(t))
	if r := runWithPath(t, dir, pathEnv, "check", "lint", "--lang", "rust"); r.Code != 0 {
		t.Fatalf("经 shell.Command 运行 lint 失败：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	cmd := exec.Command(goBin(t), "test", "-v", "-run", "TestPickShell/windows_with_sh", "./internal/shell")
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "PASS") {
		t.Fatalf("Windows 有 sh 分支测试失败：%v\n%s", err, out)
	}
}

func TestShell_AC_061_5_B1(t *testing.T) {
	// 在非 Windows 平台上经 internal/shell 单元测试覆盖 Windows 无 sh（cmd /C）与缓存分支
	cmd := exec.Command(goBin(t), "test", "-v", "-run", "TestPickShell/windows_without_sh|TestLookupCached", "./internal/shell")
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "PASS") {
		t.Fatalf("Windows 无 sh（cmd /C）分支测试失败：%v\n%s", err, out)
	}
}
