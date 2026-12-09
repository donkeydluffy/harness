package builtin

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/donkeydluffy/harness/internal/design"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/tokenfmt"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ui03：样式文件与界面代码文件中的样式值须引用设计 token；同一行 harness:ignore-ui 引用 Open 技术债时豁免（AC-015-2，ADR-029）。
type ui03 struct{}

func (ui03) Needs() engine.Input { return engine.InputSources }
func (ui03) ID() string          { return "ui.03" }
func (ui03) Covers() []string    { return []string{"AC-015-2", "AC-064-3"} }
func (ui03) Fix() string {
	return "改为引用设计 token：CSS 变量 var(--color-primary) 或 Tailwind 主题类；规范中没有的值先加入 design/tokens.json 并运行 harness ui build；确需例外时同一行写 harness:ignore-ui 并引用 Open 的技术债"
}

var kindName = map[string]string{"color": "颜色字面量", "length": "长度值", "arbitrary": "Tailwind 任意值"}

func (ui03) Check(s *workspace.Snapshot) []engine.Violation {
	_, tk, _, exists := uiTokens(s)
	if !exists {
		return nil
	}
	skip := map[string]bool{}
	for _, f := range tokenfmt.All() {
		skip[f.Output()] = true
	}
	if tk != nil {
		if fs, err := tokenfmt.Select(s.Config.UIFormats); err == nil {
			for _, f := range fs {
				if files, err := tokenfmt.Files(f, tk); err == nil {
					for p := range files {
						skip[p] = true
					}
				}
			}
		}
	}
	files, err := styleFiles(s, skip)
	if err != nil {
		return []engine.Violation{{File: ".", Line: 1, Msg: "无法遍历样式文件：" + err.Error()}}
	}
	var out []engine.Violation
	for _, rel := range files {
		src, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(rel)))
		if err != nil {
			out = append(out, engine.Violation{File: rel, Line: 1, Msg: "无法读取：" + err.Error()})
			continue
		}
		for _, f := range design.Scan(filepath.Ext(rel), src) {
			msg := fmt.Sprintf("%s %s 不是设计 token 的引用", kindName[f.Kind], f.Text)
			if f.Debt != "" {
				if openDebt(s, f.Debt) {
					continue
				}
				msg += fmt.Sprintf("；harness:ignore-ui 引用的 %s 不存在或不是 Open", f.Debt)
			}
			out = append(out, engine.Violation{File: rel, Line: f.Line, Msg: msg})
		}
	}
	return out
}

func openDebt(s *workspace.Snapshot, id string) bool {
	for _, e := range entityRefs(s, id) {
		if e.Kind == "DEBT" && e.ID == id && e.Fields["Status"] == "Open" {
			return true
		}
	}
	return false
}
