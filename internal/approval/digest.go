package approval

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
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

// HydratePending 对比原始元数据与只读视图，禁止把不同版本的正文用于确认。
func HydratePending(s *workspace.Snapshot, pending []Pending) ([]Pending, bool, error) {
	if s == nil || s.Lock == nil || s.Lock.Version < lock.SlimVersion || len(pending) == 0 {
		return pending, false, nil
	}
	current := s.Lock
	if !s.ApprovalTextsLoaded {
		view, err := lock.ReadApprovalView(s.Root, true)
		if err != nil {
			return nil, false, err
		}
		current = view.Current
		if current.Version != s.Lock.Version || len(current.Units) != len(s.Lock.Units) {
			return nil, false, lock.ErrApprovalBusy
		}
		for id, u := range current.Units {
			u.Text = ""
			if prev, ok := s.Lock.Units[id]; !ok || !reflect.DeepEqual(prev, u) {
				return nil, false, lock.ErrApprovalBusy
			}
		}
	}
	out := append([]Pending(nil), pending...)
	degraded := false
	for i, p := range out {
		if rec, ok := current.Units[p.Unit.ID]; ok && rec.Hash != "" {
			if rec.Text != "" && lock.Hash(rec.Text) != rec.Hash {
				return nil, false, lock.ErrApprovalBusy
			}
			out[i].Before = rec.Text
			out[i].TextMissing = rec.Text == "" && rec.Hash != lock.Hash("")
			degraded = degraded || out[i].TextMissing
		}
	}
	return out, degraded, nil
}
