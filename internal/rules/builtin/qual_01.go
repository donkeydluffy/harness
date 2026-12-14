package builtin

import (
	"encoding/json"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// qual01：校验 NFR 的 Fitness 绑定有效性（AC-071-2）：
// 引用已注册内置规则、至少匹配一条规则的前缀、harness.json 已登记自定义规则编号，或带括号内非空原因的 manual (<原因>)。
type qual01 struct{}

func (qual01) ID() string       { return "qual.01" }
func (qual01) Covers() []string { return []string{"AC-071-2"} }
func (qual01) Fix() string {
	return "将 Fitness 修改为已注册的内置规则编号/前缀、harness.json 的 rules 中已登记的自定义规则编号，或带括号内原因说明的 manual (<原因>)"
}

func (qual01) Check(s *workspace.Snapshot) []engine.Violation {
	known := knownFitnessRuleIDs(s)
	var out []engine.Violation
	for _, e := range requirements(s) {
		if e.Kind != "NFR" || workspace.Removed(e) {
			continue
		}
		qs := workspace.ParseQualityScenario(e)
		for _, tok := range qs.FitnessTokens {
			if tok.Manual {
				if tok.Malformed {
					out = append(out, at(e, "%s 的 Fitness 声明了 manual 但缺少括号内非空原因说明（应写作 manual (<原因>)）", e.ID))
				}
				continue
			}
			if !matchesKnownRule(tok.Rule, known) {
				out = append(out, at(e, "%s 的 Fitness 引用了未知规则或前缀 %q（既非内置规则，也未在 harness.json 的 rules 中登记）", e.ID, tok.Rule))
			}
		}
	}
	return out
}

func knownFitnessRuleIDs(s *workspace.Snapshot) map[string]bool {
	known := map[string]bool{"cfg.02": true}
	for _, r := range Rules() {
		known[r.ID()] = true
	}
	for _, id := range engine.IDs() {
		known[id] = true
	}
	if s.Config != nil {
		for _, raw := range s.Config.Rules {
			var def struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(raw, &def); err == nil {
				if id := strings.TrimSpace(def.ID); id != "" {
					known[id] = true
				}
			}
		}
	}
	return known
}

func matchesKnownRule(item string, known map[string]bool) bool {
	if strings.Contains(item, ".") {
		return known[item]
	}
	singular := strings.TrimSuffix(item, "s")
	for id := range known {
		if strings.HasPrefix(id, item+".") || (strings.HasSuffix(item, "s") && strings.HasPrefix(id, singular+".")) {
			return true
		}
	}
	return false
}
