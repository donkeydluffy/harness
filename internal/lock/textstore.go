package lock

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	TextStoreFile = ".harness/approved-texts.json.gz"
	SlimVersion   = 3
)

func parseStore(path string, data []byte) (map[string]string, error) {
	result := map[string]string{}
	if data != nil {
		stream, e := gzip.NewReader(bytes.NewReader(data))
		if e != nil {
			return nil, fmt.Errorf("解压已批正文快照 %s：%w", path, e)
		}
		defer stream.Close()
		payload, e := io.ReadAll(stream)
		if e != nil {
			return nil, fmt.Errorf("读取压缩正文快照 %s：%w", path, e)
		}
		if e = json.Unmarshal(payload, &result); e != nil {
			return nil, fmt.Errorf("解析已批正文快照 %s：%w", path, e)
		}
	}
	return present(result), nil
}

// harness:IF-074
func ReadTexts(path string) (map[string]string, error) {
	data, e := readSingle(filepath.Dir(filepath.Dir(path)), path)
	if e != nil {
		return nil, fmt.Errorf("读取已批正文快照 %s：%w", path, e)
	}
	return parseStore(path, data)
}
func compressed(texts map[string]string) ([]byte, error) {
	var b bytes.Buffer
	zip := gzip.NewWriter(&b)
	jsonOut := json.NewEncoder(zip)
	jsonOut.SetEscapeHTML(false)
	if e := jsonOut.Encode(present(texts)); e != nil {
		return nil, e
	}
	e := zip.Close()
	return b.Bytes(), e
}

func WriteTexts(path string, texts map[string]string) error {
	raw, e := compressed(texts)
	if e != nil {
		return e
	}
	return save(path, raw)
}
func (l *Lock) WriteV3(lockPath, textPath string, archived map[string]bool) error {
	if l == nil {
		return errors.New("锁文件对象为空")
	}
	// Shadow the embedded text field so only the gzip store receives it.
	type summary struct {
		UnitApproval
		Text string `json:"text,omitempty"`
	}
	payload := struct {
		Lock
		Units map[string]summary `json:"units,omitempty"`
	}{*l, make(map[string]summary, len(l.Units))}
	payload.Version = SlimVersion
	payload.Items = present(l.Items)
	payload.Audit = present(l.Audit)
	payload.Legacy = nil
	included := map[string]string{}
	for key, item := range l.Units {
		item.Upstream = present(item.Upstream)
		payload.Units[key] = summary{UnitApproval: item}
		if item.Text != "" && !archived[key] {
			included[key] = item.Text
		}
	}
	body, e := canonical(payload)
	if e != nil {
		return e
	}
	if e = os.WriteFile(lockPath, body, 0644); e != nil {
		return e
	}
	return WriteTexts(textPath, included)
}
func (l *Lock) attach(store map[string]string) {
	for key, entry := range l.Units {
		entry.Text = store[key]
		l.Units[key] = entry
	}
}
