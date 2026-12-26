package lock

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type versions struct{ Before, After [2]string }

func pairVersion(p approvalPair) [2]string {
	var out [2]string
	for i := range out {
		out[i] = fingerprint(p[i])
	}
	return out
}
func RecordUpgrade(root, backup string, next *Lock) error {
	saved, e := readApprovalPair(filepath.Join(backup, "files"))
	if e != nil {
		return e
	}
	now, e := readApprovalPair(root)
	if e != nil {
		return e
	}
	before := pairVersion(saved)
	if saved[1] == nil || before != pairVersion(now) {
		return fmt.Errorf("升级迁移复核冲突，请保留 %s 并重新预检", backup)
	}
	work, e := os.MkdirTemp(backup, "version-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(work)
	if e = next.WriteV3(filepath.Join(work, File), filepath.Join(work, TextStoreFile), nil); e != nil {
		return e
	}
	future, e := readApprovalPair(work)
	if e != nil {
		return e
	}
	encoded, e := json.Marshal(versions{before, pairVersion(future)})
	if e != nil {
		return e
	}
	return os.WriteFile(filepath.Join(backup, "approval.json"), encoded, 0600)
}
func RestoreUpgrade(root, backup string) error {
	const label = "upgrade rollback"
	return withApprovalLock(root, label, func(dir string) error {
		if e := recoverApproval(root, dir); e != nil {
			return e
		}
		now, e := readApprovalPair(root)
		if e != nil {
			return e
		}
		saved, e := readApprovalPair(filepath.Join(backup, "files"))
		if e != nil {
			return e
		}
		expected := versions{pairVersion(saved), pairVersion(now)}
		if expected.Before == expected.After {
			return nil
		}
		var checked versions
		raw, e := os.ReadFile(filepath.Join(backup, "approval.json"))
		if e != nil || saved[1] == nil || json.Unmarshal(raw, &checked) != nil || expected != checked {
			return fmt.Errorf("升级回滚复核冲突：批准文件或备份已变化，请核对 %s 后重试", backup)
		}
		return publishApproval(root, dir, label, nil, now, 0, map[string][]byte{TextStoreFile: saved[0], File: saved[1]}, os.Rename)
	})
}
