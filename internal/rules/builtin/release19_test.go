package builtin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func gitExec(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestBase01RatchetWithADRAndShrink(t *testing.T) {
	dir := t.TempDir()
	gitExec(t, dir, "init", "-q", "-b", "main")
	b1 := &lock.Baseline{Entries: []lock.BaselineEntry{
		{Rule: "supp.01", File: "a.go", Message: "m1"},
		{Rule: "deps.03", File: "b.go", Message: "m2"},
	}}
	bPath := filepath.Join(dir, filepath.FromSlash(workspace.BaselineFile))
	if err := b1.WriteBaseline(bPath); err != nil {
		t.Fatal(err)
	}
	gitExec(t, dir, "add", "-A")
	gitExec(t, dir, "commit", "-q", "-m", "initial baseline")

	// 1. 单向收缩（删除 1 条）-> 通过
	bShrink := &lock.Baseline{Entries: []lock.BaselineEntry{
		{Rule: "supp.01", File: "a.go", Message: "m1"},
	}}
	if err := bShrink.WriteBaseline(bPath); err != nil {
		t.Fatal(err)
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if vs := (base01{}).Check(s); len(vs) != 0 {
		t.Fatalf("单向收缩应通过，实际违规：%+v", vs)
	}

	// 2. 新增指纹且无 ADR -> 失败
	bGrow := &lock.Baseline{Entries: []lock.BaselineEntry{
		{Rule: "supp.01", File: "a.go", Message: "m1"},
		{Rule: "deps.03", File: "b.go", Message: "m2"},
		{Rule: "lint.01", File: "c.go", Message: "m3"},
	}}
	if err := bGrow.WriteBaseline(bPath); err != nil {
		t.Fatal(err)
	}
	s, err = workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if vs := (base01{}).Check(s); len(vs) == 0 || !strings.Contains(vs[0].Msg, "新增") {
		t.Fatalf("无 ADR 新增指纹应失败，实际：%+v", vs)
	}

	// 3. 新增 Relates 含 .harness/baseline.json 的有效 ADR（第 1 版/无 units 锁兼容）-> 放行
	adrDir := filepath.Join(dir, "docs", "adr")
	if err := os.MkdirAll(adrDir, 0o755); err != nil {
		t.Fatal(err)
	}
	adrText := "# ADR-001 允许基线扩展\n\n- Status: Accepted\n- Relates: .harness/baseline.json\n\n## 背景\nx\n\n## 决策\ny\n\n## 后果\nz\n"
	if err := os.WriteFile(filepath.Join(adrDir, "ADR-001-baseline.md"), []byte(adrText), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err = workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if vs := (base01{}).Check(s); len(vs) != 0 {
		t.Fatalf("有有效 ADR 支撑时应放行，实际：%+v", vs)
	}
}

func TestCtr01AndNamespaceFlowSteps(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "docs", "architecture"), 0o755); err != nil {
		t.Fatal(err)
	}
	overview := "# 架构\n- Status: Draft\n\n### MOD-01 web\n- Status: Active\n- Paths: src/**\n- Public: src/a.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n- Coverage: 80\n"
	flows := "# 流程\n- Status: Draft\n\n### FLOW-01 跨仓调用\n- Covers: FR-001\n- Steps: MOD-01 -> core:IF-001, core:EVT-01 => MOD-01\n"
	if err := os.WriteFile(filepath.Join(dir, "docs/architecture/overview.md"), []byte(overview), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "docs/architecture/flows.md"), []byte(flows), 0o644); err != nil {
		t.Fatal(err)
	}
	lk := lock.New()
	lk.Contracts = map[string]lock.ContractLock{
		"core": {
			Repo:       "core-svc",
			Commit:     "abc",
			Interfaces: map[string]string{"IF-001": "func Foo()"},
			Events:     map[string]string{"EVT-01": "type Evt struct{}"},
		},
	}
	if err := lk.Write(filepath.Join(dir, lock.File)); err != nil {
		t.Fatal(err)
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if vs := (ctr01{}).Check(s); len(vs) != 0 {
		t.Fatalf("合法跨仓引用应通过 ctr.01：%+v", vs)
	}
	if vs := (arch01{}).Check(s); len(vs) != 0 {
		t.Fatalf("跨仓流程步骤应通过 arch.01：%+v", vs)
	}
	if vs := (arch03{}).Check(s); len(vs) != 0 {
		t.Fatalf("跨仓同步步骤应通过 arch.03：%+v", vs)
	}
	if vs := (evt02{}).Check(s); len(vs) != 0 {
		t.Fatalf("跨仓异步步骤应通过 evt.02：%+v", vs)
	}
	if vs := (doc04{}).Check(s); len(vs) != 0 {
		t.Fatalf("跨仓命名空间引用不应被 doc.04 误报：%+v", vs)
	}
}
