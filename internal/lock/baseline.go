package lock

import (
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

// BaselineFile 是老工程渐进式迁移的受保护违规基线文件路径（相对项目根，IF-081，ADR-049）。
const BaselineFile = ".harness/baseline.json"

// BaselineVersion 是违规基线文件格式版本。
const BaselineVersion = 1

// ContractLock 记录单个上游仓库别名在本地锁文件中锁定的离线契约快照（IF-006，AC-081-2）。
type ContractLock struct {
	Repo       string            `json:"repo"`
	Commit     string            `json:"commit"`
	Interfaces map[string]string `json:"interfaces,omitempty"` // IF-n -> 规范化签名
	Events     map[string]string `json:"events,omitempty"`     // EVT-n -> 规范化 Payload 签名
}

// BaselineEntry 是违规基线中的一条已冻结存量违规记录（IF-081）。
type BaselineEntry struct {
	Rule        string `json:"rule"`
	File        string `json:"file"`
	Message     string `json:"message"`
	Fingerprint string `json:"fingerprint"`
}

// Baseline 是受门禁保护、只减不增的违规基线（IF-081，FR-079）。
type Baseline struct {
	Version int             `json:"version"`
	Entries []BaselineEntry `json:"entries"`
}

var allowlistedBaselineRules = []string{
	"lint.01",
	"deps.03",
	"deps.04",
	"deps.05",
	"deps.06",
	"supp.01",
	"ui.01",
	"ui.02",
	"ui.03",
	"unit.03",
}

// AllowlistedBaselineRules 返回允许冻结进违规基线的 10 条存量噪音规则集合（IF-081，AC-079-1）。
func AllowlistedBaselineRules() map[string]bool {
	out := make(map[string]bool, len(allowlistedBaselineRules))
	for _, id := range allowlistedBaselineRules {
		out[id] = true
	}
	return out
}

// Fingerprint 对违规的规则编号、规范化路径与归一化消息计算确定性 SHA-256 指纹（IF-081）。
func Fingerprint(rule, file, message string) string {
	normFile := filepath.ToSlash(strings.TrimSpace(file))
	normMsg := Normalize(message)
	sum := sha256.Sum256([]byte(strings.TrimSpace(rule) + "\n" + normFile + "\n" + normMsg))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// ReadBaseline 读取违规基线文件；文件不存在时返回 nil, nil；格式非法时返回错误（IF-081）。
//
// harness:IF-081
func ReadBaseline(path string) (*Baseline, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		if fi, serr := os.Stat(filepath.Dir(path)); serr == nil && !fi.IsDir() {
			return nil, nil
		}
		return nil, fmt.Errorf("读取违规基线 %s：%w", path, err)
	}
	return ParseBaseline(raw)
}

// ParseBaseline 从 JSON 字节解析违规基线，供 git 历史版本对比复用。
func ParseBaseline(raw []byte) (*Baseline, error) {
	var b Baseline
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("解析违规基线：%w", err)
	}
	if b.Version == 0 {
		b.Version = BaselineVersion
	}
	if b.Entries == nil {
		b.Entries = []BaselineEntry{}
	}
	for i := range b.Entries {
		b.Entries[i].File = filepath.ToSlash(strings.TrimSpace(b.Entries[i].File))
		if b.Entries[i].Fingerprint == "" {
			b.Entries[i].Fingerprint = Fingerprint(b.Entries[i].Rule, b.Entries[i].File, b.Entries[i].Message)
		}
	}
	return &b, nil
}

// WriteBaseline 按规则、文件、指纹确定性排序并去重后写入违规基线文件（IF-081，NFR-001）。
func (b *Baseline) WriteBaseline(path string) error {
	if b == nil {
		return errors.New("违规基线对象为空")
	}
	ver := b.Version
	if ver == 0 {
		ver = BaselineVersion
	}
	seen := make(map[string]bool, len(b.Entries))
	entries := make([]BaselineEntry, 0, len(b.Entries))
	for _, e := range b.Entries {
		e.Rule = strings.TrimSpace(e.Rule)
		e.File = filepath.ToSlash(strings.TrimSpace(e.File))
		e.Message = Normalize(e.Message)
		if e.Fingerprint == "" {
			e.Fingerprint = Fingerprint(e.Rule, e.File, e.Message)
		}
		key := e.Rule + "\x00" + e.Fingerprint
		if seen[key] {
			continue
		}
		seen[key] = true
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Rule != entries[j].Rule {
			return entries[i].Rule < entries[j].Rule
		}
		if entries[i].File != entries[j].File {
			return entries[i].File < entries[j].File
		}
		return entries[i].Fingerprint < entries[j].Fingerprint
	})
	payload := Baseline{Version: ver, Entries: entries}
	raw, err := marshalSorted(payload)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}
