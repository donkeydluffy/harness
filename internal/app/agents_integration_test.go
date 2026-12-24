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

// agentHook 以代理 hook 的方式调用 harness gate <agent> <event>，返回标准输出解析出的 JSON。
func agentHook(t *testing.T, dir, agent, event string, in map[string]any) map[string]any {
	t.Helper()
	b, _ := json.Marshal(in)
	cmd := exec.Command(harnessBin, "gate", agent, event)
	cmd.Dir, cmd.Stdin = dir, bytes.NewReader(b)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("harness gate %s %s：%v", agent, event, err)
	}
	m := map[string]any{}
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &m); err != nil {
			t.Fatalf("输出不是 JSON：%s", out.String())
		}
	}
	return m
}

// codexPatch 是 Codex 的 apply_patch 输入，修改 files 中的每个文件。
func codexPatch(dir string, files ...string) map[string]any {
	var b strings.Builder
	b.WriteString("*** Begin Patch\n")
	for _, f := range files {
		b.WriteString("*** Update File: " + f + "\n@@\n+// 改动\n")
	}
	b.WriteString("*** End Patch\n")
	return map[string]any{"session_id": "s1", "cwd": dir, "tool_name": "apply_patch", "tool_input": map[string]any{"command": b.String()}}
}

// codexDeny 返回 Codex PreToolUse 输出中的拒绝原因；放行时为空。
func codexDeny(m map[string]any) string {
	h, _ := m["hookSpecificOutput"].(map[string]any)
	if h["permissionDecision"] != "deny" {
		return ""
	}
	r, _ := h["permissionDecisionReason"].(string)
	return r
}

func initAgents(t *testing.T, agents string) string {
	t.Helper()
	dir := t.TempDir()
	if r := runHarness(t, dir, "init", "--lang", "go", "--agent", agents, "--ci-version", "0.2.900"); r.Code != 0 {
		t.Fatalf("init：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	return dir
}

func exists(dir, rel string) bool {
	_, err := os.Stat(filepath.Join(dir, rel))
	return err == nil
}

// ---- AC-044-1 Codex 适配器 ----

func TestGate_AC_044_1_N1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	if r := codexDeny(agentHook(t, dir, "codex", "PreToolUse", codexPatch(dir, "internal/api/a.go"))); r != "" {
		t.Fatalf("范围内应放行：%s", r)
	}
}

func TestGate_AC_044_1_E1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	if r := codexDeny(agentHook(t, dir, "codex", "PreToolUse", codexPatch(dir, "other/b.go"))); !strings.Contains(r, "gate.write") || !strings.Contains(r, "internal/api/**") {
		t.Fatalf("范围外应拒绝并给出文件范围：%q", r)
	}
}

func TestGate_AC_044_1_E3(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	if r := codexDeny(agentHook(t, dir, "codex", "PreToolUse", codexPatch(dir, "harness.lock"))); !strings.Contains(r, "gate.protect") {
		t.Fatalf("应拒绝：%q", r)
	}
}

func TestGate_AC_044_1_B1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	if r := codexDeny(agentHook(t, dir, "codex", "PreToolUse", codexPatch(dir, "internal/api/a.go", "other/b.go"))); !strings.Contains(r, "other/b.go") {
		t.Fatalf("一个文件在范围外应整次拒绝：%q", r)
	}
}

// ---- AC-044-2 四个门禁事件 ----

func TestGate_AC_044_2_N1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	h, _ := agentHook(t, dir, "codex", "SessionStart", map[string]any{"session_id": "s1", "cwd": dir})["hookSpecificOutput"].(map[string]any)
	if c, _ := h["additionalContext"].(string); !strings.Contains(c, "批准状态") || !strings.Contains(c, "可开工任务") {
		t.Fatalf("会话开始注入：%v", h)
	}
}

func TestGate_AC_044_2_N3(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	writeFile(t, dir, "docs/PRD.md", gatePRD+"\n### FR-009 缺少字段\n")
	m := agentHook(t, dir, "codex", "Stop", map[string]any{"session_id": "s1", "cwd": dir, "stop_hook_active": false})
	if r, _ := m["reason"].(string); m["decision"] != "block" || !strings.Contains(r, "gate.stop") || !strings.Contains(r, "FR-009") {
		t.Fatalf("应阻断结束并给出失败项：%v", m)
	}
}

func TestGate_AC_044_2_E1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	in := map[string]any{"session_id": "s1", "cwd": dir, "tool_name": "Bash", "tool_input": map[string]any{"command": "sh ./script.sh"}}
	if r := codexDeny(agentHook(t, dir, "codex", "PreToolUse", in)); r != "" {
		t.Fatalf("命令应放行：%s", r)
	}
	os.WriteFile(filepath.Join(dir, "other/b.go"), []byte("changed\n"), 0o644)
	h, _ := agentHook(t, dir, "codex", "PostToolUse", in)["hookSpecificOutput"].(map[string]any)
	if b, _ := os.ReadFile(filepath.Join(dir, "other/b.go")); string(b) != "package other\n" {
		t.Fatalf("范围外修改未恢复：%q", b)
	}
	if c, _ := h["additionalContext"].(string); !strings.Contains(c, "other/b.go（modified）已恢复") {
		t.Fatalf("应说明原因：%v", h)
	}
}

func TestInit_AC_044_2_B1(t *testing.T) {
	dir := initAgents(t, "claudecode,codex")
	for _, a := range []string{"claudecode", "codex"} {
		doc := readFile(t, dir, "docs/agents/"+a+".md")
		for _, row := range []string{"| 会话开始 |", "| 写入前拦截 |", "| 命令执行后比对 |", "| 结束时检查 |"} {
			if !strings.Contains(doc, row) {
				t.Errorf("%s 的差异表缺少 %s", a, row)
			}
		}
	}
}

// ---- AC-044-3 init 生成各代理的 hook 配置 ----

func TestInit_AC_044_3_N1(t *testing.T) {
	dir := initAgents(t, "claudecode,codex")
	for _, p := range []string{".claude/settings.json", ".codex/hooks.json"} {
		if !exists(dir, p) {
			t.Errorf("缺少 %s", p)
		}
	}
	wantPass(t, checkJSON(t, dir, "cfg.02"))
}

func TestInit_AC_044_3_E1(t *testing.T) {
	dir := initAgents(t, "claudecode,codex")
	writeFile(t, dir, ".codex/hooks.json", "{}\n")
	wantViolation(t, checkJSON(t, dir, "cfg.02"), "cfg.02", ".codex/hooks.json")
}

func TestGate_AC_044_3_E2(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	if r := codexDeny(agentHook(t, dir, "codex", "PreToolUse", codexPatch(dir, ".codex/hooks.json"))); !strings.Contains(r, "gate.protect") {
		t.Fatalf("应拒绝：%q", r)
	}
}

func TestInit_AC_044_3_B1(t *testing.T) {
	dir := initDir(t, "go")
	if exists(dir, ".codex/hooks.json") {
		t.Fatal("只启用 claudecode 时不应生成其他代理的 hook 配置")
	}
	wantPass(t, checkJSON(t, dir, "cfg.02"))
}

// ---- AC-044-4 skill 分发 ----

func TestInit_AC_044_4_N1(t *testing.T) {
	dir := initAgents(t, "codex")
	for _, s := range []string{"architect", "change", "clarify", "implement", "plan", "review", "test"} {
		if readFile(t, dir, ".agents/skills/"+s+"/SKILL.md") == "" {
			t.Errorf("缺少 skill %s", s)
		}
	}
}

func TestInit_AC_044_4_E1(t *testing.T) {
	dir := initAgents(t, "codex")
	writeFile(t, dir, ".agents/skills/plan/SKILL.md", "改过\n")
	wantViolation(t, checkJSON(t, dir, "cfg.02"), "cfg.02", ".agents/skills/plan/SKILL.md")
}

func TestInit_AC_044_4_B1(t *testing.T) {
	dir := initDir(t, "go")
	if exists(dir, ".agents") || exists(dir, "docs/agents/codex.md") {
		t.Fatal("只启用 claudecode 时不应生成 Codex 的 skill 目录与说明")
	}
}

// ---- AC-N007-1 以 Codex 扩展 EXT-02 ----

var codexExt = map[string]string{
	"internal/adapter/codex/codex.go": "package codex\n",
	"internal/adapter/registry.go":    "package adapter\n\n// Register(codex.Adapter{})\n",
}

const codexScope = "internal/adapter/codex/**, internal/adapter/registry.go"

func TestCheck_AC_N007_1_N1(t *testing.T) {
	wantPass(t, checkJSON(t, extDemoRepo(t, "EXT-02", codexScope, codexExt), "commits", "HEAD~1..HEAD", "commit.04"))
}

func TestCheck_AC_N007_1_E1(t *testing.T) {
	files := map[string]string{"internal/gate/gate.go": "package gate\n\n// 为 codex 加特例\n"}
	for k, v := range codexExt {
		files[k] = v
	}
	c := checkJSON(t, extDemoRepo(t, "EXT-02", codexScope, files), "commits", "HEAD~1..HEAD", "commit.04")
	wantViolation(t, c, "commit.04", "internal/gate/gate.go")
}
