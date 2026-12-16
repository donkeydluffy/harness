package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// unitRepo 返回锁文件为第 2 版（按单位批准）的仓库，PRD 与设计尚未批准。
func unitRepo(t *testing.T) string {
	t.Helper()
	dir := lockedRepo(t, basePRD)
	if b, _ := os.ReadFile(filepath.Join(dir, "harness.lock")); !strings.Contains(string(b), `"version": 2`) {
		t.Fatalf("新建的锁文件应为第 2 版：%s", b)
	}
	return dir
}

// approveUnit 在伪终端中执行 harness approve target 并输入 answer。
func approveUnit(t *testing.T, dir, target, answer string) (string, int) {
	t.Helper()
	return inTerminal(t, dir, confirmPrompt, answer, "approve", target)
}

func mustApprove(t *testing.T, dir string, targets ...string) {
	t.Helper()
	for _, target := range targets {
		if out, code := approveUnit(t, dir, target, "y"); code != 0 {
			t.Fatalf("批准 %s 失败：%d %s", target, code, out)
		}
	}
}

// unitRecords 返回锁文件中按单位的批准记录。
func unitRecords(t *testing.T, dir string) map[string]map[string]any {
	t.Helper()
	var l struct{ Units map[string]map[string]any }
	json.Unmarshal([]byte(readFile(t, dir, "harness.lock")), &l)
	return l.Units
}

// approvalWarnings 返回 approve.01 的告警文字。
func approvalWarnings(t *testing.T, dir string) string {
	t.Helper()
	r := runHarness(t, dir, "check", "approve", "--json")
	var rep struct{ Warnings []violation }
	if err := json.Unmarshal([]byte(r.Stdout), &rep); err != nil {
		t.Fatalf("解析输出：%v\n%s", err, r.Stdout)
	}
	var b strings.Builder
	for _, w := range rep.Warnings {
		b.WriteString(w.Msg + "\n")
	}
	if r.Code != 0 {
		t.Fatalf("告警不应影响退出码：%d %s", r.Code, r.Stdout)
	}
	return b.String()
}

func editFile(t *testing.T, dir, rel string, pairs ...string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	b, _ := os.ReadFile(p)
	s := string(b)
	for i := 0; i+1 < len(pairs); i += 2 {
		if !strings.Contains(s, pairs[i]) {
			t.Fatalf("%s 中没有 %q", rel, pairs[i])
		}
		s = strings.Replace(s, pairs[i], pairs[i+1], 1)
	}
	os.WriteFile(p, []byte(s), 0o644)
}

const fr003 = "### FR-003 导出\n- Status: Active\n- Release: 1\n- Priority: P1\n\n- AC-003-1: 导出报告。\n  - AC-003-1/N1: 导出一份\n  - AC-003-1/E1: 目录不可写\n\n## 4. 非功能需求"

// addFR003 新增 FR-003 并登记变更。
func addFR003(t *testing.T, dir string) {
	editFile(t, dir, "docs/PRD.md", "## 4. 非功能需求", fr003,
		"| CHG-001 | 2026-11-25 | 新增 | NFR-001, NFR-002 | 初稿 |", "| CHG-001 | 2026-11-25 | 新增 | NFR-001, NFR-002 | 初稿 |\n| CHG-002 | 2026-11-26 | 新增 | FR-003 | 导出 |")
}

// ---- AC-047-1 按单位记录批准 ----

func TestApprove_AC_047_1_N1(t *testing.T) {
	dir := unitRepo(t)
	mustApprove(t, dir, "prd")
	editFile(t, dir, "docs/PRD.md", "- AC-002-1: 记录问答。", "- AC-002-1: 记录问答与结论。")
	w := approvalWarnings(t, dir)
	if !strings.Contains(w, "FR-002 批准已失效") || strings.Contains(w, "FR-001") || strings.Contains(w, "NFR-001") {
		t.Fatalf("只有 FR-002 应失效：\n%s", w)
	}
}

func TestApprove_AC_047_1_N2(t *testing.T) {
	dir := unitRepo(t)
	mustApprove(t, dir, "prd")
	editFile(t, dir, "docs/PRD.md", "- Current-Release: 1\n", "- Current-Release: 1\n\n背景：补充一段说明。\n")
	w := approvalWarnings(t, dir)
	if !strings.Contains(w, "docs/PRD.md#正文 批准已失效") || strings.Contains(w, "FR-0") {
		t.Fatalf("只有正文应失效：\n%s", w)
	}
}

func TestApprove_AC_047_1_B1(t *testing.T) {
	dir := unitRepo(t)
	mustApprove(t, dir, "prd")
	editFile(t, dir, "docs/PRD.md", "- AC-001-1: 生成骨架。\n", "- AC-001-1: 生成骨架。  \n", "## 3. 功能需求\n", "## 3. 功能需求\t\n\n\n")
	if w := approvalWarnings(t, dir); strings.Contains(w, "docs/PRD.md") || strings.Contains(w, "FR-001") {
		t.Fatalf("只改空白不应失效：\n%s", w)
	}
}

func TestApprove_AC_047_1_E1(t *testing.T) {
	dir := unitRepo(t)
	mustApprove(t, dir, "prd")
	addFR003(t, dir)
	if w := approvalWarnings(t, dir); !strings.Contains(w, "FR-003 未批准") || strings.Contains(w, "FR-001") {
		t.Fatalf("新增的 FR-003 应列为未批准：\n%s", w)
	}
}

// ---- AC-047-2 harness approve 按单位批准 ----

func TestApprove_AC_047_2_N1(t *testing.T) {
	dir := unitRepo(t)
	mustApprove(t, dir, "prd")
	addFR003(t, dir)
	editFile(t, dir, "docs/PRD.md", "- AC-001-1: 生成骨架。", "- AC-001-1: 生成骨架与配置。",
		"| CHG-002 | 2026-11-26 | 新增 | FR-003 | 导出 |", "| CHG-002 | 2026-11-26 | 新增 | FR-003 | 导出 |\n| CHG-002 | 2026-11-26 | 修改 | FR-001 | 生成配置 |")
	out, code := approveUnit(t, dir, "prd", "y")
	for _, want := range []string{"新增 FR-003", "修改 FR-001", "- - AC-001-1: 生成骨架。", "+ - AC-001-1: 生成骨架与配置。", "批准以上 2 个单位"} {
		if !strings.Contains(out, want) {
			t.Errorf("输出应包含 %q：\n%s", want, out)
		}
	}
	if code != 0 {
		t.Fatalf("退出码 %d", code)
	}
	u := unitRecords(t, dir)
	if u["FR-003"]["by"] == "" || u["FR-001"]["hash"] == "" {
		t.Fatalf("批准记录：%v", u)
	}
	if w := approvalWarnings(t, dir); strings.Contains(w, "FR-00") {
		t.Fatalf("批准后不应有 PRD 需求的告警：\n%s", w)
	}
}

func TestApprove_AC_047_2_N2(t *testing.T) {
	dir := unitRepo(t)
	addFR003(t, dir)
	mustApprove(t, dir, "FR-003")
	u := unitRecords(t, dir)
	if len(u) != 1 || u["FR-003"] == nil {
		t.Fatalf("只应批准 FR-003：%v", u)
	}
}

func TestApprove_AC_047_2_E1(t *testing.T) {
	dir := unitRepo(t)
	editFile(t, dir, "docs/PRD.md", "  - AC-002-1/B1: 一轮 5 个问题\n", "")
	before := readFile(t, dir, "harness.lock")
	out, code := approveUnit(t, dir, "prd", "y")
	if code != 1 || !strings.Contains(out, "prd.07") || !strings.Contains(out, "拒绝批准") {
		t.Fatalf("FR-002 检查失败时应拒绝：%d %s", code, out)
	}
	if readFile(t, dir, "harness.lock") != before {
		t.Fatal("拒绝后锁文件不应改变")
	}
}

func TestApprove_AC_047_2_B1(t *testing.T) {
	dir := unitRepo(t)
	mustApprove(t, dir, "prd")
	before := readFile(t, dir, "harness.lock")
	out, code := inTerminal(t, dir, "", "", "approve", "prd")
	if code != 0 || !strings.Contains(out, "没有待批准的内容") {
		t.Fatalf("没有待批准单位时应提示并退出 0：%d %s", code, out)
	}
	if readFile(t, dir, "harness.lock") != before {
		t.Fatal("锁文件不应改变")
	}
}

// ---- AC-047-3 批准链 ----

func TestApprove_AC_047_3_N1(t *testing.T) {
	dir := unitRepo(t)
	mustApprove(t, dir, "prd", "MOD-02")
	if u := unitRecords(t, dir)["MOD-02"]; u == nil {
		t.Fatal("MOD-02 应已批准")
	}
}

func TestApprove_AC_047_3_E1(t *testing.T) {
	dir := unitRepo(t)
	mustApprove(t, dir, "prd")
	addFR003(t, dir)
	editFile(t, dir, "docs/architecture/overview.md", "- Covers: FR-002", "- Covers: FR-002, FR-003")
	out, code := approveUnit(t, dir, "MOD-02", "y")
	if code != 1 || !strings.Contains(out, "FR-003 未批准") {
		t.Fatalf("覆盖未批准的 FR-003 时应拒绝：%d %s", code, out)
	}
	if unitRecords(t, dir)["MOD-02"] != nil {
		t.Fatal("MOD-02 不应被批准")
	}
}

func TestApprove_AC_047_3_E2(t *testing.T) {
	dir := unitRepo(t)
	mustApprove(t, dir, "prd", "MOD-02")
	editFile(t, dir, "docs/PRD.md", "- AC-002-1: 记录问答。", "- AC-002-1: 记录问答与结论。")
	if w := approvalWarnings(t, dir); !strings.Contains(w, "MOD-02 批准已失效：FR-002") {
		t.Fatalf("MOD-02 应因 FR-002 变化失效：\n%s", w)
	}
}

func TestApprove_AC_047_3_B1(t *testing.T) {
	dir := unitRepo(t)
	mustApprove(t, dir, "prd", "MOD-02")
	editFile(t, dir, "docs/PRD.md", "- AC-002-1: 记录问答。\n", "- AC-002-1: 记录问答。   \n")
	if w := approvalWarnings(t, dir); strings.Contains(w, "MOD-02") {
		t.Fatalf("FR-002 只改空白，MOD-02 不应失效：\n%s", w)
	}
}

// ---- AC-047-6 Release 1 锁文件迁移 ----

// legacyApproved 返回 Release 1 格式的锁文件仓库：PRD 与 files 中各设计文件的文件头为 Approved，
// 锁文件为第 1 版并按文件记录了它们当前内容的批准。
func legacyApproved(t *testing.T, files ...string) string {
	t.Helper()
	dir := lockedRepo(t, basePRD)
	rels := append([]string{"docs/PRD.md"}, files...)
	for _, rel := range rels {
		editFile(t, dir, rel, "- Status: Draft", "- Status: Approved")
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var legacy []map[string]string
	for _, rel := range rels {
		legacy = append(legacy, map[string]string{"artifact": rel, "hash": s.ApprovalHash(rel), "by": "dev", "at": "2026-11-26T00:00:00Z"})
	}
	var l map[string]any
	json.Unmarshal([]byte(readFile(t, dir, "harness.lock")), &l)
	l["version"], l["approvals"], l["phase"] = 1, legacy, "implementation"
	delete(l, "units")
	b, _ := json.MarshalIndent(l, "", "  ")
	writeFile(t, dir, "harness.lock", string(b)+"\n")
	return dir
}

func lockOK(t *testing.T, dir string) {
	t.Helper()
	if r := runHarness(t, dir, "lock"); r.Code != 0 {
		t.Fatalf("harness lock 失败：%s%s", r.Stdout, r.Stderr)
	}
}

func TestLock_AC_047_6_N1(t *testing.T) {
	dir := legacyApproved(t, "docs/architecture/overview.md", "docs/architecture/modules/modules.md")
	// PRD 曾在修改前批准过一次：只看最近一次批准，较早的记录不算失效。
	editFile(t, dir, "harness.lock", `"approvals": [`, `"approvals": [{"artifact": "docs/PRD.md", "hash": "sha256:old", "by": "dev", "at": "2026-11-25T00:00:00Z"},`)
	lockOK(t, dir)
	var l struct {
		Audit map[string]struct{ Valid, Invalid []string }
	}
	json.Unmarshal([]byte(readFile(t, dir, "harness.lock")), &l)
	if m := l.Audit["unit-migration"]; len(m.Invalid) != 0 || len(m.Valid) != 3 {
		t.Errorf("审计记录：%+v", m)
	}
	u := unitRecords(t, dir)
	for _, id := range []string{"FR-001", "FR-002", "NFR-001", "TERM-001", "OQ-001", "docs/PRD.md#正文", "MOD-01", "MOD-02", "EXT-01", "IF-001", "IF-002"} {
		if u[id] == nil || u[id]["by"] == "" {
			t.Errorf("%s 应迁移为已批准：%v", id, u[id])
		}
	}
	if u["FLOW-01"] != nil {
		t.Error("未批准的 flows.md 中的 FLOW-01 不应迁移")
	}
	lk := readFile(t, dir, "harness.lock")
	if (!strings.Contains(lk, `"version": 2`) && !strings.Contains(lk, `"version": 3`)) || !strings.Contains(lk, `"unit-migration"`) || len(approvals(t, dir)) != 0 {
		t.Fatalf("迁移后应为按单位批准版本并写审计记录：%s", lk)
	}
	if w := approvalWarnings(t, dir); strings.Contains(w, "FR-001") || strings.Contains(w, "MOD-02") {
		t.Fatalf("迁移的单位应为已批准：\n%s", w)
	}
}

func TestLock_AC_047_6_E1(t *testing.T) {
	dir := legacyApproved(t, "docs/architecture/overview.md")
	editFile(t, dir, "docs/architecture/overview.md", "- Covers: FR-002", "- Covers: FR-001, FR-002", "- Status: Approved", "- Status: Draft")
	lockOK(t, dir)
	u := unitRecords(t, dir)
	if u["FR-001"] == nil {
		t.Error("PRD 的批准仍有效，FR-001 应已批准")
	}
	for _, id := range []string{"MOD-01", "MOD-02", "EXT-01"} {
		if u[id] != nil {
			t.Errorf("批准已失效的架构声明中的 %s 不应迁移", id)
		}
	}
	var l struct {
		Audit map[string]struct{ Invalid []string }
	}
	json.Unmarshal([]byte(readFile(t, dir, "harness.lock")), &l)
	if got := l.Audit["unit-migration"].Invalid; len(got) != 1 || got[0] != "docs/architecture/overview.md" {
		t.Errorf("审计记录应列出失效的产物：%v", got)
	}
}

func TestLock_AC_047_6_B1(t *testing.T) {
	dir := legacyApproved(t)
	lockOK(t, dir)
	before := readFile(t, dir, "harness.lock")
	lockOK(t, dir)
	if readFile(t, dir, "harness.lock") != before {
		t.Fatal("已是第 2 版的锁文件再次 harness lock，批准记录不应变化")
	}
}

func TestApprove_AC_047_1_N3(t *testing.T) {
	dir := unitRepo(t)
	writeFile(t, dir, "docs/dependencies.md", "# 依赖白名单\n\n| 包 | 生态 | License | ADR |\n|---|---|---|---|\n")
	if w := approvalWarnings(t, dir); !strings.Contains(w, "docs/dependencies.md#正文 未批准") {
		t.Fatalf("依赖白名单的正文应是批准单位：\n%s", w)
	}
	mustApprove(t, dir, "docs/dependencies.md")
	editFile(t, dir, "docs/dependencies.md", "|---|---|---|---|\n", "|---|---|---|---|\n| github.com/x/y | go | MIT | ADR-001 |\n")
	if w := approvalWarnings(t, dir); !strings.Contains(w, "docs/dependencies.md#正文 批准已失效") {
		t.Fatalf("新增一行后白名单正文的批准应失效：\n%s", w)
	}
}

// ---- AC-065-3 审批前校验未来版本 Active 需求的用例完整性 ----

func addFutureFR003(t *testing.T, dir, cases string) {
	t.Helper()
	future := "### FR-003 未来功能\n- Status: Active\n- Release: 2\n- Priority: P1\n\n- AC-003-1: 导出报告。\n" + cases + "\n## 4. 非功能需求"
	editFile(t, dir, "docs/PRD.md", "## 4. 非功能需求", future,
		"| CHG-001 | 2026-11-25 | 新增 | NFR-001, NFR-002 | 初稿 |",
		"| CHG-001 | 2026-11-25 | 新增 | NFR-001, NFR-002 | 初稿 |\n| CHG-002 | 2026-12-09 | 新增 | FR-003 | 未来功能 |")
}

func TestApprove_AC_065_3_N1(t *testing.T) {
	dir := unitRepo(t)
	addFutureFR003(t, dir, "  - AC-003-1/N1: 正常导出\n  - AC-003-1/E1: 目录不可写\n")
	mustApprove(t, dir, "FR-003")
	if unitRecords(t, dir)["FR-003"] == nil {
		t.Fatal("未来版本 Active 需求用例齐全，应批准成功")
	}
}

func TestApprove_AC_065_3_E1(t *testing.T) {
	dir := unitRepo(t)
	addFutureFR003(t, dir, "  - AC-003-1/E1: 目录不可写\n")
	// 常规 harness check prd 仍沿用 AC-019-2/B2 不报告。
	wantPass(t, checkJSON(t, dir, "prd.07"))
	// 批准时已写用例但缺少 N 用例，必须拒绝并列出缺失的验收标准。
	out, code := approveUnit(t, dir, "FR-003", "y")
	if code != 1 || !strings.Contains(out, "prd.07") || !strings.Contains(out, "AC-003-1") {
		t.Fatalf("已写 E 用例但缺少 N 用例的未来版本 Active 需求应拒绝批准并列出 AC-003-1：%d %s", code, out)
	}
	if unitRecords(t, dir)["FR-003"] != nil {
		t.Fatal("拒绝批准时不应写入 FR-003 的批准记录")
	}
}

func TestApprove_AC_065_3_B1(t *testing.T) {
	dir := unitRepo(t)
	addFutureFR003(t, dir, "")
	mustApprove(t, dir, "FR-003")
	if unitRecords(t, dir)["FR-003"] == nil {
		t.Fatal("0 条用例的未来版本占位验收标准不应因缺少用例而拒绝批准")
	}
}
