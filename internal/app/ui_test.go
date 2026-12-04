package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/scaffold"
)

func TestUIBuild_IF_057(t *testing.T) {
	dir := t.TempDir()
	if _, err := UIBuild(dir, false); err == nil || !strings.Contains(err.Error(), "harness init --ui") {
		t.Fatalf("没有 token 文件且不写骨架时应报错：%v", err)
	}
	got, err := UIBuild(dir, true)
	if err != nil || strings.Join(got, ",") != "design/tokens.json,design/tailwind.theme.js,design/tokens.css" {
		t.Fatalf("UIBuild = %v, %v", got, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "design/tokens.json")); string(b) != string(scaffold.TokenSkeleton()) {
		t.Error("应写入骨架")
	}
	css, _ := os.ReadFile(filepath.Join(dir, "design/tokens.css"))
	if !strings.Contains(string(css), "--color-text: #1f2328;") {
		t.Errorf("tokens.css = %s", css)
	}
	// 已有 token 文件时不覆盖
	if err := os.WriteFile(filepath.Join(dir, "design/tokens.json"), []byte(`{"color": {"$type": "color", "a": {"$value": "#fff"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err = UIBuild(dir, true); err != nil || len(got) != 2 {
		t.Fatalf("UIBuild = %v, %v", got, err)
	}
	if css, _ = os.ReadFile(filepath.Join(dir, "design/tokens.css")); !strings.Contains(string(css), "--color-a: #ffffff;") || strings.Contains(string(css), "color-text") {
		t.Errorf("tokens.css 应按现有 token 文件生成：%s", css)
	}
}

func TestUIBuild_IF_057_Invalid(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "design"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "design/tokens.json"), []byte(`{"color": {"$type": "color", "a": {"$value": "{color.missing}"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := UIBuild(dir, false)
	if err == nil || !strings.Contains(err.Error(), "color.a") || len(got) != 0 {
		t.Fatalf("应报错并列出 token 路径：%v, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "design/tokens.css")); !os.IsNotExist(err) {
		t.Error("解析失败时不应写任何文件")
	}
}
