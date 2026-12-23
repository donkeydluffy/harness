package scaffold

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/donkeydluffy/harness/internal/rules/builtin"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/toolrun"
	"github.com/donkeydluffy/harness/internal/workspace"
)

var registerOnce sync.Once

func registerRules() {
	registerOnce.Do(func() {
		for _, r := range builtin.Rules() {
			engine.Register(r)
		}
	})
}

// frontmatter 返回 SKILL.md 开头 --- 之间的 key: value。
func frontmatter(src string) map[string]string {
	out := map[string]string{}
	if !strings.HasPrefix(src, "---\n") {
		return out
	}
	body, _, ok := strings.Cut(src[4:], "\n---\n")
	if !ok {
		return out
	}
	for _, l := range strings.Split(body, "\n") {
		if k, v, ok := strings.Cut(l, ":"); ok {
			out[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out
}

// skillProblems 检查每个 skill 声明 name、description 与结束前运行的 harness check 子命令，
// 且子命令中的每个选择器至少选中一条已注册规则（AC-016-1）。
func skillProblems(fsys fs.FS) []string {
	registerRules()
	var out []string
	matches, _ := fs.Glob(fsys, "*/SKILL.md")
	if len(matches) == 0 {
		return []string{"没有任何 skill"}
	}
	for _, m := range matches {
		b, _ := fs.ReadFile(fsys, m)
		fm := frontmatter(string(b))
		if fm["name"] != path.Dir(m) || fm["description"] == "" {
			out = append(out, m+"：frontmatter 缺少 name（应为目录名）或 description")
		}
		check, ok := strings.CutPrefix(fm["check"], "harness check")
		if !ok {
			out = append(out, m+"：frontmatter 缺少 check: harness check …")
			continue
		}
		for _, sel := range strings.Fields(check) {
			if !isRule(sel) {
				out = append(out, fmt.Sprintf("%s：check 中的 %q 没有选中任何规则", m, sel))
			}
		}
	}
	return out
}

func isRule(sel string) bool {
	for _, id := range engine.IDs() {
		if id == sel || strings.HasPrefix(id, sel+".") {
			return true
		}
	}
	return false
}

func skillsFS(t *testing.T) fs.FS {
	t.Helper()
	sub, err := fs.Sub(templates, "templates/skills")
	if err != nil {
		t.Fatal(err)
	}
	return sub
}

func skill(t *testing.T, name string) string {
	t.Helper()
	b, err := fs.ReadFile(skillsFS(t), name+"/SKILL.md")
	if err != nil {
		t.Fatalf("缺少 %s skill：%v", name, err)
	}
	return string(b)
}

// ---- AC-016-1 skill 声明结束前的检查 ----

func TestSkills_AC_016_1_N1(t *testing.T) {
	if p := skillProblems(skillsFS(t)); len(p) > 0 {
		t.Fatal(strings.Join(p, "\n"))
	}
}

func TestSkills_AC_016_1_E1(t *testing.T) {
	fsys := fstest.MapFS{
		"plan/SKILL.md":  {Data: []byte("---\nname: plan\ndescription: x\n---\n正文\n")},
		"build/SKILL.md": {Data: []byte("---\nname: build\ndescription: x\ncheck: harness check nosuch\n---\n")},
	}
	p := strings.Join(skillProblems(fsys), "\n")
	if !strings.Contains(p, "plan/SKILL.md：frontmatter 缺少 check") || !strings.Contains(p, `"nosuch" 没有选中任何规则`) {
		t.Fatalf("问题清单：%s", p)
	}
}

// ---- AC-016-2 测试 skill 的命名约定 ----

var exampleRow = regexp.MustCompile("(?m)^\\| (\\w+) \\| `([^`]+)` \\| `([^`]+)` \\|$")

func TestSkills_AC_016_2_N1(t *testing.T) {
	src := skill(t, "test")
	if !strings.Contains(src, "`AC-001-1/N1` 写作 `AC_001_1_N1`") {
		t.Fatal("测试 skill 缺少按用例编号命名测试的约定")
	}
	rows := exampleRow.FindAllStringSubmatch(src, -1)
	var langs []string
	for _, r := range rows {
		langs = append(langs, r[1])
	}
	if strings.Join(langs, ",") != "go,typescript,python,java,cpp" {
		t.Fatalf("测试 skill 的示例应覆盖全部语言：%v", langs)
	}
}

// testFile 按语言生成声明了测试 name 的集成测试文件内容。
var testFile = map[string]string{
	"go":         "package order\n\nimport \"testing\"\n\nfunc %s(t *testing.T) {}\n",
	"typescript": "test('%s', () => {});\n",
	"python":     "def %s():\n    pass\n",
	"java":       "class OrderIT {\n  @Test\n  void %s() {}\n}\n",
	"cpp":        "TEST(Order, %s) {}\n",
}

const examplePRD = "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n## 3. 功能需求\n\n### FR-001 下单\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 创建订单。\n  - AC-001-1/N1: 正常下单\n"

// coverage 在临时项目中放入按示例命名的集成测试与通过的报告，返回 test.01、test.02 的违规。
func coverage(t *testing.T, lang, file, name string) []engine.Violation {
	t.Helper()
	registerRules()
	dir := t.TempDir()
	files := map[string]string{
		"docs/PRD.md":  examplePRD,
		file:           fmt.Sprintf(testFile[lang], name),
		"harness.json": fmt.Sprintf(`{"languages":[%q],"tools":{%q:{"test":"cat fixture.txt > .harness/reports/junit.xml"}}}`, lang, lang),
		"fixture.txt":  `<testsuite name="s"><testcase name="` + name + `" classname="c"/></testsuite>`,
	}
	for rel, c := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(c), 0o644)
	}
	inputs, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := toolrun.Integration(inputs, lang); err != nil {
		t.Fatal(err)
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		t.Fatal(err)
	}
	return engine.Run(s, engine.Selector{IDs: []string{"test.01", "test.02"}}).Violations
}

func TestSkills_AC_016_2_E1(t *testing.T) {
	for _, r := range exampleRow.FindAllStringSubmatch(skill(t, "test"), -1) {
		lang, file, name := r[1], r[2], r[3]
		if vs := coverage(t, lang, file, name); len(vs) > 0 {
			t.Errorf("%s 示例 %s（%s）与 harness check test 的提取规则不一致：%+v", lang, name, file, vs)
		}
	}
	// 对照：不按约定命名时同一检查失败，说明上面的比对有效。
	if vs := coverage(t, "go", "internal/order/order_integration_test.go", "TestCreate_AC0011N1"); len(vs) == 0 {
		t.Fatal("不按约定命名的测试也被计入覆盖")
	}
}

// ---- AC-011-5 规划 skill 遇到不清楚的需求时停止 ----

func TestSkills_AC_011_5_N1(t *testing.T) {
	if !strings.Contains(skill(t, "plan"), "需求或设计不清时登记待澄清项并停止规划") {
		t.Fatal("规划 skill 缺少\"需求或设计不清时登记待澄清项并停止规划\"的指令")
	}
}

// 需求澄清 skill 必须询问未来的变化（AC-033-5）。
func TestSkills_ClarifyAsksChange(t *testing.T) {
	src := skill(t, "clarify")
	if !strings.Contains(src, "未来哪些东西会变化") || !strings.Contains(src, "不预留扩展") {
		t.Fatal("需求澄清 skill 缺少\"未来哪些东西会变化\"的问题")
	}
}

// ---- AC-029 评审 skill ----

// reviewProblems 检查评审 skill 声明在新上下文中运行（context: fork）、只读，
// 每条问题给出文件、行号与验收标准或设计编号，结论只输出到对话（AC-029-1、AC-029-2）。
func reviewProblems(src string) []string {
	var out []string
	fm := frontmatter(src)
	if fm["context"] != "fork" {
		out = append(out, "frontmatter 缺少 context: fork")
	}
	for _, want := range []string{"新会话或子代理", "只读", "不修改任何文件", "文件、行号", "验收标准或设计编号", "只输出到对话"} {
		if !strings.Contains(src, want) {
			out = append(out, "缺少说明："+want)
		}
	}
	return out
}

func TestSkills_AC_029_1_N1(t *testing.T) {
	if p := reviewProblems(skill(t, "review")); len(p) > 0 {
		t.Fatal(strings.Join(p, "\n"))
	}
}

func TestSkills_AC_029_1_E1(t *testing.T) {
	src := skill(t, "review")
	for _, cut := range []string{"context: fork", "只读"} {
		if p := reviewProblems(strings.ReplaceAll(src, cut, "")); len(p) == 0 {
			t.Errorf("去掉 %q 后应报告问题", cut)
		}
	}
}

func TestSkills_AC_029_2_B1(t *testing.T) {
	src := skill(t, "implement")
	if !strings.Contains(src, "标为 Done 前") || !strings.Contains(src, "review skill") || !strings.Contains(src, "不运行评审也可以标为 Done") {
		t.Fatal("implement skill 缺少标为 Done 前建议运行评审的说明")
	}
}

// ---- AC-015-4 ui skill ----

func TestSkills_AC_015_4_N2(t *testing.T) {
	b, err := templates.ReadFile("templates/skills/ui/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	if fm := frontmatter(string(b)); fm["name"] != "ui" || fm["check"] != "harness check ui" {
		t.Errorf("ui skill 的 frontmatter 应为 name: ui、check: harness check ui：%v", fm)
	}
	for _, want := range []string{"design/tokens.json", "var(--color-primary)", "harness ui build", "harness:ignore-ui", "$extensions.harness.contrast"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("ui skill 正文应写明 %s", want)
		}
	}
	for _, want := range []string{"Primitive", "Semantic", "$extensions.harness.dark", "harness preview --open", "focus-visible", "empty"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("ui skill 应包含强化设计系统指引 %s", want)
		}
	}
}

func TestSkills_StructureAndArchitectC4SOLID(t *testing.T) {
	fsys := skillsFS(t)
	matches, err := fs.Glob(fsys, "*/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range matches {
		b, err := fs.ReadFile(fsys, m)
		if err != nil {
			t.Fatal(err)
		}
		src := string(b)
		if !strings.Contains(src, "## 结果契约") {
			t.Errorf("%s 缺少 ## 结果契约", m)
		}
	}
	arch := skill(t, "architect")
	for _, want := range []string{"C4", "L1 System Context", "L2 Container", "L3 Component", "L4 Code", "SOLID", "单一职责", "开闭原则", "里氏替换", "接口隔离", "依赖倒置"} {
		if !strings.Contains(arch, want) {
			t.Errorf("architect skill 应包含 %s", want)
		}
	}
	for _, want := range []string{"C4-1", "C4-2", "C4-3", "C4-4", "Tier 4", "Tier 0", "Fan-In = 0", "Fan-Out = 0", "职责范围", "非职责边界", "时序图"} {
		if !strings.Contains(arch, want) {
			t.Errorf("architect skill 应包含分层准入与职责/时序规范 %s", want)
		}
	}
	clarify := skill(t, "clarify")
	for _, want := range []string{"场景脉络", "不单独新增", "FLOW-n"} {
		if !strings.Contains(clarify, want) {
			t.Errorf("clarify skill 应包含轻量场景脉络指引 %s", want)
		}
	}
}

// ---- AC-070-5 产物阶段 skill 接入 preview 联动 ----

func previewSkillProblems(fsys fs.FS) []string {
	var out []string
	for _, name := range []string{"clarify", "change", "architect", "plan"} {
		b, err := fs.ReadFile(fsys, name+"/SKILL.md")
		if err != nil {
			out = append(out, name+"：缺少 SKILL.md")
			continue
		}
		if !strings.Contains(string(b), "harness preview") || !strings.Contains(string(b), "--open") {
			out = append(out, name+"/SKILL.md：缺少自动运行 harness preview --open 的指引")
		}
	}
	return out
}

func TestSkills_AC_070_5_N1(t *testing.T) {
	if p := previewSkillProblems(skillsFS(t)); len(p) > 0 {
		t.Fatal(strings.Join(p, "\n"))
	}
}

func TestSkills_AC_070_5_E1(t *testing.T) {
	fsys := fstest.MapFS{
		"clarify/SKILL.md":   {Data: []byte("harness preview prd --open")},
		"change/SKILL.md":    {Data: []byte("harness preview prd --open")},
		"architect/SKILL.md": {Data: []byte("无预览指引")},
		"plan/SKILL.md":      {Data: []byte("harness preview docs/tasks.md --open")},
	}
	p := strings.Join(previewSkillProblems(fsys), "\n")
	if !strings.Contains(p, "architect/SKILL.md：缺少自动运行 harness preview --open") {
		t.Fatalf("缺少 preview 指引时应报告问题，实际：%s", p)
	}
}

// ---- AC-074-4 产物阶段 skill 接入 preflight 预检与批次校验码 ----

func preflightSkillProblems(fsys fs.FS) []string {
	var out []string
	for _, name := range []string{"clarify", "change", "architect", "plan"} {
		b, err := fs.ReadFile(fsys, name+"/SKILL.md")
		if err != nil {
			out = append(out, name+"：缺少 SKILL.md")
			continue
		}
		src := string(b)
		if !strings.Contains(src, "harness preflight") || !strings.Contains(src, "批次校验码") {
			out = append(out, name+"/SKILL.md：缺少先运行 harness preflight 并附 8 位批次校验码的指引")
		}
	}
	return out
}

func TestSkills_AC_074_4_N1(t *testing.T) {
	if p := preflightSkillProblems(skillsFS(t)); len(p) > 0 {
		t.Fatal(strings.Join(p, "\n"))
	}
}

func TestSkills_AC_074_4_E1(t *testing.T) {
	fsys := fstest.MapFS{
		"clarify/SKILL.md":   {Data: []byte("harness preflight prd 批次校验码")},
		"change/SKILL.md":    {Data: []byte("无预检指引")},
		"architect/SKILL.md": {Data: []byte("harness preflight docs/architecture/overview.md 批次校验码")},
		"plan/SKILL.md":      {Data: []byte("harness preflight docs/tasks.md 批次校验码")},
	}
	p := strings.Join(preflightSkillProblems(fsys), "\n")
	if !strings.Contains(p, "change/SKILL.md：缺少先运行 harness preflight") {
		t.Fatalf("缺少 preflight 指引时应报告问题，实际：%s", p)
	}
}

// ---- AC-075-5 流程 skill 接入 index 与 context 按需上下文提取 ----

func contextSkillProblems(fsys fs.FS) []string {
	var out []string
	for _, name := range []string{"implement", "review", "plan", "architect", "change"} {
		b, err := fs.ReadFile(fsys, name+"/SKILL.md")
		if err != nil {
			out = append(out, name+"：缺少 SKILL.md")
			continue
		}
		src := string(b)
		if !strings.Contains(src, "harness index") || !strings.Contains(src, "harness context") {
			out = append(out, name+"/SKILL.md：缺少使用 harness index 与 harness context 获取最小上下文的指引")
		}
	}
	return out
}

func TestSkills_AC_075_5_N1(t *testing.T) {
	if p := contextSkillProblems(skillsFS(t)); len(p) > 0 {
		t.Fatal(strings.Join(p, "\n"))
	}
}

func TestSkills_AC_075_5_E1(t *testing.T) {
	fsys := fstest.MapFS{
		"implement/SKILL.md": {Data: []byte("harness index && harness context T-001")},
		"review/SKILL.md":    {Data: []byte("无上下文指引")},
		"plan/SKILL.md":      {Data: []byte("harness index && harness context FR-001")},
		"architect/SKILL.md": {Data: []byte("harness index && harness context FR-001")},
		"change/SKILL.md":    {Data: []byte("harness index && harness context FR-001")},
	}
	p := strings.Join(contextSkillProblems(fsys), "\n")
	if !strings.Contains(p, "review/SKILL.md：缺少使用 harness index 与 harness context") {
		t.Fatalf("缺少按需上下文指引时应报告问题，实际：%s", p)
	}
}

// ---- AC-076-2 evolve skill ----

func evolveSkillProblems(src string) []string {
	var out []string
	fm := frontmatter(src)
	if fm["name"] != "evolve" || fm["check"] != "harness check evo arch trace" {
		out = append(out, "frontmatter 须声明 name: evolve 与 check: harness check evo arch trace")
	}
	for _, want := range []string{
		"harness stats --evolution",
		"--xray",
		"harness check evo",
		"docs/debt.md",
		"harness trace --quality",
		"冷模块",
		"不动",
		"Kind: mechanical",
		"harness preflight",
		"harness preview",
	} {
		if !strings.Contains(src, want) {
			out = append(out, "evolve/SKILL.md 缺少："+want)
		}
	}
	return out
}

func TestSkills_AC_076_2_N1(t *testing.T) {
	if p := evolveSkillProblems(skill(t, "evolve")); len(p) > 0 {
		t.Fatal(strings.Join(p, "\n"))
	}
}

func TestSkills_AC_076_2_E1(t *testing.T) {
	src := skill(t, "evolve")
	for _, cut := range []string{"--xray", "冷模块", "harness trace --quality"} {
		if p := evolveSkillProblems(strings.ReplaceAll(src, cut, "")); len(p) == 0 {
			t.Errorf("去掉 %q 后 evolve 静态检查应失败", cut)
		}
	}
}

// ---- AC-077-2 init skill ----

func initSkillProblems(src string) []string {
	var out []string
	fm := frontmatter(src)
	if fm["name"] != "init" || fm["check"] != "harness check cfg ci" {
		out = append(out, "frontmatter 须声明 name: init 与 check: harness check cfg ci")
	}
	for _, want := range []string{
		"harness doctor",
		"harness.json",
		"gate.protect",
		"禁止代理直写",
		"harness init",
		"clarify",
	} {
		if !strings.Contains(src, want) {
			out = append(out, "init/SKILL.md 缺少："+want)
		}
	}
	return out
}

func TestSkills_AC_077_2_N1(t *testing.T) {
	if p := initSkillProblems(skill(t, "init")); len(p) > 0 {
		t.Fatal(strings.Join(p, "\n"))
	}
}

func TestSkills_AC_077_2_E1(t *testing.T) {
	src := skill(t, "init")
	for _, cut := range []string{"harness doctor", "禁止代理直写"} {
		if p := initSkillProblems(strings.ReplaceAll(src, cut, "")); len(p) == 0 {
			t.Errorf("去掉 %q 后 init 静态检查应失败", cut)
		}
	}
}

// ---- AC-078-2 prune skill ----

func pruneSkillProblems(src string) []string {
	var out []string
	fm := frontmatter(src)
	if fm["name"] != "prune" || fm["check"] != "harness check trace deps test" {
		out = append(out, "frontmatter 须声明 name: prune 与 check: harness check trace deps test")
	}
	for _, want := range []string{
		"harness prune",
		"harness context",
		"清理候选清单",
		"严禁未经人确认直接批量删除",
		"Breaking:",
		"EXT-n",
		"harness snapshot",
	} {
		if !strings.Contains(src, want) {
			out = append(out, "prune/SKILL.md 缺少："+want)
		}
	}
	return out
}

func TestSkills_AC_078_2_N1(t *testing.T) {
	if p := pruneSkillProblems(skill(t, "prune")); len(p) > 0 {
		t.Fatal(strings.Join(p, "\n"))
	}
}

func TestSkills_AC_078_2_E1(t *testing.T) {
	src := skill(t, "prune")
	for _, cut := range []string{"harness prune", "严禁未经人确认直接批量删除"} {
		if p := pruneSkillProblems(strings.ReplaceAll(src, cut, "")); len(p) == 0 {
			t.Errorf("去掉 %q 后 prune 静态检查应失败", cut)
		}
	}
}

// ---- AC-079-3 migrate skill ----

func migrateSkillProblems(src string) []string {
	var out []string
	fm := frontmatter(src)
	if fm["name"] != "migrate" || fm["check"] != "harness check cfg arch" {
		out = append(out, "frontmatter 须声明 name: migrate 与 check: harness check cfg arch")
	}
	for _, want := range []string{
		"Phase 0",
		"Phase 1",
		"Phase 2",
		"Phase 3",
		"migrate scan",
		"baseline freeze",
		"baseline shrink",
		"绞杀切片",
		"纳管评估报告",
		"禁止代理直写",
		".harness/baseline.json",
		"harness.json",
	} {
		if !strings.Contains(src, want) {
			out = append(out, "migrate/SKILL.md 缺少："+want)
		}
	}
	return out
}

func TestSkills_AC_079_3_N1(t *testing.T) {
	if p := migrateSkillProblems(skill(t, "migrate")); len(p) > 0 {
		t.Fatal(strings.Join(p, "\n"))
	}
}

func TestSkills_AC_079_3_E1(t *testing.T) {
	src := skill(t, "migrate")
	for _, cut := range []string{"Phase 0", ".harness/baseline.json", "禁止代理直写"} {
		if p := migrateSkillProblems(strings.ReplaceAll(src, cut, "")); len(p) == 0 {
			t.Errorf("去掉 %q 后 migrate 静态检查应失败", cut)
		}
	}
}

// ---- AC-083-3 产物阶段 skill 接入全局预检与后台等待唤醒 ----

func wakeupSkillProblems(fsys fs.FS) []string {
	var out []string
	for _, name := range []string{"clarify", "change", "architect", "plan"} {
		b, err := fs.ReadFile(fsys, name+"/SKILL.md")
		if err != nil {
			out = append(out, name+"：缺少 SKILL.md")
			continue
		}
		src := string(b)
		for _, want := range []string{"harness preflight", "harness approve", "4 位 PIN", "harness wait-approve"} {
			if !strings.Contains(src, want) {
				out = append(out, name+"/SKILL.md：缺少 "+want)
			}
		}
	}
	return out
}

func TestSkills_AC_083_3_WakeupGuidance(t *testing.T) {
	if p := wakeupSkillProblems(skillsFS(t)); len(p) > 0 {
		t.Fatal(strings.Join(p, "\n"))
	}
	fsys := fstest.MapFS{
		"clarify/SKILL.md":   {Data: []byte("harness preflight harness approve 4 位 PIN harness wait-approve")},
		"change/SKILL.md":    {Data: []byte("harness preflight harness approve 4 位 PIN harness wait-approve")},
		"architect/SKILL.md": {Data: []byte("缺少等待唤醒指引")},
		"plan/SKILL.md":      {Data: []byte("harness preflight harness approve 4 位 PIN harness wait-approve")},
	}
	if p := strings.Join(wakeupSkillProblems(fsys), "\n"); !strings.Contains(p, "architect/SKILL.md：缺少 harness wait-approve") {
		t.Fatalf("缺少等待唤醒指引应报出问题：%s", p)
	}
}
