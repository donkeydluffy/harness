package lock

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// ManifestFile 是受门禁保护的项目升级清单路径（相对项目根，IF-088，ADR-054）。
	ManifestFile = ".harness/manifest.json"
	// ManifestSchemaVersion 是当前二进制支持的最高升级清单结构版本。
	ManifestSchemaVersion = 1
)

// ManagedFile 记录单个托管资产的所有权层级、LF 规范化内容哈希与可选的已拥有 hook 键（IF-088，ADR-054、ADR-055）。
type ManagedFile struct {
	Tier       string   `json:"tier"`
	SHA256     string   `json:"sha256"`
	OwnedHooks []string `json:"ownedHooks,omitempty"`
}

// Manifest 是入库追踪并受写保护的项目升级清单（IF-088，FR-089）。
type Manifest struct {
	SchemaVersion     int                    `json:"schemaVersion"`
	HarnessVersion    string                 `json:"harnessVersion"`
	MinHarnessVersion string                 `json:"minHarnessVersion"`
	Mode              string                 `json:"mode,omitempty"`
	Agents            []string               `json:"agents"`
	CI                string                 `json:"ci,omitempty"`
	LockVersion       int                    `json:"lockVersion"`
	LastUpgradeCommit string                 `json:"lastUpgradeCommit,omitempty"`
	Managed           map[string]ManagedFile `json:"managed"`
}

// HashContent 将 CRLF/CR 统一转换为 LF（保留原有行尾空白与空行结构）后返回 "sha256:<hex>"（IF-088，AC-089-1/B1）。
func HashContent(b []byte) string {
	norm := bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	norm = bytes.ReplaceAll(norm, []byte("\r"), []byte("\n"))
	sum := sha256.Sum256(norm)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// ReadManifest 读取升级清单；文件不存在时返回 nil, nil；JSON 非法时返回非 nil error（IF-088）。
//
// harness:IF-088
func ReadManifest(path string) (*Manifest, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		if fi, serr := os.Stat(filepath.Dir(path)); serr == nil && !fi.IsDir() {
			return nil, nil
		}
		return nil, fmt.Errorf("读取升级清单 %s：%w", path, err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("解析升级清单 %s：%w", path, err)
	}
	if m.SchemaVersion == 0 {
		m.SchemaVersion = ManifestSchemaVersion
	}
	if m.Agents == nil {
		m.Agents = []string{}
	}
	if m.Managed == nil {
		m.Managed = map[string]ManagedFile{}
	}
	return &m, nil
}

// WriteManifest 将清单按键排序确定性写入 path（2 空格缩进、末尾换行），保证两次写出逐字节一致（IF-088，NFR-001）。
func (m *Manifest) WriteManifest(path string) error {
	if m == nil {
		return errors.New("升级清单对象为空")
	}
	ver := m.SchemaVersion
	if ver == 0 {
		ver = ManifestSchemaVersion
	}
	agents := dedupSortedStrings(m.Agents)
	managed := make(map[string]ManagedFile, len(m.Managed))
	for p, entry := range m.Managed {
		normPath := filepath.ToSlash(strings.TrimSpace(p))
		if normPath == "" {
			continue
		}
		tier := strings.TrimSpace(entry.Tier)
		if tier == "" {
			tier = "managed"
		}
		owned := dedupSortedStrings(entry.OwnedHooks)
		if len(owned) == 0 {
			owned = nil
		}
		managed[normPath] = ManagedFile{
			Tier:       tier,
			SHA256:     strings.TrimSpace(entry.SHA256),
			OwnedHooks: owned,
		}
	}
	payload := Manifest{
		SchemaVersion:     ver,
		HarnessVersion:    strings.TrimSpace(m.HarnessVersion),
		MinHarnessVersion: strings.TrimSpace(m.MinHarnessVersion),
		Mode:              strings.TrimSpace(m.Mode),
		Agents:            agents,
		CI:                strings.TrimSpace(m.CI),
		LockVersion:       m.LockVersion,
		LastUpgradeCommit: strings.TrimSpace(m.LastUpgradeCommit),
		Managed:           managed,
	}
	raw, err := marshalSorted(payload)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

func dedupSortedStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
