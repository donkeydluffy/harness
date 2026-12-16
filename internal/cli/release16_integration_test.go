package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/rules/engine"
)

func r16Git(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	c.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Alice", "GIT_AUTHOR_EMAIL=alice@example.com",
		"GIT_COMMITTER_NAME=Alice", "GIT_COMMITTER_EMAIL=alice@example.com",
	)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func runCLICur(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Main(args, &out, &errb)
	return out.String(), errb.String(), code
}

// TestRelease16_EndToEnd_FR071_FR072_FR073 验证 Release 16 三大能力（FR-071 质量场景树、
// FR-072 领域事件与异步流、FR-073 演进耦合与模块热点）在真实 git 仓库中的 CLI 与评审页全链路联动。
func TestRelease16_EndToEnd_FR071_FR072_FR073(t *testing.T) {
	dir := writePreviewRepo(t, map[string]string{
		"go.mod": "module r16demo\n\ngo 1.21\n",
		"harness.json": `{
  "languages": ["go"],
  "quality": {"attributes": ["Compliance"], "requireFitness": true},
  "evolution": {"windowCommits": 50, "minSamples": 4, "minCoChanges": 3, "couplingThreshold": 0.5, "minCommits": 4, "maxFiles": 2}
}
`,
		"docs/PRD.md": "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n" +
			"## 2. 统一语言\n\n| ID | 术语 | 代码名 | 定义 | 禁用别名 |\n|---|---|---|---|---|\n| TERM-001 | 订单 | Order | 交易记录 | |\n\n" +
			"## 3. 功能需求\n\n### FR-001 下单并异步通知\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 下单并发布领域事件。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 失败\n\n" +
			"## 4. 非功能需求\n\n不预留扩展。\n\n" +
			"### NFR-001 依赖稳定性\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P0\n- Attribute: Maintainability\n- Stimulus: 新增业务模块\n- Environment: CI 检查\n- Response: 模块间无依赖违规\n- Fitness: deps.05\n\n- AC-N001-1: 依赖无环。\n  - AC-N001-1/N1: 通过\n  - AC-N001-1/E1: 违规\n\n" +
			"### NFR-002 合规人工复核\n- Status: Active\n- Release: 1\n- Type: Constraint\n- Priority: P1\n- Attribute: Compliance\n- Stimulus: 发布前安全审查\n- Environment: 生产发布\n- Response: 留存人工复核记录\n- Fitness: manual (合规审计需人工签核)\n\n- AC-N002-1: 留存合规记录。\n  - AC-N002-1/N1: 通过\n  - AC-N002-1/B1: 豁免\n\n" +
			"## 8. 变更日志\n\n| ID | 日期 | 动作 | 对象 | 说明 |\n|---|---|---|---|---|\n| CHG-001 | 2026-12-16 | 新增 | FR-001 | 初稿 |\n",
		"docs/architecture/overview.md": "# 架构总览：r16demo\n\n- Status: Draft\n\n" +
			"### MOD-01 order\n- Status: Active\n- Paths: internal/order/**\n- Public: internal/order/order.go\n- Depends:\n- Interfaces: IF-001\n- Covers: FR-001, NFR-001, NFR-002\n- Owner: @alice\n- Core: true\n- Coverage: 80\n\n" +
			"### MOD-02 notify\n- Status: Active\n- Paths: internal/notify/**\n- Public: internal/notify/notify.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Owner: @bob\n- Core: false\n- Coverage: 80\n",
		"docs/architecture/modules/MOD-01-order.md": "# MOD-01\n\n- Status: Draft\n\n### IF-001 CreateOrder\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\nfunc CreateOrder(id string) error\n```\n",
		"docs/architecture/events.md":               "# 领域事件\n\n- Status: Draft\n\n### EVT-01 OrderCreated\n- Status: Active\n- Publisher: MOD-01\n- Subscribers: MOD-02\n- Covers: FR-001\n- Domain: Order\n- Channel: order.created\n- Delivery: at-least-once\n\n```go\n// EVT-01\ntype OrderCreated struct {\n\tOrderID string\n\tAmount  int64\n}\n```\n",
		"docs/architecture/flows.md":                "# 调用流程\n\n- Status: Draft\n\n### FLOW-01 下单与异步通知\n- Covers: FR-001\n- Steps: MOD-01 -> IF-001, MOD-01 => EVT-01, EVT-01 => MOD-02\n",
		"internal/order/order.go":                   "package order\n\n// harness:IF-001\nfunc CreateOrder(id string) error { return nil }\n\n// harness:EVT-01\ntype OrderCreated struct {\n\tOrderID string\n\tAmount  int64\n}\n",
		"internal/order/helper.go":                  "package order\n\nfunc helper(v int) int { return v }\n",
		"internal/notify/notify.go":                 "package notify\n\nfunc Notify(v int) int { return v }\n",
	})
	t.Chdir(dir)

	// 1. 构造真实 Git 提交历史（5 次按任务聚合的共现改动，触发 MOD-01/MOD-02 隐性跨 Owner 共现与 MOD-01 热点）。
	r16Git(t, dir, "init")
	r16Git(t, dir, "add", ".")
	r16Git(t, dir, "commit", "-m", "init\n\nTask: T-001")
	for i := 2; i <= 5; i++ {
		if err := os.WriteFile(filepath.Join(dir, "internal/order/helper.go"), []byte(fmt.Sprintf("package order\n\nfunc helper(v int) int { return v + %d }\n", i)), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "internal/notify/notify.go"), []byte(fmt.Sprintf("package notify\n\nfunc Notify(v int) int { return v + %d }\n", i)), 0o644); err != nil {
			t.Fatal(err)
		}
		r16Git(t, dir, "add", "internal/order/helper.go", "internal/notify/notify.go")
		r16Git(t, dir, "commit", "-m", fmt.Sprintf("evolve %d\n\nTask: T-%03d", i, i))
	}

	// 2. FR-072: harness snapshot 分别写出 interfaces.txt 与 events.txt 且互不污染。
	if _, errb, code := runCLICur(t, "snapshot"); code != 0 {
		t.Fatalf("snapshot 失败：%d %s", code, errb)
	}
	ifTxt, err := os.ReadFile(filepath.Join(dir, "docs/architecture/interfaces.txt"))
	if err != nil {
		t.Fatalf("读取 interfaces.txt 失败：%v", err)
	}
	evtTxt, err := os.ReadFile(filepath.Join(dir, "docs/architecture/events.txt"))
	if err != nil {
		t.Fatalf("读取 events.txt 失败：%v", err)
	}
	if strings.Contains(string(ifTxt), "EVT-01") || !strings.Contains(string(ifTxt), "IF-001\nfunc CreateOrder") {
		t.Fatalf("interfaces.txt 内容异常：\n%s", ifTxt)
	}
	if strings.Contains(string(evtTxt), "IF-001") || !strings.Contains(string(evtTxt), "EVT-01\ntype OrderCreated struct { OrderID string; Amount int64 }") {
		t.Fatalf("events.txt 内容异常：\n%s", evtTxt)
	}

	// 3. FR-072: harness trace --format json 结构化断言 FR-001 覆盖含 EVT-01。
	traceOut, errb, code := runCLICur(t, "trace", "--format", "json")
	if code != 0 {
		t.Fatalf("trace 失败：%d %s", code, errb)
	}
	var traceRep struct {
		Rows []struct {
			Requirement string   `json:"requirement"`
			Elements    []string `json:"elements"`
		} `json:"rows"`
	}
	if err := json.Unmarshal([]byte(traceOut), &traceRep); err != nil {
		t.Fatalf("解析 trace JSON 失败：%v\n%s", err, traceOut)
	}
	foundEVT := false
	for _, r := range traceRep.Rows {
		if r.Requirement == "FR-001" {
			for _, el := range r.Elements {
				if el == "EVT-01" {
					foundEVT = true
				}
			}
		}
	}
	if !foundEVT {
		t.Fatalf("trace FR-001 应包含 EVT-01：%s", traceOut)
	}

	// 4. FR-071: harness trace --quality 结构化校验 Maintainability(pass, deps.05) 与 Compliance(manual)。
	qJSON, errb, code := runCLICur(t, "trace", "--quality", "--format", "json")
	if code != 0 {
		t.Fatalf("trace --quality json 失败：%d %s", code, errb)
	}
	var qRep app.QualityTreeReport
	if err := json.Unmarshal([]byte(qJSON), &qRep); err != nil {
		t.Fatalf("解析 quality JSON 失败：%v\n%s", err, qJSON)
	}
	gotNFR1, gotNFR2 := false, false
	for _, g := range qRep.Groups {
		for _, it := range g.Items {
			if g.Attribute == "Maintainability" && it.ID == "NFR-001" {
				if it.Status != "pass" || len(it.Fitness) != 1 || it.Fitness[0] != "deps.05" {
					t.Fatalf("NFR-001 守护状态或绑定规则不符：%+v", it)
				}
				gotNFR1 = true
			}
			if g.Attribute == "Compliance" && it.ID == "NFR-002" {
				if it.Status != "manual" || !strings.Contains(it.Manual, "合规审计") {
					t.Fatalf("NFR-002 人工豁免状态不符：%+v", it)
				}
				gotNFR2 = true
			}
		}
	}
	if !gotNFR1 || !gotNFR2 {
		t.Fatalf("质量场景树缺少预期分组条目：%+v", qRep.Groups)
	}
	qMD, errb, code := runCLICur(t, "trace", "--quality", "--format", "md")
	if code != 0 || !strings.Contains(qMD, "NFR-001") || !strings.Contains(qMD, "deps.05") || !strings.Contains(qMD, "pass") || !strings.Contains(qMD, "NFR-002") || !strings.Contains(qMD, "manual") {
		t.Fatalf("trace --quality md 异常：%d %s%s", code, qMD, errb)
	}

	// 5. FR-073: harness stats --evolution 结构化校验隐性跨 Owner 共现与 MOD-01 热点，且 MD 与 JSON 数值一致。
	evoJSON, errb, code := runCLICur(t, "stats", "--evolution", "--format", "json")
	if code != 0 {
		t.Fatalf("stats --evolution json 失败：%d %s", code, errb)
	}
	var evoRep metrics.EvolutionReport
	if err := json.Unmarshal([]byte(evoJSON), &evoRep); err != nil {
		t.Fatalf("解析 evolution JSON 失败：%v\n%s", err, evoJSON)
	}
	if evoRep.Samples < 4 || len(evoRep.Couplings) == 0 {
		t.Fatalf("演进报告应检出共现样本：%+v", evoRep)
	}
	cp := evoRep.Couplings[0]
	if cp.ModuleA != "MOD-01" || cp.ModuleB != "MOD-02" || cp.CoChanges < 4 || cp.Coupling < 0.5 || !cp.Implicit || !cp.CrossOwner {
		t.Fatalf("共现对字段不符：%+v", cp)
	}
	mod1Hot := false
	mod1Commits := 0
	for _, m := range evoRep.Modules {
		if m.Module == "MOD-01" && m.Commits >= 4 && m.NonTestFiles >= 2 {
			mod1Hot = true
			mod1Commits = m.Commits
		}
	}
	if !mod1Hot {
		t.Fatalf("MOD-01 应达到热点与文件数阈值：%+v", evoRep.Modules)
	}
	evoMD, errb, code := runCLICur(t, "stats", "--evolution", "--format", "md")
	if code != 0 || !strings.Contains(evoMD, "MOD-01") || !strings.Contains(evoMD, "MOD-02") || !strings.Contains(evoMD, "| "+strconv.Itoa(mod1Commits)+" |") || !strings.Contains(evoMD, "| "+strconv.Itoa(cp.CoChanges)+" |") {
		t.Fatalf("stats --evolution md 与 JSON 关键数值不一致：%d\n%s%s", code, evoMD, errb)
	}

	// 6. FR-071/072/073 规则联动：check 实际运行全部目标规则、0 违规，且产出 evo.01/evo.02 非阻断告警。
	chkOut, errb, code := runCLICur(t, "check", "prd", "qual", "arch", "trace", "evt", "if", "evo", "--json")
	if code != 0 {
		t.Fatalf("全链路规则检查应 0 违规退出码 0，得到 %d：\n%s\n%s", code, chkOut, errb)
	}
	var chkRep engine.Report
	if err := json.Unmarshal([]byte(chkOut), &chkRep); err != nil {
		t.Fatalf("解析 check JSON 失败：%v\n%s", err, chkOut)
	}
	if len(chkRep.Violations) != 0 {
		t.Fatalf("不应有违规：%+v", chkRep.Violations)
	}
	ranSet := map[string]bool{}
	for _, r := range chkRep.Ran {
		ranSet[r] = true
	}
	for _, reqRule := range []string{"prd.13", "qual.01", "qual.02", "evt.01", "evt.02", "evt.03", "evt.04", "evt.05", "evo.01", "evo.02"} {
		if !ranSet[reqRule] {
			t.Fatalf("规则 %s 未实际运行：%v", reqRule, chkRep.Ran)
		}
	}
	hasEvo01, hasEvo02 := false, false
	for _, w := range chkRep.Warnings {
		if w.Rule == "evo.01" && w.Warn {
			hasEvo01 = true
		}
		if w.Rule == "evo.02" && w.Warn {
			hasEvo02 = true
		}
	}
	if !hasEvo01 || !hasEvo02 {
		t.Fatalf("应同时发出 evo.01 与 evo.02 非阻断告警：%+v", chkRep.Warnings)
	}

	// 7. 离线评审页联动：数据驱动断言三项 Release 16 视图均注入真实项目数据，零外链。
	pvOut, errb, code := runCLICur(t, "preview", "docs/architecture/overview.md")
	if code != 0 {
		t.Fatalf("preview 失败：%d %s", code, errb)
	}
	htmlBytes, err := os.ReadFile(strings.TrimSpace(pvOut))
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlBytes)
	for _, want := range []string{
		`data-attribute="Maintainability"`, `data-attribute="Compliance"`, `"status":"pass"`, `"status":"manual"`,
		`id="hud-l2-evt"`, `id="l2-evt-edges"`, `"id":"EVT-01"`, `MOD-01 =\u003e EVT-01`, `EVT-01 =\u003e MOD-02`,
		`data-evo-available="true"`, `"available":true`, `"implicit":true`, `"crossOwner":true`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Release 16 综合评审页缺少 %q", want)
		}
	}
	if strings.Contains(html, "http://") || strings.Contains(html, "https://") {
		t.Fatal("离线评审页不应含外部网络链接")
	}
}

// TestRelease16_AllAcceptanceCasesCovered 核查本仓库 docs/PRD.md 中 Release 16（FR-071/072/073）
// 全部验收用例均已在集成测试文件的真实 Go 测试函数名（func Test...）中建立覆盖。
func TestRelease16_AllAcceptanceCasesCovered(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("无法定位当前测试文件路径")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	prdBytes, err := os.ReadFile(filepath.Join(root, "docs", "PRD.md"))
	if err != nil {
		t.Fatal(err)
	}
	caseRe := regexp.MustCompile(`AC-07[123]-\d+/[NEB]\d+`)
	seen := map[string]bool{}
	for _, m := range caseRe.FindAllString(string(prdBytes), -1) {
		seen[m] = true
	}
	var cases []string
	for c := range seen {
		cases = append(cases, c)
	}
	sort.Strings(cases)
	if len(cases) < 46 {
		t.Fatalf("PRD 中 Release 16 验收用例数量异常（期望 >= 46）：%d", len(cases))
	}

	testFuncRe := regexp.MustCompile(`(?m)^func\s+(Test\w+)\s*\(`)
	var testFuncs []string
	err = filepath.WalkDir(filepath.Join(root, "internal"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, "_integration_test.go") {
			return err
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		for _, m := range testFuncRe.FindAllSubmatch(b, -1) {
			testFuncs = append(testFuncs, string(m[1]))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var missing []string
	for _, c := range cases {
		ident := strings.NewReplacer("-", "_", "/", "_").Replace(c)
		found := false
		for _, fn := range testFuncs {
			if strings.Contains(fn, ident) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, c)
		}
	}
	if len(missing) > 0 {
		t.Fatalf("以下 Release 16 验收用例缺少真实集成测试函数（共 %d 条）：%v", len(missing), missing)
	}
}
