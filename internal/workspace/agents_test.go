package workspace

import (
	"reflect"
	"testing"
)

func TestAgents_IF_052(t *testing.T) {
	old := agents
	t.Cleanup(func() { agents = old })
	agents = nil
	RegisterAgent(AgentFiles{Name: "zz", HookConfig: ".zz/hooks.json", SkillDir: ".agents/skills"})
	RegisterAgent(AgentFiles{Name: "aa", HookConfig: ".aa/settings.json", SkillDir: ".aa/skills"})
	got := Agents()
	if len(got) != 2 || got[0].Name != "aa" || got[1].Name != "zz" {
		t.Fatalf("agents: %+v", got)
	}
	got[0].Name = "改动"
	if Agents()[0].Name != "aa" {
		t.Fatal("Agents 返回的切片不应共享内部存储")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("重复名称应 panic")
		}
	}()
	RegisterAgent(AgentFiles{Name: "aa"})
}

func TestCheckedDocs_SkillDirs_IF_052(t *testing.T) {
	old := agents
	t.Cleanup(func() { agents = old })
	agents = nil
	RegisterAgent(AgentFiles{Name: "a", HookConfig: ".a/hooks.json", SkillDir: ".claude/skills"})
	RegisterAgent(AgentFiles{Name: "b", HookConfig: ".b/hooks.json", SkillDir: ".agents/skills"})
	RegisterAgent(AgentFiles{Name: "c", HookConfig: ".c/hooks.json", SkillDir: ".agents/skills"})
	dir := t.TempDir()
	write(t, dir, ".claude/skills/x/SKILL.md", "# x\n")
	write(t, dir, ".agents/skills/x/SKILL.md", "# x\n")
	write(t, dir, ".agents/skills/x/notes.md", "# 不是 skill\n")
	write(t, dir, ".cursor/skills/x/SKILL.md", "# 未登记的目录\n")
	s := &Snapshot{Root: dir}
	want := []string{".agents/skills/x/SKILL.md", ".claude/skills/x/SKILL.md"}
	if got := s.CheckedDocs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("checked docs: %v", got)
	}
}
