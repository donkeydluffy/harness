package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// 已有文件第一行不是生成标记时返回 ErrNotGenerated 且不改动文件。
func TestCodeowners_IF_042(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, ".github", "CODEOWNERS")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("* @someone\n"), 0o644)
	if _, err := Codeowners(dir); !errors.Is(err, ErrNotGenerated) {
		t.Fatalf("err = %v", err)
	}
	if b, _ := os.ReadFile(p); string(b) != "* @someone\n" {
		t.Fatalf("文件被改动：%q", b)
	}
}
