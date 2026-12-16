package approval

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"sort"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// BatchDigest 对 pending 按单位编号字典序排序，拼接每个单位的 (ID, Hash, 排序后的上游哈希集合)
// 取 SHA-256 摘要的前 8 位小写十六进制；pending 为空时返回空字符串（IF-072，ADR-046）。
//
// harness:IF-072
func BatchDigest(s *workspace.Snapshot, pending []Pending) string {
	if len(pending) == 0 {
		return ""
	}
	unitHash := map[string]string{}
	if s != nil {
		for _, u := range Units(s) {
			unitHash[u.ID] = u.Hash
		}
	}
	sorted := append([]Pending(nil), pending...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Unit.ID < sorted[j].Unit.ID })
	h := sha256.New()
	for _, p := range sorted {
		_, _ = h.Write([]byte(p.Unit.ID))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(p.Unit.Hash))
		_, _ = h.Write([]byte{'\n'})
		ups := append([]string(nil), p.Unit.Upstream...)
		sort.Strings(ups)
		for _, up := range ups {
			_, _ = h.Write([]byte("up:"))
			_, _ = h.Write([]byte(up))
			_, _ = h.Write([]byte{'='})
			_, _ = h.Write([]byte(unitHash[up]))
			_, _ = h.Write([]byte{'\n'})
		}
	}
	return hex.EncodeToString(h.Sum(nil))[:8]
}

// HydratePending 在锁文件为 v3 时按需读取 .harness/approved-texts.json.gz 回填 Pending.Before（ADR-047）。
// 当快照损坏或缺少已批准单位的旧正文时返回 degraded=true 且不失败，保证降级展示而不崩溃（AC-075-2/B1）。
func HydratePending(s *workspace.Snapshot, pending []Pending) ([]Pending, bool) {
	if s == nil || s.Lock == nil || s.Lock.Version < lock.SlimVersion || len(pending) == 0 {
		return pending, false
	}
	texts, err := lock.ReadTexts(filepath.Join(s.Root, filepath.FromSlash(lock.TextStoreFile)))
	if err != nil {
		return pending, true
	}
	out := append([]Pending(nil), pending...)
	degraded := false
	for i := range out {
		id := out[i].Unit.ID
		if out[i].Before != "" {
			continue
		}
		if rec, ok := s.Lock.Units[id]; ok && rec.Hash != "" {
			if txt, found := texts[id]; found {
				out[i].Before = txt
			} else {
				degraded = true
			}
		}
	}
	return out, degraded
}
