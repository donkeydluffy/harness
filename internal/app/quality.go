package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/custom"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// QualityTreeReport 是 IF-069 QualityTree 的 JSON 输出结构（ADR-043）。
type QualityTreeReport struct {
	Groups []QualityTreeGroup `json:"groups"`
}

// QualityTreeGroup 是按质量属性分组的一组质量场景。
type QualityTreeGroup struct {
	Attribute string            `json:"attribute"`
	Items     []QualityTreeItem `json:"items"`
}

// QualityTreeItem 是一条质量场景及其适应度函数守护状态（pass / warn / fail / manual / unbound）。
type QualityTreeItem struct {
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
	Details     []string `json:"details,omitempty"`
}

// QualityTree 加载项目快照并仅对 NFR 绑定的规则子集运行确定性检查，输出按质量属性分组的质量场景树（IF-069）。
//
// harness:IF-069
func QualityTree(root, format string) ([]byte, error) {
	if format != "md" && format != "json" {
		return nil, fmt.Errorf("不支持的格式 %q，支持：%s", format, strings.Join(TraceFormats, ", "))
	}
	registerRules()
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		return nil, err
	}
	rep, err := buildQualityTree(s)
	if err != nil {
		return nil, err
	}
	if format == "json" {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		err = enc.Encode(rep)
		return buf.Bytes(), err
	}
	return []byte(formatQualityTreeMD(rep)), nil
}

func buildQualityTree(s *workspace.Snapshot) (QualityTreeReport, error) {
	scenarios := activeInScopeScenarios(s)
	ruleStatus, ruleDetails, knownCustom, err := evalBoundFitnessRules(s, scenarios)
	if err != nil {
		return QualityTreeReport{}, err
	}
	allKnown := append(append([]string{}, engine.IDs()...), knownCustom...)
	sort.Strings(allKnown)
	groups := workspace.GroupQualityScenarios(scenarios, s.Config)
	out := QualityTreeReport{Groups: make([]QualityTreeGroup, 0, len(groups))}
	for _, g := range groups {
		items := make([]QualityTreeItem, 0, len(g.Scenarios))
		for _, sc := range g.Scenarios {
			st, det := scenarioStatus(sc, allKnown, ruleStatus, ruleDetails)
			fit := sc.AllFitness
			if fit == nil {
				fit = []string{}
			}
			items = append(items, QualityTreeItem{
				ID: sc.ID, Title: sc.Title, Priority: sc.Priority, Type: sc.Type, Attribute: g.Attribute,
				Stimulus: sc.Stimulus, Environment: sc.Environment, Response: sc.Response,
				Fitness: fit, Implicit: sc.ImplicitFitness, Manual: sc.ManualReason, Status: st, Details: det,
			})
		}
		out.Groups = append(out.Groups, QualityTreeGroup{Attribute: g.Attribute, Items: items})
	}
	return out, nil
}

func activeInScopeScenarios(s *workspace.Snapshot) []workspace.QualityScenario {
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

func evalBoundFitnessRules(s *workspace.Snapshot, scenarios []workspace.QualityScenario) (map[string]string, map[string][]string, []string, error) {
	var tokens, customIDs []string
	for _, sc := range scenarios {
		for _, r := range sc.AllFitness {
			if !slices.Contains(tokens, r) {
				tokens = append(tokens, r)
			}
		}
	}
	sel, status, details := selector(tokens), map[string]string{}, map[string][]string{}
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
		return status, details, customIDs, nil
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
		if selected(sel, id) {
			bsel.IDs = append(bsel.IDs, id)
		}
	}
	if len(bsel.IDs) > 0 {
		rep := engine.Run(s, bsel)
		if len(rep.Errors) > 0 {
			return nil, nil, nil, rep.Errors[0]
		}
		for _, id := range rep.Ran {
			add(id, "pass", "")
		}
		for _, v := range rep.Warnings {
			add(v.Rule, "warn", v.Msg)
		}
		for _, v := range rep.Violations {
			add(v.Rule, "fail", v.Msg)
		}
	}
	for _, v := range customBad {
		if selected(sel, v.Rule) {
			add(v.Rule, "fail", v.Msg)
		}
	}
	for _, r := range customRules {
		if !selected(sel, r.ID()) {
			continue
		}
		if cr, ok := r.(*custom.Rule); ok && cr.Def.Kind == "command" {
			add(r.ID(), "warn", "外部命令规则未在离线质量树中执行")
		} else if vs := check(r, s); len(vs) == 0 {
			add(r.ID(), "pass", "")
		} else {
			for _, v := range vs {
				add(r.ID(), "fail", v.Msg)
			}
		}
	}
	return status, details, customIDs, nil
}

func scenarioStatus(sc workspace.QualityScenario, allKnown []string, ruleStatus map[string]string, ruleDetails map[string][]string) (string, []string) {
	if len(sc.AllFitness) == 0 {
		if sc.Manual && !sc.ManualMalformed {
			return "manual", nil
		}
		return "unbound", nil
	}
	agg, details, seen := "pass", []string(nil), map[string]bool{}
	for _, tok := range sc.AllFitness {
		one, matched := selector([]string{tok}), 0
		for _, id := range allKnown {
			if !selected(one, id) {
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

func formatQualityTreeMD(rep QualityTreeReport) string {
	var b strings.Builder
	b.WriteString("# 质量场景树\n")
	if len(rep.Groups) == 0 {
		return b.String() + "\n（无纳入范围的 Active 非功能需求）\n"
	}
	labels := map[string]string{"pass": "通过 (pass)", "warn": "告警 (warn)", "fail": "失败 (fail)", "manual": "人工豁免 (manual)", "unbound": "未绑定 (unbound)"}
	for _, g := range rep.Groups {
		fmt.Fprintf(&b, "\n## %s\n\n| NFR | 标题 | 优先级 | 刺激源 / 环境 / 响应 | 适应度函数 | 状态 |\n|---|---|---|---|---|---|\n", g.Attribute)
		for _, it := range g.Items {
			quad, fit := "—", strings.Join(it.Fitness, ", ")
			if it.Stimulus != "" || it.Environment != "" || it.Response != "" {
				quad = fmt.Sprintf("刺激:%s / 环境:%s / 响应:%s", it.Stimulus, it.Environment, it.Response)
			}
			if fit == "" {
				fit = "未绑定"
				if it.Manual != "" {
					fit = "manual (" + it.Manual + ")"
				}
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n", it.ID, it.Title, it.Priority, quad, fit, labels[it.Status])
		}
	}
	return b.String()
}
