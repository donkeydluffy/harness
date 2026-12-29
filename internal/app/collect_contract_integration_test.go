package app_test

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/donkeydluffy/harness/internal/app"
)

// 只读每份契约对应的章节，避免别处对 collect 的引用掩盖入口缺失。
func contractSection(t *testing.T, file, heading string) string {
	t.Helper()
	_, section, ok := strings.Cut(readFile(t, "../..", file), "\n"+heading)
	if !ok {
		t.Fatalf("%s 缺少 %s", file, heading)
	}
	body, _, _ := strings.Cut(section, "\n"+strings.Fields(heading)[0]+" ")
	return body
}

var (
	helpKinds   = regexp.MustCompile(`(?m)^\s*check ([a-z|]+)((?: \[[^\]\n]+\])+)`)
	langCollect = regexp.MustCompile(`(?i)\bcollect\b(?:[ \t]+\[?--json\]?)?[ \t]+\[?--lang\b`)
)

func contractIssue(source, body string, perLang map[string]bool) string {
	if langCollect.MatchString(body) {
		return source + " 不支持 collect --lang"
	}
	// 限定每个汇总语句，先移除有明确否定关系的谓词，再检查正向声明。
	neg := regexp.MustCompile(`(?:不会|无需|不允许|不|禁止|拒绝)(?:使用|支持|重新|再|会)? *(?:--lang|(?:执行|重跑|运行)(?:测试|语言工具))`)
	runs := regexp.MustCompile(`(?:执行|重跑|运行)(?:测试|语言工具)`)
	for _, clause := range strings.FieldsFunc(body, func(r rune) bool { return r == '。' || r == '\n' }) {
		clean := strings.ReplaceAll(clause, "`", "")
		if !strings.Contains(strings.ToLower(clean), "collect") && !strings.HasPrefix(clean, "汇总") && !strings.Contains(clean, "整体汇总") && !strings.Contains(clean, "它拒绝") && !strings.Contains(clean, "它支持") {
			continue
		}
		clean = neg.ReplaceAllString(clean, "")
		if strings.Contains(clean, "--lang") {
			return source + " 汇总选项与 --lang 冲突"
		}
		if runs.MatchString(clean) {
			return source + " 汇总不得执行测试或语言工具"
		}
	}
	var required []string
	switch {
	case source == "help", strings.Contains(source, "IF-038"):
		kinds := map[string]bool{}
		if source == "help" {
			for _, m := range helpKinds.FindAllStringSubmatch(body, -1) {
				for _, kind := range strings.Split(m[1], "|") {
					if !strings.Contains(m[2], "--json") {
						return source + " 缺少 " + kind + " --json"
					}
					kinds[kind] = strings.Contains(m[2], "--lang")
				}
			}
		} else {
			_, decl, _ := strings.Cut(body, "var ToolKinds")
			decl, _, _ = strings.Cut(decl, "}")
			_, langs, _ := strings.Cut(body, "// lang ")
			langs, _, _ = strings.Cut(langs, "。")
			for _, m := range regexp.MustCompile(`"([a-z]+)"`).FindAllStringSubmatch(decl, -1) {
				kinds[m[1]] = strings.Contains(langs, m[1])
			}
			required = []string{"toolrun.Collect", "FLOW-44"}
		}
		for _, kind := range app.ToolKinds {
			lang, ok := kinds[kind]
			if !ok {
				return source + " 缺少 " + kind
			}
			if lang != perLang[kind] {
				return source + " 参数不一致 " + kind + " --lang"
			}
		}
		if len(kinds) != len(app.ToolKinds) {
			return source + " 检查种类不一致"
		}
	case strings.Contains(source, "FLOW-44"):
		required = []string{"Collect", "干净检出", "重新生成分片", "smoke", "IF-022", "单语言", "产品模式", "本地"}
	case strings.HasSuffix(source, ".yml"):
		var steps []string
		for _, m := range transportCommands.FindAllStringSubmatch(body, -1) {
			steps = append(steps, m[1])
		}
		var want []string
		for _, lang := range []string{"go", "python"} {
			for _, kind := range []string{"integration", "lint", "unit"} {
				want = append(want, "check "+kind+" --lang "+lang)
			}
		}
		want = append(want, "check collect", "check smoke", "check")
		if !slices.Equal(steps, want) {
			return fmt.Sprintf("%s 步骤不符，预期 %v，实际 %v", source, want, steps)
		}
		needs := "needs: [go, python]"
		if strings.Contains(source, "gitlab") {
			needs = "needs: [harness-go, harness-python]"
		}
		if !before(body, needs, "harness check collect") {
			return source + " 汇总缺少 " + needs
		}
		required = []string{shardRoot}
		id, root := "github.run_id", "github.workspace"
		if strings.Contains(source, "gitlab") {
			id, root = "CI_PIPELINE_ID", "CI_PROJECT_DIR"
		}
		for name, value := range map[string]string{"HARNESS_SHARD_ID": id, "HARNESS_SHARD_ROOT": root} {
			_, rest, _ := strings.Cut(body, name+":")
			line, _, _ := strings.Cut(rest, "\n")
			if !strings.Contains(line, value) {
				return source + " 错误绑定 " + name
			}
		}
	default:
		for _, kind := range []string{"integration", "lint", "unit"} {
			required = append(required, "check "+kind+" --lang", kind+".manifest")
		}
		required = append(required, "单语言", "本地")
	}
	if source == "help" || strings.Contains(source, "formats.md") || strings.HasSuffix(source, "/SKILL.md") || strings.Contains(source, "docs/lang/") {
		var id, root, swapped bool
		cleanBody := strings.ReplaceAll(body, "`", "")
		negPipe := regexp.MustCompile(`(?:不替代|并非|不是)流水线`)
		isPipe := func(s string) bool { return strings.Contains(s, "流水线") && !negPipe.MatchString(s) }
		isRoot := func(s string) bool { return strings.Contains(s, "暂存") && strings.Contains(s, "根目录") }
		hasRole := func(s string) bool { return isPipe(s) || isRoot(s) }
		findSep := func(s, sep string, last bool) int {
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
		splitDual := func(clause string, p1, e1, p2, e2 int) (string, string) {
			before, mid, after := clause[:p1], clause[e1:p2], clause[e2:]
			preNom := hasRole(before) && !hasRole(after)
			postNom := !hasRole(before) && hasRole(after)
			for _, tier := range [][]string{
				{"并且", "以及", "且", "并", ",", ";", " and "},
				{"和", "与", "及"},
				{"、"},
			} {
				best, bestLen := -1, 0
				for _, sep := range tier {
					idx := findSep(mid, sep, postNom)
					if idx >= 0 && (best < 0 || (!postNom && idx < best) || (postNom && idx > best)) {
						best, bestLen = idx, len(sep)
					}
				}
				if best >= 0 {
					return before + mid[:best], mid[best+bestLen:] + after
				}
			}
			if preNom {
				return before, mid + after
			}
			return before + mid, after
		}
		for _, clause := range strings.FieldsFunc(cleanBody, func(r rune) bool { return r == '。' || r == '；' || r == '，' || r == '\n' }) {
			hasID := strings.Contains(clause, "HARNESS_SHARD_ID")
			hasRoot := strings.Contains(clause, "HARNESS_SHARD_ROOT")
			switch {
			case hasID && !hasRoot:
				id = id || isPipe(clause)
				swapped = swapped || isRoot(clause)
			case hasRoot && !hasID:
				root = root || isRoot(clause)
				swapped = swapped || isPipe(clause)
			case hasID && hasRoot:
				pID, pRoot := strings.Index(clause, "HARNESS_SHARD_ID"), strings.Index(clause, "HARNESS_SHARD_ROOT")
				if pID < pRoot {
					first, second := splitDual(clause, pID, pID+len("HARNESS_SHARD_ID"), pRoot, pRoot+len("HARNESS_SHARD_ROOT"))
					id, root = id || isPipe(first), root || isRoot(second)
					swapped = swapped || isRoot(first) || isPipe(second)
				} else {
					first, second := splitDual(clause, pRoot, pRoot+len("HARNESS_SHARD_ROOT"), pID, pID+len("HARNESS_SHARD_ID"))
					root, id = root || isRoot(first), id || isPipe(second)
					swapped = swapped || isPipe(first) || isRoot(second)
				}
			}
		}
		if !id || !root || swapped {
			return source + " 未区分 HARNESS_SHARD_ID 和 HARNESS_SHARD_ROOT"
		}
		required = append(required, shardRoot+"harness-reports-<语言>/", "干净检出", "check collect", "--json")
		if !strings.Contains(body, "重跑分片") && !strings.Contains(body, "重新运行分片") && !strings.Contains(body, "重新生成分片") {
			return source + " 缺少 重跑分片"
		}
		if !strings.Contains(body, "check collect --json") && !strings.Contains(body, "check collect [--json]") {
			return source + " 缺少 collect --json"
		}
		sec := cleanBody
		if _, rest, ok := strings.Cut(cleanBody, "### 多语言 CI 汇总"); ok {
			sec, _, _ = strings.Cut(rest, "\n##")
		} else if _, rest, ok := strings.Cut(cleanBody, "**传输与汇总**"); ok {
			sec = rest
		}
		if !before(sec, shardRoot+"harness-reports-<语言>/", "harness check collect") {
			return source + " 步骤顺序错误：分片产出须在 harness check collect 之前"
		}
		if !before(sec, "harness check collect", "harness check smoke") {
			return source + " 步骤顺序错误：缺少 collect 后的 smoke"
		}
		checkRe := regexp.MustCompile(`harness\s+check\b`)
		stageOf := func(rest string) int {
			rest = strings.TrimLeft(rest, " \t")
			for _, sep := range []string{"\n", "&&", "||", ";", "|", "`", "。", "，", "；", "、", "）", ")", "]", "\""} {
				if i := strings.Index(rest, sep); i >= 0 {
					rest = rest[:i]
				}
			}
			if rest = strings.TrimSpace(rest); rest == "" || rest[0] >= 0x80 {
				return 4
			}
			f := strings.Fields(rest)
			switch f[0] {
			case "--json":
				if len(f) == 1 || f[1][0] >= 0x80 {
					return 4
				}
			case "collect":
				return 2
			case "smoke":
				return 3
			case "integration", "lint", "unit":
				if strings.Contains(rest, "--lang") {
					return 1
				}
			}
			return 0
		}
		fence, bF, bP, cross, pF, pP := "", 0, 0, 0, 0, 0
		scanOrder := func(line string, first, prev *int) bool {
			for _, m := range checkRe.FindAllStringIndex(line, -1) {
				if st := stageOf(line[m[1]:]); st > 0 {
					if st < *prev {
						return false
					}
					if *first == 0 {
						*first = st
					}
					*prev = st
				}
			}
			return true
		}
		closeFence := func() bool {
			if bF > 0 {
				if cross > 0 && bF > 1 && bF < cross {
					return false
				}
				if bF <= 2 && bP == 4 {
					cross = 0
				} else {
					cross = bP
				}
			}
			bF, bP, fence = 0, 0, ""
			return true
		}
		for _, line := range strings.Split(body, "\n") {
			trim := strings.TrimSpace(line)
			if fence != "" {
				if strings.HasPrefix(trim, fence) {
					if !closeFence() {
						return source + " 步骤顺序错误：代码块命令顺序倒置"
					}
					continue
				}
				if i := strings.Index(line, "#"); i >= 0 && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t') {
					line = line[:i]
				}
				if !scanOrder(line, &bF, &bP) {
					return source + " 步骤顺序错误：代码块命令顺序倒置"
				}
				continue
			}
			if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
				fence, pF, pP = trim[:3], 0, 0
				continue
			}
			if trim == "" || strings.HasPrefix(trim, "#") {
				pF, pP = 0, 0
				if strings.HasPrefix(trim, "#") {
					cross = 0
				}
				continue
			}
			if !scanOrder(line, &pF, &pP) {
				return source + " 步骤顺序错误：行内命令顺序倒置"
			}
			if pF > 0 && pF <= 2 && pP == 4 {
				pF, pP = 0, 0
			}
		}
		if fence != "" && !closeFence() {
			return source + " 步骤顺序错误：代码块命令顺序倒置"
		}
		idxSmoke := strings.Index(sec, "harness check smoke")
		hasFinalAfterSmoke := false
		for _, m := range checkRe.FindAllStringIndex(sec, -1) {
			if stageOf(sec[m[1]:]) == 4 {
				if m[0] < idxSmoke {
					return source + " 步骤顺序错误：最终 harness check 不得出现在 smoke 之前"
				}
				hasFinalAfterSmoke = true
			}
		}
		if !hasFinalAfterSmoke {
			return source + " 步骤顺序错误：缺少最终 harness check"
		}
	}
	for _, token := range required {
		if !strings.Contains(body, token) {
			return source + " 缺少 " + token
		}
	}
	return ""
}

func collectSources(t *testing.T) (map[string]string, map[string]bool) {
	t.Helper()
	const mod = "docs/architecture/modules/MOD-02-app.md"
	const flow = "docs/architecture/flows.md"
	const formats = "docs/architecture/formats.md"
	sources := map[string]string{
		"help":            r23MustRun(t, t.TempDir(), "help").Stdout,
		mod + "#IF-038":   contractSection(t, mod, "### IF-038 "),
		flow + "#FLOW-44": contractSection(t, flow, "### FLOW-44 "),
		formats + "#9":    contractSection(t, formats, "## 9. "),
	}
	perLang := map[string]bool{}
	for _, kind := range app.ToolKinds {
		r := runHarness(t, t.TempDir(), "check", kind, "--lang", "undeclared", "--json")
		switch {
		case r.Code == 2 && strings.Contains(r.Stderr, "undeclared 未在"):
			perLang[kind] = true
		case r.Code == 2 && strings.Contains(r.Stderr, kind+" 不支持 --lang"):
			perLang[kind] = false
		default:
			t.Fatalf("%s 参数探测失败 %+v", kind, r)
		}
	}
	for ci, path := range map[string]string{"github": r23CI, "gitlab": ".gitlab-ci.yml"} {
		dir := t.TempDir()
		r23Git(t, dir, "init", "-q", "-b", "main")
		initOK(t, dir, "--ci", ci, "--lang", "go,python", "--ci-version", "0.2.900")
		r23CommitAll(t, dir, "init")
		for _, stage := range []string{"init", "upgrade"} {
			if stage == "upgrade" {
				r23MustRun(t, dir, "upgrade", "--ci-version", "0.23.0")
			}
			for _, file := range []string{path, ".claude/skills/implement/SKILL.md", ".claude/skills/test/SKILL.md", "docs/lang/go.md", "docs/lang/python.md"} {
				sources[stage+"/"+ci+"/"+file] = readFile(t, dir, file)
			}
		}
	}
	files, err := filepath.Glob("../scaffold/templates/langs/*/files/docs/lang/*.md")
	if err != nil || len(files) == 0 {
		t.Fatal("语言模板缺失", err)
	}
	for _, file := range files {
		sources[filepath.ToSlash(file)] = readFile(t, ".", file)
	}
	return sources, perLang
}

func TestCollectContract_AC_106_2_N1(t *testing.T) {
	sources, langs := collectSources(t)
	for source, body := range sources {
		if issue := contractIssue(source, body, langs); issue != "" {
			t.Error(issue)
		}
	}
}

func TestCollectContract_AC_106_2_E1(t *testing.T) {
	sources, langs := collectSources(t)
	for source, body := range sources {
		// 每次仅改变一份内存副本，其他入口的正确说明不能抵消该错误。
		collect := regexp.MustCompile(`(?i)\bcollect\b`)
		changes := map[string]string{
			"collect": collect.ReplaceAllString(body, "removed"),
			"--lang":  collect.ReplaceAllString(body, "collect --lang go"),
		}
		if strings.Contains(body, "HARNESS_SHARD_ID") {
			changes["harness_shard_"] = strings.NewReplacer("HARNESS_SHARD_ID", "HARNESS_SHARD_ROOT", "HARNESS_SHARD_ROOT", "HARNESS_SHARD_ID").Replace(body)
		}
		for key, mutated := range changes {
			issue := contractIssue(source, mutated, langs)
			if !strings.HasPrefix(issue, source+" ") || !strings.Contains(strings.ToLower(strings.TrimPrefix(issue, source)), key) {
				t.Errorf("%s 未定位 %s，实际 %q", source, key, issue)
			}
		}
	}
}

func TestCollectPolarity_AC_112_1_E1_AC_112_1_B1(t *testing.T) {
	sources, langs := collectSources(t)
	collectCmdRe := regexp.MustCompile(`harness check collect(?: (?:\[--json\]|--json))?`)
	invChecked := 0
	for file, doc := range sources {
		check := func(changed, issue string) {
			t.Helper()
			got := contractIssue(file, changed, langs)
			if changed == doc || !strings.HasPrefix(got, file+" ") || !strings.Contains(got, issue) {
				t.Fatalf("%s %s: %q", file, issue, got)
			}
		}
		if strings.HasSuffix(file, ".yml") {
			check(strings.Replace(doc, "check collect", "check smoke", 1), "步骤")
			continue
		}
		for _, example := range []string{"harness check --lang go collect", "harness check collect --json --lang=go", "harness --lang=go check collect", "harness check collect 支持 --lang"} {
			check(doc+"\n"+example, "--lang")
		}
		for _, pair := range [][3]string{{"不支持", "支持", "--lang"}, {"拒绝 --lang", "支持 --lang", "--lang"}, {"不重跑测试", "会重跑测试", "测试"}, {"不运行语言工具", "运行语言工具", "测试"}, {"不执行测试", "执行测试", "测试"}, {"仅检查并还原文件", "同时执行测试并还原文件", "测试"}} {
			if strings.Contains(doc, pair[0]) {
				check(strings.Replace(doc, pair[0], pair[1], 1), pair[2])
			}
		}
		alt := strings.NewReplacer(
			"不支持", "禁止使用",
			"不重跑测试", "不会重新执行测试",
			"不运行语言工具", "无需运行语言工具",
			"重跑分片", "重新生成分片",
			"所有作业共用流水线标识 `HARNESS_SHARD_ID`。可选的 `HARNESS_SHARD_ROOT` 仅限定暂存分片的检出根目录。",
			"所有作业使用流水线标识 `HARNESS_SHARD_ID` 和暂存合并、校验分片的根目录 `HARNESS_SHARD_ROOT`。",
		).Replace(doc)
		if issue := contractIssue(file, alt, langs); issue != "" {
			t.Error(issue)
		}
		if strings.Contains(doc, "harness check collect") && strings.Contains(doc, shardRoot+"harness-reports-<语言>/") && strings.Contains(doc, "harness check smoke") {
			if issue := contractIssue(file, alt+"\n```bash\n# harness check\nharness check cfg.02\nharness check smoke\nharness check\n```\n", langs); issue != "" {
				t.Error(issue)
			}
			check(doc+"\n```bash\nharness check smoke\n```\n\n```bash\nharness check collect\n```\n", "步骤顺序")
			check(doc+"\n示例：`harness check` 再运行 `harness check smoke`。\n", "步骤顺序")
			collectTok := "harness check collect --json"
			for _, m := range collectCmdRe.FindAllString(doc, -1) {
				if strings.Contains(m, "--json") {
					collectTok = m
				}
			}
			inv := strings.ReplaceAll(doc, "harness check smoke", "__HARNESS_SWAP_SMOKE__")
			inv = collectCmdRe.ReplaceAllString(inv, "harness check smoke")
			inv = strings.ReplaceAll(inv, "__HARNESS_SWAP_SMOKE__", collectTok)
			check(inv, "步骤顺序")
			invChecked++
		}
	}
	if invChecked == 0 {
		t.Fatal("步骤顺序倒置变异未覆盖任何契约文档")
	}
}
