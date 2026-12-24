package app_test

import (
	"github.com/donkeydluffy/harness/internal/workspace"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// initGit 在 git 仓库中执行 harness init --lang go，返回目录。
func initGit(t *testing.T) string {
	t.Helper()
	dir := gitRepo(t, map[string]string{"README.md": "x\n"})
	if r := runHarness(t, dir, "init", "--lang", "go", "--ci-version", "0.2.900"); r.Code != 0 {
		t.Fatalf("init：%s%s", r.Stdout, r.Stderr)
	}
	return dir
}

// ---- AC-013-3 git hook 与 CI 兜底 ----

func TestInit_AC_013_3_N1(t *testing.T) {
	dir := initGit(t)
	for _, h := range []string{"commit-msg", "pre-commit"} {
		p := filepath.Join(dir, ".git/hooks", h)
		fi, err := os.Stat(p)
		if err != nil || fi.Mode()&0o111 == 0 {
			t.Fatalf("%s 不存在或不可执行：%v", h, err)
		}
		if b, _ := os.ReadFile(p); !strings.Contains(string(b), "harness check") {
			t.Fatalf("%s 没有调用 harness：%s", h, b)
		}
	}
	// commit-msg hook 实际调用 harness：提交信息缺少 Task 尾注时失败。
	os.MkdirAll(filepath.Join(dir, "internal"), 0o755)
	os.WriteFile(filepath.Join(dir, "internal/a.go"), []byte("package a\n"), 0o644)
	git(t, dir, "add", "internal/a.go")
	msg := filepath.Join(t.TempDir(), "MSG")
	os.WriteFile(msg, []byte("改动\n"), 0o644)
	cmd := exec.Command(filepath.Join(dir, ".git/hooks/commit-msg"), msg)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(harnessBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "commit.01") {
		t.Fatalf("commit-msg hook 应拒绝没有 Task 尾注的提交：%v %s", err, out)
	}
}

// pre-commit 钩子只调用 harness check pre-commit，运行的规则与提交前适用的产物规则一致（T-080）。
func TestCheck_AC_013_3_N3(t *testing.T) {
	dir := initGit(t)
	b := readFile(t, dir, ".git/hooks/pre-commit")
	if !strings.Contains(b, "check pre-commit\n") || strings.Contains(b, " prd ") {
		t.Fatalf("pre-commit 钩子应只调用 harness check pre-commit：\n%s", b)
	}
	rules := []string{"prd", "qual", "term", "arch.01", "arch.02", "arch.03", "arch.04", "evt.01", "evt.02", "evt.03", "trace", "adr", "debt", "task", "approve"}
	same := func() result {
		got := runHarness(t, dir, "check", "pre-commit", "--json")
		want := runHarness(t, dir, append(append([]string{"check"}, rules...), "--json")...)
		if got.Code != want.Code || got.Stdout != want.Stdout {
			t.Fatalf("check pre-commit 与逐条列出规则的结果不同：\n%d %s\n----\n%d %s", got.Code, got.Stdout, want.Code, want.Stdout)
		}
		return got
	}
	same()
	writeFile(t, dir, "docs/PRD.md", readFile(t, dir, "docs/PRD.md")+"\n### FR-901 缺少字段\n")
	if r := same(); r.Code == 0 {
		t.Fatalf("产物有违规时 check pre-commit 应失败：%s", r.Stdout)
	}
	// 钩子实际调用 harness：产物有违规时阻止提交。
	cmd := exec.Command(filepath.Join(dir, ".git/hooks/pre-commit"))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(harnessBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("产物有违规时 pre-commit 钩子应失败：%s", out)
	}
}

// 旧版生成的钩子（带生成标记、调用带规则列表的 harness check）在 init 时被替换（T-080）。
func TestInit_AC_013_3_B2(t *testing.T) {
	dir := initGit(t)
	old := "#!/bin/sh\n# 由 harness init 生成：提交前检查产物文档。\nexec harness check prd term arch.01 arch.02 arch.03 arch.04 trace adr debt task approve phase\n"
	writeFile(t, dir, ".git/hooks/pre-commit", old)
	r := runHarness(t, dir, "init", "--lang", "go", "--ci-version", "0.2.900")
	if r.Code != 0 || !strings.Contains(r.Stdout, "写入 .git/hooks/pre-commit") {
		t.Fatalf("旧版钩子应被替换并列为写入：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	if b := readFile(t, dir, ".git/hooks/pre-commit"); !strings.Contains(b, "check pre-commit\n") {
		t.Fatalf("替换后的钩子应调用 harness check pre-commit：\n%s", b)
	}
	if fi, _ := os.Stat(filepath.Join(dir, ".git/hooks/pre-commit")); fi.Mode()&0o111 == 0 {
		t.Fatal("替换后的钩子应可执行")
	}
}

// 去掉生成标记的钩子视为人改过，init 不覆盖。
func TestInit_AC_013_3_B3(t *testing.T) {
	dir := initGit(t)
	mine := "#!/bin/sh\n# 自己维护的钩子\nexec harness check prd\n"
	writeFile(t, dir, ".git/hooks/pre-commit", mine)
	r := runHarness(t, dir, "init", "--lang", "go", "--ci-version", "0.2.900")
	if r.Code != 0 || !strings.Contains(r.Stdout, "跳过 .git/hooks/pre-commit") {
		t.Fatalf("人改过的钩子应列为跳过：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	if b := readFile(t, dir, ".git/hooks/pre-commit"); b != mine {
		t.Fatalf("人改过的钩子不应被覆盖：\n%s", b)
	}
}

func TestCheck_AC_013_3_N2(t *testing.T) {
	dir := gitRepo(t, map[string]string{"docs/architecture/overview.md": commitArch, "docs/tasks.md": commitTasks, "internal/core/core.go": "package core\n"})
	stage(t, dir, coreChange)
	git(t, dir, "commit", "-q", "-m", "第一个\n\nTask: T-99")
	stage(t, dir, map[string]string{"internal/core/b.go": "package core\n"})
	git(t, dir, "commit", "-q", "-m", "第二个，没有尾注")
	c := checkJSON(t, dir, "commits", "HEAD~2..HEAD")
	wantViolation(t, c, "commit.01", "T-99 不存在")
	wantViolation(t, c, "commit.01", "没有 Task 尾注")
}

func TestCheck_AC_013_3_E1(t *testing.T) {
	dir := initGit(t)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "--no-verify", "-m", "绕过 hook 的提交")
	wantViolation(t, checkJSON(t, dir, "commits", "HEAD~1..HEAD"), "commit.01", "没有 Task 尾注")
}

func TestInit_AC_013_3_B1(t *testing.T) {
	dir := t.TempDir()
	r := runHarness(t, dir, "init", "--lang", "go", "--ci-version", "0.2.900")
	if r.Code != 0 || !strings.Contains(r.Stdout, "跳过 git hook 安装") {
		t.Fatalf("%d %s", r.Code, r.Stdout)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); !os.IsNotExist(err) {
		t.Fatal("非 git 仓库中不应创建 .git")
	}
}

// ---- AC-043-1 CI 模板 ----

func TestInit_AC_043_1_N1(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(initDir(t, "go"), ".github/workflows/harness.yml"))
	if err != nil || !strings.Contains(string(b), "run: harness check\n") || !strings.Contains(string(b), "harness check commits") {
		t.Fatalf("%v\n%s", err, b)
	}
}

func TestInit_AC_043_1_N2(t *testing.T) {
	dir := t.TempDir()
	if r := runHarness(t, dir, "init", "--lang", "go", "--ci-version", "0.2.900", "--ci", "gitlab"); r.Code != 0 {
		t.Fatal(r.Stderr)
	}
	b, err := os.ReadFile(filepath.Join(dir, ".gitlab-ci.yml"))
	if err != nil || !strings.Contains(string(b), "- harness check\n") || !strings.Contains(string(b), "harness check commits") {
		t.Fatalf("%v\n%s", err, b)
	}
	if _, err := os.Stat(filepath.Join(dir, ".github")); !os.IsNotExist(err) {
		t.Fatal("选 gitlab 时不应生成 GitHub Actions 配置")
	}
	wantPass(t, checkJSON(t, dir, "cfg.02"))
}

func TestInit_AC_043_1_E1(t *testing.T) {
	dir := t.TempDir()
	r := runHarness(t, dir, "init", "--lang", "go", "--ci-version", "0.2.900", "--ci", "jenkins")
	if r.Code == 0 || !strings.Contains(r.Stderr, "github, gitlab") || len(listFiles(t, dir)) != 0 {
		t.Fatalf("%d %s", r.Code, r.Stderr)
	}
}

// ---- AC-041-2 生成文件一致性 ----

func TestCheck_AC_041_2_N1(t *testing.T) {
	wantPass(t, checkJSON(t, initDir(t, "go"), "cfg.02"))
}

func TestCheck_AC_041_2_E1(t *testing.T) {
	dir := initDir(t, "go")
	p := filepath.Join(dir, ".github/workflows/harness.yml")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), "run: harness check\n", "run: echo skip\n", 1)), 0o644)
	v := wantViolation(t, checkJSON(t, dir, "cfg.02"), "cfg.02", ".github/workflows/harness.yml", "harness init --lang go")
	if lines := strings.Split(string(b), "\n"); v.Line < 1 || strings.TrimSpace(lines[v.Line-1]) != "run: harness check" {
		t.Fatalf("行号 %d 应指向被改动的行", v.Line)
	}
}

func TestCheck_AC_041_2_B1(t *testing.T) {
	dir := initDir(t, "go")
	os.Remove(filepath.Join(dir, ".claude/settings.json"))
	wantViolation(t, checkJSON(t, dir, "cfg.02"), "cfg.02", "缺少生成文件 .claude/settings.json", "harness init --lang go")
}

// CI 配置在 harness check 之前按语言配置包运行测试、写出测试报告；没有通用测试命令的语言留注释（T-027）。
func TestInit_CIRunsTests(t *testing.T) {
	gh, err := os.ReadFile(filepath.Join(initDir(t, "go,python"), ".github/workflows/harness.yml"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(gh)
	step := "harness check integration --lang go"
	if i, j := strings.Index(s, step), strings.Index(s, "run: harness check\n"); i < 0 || j < i {
		t.Fatalf("GitHub Actions 应先运行 Go 测试再运行 harness check：\n%s", s)
	}
	if !strings.Contains(s, "tools.python.test") || !strings.Contains(s, "harness check integration --lang python") {
		t.Fatalf("Python 没有通用测试命令，应给出配置提示并保留验证步骤：\n%s", s)
	}
	dir := t.TempDir()
	if r := runHarness(t, dir, "init", "--lang", "go", "--ci-version", "0.2.900", "--ci", "gitlab"); r.Code != 0 {
		t.Fatal(r.Stderr)
	}
	gl, _ := os.ReadFile(filepath.Join(dir, ".gitlab-ci.yml"))
	if i, j := strings.Index(string(gl), "    - harness check integration\n"), strings.Index(string(gl), "    - harness check\n"); i < 0 || j < i {
		t.Fatalf("GitLab CI 应先运行 Go 测试再运行 harness check：\n%s", gl)
	}
}

// 目标项目就是 harness 自身时，CI 从当前提交的源码构建 harness；其他项目安装发布版本（T-027）。
func TestInit_CISelfHostedBuildsFromSource(t *testing.T) {
	self := t.TempDir()
	os.WriteFile(filepath.Join(self, "go.mod"), []byte("module github.com/donkeydluffy/harness\n\ngo 1.27\n"), 0o644)
	if r := runHarness(t, self, "init", "--lang", "go", "--ci-version", "0.2.0"); r.Code != 0 {
		t.Fatal(r.Stderr)
	}
	b, _ := os.ReadFile(filepath.Join(self, ".github/workflows/harness.yml"))
	if !strings.Contains(string(b), "run: go install ./cmd/harness\n") {
		t.Fatalf("harness 自身应从源码构建：\n%s", b)
	}
	wantPass(t, checkJSON(t, self, "cfg.02"))
	other := t.TempDir()
	os.WriteFile(filepath.Join(other, "go.mod"), []byte("module example.com/app\n"), 0o644)
	if r := runHarness(t, other, "init", "--lang", "go", "--ci-version", "0.2.900"); r.Code != 0 {
		t.Fatal(r.Stderr)
	}
	b, _ = os.ReadFile(filepath.Join(other, ".github/workflows/harness.yml"))
	if !strings.Contains(string(b), "releases/download/v0.2.900/harness_0.2.900_linux_amd64.tar.gz") || strings.Contains(string(b), "go install") {
		t.Fatalf("其他项目应安装发布版本：\n%s", b)
	}
	wantPass(t, checkJSON(t, other, "cfg.02"))
	// 对照：自身仓库的 CI 若安装发布版本，cfg.02 报告不一致。
	os.WriteFile(filepath.Join(self, ".github/workflows/harness.yml"), b, 0o644)
	wantViolation(t, checkJSON(t, self, "cfg.02"), "cfg.02", "harness.yml")
}

func TestIntegrationTemplates_AC_093_2_N1(t *testing.T) {
	for ci, file := range map[string]string{"github": ".github/workflows/harness.yml", "gitlab": ".gitlab-ci.yml"} {
		for _, langs := range []string{"go", "go,python"} {
			dir := t.TempDir()
			initOK(t, dir, "--lang", langs, "--ci", ci, "--ci-version", "0.2.900")
			yaml := readFile(t, dir, file)
			cmd := "harness check integration"
			if langs != "go" {
				cmd += " --lang go"
			}
			if !before(yaml, cmd+"\n", "harness check lint") || !strings.Contains(yaml, goShard) || strings.Contains(yaml, ".harness/reports/") || !strings.Contains(yaml, "HARNESS_SHARD_ID") || strings.Contains(yaml, "go test -json") {
				t.Fatalf("%s %s missing bound reports", ci, langs)
			}
			if langs != "go" && (!before(yaml, "harness check collect", "harness check smoke") || strings.Contains(yaml, "merge-multiple: true")) {
				t.Fatal(yaml)
			}
			if ci == "github" && !strings.Contains(yaml, "include-hidden-files: true") {
				t.Fatal("missing hidden reports")
			}
			for _, p := range []string{"docs/lang/go.md", ".claude/skills/test/SKILL.md", ".claude/skills/implement/SKILL.md"} {
				if !strings.Contains(readFile(t, dir, p), "harness check integration") {
					t.Fatal(p)
				}
			}
			wantPass(t, checkJSON(t, dir, "cfg.02"))
		}
	}
}

// 同时检查 CI 入口和入口实际加载的命令，确保覆盖配置和语言包默认行为。
func ciTestCommand(t *testing.T, dir, ci, language string) string {
	t.Helper()
	if !strings.Contains(ci, "harness check integration\n") {
		t.Fatal(ci)
	}
	cfg, err := workspace.LoadConfig(filepath.Join(dir, "harness.json"))
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Lang(language).Test
}

// 自举 CI 运行本包时，子测试只使用各自隔离检出的流水线标识。
func init() {
	os.Unsetenv("HARNESS_SHARD_ID")
	os.Unsetenv("HARNESS_SHARD_ROOT")
}
