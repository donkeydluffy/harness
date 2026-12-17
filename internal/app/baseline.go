package app

import (
	"fmt"
	"path/filepath"
	"sort"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// RuleCount 描述存量盘点中单条规则的违规统计及是否允许冻结进违规基线（IF-082）。
type RuleCount struct {
	Rule      string `json:"rule"`
	Count     int    `json:"count"`
	Freezable bool   `json:"freezable"`
}

// MigrateScanReport 是老工程渐进式迁移的只读存量盘点报告（IF-082，AC-079-1）。
type MigrateScanReport struct {
	Languages       []string    `json:"languages"`
	SourceCount     int         `json:"sourceCount"`
	TotalViolations int         `json:"totalViolations"`
	FreezableCount  int         `json:"freezableCount"`
	RedlineCount    int         `json:"redlineCount"`
	Rules           []RuleCount `json:"rules"`
}

// BaselineResult 描述违规基线冻结或单向收缩的统计结果（IF-082，AC-079-1）。
type BaselineResult struct {
	File    string `json:"file"`
	Before  int    `json:"before"`
	After   int    `json:"after"`
	Removed int    `json:"removed"`
}

// productModeRules 是独立产品模式（mode: "product"）在未显式指定规则列表时自动运行的产品层规则集合（AC-080-1）。
var productModeRules = []string{"prd", "qual", "term", "ui", "approve", "cfg.01", "cfg.02", "ci.01"}

// MigrateScan 对目标仓库执行只读存量盘点，输出语言分布、源文件数及按规则区分可冻结噪音与不可冻结红线的违规统计（IF-082）。
//
// harness:IF-082
func MigrateScan(root string) (MigrateScanReport, error) {
	registerRules()
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		return MigrateScanReport{}, err
	}
	rep, err := runRawCheck(s)
	if err != nil {
		return MigrateScanReport{}, err
	}
	langSet := map[string]bool{}
	for _, l := range s.Config.Languages {
		if l != "" {
			langSet[l] = true
		}
	}
	for _, sf := range s.Sources {
		if sf.Lang != nil && sf.Lang.Name() != "" {
			langSet[sf.Lang.Name()] = true
		}
	}
	langs := make([]string, 0, len(langSet))
	for l := range langSet {
		langs = append(langs, l)
	}
	sort.Strings(langs)

	allow := lock.AllowlistedBaselineRules()
	counts := map[string]int{}
	for _, v := range rep.Violations {
		counts[v.Rule]++
	}
	rules := make([]RuleCount, 0, len(counts))
	total, freezable, redline := 0, 0, 0
	for id, n := range counts {
		ok := allow[id]
		rules = append(rules, RuleCount{Rule: id, Count: n, Freezable: ok})
		total += n
		if ok {
			freezable += n
		} else {
			redline += n
		}
	}
	sort.Slice(rules, func(i, j int) bool { return rules[i].Rule < rules[j].Rule })
	return MigrateScanReport{
		Languages:       langs,
		SourceCount:     len(s.Sources),
		TotalViolations: total,
		FreezableCount:  freezable,
		RedlineCount:    redline,
		Rules:           rules,
	}, nil
}

// BaselineFreeze 仅将 10 条允许冻结噪音规则的当前违规指纹确定性写入 .harness/baseline.json，绝不写入核心红线规则（IF-082）。
func BaselineFreeze(root string) (BaselineResult, error) {
	registerRules()
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		return BaselineResult{}, err
	}
	rep, err := runRawCheck(s)
	if err != nil {
		return BaselineResult{}, err
	}
	before := 0
	if s.Baseline != nil {
		before = len(s.Baseline.Entries)
	}
	allow := lock.AllowlistedBaselineRules()
	var entries []lock.BaselineEntry
	for _, v := range rep.Violations {
		if !allow[v.Rule] {
			continue
		}
		entries = append(entries, lock.BaselineEntry{
			Rule:        v.Rule,
			File:        v.File,
			Message:     v.Msg,
			Fingerprint: lock.Fingerprint(v.Rule, v.File, v.Msg),
		})
	}
	out := &lock.Baseline{Version: lock.BaselineVersion, Entries: entries}
	target := filepath.Join(root, filepath.FromSlash(lock.BaselineFile))
	if err := out.WriteBaseline(target); err != nil {
		return BaselineResult{}, err
	}
	written, err := lock.ReadBaseline(target)
	if err != nil {
		return BaselineResult{}, err
	}
	after := 0
	if written != nil {
		after = len(written.Entries)
	}
	removed := 0
	if before > after {
		removed = before - after
	}
	return BaselineResult{File: lock.BaselineFile, Before: before, After: after, Removed: removed}, nil
}

// BaselineShrink 对照当前原始检查结果从 .harness/baseline.json 单向移除已消除条目，绝不新增条目（IF-082）。
func BaselineShrink(root string) (BaselineResult, error) {
	registerRules()
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		return BaselineResult{}, err
	}
	if s.Baseline == nil {
		return BaselineResult{}, fmt.Errorf("未找到违规基线文件 %s，无需收缩", lock.BaselineFile)
	}
	rep, err := runRawCheck(s)
	if err != nil {
		return BaselineResult{}, err
	}
	allow := lock.AllowlistedBaselineRules()
	active := map[string]bool{}
	for _, v := range rep.Violations {
		if !allow[v.Rule] {
			continue
		}
		active[v.Rule+"\x00"+lock.Fingerprint(v.Rule, v.File, v.Msg)] = true
	}
	before := len(s.Baseline.Entries)
	var kept []lock.BaselineEntry
	for _, e := range s.Baseline.Entries {
		if !allow[e.Rule] {
			continue // 同时清理误写入基线的非白名单红线条目
		}
		if active[e.Rule+"\x00"+e.Fingerprint] {
			kept = append(kept, e)
		}
	}
	out := &lock.Baseline{Version: lock.BaselineVersion, Entries: kept}
	target := filepath.Join(root, filepath.FromSlash(lock.BaselineFile))
	if err := out.WriteBaseline(target); err != nil {
		return BaselineResult{}, err
	}
	written, err := lock.ReadBaseline(target)
	if err != nil {
		return BaselineResult{}, err
	}
	after := 0
	if written != nil {
		after = len(written.Entries)
	}
	return BaselineResult{File: lock.BaselineFile, Before: before, After: after, Removed: before - after}, nil
}

// runRawCheck 运行全部未经过基线过滤的规则，供 MigrateScan / BaselineFreeze / BaselineShrink 使用。
func runRawCheck(s *workspace.Snapshot) (engine.Report, error) {
	var sel engine.Selector
	if s.Config.IsProductMode() {
		sel = selector(productModeRules)
	}
	rules, bad := projectRules(s)
	rep := engine.Run(s, sel)
	if len(rep.Errors) > 0 {
		return rep, rep.Errors[0]
	}
	runProject(s, sel, rules, bad, &rep)
	return rep, nil
}

// filterBaseline 对 Check 结果应用违规基线过滤：
// 1. 仅允许 10 条白名单存量噪音规则享受豁免，红线规则（prd.*、task.*、commit.*、if.05、approve.* 等）永不豁免（AC-079-1/E1）；
// 2. Clean-as-You-Code：违规落在当前工作区相对 HEAD 新增或修改的行号范围内时不豁免（AC-079-2/N1）。
func filterBaseline(s *workspace.Snapshot, rep *engine.Report) {
	if s == nil || s.Baseline == nil || len(s.Baseline.Entries) == 0 || len(rep.Violations) == 0 {
		return
	}
	allow := lock.AllowlistedBaselineRules()
	frozen := make(map[string]bool, len(s.Baseline.Entries))
	for _, e := range s.Baseline.Entries {
		if allow[e.Rule] {
			frozen[e.Rule+"\x00"+e.Fingerprint] = true
		}
	}
	if len(frozen) == 0 {
		return
	}
	var changed map[string]map[int]bool
	var kept []engine.Violation
	for _, v := range rep.Violations {
		if allow[v.Rule] && frozen[v.Rule+"\x00"+lock.Fingerprint(v.Rule, v.File, v.Msg)] {
			if changed == nil {
				changed = s.ChangedLines()
			}
			normFile := filepath.ToSlash(v.File)
			if v.Line > 0 && changed[normFile][v.Line] {
				kept = append(kept, v)
				continue
			}
			continue
		}
		kept = append(kept, v)
	}
	rep.Violations = kept
}
