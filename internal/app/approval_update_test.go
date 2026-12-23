package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/lock"
)

type changingTerm struct {
	defTerm
	change func()
}

func (t *changingTerm) Confirm(string) bool { t.change(); return true }

func TestUpdateRecheck_IF_024(t *testing.T) {
	for _, cascade := range []bool{false, true} {
		root := cascadeRepo(t)
		edit := func(from, to string) { defEdit(t, root, "docs/PRD.md", from, to) }
		edit("正常流程。", "reviewed")
		term := &changingTerm{defTerm{interactive: true}, func() { edit("reviewed", "unseen") }}
		if err := approve(root, "FR-001", cascade, term); !errors.Is(err, ErrDigestDrift) {
			t.Fatal(err)
		}
	}
}

func TestUpdateRecheck_IF_086(t *testing.T) {
	root := cascadeRepo(t)
	defEdit(t, root, "docs/tasks.md", "实现核心。", "new task")
	makeSession := func(name string) *GuidedSession {
		g, err := NewGuidedSession(root, false, name)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	first, second := makeSession("first"), makeSession("second")
	confirm := func(g *GuidedSession) error {
		_, err := g.ApproveCurrent(g.Batches()[0].Digest)
		return err
	}
	path := filepath.Join(root, "docs/tasks.md")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(before, []byte("\n### T-002 Other\n- Status: Todo\n- Covers: FR-001\n- Design: MOD-01\n- Scope: internal/core/**\n- Depends: T-001\n")...), 0644); err != nil {
		t.Fatal(err)
	}
	if err := confirm(first); !errors.Is(err, ErrDigestDrift) || first.CurrentIndex() != 0 || first.Summary().ApprovedUnits != 0 {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, before, 0644); err != nil {
		t.Fatal(err)
	}
	if err := confirm(first); err != nil {
		t.Fatal(err)
	}
	if err := confirm(second); err != nil || second.Summary().ApprovedUnits != 0 {
		t.Fatal(err)
	}
	l, err := lock.Read(filepath.Join(root, lock.File))
	if err != nil || l.Units["T-001"].By != "first" {
		t.Fatal(err, l)
	}
}

func TestConfirmationBoundary_IF_086(t *testing.T) {
	for _, mode := range []string{"removed", "upstream", "write", "cancel", "busy"} {
		t.Run(mode, func(t *testing.T) {
			dir := cascadeRepo(t)
			if err := os.WriteFile(filepath.Join(dir, "harness.json"), []byte(`{"onApproveComplete":"exit 7"}`), 0644); err != nil {
				t.Fatal(err)
			}
			defEdit(t, dir, "docs/tasks.md", "实现核心。", "changed")
			g, err := NewGuidedSession(dir, true, "operator")
			if err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(dir, lock.File)
			before, _ := os.ReadFile(p)
			switch mode {
			case "removed":
				defEdit(t, dir, "docs/tasks.md", "T-001", "T-002")
			case "upstream":
				defEdit(t, dir, "docs/architecture/overview.md", "Coverage: 80", "Coverage: 88")
			case "write":
				if err := os.MkdirAll(filepath.Join(dir, ".harness/session/approval/next-1"), 0700); err != nil {
					t.Fatal(err)
				}
			case "busy":
				if err := gate.Before(dir, "busy"); err != nil {
					t.Fatal(err)
				}
			case "cancel":
				if err := Approve(dir, "T-001", &defTerm{interactive: true}); !errors.Is(err, ErrDeclined) {
					t.Fatal(err)
				}
			}
			if mode != "cancel" {
				if _, err := g.ApproveCurrent(g.Batches()[0].Digest); err == nil {
					t.Fatal("accepted")
				}
			}
			sum := g.Summary()
			if got, err := os.ReadFile(p); err != nil || string(got) != string(before) || g.CurrentIndex() != 0 || sum.ApprovedUnits != 0 || sum.HookCmd != "" {
				t.Fatal(err, sum)
			}
		})
	}
}
