package lock

import (
	"fmt"
	"os"
	"path/filepath"
)

const approvalDir = ".harness/session/approval"

// withApprovalLock 不删除锁文件，保证后来的进程与已排队的进程锁定同一个文件。
func withApprovalLock(root, batch string, fn func(string) error) error {
	dir := filepath.Join(root, approvalDir)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("批准批次 %s 创建事务目录：%w", batch, err)
	}
	f, err := os.OpenFile(filepath.Join(dir, "writer.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return fmt.Errorf("批准批次 %s 打开写锁：%w", batch, err)
	}
	defer f.Close()
	if err := lockWriter(f); err != nil {
		return fmt.Errorf("批准批次 %s 获取写锁：%w", batch, err)
	}
	return fn(dir)
}

// UpdateApproval 在独占写锁内读取最新批准记录。回调只处理内存状态，不进行人工交互。
//
// harness:IF-098
func UpdateApproval(root, batch string, update func(current *Lock) (changed bool, err error)) error {
	return withApprovalLock(root, batch, func(dir string) error {
		if err := recoverApproval(root, dir); err != nil {
			return fmt.Errorf("批准批次 %s 恢复失败：%w", batch, err)
		}
		path, textPath := filepath.Join(root, File), filepath.Join(root, TextStoreFile)
		original, err := readApprovalPair(root)
		if err != nil {
			return fmt.Errorf("批准批次 %s 读取基线：%w", batch, err)
		}
		current, err := decodeLock(path, original[1])
		if err != nil {
			return fmt.Errorf("批准批次 %s 重载主锁：%w", batch, err)
		}
		if current.Version >= SlimVersion {
			texts, err := decodeTexts(textPath, original[0])
			if err != nil {
				return fmt.Errorf("批准批次 %s 重载正文：%w", batch, err)
			}
			for id, u := range current.Units {
				u.Text = texts[id]
				current.Units[id] = u
			}
		}
		changed, err := update(current)
		if err != nil || !changed {
			return err
		}
		return publishApproval(root, dir, batch, current, original, os.Rename)
	})
}
