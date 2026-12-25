package app

import (
	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/workspace"
	"os"
	"strings"
)

type GuidanceItem struct {
	Path  string `json:"path"`
	Topic string `json:"topic"`
	Skill string `json:"skill"`
}

func guidanceTopics(body string) []string {
	var topics []string
	for _, group := range [][]string{
		{"流水线标识与暂存根目录", "HARNESS_SHARD_ID", "HARNESS_SHARD_ROOT"},
		{"传输目录与清单", ".harness/session/shards/harness-reports-", "integration.manifest", "lint.manifest", "unit.manifest"},
		{"汇总及验收", "check collect --json", "check smoke", "干净检出"},
		{"失败恢复", "重跑分片"},
	} {
		for _, word := range group[1:] {
			if !strings.Contains(body, word) {
				topics = append(topics, group[0])
				break
			}
		}
	}
	normalized := strings.NewReplacer("`", "", " ", "").Replace(body)
	if !strings.Contains(normalized, "不支持--lang") && !strings.Contains(normalized, "拒绝--lang") || !strings.Contains(normalized, "不重跑测试") && !strings.Contains(normalized, "不运行语言工具") || strings.Contains(normalized, "collect--lang") || strings.Contains(normalized, "会重跑测试") {
		topics = append(topics, "整体汇总拒绝 --lang 且不重跑测试")
	}
	return topics
}

func upgradeGuidance(root string, plan *scaffold.ManagedPlan) []GuidanceItem {
	if plan.Mode == "product" {
		return nil
	}
	cfg, e := workspace.LoadConfig(root + "/harness.json")
	if e != nil || len(cfg.Languages) < 2 {
		return nil
	}
	dir, e := os.OpenRoot(root)
	if e != nil {
		return nil
	}
	defer dir.Close()
	var skill, reference string
	for _, a := range plan.Actions {
		if !strings.HasSuffix(a.Path, "/implement/SKILL.md") && !strings.HasSuffix(a.Path, "/test/SKILL.md") {
			continue
		}
		switch a.Action {
		case scaffold.ActionConflict:
			reference = a.SidecarPath
		case scaffold.ActionSync, scaffold.ActionCreate, scaffold.ActionUpdate, scaffold.ActionMerge:
			if a.Action == scaffold.ActionMerge && len(guidanceTopics(string(a.Content))) != 0 {
				continue
			}
			skill = a.Path
		}
		if skill != "" {
			break
		}
	}
	if skill == "" {
		skill = reference
	}
	var items []GuidanceItem
	for _, lang := range cfg.Languages {
		p := "docs/lang/" + lang + ".md"
		b, e := dir.ReadFile(p)
		if e != nil {
			b = nil
		}
		for _, topic := range guidanceTopics(string(b)) {
			items = append(items, GuidanceItem{Path: p, Topic: topic, Skill: skill})
		}
	}
	return items
}
