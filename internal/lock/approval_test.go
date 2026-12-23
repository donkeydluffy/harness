package lock

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestUpdateApproval_IF_098(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, File)
	problem := errors.New("cancel")
	for _, failure := range []error{problem, nil} {
		err := UpdateApproval(root, "B1", func(l *Lock) (bool, error) {
			l.Items["x"] = "mutated"
			return failure != nil, failure
		})
		if err != failure || Exists(path) {
			t.Fatal(err)
		}
	}
	if err := UpdateApproval(root, "B1", func(l *Lock) (bool, error) {
		l.Units["A"] = UnitApproval{By: "first", Text: "old"}
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := UpdateApproval(root, "B2", func(l *Lock) (bool, error) {
		if l.Units["A"].Text != "old" {
			t.Fatal(l)
		}
		delete(l.Units, "A")
		return false, nil
	}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, original) {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := UpdateApproval(root, "B3", nil); err == nil {
		t.Fatal("bad lock")
	}
	if err := UpdateApproval(path, "B4", nil); err == nil {
		t.Fatal("not a directory")
	}
}

func TestApprovalProcess_IF_098(t *testing.T) {
	if root := os.Getenv("HARNESS_TEST_LOCK_ROOT"); root != "" {
		id := os.Getenv("HARNESS_TEST_LOCK_ID")
		fmt.Println("start")
		err := UpdateApproval(root, id, func(l *Lock) (bool, error) {
			fmt.Println("entered", l.Units["A"].Text)
			if _, err := bufio.NewReader(os.Stdin).ReadByte(); err != nil {
				return false, err
			}
			l.Units[id] = UnitApproval{By: id, Text: id}
			return true, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	type child struct {
		events <-chan string
		finish func(bool)
	}
	start := func(root, id string) child {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestApprovalProcess_IF_098$")
		cmd.Env = append(os.Environ(), "HARNESS_TEST_LOCK_ROOT="+root, "HARNESS_TEST_LOCK_ID="+id)
		in, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		lines := make(chan string, 8)
		go func() {
			defer close(lines)
			sc := bufio.NewScanner(out)
			for sc.Scan() {
				lines <- sc.Text()
			}
		}()
		if s := <-lines; s != "start" {
			t.Fatal(s)
		}
		return child{lines, func(kill bool) {
			if kill {
				if err := cmd.Process.Kill(); err != nil {
					t.Fatal(err)
				}
			} else {
				fmt.Fprintln(in)
			}
			in.Close()
			for line := range lines {
				t.Log(line)
			}
			if err := cmd.Wait(); (err != nil) != kill {
				t.Fatal(err)
			}
		}}
	}
	root := t.TempDir()
	a := start(root, "A")
	if s := <-a.events; s != "entered " {
		t.Fatal(s)
	}
	b := start(root, "B")
	c := start(t.TempDir(), "C")
	if s := <-c.events; s != "entered " {
		t.Fatal(s)
	}
	c.finish(false)
	select {
	case s := <-b.events:
		t.Fatal("entered concurrently", s)
	case <-time.After(100 * time.Millisecond):
	}
	a.finish(false)
	if s := <-b.events; s != "entered A" {
		t.Fatal(s)
	}
	b.finish(true)
	d := start(root, "D")
	if s := <-d.events; s != "entered A" {
		t.Fatal(s)
	}
	d.finish(false)
	l, err := Read(filepath.Join(root, File))
	if err != nil || len(l.Units) != 2 || l.Units["D"].By != "D" {
		t.Fatal(err, l)
	}
}
