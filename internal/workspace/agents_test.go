package workspace

import "testing"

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
