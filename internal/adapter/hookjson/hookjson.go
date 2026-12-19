// Package hookjson 提供代理 hook 配置文件的键控 JSON 共建合并与切片语义校验（MOD-12，IF-093，ADR-055）。
package hookjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

// HookIssue 描述代理 hook 配置文件切片语义校验发现的单条漂移或缺失问题（IF-093，AC-090-1/E1）。
type HookIssue struct {
	Event  string // 缺失或漂移的事件名（如 PreToolUse、SessionStart）或 "<json>"
	Detail string // 人类可读问题说明
}

// HookMerger 定义编程代理适配器对 hook 配置文件的键控 JSON 合并与切片语义校验统一接口（IF-093，AC-090-1）。
//
// harness:IF-093
type HookMerger interface {
	MergeHookConfig(existing []byte, binary string, prevOwned []string) (merged []byte, owned []string, err error)
	VerifyHookConfig(existing []byte, binary string) []HookIssue
}

// Entry 描述单个事件下 harness 拥有的一条期望 hook 定义。
type Entry struct {
	Event   string
	Matcher string
	Command string
	Flat    bool // true 表示事件数组直接放命令对象；false 表示放 {"matcher"?: ..., "hooks": [...]}
}

// Spec 描述单个代理适配器的 hook 配置文件结构与期望条目集合。
type Spec struct {
	Adapter    string // 适配器名称（claudecode / codex / agy）
	RootKey    string // 顶层键名（"hooks" 或 "harness"）
	Binary     string // harness 命令名，空时默认 "harness"
	EscapeHTML bool   // 是否与适配器 HookConfig 一致对 HTML 字符做转义
	Entries    []Entry
}

// OwnedKeys 返回 spec 中全部期望条目的规范化所有权键列表（排序去重，格式 "<adapter>:<event>"）。
func OwnedKeys(spec Spec) []string {
	seen := make(map[string]bool, len(spec.Entries))
	out := make([]string, 0, len(spec.Entries))
	for _, e := range spec.Entries {
		k := spec.Adapter + ":" + e.Event
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// Merge 将 existing 与 spec 执行键控 JSON 共建合并（AC-090-1）：
// 仅按稳定所有权标识与 prevOwned 原地更新、新增或移除 harness 拥有的条目，
// 完整保留用户自定义顶层字段与其他工具 hook 及顺序。
func Merge(existing []byte, spec Spec, prevOwned []string) ([]byte, []string, error) {
	root, err := decodeRootObject(existing)
	if err != nil {
		return nil, nil, err
	}
	section := map[string]any{}
	if rawSec, ok := root[spec.RootKey]; ok && rawSec != nil {
		m, ok := rawSec.(map[string]any)
		if !ok {
			return nil, nil, fmt.Errorf("hook 配置文件 %q 字段必须是 JSON 对象", spec.RootKey)
		}
		section = m
	}

	desiredEvents := make(map[string]bool, len(spec.Entries))
	for _, e := range spec.Entries {
		desiredEvents[e.Event] = true
	}

	// 1. 清理 prevOwned 中已废弃事件的 harness hook，保留同事件下用户自定义 hook（AC-090-1/N2）
	prefix := spec.Adapter + ":"
	for _, k := range prevOwned {
		ev, ok := strings.CutPrefix(strings.TrimSpace(k), prefix)
		if !ok || ev == "" || desiredEvents[ev] {
			continue
		}
		rawArr, exists := section[ev]
		if !exists || rawArr == nil {
			continue
		}
		arr, ok := rawArr.([]any)
		if !ok {
			continue
		}
		var kept []any
		for _, elem := range arr {
			if cleaned, keep := stripOwned(elem, spec.Adapter, spec.Binary); keep {
				kept = append(kept, cleaned)
			}
		}
		if len(kept) == 0 {
			delete(section, ev)
		} else {
			section[ev] = kept
		}
	}

	// 2. 对当前期望事件原地更新或追加 harness hook，完整保留其他工具 hook 及其顺序（AC-090-1/N1）
	for _, e := range spec.Entries {
		var existingArr []any
		if rawArr, exists := section[e.Event]; exists && rawArr != nil {
			arr, ok := rawArr.([]any)
			if !ok {
				return nil, nil, fmt.Errorf("hook 配置文件 %s.%s 必须是数组", spec.RootKey, e.Event)
			}
			existingArr = arr
		}
		desired := buildEntry(e)
		nextArr := make([]any, 0, len(existingArr)+1)
		placed := false
		for _, elem := range existingArr {
			cleaned, keep, hadOwned := splitOwned(elem, spec.Adapter, spec.Binary)
			if !hadOwned {
				nextArr = append(nextArr, elem)
				continue
			}
			if keep {
				nextArr = append(nextArr, cleaned)
			}
			if !placed {
				nextArr = append(nextArr, desired)
				placed = true
			}
		}
		if !placed {
			nextArr = append(nextArr, desired)
		}
		section[e.Event] = nextArr
	}

	root[spec.RootKey] = section
	encoded, err := encodeDeterministic(root, spec.EscapeHTML)
	if err != nil {
		return nil, nil, err
	}
	return encoded, OwnedKeys(spec), nil
}

// Verify 对 existing 执行切片语义校验（AC-090-1/E1）：
// 仅校验全部期望的 harness 门禁 hook 完整存在且未被弱化，允许用户自定义顶层字段与其他工具 hook。
func Verify(existing []byte, spec Spec) []HookIssue {
	if len(bytes.TrimSpace(existing)) == 0 {
		return []HookIssue{{Event: "<json>", Detail: "hook 配置文件为空"}}
	}
	root, err := decodeRootObject(existing)
	if err != nil {
		return []HookIssue{{Event: "<json>", Detail: err.Error()}}
	}
	section, ok := root[spec.RootKey].(map[string]any)
	if !ok {
		return []HookIssue{{Event: spec.RootKey, Detail: fmt.Sprintf("缺少顶层 %q 配置对象", spec.RootKey)}}
	}
	var issues []HookIssue
	for _, e := range spec.Entries {
		arr, ok := section[e.Event].([]any)
		if !ok {
			issues = append(issues, HookIssue{Event: e.Event, Detail: fmt.Sprintf("缺少 %s 事件的 harness 门禁 hook", e.Event)})
			continue
		}
		if !hasExactEntry(arr, e) {
			issues = append(issues, HookIssue{Event: e.Event, Detail: fmt.Sprintf("%s 事件的 harness 门禁 hook 缺失、matcher 不匹配或命令被修改", e.Event)})
		}
	}
	return issues
}

func decodeRootObject(raw []byte) (map[string]any, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return map[string]any{}, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("无法解析 hook 配置 JSON：%w", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, errors.New("hook 配置 JSON 包含多余尾部内容")
	}
	obj, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("hook 配置文件顶层必须是 JSON 对象")
	}
	return obj, nil
}

func encodeDeterministic(root map[string]any, escapeHTML bool) ([]byte, error) {
	if escapeHTML {
		b, err := json.MarshalIndent(root, "", "  ")
		if err != nil {
			return nil, err
		}
		return append(b, '\n'), nil
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildEntry(e Entry) map[string]any {
	handler := map[string]any{"type": "command", "command": e.Command}
	if e.Flat {
		return handler
	}
	item := map[string]any{"hooks": []any{handler}}
	if e.Matcher != "" {
		item["matcher"] = e.Matcher
	}
	return item
}

func isOwnedCommand(cmd, adapter, binary string) bool {
	if strings.Contains(cmd, "harness gate "+adapter+" ") {
		return true
	}
	b := strings.TrimSpace(binary)
	if b != "" && b != "harness" && strings.Contains(cmd, b+" gate "+adapter+" ") {
		return true
	}
	return false
}

func stripOwned(elem any, adapter, binary string) (any, bool) {
	cleaned, keep, _ := splitOwned(elem, adapter, binary)
	return cleaned, keep
}

// splitOwned 从单个事件数组元素中剥离 harness 拥有的条目，返回：
// cleaned（保留的用户条目）、keep（剥离后是否仍有用户条目需保留）、hadOwned（原元素是否包含 harness 拥有条目）。
func splitOwned(elem any, adapter, binary string) (cleaned any, keep bool, hadOwned bool) {
	m, ok := elem.(map[string]any)
	if !ok {
		return elem, true, false
	}
	if cmd, ok := m["command"].(string); ok {
		if isOwnedCommand(cmd, adapter, binary) {
			return nil, false, true
		}
		return elem, true, false
	}
	rawHooks, ok := m["hooks"].([]any)
	if !ok {
		return elem, true, false
	}
	var userHooks []any
	for _, h := range rawHooks {
		hm, hok := h.(map[string]any)
		if hok {
			if cmd, cok := hm["command"].(string); cok && isOwnedCommand(cmd, adapter, binary) {
				hadOwned = true
				continue
			}
		}
		userHooks = append(userHooks, h)
	}
	if !hadOwned {
		return elem, true, false
	}
	if len(userHooks) == 0 {
		return nil, false, true
	}
	cp := make(map[string]any, len(m))
	for k, v := range m {
		cp[k] = v
	}
	cp["hooks"] = userHooks
	return cp, true, true
}

func hasExactEntry(arr []any, want Entry) bool {
	for _, elem := range arr {
		m, ok := elem.(map[string]any)
		if !ok {
			continue
		}
		if want.Flat {
			typ, _ := m["type"].(string)
			cmd, _ := m["command"].(string)
			if typ == "command" && cmd == want.Command {
				return true
			}
			continue
		}
		matcher, _ := m["matcher"].(string)
		if matcher != want.Matcher {
			continue
		}
		rawHooks, ok := m["hooks"].([]any)
		if !ok {
			continue
		}
		for _, h := range rawHooks {
			hm, ok := h.(map[string]any)
			if !ok {
				continue
			}
			typ, _ := hm["type"].(string)
			cmd, _ := hm["command"].(string)
			if typ == "command" && cmd == want.Command {
				return true
			}
		}
	}
	return false
}
