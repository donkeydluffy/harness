package builtin

import (
	"fmt"

	"github.com/donkeydluffy/harness/internal/design"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ui04：token 文件中声明的对比度组合满足 WCAG 2.2 AA（AC-015-3，ADR-029）。
type ui04 struct{}

func (ui04) Needs() engine.Input { return engine.InputSources }
func (ui04) ID() string          { return "ui.04" }
func (ui04) Covers() []string    { return []string{"AC-015-3", "AC-064-2"} }
func (ui04) Fix() string {
	return "调整对比度组合中的前景色或背景色 token，使正文达到 4.5:1、大字号达到 3:1"
}

func (ui04) Check(s *workspace.Snapshot) []engine.Violation {
	data, tk, _, exists := uiTokens(s)
	if !exists || tk == nil {
		return nil
	}
	var out []engine.Violation
	for _, f := range design.CheckContrast(tk) {
		kind := "正文"
		if f.Pair.Large {
			kind = "大字号"
		}
		switch f.Mode {
		case "light":
			kind = "浅色、" + kind
		case "dark":
			kind = "深色、" + kind
		}
		out = append(out, engine.Violation{File: design.TokenFile, Line: tokenLine(data, "contrast"),
			Msg: fmt.Sprintf("对比度组合 {%s} / {%s}（%s）的对比度为 %.2f:1，低于 %.1f:1", f.Pair.Foreground, f.Pair.Background, kind, f.Ratio, f.Need)})
	}
	return out
}
