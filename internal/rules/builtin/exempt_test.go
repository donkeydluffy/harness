package builtin

import (
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/vcs"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// 生成文件豁免取全部已登记代理的 hook 配置与 skill 目录（ADR-027、ADR-056）。
func TestExemptFile_AgentFiles_IF_052(t *testing.T) {
	workspace.RegisterAgent(workspace.AgentFiles{Name: "exempttest", HookConfig: ".exempttest/hooks.json", SkillDir: ".exempttest/skills"})
	for p, want := range map[string]bool{
		".exempttest/hooks.json":        true,
		".exempttest/skills/x/SKILL.md": true,
		".exempttest/skillsx/a.md":      false,
		"harness.lock":                  true,
		workspace.ManifestFile:          true,
		".harness/.gitignore":           true,
		"docs/PRD.md":                   true,
		"internal/a.go":                 false,
	} {
		if got := exemptFile(p); got != want {
			t.Errorf("exemptFile(%s) = %v", p, got)
		}
	}
}

func TestCommit01_UpgradeTrailer(t *testing.T) {
	workspace.RegisterAgent(workspace.AgentFiles{Name: "upgtest", HookConfig: ".upgtest/hooks.json", SkillDir: ".upgtest/skills"})
	okCS := changeSet{
		Name:   "c1",
		Commit: &vcs.Commit{Hash: "c1", Trailers: map[string][]string{"Upgrade": {"0.25.0"}}},
		Files: []vcs.FileChange{
			{Path: workspace.ManifestFile},
			{Path: "harness.lock"},
			{Path: workspace.LockTextsFile},
			{Path: ".harness/.gitignore"},
			{Path: ".github/workflows/harness.yml"},
			{Path: "docs/agents/claudecode.md"},
			{Path: ".upgtest/hooks.json"},
			{Path: ".upgtest/skills/plan/SKILL.md"},
		},
	}
	if vs := upgradeTrailer(okCS, "0.25.0"); len(vs) != 0 {
		t.Fatalf("valid upgrade commit should pass: %+v", vs)
	}
	for _, badFile := range []string{"internal/core/core.go", "docs/PRD.md", "harness.json"} {
		badCS := changeSet{
			Name:   "c2",
			Commit: &vcs.Commit{Hash: "c2", Trailers: map[string][]string{"Upgrade": {"0.25.0"}}},
			Files:  []vcs.FileChange{{Path: workspace.ManifestFile}, {Path: badFile}},
		}
		if vs := upgradeTrailer(badCS, "0.25.0"); len(vs) != 1 || !strings.Contains(vs[0].Msg, badFile) {
			t.Fatalf("upgrade commit touching %s should fail, got %+v", badFile, vs)
		}
	}
}
