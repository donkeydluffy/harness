package app_test

import (
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/gate"
)

func TestWait_AC_095_1_E1(t *testing.T) {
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
