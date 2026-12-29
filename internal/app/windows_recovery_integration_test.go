package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// TestWindowsRecovery_AC_104_2_B1 在原生 Windows 上验证中断后连续恢复、
// 新活动轮次期间重复恢复不误清标记，以及最终恢复轮的新运行编号、字节和原件找回。
func TestWindowsRecovery_AC_104_2_B1(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("T-401 需要原生 Windows，未验收")
	}
	d := winTree(t, "hold", true)
	writeFile(t, d, treeOutput, "original-before-interrupt")

	first, firstOut := winRun(t, d)
	oldID := winRecord(t, d, false)
	if err := first.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := first.Wait(); err == nil {
		t.Fatalf("interrupted harness unexpectedly passed: %s", firstOut.String())
	}

	// 切换为空跑并执行连续恢复：首次清理旧中断标记后拒借残留，二次重复恢复仍拒借。
	editFile(t, d, "harness.json", "writer.exe hold", "writer.exe empty")
	attemptHandoff(t, d, false)
	deadline := time.Now().Add(12 * time.Second)
	for {
		r := runHarness(t, d, "check", "integration", "--lang", "go")
		text := r.Stdout + r.Stderr
		if r.Code == 0 {
			t.Fatalf("empty recovery borrowed stale output: %+v", r)
		}
		if strings.Contains(text, "未生成新报告") {
			break
		}
		if !strings.Contains(text, "忙") || time.Now().After(deadline) {
			t.Fatalf("unexpected recovery result: %+v", r)
		}
		time.Sleep(30 * time.Millisecond)
	}
	noBorrow(t, d)

	// 清理首轮信号文件后启动新的受控恢复轮次，在其活动期间发起多次并发恢复，
	// 必须均报忙且不得改写运行编号或清除活动标记。
	for _, sig := range []string{"release", "started", "parent", "handoff", "attempt", "resume"} {
		_ = os.Remove(filepath.Join(d, sig))
	}
	writeFile(t, d, "new-round", "")
	editFile(t, d, "harness.json", "writer.exe empty", "writer.exe hold")
	second, secondOut := winRun(t, d)
	activeID := winRecord(t, d, false)
	if activeID == oldID {
		t.Fatalf("recovered run reused interrupted runID %q", oldID)
	}
	activeMarker := filepath.Join(d, ".harness", "session", "integration", "go.active")
	markerBefore, err := os.ReadFile(activeMarker)
	if err != nil {
		t.Fatalf("missing active marker during live run: %v", err)
	}
	for i := range 2 {
		busy := runHarness(t, d, "check", "integration", "--lang", "go")
		if busy.Code == 0 || !strings.Contains(busy.Stdout+busy.Stderr, "忙") {
			t.Fatalf("concurrent recovery #%d did not reject active run: %+v", i+1, busy)
		}
		markerNow, err := os.ReadFile(activeMarker)
		if err != nil || string(markerNow) != string(markerBefore) {
			t.Fatalf("active marker mutated on recovery #%d: err=%v before=%q now=%q", i+1, err, markerBefore, markerNow)
		}
		if winRecord(t, d, false) != activeID {
			t.Fatalf("active runID mutated on recovery #%d", i+1)
		}
	}

	// 释放新轮次并等待独立完成信号 new-done，随后等待新轮次正常结束，核对恢复轮编号、字节、摘要及原件备份。
	writeFile(t, d, "release", "")
	waitFile(t, d, "new-done")
	if err := second.Wait(); err != nil {
		t.Fatalf("recovered active run failed: %v\n%s", err, secondOut.String())
	}
	var rec workspace.IntegrationRun
	if err := json.Unmarshal([]byte(readFile(t, d, workspace.IntegrationPath("go"))), &rec); err != nil {
		t.Fatal(err)
	}
	if rec.RunID != activeID {
		t.Fatalf("runID changed on publish: want %q, got %q", activeID, rec.RunID)
	}
	if err := verifyRecoveredRound(oldID, rec, readFile(t, d, treeOutput)); err != nil {
		t.Fatal(err)
	}
	backups, err := filepath.Glob(filepath.Join(d, ".harness/session/reports-*/.harness/reports/go.xml"))
	if err != nil {
		t.Fatal(err)
	}
	foundOriginal := false
	for _, b := range backups {
		data, err := os.ReadFile(b)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) == "original-before-interrupt" {
			foundOriginal = true
			break
		}
	}
	if !foundOriginal {
		t.Fatalf("original report backup not found in %v", backups)
	}
}
