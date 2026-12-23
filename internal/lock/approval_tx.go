package lock

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// 备份和前后摘要一起持久化。恢复只接受固定的两条路径。
type approvalJournal struct {
	Batch string
	Files [2]struct {
		Path, Before, After string
		Backup              []byte
	}
}

var approvalPaths = [2]string{TextStoreFile, File}

func fingerprint(data []byte) string {
	if data == nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func oldBytes(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return b, err
}

func syncPath(p string, dir bool) error {
	flags := os.O_RDWR
	if dir {
		if runtime.GOOS == "windows" {
			return nil
		}
		flags = os.O_RDONLY
	}
	f, err := os.OpenFile(p, flags, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

func replaceFile(from, to string, rename func(string, string) error) error {
	if err := syncPath(from, false); err != nil {
		return err
	}
	if err := rename(from, to); err != nil {
		return err
	}
	return syncPath(filepath.Dir(to), true)
}

func publishApproval(root, dir, batch string, l *Lock, rename func(string, string) error) error {
	next := func(i int) string { return filepath.Join(dir, fmt.Sprintf("next-%d", i)) }
	pending := filepath.Join(dir, "pending")
	journal := approvalJournal{Batch: batch}
	step := "准备"
	write := func() error {
		if err := l.WriteV3(next(1), next(0), nil); err != nil {
			return err
		}
		for i, path := range approvalPaths {
			f := &journal.Files[i]
			f.Path = path
			data, err := oldBytes(filepath.Join(root, path))
			if err != nil {
				return err
			}
			f.Backup, f.Before = data, fingerprint(data)
			b, err := os.ReadFile(next(i))
			if err != nil {
				return err
			}
			f.After = fingerprint(b)
		}
		raw, _ := json.Marshal(journal)
		if err := os.WriteFile(pending+".tmp", raw, 0600); err != nil {
			return err
		}
		if err := replaceFile(pending+".tmp", pending, rename); err != nil {
			return err
		}
		for i, path := range approvalPaths {
			step = "替换 " + path
			p := filepath.Join(root, path)
			if b, err := oldBytes(p); err != nil || fingerprint(b) != journal.Files[i].Before {
				return fmt.Errorf("%s 外部改动或不可读", path)
			}
			if err := replaceFile(next(i), p, rename); err != nil {
				return err
			}
		}
		step = "完成标记"
		return replaceFile(pending, filepath.Join(dir, "committed"), rename)
	}
	err := write()
	if recovery := recoverApproval(root, dir); recovery != nil {
		return fmt.Errorf("批准批次 %s %s（%v），恢复失败：%w", batch, step, err, recovery)
	}
	if err != nil {
		return fmt.Errorf("批准批次 %s %s 失败，恢复完成：%w", batch, step, err)
	}
	return nil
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
		var j approvalJournal
		if err := json.Unmarshal(raw, &j); err != nil {
			return fmt.Errorf("批准恢复记录 %s 损坏：%w", path, err)
		}
		var restore []int
		for i, f := range j.Files {
			if f.Path != approvalPaths[i] || f.After == "" || fingerprint(f.Backup) != f.Before {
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
				if err := os.Remove(target); err != nil {
					return err
				}
				if err := syncPath(filepath.Dir(target), true); err != nil {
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
		if err := os.Remove(path); err != nil {
			return err
		}
		return syncPath(dir, true)
	}
	return nil
}

// 有事务记录时等待写入方完成，或在其异常退出后接管恢复。
func readApprovalFile(root, path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	for _, name := range []string{"pending", "committed"} {
		if _, e := os.Stat(filepath.Join(root, approvalDir, name)); e == nil {
			if e := withApprovalLock(root, "恢复", func(dir string) error { return recoverApproval(root, dir) }); e != nil {
				return nil, e
			}
			return os.ReadFile(path)
		}
	}
	return b, err
}
