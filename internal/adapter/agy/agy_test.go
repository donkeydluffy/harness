package agy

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

func TestDecodeWriteAndEdit_IF_019(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "harness.json"), []byte("{}"), 0o644)
	sub := filepath.Join(dir, "internal", "a")
	os.MkdirAll(sub, 0o755)
	target := filepath.Join(sub, "f.go")
	os.WriteFile(target, []byte("a foo b foo\n"), 0o644)

	// write_file 覆盖与追加
	req := decode(t, "PreToolUse", map[string]any{
		"conversationId": "c1", "cwd": sub,
		"toolCall": map[string]any{"name": "write_file", "args": map[string]any{"Path": "f.go", "Content": "new\n"}},
	})
	if req.Kind != gate.Write || req.Root != dir || req.SessionID != "c1" || !reflect.DeepEqual(req.Paths, []string{"internal/a/f.go"}) || req.Content != "new\n" {
		t.Fatalf("write_file: %+v", req)
	}
	app := decode(t, "PreToolUse", map[string]any{
		"workspacePaths": []string{dir},
		"toolCall":       map[string]any{"name": "write_file", "args": map[string]any{"Path": target, "Content": "end\n", "Append": true}},
	})
	if app.SessionID != "default" || app.Content != "a foo b foo\nend\n" {
		t.Fatalf("append: %+v", app)
	}

	// edit_file（单次替换与多处 Edits）
	ed := decode(t, "PreToolUse", map[string]any{
		"cwd": dir, "toolCall": map[string]any{"name": "edit_file", "args": map[string]any{"Path": target, "Target": "foo", "Replacement": "bar"}},
	})
	if ed.Content != "a bar b bar\n" {
		t.Fatalf("edit_file: %q", ed.Content)
	}
	multi := decode(t, "PreToolUse", map[string]any{
		"cwd": dir, "toolCall": map[string]any{"name": "edit_file", "args": map[string]any{
			"Path":  target,
			"Edits": []map[string]any{{"Target": "a ", "Replacement": "A "}, {"Target": "foo", "Replacement": "baz"}},
		}},
	})
	if multi.Content != "A baz b baz\n" {
		t.Fatalf("edit_file Edits: %q", multi.Content)
	}

	// 旧版 / IDE 工具：write_to_file、replace_file_content、multi_replace_file_content
	wt := decode(t, "PreToolUse", map[string]any{
		"cwd": dir, "toolCall": map[string]any{"name": "write_to_file", "args": map[string]any{"TargetFile": target, "CodeContent": "legacy"}},
	})
	if wt.Content != "legacy" {
		t.Fatalf("write_to_file: %+v", wt)
	}
	rep := decode(t, "PreToolUse", map[string]any{
		"cwd": dir, "toolCall": map[string]any{"name": "replace_file_content", "args": map[string]any{
			"TargetFile": target, "TargetContent": "foo", "ReplacementContent": "X", "AllowMultiple": false,
		}},
	})
	if rep.Content != "a X b foo\n" {
		t.Fatalf("replace_file_content: %q", rep.Content)
	}
	mrep := decode(t, "PreToolUse", map[string]any{
		"cwd": dir, "toolCall": map[string]any{"name": "multi_replace_file_content", "args": map[string]any{
			"TargetFile":        filepath.Join(dir, "missing.go"),
			"ReplacementChunks": []map[string]any{{"TargetContent": "x", "ReplacementContent": "line1"}, {"TargetContent": "y", "ReplacementContent": "line2"}},
		}},
	})
	if mrep.Content != "line1\nline2" {
		t.Fatalf("missing fallback: %q", mrep.Content)
	}
}

func TestDecodeEvents_IF_019(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		event, tool string
		args        map[string]any
		kind        gate.Kind
	}{
		{"SessionStart", "", nil, gate.SessionStart},
		{"Stop", "", nil, gate.Stop},
		{"PreToolUse", "run_command", map[string]any{"CommandLine": "go test"}, gate.Command},
		{"PostToolUse", "run_command", map[string]any{"CommandLine": "go test"}, gate.PostWrite},
		{"PreToolUse", "read_file", map[string]any{"Path": "a.go"}, gate.Read},
		{"PreToolUse", "view_file", map[string]any{"AbsolutePath": filepath.Join(dir, "b.go")}, gate.Read},
		{"PostToolUse", "write_file", map[string]any{"Path": "a.go", "Content": "x"}, gate.PostWrite},
		{"PreToolUse", "search_web", map[string]any{}, gate.Read},
	}
	for _, c := range cases {
		req := decode(t, c.event, map[string]any{"cwd": dir, "toolCall": map[string]any{"name": c.tool, "args": c.args}})
		if req.Kind != c.kind {
			t.Errorf("%s %s: %+v", c.event, c.tool, req)
		}
		if c.tool == "run_command" && req.Command != "go test" {
			t.Errorf("command: %+v", req)
		}
	}
	for _, bad := range []struct{ event, in string }{
		{"PreToolUse", "{"},
		{"PreToolUse", `{"toolCall":{"name":"run_command","args":{}}}`},
		{"PreToolUse", `{"toolCall":{"name":"edit_file","args":{}}}`},
		{"Unknown", `{}`},
	} {
		if _, err := (Adapter{}).Decode(bad.event, []byte(bad.in)); err == nil {
			t.Errorf("应拒绝 %s %s", bad.event, bad.in)
		}
	}
}

func TestEncode_IF_019(t *testing.T) {
	a := Adapter{}
	if out, code := a.Encode("PreToolUse", gate.Decision{Allow: true}); code != 0 || string(out) != "{\"decision\":\"allow\"}\n" {
		t.Fatalf("PreToolUse allow: %d %q", code, out)
	}
	if out, code := a.Encode("PreToolUse", gate.Decision{Rule: "gate.write", Reason: "不在范围内"}); code != 0 ||
		!strings.Contains(string(out), `"decision":"deny"`) || !strings.Contains(string(out), "[gate.write] 不在范围内") {
		t.Fatalf("PreToolUse deny: %d %q", code, out)
	}
	if out, code := a.Encode("SessionStart", gate.Decision{Allow: true, Feedback: "批准状态"}); code != 0 ||
		!strings.Contains(string(out), `"injectSteps":[{"systemMessage":{"systemMessage":"批准状态"}}]`) {
		t.Fatalf("SessionStart: %d %q", code, out)
	}
	if out, code := a.Encode("PostToolUse", gate.Decision{Allow: true}); code != 0 || string(out) != "{}\n" {
		t.Fatalf("PostToolUse empty: %d %q", code, out)
	}
	if out, code := a.Encode("PostToolUse", gate.Decision{Allow: true, Feedback: "已恢复"}); code != 0 ||
		string(out) != "{\"overwriteResult\":\"已恢复\"}\n" {
		t.Fatalf("PostToolUse feedback: %d %q", code, out)
	}
	if out, code := a.Encode("PostToolUse", gate.Decision{Rule: "gate.error", Reason: "失败"}); code != 0 ||
		!strings.Contains(string(out), `"overwriteResult":"[gate.error] 失败"`) {
		t.Fatalf("PostToolUse deny: %d %q", code, out)
	}
	if out, code := a.Encode("Stop", gate.Decision{Rule: "gate.stop", Reason: "检查失败"}); code != 0 ||
		!strings.Contains(string(out), `"decision":"continue"`) || !strings.Contains(string(out), "[gate.stop] 检查失败") {
		t.Fatalf("Stop block: %d %q", code, out)
	}
	if out, code := a.Encode("Stop", gate.Decision{Allow: true}); code != 0 || string(out) != "{}\n" {
		t.Fatalf("Stop allow: %d %q", code, out)
	}
	if out, code := a.Encode("Other", gate.Decision{Reason: "错"}); code != 0 || !strings.Contains(string(out), `"decision":"deny"`) {
		t.Fatalf("default deny: %d %q", code, out)
	}
}

func TestHookConfig_IF_019(t *testing.T) {
	a := Adapter{}
	p, c := a.HookConfig("harness")
	var cfg struct {
		Harness struct {
			SessionStart []struct{ Type, Command string } `json:"SessionStart"`
			PreToolUse   []struct {
				Matcher string
				Hooks   []struct{ Type, Command string }
			} `json:"PreToolUse"`
			PostToolUse []struct {
				Matcher string
				Hooks   []struct{ Type, Command string }
			} `json:"PostToolUse"`
			Stop []struct{ Type, Command string } `json:"Stop"`
		} `json:"harness"`
	}
	if err := json.Unmarshal(c, &cfg); err != nil || p != ".agents/hooks.json" || a.SkillDir() != ".agents/skills" || a.Name() != "agy" {
		t.Fatalf("%s %s %v", p, c, err)
	}
	if len(cfg.Harness.SessionStart) != 1 || !strings.HasSuffix(cfg.Harness.SessionStart[0].Command, "exec harness gate agy SessionStart") {
		t.Fatalf("SessionStart: %+v", cfg.Harness.SessionStart)
	}
	if len(cfg.Harness.Stop) != 1 || !strings.HasSuffix(cfg.Harness.Stop[0].Command, "exec harness gate agy Stop") {
		t.Fatalf("Stop: %+v", cfg.Harness.Stop)
	}
	pre := cfg.Harness.PreToolUse[0]
	for _, tool := range []string{"read_file", "view_file", "write_file", "write_to_file", "edit_file", "replace_file_content", "multi_replace_file_content", "run_command"} {
		if !strings.Contains(pre.Matcher, tool) {
			t.Errorf("PreToolUse matcher 缺少 %s", tool)
		}
	}
	if !strings.Contains(pre.Hooks[0].Command, `"decision":"deny"`) || !strings.HasSuffix(pre.Hooks[0].Command, "exec harness gate agy PreToolUse") {
		t.Fatalf("PreToolUse command: %s", pre.Hooks[0].Command)
	}
	post := cfg.Harness.PostToolUse[0]
	if !strings.Contains(post.Matcher, "run_command") || !strings.HasSuffix(post.Hooks[0].Command, "exec harness gate agy PostToolUse") {
		t.Fatalf("PostToolUse: %+v", post)
	}
}
