package lock

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

const approvalDir = ".harness/session/approval"

// withApprovalLock 不删除锁文件，保证后来的进程与已排队的进程锁定同一个文件。
func withApprovalLock(root, batch string, fn func(string) error) error {
	if _, err := os.Stat(root); err != nil {
		return err
	}
	dir := filepath.Join(root, approvalDir)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("批准批次 %s 创建事务目录：%w", batch, err)
	}
	f, err := os.OpenFile(filepath.Join(dir, "writer.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return fmt.Errorf("批准批次 %s 打开写锁：%w", batch, err)
	}
	defer f.Close()
	if err := acquire(f, true); err != nil {
		return fmt.Errorf("批准批次 %s 获取写锁：%w", batch, err)
	}
	return fn(dir)
}

// UpdateApproval 在独占写锁内读取最新批准记录。回调只处理内存状态，不进行人工交互。
//
// harness:IF-098
func UpdateApproval(root, batch string, update func(current *Lock) (changed bool, err error)) error {
	return UpdateArchive(root, batch, 0, func(l *Lock, _ map[string][]byte) (bool, error) { return update(l) })
}

// UpdateArchive 将指定版本的任务与进度文件纳入同一个可恢复事务。版本为零时只处理批准文件。
func UpdateArchive(root, batch string, release int, update func(*Lock, map[string][]byte) (bool, error)) error {
	return withApprovalLock(root, batch, func(dir string) error {
		if err := recoverApproval(root, dir); err != nil {
			return fmt.Errorf("批准批次 %s 恢复失败：%w", batch, err)
		}
		path, textPath := filepath.Join(root, File), filepath.Join(root, TextStoreFile)
		original, err := readApprovalPair(root)
		if err != nil {
			return fmt.Errorf("批准批次 %s 读取基线：%w", batch, err)
		}
		current, err := parseMain(path, original[1])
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
		files := map[string][]byte{}
		for _, name := range transactionPaths(release)[2:] {
			b, e := oldBytes(filepath.Join(root, name))
			if e != nil {
				return e
			}
			original = append(original, b)
			files[name] = bytes.Clone(b)
		}
		changed, err := update(current, files)
		if err != nil || !changed {
			return err
		}
		return publishApproval(root, dir, batch, current, original, release, files, os.Rename)
	})
}

// WithSnapshotGuard 将一次登记或恢复与批准发布串行化，不接管未决事务。
func WithSnapshotGuard(root string, action func() error) error {
	return withApprovalLock(root, "命令快照", func(dir string) error {
		for _, name := range []string{"pending", "committed"} {
			if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
				return ErrApprovalBusy
			}
		}
		return action()
	})
}
