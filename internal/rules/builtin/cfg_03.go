package builtin

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/tokenfmt"
	"github.com/donkeydluffy/harness/internal/workspace"
)

var allowedToolKeys = map[string]bool{
	"format":   true,
	"lint":     true,
	"test":     true,
	"mutation": true,
	"cwd":      true,
	"runner":   true,
}

// cfg03：项目配置 tools 中的语言都在 languages 中，字段限于 format、lint、test、mutation、cwd、runner；
// cwd 须为项目根下存在的相对目录，不含 ".." 段（AC-014-3、AC-061-1）。
type cfg03 struct{}

func (cfg03) ID() string       { return "cfg.03" }
func (cfg03) Covers() []string { return []string{"AC-014-3", "AC-061-1", "AC-064-1"} }
func (cfg03) Fix() string {
	return "在 harness.json 的 languages 中声明该语言，或删除 tools 中对应的项；tools 只能设置 format、lint、test、mutation、cwd、runner，且 cwd 须为项目根下存在的相对目录"
}

func (cfg03) Check(s *workspace.Snapshot) []engine.Violation {
	var names []string
	for name := range s.Config.Tools {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []engine.Violation
	for _, name := range names {
		if !contains(s.Config.Languages, name) {
			out = append(out, engine.Violation{File: workspace.ConfigFile, Line: 1, Msg: "tools 覆盖了未在 languages 中声明的语言 " + name})
		}
		var keys []string
		for k := range s.Config.Tools[name] {
			if !allowedToolKeys[k] {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			out = append(out, engine.Violation{File: workspace.ConfigFile, Line: 1, Msg: "tools." + name + " 中的 " + k + " 不是可配置的字段（只能是 format、lint、test、mutation、cwd、runner）"})
		}
		if raw := strings.TrimSpace(s.Config.Tools[name]["cwd"]); raw != "" {
			if msg := checkCwd(s.Root, raw); msg != "" {
				out = append(out, engine.Violation{File: workspace.ConfigFile, Line: 1, Msg: "tools." + name + ".cwd（" + raw + "）" + msg})
			}
		}
	}
	for _, f := range s.Config.UIFormats {
		if !tokenfmt.Known(f) {
			out = append(out, engine.Violation{File: workspace.ConfigFile, Line: 1,
				Msg: "uiFormats 中的 " + f + " 不是已登记的输出格式（可用：" + strings.Join(tokenfmt.Names(), ", ") + "）"})
		}
	}
	return out
}

func checkCwd(root, raw string) string {
	slash := strings.ReplaceAll(raw, "\\", "/")
	if filepath.IsAbs(raw) || strings.HasPrefix(slash, "/") || (len(slash) >= 2 && slash[1] == ':') {
		return "不能是绝对路径，须为相对项目根的目录"
	}
	if slices.Contains(strings.Split(slash, "/"), "..") {
		return "不能包含 .. 路径段"
	}
	fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(slash)))
	if err != nil || !fi.IsDir() {
		return "在项目根下不存在或不是目录"
	}
	return ""
}
