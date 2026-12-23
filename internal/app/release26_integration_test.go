package app_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// 在第一个终端读完差异后，第二个终端先批准另一项。
func interleaveApprovals(t *testing.T, ctx context.Context, dir string) {
	t.Helper()
	args := []string{"-q", "/dev/null", harnessBin, "approve", "T-002"}
	if runtime.GOOS == "linux" {
		args = []string{"-qec", harnessBin + " approve T-002", "/dev/null"}
	}
	proc := exec.CommandContext(ctx, "script", args...)
	proc.Dir = dir
	in, err := proc.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := proc.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	proc.Stderr = proc.Stdout
	if err := proc.Start(); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(out)
	var b strings.Builder
	for !strings.Contains(b.String(), confirmPrompt) {
		c, err := reader.ReadByte()
		if err != nil {
			t.Fatalf("%v %s", err, b.String())
		}
		b.WriteByte(c)
	}
	mustApprove(t, dir, "T-003")
	if _, err := io.WriteString(in, "y\n"); err != nil {
		t.Fatal(err)
	}
	rest, err := io.ReadAll(reader)
	if exit := proc.Wait(); err != nil || exit != nil {
		t.Fatalf("交错确认失败 %v %v %s", err, exit, rest)
	}
}

func verifyReleaseApprovals(t *testing.T, dir string) {
	t.Helper()
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	texts, err := lock.ReadTexts(filepath.Join(dir, lock.TextStoreFile))
	if err != nil {
		t.Fatal(err)
	}
	states := approval.Evaluate(s)
	for _, id := range []string{"T-002", "T-003"} {
		rec := s.Lock.Units[id]
		if states[id].State != approval.Approved || rec.At.IsZero() || rec.By == "" || texts[id] == "" || texts[id] != states[id].Unit.Text {
			t.Fatalf("批准记录与正文不一致 %s", id)
		}
	}
}

func TestRelease26Workflow(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" && runtime.GOOS != "freebsd" {
		t.Skip("需要 script 伪终端")
	}
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("需要 script 伪终端")
	}
	t.Setenv("PATH", filepath.Dir(harnessBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := evidenceProject(t)
	const core = "internal/core/core.go"
	const tasks = "docs/tasks.md"
	const progress = "docs/progress.md"
	plan := func(first, next string) string {
		return fixtureTasks + task("T-002", first, "AC-001-1", "MOD-01", core, "", "") + task("T-003", next, "AC-N001-1", "MOD-01", pingTests, "T-002", "")
	}
	writeFile(t, dir, tasks, plan("Todo", "Todo"))
	wait := bashTool("harness wait-approve --json --timeout=30s")
	wantAllow(t, hook(t, dir, "PreToolUse", wait))
	if _, running := gate.Running(dir); running {
		t.Fatal("只读等待占用了快照")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, harnessBin, "wait-approve", "--json", "--timeout=30s")
	var out bytes.Buffer
	cmd.Dir, cmd.Stdout = dir, &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		t.Fatal("批准前结束", err, out.String())
	case <-time.After(150 * time.Millisecond):
	}
	interleaveApprovals(t, ctx, dir)
	var result app.WaitApproveReport
	if err := <-done; err != nil || json.Unmarshal(out.Bytes(), &result) != nil || !result.Completed || !slices.Equal(result.Ready, []string{"T-002"}) {
		t.Fatal(err, out.String())
	}
	wantAllow(t, hook(t, dir, "PostToolUse", wait))
	verifyReleaseApprovals(t, dir)
	for _, name := range []string{"pre-commit", "commit-msg"} {
		if !strings.Contains(readFile(t, dir, ".git/hooks/"+name), "harness check") {
			t.Fatal(name)
		}
	}
	git(t, dir, "add", tasks, lock.File, lock.TextStoreFile)
	git(t, dir, "commit", "-m", "plan\n\nChange: CHG-001")
	change := func(file, body string) {
		t.Helper()
		wantAllow(t, hook(t, dir, "PreToolUse", writeTool(dir, file, body)))
		writeFile(t, dir, file, body)
	}
	finish := func(id, file string) {
		t.Helper()
		for _, rule := range []string{"integration", "lint", "unit"} {
			if r := runHarness(t, dir, "check", rule); r.Code != 0 {
				t.Fatalf("%s: %+v", rule, r)
			}
		}
		wantPass(t, checkJSON(t, dir, "test.02", "task.08"))
		change(progress, readFile(t, dir, progress)+"\n### 2026-12-01 "+id+"\n- 结论：通过\n- 遗留：无\n")
		change(tasks, strings.Replace(readFile(t, dir, tasks), "Status: InProgress", "Status: Done", 1))
		git(t, dir, "add", tasks, progress, file)
		git(t, dir, "commit", "-m", "finish "+id+"\n\nTask: "+id)
		paths := strings.Fields(git(t, dir, "show", "--pretty=", "--name-only", "HEAD"))
		if !slices.Equal(paths, []string{progress, tasks, file}) {
			t.Fatal(paths)
		}
	}
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, tasks, plan("Todo", "InProgress"))), "T-002", "T-003")
	change(tasks, plan("InProgress", "Todo"))
	change(core, strings.Replace(readFile(t, dir, core), "// harness:IF-001", "// Ping reports health.\n//\n// harness:IF-001", 1))
	finish("T-002", core)
	change(tasks, plan("Done", "InProgress"))
	change(pingTests, strings.Replace(fixtureGoTests, `"bad"`, `"unexpected health status"`, 1))
	checkEvidenceBlocked(t, dir, goOutput)
	finish("T-003", pingTests)
	verifyReleaseApprovals(t, dir)
	wantPass(t, checkJSON(t, dir, "commits", "HEAD~3..HEAD"))
	wantPass(t, checkJSON(t, dir))
}
