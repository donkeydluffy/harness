package lock

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func metadata(path, label string) ([]byte, error) {
	raw, e := oldBytes(path)
	if e == nil {
		return raw, nil
	}
	if parent, fail := os.Stat(filepath.Dir(path)); fail == nil && !parent.IsDir() {
		return nil, nil
	}
	return nil, fmt.Errorf("读取%s %s：%w", label, path, e)
}
func storeMeta(path string, v any) error {
	raw, e := canonical(v)
	if e != nil {
		return e
	}
	return save(path, raw)
}
func clean(s string) string { return filepath.ToSlash(strings.TrimSpace(s)) }
