// Package cursor 是 Cursor 的 hook 适配器（ADR-027），也是扩展点 EXT-02 的一次扩展（AC-N007-1）。
package cursor

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/donkeydluffy/harness/internal/gate"
)

// Adapter 实现 adapter.Adapter。
type Adapter struct{}

func (Adapter) Name() string { return "cursor" }

type input struct {
	ConversationID string   `json:"conversation_id"`
	SessionID      string   `json:"session_id"`
	WorkspaceRoots []string `json:"workspace_roots"`
	Cwd            string   `json:"cwd"`
	Command        string   `json:"command"`   // beforeShellExecution、afterShellExecution
	FilePath       string   `json:"file_path"` // beforeReadFile、afterFileEdit
	ToolName       string   `json:"tool_name"`
	// ToolInput 是 preToolUse 的工具输入；Write、Delete 的字段官方未写明，按常见字段名尝试。
	ToolInput struct {
		FilePath string `json:"file_path"`
		Path     string `json:"path"`
		Content  string `json:"content"`
		Contents string `json:"contents"`
	} `json:"tool_input"`
}

// Decode 把 Cursor hook 输入转换为门禁请求；输入无法解析时返回错误，调用方据此拒绝（AC-012-5/E1）。
// preToolUse 的 Write、Delete 解码不出路径时发出 Verify 的 write：放行并记录写前快照，
// afterFileEdit 发出 Verify 的 post_write 按实际改动恢复范围外的文件（ADR-027）。
func (Adapter) Decode(event string, stdin []byte) (gate.Request, error) {
	var in input
	if err := json.Unmarshal(stdin, &in); err != nil {
		return gate.Request{}, fmt.Errorf("无法解析 Cursor hook 输入：%w", err)
	}
	req := gate.Request{SessionID: in.ConversationID}
	if req.SessionID == "" {
		req.SessionID = in.SessionID
	}
	if req.SessionID == "" {
		req.SessionID = "default"
	}
	cwd := in.Cwd
	if cwd == "" && len(in.WorkspaceRoots) > 0 {
		cwd = in.WorkspaceRoots[0]
	}
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	root := projectRoot(cwd)
	req.Root, req.Cwd = root, cwd
	path := func(p string) []string { return []string{gate.Resolve(root, cwd, p)} }
	switch event {
	case "sessionStart":
		req.Kind = gate.SessionStart
	case "stop":
		req.Kind = gate.Stop
	case "beforeShellExecution", "afterShellExecution":
		if in.Command == "" {
			return req, errors.New(event + " 输入缺少 command")
		}
		req.Kind, req.Command = gate.Command, in.Command
		if event == "afterShellExecution" {
			req.Kind = gate.PostWrite
		}
	case "beforeReadFile":
		if in.FilePath == "" {
			return req, errors.New("beforeReadFile 输入缺少 file_path")
		}
		req.Kind, req.Paths = gate.Read, path(in.FilePath)
	case "preToolUse":
		ti := in.ToolInput
		switch in.ToolName {
		case "Write", "Delete":
			req.Kind = gate.Write
			p := ti.FilePath
			if p == "" {
				p = ti.Path
			}
			if p == "" {
				req.Verify = true
				break
			}
			req.Paths, req.Content = path(p), ti.Content
			if req.Content == "" {
				req.Content = ti.Contents
			}
		default:
			req.Kind = gate.Read // 其他工具不写文件；命令由 beforeShellExecution 判定
		}
	case "afterFileEdit":
		req.Kind, req.Verify = gate.PostWrite, true
		if in.FilePath != "" {
			req.Paths = path(in.FilePath)
		}
	default:
		return req, fmt.Errorf("不支持的 Cursor hook 事件 %q", event)
	}
	return req, nil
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

// permissionEvents 是能阻断的事件：输出 permission，hook 配置设 failClosed。
var permissionEvents = []string{"preToolUse", "beforeReadFile", "beforeShellExecution"}

func isPermission(event string) bool {
	for _, e := range permissionEvents {
		if e == event {
			return true
		}
	}
	return false
}

// Encode 把判定转换为 Cursor hook 输出，退出码为 0。能阻断的事件总是输出 permission：
// failClosed 的 hook 没有输出时同样阻断。stop 拒绝时以 followup_message 让代理继续修复。
func (Adapter) Encode(event string, d gate.Decision) ([]byte, int) {
	reason := d.Reason
	if d.Rule != "" {
		reason = "[" + d.Rule + "] " + reason
	}
	out := map[string]any{}
	switch {
	case isPermission(event) && d.Allow:
		out["permission"] = "allow"
	case isPermission(event):
		out["permission"], out["user_message"], out["agent_message"] = "deny", reason, reason
	case event == "stop" && !d.Allow:
		out["followup_message"] = reason
	case event == "sessionStart" && d.Feedback != "":
		out["additional_context"] = d.Feedback
	case d.Feedback != "": // afterFileEdit、afterShellExecution 的恢复清单；Cursor 不读取这两个事件的输出
		out["agent_message"] = d.Feedback
	}
	b, _ := json.Marshal(out)
	return append(b, '\n'), 0
}

// SkillDir 返回 Cursor 读取 skill 的目录（与 Codex 共用）。
func (Adapter) SkillDir() string { return ".agents/skills" }

// HookConfig 返回 .cursor/hooks.json：能阻断的 hook 设 failClosed，失败即阻断。
func (Adapter) HookConfig(binary string) (string, []byte) {
	entry := func(event string) []map[string]any {
		e := map[string]any{"command": hookCommand(binary, event)}
		if isPermission(event) {
			e["failClosed"] = true
		}
		if event == "preToolUse" {
			e["matcher"] = "Write|Delete"
		}
		return []map[string]any{e}
	}
	hooks := map[string]any{}
	for _, e := range []string{"sessionStart", "preToolUse", "beforeReadFile", "beforeShellExecution", "afterShellExecution", "afterFileEdit", "stop"} {
		hooks[e] = entry(e)
	}
	b, _ := json.MarshalIndent(map[string]any{"version": 1, "hooks": hooks}, "", "  ")
	return ".cursor/hooks.json", append(b, '\n')
}

// missingBinary 是找不到 harness 时反馈给代理的说明。
const missingBinary = "harness 未安装或不在 Cursor 的 PATH 中，门禁无法运行，写操作一律拒绝。安装 harness 并把它所在目录加入 PATH 后重启 Cursor。"

// hookCommand 返回事件 event 的 hook 命令：先确认 binary 可执行再交给它判定。
// 找不到时失败即阻断（AC-012-5）：能阻断的事件拒绝，sessionStart 注入说明，其余不输出。
func hookCommand(binary, event string) string {
	name := binary
	if f := strings.Fields(binary); len(f) > 0 {
		name = f[0]
	}
	var fallback string
	switch {
	case isPermission(event):
		fallback = jsonLine(map[string]any{"permission": "deny", "user_message": missingBinary, "agent_message": missingBinary})
	case event == "sessionStart":
		fallback = jsonLine(map[string]any{"additional_context": missingBinary})
	}
	check := "command -v " + name + " >/dev/null 2>&1 || "
	if fallback == "" {
		check += "exit 0; "
	} else {
		check += "{ printf '%s\\n' '" + fallback + "'; exit 0; }; "
	}
	return check + "exec " + binary + " gate cursor " + event
}

// jsonLine 序列化 out；内容不含单引号，可直接放进 sh 的单引号字符串。
func jsonLine(out map[string]any) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(out)
	return strings.TrimSuffix(b.String(), "\n")
}
