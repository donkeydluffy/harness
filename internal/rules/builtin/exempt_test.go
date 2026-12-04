package builtin

import (
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// 生成文件豁免取全部已登记代理的 hook 配置与 skill 目录（ADR-027）。
func TestExemptFile_AgentFiles_IF_052(t *testing.T) {
	workspace.RegisterAgent(workspace.AgentFiles{Name: "exempttest", HookConfig: ".exempttest/hooks.json", SkillDir: ".exempttest/skills"})
	for p, want := range map[string]bool{
		".exempttest/hooks.json":        true,
		".exempttest/skills/x/SKILL.md": true,
		".exempttest/skillsx/a.md":      false,
		"harness.lock":                  true,
		"docs/PRD.md":                   true,
		"internal/a.go":                 false,
	} {
		if got := exemptFile(p); got != want {
			t.Errorf("exemptFile(%s) = %v", p, got)
		}
	}
}
