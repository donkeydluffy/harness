package lock

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

const approvalDir = ".harness/session/approval"

type approvalPair [][]byte

var approvalPaths = [2]string{TextStoreFile, File}
var markers = []string{"pending", "committed"}

func oldBytes(path string) ([]byte, error) {
	raw, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return nil, nil
	}
	return raw, e
}
func readApprovalPair(root string) (approvalPair, error) {
	data := make(approvalPair, 2)
	for i, key := range approvalPaths {
		raw, e := oldBytes(filepath.Join(root, key))
		if e != nil {
			return data, e
		}
		data[i] = raw
	}
	return data, nil
}

func batchError(batch, step string, e error) error {
	return fmt.Errorf("批准批次 %s %s：%w", batch, step, e)
}
func withApprovalLock(root, batch string, fn func(string) error) error {
	if _, e := os.Stat(root); e != nil {
		return e
	}
	folder := filepath.Join(root, approvalDir)
	if e := os.MkdirAll(folder, 0700); e != nil {
		return batchError(batch, "创建事务目录", e)
	}
	handle, e := os.OpenFile(filepath.Join(folder, "writer.lock"), os.O_RDWR|os.O_CREATE, 0600)
	if e != nil {
		return batchError(batch, "打开写锁", e)
	}
	defer handle.Close()
	if e = acquire(handle, true); e != nil {
		return batchError(batch, "获取写锁", e)
	}
	return fn(folder)
}
func WithSnapshotGuard(root string, action func() error) error {
	return withApprovalLock(root, "命令快照", func(dir string) error {
		if marker(dir, os.IsNotExist) != "" {
			return ErrApprovalBusy
		}
		return action()
	})
}

// harness:IF-098
func UpdateApproval(root, batch string, update func(current *Lock) (changed bool, err error)) error {
	return UpdateArchive(root, batch, 0, func(v *Lock, _ map[string][]byte) (bool, error) { return update(v) })
}
func UpdateArchive(root, batch string, release int, update func(*Lock, map[string][]byte) (bool, error)) error {
	return withApprovalLock(root, batch, func(dir string) error {
		if e := recoverApproval(root, dir); e != nil {
			return batchError(batch, "恢复失败", e)
		}
		initial, e := readApprovalPair(root)
		if e != nil {
			return batchError(batch, "读取基线", e)
		}
		state, e := parseMain(filepath.Join(root, File), initial[1])
		if e != nil {
			return batchError(batch, "重载主锁", e)
		}
		if state.Version >= SlimVersion {
			store, e := parseStore(filepath.Join(root, TextStoreFile), initial[0])
			if e != nil {
				return batchError(batch, "重载正文", e)
			}
			state.attach(store)
		}
		values := make(map[string][]byte)
		for _, key := range transactionPaths(release)[2:] {
			before, e := oldBytes(filepath.Join(root, key))
			if e != nil {
				return e
			}
			values[key] = bytes.Clone(before)
			initial = append(initial, before)
		}
		dirty, e := update(state, values)
		if !dirty || e != nil {
			return e
		}
		return publishApproval(root, dir, batch, state, initial, release, values, os.Rename)
	})
}
