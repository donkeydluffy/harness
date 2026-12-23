package lock

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// 备份和前后摘要一起持久化。恢复仅接受由版本号推导的固定路径。
type approvalJournal struct {
	Batch   string
	Release int
	Files   []approvalFile
}
type approvalFile struct {
	Path, Before, After string
	Backup              []byte
}

var approvalPaths = [2]string{TextStoreFile, File}

func transactionPaths(release int) []string {
	paths := append([]string{}, approvalPaths[:]...)
	if release > 0 {
		for _, kind := range []string{"tasks", "progress"} {
			paths = append(paths, "docs/"+kind+".md", fmt.Sprintf("docs/%s/archive/release-%d.md", kind, release))
		}
	}
	return paths
}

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

// verify 同时检查尚未替换的旧文件和本批已经写入的新文件。
func (j *approvalJournal) verify(root string, replaced int) error {
	for i, f := range j.Files {
		want := f.Before
		if i < replaced {
			want = f.After
		}
		if b, err := oldBytes(filepath.Join(root, f.Path)); err != nil || fingerprint(b) != want {
			return fmt.Errorf("%s 外部改动或不可读，请核对文件后重试", f.Path)
		}
	}
	return nil
}

func publishApproval(root, dir, batch string, l *Lock, original approvalPair, release int, files map[string][]byte, rename func(string, string) error) error {
	next := func(i int) string { return filepath.Join(dir, fmt.Sprintf("next-%d", i)) }
	pending := filepath.Join(dir, "pending")
	paths := transactionPaths(release)
	journal := approvalJournal{Batch: batch, Release: release}
	step := "准备"
	write := func() error {
		rawRestore := l == nil && files[File] != nil
		single := l != nil && l.Version < SlimVersion && len(l.Units) == 0
		if rawRestore {
			if release != 0 {
				return fmt.Errorf("回滚版本无效")
			}
		} else if single {
			if err := l.Write(next(1)); err != nil {
				return err
			}
		} else if err := l.WriteV3(next(1), next(0), nil); err != nil {
			return err
		}
		for i, path := range paths {
			f := approvalFile{Path: path, Backup: original[i], Before: fingerprint(original[i])}
			switch {
			case i == 0 && single:
				f.After = f.Before
			case i < 2 && !rawRestore:
				b, err := os.ReadFile(next(i))
				if err != nil {
					return err
				}
				f.After = fingerprint(b)
				if f.After == f.Before {
					if err := os.Remove(next(i)); err != nil {
						return err
					}
				}
			default:
				f.After = fingerprint(files[path])
				if f.After != f.Before && f.After != "" {
					if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0755); err != nil {
						return err
					}
					if err := os.WriteFile(next(i), files[path], 0644); err != nil {
						return err
					}
				}
			}
			journal.Files = append(journal.Files, f)
		}
		if err := journal.verify(root, 0); err != nil {
			return err
		}
		raw, _ := json.Marshal(journal)
		if err := os.WriteFile(pending+".tmp", raw, 0600); err != nil {
			return err
		}
		if err := replaceFile(pending+".tmp", pending, rename); err != nil {
			return err
		}
		for i, path := range paths {
			if journal.Files[i].Before == journal.Files[i].After {
				continue
			}
			step = "替换 " + path
			p := filepath.Join(root, path)
			if err := journal.verify(root, i); err != nil {
				return err
			}
			if journal.Files[i].After == "" {
				if err := os.Remove(p); err != nil {
					return err
				}
				if err := syncPath(filepath.Dir(p), true); err != nil {
					return err
				}
			} else if err := replaceFile(next(i), p, rename); err != nil {
				return err
			}
		}
		step = "完成标记"
		if err := journal.verify(root, len(paths)); err != nil {
			return err
		}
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

// 单文件兼容入口只读。未决事务交还合法写入者处理。
func readApprovalFile(root, path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	for _, name := range []string{"pending", "committed"} {
		if _, e := os.Lstat(filepath.Join(root, approvalDir, name)); !noTransactionPath(e) {
			return nil, ErrApprovalBusy
		}
	}
	return b, err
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
