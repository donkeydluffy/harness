package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func project(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, c := range files {
		p := filepath.Join(dir, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(c), 0o644)
	}
	return dir
}

func load(t *testing.T, dir string) *workspace.Snapshot {
	t.Helper()
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

const unapprovedTask = "# 任务\n\n- Status: Draft\n\n### T-001 a\n- Status: InProgress\n- Covers: FR-001\n- Design: MOD-01\n- Scope: src/**\n- Depends:\n"

func TestDecide_IF_017(t *testing.T) {
	s := load(t, project(t, map[string]string{"harness.lock": `{"version": 2}`, "docs/tasks.md": unapprovedTask}))
	cases := []struct {
		path, rule string
	}{
		{"docs/notes.md", ""},             // 第 2 版锁文件下 docs/ 随时可写
		{"harness.lock", "gate.protect"},  // 保护文件
		{"src/a.go", "gate.write"},        // 任务批准链无效
		{"other/b.go", "gate.write"},      // 不在任务范围内
		{"../outside.go", ""},             // 仓库外
		{".harness/reports/go.jsonl", ""}, // 运行产物
	}
	for _, c := range cases {
		d := Decide(s, Request{Kind: Write, Paths: []string{c.path}})
		if d.Allow != (c.rule == "") || d.Rule != c.rule {
			t.Errorf("%s：%+v，期望规则 %q", c.path, d, c.rule)
		}
	}
	if d := Decide(s, Request{Kind: Command, Command: "harness approve prd"}); d.Allow {
		t.Error("代理执行 harness approve 应被拒绝")
	}
}

func TestSnapshot_IF_018(t *testing.T) {
	dir := project(t, map[string]string{"a.txt": "before\n", "keep.txt": "x\n"})
	if err := Before(dir, "s1"); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("after\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("y\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("n\n"), 0o644)
	changes, err := After(dir, "s1", func(p string) bool { return p == "keep.txt" })
	if err != nil || len(changes) != 3 {
		t.Fatalf("应有 3 处变化：%v %+v", err, changes)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(b) != "before\n" {
		t.Errorf("不允许的修改应恢复：%q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "keep.txt")); string(b) != "y\n" {
		t.Errorf("允许的修改应保留：%q", b)
	}
	if _, err := os.Stat(filepath.Join(dir, "new.txt")); !os.IsNotExist(err) {
		t.Error("不允许的新建文件应删除")
	}
	if c, err := After(dir, "none", func(string) bool { return false }); err != nil || c != nil {
		t.Errorf("没有命令前快照时返回 nil：%v %v", c, err)
	}
}

// "未完成"段到下一个任意级别的标题结束，门禁写入的正文中以 # 开头的行被转义（AC-057-1）。
func TestUnfinishedSection(t *testing.T) {
	doc := "# 进度\n\n## 未完成\n\n- a\n\\# b\n\n### 2026-11-28 T-3\n- 结论：x\n"
	rest, sec := splitUnfinished(doc)
	if sec != "- a\n\\# b" || rest != "# 进度\n\n### 2026-11-28 T-3\n- 结论：x\n" {
		t.Fatalf("段：%q 其余：%q", sec, rest)
	}
	if got := noHeadings("x\n# y\n## z"); got != "x\n\\# y\n\\## z" {
		t.Fatalf("正文中的标题应转义：%q", got)
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "docs", "progress.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	orig := "# 进度\n\n### 2026-12-12 T-1\n- 结论：ok\n\n"
	if err := os.WriteFile(p, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeUnfinished(dir, ""); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	if string(got) != orig {
		t.Fatalf("不含未完成段时清空不应改写文件：\nwant=%q\ngot =%q", orig, string(got))
	}
	if err := writeUnfinished(dir, "fail 1"); err != nil {
		t.Fatal(err)
	}
	if err := writeUnfinished(dir, ""); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(p)
	if strings.Contains(string(got), "## 未完成") {
		t.Fatalf("含未完成段时清空应移除该段：%q", string(got))
	}
}

// 已登记代理的 hook 配置都是保护文件（AC-044-3/E2、ADR-027）。
func TestDecide_AgentHookConfig_IF_017(t *testing.T) {
	workspace.RegisterAgent(workspace.AgentFiles{Name: "gatetest", HookConfig: ".gatetest/hooks.json", SkillDir: ".agents/skills"})
	s := load(t, project(t, map[string]string{"harness.lock": `{"version": 2}`}))
	d := Decide(s, Request{Kind: Write, Paths: []string{".gatetest/hooks.json"}})
	if d.Allow || d.Rule != "gate.protect" {
		t.Fatalf("hook 配置应受保护：%+v", d)
	}
	if !AfterAllowed(s, "harness init")(".gatetest/hooks.json") || AfterAllowed(s, "sh x.sh")(".gatetest/hooks.json") {
		t.Fatal("只有 harness 命令可以改动 hook 配置")
	}
	// .harness/approved-texts.json.gz 同样受 gate.protect 保护，仅单条 harness 命令可写（AC-075-2，ADR-047）。
	d2 := Decide(s, Request{Kind: Write, Paths: []string{workspace.LockTextsFile}})
	if d2.Allow || d2.Rule != "gate.protect" {
		t.Fatalf("正文快照应受 gate.protect 保护：%+v", d2)
	}
	if !AfterAllowed(s, "harness lock")(workspace.LockTextsFile) || AfterAllowed(s, "sh x.sh")(workspace.LockTextsFile) {
		t.Fatal("只有单条 harness 命令可以改动正文快照")
	}
}

func TestGateIgnoreBuildAndGitignore(t *testing.T) {
	dir := project(t, map[string]string{
		".gitignore":      "my-cache/\n*.tmp\n",
		"harness.lock":    `{"version": 2}`,
		"internal/a/a.go": "package a\n",
		"crates/src/a.rs": "pub fn a() {}\n",
	})
	s := load(t, dir)
	// 无 InProgress 任务时，构建目录与 .gitignore 路径写入均应放行，非忽略源码仍拒绝
	for _, p := range []string{"crates/target/debug/app", "apps/macos/.build/arm64/app", "apps/web/dist/index.js", "my-cache/out.bin", "temp.tmp"} {
		if d := Decide(s, Request{Kind: Write, Paths: []string{p}}); !d.Allow {
			t.Errorf("忽略路径 %s 应放行，实际拒绝：%+v", p, d)
		}
	}
	if d := Decide(s, Request{Kind: Write, Paths: []string{"internal/a/a.go"}}); d.Allow || d.Rule != "gate.write" {
		t.Errorf("非忽略源码应被 gate.write 拒绝：%+v", d)
	}
	// .env 即使被 .gitignore 忽略仍须被 gate.sensitive 拒绝
	if d := Decide(s, Request{Kind: Write, Paths: []string{".env"}}); d.Allow || d.Rule != "gate.sensitive" {
		t.Errorf("敏感文件 .env 仍须被 gate.sensitive 拒绝：%+v", d)
	}
	// 命令前后快照跳过构建目录与 .gitignore 目录，不触发回滚；非忽略文件仍回滚
	if err := Before(dir, "s-ignore"); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"crates/target/debug/inc.bin", "apps/macos/.build/out.o", "my-cache/data.bin"} {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("artifact"), 0o644)
	}
	os.WriteFile(filepath.Join(dir, "internal/a/a.go"), []byte("package a\n// mutated\n"), 0o644)
	changes, err := After(dir, "s-ignore", func(string) bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0].Path != "internal/a/a.go" || !changes[0].Restored {
		t.Fatalf("应仅回滚非忽略文件 internal/a/a.go，实际：%+v", changes)
	}
	if _, err := os.Stat(filepath.Join(dir, "crates/target/debug/inc.bin")); err != nil {
		t.Fatalf("构建产物不应被删除：%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "my-cache/data.bin")); err != nil {
		t.Fatalf(".gitignore 产物不应被删除：%v", err)
	}
}

func TestSecretEntropy_DeclAndTraceIdentifiers(t *testing.T) {
	hi := "xK9mP2vQ7nR4wL8j" + "B5tC3yF6hD1gN0sA9zW2eR5t"
	// 跨语言长函数声明与 harness 追溯标识符不误报（AC-069-6/N1）
	okSamples := []string{
		"fn test_verify_" + hi + "() {}\n",
		"func TestVerify_" + hi + "(t *testing.T) {}\n",
		"def test_" + hi + "():\n    pass\n",
		"const ref = check_AC_001_1_N1_" + hi + "\n",
		"const ref2 = check_IF_067_" + hi + "\n",
		"const ref3 = check_EXT_01_" + hi + "\n",
	}
	for _, sample := range okSamples {
		if id, desc := findSecret(sample); id != "" {
			t.Errorf("不应误报 %q，实际命中 %s (%s)", sample, id, desc)
		}
	}
	// 字符串字面量与赋值中的真实高熵密钥（即使在测试函数内）仍须检出（AC-069-6/E1、B1）
	badSamples := []string{
		`api_key = "` + hi + `"`,
		"func TestAuth_AC_001_1_N1(t *testing.T) {\n\ttok := \"" + hi + "\"\n\t_ = tok\n}\n",
	}
	for _, sample := range badSamples {
		if id, _ := findSecret(sample); id != "secret.entropy" {
			t.Errorf("真实高熵密钥应命中 secret.entropy，实际 %q：%q", id, sample)
		}
	}
}

func TestClearSessionSnap_OnStopAndSessionStart(t *testing.T) {
	dir := project(t, map[string]string{"harness.lock": `{"version": 2}`})
	s := load(t, dir)
	if err := Before(dir, "sess-a"); err != nil {
		t.Fatal(err)
	}
	if err := Before(dir, "sess-b"); err != nil {
		t.Fatal(err)
	}
	// Stop 仅清理本会话遗留快照，不影响其他会话
	Decide(s, Request{Kind: Stop, SessionID: "sess-a"})
	if _, err := os.Stat(filepath.Join(dir, ".harness", "snap", "sess-a")); !os.IsNotExist(err) {
		t.Fatalf("Stop 后应清理本会话残留快照，err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness", "snap", "sess-b")); err != nil {
		t.Fatalf("Stop 不应影响其他会话的快照：%v", err)
	}
	// SessionStart 同样清理本会话旧快照，并安全忽略非法会话 ID
	if err := Before(dir, "sess-a"); err != nil {
		t.Fatal(err)
	}
	Decide(s, Request{Kind: SessionStart, SessionID: "sess-a"})
	if _, err := os.Stat(filepath.Join(dir, ".harness", "snap", "sess-a")); !os.IsNotExist(err) {
		t.Fatalf("SessionStart 后应清理本会话残留快照，err=%v", err)
	}
	for _, bad := range []string{"", ".", "..", "/"} {
		Decide(s, Request{Kind: Stop, SessionID: bad})
	}
	if _, err := os.Stat(filepath.Join(dir, ".harness", "snap", "sess-b")); err != nil {
		t.Fatalf("非法 SessionID 不得误删其他会话快照：%v", err)
	}
}

func TestGateProtectBaselineAndFreeze(t *testing.T) {
	dir := project(t, map[string]string{"harness.lock": `{"version": 2}`})
	s := load(t, dir)

	// 代理直接写入 .harness/baseline.json 必须被 gate.protect 拒绝
	if d := Decide(s, Request{Kind: Write, Paths: []string{workspace.BaselineFile}, Content: `{}`}); d.Allow || d.Rule != "gate.protect" {
		t.Fatalf("写入违规基线应被 gate.protect 拒绝，实际：%+v", d)
	}
	// 命令重定向写入 .harness/baseline.json 必须被 gate.protect 拒绝
	if d := Decide(s, Request{Kind: Command, Command: "echo '{}' > .harness/baseline.json"}); d.Allow || d.Rule != "gate.protect" {
		t.Fatalf("重定向写入违规基线应被 gate.protect 拒绝，实际：%+v", d)
	}
	// 代理执行 harness baseline freeze 必须被 gate.protect 拒绝
	if d := Decide(s, Request{Kind: Command, Command: "harness baseline freeze"}); d.Allow || d.Rule != "gate.protect" {
		t.Fatalf("harness baseline freeze 应被 gate.protect 拒绝，实际：%+v", d)
	}
	// 只读扫描与单向收缩命令放行
	for _, cmd := range []string{"harness migrate scan", "harness baseline shrink"} {
		if d := Decide(s, Request{Kind: Command, Command: cmd}); !d.Allow {
			t.Fatalf("%q 应放行，实际拒绝：%+v", cmd, d)
		}
	}
}

func TestGateProtectManifestAndVersionSkew(t *testing.T) {
	dir := project(t, map[string]string{"harness.lock": `{"version": 2}`})
	s := load(t, dir)

	// 代理直接写入或命令重定向/删除 .harness/manifest.json 必须被 gate.protect 拒绝
	if d := Decide(s, Request{Kind: Write, Paths: []string{workspace.ManifestFile}, Content: `{}`}); d.Allow || d.Rule != "gate.protect" {
		t.Fatalf("写入升级清单应被 gate.protect 拒绝，实际：%+v", d)
	}
	for _, cmd := range []string{
		"echo '{}' > .harness/manifest.json",
		"rm -f .harness/manifest.json",
	} {
		if d := Decide(s, Request{Kind: Command, Command: cmd}); d.Allow || d.Rule != "gate.protect" {
			t.Fatalf("命令 %q 应被 gate.protect 拒绝，实际：%+v", cmd, d)
		}
	}

	// 旧二进制版本漂移与高 schemaVersion 必须 Fail-Closed 拒绝（gate.version）
	dirWithManifest := project(t, map[string]string{
		"harness.lock":         `{"version": 2}`,
		workspace.ManifestFile: `{"schemaVersion": 1, "harnessVersion": "0.23.0", "minHarnessVersion": "0.23.0", "agents": ["claudecode"], "managed": {}}`,
	})
	sm := load(t, dirWithManifest)
	sm.Manifest.SchemaVersion = 99
	if d := Decide(sm, Request{Kind: Write, Paths: []string{"docs/notes.md"}}); d.Allow || d.Rule != "gate.version" {
		t.Fatalf("高 schemaVersion 写请求应返回 gate.version，实际：%+v", d)
	}
	if d := Decide(sm, Request{Kind: Command, Command: "ls"}); d.Allow || d.Rule != "gate.version" {
		t.Fatalf("高 schemaVersion 命令请求应返回 gate.version，实际：%+v", d)
	}

	prev := currentVersion
	t.Cleanup(func() { currentVersion = prev })
	currentVersion = func() string { return "0.22.0" }
	sm.Manifest.SchemaVersion = 1
	if d := Decide(sm, Request{Kind: Write, Paths: []string{"docs/notes.md"}}); d.Allow || d.Rule != "gate.version" || !strings.Contains(d.Reason, "0.23.0") {
		t.Fatalf("旧二进制写请求应返回 gate.version 并提示 0.23.0，实际：%+v", d)
	}
	currentVersion = func() string { return "0.23.0" }
	if d := Decide(sm, Request{Kind: Write, Paths: []string{"docs/notes.md"}}); !d.Allow {
		t.Fatalf("同版本二进制应放行 docs 写入，实际：%+v", d)
	}
	// Release 25: B > P 时 SessionStart 输出单行温和升级提示；B == P 时不输出冗余提示（AC-091-1）
	currentVersion = func() string { return "0.25.0" }
	dHint := Decide(sm, Request{Kind: SessionStart, SessionID: "s-hint"})
	if !dHint.Allow || !strings.Contains(dHint.Feedback, "0.25.0") || !strings.Contains(dHint.Feedback, "0.23.0") || !strings.Contains(dHint.Feedback, "harness upgrade --dry-run") {
		t.Fatalf("B > P SessionStart 应输出温和升级提示，实际：%+v", dHint)
	}
	currentVersion = func() string { return "0.23.0" }
	dSame := Decide(sm, Request{Kind: SessionStart, SessionID: "s-same"})
	if !dSame.Allow || strings.Contains(dSame.Feedback, "harness upgrade --dry-run") {
		t.Fatalf("B == P SessionStart 不应输出冗余升级提示，实际：%+v", dSame)
	}
}

func TestApprovalFiles_IF_018(t *testing.T) {
	s := load(t, project(t, nil))
	for _, name := range []string{"writer.lock", "pending", "committed", "next-0", "restore"} {
		if d := Decide(s, Request{Kind: Write, Paths: []string{".harness/session/approval/" + name}}); d.Allow || d.Rule != "gate.protect" {
			t.Fatal(name, d)
		}
	}
}

func TestCommandOwnership_IF_018(t *testing.T) {
	root := project(t, map[string]string{"a": "before"})
	req := Request{SessionID: "s", Command: "pwd", Cwd: root}
	start := func(id string) {
		t.Helper()
		req.CallID = id
		if err := BeforeCommand(root, req); err != nil {
			t.Fatal(err)
		}
	}
	finish := func(id string) error {
		req.CallID = id
		_, err := AfterCommand(root, req, func(string) bool { return false })
		return err
	}
	start("a")
	start("b")
	for _, id := range []string{"b", "b", "other"} {
		if err := finish(id); err != nil {
			t.Fatal(err)
		}
		if _, ok := Running(root); !ok {
			t.Fatal("other command lost", id)
		}
	}
	if err := finish("a"); err != nil {
		t.Fatal(err)
	}
	if _, ok := Running(root); ok {
		t.Fatal("leaked registration")
	}
	start("")
	req.Command = "ls"
	if err := finish(""); err != nil {
		t.Fatal(err)
	}
	if _, ok := Running(root); !ok {
		t.Fatal("incorrect fallback")
	}
	req.Command = "pwd"
	start("")
	if err := finish(""); err == nil {
		t.Fatal("expected ambiguous event")
	}
	if _, ok := Running(root); !ok {
		t.Fatal("lost ambiguous events")
	}
}

func TestCommandDuplicate_IF_018(t *testing.T) {
	root := project(t, map[string]string{"a": "before"})
	req := Request{SessionID: "../outside", CallID: "1", Command: "pwd", Cwd: root}
	if err := BeforeCommand(root, req); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a"), []byte("after"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := BeforeCommand(root, req); err != nil {
		t.Fatal(err)
	}
	other := req
	other.Command = "ls"
	if err := BeforeCommand(root, other); err == nil {
		t.Fatal("conflicting pre")
	}
	other.SessionID = "other"
	if name, err := commandSnapshot(root, other); err != nil || name != "" {
		t.Fatalf("wrong session: %s %v", name, err)
	}
	req.Cwd = ""
	changes, err := AfterCommand(root, req, func(string) bool { return false })
	if err != nil || len(changes) != 1 || !changes[0].Restored {
		t.Fatal(changes, err)
	}
	if b, err := os.ReadFile(filepath.Join(root, "a")); err != nil || string(b) != "before" {
		t.Fatal("lost first baseline")
	}
}

func TestWriteDiagnostics_IF_017(t *testing.T) {
	for _, tc := range []struct{ task, path, cause, scope, approval string }{
		{"", "src/a.go", "no_task", "unknown", "unknown"},
		{unapprovedTask, "other/a.go", "outside_scope", "outside", "unknown"},
		{unapprovedTask, "src/a.go", "approval_invalid", "matched", "invalid"},
	} {
		s := load(t, project(t, map[string]string{"harness.lock": `{"version":2}`, "docs/tasks.md": tc.task}))
		d := Decide(s, Request{Kind: Write, Paths: []string{"docs/notes.md", tc.path, "other/b.go"}})
		if d.Allow || d.Rule != "gate.write" {
			t.Fatal(d)
		}
		v := d.Detail
		if v == nil || v.Target != tc.path || v.Cause != tc.cause || v.ScopeMatch != tc.scope || v.Approval != tc.approval || tc.task != "" && v.Task != "T-001" {
			t.Fatal("missing target and cause")
		}
	}
}

func TestMultipleScopes_IF_017(t *testing.T) {
	second := strings.ReplaceAll(unapprovedTask, "T-001", "T-002")
	s := load(t, project(t, map[string]string{"harness.lock": `{"version":2}`, "docs/tasks.md": unapprovedTask + "\n" + second}))
	for _, p := range []string{"other/a.go", "src/a.go"} {
		d := Decide(s, Request{Kind: Write, Paths: []string{p}})
		if d.Allow || d.Detail == nil || d.Detail.Target != p {
			t.Fatal(d)
		}
		if p == "other/a.go" && d.Detail.Task != "" {
			t.Fatal("ambiguous task claimed")
		}
		if p == "src/a.go" && d.Detail.Task != "T-001" {
			t.Fatal("first denied match lost")
		}
	}
}
