package app

import (
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lock"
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
	transactionCases(t, "interrupted|completed|foreign|corrupt")
}
