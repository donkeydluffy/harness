package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/gate"
)

func TestGate_IF_025(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "harness.lock"), []byte(`{"version": 2}`), 0o644)
	if d := Gate(dir, gate.Request{Kind: gate.Write, Paths: []string{"docs/PRD.md"}}); !d.Allow {
		t.Errorf("docs/ 应可写：%+v", d)
	}
	if d := Gate(dir, gate.Request{Kind: gate.Write, Paths: []string{"harness.lock"}}); d.Allow || d.Rule != "gate.protect" {
		t.Errorf("锁文件应受保护：%+v", d)
	}
	os.WriteFile(filepath.Join(dir, "harness.lock"), []byte(`{`), 0o644)
	if d := Gate(dir, gate.Request{Kind: gate.Write, Paths: []string{"docs/PRD.md"}}); d.Allow || d.Rule != "gate.error" {
		t.Errorf("无法加载项目时应拒绝：%+v", d)
	}
}

func TestWaitSnapshot_IF_025(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "harness.lock"), []byte(`{"version":2}`), 0600); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binDir := t.TempDir()
	if err := os.Link(self, filepath.Join(binDir, "harness")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	req := gate.Request{Kind: gate.Command, Cwd: root, SessionID: "s", Command: "harness wait-approve --timeout=5m --json"}
	unknown := req
	unknown.Cwd = ""
	if d := Gate(root, unknown); !d.Allow {
		t.Fatal(d)
	}
	if _, ok := gate.Running(root); !ok {
		t.Fatal("unknown directory granted exemption")
	}
	unknown.Kind = gate.PostWrite
	if d := Gate(root, unknown); !d.Allow {
		t.Fatal(d)
	}
	if d := Gate(root, req); !d.Allow {
		t.Fatal(d)
	}
	if _, ok := gate.Running(root); ok {
		t.Fatal("wait blocks approval")
	}
	if err := gate.Before(root, "s"); err != nil {
		t.Fatal(err)
	}
	before, _ := gate.Running(root)
	for _, k := range []gate.Kind{gate.Command, gate.PostWrite} {
		req.Kind = k
		if d := Gate(root, req); !d.Allow {
			t.Fatal(d)
		}
		if after, ok := gate.Running(root); !ok || !after.Equal(before) {
			t.Fatal("unrelated snapshot replaced or removed")
		}
	}
}

func TestWriteEvidence_IF_025(t *testing.T) {
	dir := t.TempDir()
	save := func(p, b string) {
		if e := os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(dir, p), []byte(b), 0600); e != nil {
			t.Fatal(e)
		}
	}
	save("harness.lock", `{"version":2}`)
	req := gate.Request{Kind: gate.Write, Paths: []string{"docs/notes.md", "src/a.go", "src/other.go"}}
	d := Gate(dir, req)
	if d.Allow || d.Detail == nil || d.Detail.Cause != "no_task" || d.Detail.Target != "src/a.go" {
		t.Fatal(d)
	}
	save("docs/tasks.md", "# 任务\n\n### T-001 test\n- Status: InProgress\n- Scope: src/**\n- Depends:\n")
	d = Gate(dir, req)
	if d.Allow || d.Detail == nil || d.Detail.Approval != "invalid" {
		t.Fatal(d)
	}
	req.Paths = []string{"else/a.go"}
	d = Gate(dir, req)
	if d.Detail == nil || d.Detail.ScopeMatch != "outside" || d.Detail.Approval != "unknown" {
		t.Fatal(d)
	}
	save("harness.lock", "{")
	d = Gate(dir, req)
	if d.Rule != "gate.error" || d.Detail != nil {
		t.Fatal(d)
	}
	req.Kind = gate.Command
	req.Command = "echo done"
	req.Cwd = dir
	if d = Gate(dir, req); d.Allow || d.Detail != nil {
		t.Fatal(d)
	}
}
func TestSnapshotWriteFeedback_IF_025(t *testing.T) {
	root := t.TempDir()
	req := gate.Request{Kind: gate.Command, Cwd: root, Command: "echo output", SessionID: "case"}
	if d := Gate(root, req); !d.Allow {
		t.Fatal(d)
	}
	p := filepath.Join(root, "new.go")
	if e := os.WriteFile(p, []byte("package x"), 0600); e != nil {
		t.Fatal(e)
	}
	req.Kind = gate.PostWrite
	d := Gate(root, req)
	if !d.Allow || d.Detail != nil || !strings.Contains(d.Feedback, "new.go") {
		t.Fatal(d)
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	msg := restoreReport([]gate.Change{{Path: "one", Restored: true}, {Path: "two", Restored: true, Saved: "saved"}, {Path: "three", Reason: "too large"}, {Path: "four", Reason: "允许"}})
	if !strings.Contains(msg, "saved") || !strings.Contains(msg, "too large") || strings.Contains(msg, "four") {
		t.Fatal(msg)
	}
}
