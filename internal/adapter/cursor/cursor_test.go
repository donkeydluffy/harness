package cursor

import (
	"encoding/json"
	"os"
	"path/filepath"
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

func TestDecode_IF_019(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "harness.json"), []byte("{}"), 0o644)
	base := func(extra map[string]any) map[string]any {
		m := map[string]any{"conversation_id": "c1", "workspace_roots": []string{dir}}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	cases := []struct {
		event  string
		in     map[string]any
		kind   gate.Kind
		paths  []string
		cmd    string
		verify bool
	}{
		{"sessionStart", base(nil), gate.SessionStart, nil, "", false},
		{"stop", base(map[string]any{"status": "completed"}), gate.Stop, nil, "", false},
		{"beforeShellExecution", base(map[string]any{"command": "ls", "cwd": dir}), gate.Command, nil, "ls", false},
		{"afterShellExecution", base(map[string]any{"command": "ls"}), gate.PostWrite, nil, "ls", false},
		{"beforeReadFile", base(map[string]any{"file_path": filepath.Join(dir, ".env")}), gate.Read, []string{".env"}, "", false},
		{"preToolUse", base(map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, "src/a.go"), "content": "x"}}), gate.Write, []string{"src/a.go"}, "", false},
		{"preToolUse", base(map[string]any{"tool_name": "Delete", "tool_input": map[string]any{"path": "src/b.go"}}), gate.Write, []string{"src/b.go"}, "", false},
		{"preToolUse", base(map[string]any{"tool_name": "Write", "tool_input": map[string]any{"unknown": "x"}}), gate.Write, nil, "", true},
		{"preToolUse", base(map[string]any{"tool_name": "Grep"}), gate.Read, nil, "", false},
		{"afterFileEdit", base(map[string]any{"file_path": filepath.Join(dir, "src/a.go")}), gate.PostWrite, []string{"src/a.go"}, "", true},
	}
	for _, c := range cases {
		req := decode(t, c.event, c.in)
		if req.Kind != c.kind || req.Root != dir || req.SessionID != "c1" || req.Command != c.cmd || req.Verify != c.verify ||
			strings.Join(req.Paths, ",") != strings.Join(c.paths, ",") {
			t.Errorf("%s %v: %+v", c.event, c.in, req)
		}
	}
	for _, bad := range []struct{ event, in string }{
		{"preToolUse", "{"},
		{"beforeShellExecution", `{}`},
		{"beforeReadFile", `{}`},
		{"Unknown", `{}`},
	} {
		if _, err := (Adapter{}).Decode(bad.event, []byte(bad.in)); err == nil {
			t.Errorf("应拒绝 %s %s", bad.event, bad.in)
		}
	}
}

func TestEncode_IF_019(t *testing.T) {
	a := Adapter{}
	enc := func(event string, d gate.Decision) map[string]any {
		out, code := a.Encode(event, d)
		var m map[string]any
		if err := json.Unmarshal(out, &m); err != nil || code != 0 {
			t.Fatalf("%s: %d %s %v", event, code, out, err)
		}
		return m
	}
	if m := enc("preToolUse", gate.Decision{Rule: "gate.write", Reason: "不在范围内"}); m["permission"] != "deny" || m["agent_message"] != "[gate.write] 不在范围内" {
		t.Fatalf("拒绝：%v", m)
	}
	if m := enc("beforeShellExecution", gate.Decision{Allow: true}); m["permission"] != "allow" {
		t.Fatalf("放行须输出 permission，failClosed 下没有输出即阻断：%v", m)
	}
	if m := enc("stop", gate.Decision{Reason: "检查失败"}); m["followup_message"] != "检查失败" {
		t.Fatalf("stop：%v", m)
	}
	if m := enc("sessionStart", gate.Decision{Allow: true, Feedback: "批准状态"}); m["additional_context"] != "批准状态" {
		t.Fatalf("sessionStart：%v", m)
	}
	if m := enc("stop", gate.Decision{Allow: true}); len(m) != 0 {
		t.Fatalf("放行结束：%v", m)
	}
}

func TestHookConfig_IF_019(t *testing.T) {
	a := Adapter{}
	p, c := a.HookConfig("harness")
	var cfg struct {
		Version int
		Hooks   map[string][]struct {
			Command    string
			Matcher    string
			FailClosed bool
		}
	}
	if err := json.Unmarshal(c, &cfg); err != nil || p != ".cursor/hooks.json" || cfg.Version != 1 || a.SkillDir() != ".agents/skills" || a.Name() != "cursor" {
		t.Fatalf("%s %s %v", p, c, err)
	}
	for _, e := range []string{"sessionStart", "preToolUse", "beforeReadFile", "beforeShellExecution", "afterShellExecution", "afterFileEdit", "stop"} {
		h := cfg.Hooks[e]
		if len(h) != 1 || !strings.HasSuffix(h[0].Command, "exec harness gate cursor "+e) || h[0].FailClosed != isPermission(e) {
			t.Errorf("%s: %+v", e, h)
		}
	}
	if pre := cfg.Hooks["preToolUse"][0]; pre.Matcher != "Write|Delete" || !strings.Contains(pre.Command, `"permission":"deny"`) {
		t.Fatalf("preToolUse: %+v", pre)
	}
}
