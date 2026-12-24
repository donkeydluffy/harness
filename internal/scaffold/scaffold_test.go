package scaffold_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestGenerate_IF_020(t *testing.T) {
	dir := t.TempDir()
	opt := scaffold.InitOptions{Languages: []string{"go"}, CI: "github", CIVersion: "0.2.900"}
	r, err := scaffold.Generate(dir, opt)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"harness.json", ".claude/settings.json", ".github/workflows/harness.yml", ".harness/manifest.json", "docs/PRD.md"} {
		if !slices.Contains(r.Written, want) {
			t.Errorf("应写入 %s，实际：%v", want, r.Written)
		}
	}
	// 再次生成：内容相同的文件不动；改过的文件跳过且不被覆盖。
	edited := filepath.Join(dir, "docs/PRD.md")
	if err := os.WriteFile(edited, []byte("# 已修改\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err = scaffold.Generate(dir, opt)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Written) != 0 || !slices.Contains(r.Skipped, "docs/PRD.md") {
		t.Errorf("第二次生成：Written %v，Skipped %v", r.Written, r.Skipped)
	}
	if b, _ := os.ReadFile(edited); string(b) != "# 已修改\n" {
		t.Errorf("改过的文件被覆盖：%q", b)
	}
	if _, err := scaffold.Generate(t.TempDir(), scaffold.InitOptions{Languages: []string{"cobol"}}); err == nil {
		t.Error("不支持的语言应返回错误")
	}
}

func TestExpected_IF_021(t *testing.T) {
	dir := t.TempDir()
	if _, err := scaffold.Generate(dir, scaffold.InitOptions{Languages: []string{"go"}, CI: "github", CIVersion: "0.2.900"}); err != nil {
		t.Fatal(err)
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want, err := scaffold.Expected(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{".claude/settings.json", ".github/workflows/harness.yml"} {
		got, err := os.ReadFile(filepath.Join(dir, p))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(want[p], got) {
			t.Errorf("%s 的期望内容与生成内容不一致", p)
		}
	}
}

// 每个启用的代理写入 hook 配置、skill 目录（同一目录只写一次）与代理说明（AC-044-3、AC-044-4）。
func TestGenerate_Agents_IF_020(t *testing.T) {
	files, err := scaffold.Files(scaffold.InitOptions{Languages: []string{"go"}, Agents: []string{"claudecode", "codex"}, CIVersion: "0.2.900"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{".claude/settings.json", ".codex/hooks.json", ".claude/skills/plan/SKILL.md", ".agents/skills/plan/SKILL.md",
		"docs/agents/claudecode.md", "docs/agents/codex.md"} {
		if files[want] == nil {
			t.Errorf("缺少 %s", want)
		}
	}
	if !bytes.Equal(files[".claude/skills/plan/SKILL.md"], files[".agents/skills/plan/SKILL.md"]) {
		t.Error("各代理的 skill 内容应相同")
	}
	only, err := scaffold.Files(scaffold.InitOptions{Languages: []string{"go"}, Agents: []string{"codex"}, CIVersion: "0.2.900"})
	if err != nil {
		t.Fatal(err)
	}
	for p := range only {
		if strings.HasPrefix(p, ".claude/") || p == "docs/agents/claudecode.md" {
			t.Errorf("只启用 codex 时不应生成 %s", p)
		}
	}
	if _, err := scaffold.Files(scaffold.InitOptions{Languages: []string{"go"}, Agents: []string{"nope"}}); err == nil {
		t.Error("未知代理应返回错误")
	}
}

// 已登记代理中 hook 配置存在的视为启用；都不存在时要求 claudecode（AC-044-3/B1）。
func TestExpected_Agents_IF_021(t *testing.T) {
	expected := func(agents ...string) (string, map[string][]byte) {
		dir := t.TempDir()
		if len(agents) > 0 {
			if _, err := scaffold.Generate(dir, scaffold.InitOptions{Languages: []string{"go"}, Agents: agents, CIVersion: "0.2.900"}); err != nil {
				t.Fatal(err)
			}
		}
		s, err := workspace.Load(dir, workspace.LoadOptions{})
		if err != nil {
			t.Fatal(err)
		}
		want, err := scaffold.Expected(s)
		if err != nil {
			t.Fatal(err)
		}
		return dir, want
	}
	dir, want := expected("claudecode", "codex")
	for _, p := range []string{".claude/settings.json", ".codex/hooks.json", ".claude/skills/plan/SKILL.md", ".agents/skills/plan/SKILL.md", "docs/agents/codex.md"} {
		got, err := os.ReadFile(filepath.Join(dir, p))
		if err != nil || !bytes.Equal(want[p], got) {
			t.Errorf("%s 的期望内容与生成内容不一致：%v", p, err)
		}
	}
	_, want = expected("claudecode")
	if want[".codex/hooks.json"] != nil || want[".agents/skills/plan/SKILL.md"] != nil || want[".claude/skills/plan/SKILL.md"] == nil {
		t.Error("只启用 claudecode 时只比对它的文件")
	}
	_, want = expected()
	if want[".claude/settings.json"] == nil || want[".codex/hooks.json"] != nil || want[".claude/skills/plan/SKILL.md"] != nil {
		t.Error("没有任何 hook 配置时要求 claudecode 的 hook 配置；不存在的 skill 不比对")
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestGenerate_Baseline_IF_020(t *testing.T) {
	opt := scaffold.InitOptions{Languages: []string{"go"}, CI: "github", CIVersion: "0.2.900"}

	// 非 git 目录：baseline 为 origin/main
	nonGit := t.TempDir()
	if _, err := scaffold.Generate(nonGit, opt); err != nil {
		t.Fatal(err)
	}
	cfg, err := workspace.LoadConfig(filepath.Join(nonGit, workspace.ConfigFile))
	if err != nil || cfg.Baseline != "origin/main" {
		t.Fatalf("non-git baseline: %q %v", cfg.Baseline, err)
	}

	// 本地无远端 git 仓库：baseline 为当前分支名
	local := t.TempDir()
	runGit(t, local, "init", "-q", "-b", "main")
	if _, err := scaffold.Generate(local, opt); err != nil {
		t.Fatal(err)
	}
	cfg, err = workspace.LoadConfig(filepath.Join(local, workspace.ConfigFile))
	if err != nil || cfg.Baseline != "main" {
		t.Fatalf("local baseline: %q %v", cfg.Baseline, err)
	}

	// 已有 baseline 时重新 init 跳过不覆盖（AC-060-2/B1）
	custom := `{"languages":["go"],"baseline":"origin/develop"}`
	if err := os.WriteFile(filepath.Join(local, workspace.ConfigFile), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := scaffold.Generate(local, opt)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(res.Skipped, workspace.ConfigFile) {
		t.Fatalf("existing harness.json should be skipped: %+v", res)
	}
	cfg, err = workspace.LoadConfig(filepath.Join(local, workspace.ConfigFile))
	if err != nil || cfg.Baseline != "origin/develop" {
		t.Fatalf("existing baseline overwritten: %q %v", cfg.Baseline, err)
	}
}

func TestGenerate_ProductMode(t *testing.T) {
	// 1. 非法 mode 拒绝且不写任何文件
	badDir := t.TempDir()
	if _, err := scaffold.Generate(badDir, scaffold.InitOptions{Mode: "unknown", CIVersion: "0.2.0"}); err == nil {
		t.Fatalf("invalid mode should return error")
	}
	if entries, _ := os.ReadDir(badDir); len(entries) != 0 {
		t.Fatalf("invalid mode must not write files: %v", entries)
	}

	// 2. 产品模式仅生成轻量 harness.json、PRD、clarify/change/ui 与产品期 CI，且 Expected 一致
	dir := t.TempDir()
	res, err := scaffold.Generate(dir, scaffold.InitOptions{Mode: "product", CI: "github", CIVersion: "0.2.0"})
	if err != nil {
		t.Fatalf("product Generate: %v", err)
	}
	for _, want := range []string{"harness.json", "docs/PRD.md", ".claude/skills/clarify/SKILL.md", ".claude/skills/change/SKILL.md", ".claude/skills/ui/SKILL.md", ".github/workflows/harness.yml"} {
		if !slices.Contains(res.Written, want) {
			t.Errorf("product mode missing %s: %v", want, res.Written)
		}
	}
	for _, forbid := range []string{".claude/skills/implement/SKILL.md", ".claude/skills/architect/SKILL.md", ".claude/skills/plan/SKILL.md", "docs/tasks.md"} {
		if slices.Contains(res.Written, forbid) {
			t.Errorf("product mode must not write %s", forbid)
		}
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil || !s.Config.IsProductMode() {
		t.Fatalf("product mode config mismatch: %v %+v", err, s.Config)
	}
	exp, err := scaffold.Expected(s)
	if err != nil {
		t.Fatalf("Expected product: %v", err)
	}
	ciBytes, _ := os.ReadFile(filepath.Join(dir, ".github/workflows/harness.yml"))
	if !bytes.Equal(exp[".github/workflows/harness.yml"], ciBytes) || !strings.Contains(string(ciBytes), "harness check prd term ui approve") {
		t.Fatalf("product CI mismatch:\nwant=%s\ngot=%s", exp[".github/workflows/harness.yml"], ciBytes)
	}
}
