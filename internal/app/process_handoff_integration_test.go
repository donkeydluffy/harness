package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/workspace"
)

const (
	treeOutput     = ".harness/reports/go.xml"
	staleTreeBody  = "<testsuite><testcase name='old'/></testsuite>"
	freshTreeBody  = "<testsuite><testcase name='new'/></testsuite>"
	staleTreeLabel = "old"
)

func currentTreeOutput(body string) bool {
	return body == freshTreeBody
}

// verifyRecoveredRound 校验恢复轮具备新运行编号、完整标记、匹配摘要且不混入旧写入者输出。
func verifyRecoveredRound(oldID string, rec workspace.IntegrationRun, body string) error {
	if rec.RunID == "" || rec.RunID == oldID || !rec.Complete {
		return fmt.Errorf("运行编号未更新或未完成：old=%q new=%+v", oldID, rec)
	}
	if !currentTreeOutput(body) || strings.Contains(body, staleTreeLabel) {
		return fmt.Errorf("恢复轮报告内容异常或混入旧写入者结果：%q", body)
	}
	if len(rec.Reports) != 1 || rec.Reports[0].Path != treeOutput || rec.Reports[0].Hash != workspace.Digest([]byte(body)) {
		return fmt.Errorf("恢复轮报告摘要与实际字节不匹配：%+v", rec.Reports)
	}
	return nil
}

func TestHandoffSignals_IF_097(t *testing.T) {
	t.Parallel()
	if currentTreeOutput(staleTreeBody) {
		t.Fatal("stale")
	}
	for _, mode := range []string{"ok", "fail"} {
		d := winTree(t, mode, true)
		leaf := exec.Command(filepath.Join(d, "writer.exe"), "leaf")
		leaf.Dir = d
		if e := os.MkdirAll(filepath.Join(d, ".harness/reports"), 0700); e != nil {
			t.Fatal(e)
		}
		if e := leaf.Start(); e != nil {
			t.Fatal(e)
		}
		waitFile(t, d, "started")
		writeFile(t, d, "handoff", "")
		empty := exec.Command(filepath.Join(d, "writer.exe"), "empty")
		empty.Dir = d
		if e := empty.Start(); e != nil {
			t.Fatal(e)
		}
		waitFile(t, d, "attempt")
		writeFile(t, d, "release", "")
		if e := leaf.Wait(); e != nil {
			t.Fatal(e)
		}
		waitFile(t, d, "leaf-done")
		writeFile(t, d, "resume", "")
		if e := empty.Wait(); e != nil {
			t.Fatal(e)
		}
		old := readFile(t, d, treeOutput)
		if currentTreeOutput(old) || !strings.Contains(old, staleTreeLabel) {
			t.Fatal(old)
		}
		writeFile(t, d, "new-round", "")
		parent := exec.Command(filepath.Join(d, "writer.exe"), mode)
		parent.Dir = d
		e := parent.Run()
		if (e == nil) != (mode == "ok") {
			t.Fatal(mode, e)
		}
		waitFile(t, d, "new-done")
		if !currentTreeOutput(readFile(t, d, treeOutput)) {
			t.Fatal(mode)
		}
	}
}

// 新一轮空跑进入后才释放旧写入者。若互斥生效，CLI 应直接返回忙；
// 若空跑已进入，必须先凭独立完成信号确认旧写入完成（或旧树已被作业回收且无延迟写入）再放行 resume。
func attemptHandoff(t *testing.T, d string, expectLeafDone bool) {
	t.Helper()
	writeFile(t, d, "handoff", "")
	cmd := exec.Command(harnessBin, "check", "integration", "--lang", "go")
	var out bytes.Buffer
	cmd.Dir, cmd.Stdout, cmd.Stderr = d, &out, &out
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	defer writeFile(t, d, "resume", "")
	until := time.After(12 * time.Second)
	for {
		select {
		case e := <-done:
			if e == nil || !strings.Contains(out.String(), "忙") {
				t.Fatal(e, out.String())
			}
			writeFile(t, d, "release", "")
			if expectLeafDone {
				waitFile(t, d, "leaf-done")
			}
			return
		case <-until:
			t.Fatal("handoff timeout")
		case <-time.After(10 * time.Millisecond):
			if exists(d, "attempt") {
				writeFile(t, d, "release", "")
				if expectLeafDone {
					// 独立等待旧叶进程写出 leaf-done 完成信号，再允许恢复空跑继续。
					waitFile(t, d, "leaf-done")
				} else {
					// 旧作业已被回收，确认释放信号后旧叶未复活写出 leaf-done。
					time.Sleep(100 * time.Millisecond)
					if exists(d, "leaf-done") {
						t.Fatal("terminated leaf wrote leaf-done after release")
					}
				}
				writeFile(t, d, "resume", "")
				select {
				case e := <-done:
					if e == nil || !strings.Contains(out.String(), "未生成新报告") {
						t.Fatal(e, out.String())
					}
				case <-until:
					t.Fatal("writer timeout")
				}
				return
			}
		}
	}
}

func TestProcessHandoff_AC_116_1_N1_AC_116_1_E1_AC_116_1_B1(t *testing.T) {
	t.Parallel()

	// AC-116-1/N1：跨进程释放旧叶并等待独立完成信号 leaf-done 后再校验恢复轮，区分新旧轮内容、运行编号与摘要。
	d := winTree(t, "hold", true)
	c, out := winRun(t, d)
	oldID := winRecord(t, d, false)
	// 旧进程树仍活跃时，并发重跑必须报忙且不得改写运行编号。
	busy := runHarness(t, d, "check", "integration", "--lang", "go")
	if busy.Code == 0 || !strings.Contains(busy.Stdout+busy.Stderr, "忙") {
		t.Fatalf("活跃进程树期间应报忙：%v", busy)
	}
	if winRecord(t, d, false) != oldID {
		t.Fatal("活跃期间旧运行编号被改写")
	}
	// 释放旧叶进程，先通过独立信号 leaf-done 确认旧写入已完成，再释放父进程并等待第一轮彻底退出。
	writeFile(t, d, "release", "")
	waitFile(t, d, "leaf-done")
	writeFile(t, d, "stop", "")
	if e := c.Wait(); e != nil {
		t.Fatalf("首轮退出失败：%v %s", e, out.String())
	}
	if readFile(t, d, treeOutput) != staleTreeBody || winRecord(t, d, true) != oldID {
		t.Fatalf("首轮应保存旧写入者内容与原运行编号：%q", readFile(t, d, treeOutput))
	}
	// 切换为空跑时，不能借用首轮残留的旧报告。
	editFile(t, d, "harness.json", "writer.exe hold", "writer.exe empty")
	noBorrow(t, d)
	// 进入恢复轮写出不同内容，校验运行编号、报告字节与摘要一一对应。
	writeFile(t, d, "new-round", "")
	editFile(t, d, "harness.json", "writer.exe empty", "writer.exe ok")
	r23MustRun(t, d, "check", "integration", "--lang", "go")
	var rec workspace.IntegrationRun
	if e := json.Unmarshal([]byte(readFile(t, d, workspace.IntegrationPath("go"))), &rec); e != nil {
		t.Fatal(e)
	}
	body := readFile(t, d, treeOutput)
	if e := verifyRecoveredRound(oldID, rec, body); e != nil {
		t.Fatal(e)
	}
	// AC-116-1/E1：故意向恢复轮混入旧写入者报告内容或沿用旧运行编号时，校验必须失败。
	if e := verifyRecoveredRound(oldID, rec, staleTreeBody); e == nil {
		t.Fatal("混入旧写入者结果时校验必须失败")
	}
	staleRec := rec
	staleRec.RunID = oldID
	if e := verifyRecoveredRound(oldID, staleRec, body); e == nil {
		t.Fatal("沿用旧运行编号时校验必须失败")
	}
	// 分项故障注入（作业关联失败、等待失败与状态查询失败）均在 internal/toolrun 沿独立分支验证。
	unitCmd := exec.Command(goBin(t), "test", "-count=1", "-run", "^TestInterruptedStart_IF_097$", "./internal/toolrun")
	unitCmd.Dir = repoRoot
	if b, e := unitCmd.CombinedOutput(); e != nil {
		t.Fatalf("分项故障注入单测失败：%v\n%s", e, b)
	}

	// AC-116-1/B1：Windows 目标交叉编译通过，并保留原生 Windows 实测前置阻断。
	winBin := filepath.Join(t.TempDir(), "harness.exe")
	build := exec.Command(goBin(t), "build", "-buildvcs=false", "-o", winBin, "./cmd/harness")
	build.Dir = repoRoot
	build.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	if b, e := build.CombinedOutput(); e != nil {
		t.Fatalf("Windows 目标交叉编译失败：%v\n%s", e, b)
	}
	winSrc := readFile(t, repoRoot, "internal/app/windows_tree_integration_test.go")
	if !strings.Contains(winSrc, `T-401 需要原生 Windows，未验收`) {
		t.Fatal("原生 Windows 前置阻断标记缺失")
	}
}
