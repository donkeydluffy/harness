package app

import (
	"github.com/donkeydluffy/harness/internal/lock"
	"testing"
)

func TestAuditRecovery_IF_049(t *testing.T) {
	root := interruptedApproval(t)
	if _, e := AuditDeps(root, nil); e != nil {
		t.Fatal(e)
	}
	v, e := lock.ReadApprovalView(root, true)
	if e != nil || v.Current.Units["A"].Text != "before" {
		t.Fatal(e)
	}
}
