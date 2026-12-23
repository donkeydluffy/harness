package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// SpecManifestFile 是离线规格包目录中的清单文件名（AC-080-2）。
const SpecManifestFile = "spec-manifest.json"

// SpecUnit 是规格包清单中单个已批准产品层单位的记录（IF-083）。
type SpecUnit struct {
	Hash     string            `json:"hash"`
	Text     string            `json:"text,omitempty"`
	By       string            `json:"by"`
	At       time.Time         `json:"at"`
	Upstream map[string]string `json:"upstream,omitempty"`
}

// SpecManifest 是离线规格包清单 spec-manifest.json 的结构（IF-083，AC-080-2）。
type SpecManifest struct {
	Version int                 `json:"version"`
	Source  string              `json:"source"`
	Files   map[string]string   `json:"files"`
	Units   map[string]SpecUnit `json:"units"`
}

// SpecSyncResult 是下游代码仓同步离线规格包的结果或预演计划（IF-083，AC-080-3）。
type SpecSyncResult struct {
	Source        string   `json:"source"`
	DryRun        bool     `json:"dryRun"`
	ChangedFiles  []string `json:"changedFiles"`
	SyncedUnits   []string `json:"syncedUnits"`
	AffectedUnits []string `json:"affectedUnits"`
}

// ExportSpec 校验产品层规则通过且无 Open 待澄清项后，将 PRD/UI 产物与确定性清单 spec-manifest.json 写出至 outDir（IF-083）。
//
// harness:IF-083
func ExportSpec(root, outDir string) (SpecManifest, error) {
	if strings.TrimSpace(outDir) == "" {
		return SpecManifest{}, fmt.Errorf("导出目录不能为空")
	}
	registerRules()
	s, err := maintenanceView(root, false)
	if err != nil {
		return SpecManifest{}, err
	}
	// 1. 校验产品层规则（prd/qual/term/ui）0 违规
	rep := engine.Run(s, selector([]string{"prd", "qual", "term", "ui"}))
	if len(rep.Errors) > 0 {
		return SpecManifest{}, rep.Errors[0]
	}
	if len(rep.Violations) > 0 {
		return SpecManifest{}, &ViolationsError{Report: rep}
	}
	// 2. 校验无 Open 待澄清项
	var openOQs []string
	for _, oq := range s.Project.ByKind["OQ"] {
		if strings.EqualFold(strings.TrimSpace(oq.Fields["Status"]), "Open") {
			openOQs = append(openOQs, oq.ID)
		}
	}
	if len(openOQs) > 0 {
		sort.Strings(openOQs)
		return SpecManifest{}, fmt.Errorf("存在未关闭的待澄清项，拒绝导出规格包：%s", strings.Join(openOQs, ", "))
	}

	// 3. 收集产品层导出文件（不导出任何源码或工程层任务）
	rels := collectProductFiles(root)
	if len(rels) == 0 {
		return SpecManifest{}, fmt.Errorf("未找到可导出的产品产物（至少需要 docs/PRD.md）")
	}
	fileBytes := make(map[string][]byte, len(rels))
	fileHashes := make(map[string]string, len(rels))
	for _, rel := range rels {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return SpecManifest{}, fmt.Errorf("读取 %s：%w", rel, err)
		}
		fileBytes[rel] = b
		fileHashes[rel] = sha256Hex(b)
	}

	// 4. 提取全部有效已批准的产品层单位（含按需解压的正文基线）

	states := approval.Evaluate(s)
	units := map[string]SpecUnit{}
	for id, st := range states {
		if st.State != approval.Approved || !isProductUnit(st.Unit) {
			continue
		}
		rec, ok := s.Lock.Units[id]
		if !ok {
			continue
		}
		txt := rec.Text
		if txt != "" && lock.Hash(txt) != rec.Hash {
			return SpecManifest{}, lock.ErrApprovalBusy
		}
		if txt == "" {
			txt = st.Unit.Text
		}
		ups := map[string]string{}
		for k, v := range rec.Upstream {
			ups[k] = v
		}
		units[id] = SpecUnit{
			Hash:     rec.Hash,
			Text:     txt,
			By:       rec.By,
			At:       rec.At,
			Upstream: ups,
		}
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		absRoot = root
	}
	manifest := SpecManifest{
		Version: 1,
		Source:  filepath.Base(absRoot),
		Files:   fileHashes,
		Units:   units,
	}
	rawManifest, err := marshalDeterministicJSON(manifest)
	if err != nil {
		return SpecManifest{}, err
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return SpecManifest{}, fmt.Errorf("创建导出目录 %s：%w", outDir, err)
	}
	for _, rel := range rels {
		dst := filepath.Join(outDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return SpecManifest{}, err
		}
		if err := os.WriteFile(dst, fileBytes[rel], 0o644); err != nil {
			return SpecManifest{}, err
		}
	}
	if err := os.WriteFile(filepath.Join(outDir, SpecManifestFile), rawManifest, 0o644); err != nil {
		return SpecManifest{}, err
	}
	return manifest, nil
}

// SyncSpec 校验规格包完整性后同步文件并合并产品层批准单位（附带 source 出处），保留本地工程层批准并报告受影响下游单位（IF-083）。
func SyncSpec(root, bundleDir string, dryRun bool) (SpecSyncResult, error) {
	return syncSpec(root, bundleDir, dryRun, lock.UpdateApproval)
}

func syncSpec(root, bundleDir string, dryRun bool, write approvalWriter) (SpecSyncResult, error) {
	if strings.TrimSpace(bundleDir) == "" {
		return SpecSyncResult{}, fmt.Errorf("规格包目录不能为空")
	}
	manifestPath := filepath.Join(bundleDir, SpecManifestFile)
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return SpecSyncResult{}, fmt.Errorf("读取规格包清单 %s 失败：%w", manifestPath, err)
	}
	var m SpecManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return SpecSyncResult{}, fmt.Errorf("解析规格包清单失败：%w", err)
	}
	if m.Version != 1 || len(m.Files) == 0 {
		return SpecSyncResult{}, fmt.Errorf("规格包清单格式无效或缺少文件列表")
	}

	// 1. 严格校验每个文件相对路径安全性与 SHA-256 完整性
	rels := make([]string, 0, len(m.Files))
	for rel := range m.Files {
		rels = append(rels, rel)
	}
	sort.Strings(rels)
	bundleBytes := make(map[string][]byte, len(rels))
	for _, rel := range rels {
		clean := filepath.ToSlash(filepath.Clean(rel))
		if clean != rel || (!workspace.IsPRDPath(clean) && clean != "docs/ui.md" && clean != "design/tokens.json") {
			return SpecSyncResult{}, fmt.Errorf("规格包包含非法文件路径：%q", rel)
		}
		b, err := os.ReadFile(filepath.Join(bundleDir, filepath.FromSlash(clean)))
		if err != nil {
			return SpecSyncResult{}, fmt.Errorf("规格包缺少文件 %s：%w", rel, err)
		}
		if got := sha256Hex(b); got != m.Files[rel] {
			return SpecSyncResult{}, fmt.Errorf("规格包文件 %s 完整性校验失败（期望 %s，实际 %s）", rel, m.Files[rel], got)
		}
		bundleBytes[rel] = b
	}

	// 2. 加载本地快照并计算拟变更文件与受波及下游工程单位
	s, err := maintenanceView(root, !dryRun)
	if err != nil {
		return SpecSyncResult{}, err
	}
	before := map[string][]byte{}
	var changedFiles []string
	for _, rel := range rels {
		cur, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil && !os.IsNotExist(err) {
			return SpecSyncResult{}, err
		}
		before[rel] = cur
		if err != nil || !bytes.Equal(cur, bundleBytes[rel]) {
			changedFiles = append(changedFiles, rel)
		}
	}
	syncedUnits := make([]string, 0, len(m.Units))
	for id := range m.Units {
		syncedUnits = append(syncedUnits, id)
	}
	sort.Strings(syncedUnits)
	affected := computeAffectedDownstream(s.Lock, m.Units)

	res := SpecSyncResult{
		Source:        m.Source,
		DryRun:        dryRun,
		ChangedFiles:  changedFiles,
		SyncedUnits:   syncedUnits,
		AffectedUnits: affected,
	}
	if dryRun {
		return res, nil
	}

	source := m.Source
	if source == "" {
		source = filepath.Base(bundleDir)
	}
	var written []string
	err = write(root, "sync spec", func(l *lock.Lock) (bool, error) {
		conflict := func(id string) error {
			return fmt.Errorf("sync spec 复核冲突：%s 已变化，请重新同步", id)
		}
		if !maps.Equal(l.Items, s.Lock.Items) || len(l.Legacy) > 0 {
			return false, conflict("harness.lock")
		}
		for _, id := range syncedUnits {
			if !reflect.DeepEqual(l.Units[id], s.Lock.Units[id]) {
				return false, conflict(id)
			}
		}
		for _, rel := range rels {
			cur, e := os.ReadFile(filepath.Join(root, rel))
			if (e != nil && !os.IsNotExist(e)) || (cur == nil) != (before[rel] == nil) || !bytes.Equal(cur, before[rel]) {
				return false, conflict(rel)
			}
		}
		res.AffectedUnits = computeAffectedDownstream(l, m.Units)
		for _, rel := range changedFiles {
			dst := filepath.Join(root, rel)
			if e := os.MkdirAll(filepath.Dir(dst), 0755); e != nil {
				return false, e
			}
			if e := replaceSpec(dst, bundleBytes[rel]); e != nil {
				return false, e
			}
			written = append(written, rel)
		}
		after, e := workspace.Load(root, workspace.LoadOptions{Current: l})
		if e != nil {
			return false, e
		}
		valid := map[string]string{}
		for _, u := range approval.Units(after) {
			if isProductUnit(u) {
				valid[u.ID] = u.Hash
			}
		}
		for _, id := range syncedUnits {
			su := m.Units[id]
			if su.Hash == "" || valid[id] != su.Hash || lock.Hash(su.Text) != su.Hash {
				return false, conflict(id)
			}
			l.Units[id] = lock.UnitApproval{Hash: su.Hash, Text: su.Text, By: su.By, At: su.At, Upstream: su.Upstream, Source: source}
		}
		l.Version = lock.SlimVersion
		l.Items = after.LockItems()
		return true, nil
	})
	if err != nil {
		for _, rel := range written {
			p := filepath.Join(root, rel)
			if cur, e := os.ReadFile(p); e != nil || !bytes.Equal(cur, bundleBytes[rel]) {
				err = errors.Join(err, fmt.Errorf("%s 已变化，保留现场，请核对", rel))
			} else if before[rel] == nil {
				err = errors.Join(err, os.Remove(p))
			} else {
				err = errors.Join(err, replaceSpec(p, before[rel]))
			}
		}
		return SpecSyncResult{}, err
	}
	return res, nil
}

func collectProductFiles(root string) []string {
	var rels []string
	addIfExists := func(rel string) {
		if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil && !fi.IsDir() {
			rels = append(rels, rel)
		}
	}
	addIfExists("docs/PRD.md")
	matches, _ := filepath.Glob(filepath.Join(root, "docs", "prd", "*.md"))
	sort.Strings(matches)
	for _, m := range matches {
		if rel, err := filepath.Rel(root, m); err == nil {
			rels = append(rels, filepath.ToSlash(rel))
		}
	}
	addIfExists("docs/ui.md")
	addIfExists("design/tokens.json")
	return rels
}

func isProductUnit(u approval.Unit) bool {
	switch u.Kind {
	case approval.Requirement, approval.Term, approval.Question:
		return true
	case approval.Body:
		return workspace.IsPRDPath(u.File)
	default:
		return false
	}
}

func computeAffectedDownstream(l *lock.Lock, incoming map[string]SpecUnit) []string {
	if l == nil || len(l.Units) == 0 {
		return nil
	}
	affected := map[string]bool{}
	for id, rec := range l.Units {
		if _, isProd := incoming[id]; isProd {
			continue
		}
		for upID, recordedHash := range rec.Upstream {
			if inc, ok := incoming[upID]; ok && inc.Hash != recordedHash {
				affected[id] = true
				break
			}
		}
	}
	// 传递传播受影响的下游（如 MOD -> T）
	for changed := true; changed; {
		changed = false
		for id, rec := range l.Units {
			if affected[id] {
				continue
			}
			if _, isProd := incoming[id]; isProd {
				continue
			}
			for upID := range rec.Upstream {
				if affected[upID] {
					affected[id] = true
					changed = true
					break
				}
			}
		}
	}
	out := make([]string, 0, len(affected))
	for id := range affected {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func marshalDeterministicJSON(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var generic any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&generic); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(generic); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func replaceSpec(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".sync-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = f.Chmod(0644); e == nil {
		_, e = f.Write(b)
	}
	if err := errors.Join(e, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
