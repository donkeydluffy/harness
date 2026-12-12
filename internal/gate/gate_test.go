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
}
