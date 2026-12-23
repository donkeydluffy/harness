// Package app 是用例编排层：check、trace、lock、approve、门禁、init（MOD-02）。
package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/rules/builtin"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/scaffold"
)

var registerOnce sync.Once

// registerRules 把内置规则注册到引擎，进程内只执行一次。
// RegisterRules 把内置规则注册到 engine（只注册一次），供不经 Check 运行规则的调用方使用，如 cli 在统计前注册（ADR-024）。
func RegisterRules() { registerRules() }

func registerRules() {
	registerOnce.Do(func() {
		for _, r := range builtin.Rules() {
			engine.Register(r)
		}
		engine.Register(scaffold.Rule())
	})
}

const upgradeBackupsDir = ".harness/backups"

type backupReceipt struct {
	Timestamp    string   `json:"timestamp"`
	BackupFiles  []string `json:"backupFiles"`
	CreatedFiles []string `json:"createdFiles"`
}

func createBackup(root string, paths []string) (string, string, error) {
	ts := time.Now().UTC().Format("20060102T150405.000000000Z")
	backupDir := filepath.Join(root, filepath.FromSlash(upgradeBackupsDir), ts)
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return "", "", err
	}
	rec := backupReceipt{Timestamp: ts}
	for _, rel := range paths {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		raw, err := os.ReadFile(abs)
		if errors.Is(err, fs.ErrNotExist) {
			rec.CreatedFiles = append(rec.CreatedFiles, rel)
			continue
		}
		if err != nil {
			return "", "", err
		}
		mode := filePermOr(abs, 0o644)
		if err := writeFileAtomic(filepath.Join(backupDir, "files", filepath.FromSlash(rel)), raw, mode); err != nil {
			return "", "", err
		}
		rec.BackupFiles = append(rec.BackupFiles, rel)
	}
	rawRec, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return "", "", err
	}
	return ts, backupDir, os.WriteFile(filepath.Join(backupDir, "receipt.json"), append(rawRec, '\n'), 0o644)
}

func restoreBackupDir(root, backupDir string) error {
	raw, err := os.ReadFile(filepath.Join(backupDir, "receipt.json"))
	if err != nil {
		return fmt.Errorf("读取回滚回执失败：%w", err)
	}
	var rec backupReceipt
	if err := json.Unmarshal(raw, &rec); err != nil {
		return fmt.Errorf("解析回滚回执失败：%w", err)
	}
	approvalPath := func(p string) bool { return p == lock.File || p == lock.TextStoreFile }
	hasApproval := false
	for _, rel := range append(rec.BackupFiles, rec.CreatedFiles...) {
		if !filepath.IsLocal(rel) || filepath.ToSlash(filepath.Clean(rel)) != rel {
			return fmt.Errorf("回滚路径无效 %q", rel)
		}
		if approvalPath(rel) {
			hasApproval = true
		}
	}
	if hasApproval {
		if err := lock.RestoreUpgrade(root, backupDir); err != nil {
			return err
		}
	}
	for _, rel := range rec.CreatedFiles {
		if approvalPath(rel) {
			continue
		}
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(rel))); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for _, rel := range rec.BackupFiles {
		if approvalPath(rel) {
			continue
		}
		src := filepath.Join(backupDir, "files", filepath.FromSlash(rel))
		content, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		if err := writeFileAtomic(filepath.Join(root, filepath.FromSlash(rel)), content, filePermOr(src, 0o644)); err != nil {
			return err
		}
	}
	return nil
}

func filePermOr(path string, def fs.FileMode) fs.FileMode {
	if fi, err := os.Stat(path); err == nil {
		return fi.Mode().Perm()
	}
	return def
}

func writeFileAtomic(abs string, content []byte, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(abs), ".harness-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	_, wErr := tmp.Write(content)
	if err := errors.Join(wErr, tmp.Close()); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Chmod(tmpPath, mode); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, abs); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
}

var upgradeRequiredIgnores = []string{"snap/", "session/", "events*.jsonl", "preview/", "backups/", ".gitignore"}

func missingGitignoreLines(path string) []string {
	raw, _ := os.ReadFile(path)
	have := map[string]bool{}
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		have[strings.TrimSpace(line)] = true
	}
	var missing []string
	for _, req := range upgradeRequiredIgnores {
		if !have[req] {
			missing = append(missing, req)
		}
	}
	return missing
}

func syncHarnessGitignore(root string) error {
	p := filepath.Join(root, ".harness", ".gitignore")
	raw, err := os.ReadFile(p)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	missing := missingGitignoreLines(p)
	if len(missing) == 0 {
		return nil
	}
	var buf bytes.Buffer
	buf.Write(raw)
	if buf.Len() > 0 && buf.Bytes()[buf.Len()-1] != '\n' {
		buf.WriteByte('\n')
	}
	for _, line := range missing {
		buf.WriteString(line + "\n")
	}
	return writeFileAtomic(p, buf.Bytes(), 0o644)
}
