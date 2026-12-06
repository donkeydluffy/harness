package builtin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// Resolve 返回文件时按该文件归属模块；同一目录下的文件可以分属不同模块（T-151，AC-059-5）。
func TestDirOwnerFile(t *testing.T) {
	dir := t.TempDir()
	mod := func(id, p string) string {
		return "### " + id + " m\n- Status: Active\n- Paths: " + p + "\n- Public: " + p + "\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: false\n\n"
	}
	files := map[string]string{
		"harness.json":                  `{"languages": ["go"], "sourcePaths": ["internal/**"]}`,
		"go.mod":                        "module example.com/m\n\ngo 1.21\n",
		"docs/architecture/overview.md": "# 架构总览\n\n- Status: Draft\n\n" + mod("MOD-01", "internal/a/x.go") + mod("MOD-02", "internal/a/y.go"),
		"internal/a/x.go":               "package a\n",
		"internal/a/y.go":               "package a\n",
	}
	for p, c := range files {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		os.WriteFile(filepath.Join(dir, p), []byte(c), 0o644)
	}
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	mods := modules(s)
	for target, want := range map[string]string{"internal/a/y.go": "MOD-02", "./internal/a/x.go": "MOD-01"} {
		if m := dirOwner(s, mods, target); m == nil || m.ID != want {
			t.Errorf("dirOwner(%s) = %v, want %s", target, m, want)
		}
	}
	if m := dirOwner(s, mods, "internal/a"); m == nil {
		t.Error("目录目标仍按目录中的源文件归属")
	}
	if m := dirOwner(s, mods, "internal/a/z.go"); m != nil {
		t.Errorf("不存在的文件不应归属模块：%v", m.ID)
	}
}
