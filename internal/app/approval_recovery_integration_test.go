package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/scaffold"
)

func pair(t *testing.T, dir string) [2][32]byte {
	t.Helper()
	var result [2][32]byte
	for i, path := range []string{lock.File, lock.TextStoreFile} {
		b, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil {
			t.Fatal(err)
		}
		result[i] = sha256.Sum256(b)
	}
	return result
}

// 运行锁包内部的替换故障注入和进程退出屏障，不在产品命令中增加故障开关。
func transactionCases(t *testing.T, modes string) {
	t.Helper()
	c := exec.Command("go", "test", "-count=1", "-v", "../lock", "-run", "^TestApprovalRecovery_IF_098$/^("+modes+")$")
	raw, err := c.CombinedOutput()
	if err != nil {
		t.Fatal(err, string(raw))
	}
	for _, mode := range strings.Split(modes, "|") {
		if !strings.Contains(string(raw), "--- PASS: TestApprovalRecovery_IF_098/"+mode+" ") {
			t.Fatal(string(raw))
		}
	}
}

func TestApprovalPublish_AC_094_2_E1(t *testing.T) {
	t.Parallel()
	transactionCases(t, "failure|first|markfail")
	root := concurrentRoot(t)
	term := &defTerm{interactive: true, identity: "human", confirm: true}
	if err := Approve(root, "T-001", term); err != nil {
		t.Fatal(err)
	}
	before := pair(t, root)
	blocked := filepath.Join(root, ".harness/session/approval/next-1")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	if err := Approve(root, "T-002", term); err == nil || !strings.Contains(err.Error(), "批次") || !strings.Contains(err.Error(), "恢复") || pair(t, root) != before {
		t.Fatal(err)
	}
	if err := os.Remove(blocked); err != nil {
		t.Fatal(err)
	}
	if err := Approve(root, "T-002", term); err != nil || pair(t, root) == before {
		t.Fatal(err)
	}
}

func TestApprovalPublish_AC_094_2_B1(t *testing.T) {
	t.Parallel()
	transactionCases(t, "interrupted|completed|foreign|corrupt")
}

func interruptedApproval(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "TestApprovalRecovery_IF_098", "case")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(dir, os.DirFS(cascadeRepo(t))); err != nil {
		t.Fatal(err)
	}
	defEdit(t, dir, "docs/tasks.md", "实现核心。", "修订任务说明。")
	bin := filepath.Join(t.TempDir(), "fixture.exe")
	if b, err := exec.Command("go", "test", "-c", "-o", bin, "../lock").CombinedOutput(); err != nil {
		t.Fatal(err, string(b))
	}
	c := exec.Command(bin, "-test.run=^TestApprovalRecovery_IF_098$/^interrupted$")
	c.Env = append(os.Environ(), "HARNESS_TX_CHILD="+dir)
	if b, err := c.CombinedOutput(); err == nil || c.ProcessState == nil || c.ProcessState.ExitCode() != 19 {
		t.Fatal(err, string(b))
	}
	return dir
}

func TestApprovalReader_AC_101_2_E1(t *testing.T) {
	t.Parallel()
	dir := interruptedApproval(t)
	snapshot := func() map[string]string {
		files := map[string]string{}
		if e := filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
			if e != nil || d.IsDir() {
				return e
			}
			b, e := os.ReadFile(p)
			files[p] = string(b)
			return e
		}); e != nil {
			t.Fatal(e)
		}
		return files
	}
	before := snapshot()
	if _, err := Preflight(dir, "T-001", false); err == nil || !strings.Contains(err.Error(), "恢复") {
		t.Errorf("preflight %v", err)
	}
	if _, err := PreflightAll(dir, false); err == nil {
		t.Error("preflight all")
	}
	start := time.Now()
	r, err := WaitApprove(context.Background(), dir, 80*time.Millisecond)
	if !errors.Is(err, ErrWaitTimeout) || r.Completed || !strings.Contains(err.Error(), "恢复") || time.Since(start) < 70*time.Millisecond {
		t.Errorf("%+v %v", r, err)
	}
	if !reflect.DeepEqual(before, snapshot()) {
		t.Fatal("read modified transaction")
	}
}

func TestApprovalReader_AC_101_2_N1(t *testing.T) {
	t.Parallel()
	dir := interruptedApproval(t)
	if _, err := PreflightAll(dir, false); err == nil {
		t.Fatal("reader recovered")
	}
	done := make(chan error, 1)
	go func() {
		r, err := WaitApprove(context.Background(), dir, 5*time.Second)
		if err == nil && !r.Completed {
			err = errors.New("queue incomplete")
		}
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("early: %v", err)
	case <-time.After(90 * time.Millisecond):
	}
	term := &seqChoiceTerm{interactive: true, choices: []string{"y"}}
	if _, err := ApproveGuided(dir, false, term); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	v, e := lock.ReadApprovalView(dir, true)
	if e != nil || v.Current.Units["A"].Text != "before" || v.Current.Units["T-001"].Text == "" {
		t.Fatalf("recovery: %+v %v", v, e)
	}
}

func TestApprovalReader_AC_101_2_B1(t *testing.T) {
	t.Parallel()
	dir := concurrentRoot(t)
	if e := os.MkdirAll(filepath.Join(dir, ".harness"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(dir, ".harness/events.jsonl"), []byte("{\"trigger\":\"approve_complete\",\"approved\":1}\n"), 0600); e != nil {
		t.Fatal(e)
	}
	start := time.Now()
	r, e := WaitApprove(context.Background(), dir, 120*time.Millisecond)
	if !errors.Is(e, ErrWaitTimeout) || r.Completed || r.Remaining < 1 || time.Since(start) < 110*time.Millisecond {
		t.Fatal(r, e)
	}
}

func TestUpgradeRollback_AC_098_1_E1(t *testing.T) {
	t.Parallel()
	for _, auto := range []bool{false, true} {
		root := t.TempDir()
		upgradeGit(t, root, "init", "-q", "-b", "main")
		if _, e := Init(root, scaffold.InitOptions{Languages: []string{"go"}, Agents: []string{"claudecode"}, CI: "github", CIVersion: "0.22.0"}); e != nil {
			t.Fatal(e)
		}
		if e := lock.New().Write(filepath.Join(root, lock.File)); e != nil {
			t.Fatal(e)
		}
		var want [2][32]byte
		later := func(root string) error {
			if e := lock.UpdateApproval(root, "later", func(l *lock.Lock) (bool, error) {
				l.Units["T-777"] = lock.UnitApproval{By: "later", Text: "preserved"}
				return true, nil
			}); e != nil {
				t.Fatal(e)
			}
			want = pair(t, root)
			return errors.New("post-check")
		}
		if auto {
			upgradePostCheckHook = later
		}
		res, e := Upgrade(root, UpgradeOptions{Version: "0.23.0", AllowDirty: true})
		upgradePostCheckHook = nil
		if !auto {
			if e != nil || !res.Applied {
				t.Fatal(res, e)
			}
			_ = later(root)
			_, e = RollbackUpgrade(root, "")
		}
		if e == nil || !strings.Contains(e.Error(), "冲突") || !lock.Exists(filepath.Join(root, res.BackupDir, "receipt.json")) {
			t.Errorf("rollback %t: %v", auto, e)
		}
		if !lock.Exists(filepath.Join(root, lock.TextStoreFile)) || pair(t, root) != want {
			t.Errorf("lost approval %t", auto)
		}
	}
}

func TestMaintenanceRecovery_AC_098_1_B1(t *testing.T) {
	t.Parallel()
	transactionCases(t, "failure|interrupted|completed|foreign|corrupt|markfail")
	root := interruptedApproval(t)
	for range 2 {
		if e := recoverForWrite(root); e != nil {
			t.Fatal(e)
		}
		v, e := lock.ReadApprovalView(root, true)
		if e != nil || v.Current.Units["A"].Text != "before" {
			t.Fatal("recovery", e)
		}
	}
}
