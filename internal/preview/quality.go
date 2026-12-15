package preview

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/custom"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type qualityView struct {
	Groups     []qualityGroup `json:"groups"`
	TotalCount int            `json:"totalCount"`
	Counts     map[string]int `json:"counts"`
}

type qualityGroup struct {
	Attribute string        `json:"attribute"`
	Items     []qualityItem `json:"items"`
}

type qualityItem struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Priority    string   `json:"priority"`
	Type        string   `json:"type"`
	Attribute   string   `json:"attribute"`
	Stimulus    string   `json:"stimulus,omitempty"`
	Environment string   `json:"environment,omitempty"`
	Response    string   `json:"response,omitempty"`
	Fitness     []string `json:"fitness"`
	Implicit    []string `json:"implicit,omitempty"`
	Manual      string   `json:"manual,omitempty"`
	Status      string   `json:"status"`
	StatusLabel string   `json:"statusLabel"`
	Details     []string `json:"details,omitempty"`
}

var qualStatusLabels = map[string]string{
	"pass": "✓ 通过 (pass)", "warn": "▲ 告警 (warn)", "fail": "✕ 失败 (fail)",
	"manual": "◎ 人工豁免 (manual)", "unbound": "○ 未绑定 (unbound)",
}

func buildQualityView(s *workspace.Snapshot) qualityView {
	scenarios := activeQualityScenarios(s)
	ruleStatus, ruleDetails, knownCustom := evalQualityRules(s, scenarios)
	allKnown := append(append([]string{}, engine.IDs()...), knownCustom...)
	sort.Strings(allKnown)
	groups := workspace.GroupQualityScenarios(scenarios, s.Config)
	v := qualityView{Groups: make([]qualityGroup, 0, len(groups)), Counts: map[string]int{}}
	for _, g := range groups {
		items := make([]qualityItem, 0, len(g.Scenarios))
		for _, sc := range g.Scenarios {
			st, det := evalScenarioStatus(sc, allKnown, ruleStatus, ruleDetails)
			fit := sc.AllFitness
			if fit == nil {
				fit = []string{}
			}
			items = append(items, qualityItem{
				ID: sc.ID, Title: sc.Title, Priority: sc.Priority, Type: sc.Type, Attribute: g.Attribute,
				Stimulus: sc.Stimulus, Environment: sc.Environment, Response: sc.Response,
				Fitness: fit, Implicit: sc.ImplicitFitness, Manual: sc.ManualReason,
				Status: st, StatusLabel: qualStatusLabels[st], Details: det,
			})
			v.TotalCount++
			v.Counts[st]++
		}
		v.Groups = append(v.Groups, qualityGroup{Attribute: g.Attribute, Items: items})
	}
	return v
}

func activeQualityScenarios(s *workspace.Snapshot) []workspace.QualityScenario {
	current := 0
	if idx := s.Doc(workspace.PRDIndex); idx != nil {
		current, _ = strconv.Atoi(idx.Header["Current-Release"])
	}
	inRel := func(raw string) bool {
		rel, err := strconv.Atoi(raw)
		return err != nil || current <= 0 || rel <= current
	}
	replaced := map[string]bool{}
	for _, d := range s.PRDDocs() {
		for _, e := range d.Entities {
			if (e.Kind == "FR" || e.Kind == "NFR") && e.Fields["Status"] == "Active" && inRel(e.Fields["Release"]) {
				for _, id := range e.List("Replaces") {
					replaced[id] = true
				}
			}
		}
	}
	var out []workspace.QualityScenario
	for _, sc := range workspace.QualityScenarios(s) {
		if sc.Status == "Active" && !replaced[sc.ID] && inRel(sc.Release) {
			out = append(out, sc)
		}
	}
	return out
}

func matchRuleTok(tokens []string, id string) bool {
	for _, tok := range tokens {
		if strings.Contains(tok, ".") {
			if tok == id {
				return true
			}
		} else if strings.HasPrefix(id, tok+".") || strings.HasPrefix(id, strings.TrimSuffix(tok, "s")+".") {
			return true
		}
	}
	return false
}

func evalQualityRules(s *workspace.Snapshot, scenarios []workspace.QualityScenario) (map[string]string, map[string][]string, []string) {
	var tokens, customIDs []string
	for _, sc := range scenarios {
		for _, r := range sc.AllFitness {
			if !slices.Contains(tokens, r) {
				tokens = append(tokens, r)
			}
		}
	}
	status, details := map[string]string{}, map[string][]string{}
	customRules, customBad := custom.Load(s, engine.IDs())
	for _, r := range customRules {
		customIDs = append(customIDs, r.ID())
	}
	for _, v := range customBad {
		if v.Rule != "" && !slices.Contains(customIDs, v.Rule) {
			customIDs = append(customIDs, v.Rule)
		}
	}
	if len(tokens) == 0 {
		return status, details, customIDs
	}
	add := func(rule, st, msg string) {
		if st == "fail" || (st == "warn" && status[rule] != "fail") || status[rule] == "" {
			status[rule] = st
		}
		if msg != "" {
			details[rule] = append(details[rule], fmt.Sprintf("[%s] %s", rule, msg))
		}
	}
	var bsel engine.Selector
	for _, id := range engine.IDs() {
		if matchRuleTok(tokens, id) {
			bsel.IDs = append(bsel.IDs, id)
		}
	}
	if len(bsel.IDs) > 0 {
		rep := engine.Run(s, bsel)
		for _, id := range rep.Ran {
			add(id, "pass", "")
		}
		for _, v := range rep.Warnings {
			add(v.Rule, "warn", v.Msg)
		}
		for _, v := range rep.Violations {
			add(v.Rule, "fail", v.Msg)
		}
		for _, err := range rep.Errors {
			matched := false
			for _, id := range bsel.IDs {
				if strings.Contains(err.Error(), "规则 "+id+" ") {
					add(id, "fail", err.Error())
					matched = true
				}
			}
			if !matched {
				for _, id := range bsel.IDs {
					add(id, "fail", err.Error())
				}
			}
		}
	}
	for _, v := range customBad {
		if matchRuleTok(tokens, v.Rule) {
			add(v.Rule, "fail", v.Msg)
		}
	}
	for _, r := range customRules {
		if !matchRuleTok(tokens, r.ID()) {
			continue
		}
		if cr, ok := r.(*custom.Rule); ok && cr.Def.Kind == "command" {
			add(r.ID(), "warn", "外部命令规则未在离线质量树中执行")
		} else if vs := r.Check(s); len(vs) == 0 {
			add(r.ID(), "pass", "")
		} else {
			for _, v := range vs {
				st := "fail"
				if v.Warn {
					st = "warn"
				}
				add(r.ID(), st, v.Msg)
			}
		}
	}
	return status, details, customIDs
}

func evalScenarioStatus(sc workspace.QualityScenario, allKnown []string, ruleStatus map[string]string, ruleDetails map[string][]string) (string, []string) {
	if len(sc.AllFitness) == 0 {
		if sc.Manual && !sc.ManualMalformed {
			return "manual", nil
		}
		return "unbound", nil
	}
	agg, details, seen := "pass", []string(nil), map[string]bool{}
	for _, tok := range sc.AllFitness {
		matched := 0
		for _, id := range allKnown {
			if !matchRuleTok([]string{tok}, id) {
				continue
			}
			matched++
			if !seen[id] {
				seen[id] = true
				if ruleStatus[id] == "fail" || (ruleStatus[id] == "warn" && agg != "fail") {
					agg = ruleStatus[id]
				}
				details = append(details, ruleDetails[id]...)
			}
		}
		if matched == 0 {
			agg, details = "fail", append(details, fmt.Sprintf("[%s] 未注册的适应度规则", tok))
		}
	}
	return agg, details
}
