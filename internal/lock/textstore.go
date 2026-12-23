package lock

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// TextStoreFile 是锁文件 v3 的已批正文压缩快照路径（相对项目根，IF-074，ADR-047）。
const TextStoreFile = ".harness/approved-texts.json.gz"

// SlimVersion 是剥离已批正文至独立压缩快照的锁文件版本（FR-075，ADR-047）。
const SlimVersion = 3

type slimUnitApproval struct {
	Hash     string            `json:"hash"`
	By       string            `json:"by"`
	At       time.Time         `json:"at"`
	Upstream map[string]string `json:"upstream"`
	Source   string            `json:"source,omitempty"`
}

type slimLock struct {
	Version   int                         `json:"version"`
	Items     map[string]string           `json:"items"`
	Units     map[string]slimUnitApproval `json:"units,omitempty"`
	Audit     map[string]json.RawMessage  `json:"audit"`
	Deps      map[string]DepAudit         `json:"deps,omitempty"`
	Contracts map[string]ContractLock     `json:"contracts,omitempty"`
}

// ReadTexts 按需解压读取已批正文快照；文件不存在时返回空 map 与 nil error，
// 文件损坏时返回非 nil error 供调用方降级提示（IF-074，AC-075-2/B1）。
//
// harness:IF-074
func ReadTexts(path string) (map[string]string, error) {
	raw, err := readApprovalFile(filepath.Dir(filepath.Dir(path)), path)
	if errors.Is(err, fs.ErrNotExist) {
		raw, err = nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取已批正文快照 %s：%w", path, err)
	}
	return decodeTexts(path, raw)
}

func decodeTexts(path string, raw []byte) (map[string]string, error) {
	if raw == nil {
		return map[string]string{}, nil
	}
	gr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("解压已批正文快照 %s：%w", path, err)
	}
	defer gr.Close()
	body, err := io.ReadAll(gr)
	if err != nil {
		return nil, fmt.Errorf("读取压缩正文快照 %s：%w", path, err)
	}
	var out map[string]string
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析已批正文快照 %s：%w", path, err)
	}
	if out == nil {
		out = map[string]string{}
	}
	return out, nil
}

// WriteTexts 将 unitID -> text 以字典序 JSON 与固定零时间戳 gzip 头确定性写入 path（IF-074，NFR-001）。
func WriteTexts(path string, texts map[string]string) error {
	if texts == nil {
		texts = map[string]string{}
	}
	var jsonBuf bytes.Buffer
	enc := json.NewEncoder(&jsonBuf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(texts)
	var gzBuf bytes.Buffer
	gw := gzip.NewWriter(&gzBuf)
	gw.ModTime = time.Time{}
	gw.OS = 255
	_, _ = gw.Write(jsonBuf.Bytes())
	if err := gw.Close(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, gzBuf.Bytes(), 0o644)
}

// WriteV3 以 version: 3 格式写出主锁文件 lockPath（units 中省略 text 字段），
// 并将未被 archived 标记的活跃单位正文经 WriteTexts 写入 textPath；不修改内存中各 UnitApproval.Text（IF-074）。
func (l *Lock) WriteV3(lockPath, textPath string, archived map[string]bool) error {
	if l == nil {
		return errors.New("锁文件对象为空")
	}
	items := l.Items
	if items == nil {
		items = map[string]string{}
	}
	audit := l.Audit
	if audit == nil {
		audit = map[string]json.RawMessage{}
	}
	slimUnits := make(map[string]slimUnitApproval, len(l.Units))
	texts := make(map[string]string, len(l.Units))
	for id, u := range l.Units {
		ups := u.Upstream
		if ups == nil {
			ups = map[string]string{}
		}
		slimUnits[id] = slimUnitApproval{
			Hash:     u.Hash,
			By:       u.By,
			At:       u.At,
			Upstream: ups,
			Source:   u.Source,
		}
		if !archived[id] && u.Text != "" {
			texts[id] = u.Text
		}
	}
	payload := slimLock{
		Version:   SlimVersion,
		Items:     items,
		Units:     slimUnits,
		Audit:     audit,
		Deps:      l.Deps,
		Contracts: l.Contracts,
	}
	b, err := marshalSorted(payload)
	if err != nil {
		return err
	}
	if err := os.WriteFile(lockPath, b, 0o644); err != nil {
		return err
	}
	return WriteTexts(textPath, texts)
}
