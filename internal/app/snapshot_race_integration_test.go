package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/lock"
)

func pwdEvent(root, session string, kind gate.Kind) gate.Decision {
	return Gate(root, gate.Request{Kind: kind, Command: "pwd", SessionID: session, Cwd: root})
}

func TestSnapshot_AC_098_2_N1(t *testing.T) {
	root := concurrentRoot(t)
	done := make(chan gate.Decision, 1)
	var early *gate.Decision
	err := lock.UpdateApproval(root, "publish", func(l *lock.Lock) (bool, error) {
		if _, ok := gate.Running(root); ok {
			t.Fatal("already busy")
		}
		started := make(chan struct{})
		go func() { close(started); done <- pwdEvent(root, "new", gate.Command) }()
		<-started
		select {
		case d := <-done:
			early = &d
		case <-time.After(100 * time.Millisecond):
		}
		l.Units["T-001"] = lock.UnitApproval{Text: "published", By: "reviewer"}
		return true, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if early != nil {
		t.Fatalf("登记穿过发布窗口：%+v", *early)
	}
	select {
	case d := <-done:
		if !d.Allow {
			t.Fatal(d)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("登记未释放")
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	main, body := read(lock.File), read(lock.TextStoreFile)
	if d := pwdEvent(root, "new", gate.PostWrite); !d.Allow || d.Feedback != "" {
		t.Fatal(d)
	}
	if !bytes.Equal(main, read(lock.File)) || !bytes.Equal(body, read(lock.TextStoreFile)) {
		t.Fatal("撤销了新批准")
	}
}

func TestSnapshot_AC_098_2_E1(t *testing.T) {
	root := concurrentRoot(t)
	g, err := NewGuidedSession(root, false, "reviewer")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"expired", "active"} {
		if d := pwdEvent(root, id, gate.Command); !d.Allow {
			t.Fatal(d)
		}
	}
	old := time.Now().Add(-2 * staleAfter)
	if err := os.Chtimes(filepath.Join(root, ".harness", "snap", "expired"), old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := g.ApproveCurrent(""); !errors.Is(err, errAgentStarted) {
		t.Fatalf("旧登记遮蔽活跃命令: %v", err)
	}
	if d := pwdEvent(root, "expired", gate.PostWrite); !d.Allow {
		t.Fatal(d)
	}
	if _, ok := gate.Running(root); !ok {
		t.Fatal("lost active")
	}
	if d := pwdEvent(root, "active", gate.PostWrite); !d.Allow {
		t.Fatal(d)
	}
	if _, err := g.ApproveCurrent(""); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshot_AC_098_2_B1(t *testing.T) {
	root := concurrentRoot(t)
	if d := pwdEvent(root, "failed", gate.Command); !d.Allow {
		t.Fatal(d)
	}
	path := filepath.Join(root, lock.File)
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(old, ' '), 0644); err != nil {
		t.Fatal(err)
	}
	if d := pwdEvent(root, "failed", gate.PostWrite); !d.Allow || !strings.Contains(d.Feedback, "另存") {
		t.Fatal(d)
	}
	if b, err := os.ReadFile(path); err != nil || !bytes.Equal(b, old) {
		t.Fatal("failed command lost lock")
	}
	if err := Approve(root, "T-001", &defTerm{interactive: true, confirm: true, identity: "reviewer"}); err != nil {
		t.Fatal(err)
	}
	if d := pwdEvent(root, "failed", gate.PostWrite); !d.Allow || d.Feedback != "" {
		t.Fatal(d)
	}
	if b, err := os.ReadFile(path); err != nil || bytes.Equal(b, old) {
		t.Fatal("late event reverted approval")
	}
}

func TestSnapshotDamagedApproval_AC_098_2_B1(t *testing.T) {
	for _, name := range []string{lock.TextStoreFile, lock.File} {
		t.Run(name, func(t *testing.T) {
			root := concurrentRoot(t)
			if err := Approve(root, "T-001", &defTerm{interactive: true, confirm: true, identity: "reviewer"}); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, name)
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if d := pwdEvent(root, "bad", gate.Command); !d.Allow {
				t.Fatal(d)
			}
			if err := os.WriteFile(path, []byte("bad"), 0644); err != nil {
				t.Fatal(err)
			}
			d := pwdEvent(root, "bad", gate.PostWrite)
			if b, err := os.ReadFile(path); err != nil || !bytes.Equal(b, before) || !strings.Contains(d.Feedback, "另存") {
				t.Fatalf("未恢复 %s: %+v", name, d)
			}
		})
	}
}
