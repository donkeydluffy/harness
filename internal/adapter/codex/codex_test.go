package codex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/gate"
)

func decode(t *testing.T, event string, in map[string]any) gate.Request {
	t.Helper()
	b, _ := json.Marshal(in)
	req, err := Adapter{}.Decode(event, b)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

const patch = `*** Begin Patch
*** Add File: internal/a/new.go
+package a
+
+var X = 1
*** Update File: internal/a/old.go
*** Move to: internal/b/moved.go
@@ func F() {
-	return
+	panic("x")
*** Delete File: docs/gone.md
*** End Patch
`

func TestDecodeApplyPatch_IF_019(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "harness.json"), []byte("{}"), 0o644)
	req := decode(t, "PreToolUse", map[string]any{"session_id": "s1", "cwd": dir, "tool_name": "apply_patch",
		"tool_input": map[string]any{"command": patch}})
	want := []string{"internal/a/new.go", "internal/a/old.go", "internal/b/moved.go", "docs/gone.md"}
	if req.Kind != gate.Write || req.Root != dir || req.SessionID != "s1" || !reflect.DeepEqual(req.Paths, want) {
		t.Fatalf("%+v", req)
	}
	if req.Content != "package a\n\nvar X = 1\n\tpanic(\"x\")" {
		t.Fatalf("内容应为新增行：%q", req.Content)
	}
	post := decode(t, "PostToolUse", map[string]any{"cwd": dir, "tool_name": "apply_patch", "tool_input": map[string]any{"command": patch}})
	if post.Kind != gate.PostWrite || len(post.Paths) != 4 || post.Command != "" || post.SessionID != "default" {
		t.Fatalf("post: %+v", post)
	}
}

func TestDecodeEvents_IF_019(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		event, tool string
		kind        gate.Kind
	}{
		{"SessionStart", "", gate.SessionStart},
		{"Stop", "", gate.Stop},
		{"PreToolUse", "Bash", gate.Command},
		{"PostToolUse", "Bash", gate.PostWrite},
		{"PreToolUse", "mcp__fs__read", gate.Read},
	}
	for _, c := range cases {
		req := decode(t, c.event, map[string]any{"cwd": dir, "tool_name": c.tool, "tool_input": map[string]any{"command": "ls"}})
		if req.Kind != c.kind {
			t.Errorf("%s %s: %+v", c.event, c.tool, req)
		}
		if c.tool == "Bash" && req.Command != "ls" {
			t.Errorf("Bash 命令：%+v", req)
		}
	}
	for _, bad := range []struct{ event, in string }{
		{"PreToolUse", "{"},
		{"PreToolUse", `{"tool_name":"apply_patch","tool_input":{"command":"*** Begin Patch\n*** End Patch\n"}}`},
		{"PreToolUse", `{"tool_name":"Bash","tool_input":{}}`},
		{"Unknown", `{}`},
	} {
		if _, err := (Adapter{}).Decode(bad.event, []byte(bad.in)); err == nil {
			t.Errorf("应拒绝 %s %s", bad.event, bad.in)
		}
	}
}

func TestEncode_IF_019(t *testing.T) {
	a := Adapter{}
	out, code := a.Encode("PreToolUse", gate.Decision{Rule: "gate.write", Reason: "不在范围内"})
	if code != 0 || !strings.Contains(string(out), `"permissionDecision":"deny"`) || !strings.Contains(string(out), "[gate.write] 不在范围内") {
		t.Fatalf("拒绝：%d %s", code, out)
	}
	if out, _ := a.Encode("Stop", gate.Decision{Reason: "检查失败"}); !strings.Contains(string(out), `"decision":"block"`) {
		t.Fatalf("Stop：%s", out)
	}
	if out, _ := a.Encode("SessionStart", gate.Decision{Allow: true, Feedback: "批准状态"}); !strings.Contains(string(out), `"additionalContext":"批准状态"`) {
		t.Fatalf("SessionStart：%s", out)
	}
	if out, _ := a.Encode("PreToolUse", gate.Decision{Allow: true}); out != nil {
		t.Fatalf("放行不输出：%s", out)
	}
}

func TestHookConfig_IF_019(t *testing.T) {
	a := Adapter{}
	p, c := a.HookConfig("harness")
	var cfg struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct{ Type, Command string }
		}
	}
	if err := json.Unmarshal(c, &cfg); err != nil || p != ".codex/hooks.json" || a.SkillDir() != ".agents/skills" || a.Name() != "codex" {
		t.Fatalf("%s %s %v", p, c, err)
	}
	for _, e := range []string{"SessionStart", "PreToolUse", "PostToolUse", "Stop"} {
		g := cfg.Hooks[e]
		if len(g) != 1 || !strings.HasSuffix(g[0].Hooks[0].Command, "exec harness gate codex "+e) {
			t.Fatalf("%s: %+v", e, g)
		}
	}
	if !strings.Contains(cfg.Hooks["PreToolUse"][0].Matcher, "apply_patch") || !strings.Contains(cfg.Hooks["PreToolUse"][0].Hooks[0].Command, `"permissionDecision":"deny"`) {
		t.Fatalf("PreToolUse: %+v", cfg.Hooks["PreToolUse"])
	}
}
