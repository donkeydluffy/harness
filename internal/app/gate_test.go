package app

import (
	"os"
	"path/filepath"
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
