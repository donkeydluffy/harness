package builtin

import (
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// evt02：校验 FLOW-n 中异步步骤 MOD-a => EVT-n（MOD-a 属于 EVT-n 的 Publisher）与
// EVT-n => MOD-b（MOD-b 属于 EVT-n 的 Subscribers），支持一对多扇出且不要求静态 Depends（AC-072-2，ADR-044）。
type evt02 struct{}

func (evt02) ID() string       { return "evt.02" }
func (evt02) Covers() []string { return []string{"AC-072-2"} }
func (evt02) Fix() string {
	return "修正 FLOW-n 的异步步骤，或在 docs/architecture/events.md 中补齐对应 EVT-n 的 Publisher / Subscribers 声明"
}

func (evt02) Check(s *workspace.Snapshot) []engine.Violation {
	var out []engine.Violation
	for _, f := range liveArch(s, "FLOW") {
		steps, _ := parseSteps(f.Fields["Steps"])
		for i, st := range steps {
			if !st.Async || st.Caller == "" || strings.Contains(st.Caller, ":") || strings.Contains(st.IF, ":") {
				continue
			}
			if strings.HasPrefix(st.Caller, "MOD-") && strings.HasPrefix(st.IF, "EVT-") {
				evt := s.Project.ByID[st.IF]
				switch {
				case evt == nil || evt.Kind != "EVT":
					out = append(out, at(f, "%s 第 %d 步：发布的领域事件 %s 不存在", f.ID, i+1, st.IF))
				case !effective(evt):
					out = append(out, at(f, "%s 第 %d 步：发布的领域事件 %s 已 Removed", f.ID, i+1, st.IF))
				case !contains(evt.List("Publisher"), st.Caller):
					out = append(out, at(f, "%s 第 %d 步：%s 发布 %s，但 %s 不在 %s 的 Publisher 中", f.ID, i+1, st.Caller, st.IF, st.Caller, st.IF))
				}
				continue
			}
			if strings.HasPrefix(st.Caller, "EVT-") && strings.HasPrefix(st.IF, "MOD-") {
				evt := s.Project.ByID[st.Caller]
				switch {
				case evt == nil || evt.Kind != "EVT":
					out = append(out, at(f, "%s 第 %d 步：订阅的领域事件 %s 不存在", f.ID, i+1, st.Caller))
				case !effective(evt):
					out = append(out, at(f, "%s 第 %d 步：订阅的领域事件 %s 已 Removed", f.ID, i+1, st.Caller))
				case !contains(evt.List("Subscribers"), st.IF):
					out = append(out, at(f, "%s 第 %d 步：%s 订阅 %s，但 %s 不在 %s 的 Subscribers 中", f.ID, i+1, st.IF, st.Caller, st.IF, st.Caller))
				}
			}
		}
	}
	return out
}
