package preview_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGitEvo(t *testing.T, dir, author string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME="+author, "GIT_AUTHOR_EMAIL="+author+"@example.com",
		"GIT_COMMITTER_NAME="+author, "GIT_COMMITTER_EMAIL="+author+"@example.com",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v 失败：%v\n%s", args, err, out)
	}
}

func writeEvoFile(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestEvolutionOverlay_AC_073_4_N1(t *testing.T) {
	bin := buildHarnessBin(t)
	dir := writeRepo(t, map[string]string{
		"harness.json": `{"languages":["go"],"sourcePaths":["internal/**"],"evolution":{"minSamples":4,"minCoChanges":3,"couplingThreshold":0.50,"minCommits":3,"maxFiles":2}}`,
		"docs/PRD.md":  "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构总览：evo-demo\n- Status: Draft\n\n" +
			"### MOD-01 alpha\n- Status: Active\n- Paths: internal/a/**\n- Public: internal/a/a1.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001\n- Owner: @team-a\n- Core: false\n- Coverage: 80\n\n" +
			"### MOD-02 beta\n- Status: Active\n- Paths: internal/b/**\n- Public: internal/b/b.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Owner: @team-b\n- Core: false\n- Coverage: 80\n",
	})
	runGitEvo(t, dir, "alice", "init", "-q", "-b", "main")
	writeEvoFile(t, dir, "internal/a/a2.go", "package a\nconst Extra = 1\n")
	for i := 1; i <= 4; i++ {
		writeEvoFile(t, dir, "internal/a/a1.go", fmt.Sprintf("package a\nconst V = %d\n", i))
		writeEvoFile(t, dir, "internal/b/b.go", fmt.Sprintf("package b\nconst V = %d\n", i))
		runGitEvo(t, dir, "alice", "add", "-A")
		runGitEvo(t, dir, "alice", "commit", "-q", "-m", fmt.Sprintf("feat: co %d\n\nTask: T-%03d", i, i))
	}

	outPath := strings.TrimSpace(runCLI(t, bin, dir, "preview", "docs/architecture/overview.md"))
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	html := string(raw)
	for _, want := range []string{
		`data-evo-available="true"`,
		`id="btn-evo-overlay"`,
		`aria-pressed="false"`,
		`id="l2-evo-edges"`,
		`id="l2-evo-badges"`,
		`--color-evo:`,
		`"available":true`,
		`"moduleA":"MOD-01"`,
		`"moduleB":"MOD-02"`,
		`"coChanges":4`,
		`"implicit":true`,
		`"crossOwner":true`,
		`"hotspot":true`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("演进叠加预览页缺少 %q", want)
		}
	}
	if strings.Contains(html, `id="btn-evo-overlay" aria-pressed="false" disabled`) {
		t.Fatal("有效 git 仓库且样本充足时叠加开关不应禁用")
	}
	if strings.Contains(html, "http://") || strings.Contains(html, "https://") {
		t.Fatal("离线评审页不应含外部网络链接")
	}
}

func TestEvolutionOverlay_AC_073_4_B1(t *testing.T) {
	bin := buildHarnessBin(t)

	// 1. 非 git 仓库：演进叠加开关置为禁用并给出原因提示，架构拓扑正常渲染
	nonGit := writeRepo(t, map[string]string{
		"docs/PRD.md": "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构总览：nongit\n- Status: Draft\n\n" +
			"### MOD-01 alpha\n- Status: Active\n- Paths: internal/a/**\n- Public: internal/a/a.go\n- Depends: MOD-02\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n\n" +
			"### MOD-02 beta\n- Status: Active\n- Paths: internal/b/**\n- Public: internal/b/b.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
	})
	raw1, err := os.ReadFile(strings.TrimSpace(runCLI(t, bin, nonGit, "preview", "docs/architecture/overview.md")))
	if err != nil {
		t.Fatal(err)
	}
	h1 := string(raw1)
	for _, want := range []string{
		`data-evo-available="false"`,
		`id="btn-evo-overlay" aria-pressed="false" disabled`,
		`id="evo-reason"`,
		"不是 git 仓库",
		`id="l2-svg-root"`,
		`data-node-id="MOD-01"`,
		`data-node-id="MOD-02"`,
	} {
		if !strings.Contains(h1, want) {
			t.Errorf("非 git 评审页缺少 %q", want)
		}
	}

	// 2. git 仓库但样本不足：同样禁用并提示样本不足原因
	lowGit := writeRepo(t, map[string]string{
		"harness.json": `{"languages":["go"],"sourcePaths":["internal/**"],"evolution":{"minSamples":10}}`,
		"docs/PRD.md":  "# PRD\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n",
		"docs/architecture/overview.md": "# 架构总览：lowgit\n- Status: Draft\n\n" +
			"### MOD-01 alpha\n- Status: Active\n- Paths: internal/a/**\n- Public: internal/a/a.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n",
		"internal/a/a.go": "package a\n",
	})
	runGitEvo(t, lowGit, "alice", "init", "-q", "-b", "main")
	runGitEvo(t, lowGit, "alice", "add", "-A")
	runGitEvo(t, lowGit, "alice", "commit", "-q", "-m", "feat: init\n\nTask: T-001")

	raw2, err := os.ReadFile(strings.TrimSpace(runCLI(t, bin, lowGit, "preview", "docs/architecture/overview.md")))
	if err != nil {
		t.Fatal(err)
	}
	h2 := string(raw2)
	for _, want := range []string{
		`data-evo-available="false"`,
		`id="btn-evo-overlay" aria-pressed="false" disabled`,
		"样本不足",
		`id="l2-svg-root"`,
		`data-node-id="MOD-01"`,
	} {
		if !strings.Contains(h2, want) {
			t.Errorf("样本不足评审页缺少 %q", want)
		}
	}
}
