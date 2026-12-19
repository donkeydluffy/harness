package adapter

import (
	"bytes"
	"strings"

	"github.com/donkeydluffy/harness/internal/adapter/hookjson"
)

// 类型别名：适配器实现依赖 hookjson，调用方使用 adapter（IF-093，ADR-055）。
type (
	HookIssue  = hookjson.HookIssue
	HookMerger = hookjson.HookMerger
)

// MergeHookConfig 分派至适配器的 HookMerger 实现执行键控 JSON 合并（IF-093，AC-090-1）；
// 若适配器未实现 HookMerger，则安全回退至 HookConfig 全量输出。
func MergeHookConfig(a Adapter, existing []byte, binary string, prevOwned []string) (merged []byte, owned []string, err error) {
	if strings.TrimSpace(binary) == "" {
		binary = "harness"
	}
	if hm, ok := a.(HookMerger); ok {
		return hm.MergeHookConfig(existing, binary, prevOwned)
	}
	_, content := a.HookConfig(binary)
	return content, nil, nil
}

// VerifyHookConfig 分派至适配器的 HookMerger 实现执行切片语义校验（IF-093，AC-090-1）；
// 若适配器未实现 HookMerger，则回退至与 HookConfig 的逐字节比对。
func VerifyHookConfig(a Adapter, existing []byte, binary string) []HookIssue {
	if strings.TrimSpace(binary) == "" {
		binary = "harness"
	}
	if hm, ok := a.(HookMerger); ok {
		return hm.VerifyHookConfig(existing, binary)
	}
	_, want := a.HookConfig(binary)
	if bytes.Equal(existing, want) {
		return nil
	}
	return []HookIssue{{Event: "<all>", Detail: "hook 配置文件与模板不一致"}}
}
