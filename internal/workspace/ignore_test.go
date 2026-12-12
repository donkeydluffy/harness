package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadIgnore_IF_067(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".gitignore", "# comment\n*.log\ncustom-cache/\n!keep.log\n/root-only.txt\n")
	write("sub/.gitignore", "gen/**\n")
	write(".git/info/exclude", "local.tmp\n")

	m := LoadIgnore(root)
	// 元数据与语言构建目录（含嵌套子目录）
	for _, tc := range []struct {
		rel   string
		isDir bool
		want  bool
	}{
		{".git", true, true},
		{".harness/reports/go.jsonl", false, true},
		{"crates/target/debug/app.rs", false, true},
		{"apps/macos/.build/checkouts/foo.swift", false, true},
		{"apps/web/dist/index.js", false, true},
		{"apps/web/node_modules/pkg/index.js", false, true},
		// .gitignore 规则
		{"debug.log", false, true},
		{"keep.log", false, false},
		{"custom-cache", true, true},
		{"custom-cache/data.bin", false, true},
		{"root-only.txt", false, true},
		{"sub/root-only.txt", false, false},
		// 嵌套 .gitignore
		{"sub/gen/a.go", false, true},
		{"gen/a.go", false, false},
		// .git/info/exclude
		{"local.tmp", false, true},
		// 普通源码与 testdata 不忽略
		{"crates/core/src/lib.rs", false, false},
		{"internal/rules/testdata/a.go", false, false},
	} {
		if got := m.Ignored(tc.rel, tc.isDir); got != tc.want {
			t.Errorf("Ignored(%q, %v) = %v, want %v", tc.rel, tc.isDir, got, tc.want)
		}
	}

	// 无 .gitignore 时仍忽略构建目录
	emptyRoot := t.TempDir()
	em := LoadIgnore(emptyRoot)
	if !em.Ignored("crates/target/debug/x.rs", false) || !em.Ignored(".build/x.swift", false) {
		t.Error("无 .gitignore 时仍应忽略语言构建缓存目录")
	}
	if em.Ignored("crates/src/lib.rs", false) {
		t.Error("普通源码不应被忽略")
	}

	// loadSources 跳过构建目录与 .gitignore 路径
	write("crates/src/lib.rs", "pub fn ok() {}\n")
	write("crates/target/debug/gen.rs", "pub fn ignored() {}\n")
	write("sub/gen/ignored.go", "package gen\n")
	write("sub/real.go", "package sub\n")
	sources, err := loadSources(root, []string{"crates/**", "sub/**"}, m)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range sources {
		got[f.Path] = true
	}
	if !got["crates/src/lib.rs"] || !got["sub/real.go"] {
		t.Fatalf("应包含正常源码，实际：%v", got)
	}
	if got["crates/target/debug/gen.rs"] || got["sub/gen/ignored.go"] {
		t.Fatalf("不应包含构建或忽略目录源码，实际：%v", got)
	}
}
