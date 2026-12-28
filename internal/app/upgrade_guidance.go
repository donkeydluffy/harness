package app

import (
	"os"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type GuidanceItem struct {
	Path  string `json:"path"`
	Topic string `json:"topic"`
	Skill string `json:"skill"`
}

var (
	guidanceBadCollectLang = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\bcollect(?:\s+\[?--json\]?)*\s+\[?--lang(?:=|\b)`),
		regexp.MustCompile(`(?i)\bcheck\s+--lang(?:=|\s+)\S+\s+collect\b`),
		regexp.MustCompile(`(?i)\bharness\s+--lang(?:=|\s+)\S+\s+check\s+collect\b`),
	}
	guidanceNegLang     = regexp.MustCompile(`(?:不会|无需|不需要|不必|不允许|禁止|拒绝|不得|不可|不支持|不)(?:使用|传入|指定|接受|支持|启用)?\s*--lang`)
	guidanceNegRerun    = regexp.MustCompile(`(?:不会|无需|不需要|不必|不允许|禁止|拒绝|不得|不可|不支持|不)(?:重新|再次|再|会)?(?:执行|重跑|运行|触发)(?:测试|语言工具)`)
	guidancePosRun      = regexp.MustCompile(`(?:执行|重跑|运行|触发)(?:测试|语言工具)`)
	guidanceNegPipeline = regexp.MustCompile(`(?:不替代|并非|不是)流水线`)
	guidanceFinalCheck  = regexp.MustCompile(`harness\s+check\b`)
	guidanceSubCmd      = regexp.MustCompile(`^(?:integration|lint|unit|collect|smoke|mutation|perf)\b`)
)

func collectGuidanceSection(body string) string {
	if _, rest, ok := strings.Cut(body, "### 多语言 CI 汇总"); ok {
		if sec, _, found := strings.Cut(rest, "\n##"); found {
			return sec
		}
		return rest
	}
	return body
}

func checkShardVarRoles(body string) bool {
	if !strings.Contains(body, "HARNESS_SHARD_ID") || !strings.Contains(body, "HARNESS_SHARD_ROOT") {
		return false
	}
	isPipe := func(s string) bool {
		return strings.Contains(s, "流水线") && !guidanceNegPipeline.MatchString(s)
	}
	isRoot := func(s string) bool {
		return strings.Contains(s, "暂存") && strings.Contains(s, "根目录")
	}
	idOK, rootOK, swapped := false, false, false
	clean := strings.ReplaceAll(body, "`", "")
	for _, clause := range strings.FieldsFunc(clean, func(r rune) bool { return r == '。' || r == '；' || r == '，' || r == '\n' }) {
		hasID := strings.Contains(clause, "HARNESS_SHARD_ID")
		hasRoot := strings.Contains(clause, "HARNESS_SHARD_ROOT")
		switch {
		case hasID && !hasRoot:
			if isPipe(clause) {
				idOK = true
			}
			if isRoot(clause) {
				swapped = true
			}
		case hasRoot && !hasID:
			if isRoot(clause) {
				rootOK = true
			}
			if isPipe(clause) {
				swapped = true
			}
		case hasID && hasRoot:
			pID := strings.Index(clause, "HARNESS_SHARD_ID")
			pRoot := strings.Index(clause, "HARNESS_SHARD_ROOT")
			first, second := clause[:max(pID, pRoot)], clause[max(pID, pRoot):]
			if pID < pRoot {
				idOK = idOK || isPipe(first)
				rootOK = rootOK || isRoot(second)
				swapped = swapped || isRoot(first) || isPipe(second)
			} else {
				rootOK = rootOK || isRoot(first)
				idOK = idOK || isPipe(second)
				swapped = swapped || isPipe(first) || isRoot(second)
			}
		}
	}
	return idOK && rootOK && !swapped
}

func findStandaloneChecks(s string) []int {
	var pos []int
	for _, m := range guidanceFinalCheck.FindAllStringIndex(s, -1) {
		after := strings.TrimLeft(s[m[1]:], " \t")
		if strings.HasPrefix(after, "--lang") || guidanceSubCmd.MatchString(after) {
			continue
		}
		pos = append(pos, m[0])
	}
	return pos
}

func checkStepOrder(body string) bool {
	sec := strings.ReplaceAll(collectGuidanceSection(body), "`", "")
	if !strings.Contains(sec, "干净检出") {
		return false
	}
	if !strings.Contains(sec, "check collect --json") && !strings.Contains(sec, "check collect [--json]") {
		return false
	}
	idxCollect := strings.Index(sec, "harness check collect")
	if idxCollect < 0 {
		idxCollect = strings.Index(sec, "check collect")
	}
	idxSmoke := strings.Index(sec, "harness check smoke")
	if idxSmoke < 0 {
		idxSmoke = strings.Index(sec, "check smoke")
	}
	idxShardDir := strings.Index(sec, ".harness/session/shards/harness-reports-")
	idxProduce := -1
	for _, cmd := range []string{"check integration --lang", "check lint --lang", "check unit --lang"} {
		p := strings.Index(sec, cmd)
		if p < 0 {
			return false
		}
		if p > idxProduce {
			idxProduce = p
		}
	}
	if idxCollect < 0 || idxSmoke < 0 || idxShardDir < 0 {
		return false
	}
	if idxProduce >= idxCollect || idxShardDir >= idxCollect || idxSmoke <= idxCollect {
		return false
	}
	finalChecks := findStandaloneChecks(sec)
	hasAfterSmoke := false
	for _, p := range finalChecks {
		if p < idxCollect {
			return false // 不得在汇总之前出现最终全量 harness check
		}
		if p > idxSmoke {
			hasAfterSmoke = true
		}
	}
	return hasAfterSmoke
}

func checkCollectConstraints(body string) bool {
	clean := strings.ReplaceAll(body, "`", "")
	for _, re := range guidanceBadCollectLang {
		if re.MatchString(clean) {
			return false
		}
	}
	hasNegLang, hasNegRerun := false, false
	for _, clause := range strings.FieldsFunc(clean, func(r rune) bool { return r == '。' || r == '；' || r == '\n' }) {
		low := strings.ToLower(clause)
		if !strings.Contains(low, "collect") && !strings.Contains(clause, "汇总") &&
			!strings.Contains(clause, "它拒绝") && !strings.Contains(clause, "它支持") &&
			!strings.Contains(clause, "它允许") && !strings.Contains(clause, "它会") {
			continue
		}
		if guidanceNegLang.MatchString(clause) {
			hasNegLang = true
		}
		if guidanceNegRerun.MatchString(clause) {
			hasNegRerun = true
		}
		rest := guidanceNegRerun.ReplaceAllString(guidanceNegLang.ReplaceAllString(clause, ""), "")
		if strings.Contains(rest, "--lang") || guidancePosRun.MatchString(rest) {
			return false
		}
	}
	return hasNegLang && hasNegRerun
}

func guidanceTopics(body string) []string {
	var topics []string
	if !checkShardVarRoles(body) {
		topics = append(topics, "流水线标识与暂存根目录")
	}
	for _, token := range []string{".harness/session/shards/harness-reports-", "integration.manifest", "lint.manifest", "unit.manifest"} {
		if !strings.Contains(body, token) {
			topics = append(topics, "传输目录与清单")
			break
		}
	}
	if !checkStepOrder(body) {
		topics = append(topics, "汇总及验收步骤顺序")
	}
	if !strings.Contains(body, "重跑分片") && !strings.Contains(body, "重新运行分片") && !strings.Contains(body, "重新生成分片") {
		topics = append(topics, "失败恢复")
	}
	if !checkCollectConstraints(body) {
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
