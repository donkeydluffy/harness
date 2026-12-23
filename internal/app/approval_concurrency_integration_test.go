package app

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// 使用管道隔开读完差异、收到人工确认两个时刻。
type processTerminal struct{ defTerm }

func (p *processTerminal) Confirm(prompt string) bool {
	fmt.Println("reviewed", strings.Contains(prompt, "批次校验码"))
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	return err == nil && line == "yes\n"
}

func TestApprovalParticipant(t *testing.T) {
	id := os.Getenv("R26_PARTICIPANT")
	if id == "" {
		return
	}
	root := os.Getenv("R26_APPROVAL_FIXTURE")
	if !strings.HasPrefix(filepath.Base(filepath.Dir(root)), "TestConcurrentApproval") {
		t.Fatal("fixture only")
	}
	if id == "verify" {
		s, err := workspace.Load(root, workspace.LoadOptions{})
		if err != nil {
			t.Fatal(err)
		}
		texts, err := lock.ReadTexts(filepath.Join(root, lock.TextStoreFile))
		if err != nil {
			t.Fatal(err)
		}
		statuses := approval.Evaluate(s)
		for _, key := range []string{"T-001", "T-002"} {
			rec := s.Lock.Units[key]
			if rec.By != key || rec.At.IsZero() || statuses[key].State != approval.Approved || texts[key] == "" || texts[key] != statuses[key].Unit.Text {
				t.Fatalf("metadata/text mismatch %s", key)
			}
		}
		return
	}
	if err := Approve(root, id, &processTerminal{defTerm{interactive: true, identity: id}}); err != nil {
		t.Fatal(err)
	}
}

func concurrentRoot(t *testing.T) string {
	t.Helper()
	dir := cascadeRepo(t)
	defEdit(t, dir, "docs/tasks.md", "实现核心。", "new content")
	defEdit(t, dir, "docs/tasks.md", "internal/core/**", "internal/core/first.go")
	f, err := os.OpenFile(filepath.Join(dir, "docs/tasks.md"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := io.WriteString(f, "\n### T-002 第二项\n- Status: Todo\n- Covers: FR-001\n- Design: MOD-01\n- Scope: internal/core/second.go\n- Depends:\n"); err != nil {
		t.Fatal(err)
	}
	return dir
}

func participant(t *testing.T, dir, id string) func(bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestApprovalParticipant$")

	cmd.Env = append(os.Environ(), "R26_PARTICIPANT="+id, "R26_APPROVAL_FIXTURE="+dir)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(out)
	if id != "verify" {
		if line, err := r.ReadString('\n'); err != nil || strings.TrimSpace(line) != "reviewed true" {
			t.Fatal(id, err, line)
		}
	}
	return func(success bool) {
		if id != "verify" {
			fmt.Fprintln(in, "yes")
		}
		in.Close()
		raw, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Wait(); (err == nil) != success || (!success && !bytes.Contains(raw, []byte("preflight"))) {
			t.Fatalf("%s %v %s", id, err, raw)
		}
	}
}

func TestConcurrentApproval_AC_094_1_N1_AC_094_2_N1(t *testing.T) {
	dir := concurrentRoot(t)
	a := participant(t, dir, "T-001")
	participant(t, dir, "T-002")(true)
	earlier, err := lock.Read(filepath.Join(dir, lock.File))
	if err != nil {
		t.Fatal(err)
	}
	a(true)
	participant(t, dir, "verify")(true)
	after, err := lock.Read(filepath.Join(dir, lock.File))
	if err != nil || !after.Units["T-002"].At.Equal(earlier.Units["T-002"].At) {
		t.Fatal(err)
	}
	defEdit(t, dir, "docs/tasks.md", "new content", "another revision")
	term := &defTerm{interactive: true}
	if err := Approve(dir, "T-001", term); err != ErrDeclined || !strings.Contains(term.prompt, "- new content") {
		t.Fatal(err, term.prompt)
	}
}

func TestConcurrentApproval_AC_094_1_E1(t *testing.T) {
	for _, upstream := range []bool{false, true} {
		dir := concurrentRoot(t)
		a := participant(t, dir, "T-001")
		participant(t, dir, "T-002")(true)
		before := pair(t, dir)
		if upstream {
			defEdit(t, dir, "docs/architecture/overview.md", "Coverage: 80", "Coverage: 88")
		} else {
			defEdit(t, dir, "docs/tasks.md", "new content", "unseen")
		}
		a(false)
		if pair(t, dir) != before {
			t.Fatal("overwrote second approval")
		}
	}
}

func TestConcurrentApproval_AC_094_1_B1(t *testing.T) {
	dir := concurrentRoot(t)
	a := participant(t, dir, "T-001")
	if err := Approve(dir, "T-001", &defTerm{interactive: true, confirm: true, identity: "another"}); err != nil {
		t.Fatal(err)
	}
	before := pair(t, dir)
	a(true)
	if pair(t, dir) != before {
		t.Fatal("duplicate changed approval")
	}
}

func TestConcurrentCompletion_AC_101_1_B1(t *testing.T) {
	dir := concurrentRoot(t)
	if err := os.WriteFile(filepath.Join(dir, "harness.json"), []byte(`{"languages":["go"],"onApproveComplete":"echo done"}`), 0600); err != nil {
		t.Fatal(err)
	}
	a, err := NewGuidedSession(dir, true, "one")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.ApproveCurrent(""); err != nil {
		t.Fatal(err)
	}
	last, err := ApproveTarget(dir, "T-002", false, &defTerm{interactive: true, confirm: true, identity: "two"})
	if err != nil || last.ApprovedUnits != 1 || last.Remaining != 0 || last.HookCmd != "echo done" {
		t.Fatalf("last: %+v %v", last, err)
	}
	if s := a.Summary(); s.ApprovedUnits != 1 || s.HookCmd != "" || s.Remaining != 1 {
		t.Fatalf("late summary: %+v", s)
	}
	if _, err := a.ApproveCurrent(""); err != nil {
		t.Fatal(err)
	}
	if s := a.Summary(); s.ApprovedUnits != 1 || s.HookCmd != "" || s.Remaining != 0 {
		t.Fatalf("duplicate: %+v", s)
	}
}
