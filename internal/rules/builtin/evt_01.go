package builtin

import (
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// evt01：校验 docs/architecture/events.md 中领域事件 EVT-n 的编号格式、必填字段（Status、Publisher、Subscribers、Covers）、
// Payload 签名代码块（首行为 // EVT-n）与模块引用有效性；Subscribers 为空且未标 External 时发出孤儿事件告警（Warn: true）；
// 不存在事件文档且无 EVT 实体时静默通过（AC-072-1，ADR-044）。
type evt01 struct{}

func (evt01) ID() string       { return "evt.01" }
func (evt01) Covers() []string { return []string{"AC-072-1"} }
func (evt01) Fix() string {
	return "按 docs/architecture/formats.md 第 3 节补齐领域事件字段（Status、Publisher、Subscribers、Covers）与首行为 // EVT-n 的 Payload 签名代码块；无订阅者时补充订阅方模块或标注 External"
}

var evtIDRe = regexp.MustCompile(`^EVT-\d{2,}$`)

func (evt01) Check(s *workspace.Snapshot) []engine.Violation {
	evts := archEntities(s, "EVT")
	if s.EventsDoc() == nil && len(evts) == 0 {
		return nil
	}
	mods := map[string]*model.Entity{}
	for _, m := range archEntities(s, "MOD") {
		mods[m.ID] = m
	}
	var out []engine.Violation
	for _, e := range evts {
		if strings.TrimSpace(e.Fields["Status"]) == "Removed" {
			continue // Status: Removed 视作历史记录，不检查自身（AC-007-5）
		}
		if !evtIDRe.MatchString(e.ID) {
			out = append(out, at(e, "编号 %s 格式不合法，应为 EVT-nn（至少两位数字）", e.ID))
		}
		if st, ok := e.Field("Status"); !ok || strings.TrimSpace(st) == "" {
			out = append(out, at(e, "%s 缺少字段 Status", e.ID))
		} else if !oneOf(strings.TrimSpace(st), "Active", "Removed") {
			out = append(out, at(e, "%s 的 Status 取值 %q 不合法，应为 Active 或 Removed", e.ID, st))
		}
		for _, f := range []string{"Publisher", "Covers"} {
			if _, ok := e.Field(f); !ok || len(e.List(f)) == 0 {
				out = append(out, at(e, "%s 缺少字段 %s", e.ID, f))
			}
		}
		if _, ok := e.Field("Subscribers"); !ok {
			out = append(out, at(e, "%s 缺少字段 Subscribers", e.ID))
		} else if len(e.List("Subscribers")) == 0 {
			v := at(e, "%s 的 Subscribers 为空（孤儿事件）；如由外部系统消费请标注 External", e.ID)
			v.Warn = true
			out = append(out, v)
		}
		for _, pub := range e.List("Publisher") {
			mod := mods[pub]
			switch {
			case mod == nil:
				out = append(out, at(e, "%s 的 Publisher 引用了不存在的模块 %s", e.ID, pub))
			case !effective(mod):
				out = append(out, at(e, "%s 的 Publisher 引用了已 Removed 的模块 %s", e.ID, pub))
			}
		}
		for _, sub := range e.List("Subscribers") {
			if sub == "External" {
				continue
			}
			mod := mods[sub]
			switch {
			case mod == nil:
				out = append(out, at(e, "%s 的 Subscribers 引用了不存在的模块 %s", e.ID, sub))
			case !effective(mod):
				out = append(out, at(e, "%s 的 Subscribers 引用了已 Removed 的模块 %s", e.ID, sub))
			}
		}
		if !hasSignature(e) {
			out = append(out, at(e, "%s 缺少 Payload 签名：需要一个首行为 // %s 的代码块", e.ID, e.ID))
		}
	}
	return out
}
