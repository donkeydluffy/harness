package toolrun

import (
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestJobAssociation_IF_097(t *testing.T) {
	dir := t.TempDir()
	c := exec.Command("cmd.exe", "/D", "/C", "echo bad>escaped")
	c.Dir = dir
	if _, e := startInJob(c, syscall.InvalidHandle); e == nil {
		t.Fatal("associated with invalid job")
	}
	if _, e := os.Stat(filepath.Join(dir, "escaped")); !os.IsNotExist(e) {
		t.Fatal("uncontrolled command ran", e)
	}
}

func TestJobExit_IF_097(t *testing.T) {
	for _, status := range []int{0, 7} {
		d := t.TempDir()
		c := exec.Command("cmd.exe", "/D", "/C", "exit", string(rune('0'+status)))
		c.Dir = d
		code, safe, e := runGroup(c, rand.Text(), func(pid int) error {
			if pid <= 0 {
				t.Fatal(pid)
			}
			return nil
		})
		if code != status || !safe || e != nil {
			t.Fatal(code, safe, e)
		}
	}
}

func TestJobLifetime_IF_097(t *testing.T) {
	id := rand.Text()
	job, e := createRunJob(id)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if job != 0 {
			syscall.CloseHandle(job)
		}
	}()
	dir := t.TempDir()
	c := exec.Command("cmd.exe", "/C", "start \"\" /b cmd.exe /c wait.cmd")
	c.Dir = dir
	if e := os.WriteFile(filepath.Join(dir, "wait.cmd"), []byte("@echo off\r\n:loop\r\nif not exist release goto loop\r\n"), 0600); e != nil {
		t.Fatal(e)
	}
	pi, e := startInJob(c, job)
	if e != nil {
		t.Fatal(e)
	}
	defer syscall.CloseHandle(pi.Process)
	syscall.CloseHandle(pi.Thread)
	if state, e := syscall.WaitForSingleObject(pi.Process, 10000); state != syscall.WAIT_OBJECT_0 || e != nil {
		t.Fatal(state, e)
	}
	if previousExited(id, 1) {
		t.Fatal("premature recovery")
	}
	if empty, e := jobEmpty(job); empty || e != nil {
		t.Fatal("lost child after parent exit", e)
	}
	if e := os.WriteFile(filepath.Join(dir, "release"), nil, 0600); e != nil {
		t.Fatal(e)
	}
	for end := time.Now().Add(10 * time.Second); ; {
		empty, e := jobEmpty(job)
		if e != nil || time.Now().After(end) {
			t.Fatal("job not drained", e)
		}
		if empty {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if e := syscall.CloseHandle(job); e != nil {
		t.Fatal(e)
	}
	job = 0
	if !previousExited(id, 1) {
		t.Fatal("stale job")
	}
}
