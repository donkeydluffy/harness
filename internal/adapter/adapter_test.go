package adapter

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

func TestHookMerger_IF_093(t *testing.T) {
	// 1. 全部内置适配器均实现 HookMerger，且空白输入合并结果与 HookConfig 逐字节一致
	for _, name := range []string{"claudecode", "codex", "agy"} {
		a, ok := Get(name)
		if !ok {
			t.Fatalf("missing adapter %s", name)
		}
		if _, ok := a.(HookMerger); !ok {
			t.Fatalf("adapter %s must implement HookMerger", name)
		}
		_, want := a.HookConfig("harness")
		for _, empty := range [][]byte{nil, []byte("  "), []byte("{}")} {
			got, owned, err := MergeHookConfig(a, empty, "", nil)
			if err != nil {
				t.Fatalf("%s empty merge failed: %v", name, err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("%s empty merge mismatch:\ngot:\n%s\nwant:\n%s", name, got, want)
			}
			if len(owned) < 4 {
				t.Fatalf("%s expected owned hooks, got %v", name, owned)
			}
			if issues := VerifyHookConfig(a, got, ""); len(issues) != 0 {
				t.Fatalf("%s verify fresh failed: %+v", name, issues)
			}
		}
	}

	// 2. claudecode：保留用户顶层字段（permissions/env/model/mcpServers）与同事件用户 hook 顺序，原地更新 + 清理废弃事件
	cc, _ := Get("claudecode")
	ccExisting := `{
  "permissions": {"allow": ["Bash(npm test:*)"]},
  "env": {"FOO": "bar"},
  "model": "claude-sonnet",
  "hooks": {
    "PreToolUse": [
      {"matcher": "Write", "hooks": [{"type": "command", "command": "echo user-before"}]},
      {"matcher": "OldMatcher", "hooks": [{"type": "command", "command": "echo mixed-user"}, {"type": "command", "command": "exec harness gate claudecode PreToolUse"}]},
      {"matcher": "Bash", "hooks": [{"type": "command", "command": "exec harness gate claudecode PreToolUse"}]},
      {"matcher": "Read", "hooks": [{"type": "command", "command": "echo user-after"}]}
    ],
    "DeprecatedPure": [
      {"hooks": [{"type": "command", "command": "exec harness gate claudecode DeprecatedPure"}]}
    ],
    "DeprecatedMixed": [
      {"hooks": [{"type": "command", "command": "echo keep-me"}, {"type": "command", "command": "exec harness gate claudecode DeprecatedMixed"}]}
    ]
  }
}`
	mergedCC, ownedCC, err := MergeHookConfig(cc, []byte(ccExisting), "harness", []string{
		"claudecode:DeprecatedPure", "claudecode:DeprecatedMixed", "claudecode:PreToolUse",
	})
	if err != nil {
		t.Fatalf("claudecode merge failed: %v", err)
	}
	if len(ownedCC) != 5 {
		t.Fatalf("expected 5 owned hooks for claudecode, got %v", ownedCC)
	}
	if issues := VerifyHookConfig(cc, mergedCC, "harness"); len(issues) != 0 {
		t.Fatalf("verify merged claudecode failed: %+v", issues)
	}
	var doc map[string]any
	if err := json.Unmarshal(mergedCC, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["model"] != "claude-sonnet" || doc["permissions"] == nil || doc["env"] == nil {
		t.Fatalf("user top-level keys lost: %s", mergedCC)
	}
	hooksObj := doc["hooks"].(map[string]any)
	if _, exists := hooksObj["DeprecatedPure"]; exists {
		t.Fatalf("DeprecatedPure should be removed cleanly")
	}
	if !strings.Contains(string(mergedCC), "echo keep-me") || strings.Contains(string(mergedCC), "DeprecatedMixed") && strings.Contains(string(mergedCC), "gate claudecode DeprecatedMixed") {
		t.Fatalf("DeprecatedMixed should keep user hook and drop harness hook:\n%s", mergedCC)
	}
	sCC := string(mergedCC)
	if idx1, idx2, idx3 := strings.Index(sCC, "echo user-before"), strings.Index(sCC, "echo mixed-user"), strings.Index(sCC, "echo user-after"); !(idx1 >= 0 && idx1 < idx2 && idx2 < idx3) {
		t.Fatalf("user hooks order not preserved:\n%s", sCC)
	}

	// 3. agy：保留其他顶层具名 hook 及同事件用户 flat/grouped hook
	ag, _ := Get("agy")
	agExisting := `{
  "other-plugin": {"Stop": [{"type": "command", "command": "echo other"}]},
  "harness": {
    "SessionStart": [
      {"type": "command", "command": "echo custom-start"},
      {"type": "command", "command": "exec /opt/harness gate agy SessionStart"}
    ],
    "OldAgy": [{"type": "command", "command": "exec harness gate agy OldAgy"}]
  }
}`
	mergedAG, _, err := MergeHookConfig(ag, []byte(agExisting), "/opt/harness", []string{"agy:OldAgy", "agy:SessionStart"})
	if err != nil {
		t.Fatalf("agy merge failed: %v", err)
	}
	if !strings.Contains(string(mergedAG), `"other-plugin"`) || !strings.Contains(string(mergedAG), "echo custom-start") || strings.Contains(string(mergedAG), "OldAgy") {
		t.Fatalf("unexpected agy merged output:\n%s", mergedAG)
	}
	if issues := VerifyHookConfig(ag, mergedAG, "/opt/harness"); len(issues) != 0 {
		t.Fatalf("verify merged agy failed: %+v", issues)
	}

	// 4. VerifyHookConfig 精确拦截缺失/降级/损坏 JSON
	tampered := strings.Replace(string(mergedCC), "harness gate claudecode Stop", "true", 1)
	if issues := VerifyHookConfig(cc, []byte(tampered), "harness"); len(issues) != 1 || issues[0].Event != "Stop" {
		t.Fatalf("expected Stop issue on tampered command, got %+v", issues)
	}
	tamperedMatcher := strings.Replace(string(mergedAG), "read_file", "only_read", 1)
	if issues := VerifyHookConfig(ag, []byte(tamperedMatcher), "/opt/harness"); len(issues) == 0 || issues[0].Event != "PreToolUse" {
		t.Fatalf("expected PreToolUse issue on weakened matcher, got %+v", issues)
	}
	for _, bad := range []string{"", "{bad", `{"hooks": {}}` + " extra", `[]`, `{"hooks": "not-obj"}`, `{"hooks": {"Stop": "not-arr"}}`} {
		if bad != "" {
			if _, _, err := MergeHookConfig(cc, []byte(bad), "harness", nil); err == nil {
				t.Errorf("expected merge error on invalid input %q", bad)
			}
		}
		if issues := VerifyHookConfig(cc, []byte(bad), "harness"); len(issues) == 0 {
			t.Errorf("expected verify issue on invalid input %q", bad)
		}
	}

	// 5. 未实现 HookMerger 的自定义适配器安全回退
	fb := fakeAgent{}
	outFB, ownedFB, err := MergeHookConfig(fb, []byte("{}"), "harness", nil)
	if err != nil || string(outFB) != "harness hook fake" || ownedFB != nil {
		t.Fatalf("fallback merge unexpected: %q %v %v", outFB, ownedFB, err)
	}
	if issues := VerifyHookConfig(fb, outFB, "harness"); len(issues) != 0 {
		t.Fatalf("fallback verify exact should pass: %+v", issues)
	}
	if issues := VerifyHookConfig(fb, []byte("drift"), "harness"); len(issues) == 0 {
		t.Fatalf("fallback verify drift should fail")
	}
}

func TestCommandEvents_IF_019(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a"), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, host := range []string{"claudecode", "codex", "agy"} {
		t.Run(host, func(t *testing.T) {
			a, ok := Get(host)
			if !ok {
				t.Fatal(host)
			}
			decode := func(event, id, cwd string) gate.Request {
				cmd := "  pwd  "
				var input any = map[string]any{"session_id": "s", "tool_name": "Bash", "tool_use_id": id, "cwd": cwd, "tool_input": map[string]string{"command": cmd}}
				if host == "agy" {
					input = map[string]any{"conversationId": "s", "workspacePaths": []string{root}, "toolCall": map[string]any{"id": id, "name": "run_command", "args": map[string]string{"CommandLine": cmd, "Cwd": cwd}}}
				}
				b, _ := json.Marshal(input)
				r, err := a.Decode(event, b)
				if err != nil || r.CallID != id || r.Command != cmd || r.Cwd != cwd || r.SessionID != "s" {
					t.Fatalf("%s: %+v %v", event, r, err)
				}
				return r
			}
			decode("PreToolUse", "id", "")
			for _, id := range []string{"first", "second"} {
				r := decode("PreToolUse", id, root)
				if r.Kind != gate.Command {
					t.Fatal(r)
				}
				if err := gate.BeforeCommand(root, r); err != nil {
					t.Fatal(err)
				}
			}
			for _, id := range []string{"second", "second", "first"} {
				event := "PostToolUse"
				if id == "second" {
					event = "PostToolUseFailure"
				}
				r := decode(event, id, root)
				if r.Kind != gate.PostWrite {
					t.Fatal(r)
				}
				if _, err := gate.AfterCommand(root, r, func(string) bool { return false }); err != nil {
					t.Fatal(err)
				}
				if _, ok := gate.Running(root); ok != (id != "first") {
					t.Fatal(id)
				}
			}
		})
	}
}
