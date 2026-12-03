package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	ownerRule = `{"id": "acme.01", "kind": "required", "entity": "FR", "field": "Owner", "message": "写明负责人", "samples": "rules/acme.01"}`
	printRule = `{"id": "acme.02", "kind": "forbid", "paths": ["internal/**"], "pattern": "fmt\\.Println", "message": "用日志", "samples": "rules/acme.02"}`
	tbdRule   = `{"id": "acme.03", "kind": "forbid", "paths": ["docs/**"], "pattern": "待定", "message": "设计不留待定项", "samples": "rules/acme.03", "approveFor": ["design"]}`
	frOnly    = "# PRD\n\n- Status: Draft\n- Current-Release: 1\n\n### FR-001 a\n- Status: Active\n"
)

// ruleSamples 返回三条规则的违规样本与合规样本。
func ruleSamples() map[string]string {
	return map[string]string{
		"rules/acme.01/violation/docs/PRD.md":   frOnly,
		"rules/acme.01/ok/docs/PRD.md":          frOnly + "- Owner: alice\n",
		"rules/acme.02/violation/internal/a.go": "package a\n\nfunc f() { fmt.Println(1) }\n",
		"rules/acme.02/ok/internal/a.go":        "package a\n",
		"rules/acme.03/violation/docs/PRD.md":   frOnly + "\n范围待定。\n",
		"rules/acme.03/ok/docs/PRD.md":          frOnly,
	}
}

func rulesConfig(defs ...string) string {
	return "{\n  \"rules\": [" + strings.Join(defs, ", ") + "]\n}\n"
}

// customRepo 返回登记了 defs 的项目（PRD 为 basePRD，其中的 FR 没有 Owner 字段）。
func customRepo(t *testing.T, defs ...string) string {
	t.Helper()
	files := ruleSamples()
	files["docs/PRD.md"] = basePRD
	files["harness.json"] = rulesConfig(defs...)
	files["internal/x/x.go"] = "package x\n\nimport \"fmt\"\n\nfunc F() { fmt.Println(1) }\n"
	return writeTree(t, files)
}

// ---- AC-046-1 声明式规则 ----

func TestCheck_AC_046_1_N1(t *testing.T) {
	c := checkJSON(t, customRepo(t, ownerRule), "acme")
	v := wantViolation(t, c, "acme.01", "FR-001 缺少字段 Owner", "写明负责人")
	if v.File != "docs/PRD.md" {
		t.Fatalf("位置：%+v", v)
	}
	wantViolation(t, c, "acme.01", "FR-002 缺少字段 Owner")
}

func TestCheck_AC_046_1_N2(t *testing.T) {
	c := checkJSON(t, customRepo(t, printRule), "acme.02")
	if v := wantViolation(t, c, "acme.02", "fmt\\.Println"); v.File != "internal/x/x.go" || v.Line != 5 {
		t.Fatalf("应报告文件与行号：%+v", v)
	}
}

func TestCheck_AC_046_1_E1(t *testing.T) {
	c := checkJSON(t, customRepo(t, strings.Replace(ownerRule, `"required"`, `"magic"`, 1)), "acme")
	wantViolation(t, c, "acme.01", "不支持", "magic")
}

// ---- AC-046-3 登记并纳入锁文件 ----

func TestCustom_AC_046_3_N1(t *testing.T) {
	r := runHarness(t, customRepo(t, ownerRule), "check")
	if r.Code != 1 || !strings.Contains(r.Stdout, "[acme.01]") {
		t.Fatalf("harness check 应运行登记的规则：%d %s", r.Code, r.Stdout)
	}
}

func TestCustom_AC_046_3_E1(t *testing.T) {
	files := traced(t, basePRD)
	for k, v := range ruleSamples() {
		files[k] = v
	}
	files["harness.json"] = rulesConfig(printRule)
	addGenerated(t, files)
	dir := writeTree(t, files)
	lockOK(t, dir)
	wantPass(t, checkJSON(t, dir, "acme"))
	editFile(t, dir, "harness.json", "用日志", "改用日志")
	wantViolation(t, checkJSON(t, dir, "acme"), "acme.02", "与锁文件不一致")
	editFile(t, dir, "docs/PRD.md", "| CHG-001 | 2026-11-25 | 新增 | NFR-001, NFR-002 | 初稿 |", "| CHG-001 | 2026-11-25 | 新增 | NFR-001, NFR-002 | 初稿 |\n| CHG-002 | 2026-11-26 | 修改 | harness.json | 规则说明 |")
	lockOK(t, dir)
	editFile(t, dir, "rules/acme.02/ok/internal/a.go", "package a\n", "package a // ok\n")
	wantViolation(t, checkJSON(t, dir, "acme"), "acme.02", "与锁文件不一致")
}

// ---- AC-046-4 样本 ----

func TestCheck_AC_046_4_N1(t *testing.T) {
	c := checkJSON(t, customRepo(t, ownerRule), "acme")
	for _, v := range c.vs {
		if strings.Contains(v.Msg, "失效") {
			t.Fatalf("样本符合预期时规则不应失效：%+v", v)
		}
	}
	wantViolation(t, c, "acme.01", "缺少字段 Owner")
}

func TestCheck_AC_046_4_E1(t *testing.T) {
	dir := customRepo(t, ownerRule)
	editFile(t, dir, "rules/acme.01/violation/docs/PRD.md", "- Status: Active\n", "- Status: Active\n- Owner: bob\n")
	c := checkJSON(t, dir, "acme")
	wantViolation(t, c, "acme.01", "违规样本", "失效")
	for _, v := range c.vs {
		if strings.Contains(v.Msg, "缺少字段") {
			t.Fatalf("失效的规则不应运行：%+v", v)
		}
	}
}

func TestCheck_AC_046_4_E2(t *testing.T) {
	files := ruleSamples()
	delete(files, "rules/acme.01/ok/docs/PRD.md")
	files["docs/PRD.md"] = basePRD
	files["harness.json"] = rulesConfig(ownerRule)
	wantViolation(t, checkJSON(t, writeTree(t, files), "acme"), "acme.01", "缺少样本 rules/acme.01/ok")
}

// ---- AC-046-5 编号前缀 ----

func TestCheck_AC_046_5_N1(t *testing.T) {
	c := checkJSON(t, customRepo(t, ownerRule), "acme")
	for _, v := range c.vs {
		if strings.Contains(v.Msg, "定义有误") {
			t.Fatalf("acme.01 应通过编号校验：%+v", v)
		}
	}
}

func TestCheck_AC_046_5_E1(t *testing.T) {
	c := checkJSON(t, customRepo(t, strings.Replace(ownerRule, "acme.01", "prd.01", 1)), "prd.01")
	wantViolation(t, c, "prd.01", "与内置规则冲突")
}

func TestCheck_AC_046_5_E2(t *testing.T) {
	r := runHarness(t, customRepo(t, strings.Replace(ownerRule, `"acme.01"`, `"01"`, 1)), "check")
	if r.Code != 1 || !strings.Contains(r.Stdout, "编号须为 <项目前缀>.<两位以上序号>") {
		t.Fatalf("没有前缀的编号应失败：%d %s", r.Code, r.Stdout)
	}
}

// ---- AC-046-7 批准前检查 ----

// tbdRepo 返回登记了 acme.03（设计元素的批准前检查）的第 2 版锁文件仓库；FR-002 与 MOD-02 都含"待定"。
func tbdRepo(t *testing.T) string {
	t.Helper()
	dir := unitRepo(t)
	for k, v := range ruleSamples() {
		writeFile(t, dir, k, v)
	}
	writeFile(t, dir, "harness.json", rulesConfig(tbdRule))
	editFile(t, dir, "docs/PRD.md", "- AC-002-1: 记录问答。", "- AC-002-1: 记录问答，保留期限待定。",
		"| CHG-001 | 2026-11-25 | 新增 | NFR-001, NFR-002 | 初稿 |", "| CHG-001 | 2026-11-25 | 新增 | NFR-001, NFR-002 | 初稿 |\n| CHG-002 | 2026-11-26 | 修改 | FR-002 | 保留期限 |")
	editFile(t, dir, "docs/architecture/overview.md", "- Coverage: 70\n", "- Coverage: 70\n\n存储实现待定。\n")
	return dir
}

func TestApprove_AC_046_7_N1(t *testing.T) {
	dir := tbdRepo(t)
	mustApprove(t, dir, "prd")
	out, code := approveUnit(t, dir, "MOD-02", "y")
	if code != 1 || !strings.Contains(out, "acme.03") || !strings.Contains(out, "拒绝批准") {
		t.Fatalf("违反批准前检查的模块应被拒绝：%d %s", code, out)
	}
	if unitRecords(t, dir)["MOD-02"] != nil {
		t.Fatal("MOD-02 不应被批准")
	}
	mustApprove(t, dir, "MOD-01") // 违规只落在 MOD-02 内，不影响其他设计元素
}

func TestApprove_AC_046_7_N2(t *testing.T) {
	dir := tbdRepo(t)
	mustApprove(t, dir, "prd")
	if unitRecords(t, dir)["FR-002"] == nil {
		t.Fatal("登记在设计元素上的规则不应影响需求的批准")
	}
}

func TestCheck_AC_046_7_E1(t *testing.T) {
	r := runHarness(t, customRepo(t, strings.Replace(tbdRule, `["design"]`, `["module"]`, 1)), "check", "acme")
	if r.Code != 1 || !strings.Contains(r.Stdout, `批准单位类型 "module" 不存在`) {
		t.Fatalf("不存在的批准单位类型应失败：%d %s", r.Code, r.Stdout)
	}
}

// cmdRule 是外部命令规则 acme.04：脚本对标题为"过时"的 FR 报告违规；输入中出现"澄清"（只在主项目的 PRD 中）时执行 mode。
func cmdRule(extra string) string {
	return `{"id": "acme.04", "kind": "command", "command": "sh scripts/acme04.sh", "files": ["scripts/*.sh"], "samples": "rules/acme.04"` + extra + `}`
}

func cmdScript(mode string) string {
	return "in=$(cat)\ncase \"$in\" in\n" +
		`*'"title":"过时'*) echo '[{"file": "docs/PRD.md", "line": 6, "message": "FR-001 标题过时", "fix": "改标题"}]' ;;` + "\n" +
		"*'\"title\":\"澄清'*) " + mode + " ;;\n" +
		"*) echo '[]' ;;\nesac\n"
}

func cmdFiles(mode string) map[string]string {
	return map[string]string{
		"scripts/acme04.sh":                   cmdScript(mode),
		"rules/acme.04/violation/docs/PRD.md": strings.Replace(frOnly, "FR-001 a", "FR-001 过时", 1),
		"rules/acme.04/ok/docs/PRD.md":        frOnly,
		"internal/x/x.go":                     "package x\n",
	}
}

func cmdRepo(t *testing.T, mode, extra string) string {
	t.Helper()
	files := cmdFiles(mode)
	files["docs/PRD.md"] = basePRD
	files["harness.json"] = rulesConfig(cmdRule(extra))
	return writeTree(t, files)
}

// ---- AC-046-2 外部命令规则 ----

func TestCheck_AC_046_2_N1(t *testing.T) {
	dir := cmdRepo(t, "echo '[]'", "")
	editFile(t, dir, "docs/PRD.md", "### FR-002 澄清", "### FR-002 过时")
	v := wantViolation(t, checkJSON(t, dir, "acme"), "acme.04", "FR-001 标题过时")
	if v.File != "docs/PRD.md" || v.Line != 6 || v.Fix != "改标题" {
		t.Fatalf("应按命令输出报告文件、行号与修复建议：%+v", v)
	}
}

func TestCheck_AC_046_2_N2(t *testing.T) {
	wantPass(t, checkJSON(t, cmdRepo(t, "echo '[]'", ""), "acme"))
}

func TestCheck_AC_046_2_E1(t *testing.T) {
	wantViolation(t, checkJSON(t, cmdRepo(t, "echo 'oops not json'", ""), "acme"), "acme.04", "不是合法的违规 JSON", "oops not json")
}

func TestCheck_AC_046_2_E2(t *testing.T) {
	wantViolation(t, checkJSON(t, cmdRepo(t, "echo boom >&2; exit 2", ""), "acme"), "acme.04", "退出码 2", "boom")
}

func TestCheck_AC_046_2_E3(t *testing.T) {
	wantViolation(t, checkJSON(t, cmdRepo(t, "sleep 5", `, "timeout": 1`), "acme"), "acme.04", "超时", "1 秒")
}

func TestGate_AC_046_2_B1(t *testing.T) {
	dir := cmdRepo(t, "touch ran.marker; echo '[]'", "")
	hook(t, dir, "PreToolUse", writeTool(dir, "docs/PRD.md", basePRD+"\n"))
	os.WriteFile(filepath.Join(dir, "docs/PRD.md"), []byte(basePRD+"\n"), 0o644)
	hook(t, dir, "PostToolUse", writeTool(dir, "docs/PRD.md", basePRD+"\n"))
	if _, err := os.Stat(filepath.Join(dir, "ran.marker")); err == nil {
		t.Fatal("写入门禁不应运行外部命令规则")
	}
	checkJSON(t, dir, "acme")
	if _, err := os.Stat(filepath.Join(dir, "ran.marker")); err != nil {
		t.Fatal("全量检查应运行外部命令规则")
	}
}

// ---- AC-046-3 脚本纳入锁文件 ----

func TestCheck_AC_046_3_N1(t *testing.T) {
	dir := cmdRepo(t, "echo '[]'", "")
	editFile(t, dir, "docs/PRD.md", "### FR-002 澄清", "### FR-002 过时")
	r := runHarness(t, dir, "check")
	if r.Code != 1 || !strings.Contains(r.Stdout, "[acme.04]") {
		t.Fatalf("harness check 应运行登记的外部命令规则：%d %s", r.Code, r.Stdout)
	}
}

// lockedCmdRepo 返回已锁定、检查通过的外部命令规则项目。
func lockedCmdRepo(t *testing.T) string {
	t.Helper()
	files := traced(t, basePRD)
	for k, v := range cmdFiles("echo '[]'") {
		files[k] = v
	}
	files["harness.json"] = rulesConfig(cmdRule(""))
	addGenerated(t, files)
	dir := writeTree(t, files)
	lockOK(t, dir)
	wantPass(t, checkJSON(t, dir, "acme"))
	return dir
}

func TestCheck_AC_046_3_E1(t *testing.T) {
	dir := lockedCmdRepo(t)
	editFile(t, dir, "harness.json", `"sh scripts/acme04.sh"`, `"sh ./scripts/acme04.sh"`)
	wantViolation(t, checkJSON(t, dir, "acme"), "acme.04", "与锁文件不一致")
}

func TestCheck_AC_046_3_E2(t *testing.T) {
	dir := lockedCmdRepo(t)
	editFile(t, dir, "scripts/acme04.sh", "*) echo '[]' ;;", "*) echo '[]'  ;;")
	wantViolation(t, checkJSON(t, dir, "acme"), "acme.04", "与锁文件不一致")
}

// ---- AC-046-4 外部命令规则同样先运行样本 ----

func TestCheck_AC_046_4_B1(t *testing.T) {
	dir := cmdRepo(t, "echo '[]'", "")
	os.WriteFile(filepath.Join(dir, "scripts/acme04.sh"), []byte("cat >/dev/null; echo '[]'\n"), 0o644)
	wantViolation(t, checkJSON(t, dir, "acme"), "acme.04", "违规样本", "失效")
}

// ---- AC-046-6 文档约定不得联网 ----

func TestDocs_AC_046_6_N1(t *testing.T) {
	b, err := os.ReadFile("../../docs/architecture/formats.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "## 11. 外部命令规则")
	if i < 0 || !strings.Contains(s[i:], "不得联网") {
		t.Fatal("formats.md 第 11 节应写明外部命令规则不得联网")
	}
}

func TestCheck_AC_046_6_B1(t *testing.T) {
	// 脚本先访问本机的关闭端口（不出本机），再输出一条违规；harness 不拦截联网，照常按输出判定。
	dir := cmdRepo(t, `curl -s -m 2 http://127.0.0.1:9/ >/dev/null 2>&1; echo "$?" > net.marker; echo '[{"file": "docs/PRD.md", "line": 1, "message": "联网后的结果"}]'`, "")
	wantViolation(t, checkJSON(t, dir, "acme"), "acme.04", "联网后的结果")
	if _, err := os.Stat(filepath.Join(dir, "net.marker")); err != nil {
		t.Fatal("访问网络的命令应照常运行")
	}
}
