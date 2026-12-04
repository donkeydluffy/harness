package builtin

import (
	"github.com/donkeydluffy/harness/internal/design"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ui01：设计 token 文件符合 DTCG，报告每处错误的 token 路径（AC-015-1，ADR-029）。
type ui01 struct{}

func (ui01) Needs() engine.Input { return engine.InputSources }
func (ui01) ID() string          { return "ui.01" }
func (ui01) Covers() []string    { return []string{"AC-015-1"} }
func (ui01) Fix() string {
	return "按 DTCG 格式修正 design/tokens.json：每个 token 有 $value，$type 取 color、dimension、fontFamily、fontWeight、number、shadow，别名引用已存在的同类型 token"
}

func (ui01) Check(s *workspace.Snapshot) []engine.Violation {
	data, _, errs, exists := uiTokens(s)
	if !exists {
		return nil
	}
	var out []engine.Violation
	for _, e := range errs {
		out = append(out, engine.Violation{File: design.TokenFile, Line: tokenLine(data, e.Path), Msg: e.Error()})
	}
	return out
}
