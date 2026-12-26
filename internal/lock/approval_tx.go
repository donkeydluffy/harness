package lock

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

var approvalPaths = [2]string{TextStoreFile, File}

func oldBytes(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return b, err
}

// approvalPair 的顺序与 approvalPaths 及日志一致。nil 表示缺失，空文件仍有摘要。
type approvalPair [][]byte

func readApprovalPair(root string) (approvalPair, error) {
	pair := make(approvalPair, 2)
	for i, path := range approvalPaths {
		b, err := oldBytes(filepath.Join(root, path))
		if err != nil {
			return pair, err
		}
		pair[i] = b
	}
	return pair, nil
}

// 先验证全部文件和备份，再恢复。只有已知的本批新版本可以回滚。
func recoverApproval(root, dir string) error {
	for _, name := range []string{"pending", "committed"} {
		path := filepath.Join(dir, name)
		raw, err := oldBytes(path)
		if err != nil {
			return err
		}
		if raw == nil {
			continue
		}
		var j journal
		if err := json.Unmarshal(raw, &j); err != nil {
			return fmt.Errorf("批准恢复记录 %s 损坏：%w", path, err)
		}
		paths := transactionPaths(j.Release)
		if len(j.Files) != len(paths) {
			return fmt.Errorf("批次 %s 恢复记录不完整，保留 %s", j.Batch, path)
		}
		var restore []int
		for i, f := range j.Files {
			if f.Path != paths[i] || (f.After == "" && (i == 1 || i > 1 && f.Before != "")) || fingerprint(f.Backup) != f.Before {
				return fmt.Errorf("批次 %s 恢复失败，备份损坏，保留 %s", j.Batch, path)
			}
			b, err := oldBytes(filepath.Join(root, f.Path))
			if err != nil {
				return err
			}
			current := fingerprint(b)
			if name == "pending" && current == f.Before {
				continue
			}
			if current != f.After {
				return fmt.Errorf("批次 %s 恢复冲突，%s 外部改动，保留 %s", j.Batch, f.Path, path)
			}
			if name == "pending" {
				restore = append(restore, i)
			}
		}
		for _, i := range restore {
			f := j.Files[i]
			target := filepath.Join(root, f.Path)
			if f.Before == "" {
				if err := remove(target); err != nil {
					return err
				}
			} else {
				tmp := filepath.Join(dir, "restore")
				if err := os.WriteFile(tmp, f.Backup, 0644); err != nil {
					return err
				}
				if err := replaceFile(tmp, target, os.Rename); err != nil {
					return err
				}
			}
		}
		return remove(path)
	}
	return nil
}

// 迁移前后的版本指纹只由持锁的写入者生成。旧版主锁和可能不存在的正文均按原字节恢复。
type upgradePair struct {
	Before, After [2]string
}

func pairVersion(p approvalPair) [2]string { return [2]string{fingerprint(p[0]), fingerprint(p[1])} }

// RecordUpgrade 在 UpdateApproval 回调中核对旧备份，并记录本次即将发布的确定性编码。
func RecordUpgrade(root, backup string, next *Lock) error {
	old, err := readApprovalPair(filepath.Join(backup, "files"))
	if err != nil {
		return err
	}
	cur, err := readApprovalPair(root)
	if err != nil {
		return err
	}
	if old[1] == nil || pairVersion(old) != pairVersion(cur) {
		return fmt.Errorf("升级迁移复核冲突，请保留 %s 并重新预检", backup)
	}
	dir, err := os.MkdirTemp(backup, "version-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := next.WriteV3(filepath.Join(dir, File), filepath.Join(dir, TextStoreFile), nil); err != nil {
		return err
	}
	after, err := readApprovalPair(dir)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(upgradePair{pairVersion(old), pairVersion(after)})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(backup, "approval.json"), raw, 0600)
}

// RestoreUpgrade 仅允许本次迁移的结果回退，已恢复时幂等返回。
func RestoreUpgrade(root, backup string) error {
	return withApprovalLock(root, "upgrade rollback", func(dir string) error {
		if e := recoverApproval(root, dir); e != nil {
			return e
		}
		cur, e := readApprovalPair(root)
		if e != nil {
			return e
		}
		old, e := readApprovalPair(filepath.Join(backup, "files"))
		if e != nil {
			return e
		}
		if pairVersion(old) == pairVersion(cur) {
			return nil
		}
		var rec upgradePair
		b, e := os.ReadFile(filepath.Join(backup, "approval.json"))
		if e != nil || json.Unmarshal(b, &rec) != nil || old[1] == nil || pairVersion(old) != rec.Before || pairVersion(cur) != rec.After {
			return fmt.Errorf("升级回滚复核冲突：批准文件或备份已变化，请核对 %s 后重试", backup)
		}
		files := map[string][]byte{File: old[1], TextStoreFile: old[0]}
		return publishApproval(root, dir, "upgrade rollback", nil, cur, 0, files, os.Rename)
	})
}
