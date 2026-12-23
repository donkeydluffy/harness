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

func pendingView(t *testing.T) (string, *workspace.Snapshot) {
	t.Helper()
	dir := cascadeRepo(t)
	if e := lock.UpdateApproval(dir, "first", func(*lock.Lock) (bool, error) { return true, nil }); e != nil {
		t.Fatal(e)
	}
	defEdit(t, dir, "docs/tasks.md", "实现核心。", "新的任务说明。")
	s, e := workspace.Load(dir, workspace.LoadOptions{})
	if e != nil {
		t.Fatal(e)
	}
	return dir, s
}

func TestApprovalView_AC_101_3_N1(t *testing.T) {
	dir, old := pendingView(t)
	p, e := Preflight(dir, "T-001", false)
	if e != nil || p.Digest == "" {
		t.Fatal(e, p)
	}
	term := &defTerm{interactive: true, confirm: true, identity: "human"}
	if e := Approve(dir, "T-001", term); e != nil || !strings.Contains(term.prompt, p.Digest) {
		t.Fatal(e, term.prompt)
	}
	if got, e := approval.PendingIn(old, "T-001"); !errors.Is(e, lock.ErrApprovalBusy) || len(got) != 0 {
		t.Fatalf("mixed: %v %+v", e, got)
	}
	defEdit(t, dir, "docs/tasks.md", "新的任务说明。", "再次修改说明。")
	fresh, e := workspace.Load(dir, workspace.LoadOptions{})
	if e != nil {
		t.Fatal(e)
	}
	pending, e := approval.PendingIn(fresh, "T-001")
	if e != nil || len(pending) != 1 || !strings.Contains(pending[0].Before, "新的任务说明。") {
		t.Fatal(e, pending)
	}
	sess, e := NewGuidedSession(dir, false, "other")
	if e != nil {
		t.Fatal(e)
	}
	batch := sess.Batches()[0]
	if batch.Digest == p.Digest || batch.Digest != approval.BatchDigest(fresh, pending) || !strings.Contains(strings.Join(batch.Diffs["T-001"], "\n"), "新的任务说明。") {
		t.Fatal(batch)
	}
}

func TestApprovalView_AC_101_3_E1(t *testing.T) {
	dir, old := pendingView(t)
	if e := Approve(dir, "T-001", &defTerm{interactive: true, confirm: true, identity: "human"}); e != nil {
		t.Fatal(e)
	}
	before := pair(t, dir)
	term := &defTerm{interactive: true, confirm: true}
	if e := approveUnits(dir, old, "T-001", false, term, func() bool { return false }); !errors.Is(e, lock.ErrApprovalBusy) || term.prompt != "" || pair(t, dir) != before {
		t.Fatal(e, term.prompt)
	}
	if e := lock.UpdateApproval(dir, "held", func(*lock.Lock) (bool, error) {
		start := time.Now()
		_, e := PreflightAll(dir, false)
		if !errors.Is(e, lock.ErrApprovalBusy) || time.Since(start) > time.Second {
			t.Fatalf("busy: %v", e)
		}
		return false, nil
	}); e != nil {
		t.Fatal(e)
	}
}

func TestApprovalView_AC_101_3_B1(t *testing.T) {
	dir, _ := pendingView(t)
	path := filepath.Join(dir, lock.TextStoreFile)
	for _, broken := range []bool{true, false} {
		if broken {
			if e := os.WriteFile(path, []byte("bad"), 0600); e != nil {
				t.Fatal(e)
			}
		} else if e := os.Remove(path); e != nil {
			t.Fatal(e)
		}
		report, e := Preflight(dir, "T-001", false)
		if e != nil || !strings.Contains(strings.Join(report.Hints, " "), "缺少旧文本基线") {
			t.Fatal(e, report)
		}
		term := &defTerm{interactive: true}
		if e := Approve(dir, "T-001", term); !errors.Is(e, ErrDeclined) || !strings.Contains(term.prompt, "缺少旧文本基线") {
			t.Fatal(e, term.prompt)
		}
		s, e := workspace.Load(dir, workspace.LoadOptions{})
		if e != nil || s.Lock.Units["T-001"].Hash == "" {
			t.Fatal(e)
		}
	}
}
