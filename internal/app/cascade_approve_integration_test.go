package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

type defTerm struct {
	interactive bool
	confirm     bool
	identity    string
	prompt      string
}

func (f *defTerm) IsInteractive() bool   { return f.interactive }
func (f *defTerm) Confirm(p string) bool { f.prompt = p; return f.confirm }
func (f *defTerm) Notify(string)         {}
func (f *defTerm) Identity() string      { return f.identity }

func defEdit(t *testing.T, dir, rel, old, repl string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), old) {
		t.Fatalf("%s 中找不到 %q", rel, old)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(b), old, repl, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func defApprovalWarnings(t *testing.T, dir string) string {
	t.Helper()
	rep, err := Check(dir, CheckOptions{Rules: []string{"approve.01"}})
	if err != nil {
		t.Fatal(err)
	}
	var msgs []string
	for _, w := range rep.Warnings {
		msgs = append(msgs, w.Msg)
	}
	return strings.Join(msgs, "\n")
}

func cascadeRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	w := func(rel, c string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(c), 0o644)
	}
	w("docs/PRD.md", "# PRD\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 需求一\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: 正常流程。\n  - AC-001-1/N1: 正常\n  - AC-001-1/E1: 异常\n")
	w("docs/architecture/overview.md", "# 架构\n\n- Status: Approved\n\n### MOD-01 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: true\n- Coverage: 80\n")
	w("docs/adr/ADR-001-core.md", "# ADR-001 核心决策\n\n- Status: Accepted\n- Relates: FR-001, MOD-01\n\n## 背景\n背景。\n\n## 决策\n决策。\n\n被否决的方案：方案二。\n\n## 后果\n后果。\n")
	w("docs/tasks.md", "# 任务列表\n\n- Status: Approved\n\n### T-001 核心任务\n- Status: Todo\n- Covers: FR-001\n- Design: MOD-01, ADR-001\n- Scope: internal/core/**\n- Depends:\n\n实现核心。\n")
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	lk := &lock.Lock{Version: 2, Units: approval.Record(s, approval.Units(s), "human", time.Now().UTC())}
	if err := lk.Write(filepath.Join(dir, lock.File)); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCascadeApprove_AC_068_9_N1(t *testing.T) {
	dir := cascadeRepo(t)
	defEdit(t, dir, "docs/architecture/overview.md", "- Coverage: 80", "- Coverage: 85")
	term := &defTerm{interactive: true, confirm: true, identity: "human"}
	if err := ApproveCascade(dir, "MOD-01", term); err != nil {
		var ve *ViolationsError
		if errors.As(err, &ve) {
			t.Fatalf("级联批准应成功：%v %+v", err, ve.Report.Violations)
		}
		t.Fatalf("级联批准应成功：%v", err)
	}
	if !strings.Contains(term.prompt, "MOD-01") || !strings.Contains(term.prompt, "ADR-001") || !strings.Contains(term.prompt, "T-001") {
		t.Fatalf("提示应列出全部受影响单位：\n%s", term.prompt)
	}
	if w := defApprovalWarnings(t, dir); w != "" {
		t.Fatalf("级联批准后应无告警：\n%s", w)
	}
}

func TestCascadeApprove_AC_068_9_N2(t *testing.T) {
	dir := cascadeRepo(t)
	defEdit(t, dir, "docs/architecture/overview.md", "- Coverage: 80", "- Coverage: 85")
	if err := Approve(dir, "MOD-01", &defTerm{interactive: true, confirm: true, identity: "human"}); err != nil {
		t.Fatal(err)
	}
	term := &defTerm{interactive: true, confirm: true, identity: "human"}
	if err := ApproveCascade(dir, "MOD-01", term); err != nil {
		t.Fatalf("上游已批准时级联下游应成功：%v", err)
	}
	if strings.Contains(term.prompt, "MOD-01（") || !strings.Contains(term.prompt, "ADR-001") || !strings.Contains(term.prompt, "T-001") {
		t.Fatalf("应仅列出失效下游：\n%s", term.prompt)
	}
}

func TestCascadeApprove_AC_068_9_E1(t *testing.T) {
	dir := cascadeRepo(t)
	defEdit(t, dir, "docs/PRD.md", "- AC-001-1: 正常流程。", "- AC-001-1: 更新后的正常流程。")
	defEdit(t, dir, "docs/architecture/overview.md", "- Coverage: 80", "- Coverage: 85")
	err := ApproveCascade(dir, "MOD-01", &defTerm{interactive: true, confirm: true, identity: "human"})
	var ve *ViolationsError
	if !errors.As(err, &ve) {
		t.Fatalf("依赖集合外失效上游 FR-001 应拒绝：%v", err)
	}
}

func TestCascadeApprove_AC_068_9_B1(t *testing.T) {
	dir := cascadeRepo(t)
	if err := ApproveCascade(dir, "MOD-01", &defTerm{interactive: true, confirm: true, identity: "human"}); !errors.Is(err, ErrNothingPending) {
		t.Fatalf("全部已批准时应返回 ErrNothingPending，实际：%v", err)
	}
}

func TestCascadeApprove_MutualExemptADR(t *testing.T) {
	dir := cascadeRepo(t)
	defWrite(t, dir, "docs/architecture/overview.md", `# 架构

- Status: Approved

### MOD-01 core
- Status: Active
- Paths: internal/core/**
- Public: internal/core/core.go
- Depends: MOD-02
- Exempt-Stability: MOD-02 (ADR-001)
- Interfaces:
- Covers: FR-001
- Core: true
- Coverage: 80

### MOD-02 edge
- Status: Active
- Paths: internal/edge/**
- Public: internal/edge/edge.go
- Depends: MOD-03
- Interfaces:
- Covers: FR-001
- Core: false
- Coverage: 80

### MOD-03 leaf
- Status: Active
- Paths: internal/leaf/**
- Public: internal/leaf/leaf.go
- Depends:
- Interfaces:
- Covers: FR-001
- Core: false
- Coverage: 80

### MOD-04 callerA
- Status: Active
- Paths: internal/a/**
- Public: internal/a/a.go
- Depends: MOD-01
- Interfaces:
- Covers: FR-001
- Core: false
- Coverage: 80

### MOD-05 callerB
- Status: Active
- Paths: internal/b/**
- Public: internal/b/b.go
- Depends: MOD-01
- Interfaces:
- Covers: FR-001
- Core: false
- Coverage: 80
`)
	term := &defTerm{interactive: true, confirm: true, identity: "human"}
	if err := Approve(dir, "MOD-03", term); err != nil {
		t.Fatalf("批准 MOD-03 应成功：%v", err)
	}
	if err := Approve(dir, "MOD-02", term); err != nil {
		t.Fatalf("批准 MOD-02 应成功：%v", err)
	}
	if err := Approve(dir, "MOD-04", term); err != nil {
		t.Fatalf("批准 MOD-04 应成功：%v", err)
	}
	if err := Approve(dir, "MOD-05", term); err != nil {
		t.Fatalf("批准 MOD-05 应成功：%v", err)
	}
	if err := ApproveCascade(dir, "ADR-001", term); err != nil {
		var ve *ViolationsError
		if errors.As(err, &ve) {
			t.Fatalf("互引 Exempt-Stability 与 ADR 级联批准应成功：%v %+v", err, ve.Report.Violations)
		}
		t.Fatalf("互引 Exempt-Stability 与 ADR 级联批准应成功：%v", err)
	}
	if w := defApprovalWarnings(t, dir); w != "" {
		t.Fatalf("级联批准后应无告警：\n%s", w)
	}
}
