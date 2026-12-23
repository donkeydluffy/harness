package builtin

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/vcs"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// 产物编号的合法格式（docs/architecture/formats.md 第 2 节）。
var idFormat = map[string]*regexp.Regexp{
	"FR":   regexp.MustCompile(`^FR-\d{3,}$`),
	"NFR":  regexp.MustCompile(`^NFR-\d{3,}$`),
	"OQ":   regexp.MustCompile(`^OQ-\d{3,}$`),
	"TERM": regexp.MustCompile(`^TERM-\d{3,}$`),
	"CHG":  regexp.MustCompile(`^CHG-\d{3,}$`),
}

// requirements 返回全部 PRD 文件中的 FR 与 NFR，按文件和行号顺序。
func requirements(s *workspace.Snapshot) []*model.Entity {
	var out []*model.Entity
	for _, d := range s.PRDDocs() {
		for _, e := range d.Entities {
			if e.Kind == "FR" || e.Kind == "NFR" {
				out = append(out, e)
			}
		}
	}
	return out
}

func at(e *model.Entity, format string, args ...any) engine.Violation {
	return engine.Violation{File: e.File, Line: e.Line, Msg: fmt.Sprintf(format, args...)}
}

func positiveInt(v string) bool {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	return err == nil && n > 0
}

func oneOf(v string, allowed ...string) bool {
	for _, a := range allowed {
		if v == a {
			return true
		}
	}
	return false
}

// hasAC 判断列表项中是否至少有一条验收标准。
func hasAC(items []*model.Item) bool {
	for _, it := range items {
		if strings.HasPrefix(it.ID, "AC-") {
			return true
		}
	}
	return false
}

var chapterNumRe = regexp.MustCompile(`^\d+(\.\d+)*\.?\s*`)

// chapterName 去掉章节标题的序号和括注，如 "2. 统一语言（Glossary）" → "统一语言"。
func chapterName(heading string) string {
	h := chapterNumRe.ReplaceAllString(strings.TrimSpace(heading), "")
	if i := strings.IndexAny(h, "（("); i > 0 {
		h = h[:i]
	}
	return strings.TrimSpace(h)
}

// chapter 返回文档中名为 name 的二级章节的行号范围 [start, end)，start 为标题行。
func chapter(d *model.Doc, name string) (start, end int, ok bool) {
	for i, h := range d.Headings {
		if h.Level != 2 || chapterName(h.Text) != name {
			continue
		}
		end = len(d.Lines) + 1
		for _, n := range d.Headings[i+1:] {
			if n.Level <= 2 {
				end = n.Line
				break
			}
		}
		return h.Line, end, true
	}
	return 0, 0, false
}

// inScope 判断需求的 Release 是否不大于 PRD 的 Current-Release（AC-003-5）。
func inScope(s *workspace.Snapshot, e *model.Entity) bool {
	idx := s.Doc(workspace.PRDIndex)
	if idx == nil {
		return true
	}
	cur, err1 := strconv.Atoi(idx.Header["Current-Release"])
	rel, err2 := strconv.Atoi(e.Fields["Release"])
	return err1 != nil || err2 != nil || rel <= cur
}

// replacedBy 返回已生效地取代 id（需求或验收标准编号）的需求：取代者为 Active、Release 不大于 Current-Release，
// 且 Replaces 含 id（AC-003-6）。未被取代或取代尚未生效时返回空串；生效后被取代的条目按 Removed 判定。
func replacedBy(s *workspace.Snapshot, id string) string {
	for _, e := range requirements(s) {
		if e.Fields["Status"] == "Active" && inScope(s, e) && contains(e.List("Replaces"), id) {
			return e.ID
		}
	}
	return ""
}

var inlineCodeRe = regexp.MustCompile("`[^`]*`")

// bodyLines 返回实体正文（不含标题、字段行、代码块）的行及行号，行内代码替换为空白。
func bodyLines(e *model.Entity) (lines []string, nums []int) {
	all, ln := proseLines(strings.Split(e.Raw, "\n"), e.Line)
	for i, l := range all {
		idx := ln[i] - e.Line
		if idx == 0 || (idx <= len(e.Order) && strings.HasPrefix(l, "- ")) {
			continue
		}
		lines = append(lines, l)
		nums = append(nums, ln[i])
	}
	return lines, nums
}

// proseLines 去掉围栏代码块，并把行内代码替换为等长空白；first 为第一行的行号。
func proseLines(src []string, first int) (lines []string, nums []int) {
	inCode := false
	for i, l := range src {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		lines = append(lines, inlineCodeRe.ReplaceAllStringFunc(l, func(m string) string { return strings.Repeat(" ", len(m)) }))
		nums = append(nums, first+i)
	}
	return lines, nums
}

// anyEntity 判断行号范围 [start, end) 内是否有指定类型的实体。
func anyEntity(d *model.Doc, start, end int, kind string) bool {
	for _, e := range d.Entities {
		if e.Kind == kind && e.Line > start && e.Line < end {
			return true
		}
	}
	return false
}

// anyRow 判断行号范围 [start, end) 内是否有首列以 prefix 开头的表格行。
func anyRow(d *model.Doc, start, end int, prefix string) bool {
	for _, t := range d.Tables {
		for _, r := range t.Rows {
			if r.Line > start && r.Line < end && len(r.Cells) > 0 && strings.HasPrefix(r.Cells[0], prefix) {
				return true
			}
		}
	}
	return false
}

// archEntities 返回架构文档（docs/architecture/）中指定类型的实体。
func archEntities(s *workspace.Snapshot, kind string) []*model.Entity {
	var out []*model.Entity
	for _, d := range s.Project.Docs {
		if !strings.HasPrefix(d.Path, "docs/architecture/") {
			continue
		}
		for _, e := range d.Entities {
			if e.Kind == kind {
				out = append(out, e)
			}
		}
	}
	return out
}

// globBase 返回 glob 中第一个通配符之前的目录前缀，如 "internal/app/**" → "internal/app/"。
func globBase(g string) string {
	if i := strings.IndexAny(g, "*?[<"); i >= 0 {
		return g[:i]
	}
	return g
}

// globsOverlap 判断两个路径 glob 是否可能匹配同一文件（按前缀近似判断）。
func globsOverlap(a, b string) bool {
	ba, bb := globBase(a), globBase(b)
	wa, wb := ba != a, bb != b
	switch {
	case !wa && !wb:
		return a == b
	case wa && wb:
		return strings.HasPrefix(ba, bb) || strings.HasPrefix(bb, ba)
	case wa:
		return strings.HasPrefix(b, ba)
	default:
		return strings.HasPrefix(a, bb)
	}
}

// flowStep 是调用流程的一步：
// 同步调用：MOD-a -> IF-xxx（Async 为 false，Caller 为调用方模块，IF 为被调用接口）；
// 异步发布/订阅：MOD-a => EVT-n 或 EVT-n => MOD-b（Async 为 true，Caller 为左端，IF 为右端）。
type flowStep struct {
	Caller, IF string
	Async      bool
}

var (
	stepModRe = regexp.MustCompile(`^MOD-\d+$`)
	stepEvtRe = regexp.MustCompile(`^(?:[A-Za-z][A-Za-z0-9_-]*:)?EVT-\d+$`)
)

// parseSteps 解析 Steps 字段；同时识别同步调用（->）与异步发布/订阅（=>），格式错误的步骤返回其序号（从 1 开始）。
func parseSteps(v string) (steps []flowStep, bad []int) {
	for i, st := range model.SplitList(v) {
		hasSync := strings.Contains(st, "->")
		hasAsync := strings.Contains(st, "=>")
		if hasSync && hasAsync {
			bad = append(bad, i+1)
			steps = append(steps, flowStep{})
			continue
		}
		if hasAsync {
			parts := strings.Split(st, "=>")
			if len(parts) != 2 {
				bad = append(bad, i+1)
				steps = append(steps, flowStep{})
				continue
			}
			left, right := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
			validPub := stepModRe.MatchString(left) && stepEvtRe.MatchString(right)
			validSub := stepEvtRe.MatchString(left) && stepModRe.MatchString(right)
			if !validPub && !validSub {
				bad = append(bad, i+1)
				steps = append(steps, flowStep{})
				continue
			}
			steps = append(steps, flowStep{Caller: left, IF: right, Async: true})
			continue
		}
		parts := strings.Split(st, "->")
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
			bad = append(bad, i+1)
			steps = append(steps, flowStep{})
			continue
		}
		steps = append(steps, flowStep{Caller: strings.TrimSpace(parts[0]), IF: strings.TrimSpace(parts[1])})
	}
	return steps, bad
}

// designKinds 是设计元素的类型（TERM-011，含扩展点与领域事件）。
var designKinds = []string{"MOD", "IF", "EVT", "FLOW", "EXT", "ADR"}

// designElements 返回架构文档与 ADR 中的全部设计元素。
func designElements(s *workspace.Snapshot) []*model.Entity {
	var out []*model.Entity
	for _, d := range s.Project.Docs {
		if !strings.HasPrefix(d.Path, "docs/architecture/") && !strings.HasPrefix(d.Path, "docs/adr/") {
			continue
		}
		for _, e := range d.Entities {
			if contains(designKinds, e.Kind) {
				out = append(out, e)
			}
		}
	}
	return out
}

// liveArch 返回架构文档中有效的 kind 类元素；Removed 的元素是历史记录，不检查它自身（AC-007-5）。
func liveArch(s *workspace.Snapshot, kind string) []*model.Entity {
	var out []*model.Entity
	for _, e := range archEntities(s, kind) {
		if effective(e) {
			out = append(out, e)
		}
	}
	return out
}

// effective 判断设计元素是否有效：ADR 不是 Superseded，其他元素不是 Removed。
func effective(e *model.Entity) bool {
	st := e.Fields["Status"]
	return st != "Superseded" && st != "Removed"
}

// traceRefs 返回设计元素声明的追溯引用（Covers 与 Relates）。
func traceRefs(e *model.Entity) []string {
	return append(e.List("Covers"), e.List("Relates")...)
}

// changeSet 是一个待检查的提交或暂存区改动。
type changeSet struct {
	Name   string // 提交短哈希或"暂存区"
	Commit *vcs.Commit
	Files  []vcs.FileChange
	Before func(path string) []byte // 改动前内容，文件不存在时为 nil
	After  func(path string) []byte // 改动后内容，文件被删除时为 nil
}

// changeSets 返回要检查的改动：指定提交范围时为范围内每个提交，否则为暂存区。
// 指定了范围却不是 git 仓库时返回"输入缺失"违规；未指定范围且不是 git 仓库时无可检查内容。
func changeSets(s *workspace.Snapshot) ([]changeSet, *engine.Violation) {
	missing := func(msg string) *engine.Violation {
		return &engine.Violation{File: ".", Line: 1, Msg: "输入缺失：" + msg,
			Fix: "在 git 仓库中运行，并确认提交范围有效（如 origin/main..HEAD）"}
	}
	if s.Repo == nil {
		if s.CommitRange != "" {
			return nil, missing("指定了提交范围 " + s.CommitRange + "，但当前目录不是 git 仓库")
		}
		return nil, nil
	}
	show := func(rev string) func(string) []byte {
		return func(p string) []byte {
			b, err := s.Repo.FileAt(rev, p)
			if err != nil {
				return nil
			}
			return b
		}
	}
	if s.CommitRange == "" {
		files, err := s.Repo.Staged()
		if err != nil {
			return nil, missing(err.Error())
		}
		if len(files) == 0 {
			return nil, nil
		}
		cs := changeSet{Name: "暂存区", Files: files, Before: show("HEAD"), After: show("")}
		if s.Message != "" {
			cs.Commit = &vcs.Commit{Message: s.Message, Trailers: vcs.ParseTrailers(s.Message)}
		}
		return []changeSet{cs}, nil
	}
	commits, err := s.Repo.Commits(s.CommitRange)
	if err != nil {
		return nil, missing(err.Error())
	}
	var out []changeSet
	for i := range commits {
		c := commits[i]
		files, err := s.Repo.Changes(c)
		if err != nil {
			return nil, missing(err.Error())
		}
		out = append(out, changeSet{Name: c.Hash[:min(8, len(c.Hash))], Commit: &c, Files: files,
			Before: show(c.Hash + "^"), After: show(c.Hash)})
	}
	return out, nil
}

// parseAt 解析某一版本的 Markdown 文件，内容为空时返回 nil。
func parseAt(path string, src []byte) *model.Doc {
	if src == nil {
		return nil
	}
	d, _ := model.ParseMarkdown(path, src)
	return d
}

var caseTokenRe = regexp.MustCompile(`AC_(N?\d+)_(\d+)_([NBE])(\d+)`)

// caseRefs 从测试名中提取引用的用例编号：AC_001_1_N1 → AC-001-1/N1（formats.md 第 5 节）。
func caseRefs(name string) []string {
	var out []string
	for _, m := range caseTokenRe.FindAllStringSubmatch(name, -1) {
		out = append(out, "AC-"+m[1]+"-"+m[2]+"/"+m[3]+m[4])
	}
	return out
}

// staticTest 是源码中静态声明的测试。
type staticTest struct {
	Name, File string
	Line       int
	Kind       lang.TestKind
}

// staticTests 返回测试文件中声明的全部测试。
func staticTests(s *workspace.Snapshot) []staticTest {
	var out []staticTest
	for _, f := range s.Sources {
		if f.Kind == lang.NotTest {
			continue
		}
		src, err := f.Content()
		if err != nil {
			continue
		}
		for _, n := range f.Lang.TestNames(src) {
			out = append(out, staticTest{Name: n, File: f.Path, Line: lineOf(src, n), Kind: f.Kind})
		}
	}
	return out
}

// lineOf 返回 name 首次出现的行号，找不到时为 1。
func lineOf(src []byte, name string) int {
	i := strings.Index(string(src), name)
	if i < 0 {
		return 1
	}
	return strings.Count(string(src[:i]), "\n") + 1
}

// moduleBase 是未实现 IF-066 ReportMatcher 的语言的通用回退：去掉参数括号与 ::/. 前缀（不按 / 切分）。
func moduleBase(name string) string {
	if i := strings.IndexByte(name, '('); i > 0 {
		name = name[:i]
	}
	if i := strings.LastIndex(name, "::"); i >= 0 {
		name = name[i+2:]
	}
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		name = name[i+1:]
	}
	return name
}

// reportNameCandidates 委托文件所属语言的 IF-066 ReportMatcher 归一化报告测试名（ADR-041）。
func reportNameCandidates(file, reportName string) []string {
	if rm, ok := lang.ReportMatcherFor(file); ok {
		return rm.NormalizeReportName(reportName)
	}
	if b := moduleBase(reportName); b != "" {
		return []string{b}
	}
	return nil
}

// reportSuiteMatch 委托文件所属语言的 IF-066 ReportMatcher 判定报告 suite/classname 是否对应测试文件（ADR-041）。
func reportSuiteMatch(file, suite string) bool {
	if rm, ok := lang.ReportMatcherFor(file); ok {
		return rm.MatchReportSuite(suite, file)
	}
	dir := path.Dir(file)
	return suite == dir || strings.HasSuffix(suite, "/"+dir)
}

// reportKind 判断报告中的测试属于哪类测试文件：按所属语言的 ReportMatcher 归一化测试名并匹配静态声明，
// 同名声明有多个时由语言的 MatchReportSuite 按 suite/classname 消歧。找不到时 ok 为 false。
func reportKind(tc testreport.TestCase, tests []staticTest) (staticTest, bool) {
	var cands []staticTest
	for _, st := range tests {
		if tc.File != "" && tc.File != st.File {
			continue
		}
		if contains(reportNameCandidates(st.File, tc.Name), st.Name) {
			cands = append(cands, st)
		}
	}
	if len(cands) == 1 {
		return cands[0], true
	}
	for _, c := range cands {
		if reportSuiteMatch(c.File, tc.Suite) {
			return c, true
		}
	}
	return staticTest{}, false
}

// sourceComment 是源码中的一行注释。
type sourceComment struct {
	File, Text string
	Line       int
}

// commentLines 按行返回全部源码文件的注释；块注释拆成多行，行号逐行递增。
func commentLines(s *workspace.Snapshot) []sourceComment {
	var out []sourceComment
	for _, f := range s.Sources {
		src, err := f.Content()
		if err != nil {
			continue
		}
		for _, c := range f.Lang.Comments(src) {
			for i, l := range strings.Split(c.Text, "\n") {
				out = append(out, sourceComment{File: f.Path, Text: l, Line: c.Line + i})
			}
		}
	}
	return out
}

var entityRefRe = regexp.MustCompile(`\b(DEBT|T)-(\d+)\b`)

// entityRefs 返回文本中引用的 DEBT 与 T 实体，编号按数值归一（T-3 与 T-003 相同）。
func entityRefs(s *workspace.Snapshot, text string) []*model.Entity {
	var out []*model.Entity
	for _, m := range entityRefRe.FindAllStringSubmatch(text, -1) {
		n, _ := strconv.Atoi(m[2])
		for _, e := range s.Project.ByKind[m[1]] {
			if num, err := strconv.Atoi(strings.TrimPrefix(e.ID, m[1]+"-")); err == nil && num == n {
				out = append(out, e)
			}
		}
	}
	return out
}

const tasksFile = "docs/tasks.md"

// tasks 返回任务列表中的任务。
func tasks(s *workspace.Snapshot) []*model.Entity {
	var out []*model.Entity
	if d := s.Doc(tasksFile); d != nil {
		for _, e := range d.Entities {
			if e.Kind == "T" {
				out = append(out, e)
			}
		}
	}
	return out
}

// acItem 返回编号为 id 的验收标准及其所属需求。
func acItem(s *workspace.Snapshot, id string) (*model.Item, *model.Entity) {
	for _, e := range requirements(s) {
		for _, it := range e.Items {
			if it.ID == id {
				return it, e
			}
		}
	}
	return nil, nil
}

// flowModules 返回调用流程涉及的模块：调用方与被调接口的所属模块。
func flowModules(s *workspace.Snapshot, flow string) map[string]bool {
	out := map[string]bool{}
	f := s.Project.ByID[flow]
	if f == nil || f.Kind != "FLOW" {
		return out
	}
	steps, _ := parseSteps(f.Fields["Steps"])
	for _, st := range steps {
		if st.Async {
			if strings.HasPrefix(st.Caller, "MOD-") {
				out[st.Caller] = true
			}
			if strings.HasPrefix(st.IF, "MOD-") {
				out[st.IF] = true
			}
			continue
		}
		if st.Caller != "" {
			out[st.Caller] = true
		}
		if i := s.Project.ByID[st.IF]; i != nil && i.Fields["Module"] != "" {
			out[i.Fields["Module"]] = true
		}
	}
	return out
}

// taskFlows 返回任务引用的调用流程（Flow 字段与 Design 中的 FLOW）。
func taskFlows(t *model.Entity) []string {
	var out []string
	for _, d := range append(t.List("Flow"), t.List("Design")...) {
		if strings.HasPrefix(d, "FLOW-") && !contains(out, d) {
			out = append(out, d)
		}
	}
	return out
}

// taskModules 返回任务的关联模块：Design 中的模块、接口所属模块、所引用流程涉及的模块。
func taskModules(s *workspace.Snapshot, t *model.Entity) map[string]bool {
	out := map[string]bool{}
	for _, d := range t.List("Design") {
		e := s.Project.ByID[d]
		switch {
		case e == nil:
		case e.Kind == "MOD":
			out[d] = true
		case e.Kind == "IF" && e.Fields["Module"] != "":
			out[e.Fields["Module"]] = true
		case e.Kind == "EVT":
			for _, m := range e.List("Publisher") {
				out[m] = true
			}
		}
	}
	for _, f := range taskFlows(t) {
		for m := range flowModules(s, f) {
			out[m] = true
		}
	}
	return out
}

// globWithin 判断范围 glob p 匹配的文件是否都在路径 glob m 内（按前缀近似判断）。
func globWithin(p, m string) bool {
	if p == m {
		return true
	}
	if strings.HasSuffix(m, "/**") {
		dir := strings.TrimSuffix(m, "**")
		return strings.HasPrefix(p, dir) || p == strings.TrimSuffix(dir, "/")
	}
	return globBase(p) == p && globBase(m) != m && workspace.Match(m, p)
}

// scopeOwners 返回路径包含范围 glob p 的模块，按编号排序。
func scopeOwners(s *workspace.Snapshot, p string) []string {
	var out []string
	for _, m := range s.Project.ByKind["MOD"] {
		for _, g := range m.List("Paths") { // Removed 模块的路径仍计入归属（AC-007-5）
			if globWithin(p, g) {
				out = append(out, m.ID)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

// generatedFiles 是 harness 命令写入项目的生成文件（TERM-026），提交范围与行数检查豁免；
// 各代理的 hook 配置与 skill 目录取自代理登记表（IF-052）。
var generatedFiles = []string{"harness.json", "harness.lock", workspace.LockTextsFile, workspace.ManifestFile, ".harness/.gitignore", "CODEOWNERS", ".github/CODEOWNERS",
	".github/workflows/harness.yml", ".gitlab-ci.yml"}

// isArchiveDoc 判断路径是否位于只读历史归档目录下（ADR-047）。
func isArchiveDoc(p string) bool {
	return strings.HasPrefix(p, "docs/tasks/archive/") || strings.HasPrefix(p, "docs/progress/archive/")
}

// archivedTaskByID 按精确编号或数值归一编号（如 T-3 与 T-003）在已归档任务索引中查找任务（ADR-047）。
func archivedTaskByID(s *workspace.Snapshot, id string) (workspace.ArchivedTask, bool) {
	if s == nil || len(s.ArchivedTasks) == 0 {
		return workspace.ArchivedTask{}, false
	}
	if at, ok := s.ArchivedTasks[id]; ok {
		return at, true
	}
	if !strings.HasPrefix(id, "T-") {
		return workspace.ArchivedTask{}, false
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id, "T-"))
	if err != nil {
		return workspace.ArchivedTask{}, false
	}
	for aid, at := range s.ArchivedTasks {
		if an, err := strconv.Atoi(strings.TrimPrefix(aid, "T-")); err == nil && an == n {
			return at, true
		}
	}
	return workspace.ArchivedTask{}, false
}

// exemptFile 判断文件是否为产物文件（docs/ 下）或生成文件。
func exemptFile(p string) bool {
	if strings.HasPrefix(p, "docs/") || contains(generatedFiles, p) {
		return true
	}
	for _, a := range workspace.Agents() {
		if p == a.HookConfig || a.SkillDir != "" && strings.HasPrefix(p, a.SkillDir+"/") {
			return true
		}
	}
	return false
}

// commitTask 返回提交的 Task 尾注对应的任务；尾注缺失、重复或任务不存在时返回 nil。
func commitTask(s *workspace.Snapshot, cs changeSet) *model.Entity {
	if cs.Commit == nil || len(cs.Commit.Trailers["Task"]) != 1 {
		return nil
	}
	for _, e := range entityRefs(s, cs.Commit.Trailers["Task"][0]) { // T-3 与 T-003 相同
		if e.Kind == "T" {
			return e
		}
	}
	return nil
}

func commitViolation(cs changeSet, file, format string, args ...any) engine.Violation {
	if file == "" {
		file = "."
	}
	return engine.Violation{File: file, Line: 1, Msg: cs.Name + "：" + fmt.Sprintf(format, args...)}
}

// caseResult 汇总测试报告中每个用例的集成测试结果。
type caseResult struct {
	passed   map[string]bool
	failed   map[string][]string
	other    map[string]string // 未计入覆盖的原因
	inReport map[string]bool   // 文件 + "\x00" + 测试名
}

func caseResults(s *workspace.Snapshot, statics []staticTest) caseResult {
	r := caseResult{map[string]bool{}, map[string][]string{}, map[string]string{}, map[string]bool{}}
	for _, tc := range s.Tests {
		st, ok := reportKind(tc, statics)
		if ok {
			r.inReport[st.File+"\x00"+st.Name] = true
		}
		for _, c := range caseRefs(tc.Name) {
			switch {
			case !ok || st.Kind != lang.Integration:
				r.other[c] = "只被单元测试或无法识别类型的测试引用"
			case tc.Status == testreport.Passed:
				r.passed[c] = true
			case tc.Status == testreport.Failed:
				r.failed[c] = append(r.failed[c], tc.Name)
			default:
				r.other[c] = "引用它的测试状态为 skipped"
			}
		}
	}
	return r
}

// violation 返回用例未被通过的集成测试覆盖时的违规；覆盖时返回 nil。
func (r caseResult) violation(s *workspace.Snapshot, id string) *engine.Violation {
	c := s.Project.Cases[id]
	switch {
	case len(r.failed[id]) > 0:
		return &engine.Violation{File: c.File, Line: c.Line,
			Msg: fmt.Sprintf("用例 %s 的集成测试失败：%s", id, strings.Join(r.failed[id], ", "))}
	case !r.passed[id]:
		why := "没有引用它的集成测试"
		if r.other[id] != "" {
			why = r.other[id]
		}
		return &engine.Violation{File: c.File, Line: c.Line,
			Msg: fmt.Sprintf("用例 %s 未被通过的集成测试覆盖（%s）", id, why)}
	}
	return nil
}

// effectivelyApproved 判断产物处于有效的批准状态：文件头为 Approved（ADR 为 Accepted），且批准记录与当前内容一致。
func effectivelyApproved(s *workspace.Snapshot, rel string) bool {
	d := s.Doc(rel)
	if d == nil || workspace.HeaderStatus(d) != workspace.ApprovedStatus(rel) {
		return false
	}
	a := s.Lock.LastApproval(rel)
	return a != nil && a.Hash == s.ApprovalHash(rel)
}

// coveredRequirement 返回任务关联条目所属的需求编号（AC 取其所属需求）。
func coveredRequirement(s *workspace.Snapshot, ref string) string {
	if strings.HasPrefix(ref, "AC-") {
		if _, req := acItem(s, ref); req != nil {
			return req.ID
		}
		return ""
	}
	return ref
}

// taskCases 返回任务关联条目涉及的有效用例：关联 FR 或 NFR 时为其下全部用例，关联 AC 时为该 AC 下的用例（ADR-008）；
// 已删除或已生效地被取代的需求与验收标准下的用例不计（AC-003-6）。
func taskCases(s *workspace.Snapshot, t *model.Entity) []string {
	var out []string
	add := func(it *model.Item, e *model.Entity) {
		// 被取代或已删除的需求与验收标准不再要求测试，与 test.02 一致（AC-003-6）
		if e.Fields["Status"] != "Active" || replacedBy(s, e.ID) != "" || replacedBy(s, it.ID) != "" {
			return
		}
		for _, c := range it.Children {
			if !workspace.CaseRemoved(c.Text) && !contains(out, c.ID) {
				out = append(out, c.ID)
			}
		}
	}
	for _, ref := range t.List("Covers") {
		if strings.HasPrefix(ref, "AC-") {
			if it, e := acItem(s, ref); it != nil {
				add(it, e)
			}
			continue
		}
		if e := s.Project.ByID[ref]; e != nil && (e.Kind == "FR" || e.Kind == "NFR") {
			for _, it := range e.Items {
				add(it, e)
			}
		}
	}
	return out
}

// diagOwner 返回负责报告解析诊断 d 的规则编号：各产物的结构规则报告各自文件的诊断，
// prd.07 报告用例相关的诊断，其余由 doc.01 报告，保证每条诊断恰好被一条规则报告。
func diagOwner(d model.Diagnostic) string {
	switch {
	case strings.HasPrefix(d.File, "docs/adr/"):
		return "adr.01"
	case strings.HasPrefix(d.File, "docs/architecture/"):
		return "arch.01"
	case d.File == debtFile:
		return "debt.01"
	case d.File == tasksFile:
		return "task.01"
	case strings.Contains(d.Msg, "用例"):
		return "prd.07"
	default:
		return "doc.01"
	}
}

// ownDiags 返回由规则 id 负责报告的解析诊断（见 diagOwner）。
func ownDiags(s *workspace.Snapshot, id string) []engine.Violation {
	var out []engine.Violation
	for _, d := range s.Diags {
		if diagOwner(d) == id {
			out = append(out, engine.Violation{File: d.File, Line: d.Line, Msg: d.Msg})
		}
	}
	return out
}

// mechanical 判断任务是否为机械改动任务（AC-050-1）。
func mechanical(t *model.Entity) bool {
	return t != nil && strings.TrimSpace(t.Fields["Kind"]) == "mechanical"
}

// rewrite 是机械改动任务声明的一条路径前缀替换。
type rewrite struct{ from, to string }

// rewrites 解析 Rewrite 字段（逗号分隔的 `<旧前缀> -> <新前缀>`），bad 为格式不对的项。
func rewrites(t *model.Entity) (out []rewrite, bad []string) {
	for _, item := range t.List("Rewrite") {
		from, to, ok := strings.Cut(item, "->")
		from, to = strings.TrimSpace(from), strings.TrimSpace(to)
		if !ok || from == "" || to == "" || from == to {
			bad = append(bad, item)
			continue
		}
		out = append(out, rewrite{from, to})
	}
	return out, bad
}

// applyRewrite 把路径中第一条匹配的旧前缀（按路径段对齐）替换为新前缀；没有匹配时原样返回。
func applyRewrite(rs []rewrite, p string) string {
	for _, r := range rs {
		if p == r.from || strings.HasPrefix(p, r.from+"/") {
			return r.to + p[len(r.from):]
		}
	}
	return p
}

// changeTask 返回改动所属的任务：有提交信息时取 Task 尾注，否则（暂存区）取唯一的 InProgress 任务。
func changeTask(s *workspace.Snapshot, cs changeSet) *model.Entity {
	if cs.Commit != nil {
		return commitTask(s, cs)
	}
	var cur *model.Entity
	for _, t := range tasks(s) {
		if t.Fields["Status"] == "InProgress" {
			if cur != nil {
				return nil
			}
			cur = t
		}
	}
	return cur
}

// planned 返回计划中的元素（AC-011-7、AC-068-4，ADR-021、ADR-040）：Status 不是 Done 的任务在 Design 中引用的尚未实现接口与模块
// （接口同时带上所属模块），在 Covers 中引用的尚未被 Done 任务覆盖的需求与验收标准。实现类规则跳过这些元素。
func planned(s *workspace.Snapshot) map[string]bool {
	allTasks := tasks(s)
	headDone := doneInHead(s)
	doneCovers := map[string]bool{}
	for _, t := range allTasks {
		if t.Fields["Status"] != "Done" || !headDone[t.ID] {
			continue
		}
		for _, id := range t.List("Covers") {
			doneCovers[id] = true
			if e := s.Project.ByID[id]; e != nil && (e.Kind == "FR" || e.Kind == "NFR") {
				for _, it := range e.Items {
					doneCovers[it.ID] = true
				}
			}
		}
	}
	anchoredInHead := headAnchoredIFs(s)
	out := map[string]bool{}
	for _, t := range allTasks {
		if t.Fields["Status"] == "Done" {
			continue
		}
		for _, id := range t.List("Design") {
			if e := s.Project.ByID[id]; e != nil && e.Kind == "IF" {
				if anchoredInHead[id] {
					continue // HEAD 源码中已有锚点的接口不再因新 Todo 任务豁免（AC-068-4/B1）
				}
				out[id] = true
				if e.Fields["Module"] != "" {
					out[e.Fields["Module"]] = true
				}
				continue
			}
			if e := s.Project.ByID[id]; e != nil && e.Kind == "EVT" {
				if anchoredInHead[id] {
					continue // HEAD 源码或事件快照中已有锚点的领域事件不再因新 Todo 任务豁免（AC-068-4/B1）
				}
				out[id] = true
				continue
			}
			out[id] = true
		}
		for _, id := range t.List("Covers") {
			if doneCovers[id] {
				continue // 已被 Done 任务覆盖的条目不再因新 Todo 任务豁免（AC-068-4/E1）
			}
			out[id] = true
		}
	}
	return out
}

// adrApproved 判断 ADR 在第 2 版锁文件（且已启用单位批准记录）下是否处于有效批准状态；
// 第 1 版锁文件、无锁文件或尚未有任何单位批准记录的项目保持向后兼容返回 true（AC-068-6）。
func adrApproved(s *workspace.Snapshot, id string) bool {
	if !s.Lock.ByUnit() || len(s.Lock.Units) == 0 {
		return true
	}
	st, ok := approval.Evaluate(s)[strings.TrimSpace(id)]
	return ok && st.State == approval.Approved
}

// sameRepoRoot 判断快照根目录本身就是 git 仓库根（避免在父仓库内的非 git 样本目录误读父仓库的 HEAD）。
func sameRepoRoot(s *workspace.Snapshot) bool {
	if s.Repo == nil {
		return false
	}
	a, err1 := filepath.EvalSymlinks(s.Root)
	b, err2 := filepath.EvalSymlinks(s.Repo.Root())
	if err1 != nil {
		a = filepath.Clean(s.Root)
	}
	if err2 != nil {
		b = filepath.Clean(s.Repo.Root())
	}
	return a == b
}

// headAnchoredIFs 返回在 HEAD 源码（或接口快照）中已存在锚点的接口编号集合（AC-068-4/B1）。
// 未改动文件直接复用内存中的 s.Anchors()，仅对相对 HEAD 有改动/删除的文件查询 git HEAD，保证大仓库性能（NFR-003）。
func headAnchoredIFs(s *workspace.Snapshot) map[string]bool {
	out := map[string]bool{}
	if !sameRepoRoot(s) {
		return out
	}
	if b, err := s.Repo.FileAt("HEAD", workspace.InterfacesFile); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "IF-") {
				out[line] = true
			}
		}
	}
	if b, err := s.Repo.FileAt("HEAD", workspace.EventsFile); err == nil {
		for id := range workspace.ParseEvents(b) {
			out[id] = true
		}
	}
	diffs, err := s.Repo.DiffFiles("HEAD")
	if err != nil {
		return out
	}
	dirty := map[string]bool{}
	for _, fc := range diffs {
		dirty[fc.Path] = true
		if fc.Status == "A" {
			continue
		}
		a, ok := lang.AnalyzerFor(fc.Path)
		if !ok {
			continue
		}
		if b, err := s.Repo.FileAt("HEAD", fc.Path); err == nil {
			for _, d := range a.Anchors(fc.Path, b) {
				out[d.ID] = true
			}
		}
	}
	for _, d := range s.Anchors() {
		if !dirty[d.File] {
			out[d.ID] = true
		}
	}
	return out
}

// casePlanned 判断用例（如 AC-001-1/E1）所属的验收标准或需求是否计划中。
func casePlanned(p map[string]bool, id string) bool {
	ac, _, _ := strings.Cut(id, "/")
	if p[ac] {
		return true
	}
	num, _, ok := strings.Cut(strings.TrimPrefix(ac, "AC-"), "-")
	if !ok {
		return false
	}
	if strings.HasPrefix(num, "N") {
		return p["NFR-"+num[1:]]
	}
	return p["FR-"+num]
}

// moduleGraph 返回非测试代码中实际的跨模块依赖：out[a][b] 表示模块 a import 了模块 b（AC-036-1）。
func moduleGraph(s *workspace.Snapshot) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, im := range crossImports(s) {
		if out[im.from.ID] == nil {
			out[im.from.ID] = map[string]bool{}
		}
		out[im.from.ID][im.to.ID] = true
	}
	return out
}

// instability 返回每个模块的不稳定度 I = 出 /（出 + 入）；没有依赖关系的模块为 0（AC-036-1）。
func instability(s *workspace.Snapshot, g map[string]map[string]bool) map[string]float64 {
	in := map[string]int{}
	for _, tos := range g {
		for to := range tos {
			in[to]++
		}
	}
	out := map[string]float64{}
	for _, m := range modules(s) {
		if o := len(g[m.ID]); o+in[m.ID] > 0 {
			out[m.ID] = float64(o) / float64(o+in[m.ID])
		}
	}
	return out
}

// inspectedTest 是测试检查器从测试文件中提取的测试函数或辅助函数（IF-041）。
type inspectedTest struct {
	lang.TestFunc
	File string
	Kind lang.TestKind
}

var ifTokenRe = regexp.MustCompile(`IF_\d+`)

// traced 判断测试名是否引用 AC 用例或接口（AC-022-1）。
func traced(name string) bool {
	return len(caseRefs(name)) > 0 || ifTokenRe.MatchString(name)
}

// inlineTestInspector 是语言测试检查器的可选行为接口：声明该语言支持在非测试源文件（如 Rust #[cfg(test)]）
// 中内联单元测试，供 inspectTests 动态识别而无需硬编码语言名（FR-084，ADR-051）。
type inlineTestInspector interface {
	InspectsInlineTests() bool
}

// inspectTests 返回有测试检查器的测试文件（及声明支持源文件内联测试的源文件）中的测试函数与辅助函数，
// 以及没有检查器的语言名。
func inspectTests(s *workspace.Snapshot) (out []inspectedTest, missing []string) {
	miss := map[string]bool{}
	for _, f := range s.Sources {
		in, ok := lang.InspectorFor(f.Path)
		if f.Kind == lang.NotTest {
			if !ok {
				continue
			}
			ia, inlineOK := in.(inlineTestInspector)
			if !inlineOK || !ia.InspectsInlineTests() {
				continue
			}
		} else if !ok {
			if f.Lang != nil {
				miss[f.Lang.Name()] = true
			}
			continue
		}
		src, err := f.Content()
		if err != nil {
			continue
		}
		kind := f.Kind
		if kind == lang.NotTest {
			kind = lang.Unit
		}
		for _, tf := range in.Tests(f.Path, src) {
			out = append(out, inspectedTest{TestFunc: tf, File: f.Path, Kind: kind})
		}
	}
	for l := range miss {
		missing = append(missing, l)
	}
	sort.Strings(missing)
	return out, missing
}

// 仅在有待验收用例时核对全部报告，保留原始测试结果用于逐例诊断。
func integrationViolations(s *workspace.Snapshot) []engine.Violation {
	var out []engine.Violation
	for _, problem := range s.IntegrationProblems {
		file, _, _ := strings.Cut(problem, "：")
		out = append(out, engine.Violation{File: file, Line: 1, Msg: problem, Fix: "核对测试输入和报告路径后运行 harness check integration"})
	}
	if len(s.Reports) == 0 {
		out = append(out, engine.Violation{File: ".", Line: 1, Msg: "输入缺失：没有测试报告（harness.json 的 testReports：" + strings.Join(s.Config.TestReports, ", ") + "）", Fix: "配置测试命令与 testReports 后运行 harness check integration"})
	}
	return out
}
