package workspace

import (
	"slices"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/model"
)

// QualityConfig 是 harness.json 的 quality 配置段（FR-071，ADR-043）。
type QualityConfig struct {
	Attributes     []string `json:"attributes"`
	RequireFitness bool     `json:"requireFitness"`
}

// DefaultQualityAttributes 是内置 7 项质量属性默认枚举（ISO/IEC 25010 精简集，AC-071-1）。
var DefaultQualityAttributes = []string{
	"Performance", "Reliability", "Security", "Modifiability",
	"Maintainability", "Usability", "Portability",
}

// UncategorizedQualityAttribute 是未声明 Attribute 且无法按默认分类归组时的分组名。
const UncategorizedQualityAttribute = "Uncategorized"

// AllowedQualityAttributes 返回内置 7 项默认枚举与 quality.attributes 的有序去重合并集合。
func AllowedQualityAttributes(cfg *Config) []string {
	out := append([]string{}, DefaultQualityAttributes...)
	if cfg != nil {
		for _, raw := range cfg.Quality.Attributes {
			if a := strings.TrimSpace(raw); a != "" && !slices.Contains(out, a) {
				out = append(out, a)
			}
		}
	}
	return out
}

// IsAllowedQualityAttribute 判断质量属性名是否在默认 7 项与 quality.attributes 合并集合内。
func IsAllowedQualityAttribute(attr string, cfg *Config) bool {
	attr = strings.TrimSpace(attr)
	return attr != "" && slices.Contains(AllowedQualityAttributes(cfg), attr)
}

// FitnessToken 是 Fitness 字段中的单个绑定条目（规则编号/前缀，或 manual (<原因>)）。
type FitnessToken struct {
	Raw, Reason, Rule string
	Manual, Malformed bool
}

// QualityScenario 是一条 NFR 的结构化质量场景与适应度函数绑定信息（ADR-043）。
type QualityScenario struct {
	ID, Title, File, Status, Priority, Type, Release string
	Line                                             int
	Attribute, EffectiveAttr                         string
	Stimulus, Environment, Response, RawFitness      string
	HasAttributeField, HasScenarioFields             bool
	HasFitnessField, Manual, ManualMalformed         bool
	ManualReason                                     string
	FitnessTokens                                    []FitnessToken
	ExplicitFitness, ImplicitFitness, AllFitness     []string
}

// MissingScenarioFields 返回 Stimulus/Environment/Response 中缺失或为空的字段名；三者均未声明时返回 nil。
func (qs QualityScenario) MissingScenarioFields() []string {
	if !qs.HasScenarioFields {
		return nil
	}
	var missing []string
	for _, kv := range [3][2]string{{"Stimulus", qs.Stimulus}, {"Environment", qs.Environment}, {"Response", qs.Response}} {
		if kv[1] == "" {
			missing = append(missing, kv[0])
		}
	}
	return missing
}

// HasFitnessBinding 判断该质量场景是否具备显式/隐式规则绑定或带非空原因的 manual 豁免。
func (qs QualityScenario) HasFitnessBinding() bool {
	return len(qs.AllFitness) > 0 || (qs.Manual && !qs.ManualMalformed)
}

// DefaultQualityAttribute 返回未声明显式 Attribute 时的默认分类归组（AC-071-4/B1，ADR-043）。
func DefaultQualityAttribute(attr, nfrType string) string {
	if a := strings.TrimSpace(attr); a != "" {
		return a
	}
	switch strings.TrimSpace(nfrType) {
	case "Scenario":
		return "Modifiability"
	case "Quantitative":
		return "Performance"
	default:
		return UncategorizedQualityAttribute
	}
}

// ParseQualityScenario 从单个 NFR 实体纯解析质量场景四元组、显式与隐式适应度绑定及默认归组。
func ParseQualityScenario(e *model.Entity) QualityScenario {
	if e == nil {
		return QualityScenario{}
	}
	attr, hasAttr := e.Field("Attribute")
	stim, hasStim := e.Field("Stimulus")
	env, hasEnv := e.Field("Environment")
	resp, hasResp := e.Field("Response")
	rawFit, hasFit := e.Field("Fitness")
	attr, stim, env, resp, rawFit = strings.TrimSpace(attr), strings.TrimSpace(stim), strings.TrimSpace(env), strings.TrimSpace(resp), strings.TrimSpace(rawFit)
	typ := strings.TrimSpace(e.Fields["Type"])

	qs := QualityScenario{
		ID: e.ID, Title: e.Title, File: e.File, Line: e.Line,
		Status: strings.TrimSpace(e.Fields["Status"]), Priority: strings.TrimSpace(e.Fields["Priority"]),
		Type: typ, Release: strings.TrimSpace(e.Fields["Release"]),
		Attribute: attr, HasAttributeField: hasAttr, EffectiveAttr: DefaultQualityAttribute(attr, typ),
		Stimulus: stim, Environment: env, Response: resp,
		HasScenarioFields: hasStim || hasEnv || hasResp,
		HasFitnessField:   hasFit, RawFitness: rawFit,
	}
	if rawFit != "" {
		qs.FitnessTokens = parseFitnessTokens(rawFit)
		for _, tok := range qs.FitnessTokens {
			if tok.Manual {
				qs.Manual = true
				if tok.Malformed {
					qs.ManualMalformed = true
				} else if qs.ManualReason == "" {
					qs.ManualReason = tok.Reason
				}
			} else if tok.Rule != "" && !slices.Contains(qs.ExplicitFitness, tok.Rule) {
				qs.ExplicitFitness = append(qs.ExplicitFitness, tok.Rule)
			}
		}
	}
	if strings.TrimSpace(e.Fields["Measure"]) != "" && strings.TrimSpace(e.Fields["Threshold"]) != "" {
		qs.ImplicitFitness = append(qs.ImplicitFitness, "perf.01")
	}
	if typ == "Scenario" {
		qs.ImplicitFitness = append(qs.ImplicitFitness, "arch.04", "arch.05")
	}
	for _, r := range append(append([]string{}, qs.ExplicitFitness...), qs.ImplicitFitness...) {
		if !slices.Contains(qs.AllFitness, r) {
			qs.AllFitness = append(qs.AllFitness, r)
		}
	}
	return qs
}

// QualityScenarios 提取快照中所有 PRD 文件的 NFR 质量场景，保持文档与行号顺序。
func QualityScenarios(s *Snapshot) []QualityScenario {
	if s == nil || s.Project == nil {
		return nil
	}
	var out []QualityScenario
	for _, d := range s.PRDDocs() {
		for _, e := range d.Entities {
			if e.Kind == "NFR" {
				out = append(out, ParseQualityScenario(e))
			}
		}
	}
	return out
}

// QualityGroup 表示按质量属性归组后的一组质量场景。
type QualityGroup struct {
	Attribute string
	Scenarios []QualityScenario
}

// GroupQualityScenarios 按允许属性 → 其余显式属性（字典序） → Uncategorized 确定性归组。
func GroupQualityScenarios(scenarios []QualityScenario, cfg *Config) []QualityGroup {
	byAttr := map[string][]QualityScenario{}
	for _, sc := range scenarios {
		a := sc.EffectiveAttr
		if a == "" {
			a = UncategorizedQualityAttribute
		}
		byAttr[a] = append(byAttr[a], sc)
	}
	var order, extra []string
	for _, a := range AllowedQualityAttributes(cfg) {
		if len(byAttr[a]) > 0 {
			order = append(order, a)
		}
	}
	for a := range byAttr {
		if !slices.Contains(order, a) && a != UncategorizedQualityAttribute {
			extra = append(extra, a)
		}
	}
	sort.Strings(extra)
	order = append(order, extra...)
	if len(byAttr[UncategorizedQualityAttribute]) > 0 && !slices.Contains(order, UncategorizedQualityAttribute) {
		order = append(order, UncategorizedQualityAttribute)
	}
	groups := make([]QualityGroup, 0, len(order))
	for _, a := range order {
		groups = append(groups, QualityGroup{Attribute: a, Scenarios: byAttr[a]})
	}
	return groups
}

func parseFitnessTokens(raw string) []FitnessToken {
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, raw[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, raw[start:])
	out := make([]FitnessToken, 0, len(parts))
	for _, p := range parts {
		tok := strings.TrimSpace(p)
		if tok == "" {
			continue
		}
		if isManualToken(tok) {
			reason, ok := parseManualReason(tok)
			out = append(out, FitnessToken{Raw: tok, Manual: true, Reason: reason, Malformed: !ok})
			continue
		}
		out = append(out, FitnessToken{Raw: tok, Rule: tok})
	}
	return out
}

func isManualToken(tok string) bool {
	if !strings.HasPrefix(tok, "manual") {
		return false
	}
	return len(tok) == len("manual") || tok[len("manual")] == ' ' || tok[len("manual")] == '\t' || tok[len("manual")] == '('
}

func parseManualReason(tok string) (string, bool) {
	rest := strings.TrimSpace(tok[len("manual"):])
	if !strings.HasPrefix(rest, "(") || !strings.HasSuffix(rest, ")") {
		return "", false
	}
	depth := 0
	for i := 0; i < len(rest); i++ {
		if rest[i] == '(' {
			depth++
		} else if rest[i] == ')' {
			depth--
			if depth == 0 && i != len(rest)-1 {
				return "", false
			}
		}
	}
	if depth != 0 {
		return "", false
	}
	inner := strings.TrimSpace(rest[1 : len(rest)-1])
	return inner, inner != ""
}
