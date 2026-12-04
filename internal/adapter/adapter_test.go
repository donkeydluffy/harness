package adapter

import (
	"testing"

	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type fakeAgent struct{}

func (fakeAgent) Name() string { return "fake" }
func (fakeAgent) Decode(event string, stdin []byte) (gate.Request, error) {
	return gate.Request{Kind: gate.Write, Paths: []string{string(stdin)}}, nil
}
func (fakeAgent) Encode(event string, d gate.Decision) ([]byte, int) {
	if d.Allow {
		return nil, 0
	}
	return []byte(d.Reason), 2
}
func (fakeAgent) HookConfig(binary string) (string, []byte) {
	return ".fake/hooks", []byte(binary + " hook fake")
}
func (fakeAgent) SkillDir() string { return ".agents/skills" }

// 演示 EXT-02：新增一种代理只需实现 Adapter 并在 registry.go 登记一行。
func TestExample_EXT_02(t *testing.T) {
	Register(fakeAgent{})
	a, ok := Get("fake")
	if !ok {
		t.Fatal("未注册")
	}
	req, _ := a.Decode("pre", []byte("src/a.go"))
	if req.Paths[0] != "src/a.go" {
		t.Fatalf("%+v", req)
	}
	if out, code := a.Encode("pre", gate.Decision{Reason: "no"}); code != 2 || string(out) != "no" {
		t.Fatal("encode")
	}
	if _, ok := Get("claudecode"); !ok || len(Names()) < 2 {
		t.Fatalf("内置适配器：%v", Names())
	}
	// 注册时登记代理文件（IF-052）。
	files := map[string]workspace.AgentFiles{}
	for _, f := range workspace.Agents() {
		files[f.Name] = f
	}
	if f := files["fake"]; f.HookConfig != ".fake/hooks" || f.SkillDir != ".agents/skills" {
		t.Fatalf("fake 的代理文件：%+v", f)
	}
	if f := files["claudecode"]; f.HookConfig != ".claude/settings.json" || f.SkillDir != ".claude/skills" {
		t.Fatalf("claudecode 的代理文件：%+v", f)
	}
}
