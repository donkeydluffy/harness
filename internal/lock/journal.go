package lock

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
)

type change struct {
	Path, Before, After string
	Backup              []byte
}
type journal struct {
	Batch   string
	Release int
	Files   []change
}

func transactionPaths(release int) []string {
	result := []string{TextStoreFile, File}
	if release > 0 {
		for _, kind := range []string{"tasks", "progress"} {
			prefix := "docs/" + kind
			result = append(result, prefix+".md", prefix+"/archive/release-"+strconv.Itoa(release)+".md")
		}
	}
	return result
}
func fingerprint(data []byte) string {
	if data != nil {
		return fmt.Sprintf("%x", sha256.Sum256(data))
	}
	return ""
}
func flush(path string, directory bool) error {
	mode := os.O_RDWR
	if directory {
		if runtime.GOOS == "windows" {
			return nil
		}
		mode = os.O_RDONLY
	}
	handle, e := os.OpenFile(path, mode, 0)
	if e != nil {
		return e
	}
	defer handle.Close()
	return handle.Sync()
}
func replaceFile(from, to string, rename func(string, string) error) error {
	if e := flush(from, false); e != nil {
		return e
	}
	if e := rename(from, to); e != nil {
		return e
	}
	return flush(filepath.Dir(to), true)
}
func remove(path string) error {
	if e := os.Remove(path); e != nil {
		return e
	}
	return flush(filepath.Dir(path), true)
}
func (j journal) validate(root string, count int) error {
	for n, row := range j.Files {
		raw, e := oldBytes(filepath.Join(root, row.Path))
		expected := row.Before
		if n < count {
			expected = row.After
		}
		if e != nil || expected != fingerprint(raw) {
			return fmt.Errorf("%s 外部改动或不可读，请核对文件后重试", row.Path)
		}
	}
	return nil
}
func nextPath(dir string, i int) string { return filepath.Join(dir, "next-"+strconv.Itoa(i)) }

func (j *journal) stagePair(dir string, state *Lock, old approvalPair) error {
	main := nextPath(dir, 1)
	first := 0
	if state != nil && state.Version < SlimVersion && len(state.Units) == 0 {
		if err := state.Write(main); err != nil {
			return err
		}
		first = 1
	} else if err := state.WriteV3(main, nextPath(dir, 0), nil); err != nil {
		return err
	}
	for i, name := range approvalPaths {
		before := fingerprint(old[i])
		after := before
		if i >= first {
			path := nextPath(dir, i)
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			after = fingerprint(data)
			if after == before {
				if err := os.Remove(path); err != nil {
					return err
				}
			}
		}
		j.Files = append(j.Files, change{name, before, after, old[i]})
	}
	return nil
}

func (j *journal) prepare(root, dir string, state *Lock, old approvalPair, files map[string][]byte) error {
	if state != nil || files[File] == nil {
		if err := j.stagePair(dir, state, old); err != nil {
			return err
		}
	} else if j.Release != 0 {
		return fmt.Errorf("回滚版本无效")
	}
	paths := transactionPaths(j.Release)
	for _, name := range paths[len(j.Files):] {
		i := len(j.Files)
		desired := files[name]
		row := change{name, fingerprint(old[i]), fingerprint(desired), old[i]}
		j.Files = append(j.Files, row)
		if desired == nil || row.Before == row.After {
			continue
		}
		if e := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0755); e != nil {
			return e
		}
		if e := os.WriteFile(nextPath(dir, i), desired, 0644); e != nil {
			return e
		}
	}
	if e := j.validate(root, 0); e != nil {
		return e
	}
	encoded, e := json.Marshal(j)
	if e != nil {
		return e
	}
	return os.WriteFile(filepath.Join(dir, "pending.tmp"), encoded, 0600)
}
func publishApproval(root, dir, batch string, l *Lock, original approvalPair, release int, files map[string][]byte, rename func(string, string) error) error {
	tx := journal{Batch: batch, Release: release}
	stage := "准备"
	pending := filepath.Join(dir, "pending")
	failure := tx.prepare(root, dir, l, original, files)
	if failure == nil {
		failure = replaceFile(pending+".tmp", pending, rename)
	}
	for i, entry := range tx.Files {
		if failure != nil {
			break
		}
		if entry.Before == entry.After {
			continue
		}
		stage = "替换 " + entry.Path
		if failure = tx.validate(root, i); failure != nil {
			break
		}
		target := filepath.Join(root, entry.Path)
		if entry.After != "" {
			failure = replaceFile(nextPath(dir, i), target, rename)
		} else {
			failure = remove(target)
		}
	}
	if failure == nil {
		stage = "完成标记"
		if failure = tx.validate(root, len(tx.Files)); failure == nil {
			failure = replaceFile(pending, filepath.Join(dir, "committed"), rename)
		}
	}
	if e := recoverApproval(root, dir); e != nil {
		return fmt.Errorf("批准批次 %s %s（%v），恢复失败：%w", batch, stage, failure, e)
	}
	if failure != nil {
		return fmt.Errorf("批准批次 %s %s 失败，恢复完成：%w", batch, stage, failure)
	}
	return nil
}
func recoverApproval(root, dir string) error {
	for _, kind := range markers {
		path := filepath.Join(dir, kind)
		raw, e := oldBytes(path)
		if e != nil {
			return e
		}
		if raw == nil {
			continue
		}
		var tx journal
		if e = json.Unmarshal(raw, &tx); e != nil {
			return fmt.Errorf("批准恢复记录 %s 损坏：%w", path, e)
		}
		expected := transactionPaths(tx.Release)
		if len(expected) != len(tx.Files) {
			return fmt.Errorf("批次 %s 恢复记录不完整，保留 %s", tx.Batch, path)
		}
		var rollback []change
		for i, item := range tx.Files {
			badDelete := item.After == "" && (i == 1 || i >= 2 && item.Before != "")
			if badDelete || item.Path != expected[i] || fingerprint(item.Backup) != item.Before {
				return fmt.Errorf("批次 %s 恢复失败，备份损坏，保留 %s", tx.Batch, path)
			}
			current, e := oldBytes(filepath.Join(root, item.Path))
			if e != nil {
				return e
			}
			have := fingerprint(current)
			if kind == "pending" && have == item.Before {
				continue
			}
			if have != item.After {
				return fmt.Errorf("批次 %s 恢复冲突，%s 外部改动，保留 %s", tx.Batch, item.Path, path)
			}
			if kind == "pending" {
				rollback = append(rollback, item)
			}
		}
		for _, item := range rollback {
			dst := filepath.Join(root, item.Path)
			temp := filepath.Join(dir, "restore")
			if item.Backup == nil {
				e = remove(dst)
			} else if e = os.WriteFile(temp, item.Backup, 0644); e == nil {
				e = replaceFile(temp, dst, os.Rename)
			}
			if e != nil {
				return e
			}
		}
		return remove(path)
	}
	return nil
}
