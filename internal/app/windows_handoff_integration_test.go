package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/donkeydluffy/harness/internal/workspace"
)

const wslStaleBody = "<testsuite><testcase name='wsl-stale'/></testsuite>"

type wslEnv struct{ distro, harness string }

func decodeWSLOutput(b []byte) string {
	if len(b) >= 2 && (b[1] == 0 || (b[0] == 0xff && b[1] == 0xfe)) {
		if b[0] == 0xff && b[1] == 0xfe {
			b = b[2:]
		}
		u := make([]uint16, len(b)/2)
		for i := range u {
			u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
		}
		return string(utf16.Decode(u))
	}
	return string(b)
}

func (w wslEnv) args(extra ...string) []string {
	if w.distro == "" {
		return extra
	}
	return append([]string{"-d", w.distro}, extra...)
}

func (w wslEnv) toWSLPath(t *testing.T, winDir string) string {
	t.Helper()
	out, err := exec.Command("wsl", w.args("-e", "wslpath", "-u", winDir)...).Output()
	if err != nil {
		t.Fatalf("wslpath %s 失败：%v", winDir, err)
	}
	return strings.TrimSpace(string(out))
}

func detectWSL(t *testing.T, probeDir string) wslEnv {
	t.Helper()
	candidates := []string{""}
	if out, err := exec.Command("wsl", "-l", "-q").Output(); err == nil {
		for _, line := range strings.Split(decodeWSLOutput(out), "\n") {
			name := strings.TrimSpace(strings.Trim(line, "\r\x00"))
			if name != "" && !strings.HasPrefix(strings.ToLower(name), "docker-desktop") {
				candidates = append(candidates, name)
			}
		}
	}
	for _, distro := range candidates {
		w := wslEnv{distro: distro}
		pOut, err := exec.Command("wsl", w.args("-e", "wslpath", "-u", probeDir)...).Output()
		wslDir := strings.TrimSpace(string(pOut))
		if err != nil || !strings.HasPrefix(wslDir, "/") {
			continue
		}
		hOut, err := exec.Command("wsl", w.args("--cd", wslDir, "-e", "sh", "-c", `command -v harness || (test -x "$HOME/go/bin/harness" && printf '%s' "$HOME/go/bin/harness")`)...).Output()
		if err == nil && strings.TrimSpace(string(hOut)) != "" {
			w.harness = strings.TrimSpace(string(hOut))
			return w
		}
	}
	t.Fatalf("未找到可用的 WSL2 发行版及 harness 二进制（需原生 Windows + WSL2 共享检出）")
	return wslEnv{}
}

func readRunRecord(t *testing.T, dir, lang string) workspace.IntegrationRun {
	t.Helper()
	var rec workspace.IntegrationRun
	if err := json.Unmarshal([]byte(readFile(t, dir, workspace.IntegrationPath(lang))), &rec); err != nil {
		t.Fatalf("读取 %s 运行记录失败：%v", lang, err)
	}
	return rec
}

func hasBackupBytes(t *testing.T, dir, want string) bool {
	t.Helper()
	backups, err := filepath.Glob(filepath.Join(dir, ".harness/session/reports-*/.harness/reports/go.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range backups {
		if data, err := os.ReadFile(b); err == nil && string(data) == want {
			return true
		}
	}
	return false
}

func runToolrunTests(t *testing.T, pattern string) {
	t.Helper()
	cmd := exec.Command(goBin(t), "test", "-count=1", "-run", pattern, "./internal/toolrun")
	cmd.Dir = repoRoot
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("toolrun 定向测试 %s 失败：%v\n%s", pattern, err, b)
	}
}

func waitNoBorrow(t *testing.T, dir string) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for {
		r := runHarness(t, dir, "check", "integration", "--lang", "go")
		if r.Code != 0 && strings.Contains(r.Stdout+r.Stderr, "未生成新报告") {
			if _, err := os.Stat(filepath.Join(dir, treeOutput)); !os.IsNotExist(err) {
				t.Fatalf("空跑不应保留旧报告：%v", err)
			}
			return
		}
		if time.Now().After(deadline) || r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "忙") {
			t.Fatalf("等待 Job 回收并空跑隔离失败：%+v", r)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestWindowsHandoff_AC_110_1_N1_AC_110_1_E1_AC_110_1_E2_AC_110_1_B1(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("T-431 需要原生 Windows 与 WSL 共享检出，未验收")
	}
	wsl := detectWSL(t, t.TempDir())
	t.Logf("platform=%s/%s wslDistro=%q wslHarness=%s", runtime.GOOS, runtime.GOARCH, wsl.distro, wsl.harness)

	t.Run("N1_same_env_recovery_and_active_protection", func(t *testing.T) {
		d := winTree(t, "hold", true)
		writeFile(t, d, treeOutput, "orig-n1")
		c, out := winRun(t, d)
		oldID := winRecord(t, d, false)
		if err := c.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		if err := c.Wait(); err == nil {
			t.Fatalf("interrupted harness unexpectedly passed: %s", out.String())
		}
		editFile(t, d, "harness.json", "writer.exe hold", "writer.exe empty")
		attemptHandoff(t, d, false)
		waitNoBorrow(t, d)
		if !hasBackupBytes(t, d, "orig-n1") {
			t.Fatal("原报告备份 orig-n1 未保留")
		}
		for _, sig := range []string{"release", "started", "parent", "handoff", "attempt", "resume"} {
			_ = os.Remove(filepath.Join(d, sig))
		}
		writeFile(t, d, "new-round", "")
		editFile(t, d, "harness.json", "writer.exe empty", "writer.exe hold")
		active, activeOut := winRun(t, d)
		activeID := winRecord(t, d, false)
		markerPath := filepath.Join(d, ".harness/session/integration/go.active")
		markerBefore, err := os.ReadFile(markerPath)
		if err != nil {
			t.Fatal(err)
		}
		if r := runHarness(t, d, "check", "integration", "--lang", "go"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "忙") {
			t.Fatalf("重复恢复未阻断活动轮次：%+v", r)
		}
		if markerAfter, err := os.ReadFile(markerPath); err != nil || string(markerAfter) != string(markerBefore) {
			t.Fatalf("重复恢复改写活动标记：%v", err)
		}
		writeFile(t, d, "release", "")
		waitFile(t, d, "new-done")
		if err := active.Wait(); err != nil {
			t.Fatalf("恢复轮退出失败：%v %s", err, activeOut.String())
		}
		rec := readRunRecord(t, d, "go")
		if rec.RunID != activeID {
			t.Fatalf("runId 变化：want=%s got=%s", activeID, rec.RunID)
		}
		if err := verifyRecoveredRound(oldID, rec, readFile(t, d, treeOutput)); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("E1_wsl_interrupt_windows_refuses_handoff", func(t *testing.T) {
		d := winTree(t, "empty", false)
		other := winTree(t, "ok", false)
		wslDir := wsl.toWSLPath(t, d)
		writeFile(t, d, treeOutput, "orig-shared")
		writeFile(t, d, "wsl_hold.sh", "#!/bin/sh\nset -e\n(printf '%s' \"$$\" > wsl-child.pid; printf '%s' \"$$\" > started; while [ ! -f release ]; do sleep 0.02; done; printf '%s' \""+wslStaleBody+"\" > .harness/reports/go.xml; printf 'done' > wsl-leaf-done) </dev/null >/dev/null 2>&1 &\nwait\n")
		winHarnessJSON := readFile(t, d, "harness.json")
		pyCmd := strings.Split(strings.Split(winHarnessJSON, `"python":{"test":"`)[1], `"`)[0]
		writeFile(t, d, "harness.json", `{"languages":["go","python"],"tools":{"go":{"test":"sh wsl_hold.sh"},"python":{"test":"`+pyCmd+`"}}}`)

		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		t.Cleanup(func() { writeFile(t, d, "release", ""); cancel() })
		wslCmd := exec.CommandContext(ctx, "wsl", wsl.args("--cd", wslDir, "-e", "sh", "-c", `echo $$ > wsl-harness.pid; exec "`+wsl.harness+`" check integration --lang go`)...)
		var wslOut bytes.Buffer
		wslCmd.Stdout, wslCmd.Stderr = &wslOut, &wslOut
		if err := wslCmd.Start(); err != nil {
			t.Fatalf("启动 WSL harness 失败：%v", err)
		}
		waitFile(t, d, "started")
		waitFile(t, d, "wsl-harness.pid")
		wslPID := strings.TrimSpace(readFile(t, d, "wsl-harness.pid"))
		wslRunID := winRecord(t, d, false)
		markerPath := filepath.Join(d, ".harness/session/integration/go.active")
		var wslMarker []byte
		for end := time.Now().Add(12 * time.Second); ; {
			b, err := os.ReadFile(markerPath)
			if err == nil && strings.HasPrefix(string(b), "v2:go:"+wslRunID+":") && strings.HasSuffix(string(b), ":started") {
				wslMarker = b
				break
			}
			if time.Now().After(end) {
				t.Fatalf("WSL 活动标记未就绪：err=%v raw=%q", err, b)
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Logf("WSL started: dir=%s pid=%s runId=%s marker=%q", wslDir, wslPID, wslRunID, string(wslMarker))

		// 仅终止 WSL 中的 harness 进程，保持其子进程等待 release。
		if out, err := exec.Command("wsl", wsl.args("-e", "kill", "-9", wslPID)...).CombinedOutput(); err != nil {
			t.Fatalf("终止 WSL harness(%s) 失败：%v %s", wslPID, err, out)
		}
		if err := wslCmd.Wait(); err == nil {
			t.Fatalf("被终止的 WSL harness 不应成功：%s", wslOut.String())
		}

		// 切回原生 Windows 立即重跑：本机无同名 Job Object，仍须因跨环境身份不符拒收。
		writeFile(t, d, "harness.json", winHarnessJSON)
		refused := runHarness(t, d, "check", "integration", "--lang", "go")
		if refused.Code == 0 || !strings.Contains(refused.Stdout+refused.Stderr, "忙") || !strings.Contains(refused.Stdout+refused.Stderr, "独立检出") {
			t.Fatalf("原生 Windows 未拒绝 WSL 跨环境交接：%+v", refused)
		}
		if cur, err := os.ReadFile(markerPath); err != nil || string(cur) != string(wslMarker) || winRecord(t, d, false) != wslRunID {
			t.Fatalf("跨环境拒收后现场被改动：%v %q", err, cur)
		}

		// 释放存活的 WSL 子进程并等待其独立完成信号，证明迟到写入发生且 Windows 仍拒绝接管。
		writeFile(t, d, "release", "")
		waitFile(t, d, "wsl-leaf-done")
		if body := readFile(t, d, treeOutput); body != wslStaleBody {
			t.Fatalf("WSL 迟到写入内容不符：%q", body)
		}
		if still := runHarness(t, d, "check", "integration", "--lang", "go"); still.Code == 0 || !strings.Contains(still.Stdout+still.Stderr, "忙") {
			t.Fatalf("WSL 子进程迟到写入后原生 Windows 不应放行：%+v", still)
		}
		if !hasBackupBytes(t, d, "orig-shared") {
			t.Fatal("共享检出原报告备份 orig-shared 丢失")
		}
		r23MustRun(t, d, "check", "integration", "--lang", "python")
		writeFile(t, other, "release", "")
		r23MustRun(t, other, "check", "integration", "--lang", "go")
		runToolrunTests(t, "^TestDomain_IF_097$")
	})

	t.Run("E2_faults_and_marker_replacement", func(t *testing.T) {
		runToolrunTests(t, "^(TestJob.*|TestDomain_IF_097|TestUnknownOrigin_IF_097|TestInterruptedStart_IF_097/(partial|wait|query|replace|drain_poll_success))$")
		if _, err := exec.LookPath("sh"); err == nil {
			runToolrunTests(t, "^TestInterruptedStart_IF_097/association$")
		}
		d := winTree(t, "ok", false)
		writeFile(t, d, treeOutput, "orig-e2")
		c, out := winRun(t, d)
		markerPath := filepath.Join(d, ".harness/session/integration/go.active")
		if err := os.WriteFile(markerPath, []byte("foreign-marker"), 0600); err != nil {
			t.Fatal(err)
		}
		writeFile(t, d, "release", "")
		if err := c.Wait(); err == nil || !strings.Contains(out.String(), "运行标记已变化") {
			t.Fatalf("标记换代后应拒绝发布：%v %s", err, out.String())
		}
		retry := runHarness(t, d, "check", "integration", "--lang", "go")
		if retry.Code == 0 || !strings.Contains(retry.Stdout+retry.Stderr, "忙") || !strings.Contains(retry.Stdout+retry.Stderr, "独立检出") {
			t.Fatalf("标记换代后续重试应继续阻断并提示独立检出：%+v", retry)
		}
		if raw, err := os.ReadFile(markerPath); err != nil || string(raw) != "foreign-marker" || !hasBackupBytes(t, d, "orig-e2") {
			t.Fatalf("标记换代现场未完整保留：%v %q", err, raw)
		}
	})

	t.Run("B1_legacy_marker_blocked_and_parallel_ok", func(t *testing.T) {
		d := winTree(t, "ok", false)
		other := winTree(t, "ok", false)
		writeFile(t, d, ".harness/session/integration/go.active", "old:pid=999999")
		writeFile(t, d, workspace.IntegrationPath("go"), `{"version":2,"language":"go","runId":"legacy-id","complete":false}`)
		if r := runHarness(t, d, "check", "integration", "--lang", "go"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "忙") {
			t.Fatalf("历史旧标记未保持阻断：%+v", r)
		}
		if readFile(t, d, ".harness/session/integration/go.active") != "old:pid=999999" {
			t.Fatal("历史旧标记被误改")
		}
		r23MustRun(t, d, "check", "integration", "--lang", "python")
		writeFile(t, other, "release", "")
		r23MustRun(t, other, "check", "integration", "--lang", "go")
	})
}

func TestWindowsHandoff_AC_110_2_N1_AC_110_2_E1_AC_110_2_B1(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("T-431 需要原生 Windows 与 WSL 共享检出，未验收")
	}
	shellMode := "cmd /C"
	if p, err := exec.LookPath("sh"); err == nil {
		shellMode = "sh (" + p + ")"
	}
	t.Logf("native=%s/%s shell=%s", runtime.GOOS, runtime.GOARCH, shellMode)

	t.Run("N1_two_distinct_normal_rounds", func(t *testing.T) {
		d := winTree(t, "ok", true)
		writeFile(t, d, "release", "")
		r23MustRun(t, d, "check", "integration", "--lang", "go")
		waitFile(t, d, "leaf-done")
		rec1 := readRunRecord(t, d, "go")
		if !rec1.Complete || rec1.ExitCode == nil || *rec1.ExitCode != 0 || readFile(t, d, treeOutput) != staleTreeBody {
			t.Fatalf("第一轮结果异常：rec=%+v body=%q", rec1, readFile(t, d, treeOutput))
		}
		writeFile(t, d, "new-round", "")
		r23MustRun(t, d, "check", "integration", "--lang", "go")
		waitFile(t, d, "new-done")
		rec2 := readRunRecord(t, d, "go")
		if err := verifyRecoveredRound(rec1.RunID, rec2, readFile(t, d, treeOutput)); err != nil {
			t.Fatal(err)
		}
		if !hasBackupBytes(t, d, staleTreeBody) {
			t.Fatal("第一轮报告未保留在备份目录")
		}
		t.Logf("N1 rounds: id1=%s id2=%s", rec1.RunID, rec2.RunID)
	})

	t.Run("E1_parent_exit_0_7_and_kill_harness_parent", func(t *testing.T) {
		for _, mode := range []string{"ok", "fail"} {
			d := winTree(t, mode, true)
			writeFile(t, d, "barrier", "")
			c, out := winRun(t, d)
			pid, err := strconv.Atoi(readFile(t, d, "parent"))
			if err != nil {
				t.Fatal(err)
			}
			p, err := os.FindProcess(pid)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, d, "depart", "")
			if _, err := p.Wait(); err != nil {
				t.Fatal(err)
			}
			id := winRecord(t, d, false)
			editFile(t, d, "harness.json", "writer.exe "+mode, "writer.exe empty")
			if busy := runHarness(t, d, "check", "integration", "--lang", "go"); busy.Code == 0 || !strings.Contains(busy.Stdout+busy.Stderr, "忙") {
				t.Fatalf("mode=%s 迟到写入期间未报忙：%+v", mode, busy)
			}
			editFile(t, d, "harness.json", "writer.exe empty", "writer.exe "+mode)
			attemptHandoff(t, d, true)
			err = c.Wait()
			if (err == nil) != (mode == "ok") || (mode == "fail" && !strings.Contains(out.String(), "退出码 7")) {
				t.Fatalf("mode=%s wait=%v out=%s", mode, err, out.String())
			}
			if got := winRecord(t, d, mode == "ok"); got != id {
				t.Fatalf("mode=%s 运行记录编号或完成状态异常：got=%s want=%s", mode, got, id)
			}
			editFile(t, d, "harness.json", "writer.exe "+mode, "writer.exe empty")
			waitNoBorrow(t, d)
			t.Logf("E1 parent-exit=%s id=%s leaf-done=ok", mode, id)
		}
		for _, target := range []string{"harness", "parent"} {
			d := winTree(t, "hold", true)
			writeFile(t, d, treeOutput, "orig-"+target)
			c, out := winRun(t, d)
			id := winRecord(t, d, false)
			proc := c.Process
			if target == "parent" {
				pid, err := strconv.Atoi(readFile(t, d, "parent"))
				if err != nil {
					t.Fatal(err)
				}
				proc, err = os.FindProcess(pid)
				if err != nil {
					t.Fatal(err)
				}
				defer proc.Release()
			}
			if err := proc.Kill(); err != nil {
				t.Fatal(err)
			}
			editFile(t, d, "harness.json", "writer.exe hold", "writer.exe empty")
			if target == "parent" {
				attemptHandoff(t, d, true)
			}
			if err := c.Wait(); err == nil {
				t.Fatalf("kill %s should fail: %s", target, out.String())
			}
			if target == "harness" {
				attemptHandoff(t, d, false)
			}
			waitNoBorrow(t, d)
			waitNoBorrow(t, d)
			if !hasBackupBytes(t, d, "orig-"+target) {
				t.Fatalf("kill %s 丢失原件备份", target)
			}
			writeFile(t, d, "release", "")
			writeFile(t, d, "new-round", "")
			editFile(t, d, "harness.json", "writer.exe empty", "writer.exe ok")
			r23MustRun(t, d, "check", "integration", "--lang", "go")
			waitFile(t, d, "new-done")
			rec := readRunRecord(t, d, "go")
			if err := verifyRecoveredRound(id, rec, readFile(t, d, treeOutput)); err != nil {
				t.Fatal(err)
			}
			if err := verifyRecoveredRound(id, rec, staleTreeBody); err == nil {
				t.Fatal("混入旧字节必须被识别")
			}
			t.Logf("E1+B1 kill=%s oldId=%s newId=%s", target, id, rec.RunID)
		}
	})
}
