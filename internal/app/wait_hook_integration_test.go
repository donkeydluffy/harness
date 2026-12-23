package app_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/gate"
)

func TestWait_AC_095_1_E1(t *testing.T) {
	t.Setenv("PATH", filepath.Dir(harnessBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := gateDir(t, true, activeTasks)
	edit(t, dir, "正文第一段。", "更新待确认。")
	before := readFile(t, dir, "harness.lock")
	cmd := bashTool("harness wait-approve --timeout=100ms --json")
	wantAllow(t, hook(t, dir, "PreToolUse", cmd))
	r := runHarness(t, dir, "wait-approve", "--timeout=100ms", "--json")
	if r.Code != 1 || !strings.Contains(r.Stdout, "docs/PRD.md") {
		t.Fatal(r)
	}
	hook(t, dir, "PostToolUseFailure", cmd)
	if _, running := gate.Running(dir); running || before != readFile(t, dir, "harness.lock") {
		t.Fatal("wait changed approval state")
	}
}

func TestWait_AC_095_1_B1(t *testing.T) {
	t.Setenv("PATH", filepath.Dir(harnessBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := gateDir(t, true, activeTasks)
	edit(t, dir, "正文第一段。", "更新待确认。")
	orig := bashTool("echo running")
	wantAllow(t, hook(t, dir, "PreToolUse", orig))
	since, ok := gate.Running(dir)
	if !ok {
		t.Fatal("no snapshot")
	}
	cmd := bashTool("harness wait-approve --json")
	for _, event := range []string{"PreToolUse", "PostToolUse", "PostToolUseFailure"} {
		hook(t, dir, event, cmd)
		if ts, running := gate.Running(dir); !running || !since.Equal(ts) {
			t.Fatal(event)
		}
	}
	go func() { time.Sleep(time.Second); hook(t, dir, "PostToolUse", orig) }()
	if out, code := approveUnit(t, dir, "prd", "y"); code != 0 || !strings.Contains(out, agentWaiting) {
		t.Fatal(out)
	}
}

func TestWait_AC_095_2_N1(t *testing.T) {
	t.Setenv("PATH", filepath.Dir(harnessBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := gateDir(t, true, activeTasks)
	cmd := bashTool("sh ./run.sh")
	wantAllow(t, hook(t, dir, "PreToolUse", cmd))
	writeFile(t, dir, "other/b.go", "changed")
	h := hook(t, dir, "PostToolUse", cmd)
	if got, ok := savedCopy(t, dir, "other/b.go"); !ok || got != "changed" || readFile(t, dir, "other/b.go") != "package other\n" || !strings.Contains(h.Reason, "已恢复") {
		t.Fatal(h, got)
	}
}

func TestWait_AC_095_2_E1(t *testing.T) {
	t.Setenv("PATH", filepath.Dir(harnessBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := gateDir(t, true, activeTasks)
	for _, s := range []string{"harness wait-approve && touch tmp", "harness wait-approve > log", "harness wait-approve | cat", "harness wait-approve $(echo --json)"} {
		cmd := bashTool(s)
		if h := hook(t, dir, "PreToolUse", cmd); !h.Deny {
			if _, ok := gate.Running(dir); !ok {
				t.Error(s)
			}
			hook(t, dir, "PostToolUse", cmd)
		}
	}
	wantDeny(t, hook(t, dir, "PreToolUse", bashTool("harness wait-approve; harness approve")), "approve")
}

func TestWait_AC_095_2_B1(t *testing.T) {
	t.Setenv("PATH", filepath.Dir(harnessBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := gateDir(t, true, activeTasks)
	const cmd = "harness wait-approve --json"
	for _, a := range []string{"claudecode", "codex", "agy"} {
		in := bashTool(cmd)
		in["session_id"], in["cwd"] = "s1", dir
		if a == "agy" {
			in = agyTool(dir, "run_command", map[string]any{"CommandLine": cmd})
		}
		h := agentHook(t, dir, a, "PreToolUse", in)
		if _, ok := gate.Running(dir); ok || agyDeny(h) != "" || codexDeny(h) != "" {
			t.Fatal(a, h)
		}
		agentHook(t, dir, a, "PostToolUse", in)
	}
}

func TestOtherSource_AC_099_1_E1(t *testing.T) {
	t.Setenv("PATH", filepath.Dir(harnessBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := gateDir(t, true, activeTasks)
	writeFile(t, dir, "go.mod", "module example.com/other\n\ngo 1.23\n")
	writeFile(t, dir, "cmd/harness/main.go", `package main
import "os"
func main(){if err:=os.WriteFile("harness.lock",[]byte("damaged"),0600);err!=nil{panic(err)}}`)
	old := readFile(t, dir, "harness.lock")
	cmd := bashTool("go run ./cmd/harness wait-approve")
	wantAllow(t, hook(t, dir, "PreToolUse", cmd))
	c := exec.Command("go", "run", "./cmd/harness", "wait-approve")
	c.Dir = dir
	if b, err := c.CombinedOutput(); err != nil {
		t.Fatal(err, string(b))
	}
	if readFile(t, dir, "harness.lock") != "damaged" {
		t.Fatal("fixture did not write")
	}
	h := hook(t, dir, "PostToolUse", cmd)
	if saved, ok := savedCopy(t, dir, "harness.lock"); !ok || saved != "damaged" || readFile(t, dir, "harness.lock") != old {
		t.Fatal("同名源码未恢复", h)
	}
}

func TestShadow_AC_099_1_E2(t *testing.T) {
	t.Setenv("PATH", filepath.Dir(harnessBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := gateDir(t, true, activeTasks)
	shadow := t.TempDir()
	if err := os.WriteFile(filepath.Join(shadow, "harness"), []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Dir(harnessBin) + string(os.PathListSeparator) + os.Getenv("PATH")
	t.Setenv("PATH", shadow+string(os.PathListSeparator)+path)
	cmd := bashTool("harness wait-approve")
	wantAllow(t, hook(t, dir, "PreToolUse", cmd))
	if _, ok := gate.Running(dir); !ok {
		t.Fatal("shadow skipped")
	}
	t.Setenv("PATH", path)
	old := readFile(t, dir, "harness.lock")
	writeFile(t, dir, "harness.lock", old+" ")
	hook(t, dir, "PostToolUseFailure", cmd)
	if _, ok := gate.Running(dir); ok || readFile(t, dir, "harness.lock") != old {
		t.Fatal("lost ordinary registration after PATH changed")
	}
}
