package app

import (
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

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

func findSepPos(s, sep string, last bool) int {
	if sep != "并" {
		if last {
			return strings.LastIndex(s, sep)
		}
		return strings.Index(s, sep)
	}
	best := -1
	for off := 0; off < len(s); {
		i := strings.Index(s[off:], sep)
		if i < 0 {
			break
		}
		pos := off + i
		preR, _ := utf8.DecodeLastRuneInString(s[:pos])
		sufR, _ := utf8.DecodeRuneInString(s[pos+len(sep):])
		if !strings.ContainsRune("合归兼", preR) && !strings.ContainsRune("行非发列不且入存未无", sufR) {
			if !last {
				return pos
			}
			best = pos
		}
		off = pos + len(sep)
	}
	return best
}

func findDualVarBoundary(mid string, seps []string, last bool) (int, int) {
	bestIdx, bestLen := -1, 0
	for _, sep := range seps {
		idx := findSepPos(mid, sep, last)
		if idx < 0 {
			continue
		}
		if bestIdx < 0 || (!last && idx < bestIdx) || (last && idx > bestIdx) {
			bestIdx, bestLen = idx, len(sep)
		}
	}
	return bestIdx, bestLen
}

func splitDualVarSegments(clause string, p1, e1, p2, e2 int, hasRole func(string) bool) (string, string) {
	before, mid, after := clause[:p1], clause[e1:p2], clause[e2:]
	tier1 := []string{"并且", "以及", "且", "并", ",", ";", " and "}
	tier2 := []string{"和", "与", "及"}
	tier3 := []string{"、"}
	preNom := hasRole(before) && !hasRole(after)
	postNom := !hasRole(before) && hasRole(after)
	for _, tier := range [][]string{tier1, tier2, tier3} {
		if idx, n := findDualVarBoundary(mid, tier, postNom); idx >= 0 {
			return before + mid[:idx], mid[idx+n:] + after
		}
	}
	if preNom {
		return before, mid + after
	}
	return before + mid, after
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
	hasRole := func(s string) bool { return isPipe(s) || isRoot(s) }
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
			if pID < pRoot {
				first, second := splitDualVarSegments(clause, pID, pID+len("HARNESS_SHARD_ID"), pRoot, pRoot+len("HARNESS_SHARD_ROOT"), hasRole)
				idOK = idOK || isPipe(first)
				rootOK = rootOK || isRoot(second)
				swapped = swapped || isRoot(first) || isPipe(second)
			} else {
				first, second := splitDualVarSegments(clause, pRoot, pRoot+len("HARNESS_SHARD_ROOT"), pID, pID+len("HARNESS_SHARD_ID"), hasRole)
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
		if commandStage(s[m[1]:]) == 4 {
			pos = append(pos, m[0])
		}
	}
	return pos
}

func commandStage(rest string) int {
	rest = strings.TrimLeft(rest, " \t")
	for _, sep := range []string{"\n", "&&", "||", ";", "|", "`", "。", "，", "；", "、", "）", ")", "]", "\""} {
		if i := strings.Index(rest, sep); i >= 0 {
			rest = rest[:i]
		}
	}
	rest = strings.TrimSpace(rest)
	if rest == "" || rest[0] >= 0x80 {
		return 4
	}
	fields := strings.Fields(rest)
	tok := fields[0]
	switch tok {
	case "--json":
		if len(fields) == 1 || fields[1][0] >= 0x80 {
			return 4
		}
		return 0
	case "collect":
		return 2
	case "smoke":
		return 3
	case "integration", "lint", "unit":
		if strings.Contains(rest, "--lang") {
			return 1
		}
		return 0
	}
	if tok == "--lang" || strings.HasPrefix(tok, "--lang=") {
		if strings.Contains(rest, "collect") {
			return 2
		}
		if strings.Contains(rest, "integration") || strings.Contains(rest, "lint") || strings.Contains(rest, "unit") {
			return 1
		}
		return 0
	}
	return 0
}

func checkCommandSequenceOrder(body string) bool {
	fenceMark := ""
	bFirst, bPrev, crossPrev, pFirst, pPrev := 0, 0, 0, 0, 0
	scan := func(s string, first, prev *int) bool {
		for _, m := range guidanceFinalCheck.FindAllStringIndex(s, -1) {
			stage := commandStage(s[m[1]:])
			if stage == 0 {
				continue
			}
			if stage < *prev {
				return false
			}
			if *first == 0 {
				*first = stage
			}
			*prev = stage
		}
		return true
	}
	closeFence := func() bool {
		if bFirst > 0 {
			if crossPrev > 0 && bFirst > 1 && bFirst < crossPrev {
				return false
			}
			if bFirst <= 2 && bPrev == 4 {
				crossPrev = 0
			} else {
				crossPrev = bPrev
			}
		}
		bFirst, bPrev, fenceMark = 0, 0, ""
		return true
	}
	for _, line := range strings.Split(body, "\n") {
		trim := strings.TrimSpace(line)
		if fenceMark != "" {
			if strings.HasPrefix(trim, fenceMark) {
				if !closeFence() {
					return false
				}
				continue
			}
			if i := strings.Index(line, "#"); i >= 0 && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t') {
				line = line[:i]
			}
			if !scan(line, &bFirst, &bPrev) {
				return false
			}
			continue
		}
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			fenceMark, pFirst, pPrev = trim[:3], 0, 0
			continue
		}
		if trim == "" || strings.HasPrefix(trim, "#") {
			pFirst, pPrev = 0, 0
			if strings.HasPrefix(trim, "#") {
				crossPrev = 0
			}
			continue
		}
		if !scan(line, &pFirst, &pPrev) {
			return false
		}
		if pFirst > 0 && pFirst <= 2 && pPrev == 4 {
			pFirst, pPrev = 0, 0
		}
	}
	return fenceMark == "" || closeFence()
}

func checkStepOrder(body string) bool {
	if !checkCommandSequenceOrder(body) {
		return false
	}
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
		if p < idxSmoke {
			return false // 不得在汇总或 smoke 之前出现最终全量 harness check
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
