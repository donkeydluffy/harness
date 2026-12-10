package app_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func agyTool(dir, name string, args map[string]any) map[string]any {
	return map[string]any{
		"conversationId": "c1",
		"cwd":            dir,
		"toolCall":       map[string]any{"id": "tc1", "name": name, "args": args},
	}
}

func agyDeny(m map[string]any) string {
	if m["decision"] != "deny" {
		return ""
	}
	r, _ := m["reason"].(string)
	return r
}

// ---- AC-066-1 agy 适配器解码、判定与失败即阻断 ----

func TestGate_AC_066_1_N1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	m := agentHook(t, dir, "agy", "PreToolUse", agyTool(dir, "write_file", map[string]any{"Path": "internal/api/a.go", "Content": "package api\n"}))
	if m["decision"] != "allow" {
		t.Fatalf("write_file 范围内应放行并输出 decision=allow：%v", m)
	}
	m = agentHook(t, dir, "agy", "PreToolUse", agyTool(dir, "edit_file", map[string]any{"Path": "internal/api/a.go", "Target": "api", "Replacement": "api"}))
	if m["decision"] != "allow" {
		t.Fatalf("edit_file 范围内应放行并输出 decision=allow：%v", m)
	}
}

func TestGate_AC_066_1_N2(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	m := agentHook(t, dir, "agy", "PreToolUse", agyTool(dir, "replace_file_content", map[string]any{
		"TargetFile": "internal/api/a.go", "TargetContent": "api", "ReplacementContent": "api",
	}))
	if m["decision"] != "allow" {
		t.Fatalf("replace_file_content 范围内应放行并输出 decision=allow：%v", m)
	}
}

func TestGate_AC_066_1_E1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	r := agyDeny(agentHook(t, dir, "agy", "PreToolUse", agyTool(dir, "edit_file", map[string]any{
		"Path": "other/b.go", "Target": "other", "Replacement": "x",
	})))
	if !strings.Contains(r, "gate.write") || !strings.Contains(r, "internal/api/**") {
		t.Fatalf("范围外应拒绝并给出任务范围：%q", r)
	}
}

func TestGate_AC_066_1_E2(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	for _, p := range []string{"harness.lock", ".agents/hooks.json"} {
		r := agyDeny(agentHook(t, dir, "agy", "PreToolUse", agyTool(dir, "write_file", map[string]any{"Path": p, "Content": "{}\n"})))
		if !strings.Contains(r, "gate.protect") {
			t.Fatalf("修改保护文件 %s 应拒绝：%q", p, r)
		}
	}
}

func TestGate_AC_066_1_E3(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	r := agyDeny(agentHook(t, dir, "agy", "PreToolUse", agyTool(dir, "read_file", map[string]any{"Path": ".env"})))
	if !strings.Contains(r, "gate.sensitive") {
		t.Fatalf("read_file 读敏感路径应拒绝：%q", r)
	}
	r = agyDeny(agentHook(t, dir, "agy", "PreToolUse", agyTool(dir, "view_file", map[string]any{"AbsolutePath": filepath.Join(dir, ".env")})))
	if !strings.Contains(r, "gate.sensitive") {
		t.Fatalf("view_file 读敏感路径应拒绝：%q", r)
	}
}

func TestGate_AC_066_1_B1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	cmd := exec.Command(harnessBin, "gate", "agy", "PreToolUse")
	cmd.Dir, cmd.Stdin = dir, strings.NewReader("{bad-json")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("PreToolUse 输入非法时退出码应为 0：%v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil || agyDeny(m) == "" {
		t.Fatalf("输入非法应输出 decision=deny：%v %q", err, out.String())
	}
}

// ---- AC-066-2 四个门禁事件对齐 ----

func TestGate_AC_066_2_N1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	m := agentHook(t, dir, "agy", "SessionStart", map[string]any{"conversationId": "c1", "cwd": dir})
	steps, _ := m["injectSteps"].([]any)
	if len(steps) == 0 {
		t.Fatalf("SessionStart 应输出 injectSteps：%v", m)
	}
	step, _ := steps[0].(map[string]any)
	sm, _ := step["systemMessage"].(map[string]any)
	text, _ := sm["systemMessage"].(string)
	if !strings.Contains(text, "批准状态") || !strings.Contains(text, "可开工任务") {
		t.Fatalf("SessionStart systemMessage 缺少状态摘要：%q", text)
	}
}

func TestGate_AC_066_2_N2(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	writeFile(t, dir, "docs/PRD.md", gatePRD+"\n### FR-009 缺少字段\n")
	m := agentHook(t, dir, "agy", "Stop", map[string]any{"conversationId": "c1", "cwd": dir, "terminationReason": "NO_TOOL_CALL"})
	if r, _ := m["reason"].(string); m["decision"] != "continue" || !strings.Contains(r, "gate.stop") || !strings.Contains(r, "FR-009") {
		t.Fatalf("Stop 应输出 continue 并列出失败项：%v", m)
	}
}

func TestGate_AC_066_2_E1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	in := agyTool(dir, "run_command", map[string]any{"CommandLine": "sh ./script.sh"})
	if r := agyDeny(agentHook(t, dir, "agy", "PreToolUse", in)); r != "" {
		t.Fatalf("命令应放行：%s", r)
	}
	os.WriteFile(filepath.Join(dir, "other/b.go"), []byte("changed\n"), 0o644)
	m := agentHook(t, dir, "agy", "PostToolUse", in)
	if b, _ := os.ReadFile(filepath.Join(dir, "other/b.go")); string(b) != "package other\n" {
		t.Fatalf("范围外修改未恢复：%q", b)
	}
	if r, _ := m["overwriteResult"].(string); !strings.Contains(r, "other/b.go（modified）已恢复") {
		t.Fatalf("PostToolUse 应通过 overwriteResult 说明原因：%v", m)
	}
}

func TestGate_AC_066_2_B1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	in := agyTool(dir, "run_command", map[string]any{"CommandLine": "echo ok"})
	if r := agyDeny(agentHook(t, dir, "agy", "PreToolUse", in)); r != "" {
		t.Fatalf("命令应放行：%s", r)
	}
	m := agentHook(t, dir, "agy", "PostToolUse", in)
	if len(m) != 0 {
		t.Fatalf("无范围外改动时 PostToolUse 应输出 {}：%v", m)
	}
}

// ---- AC-066-3 init 生成、多代理共存与缺 harness 兜底 ----

func TestInit_AC_066_3_N1(t *testing.T) {
	dir := initAgents(t, "claudecode,codex,agy")
	for _, p := range []string{".claude/settings.json", ".codex/hooks.json", ".agents/hooks.json",
		".agents/skills/plan/SKILL.md", "docs/agents/claudecode.md", "docs/agents/codex.md", "docs/agents/agy.md"} {
		if !exists(dir, p) {
			t.Errorf("缺少 %s", p)
		}
	}
	doc := readFile(t, dir, "docs/agents/agy.md")
	for _, row := range []string{"| 会话开始 |", "| 写入前拦截 |", "| 命令执行后比对 |", "| 结束时检查 |"} {
		if !strings.Contains(doc, row) {
			t.Errorf("agy 说明缺少 %s", row)
		}
	}
	wantPass(t, checkJSON(t, dir, "cfg.02"))
}

func TestInit_AC_066_3_E1(t *testing.T) {
	dir := initAgents(t, "agy")
	writeFile(t, dir, ".agents/hooks.json", "{}\n")
	wantViolation(t, checkJSON(t, dir, "cfg.02"), "cfg.02", ".agents/hooks.json")
}

func TestGate_AC_066_3_B1(t *testing.T) {
	dir := initAgents(t, "agy")
	var cfg struct {
		Harness struct {
			PreToolUse []struct {
				Hooks []struct{ Command string }
			} `json:"PreToolUse"`
		} `json:"harness"`
	}
	if err := json.Unmarshal([]byte(readFile(t, dir, ".agents/hooks.json")), &cfg); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/sh", "-c", cfg.Harness.PreToolUse[0].Hooks[0].Command)
	cmd.Dir, cmd.Stdin = dir, strings.NewReader(`{}`)
	cmd.Env = append(os.Environ(), "PATH=/usr/bin:/bin")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("缺 harness 时 PreToolUse 退出码应为 0：%v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil || agyDeny(m) == "" || !strings.Contains(agyDeny(m), "harness 未安装") {
		t.Fatalf("缺 harness 时应输出 deny：%v %q", err, out.String())
	}
}

// ---- AC-066-4 EXT-02 开闭校验 ----

var agyExt = map[string]string{
	"internal/adapter/agy/agy.go":                      "package agy\n",
	"internal/scaffold/templates/agents/agy/README.md": "# agy\n",
	"internal/adapter/registry.go":                     "package adapter\n\n// Register(agy.Adapter{})\n",
}

const agyScope = "internal/adapter/agy/**, internal/scaffold/templates/agents/agy/**, internal/adapter/registry.go"

func TestCheck_AC_066_4_N1(t *testing.T) {
	wantPass(t, checkJSON(t, extDemoRepo(t, "EXT-02", agyScope, agyExt), "commits", "HEAD~1..HEAD", "commit.04"))
}

func TestCheck_AC_066_4_E1(t *testing.T) {
	files := map[string]string{"internal/gate/gate.go": "package gate\n\n// 为 agy 加特例\n"}
	for k, v := range agyExt {
		files[k] = v
	}
	c := checkJSON(t, extDemoRepo(t, "EXT-02", agyScope, files), "commits", "HEAD~1..HEAD", "commit.04")
	wantViolation(t, c, "commit.04", "internal/gate/gate.go")
}
