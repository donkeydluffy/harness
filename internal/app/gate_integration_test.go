package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gatePRD 是带一段正文的 basePRD。
var gatePRD = strings.Replace(basePRD, "- Current-Release: 1\n", "- Current-Release: 1\n\n正文第一段。\n", 1)

// gateDir 返回带架构夹具的项目；tasks 为任务列表内容（空串时不写）。approved 为真时锁文件为第 2 版，
// PRD、MOD-01、MOD-02 与任务列表中的 T-001 已按单位批准，InProgress 的 T-001 可以修改 internal/api/**。archEdits 同 arch()。
func gateDir(t *testing.T, approved bool, tasks string, archEdits ...string) string {
	t.Helper()
	files := arch(t, archEdits...)
	files["docs/PRD.md"] = gatePRD
	files["internal/api/a.go"] = "package api\n"
	files["other/b.go"] = "package other\n"
	if !approved {
		if tasks != "" {
			files["docs/tasks.md"] = tasks
		}
		return writeTree(t, files)
	}
	dir := writeTree(t, files)
	if r := runHarness(t, dir, "lock"); r.Code != 0 {
		t.Fatalf("harness lock 失败：%s%s", r.Stdout, r.Stderr)
	}
	mustApprove(t, dir, "prd", "MOD-02", "MOD-01")
	if tasks != "" {
		writeFile(t, dir, "docs/tasks.md", tasks)
	}
	if strings.Contains(tasks, "### T-001") {
		mustApprove(t, dir, "T-001")
	}
	return dir
}

var activeTasks = taskDoc(task("T-001", "InProgress", "FR-001", "MOD-01", "internal/api/**", "", ""))

type hookOut struct {
	Deny   bool
	Reason string
	Raw    string
	Code   int
}

// hook 以 Claude Code hook 的方式调用 harness gate claudecode <event>。
func hook(t *testing.T, dir, event string, in map[string]any) hookOut {
	t.Helper()
	in["session_id"], in["cwd"] = "s1", dir
	b, _ := json.Marshal(in)
	return hookRaw(t, dir, event, b)
}

func hookRaw(t *testing.T, dir, event string, stdin []byte) hookOut {
	t.Helper()
	cmd := exec.Command(harnessBin, "gate", "claudecode", event)
	cmd.Dir, cmd.Stdin = dir, bytes.NewReader(stdin)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	var o struct {
		Decision string
		Reason   string
		Hook     struct {
			PermissionDecision       string
			PermissionDecisionReason string
			AdditionalContext        string
		} `json:"hookSpecificOutput"`
	}
	if out.Len() > 0 {
		if err := json.Unmarshal(out.Bytes(), &o); err != nil {
			t.Fatalf("输出不是 JSON：%s", out.String())
		}
	}
	h := hookOut{Raw: out.String(), Code: code}
	switch {
	case o.Hook.PermissionDecision == "deny":
		h.Deny, h.Reason = true, o.Hook.PermissionDecisionReason
	case o.Decision == "block":
		h.Deny, h.Reason = true, o.Reason
	default:
		h.Reason = o.Hook.AdditionalContext
	}
	return h
}

func writeTool(dir, rel, content string) map[string]any {
	return map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": filepath.Join(dir, rel), "content": content}}
}

func editTool(dir, rel, old, new string) map[string]any {
	return map[string]any{"tool_name": "Edit", "tool_input": map[string]any{"file_path": filepath.Join(dir, rel), "old_string": old, "new_string": new}}
}

func bashTool(cmd string) map[string]any {
	return map[string]any{"tool_name": "Bash", "tool_input": map[string]any{"command": cmd}}
}

func wantAllow(t *testing.T, h hookOut) {
	t.Helper()
	if h.Deny || h.Code != 0 {
		t.Fatalf("期望放行：%d %s", h.Code, h.Raw)
	}
}

func wantDeny(t *testing.T, h hookOut, parts ...string) {
	t.Helper()
	if !h.Deny || h.Code != 0 {
		t.Fatalf("期望拒绝：%d %s", h.Code, h.Raw)
	}
	for _, p := range parts {
		if !strings.Contains(h.Reason, p) {
			t.Fatalf("拒绝原因缺少 %q：%s", p, h.Reason)
		}
	}
}

// ---- AC-012-1 没有 InProgress 任务时拒绝源码写入 ----

func TestGate_AC_012_1_N1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	wantAllow(t, hook(t, dir, "PreToolUse", writeTool(dir, "internal/api/a.go", "package api\n\nvar X = 1\n")))
}

func TestGate_AC_012_1_E1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, taskDoc(task("T-001", "Todo", "FR-001", "MOD-01", "internal/api/**", "", "")))
	wantDeny(t, hook(t, dir, "PreToolUse", editTool(dir, "internal/api/a.go", "package api", "package api // x")), "gate.write", "没有 InProgress 任务")
}

func TestGate_AC_012_1_E2(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, "")
	wantDeny(t, hook(t, dir, "PreToolUse", bashTool("echo x > src/a.go")), "gate.write", "src/a.go")
}

func TestGate_AC_012_1_B1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, false, "")
	wantAllow(t, hook(t, dir, "PreToolUse", editTool(dir, "docs/PRD.md", "正文第一段。", "正文第一段，补充。")))
}

// ---- AC-012-2 写入须在任务范围内 ----

func TestGate_AC_012_2_N1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	wantAllow(t, hook(t, dir, "PreToolUse", writeTool(dir, "internal/api/new.go", "package api\n")))
}

func TestGate_AC_012_2_E1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "other/b.go", "package other\n")), "gate.write", "other/b.go", "T-001：internal/api/**")
}

func TestGate_AC_012_2_B1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "internal/api/../../other/b.go", "x")), "other/b.go")
	if err := os.Symlink(filepath.Join(dir, "other"), filepath.Join(dir, "internal/api/link")); err != nil {
		t.Fatal(err)
	}
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "internal/api/link/c.go", "x")), "other/c.go")
}

func TestGate_AC_012_2_E2(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	wantDeny(t, hook(t, dir, "PreToolUse", bashTool("sed -i '' 's/a/b/' other/b.go")), "gate.write", "other/b.go")
}

// cp 的目标含变量、无法静态判定时，不把来源当作写入目标；保护文件与范围外的来源都只是被读取（T-077）。
// 目标仍由命令后比对检查：实际写入范围外的改动被恢复。
func TestGate_AC_012_2_B2(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	wantAllow(t, hook(t, dir, "PreToolUse", bashTool(`cp harness.lock "$D"/`)))
	wantAllow(t, hook(t, dir, "PreToolUse", bashTool(`cp -R other/b.go internal/api/a.go "$D"`)))
	wantDeny(t, hook(t, dir, "PreToolUse", bashTool("cp internal/api/a.go other/b.go")), "gate.write", "other/b.go")

	cmd := bashTool(`D=other; cp internal/api/a.go "$D"/`)
	wantAllow(t, hook(t, dir, "PreToolUse", cmd))
	writeFile(t, dir, "other/a.go", "copied\n")
	hook(t, dir, "PostToolUse", cmd)
	if _, err := os.Stat(filepath.Join(dir, "other/a.go")); !os.IsNotExist(err) {
		t.Fatal("目标经变量落在范围外时，命令后比对应删除新建的文件")
	}
}

// Bash 命令失败时的 PostToolUseFailure 与 PostToolUse 一样做命令后比对，恢复范围外改动（T-083）。
func TestGatePostToolUseFailure(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	cmd := bashTool("sh ./script.sh; exit 1")
	wantAllow(t, hook(t, dir, "PreToolUse", cmd))
	os.WriteFile(filepath.Join(dir, "other/b.go"), []byte("changed\n"), 0o644)
	h := hook(t, dir, "PostToolUseFailure", cmd)
	if b, _ := os.ReadFile(filepath.Join(dir, "other/b.go")); string(b) != "package other\n" {
		t.Fatalf("失败命令的范围外修改未恢复：%q", b)
	}
	if !strings.Contains(h.Raw, "PostToolUseFailure") || !strings.Contains(h.Reason, "other/b.go") {
		t.Fatalf("应以 PostToolUseFailure 事件反馈恢复清单：%s", h.Raw)
	}
}

// 生成的 hook 配置包含 PostToolUseFailure，匹配 Bash 与写文件工具（T-083）。
func TestInitHookPostToolUseFailure(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if r := runHarness(t, dir, "init", "--lang", "go", "--ci-version", "0.2.900"); r.Code != 0 {
		t.Fatalf("init 失败：%d %s%s", r.Code, r.Stdout, r.Stderr)
	}
	var cfg struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct{ Command string }
		}
	}
	if err := json.Unmarshal([]byte(readFile(t, dir, ".claude/settings.json")), &cfg); err != nil {
		t.Fatal(err)
	}
	h := cfg.Hooks["PostToolUseFailure"]
	if len(h) != 1 || !strings.Contains(h[0].Matcher, "Bash") || len(h[0].Hooks) != 1 ||
		!strings.Contains(h[0].Hooks[0].Command, "gate claudecode PostToolUseFailure") {
		t.Fatalf("hook 配置缺少 PostToolUseFailure：%+v", cfg.Hooks)
	}
}

// 命令无法静态判定时放行执行，事后比对恢复范围外改动（FLOW-03）。
func TestGate_FLOW_03(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	cmd := bashTool("sh ./script.sh")
	wantAllow(t, hook(t, dir, "PreToolUse", cmd))
	os.WriteFile(filepath.Join(dir, "other/b.go"), []byte("changed\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "other/new.go"), []byte("new\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "internal/api/a.go"), []byte("package api // ok\n"), 0o644)
	h := hook(t, dir, "PostToolUse", cmd)
	if b, _ := os.ReadFile(filepath.Join(dir, "other/b.go")); string(b) != "package other\n" {
		t.Fatalf("范围外修改未恢复：%q", b)
	}
	if _, err := os.Stat(filepath.Join(dir, "other/new.go")); !os.IsNotExist(err) {
		t.Fatal("范围外新建文件未删除")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "internal/api/a.go")); string(b) != "package api // ok\n" {
		t.Fatal("范围内修改被恢复")
	}
	if !strings.Contains(h.Reason, "other/b.go（modified）已恢复") || !strings.Contains(h.Reason, "other/new.go") || strings.Contains(h.Reason, "internal/api") {
		t.Fatalf("反馈：%s", h.Raw)
	}
}

// ---- AC-012-5 适配器 ----

func TestGate_AC_012_5_N1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	h := hook(t, dir, "PreToolUse", writeTool(dir, "other/b.go", "x"))
	if !strings.Contains(h.Raw, `"hookEventName":"PreToolUse"`) || !strings.Contains(h.Raw, `"permissionDecision":"deny"`) {
		t.Fatalf("deny 输出格式：%s", h.Raw)
	}
	if h := hook(t, dir, "PreToolUse", writeTool(dir, "internal/api/a.go", "x")); h.Raw != "" {
		t.Fatalf("放行时不应有输出：%s", h.Raw)
	}
}

func TestGate_AC_012_5_E1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	wantDeny(t, hookRaw(t, dir, "PreToolUse", []byte("{not json")), "gate.input")
	wantDeny(t, hookRaw(t, dir, "PreToolUse", []byte(`{"tool_name":"Write","tool_input":{}}`)), "gate.input", "缺少文件路径")
}

// ---- AC-037-2 代理不能批准产物 ----

func TestGate_AC_037_2_N1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	wantAllow(t, hook(t, dir, "PreToolUse", editTool(dir, "docs/PRD.md", "正文第一段。", "正文第一段，改写。")))
}

func TestGate_AC_037_2_E1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	wantDeny(t, hook(t, dir, "PreToolUse", editTool(dir, "docs/PRD.md", "- Status: Draft", "- Status: Approved")), "gate.protect", "harness approve")
}

func TestGate_AC_037_2_E2(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	wantDeny(t, hook(t, dir, "PreToolUse", bashTool("cd . && harness approve prd")), "gate.protect")
	wantDeny(t, hook(t, dir, "PreToolUse", bashTool("go run ./cmd/harness approve prd")), "gate.protect")
}

// ---- AC-056-2 命令后恢复前另存被覆盖的内容 ----

// savedCopy 返回 .harness/session/restored/<时间>/rel 中另存的内容，找不到时 ok 为 false。
func savedCopy(t *testing.T, dir, rel string) (string, bool) {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(dir, ".harness", "session", "restored", "*", filepath.FromSlash(rel)))
	if len(m) != 1 {
		return "", false
	}
	b, err := os.ReadFile(m[0])
	return string(b), err == nil
}

func TestGate_AC_056_2_N1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	cmd := bashTool("sh ./script.sh")
	wantAllow(t, hook(t, dir, "PreToolUse", cmd))
	os.WriteFile(filepath.Join(dir, "other/b.go"), []byte("changed\n"), 0o644)
	h := hook(t, dir, "PostToolUse", cmd)
	if b, _ := os.ReadFile(filepath.Join(dir, "other/b.go")); string(b) != "package other\n" {
		t.Fatalf("范围外修改未恢复：%q", b)
	}
	if got, ok := savedCopy(t, dir, "other/b.go"); !ok || got != "changed\n" {
		t.Fatalf("恢复前应另存改动后的内容：%q %v", got, ok)
	}
	if !strings.Contains(h.Reason, ".harness/session/restored/") || !strings.Contains(h.Reason, "/other/b.go") {
		t.Fatalf("恢复报告应列出另存位置：%s", h.Raw)
	}
}

func TestGate_AC_056_2_B1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	cmd := bashTool("sh ./script.sh")
	wantAllow(t, hook(t, dir, "PreToolUse", cmd))
	os.WriteFile(filepath.Join(dir, "other/new.go"), []byte("new\n"), 0o644)
	hook(t, dir, "PostToolUse", cmd)
	if _, err := os.Stat(filepath.Join(dir, "other/new.go")); !os.IsNotExist(err) {
		t.Fatal("范围外新建文件未删除")
	}
	if got, ok := savedCopy(t, dir, "other/new.go"); !ok || got != "new\n" {
		t.Fatalf("删除前应另存新建文件：%q %v", got, ok)
	}
}

func TestGate_AC_056_2_E1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	before := readFile(t, dir, "harness.lock")
	cmd := bashTool("sh ./full.sh") // 调用多个命令的脚本；只调用一次 harness 的命令允许改写锁文件
	wantAllow(t, hook(t, dir, "PreToolUse", cmd))
	approved := strings.Replace(before, "{", "{\"human\": true,", 1) // 人在命令执行期间写入的锁文件
	os.WriteFile(filepath.Join(dir, "harness.lock"), []byte(approved), 0o644)
	h := hook(t, dir, "PostToolUse", cmd)
	if readFile(t, dir, "harness.lock") != before {
		t.Fatal("锁文件应恢复为命令前内容")
	}
	if got, ok := savedCopy(t, dir, "harness.lock"); !ok || got != approved {
		t.Fatalf("另存的副本应保留人写入的内容：%v", ok)
	}
	if !strings.Contains(h.Reason, "由人在终端复制回去") {
		t.Fatalf("恢复报告应提示由人复制回去：%s", h.Raw)
	}
}

// ---- AC-058-1 门禁的项目根 ----

// hookIn 在仓库子目录 sub 中触发 hook：hook 进程的当前目录与输入中的 cwd 都是该子目录。
func hookIn(t *testing.T, dir, sub, event string, in map[string]any) hookOut {
	t.Helper()
	wd := filepath.Join(dir, filepath.FromSlash(sub))
	os.MkdirAll(wd, 0o755)
	in["session_id"], in["cwd"] = "s1", wd
	b, _ := json.Marshal(in)
	return hookRaw(t, wd, event, b)
}

// snapAt 报告命令前快照是否建在 dir 下的 rel 中。
func snapAt(dir, rel string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel), ".harness", "snap", "s1"))
	return err == nil
}

// 代理的 shell 停在子目录时，门禁仍以项目根判定：保护文件不能经 ../ 绕过，
// 相对路径从子目录解析，命令前快照建在项目根的 .harness/ 下，命令后比对覆盖整个仓库（T-039）。
func TestGate_SubdirectoryUsesProjectRoot(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	writeFile(t, dir, "harness.json", "{}\n")
	pre := func(c string) hookOut { return hookIn(t, dir, "internal/api", "PreToolUse", bashTool(c)) }

	wantDeny(t, pre("echo x > ../../harness.lock"), "gate.protect", "harness.lock")
	wantAllow(t, pre("touch new.go"))                                      // internal/api/new.go 在范围内
	wantDeny(t, pre("touch ../../other/c.go"), "gate.write", "other/c.go") // 从子目录解析后在范围外
	rel := map[string]any{"tool_name": "Write", "tool_input": map[string]any{"file_path": "../../other/w.go", "content": "package other\n"}}
	wantDeny(t, hookIn(t, dir, "internal/api", "PreToolUse", rel), "gate.write", "other/w.go")

	lockBefore := readFile(t, dir, "harness.lock")
	cmd := bashTool("go generate ./...")
	wantAllow(t, hookIn(t, dir, "internal/api", "PreToolUse", cmd))
	if !snapAt(dir, ".") || snapAt(dir, "internal/api") {
		t.Fatal("命令前快照应建在项目根的 .harness/ 下")
	}
	writeFile(t, dir, "other/c.go", "x\n")
	writeFile(t, dir, "harness.lock", "{}\n")
	hookIn(t, dir, "internal/api", "PostToolUse", cmd)
	if _, err := os.Stat(filepath.Join(dir, "other/c.go")); !os.IsNotExist(err) {
		t.Fatal("子目录中执行的命令在范围外新建的文件应被删除")
	}
	if readFile(t, dir, "harness.lock") != lockBefore {
		t.Fatal("锁文件应恢复为命令前内容")
	}
}

func TestGate_AC_058_1_N1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, true, activeTasks)
	writeFile(t, dir, "harness.json", "{}\n")
	writeFile(t, dir, "tpl/artifacts/docs/PRD.md", "# 模板 PRD\n") // 脚手架模板中的 docs/PRD.md
	wantAllow(t, hookIn(t, dir, "tpl/artifacts/docs", "PreToolUse", bashTool("go generate ./...")))
	if !snapAt(dir, ".") || snapAt(dir, "tpl/artifacts") {
		t.Fatal("项目根应为含 harness.json 的仓库根，不是含 docs/PRD.md 的模板目录")
	}
}

func TestGate_AC_058_1_B1(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, false, "")
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	writeFile(t, dir, "sub/harness.json", "{}\n")
	hookIn(t, dir, "sub/pkg", "PreToolUse", bashTool("go generate ./..."))
	if !snapAt(dir, "sub") || snapAt(dir, ".") {
		t.Fatal("git 仓库的子目录含 harness.json 时，项目根应为该子目录")
	}
}

func TestGate_AC_058_1_B2(t *testing.T) {
	t.Parallel()
	dir := gateDir(t, false, "")
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	hookIn(t, dir, "internal/api", "PreToolUse", bashTool("go generate ./..."))
	if !snapAt(dir, ".") || snapAt(dir, "internal/api") {
		t.Fatal("没有 harness.json 时，项目根应为 git 仓库根")
	}
}

// ---- 项目无法加载（ADR-030） ----

// breakLock 让锁文件含合并冲突标记，项目无法加载。
func breakLock(t *testing.T, dir string) {
	t.Helper()
	writeFile(t, dir, "harness.lock", "<<<<<<< HEAD\n{}\n=======\n{}\n>>>>>>> stash\n")
}

func TestGate_AC_012_4_E2(t *testing.T) {
	t.Parallel()
	dir := sessionDir(t, map[string]string{"docs/progress.md": "# 进度\n\n### 2026-12-05 T-001\n- 结论：进行中。\n- 遗留：无。\n"})
	breakLock(t, dir)
	for i := 1; i <= 3; i++ {
		wantDeny(t, stopHook(t, dir), "项目无法加载", fmt.Sprintf("第 %d 次阻止", i), "harness.lock")
	}
	h := stopHook(t, dir)
	wantAllow(t, h)
	b, _ := os.ReadFile(filepath.Join(dir, "docs/progress.md"))
	if !strings.Contains(string(b), "## 未完成") || !strings.Contains(string(b), "无法加载项目") || !strings.Contains(string(b), "### 2026-12-05 T-001") {
		t.Fatalf("进度文件：\n%s", b)
	}
	// 写入与命令仍然拒绝。
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, "docs/PRD.md", "x")), "gate.error", "无法加载项目")
	wantDeny(t, hook(t, dir, "PreToolUse", bashTool("ls")), "gate.error")
}

func TestGate_AC_025_1_B2(t *testing.T) {
	t.Parallel()
	dir := secDir(t)
	writeFile(t, dir, "harness.json", `{"sensitivePaths": [".env*", "*.pem", "*.key", "id_rsa*", "secret/*"]}`+"\n")
	wantDeny(t, hook(t, dir, "PreToolUse", readTool(dir, "secret/a.txt")), "gate.sensitive")
	breakLock(t, dir)
	wantAllow(t, hook(t, dir, "PreToolUse", readTool(dir, "harness.lock")))
	wantDeny(t, hook(t, dir, "PreToolUse", readTool(dir, ".env")), "gate.sensitive", ".env")
	// harness.json 中配置的敏感路径此时不生效。
	wantAllow(t, hook(t, dir, "PreToolUse", readTool(dir, "secret/a.txt")))
}
