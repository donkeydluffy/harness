// Package agy 是 Google Antigravity（agy）的 hook 适配器（ADR-038）。
package agy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/donkeydluffy/harness/internal/adapter/hookjson"
	"github.com/donkeydluffy/harness/internal/gate"
)

// Adapter 实现 adapter.Adapter（IF-019）。
type Adapter struct{}

func (Adapter) Name() string { return "agy" }

type input struct {
	ConversationID string   `json:"conversationId"`
	Cwd            string   `json:"cwd"`
	WorkspacePaths []string `json:"workspacePaths"`
	ToolCall       struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Args struct {
			Path        string `json:"Path"`
			Content     string `json:"Content"`
			Append      bool   `json:"Append"`
			Target      string `json:"Target"`
			Replacement string `json:"Replacement"`
			Edits       []struct {
				Target      string `json:"Target"`
				Replacement string `json:"Replacement"`
			} `json:"Edits"`
			Cwd                string `json:"Cwd"`
			CommandLine        string `json:"CommandLine"`
			AbsolutePath       string `json:"AbsolutePath"`
			TargetFile         string `json:"TargetFile"`
			CodeContent        string `json:"CodeContent"`
			TargetContent      string `json:"TargetContent"`
			ReplacementContent string `json:"ReplacementContent"`
			AllowMultiple      bool   `json:"AllowMultiple"`
			ReplacementChunks  []struct {
				TargetContent      string `json:"TargetContent"`
				ReplacementContent string `json:"ReplacementContent"`
				AllowMultiple      bool   `json:"AllowMultiple"`
			} `json:"ReplacementChunks"`
		} `json:"args"`
	} `json:"toolCall"`
}

// Decode 把 Antigravity camelCase hook 输入转换为门禁请求；无法解析或缺少必填参数时返回错误（AC-066-1）。
func (Adapter) Decode(event string, stdin []byte) (gate.Request, error) {
	var in input
	if err := json.Unmarshal(stdin, &in); err != nil {
		return gate.Request{}, fmt.Errorf("无法解析 Antigravity hook 输入：%w", err)
	}
	req := gate.Request{SessionID: in.ConversationID}
	if req.SessionID == "" {
		req.SessionID = "default"
	}
	cwd := in.Cwd
	if cwd == "" && len(in.WorkspacePaths) > 0 {
		cwd = in.WorkspacePaths[0]
	}
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	root := projectRoot(cwd)
	req.Root, req.Cwd = root, cwd
	args := in.ToolCall.Args
	switch event {
	case "SessionStart":
		req.Kind = gate.SessionStart
	case "Stop":
		req.Kind = gate.Stop
	case "PreToolUse", "PostToolUse", "PostToolUseFailure":
		file := firstNonEmpty(args.Path, args.TargetFile, args.AbsolutePath)
		switch in.ToolCall.Name {
		case "run_command":
			if args.CommandLine == "" {
				return req, errors.New("run_command 工具输入缺少 CommandLine")
			}
			req.Kind, req.Command = gate.Command, args.CommandLine
			req.CallID = in.ToolCall.ID
			req.Cwd = firstNonEmpty(args.Cwd, in.Cwd)
		case "read_file", "view_file":
			req.Kind = gate.Read
		case "write_file", "write_to_file", "edit_file", "replace_file_content", "multi_replace_file_content":
			if file == "" {
				return req, fmt.Errorf("%s 工具输入缺少文件路径", in.ToolCall.Name)
			}
			req.Kind = gate.Write
		default:
			req.Kind = gate.Read
		}
		if file != "" {
			req.Paths = []string{gate.Resolve(root, cwd, file)}
			if event == "PreToolUse" && req.Kind == gate.Write {
				abs := file
				if !filepath.IsAbs(abs) {
					abs = filepath.Join(cwd, abs)
				}
				req.Content = newContent(in, abs)
			}
		}
		if event == "PostToolUse" || event == "PostToolUseFailure" {
			req.Kind = gate.PostWrite
		}
	default:
		return req, fmt.Errorf("不支持的 Antigravity hook 事件 %q", event)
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

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// newContent 计算写入后的完整内容；编辑工具读取当前文件并应用替换，读取失败时退回新增片段。
func newContent(in input, abs string) string {
	args := in.ToolCall.Args
	switch in.ToolCall.Name {
	case "write_file":
		if args.Append {
			if b, err := os.ReadFile(abs); err == nil {
				return string(b) + args.Content
			}
		}
		return args.Content
	case "write_to_file":
		return args.CodeContent
	}
	type edit struct {
		old, new string
		all      bool
	}
	var edits []edit
	switch in.ToolCall.Name {
	case "edit_file":
		if len(args.Edits) > 0 {
			for _, e := range args.Edits {
				edits = append(edits, edit{e.Target, e.Replacement, true})
			}
		} else {
			edits = []edit{{args.Target, args.Replacement, true}}
		}
	case "replace_file_content":
		edits = []edit{{args.TargetContent, args.ReplacementContent, args.AllowMultiple}}
	case "multi_replace_file_content":
		for _, c := range args.ReplacementChunks {
			edits = append(edits, edit{c.TargetContent, c.ReplacementContent, c.AllowMultiple})
		}
	}
	b, err := os.ReadFile(abs)
	if err != nil {
		var parts []string
		for _, e := range edits {
			parts = append(parts, e.new)
		}
		return strings.Join(parts, "\n")
	}
	s := string(b)
	for _, e := range edits {
		if e.all {
			s = strings.ReplaceAll(s, e.old, e.new)
		} else {
			s = strings.Replace(s, e.old, e.new, 1)
		}
	}
	return s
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

// Encode 把门禁判定编码为 Antigravity 严格 protojson 输出，退出码恒为 0（ADR-038）。
func (Adapter) Encode(event string, d gate.Decision) ([]byte, int) {
	reason := d.Reason
	if d.Rule != "" {
		reason = "[" + d.Rule + "] " + reason
	}
	out := map[string]any{}
	switch event {
	case "PreToolUse":
		if d.Allow {
			out["decision"] = "allow"
		} else {
			out["decision"], out["reason"] = "deny", reason
		}
	case "SessionStart":
		msg := d.Feedback
		if !d.Allow && msg == "" {
			msg = reason
		}
		if msg != "" {
			out["injectSteps"] = []map[string]any{{"systemMessage": map[string]any{"systemMessage": msg}}}
		}
	case "PostToolUse", "PostToolUseFailure":
		if !d.Allow {
			out["overwriteResult"] = reason
		} else if d.Feedback != "" {
			out["overwriteResult"] = d.Feedback
		}
	case "Stop":
		if !d.Allow {
			out["decision"], out["reason"] = "continue", reason
		}
	default:
		if !d.Allow {
			out["decision"], out["reason"] = "deny", reason
		}
	}
	return marshalLine(out), 0
}

// SkillDir 返回 Antigravity 读取工作区 skill 的目录。
func (Adapter) SkillDir() string { return ".agents/skills" }

// HookConfig 返回 .agents/hooks.json 的具名 hook 配置（ADR-038）。
func (Adapter) HookConfig(binary string) (string, []byte) {
	b, _, _ := hookjson.Merge(nil, hookSpec(binary), nil)
	return ".agents/hooks.json", b
}

// MergeHookConfig 实现 IF-093 HookMerger：键控合并 .agents/hooks.json（AC-090-1）。
func (Adapter) MergeHookConfig(existing []byte, binary string, prevOwned []string) ([]byte, []string, error) {
	return hookjson.Merge(existing, hookSpec(binary), prevOwned)
}

// VerifyHookConfig 实现 IF-093 HookMerger：对 .agents/hooks.json 执行切片语义校验（AC-090-1）。
func (Adapter) VerifyHookConfig(existing []byte, binary string) []hookjson.HookIssue {
	return hookjson.Verify(existing, hookSpec(binary))
}

func hookSpec(binary string) hookjson.Spec {
	if strings.TrimSpace(binary) == "" {
		binary = "harness"
	}
	preTools := "^(read_file|view_file|write_file|write_to_file|edit_file|replace_file_content|multi_replace_file_content|run_command)$"
	postTools := "^(write_file|write_to_file|edit_file|replace_file_content|multi_replace_file_content|run_command)$"
	return hookjson.Spec{
		Adapter:    "agy",
		RootKey:    "harness",
		Binary:     binary,
		EscapeHTML: false,
		Entries: []hookjson.Entry{
			{Event: "SessionStart", Command: hookCommand(binary, "SessionStart"), Flat: true},
			{Event: "PreToolUse", Matcher: preTools, Command: hookCommand(binary, "PreToolUse")},
			{Event: "PostToolUse", Matcher: postTools, Command: hookCommand(binary, "PostToolUse")},
			{Event: "Stop", Command: hookCommand(binary, "Stop"), Flat: true},
		},
	}
}

// missingBinary 是找不到 harness 时反馈给 Antigravity 的说明。
const missingBinary = "harness 未安装或不在 Antigravity 的 PATH 中，门禁无法运行，写操作一律拒绝。安装 harness 并把它所在目录加入 PATH 后重启会话。"

// hookCommand 返回事件 event 的 hook 命令：找不到 binary 时仍以退出码 0 输出合法 JSON（ADR-038）。
func hookCommand(binary, event string) string {
	name := binary
	if f := strings.Fields(binary); len(f) > 0 {
		name = f[0]
	}
	fallback := "{}"
	switch event {
	case "PreToolUse":
		fallback = string(bytes.TrimSuffix(marshalLine(map[string]any{"decision": "deny", "reason": missingBinary}), []byte("\n")))
	case "SessionStart":
		fallback = string(bytes.TrimSuffix(marshalLine(map[string]any{
			"injectSteps": []map[string]any{{"systemMessage": map[string]any{"systemMessage": missingBinary}}},
		}), []byte("\n")))
	}
	return "command -v " + name + " >/dev/null 2>&1 || { printf '%s\\n' '" + fallback + "'; exit 0; }; exec " + binary + " gate agy " + event
}

func marshalLine(v any) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
	return buf.Bytes()
}
