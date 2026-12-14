package builtin

import (
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// prd13：校验 NFR 可选质量场景字段完整性（Stimulus/Environment/Response 声明任一项时三者须齐全）
// 与 Attribute 合法枚举（默认 7 项 ∪ harness.json quality.attributes）；存量未声明 NFR 兼容通过（AC-071-1）。
type prd13 struct{}

func (prd13) ID() string       { return "prd.13" }
func (prd13) Covers() []string { return []string{"AC-071-1"} }
func (prd13) Fix() string {
	return "补全 NFR 的 Stimulus、Environment、Response 三项质量场景字段，并将 Attribute 设为内置 7 项枚举或 harness.json 中 quality.attributes 声明的值"
}

func (prd13) Check(s *workspace.Snapshot) []engine.Violation {
	allowed := strings.Join(workspace.AllowedQualityAttributes(s.Config), ", ")
	var out []engine.Violation
	for _, e := range requirements(s) {
		if e.Kind != "NFR" || workspace.Removed(e) {
			continue
		}
		qs := workspace.ParseQualityScenario(e)
		if qs.HasAttributeField {
			if qs.Attribute == "" {
				out = append(out, at(e, "%s 的 Attribute 为空（可选属性：%s）", e.ID, allowed))
			} else if !workspace.IsAllowedQualityAttribute(qs.Attribute, s.Config) {
				out = append(out, at(e, "%s 的 Attribute %q 不在允许的质量属性集合中（可选属性：%s）", e.ID, qs.Attribute, allowed))
			}
		}
		if missing := qs.MissingScenarioFields(); len(missing) > 0 {
			out = append(out, at(e, "%s 声明了部分质量场景字段，但缺少：%s", e.ID, strings.Join(missing, ", ")))
		}
	}
	return out
}
