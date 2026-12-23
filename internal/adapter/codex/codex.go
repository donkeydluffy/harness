// Package codex 是 Codex 的 hook 适配器（ADR-027）。
package codex

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/donkeydluffy/harness/internal/adapter/hookjson"
	"github.com/donkeydluffy/harness/internal/gate"
)

// Adapter 实现 adapter.Adapter。
type Adapter struct{}

func (Adapter) Name() string { return "codex" }

type input struct {
	SessionID string `json:"session_id"`
	ToolUseID string `json:"tool_use_id"`
	CallID    string `json:"call_id"`
	Cwd       string `json:"cwd"`
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		Workdir string `json:"workdir"`
		Command string `json:"command"` // Bash 的命令或 apply_patch 的补丁文本
	} `json:"tool_input"`
}

// Decode 把 Codex hook 输入转换为门禁请求；输入无法解析时返回错误，调用方据此拒绝（AC-012-5/E1）。
func (Adapter) Decode(event string, stdin []byte) (gate.Request, error) {
	var in input
	if err := json.Unmarshal(stdin, &in); err != nil {
		return gate.Request{}, fmt.Errorf("无法解析 Codex hook 输入：%w", err)
	}
	req := gate.Request{SessionID: in.SessionID}
	if req.SessionID == "" {
		req.SessionID = "default"
	}
	cwd := in.Cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	root := projectRoot(cwd)
	req.Root, req.Cwd = root, cwd
	switch event {
	case "SessionStart":
		req.Kind = gate.SessionStart
	case "Stop":
		req.Kind = gate.Stop
	case "PreToolUse", "PostToolUse", "PostToolUseFailure":
		switch in.ToolName {
		case "Bash":
			if in.ToolInput.Command == "" {
				return req, errors.New("Bash 工具输入缺少 command")
			}
			req.Kind, req.Command = gate.Command, in.ToolInput.Command
			req.CallID = in.ToolUseID
			if req.CallID == "" {
				req.CallID = in.CallID
			}
			req.Cwd = in.Cwd
			if in.ToolInput.Workdir != "" {
				req.Cwd = in.ToolInput.Workdir
			}
		case "apply_patch", "Edit", "Write":
			files, added := parsePatch(in.ToolInput.Command)
			if len(files) == 0 {
				return req, fmt.Errorf("%s 的补丁中没有文件路径", in.ToolName)
			}
			req.Kind, req.Content = gate.Write, added
			for _, f := range files {
				req.Paths = append(req.Paths, gate.Resolve(root, cwd, f))
			}
		default:
			req.Kind = gate.Read // 其他工具不写文件
		}
		if event == "PostToolUse" || event == "PostToolUseFailure" {
			req.Kind = gate.PostWrite
		}
	default:
		return req, fmt.Errorf("不支持的 Codex hook 事件 %q", event)
	}
	if req.Command != "" {
		if req.Cwd != "" && !filepath.IsAbs(req.Cwd) {
			if filepath.IsAbs(in.Cwd) {
				req.Cwd = filepath.Join(in.Cwd, req.Cwd)
			} else {
				req.Cwd = ""
			}
		}
		if req.Cwd != "" {
			req.Root = projectRoot(req.Cwd)
		}
	}
	return req, nil
}

// parsePatch 从 apply_patch 的补丁文本中取出全部文件路径（新增、修改、删除与移动目标）和新增行。
func parsePatch(patch string) (files []string, added string) {
	var lines []string
	for _, l := range strings.Split(patch, "\n") {
		l = strings.TrimSuffix(l, "\r")
		for _, h := range []string{"*** Add File: ", "*** Update File: ", "*** Delete File: ", "*** Move to: "} {
			if strings.HasPrefix(l, h) {
				files = append(files, strings.TrimSpace(strings.TrimPrefix(l, h)))
			}
		}
		if strings.HasPrefix(l, "+") {
			lines = append(lines, l[1:])
		}
	}
	return files, strings.Join(lines, "\n")
}

// projectRoot 是从 cwd 向上最近的含 harness.json 的目录，其次最近的 git 仓库根，都没有时为 cwd（AC-058-1）。
func projectRoot(cwd string) string {
	for _, m := range []string{"harness.json", ".git"} {
		for d := cwd; ; d = filepath.Dir(d) {
			if _, err := os.Stat(filepath.Join(d, m)); err == nil {
				return d
			}
			if filepath.Dir(d) == d {
				break
			}
		}
	}
	return cwd
}

// Encode 把判定转换为 Codex hook 输出。拒绝通过 JSON 输出表达，退出码为 0。
func (Adapter) Encode(event string, d gate.Decision) ([]byte, int) {
	var out map[string]any
	reason := d.Reason
	if d.Rule != "" {
		reason = "[" + d.Rule + "] " + reason
	}
	switch {
	case event == "PreToolUse" && !d.Allow:
		out = map[string]any{"hookSpecificOutput": map[string]any{
			"hookEventName": "PreToolUse", "permissionDecision": "deny", "permissionDecisionReason": reason}}
	case !d.Allow: // Stop 的 reason 作为下一轮提示让代理继续
		out = map[string]any{"decision": "block", "reason": reason}
	case d.Feedback != "" && (event == "SessionStart" || event == "PostToolUse" || event == "PostToolUseFailure"):
		out = map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": event, "additionalContext": d.Feedback}}
	default:
		return nil, 0
	}
	b, _ := json.Marshal(out)
	return append(b, '\n'), 0
}

// SkillDir 返回 Codex 读取 repo 级 skill 的目录。
func (Adapter) SkillDir() string { return ".agents/skills" }

// HookConfig 返回 .codex/hooks.json。项目 hook 须由人在 Codex 中信任后才运行（docs/agents/codex.md）。
func (Adapter) HookConfig(binary string) (string, []byte) {
	b, _, _ := hookjson.Merge(nil, hookSpec(binary), nil)
	return ".codex/hooks.json", b
}

// MergeHookConfig 实现 IF-093 HookMerger：键控合并 .codex/hooks.json（AC-090-1）。
func (Adapter) MergeHookConfig(existing []byte, binary string, prevOwned []string) ([]byte, []string, error) {
	return hookjson.Merge(existing, hookSpec(binary), prevOwned)
}

// VerifyHookConfig 实现 IF-093 HookMerger：对 .codex/hooks.json 执行切片语义校验（AC-090-1）。
func (Adapter) VerifyHookConfig(existing []byte, binary string) []hookjson.HookIssue {
	return hookjson.Verify(existing, hookSpec(binary))
}

func hookSpec(binary string) hookjson.Spec {
	if strings.TrimSpace(binary) == "" {
		binary = "harness"
	}
	tools := "^(apply_patch|Edit|Write|Bash)$"
	return hookjson.Spec{
		Adapter:    "codex",
		RootKey:    "hooks",
		Binary:     binary,
		EscapeHTML: true,
		Entries: []hookjson.Entry{
			{Event: "SessionStart", Command: hookCommand(binary, "SessionStart")},
			{Event: "PreToolUse", Matcher: tools, Command: hookCommand(binary, "PreToolUse")},
			{Event: "PostToolUse", Matcher: tools, Command: hookCommand(binary, "PostToolUse")},
			{Event: "Stop", Command: hookCommand(binary, "Stop")},
		},
	}
}

// missingBinary 是找不到 harness 时反馈给代理的说明。
const missingBinary = "harness 未安装或不在 Codex 的 PATH 中，门禁无法运行，写操作一律拒绝。安装 harness 并把它所在目录加入 PATH 后重启会话。"

// hookCommand 返回事件 event 的 hook 命令：先确认 binary 可执行再交给它判定。
// 找不到时失败即阻断（AC-012-5）：PreToolUse 拒绝，SessionStart 注入说明；PostToolUse 与 Stop 不阻止。
func hookCommand(binary, event string) string {
	name := binary
	if f := strings.Fields(binary); len(f) > 0 {
		name = f[0]
	}
	var fallback string
	switch event {
	case "PreToolUse":
		fallback = fallbackJSON(map[string]any{"hookEventName": event, "permissionDecision": "deny", "permissionDecisionReason": missingBinary})
	case "SessionStart":
		fallback = fallbackJSON(map[string]any{"hookEventName": event, "additionalContext": missingBinary})
	}
	check := "command -v " + name + " >/dev/null 2>&1 || "
	if fallback == "" {
		check += "exit 0; "
	} else {
		check += "{ printf '%s\\n' '" + fallback + "'; exit 0; }; "
	}
	return check + "exec " + binary + " gate codex " + event
}

// fallbackJSON 序列化 hookSpecificOutput；内容不含单引号，可直接放进 sh 的单引号字符串。
func fallbackJSON(out map[string]any) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(map[string]any{"hookSpecificOutput": out})
	return strings.TrimSuffix(b.String(), "\n")
}
