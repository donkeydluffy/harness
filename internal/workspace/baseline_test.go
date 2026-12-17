package workspace

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/donkeydluffy/harness/internal/lock"
)

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestConfigModeAndUpstreamContracts(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ConfigFile)
	raw := `{
  "mode": "product",
  "upstreamContracts": [
    {"alias": "core", "path": "../core/harness-contracts.json"}
  ]
}`
	if err := os.WriteFile(cfgPath, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if !cfg.IsProductMode() {
		t.Fatalf("expected product mode")
	}
	if len(cfg.UpstreamContracts) != 1 || cfg.UpstreamContracts[0].Alias != "core" {
		t.Fatalf("unexpected upstreamContracts: %+v", cfg.UpstreamContracts)
	}
}

func TestSnapshotBaselineChangedLinesAndHeadCommit(t *testing.T) {
	// 非 git 目录
	plain := t.TempDir()
	sPlain, err := Load(plain, LoadOptions{})
	if err != nil {
		t.Fatalf("Load plain: %v", err)
	}
	if sPlain.HeadCommit() != "none" || len(sPlain.ChangedLines()) != 0 || sPlain.Baseline != nil {
		t.Fatalf("unexpected plain snapshot: commit=%q changed=%v baseline=%v", sPlain.HeadCommit(), sPlain.ChangedLines(), sPlain.Baseline)
	}

	// Git 仓库：测试 Baseline 加载、HeadCommit 与 ChangedLines
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n\nfunc f() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "init")

	b := &lock.Baseline{
		Entries: []lock.BaselineEntry{{Rule: "supp.01", File: "a.go", Message: "old"}},
	}
	if err := b.WriteBaseline(filepath.Join(dir, filepath.FromSlash(BaselineFile))); err != nil {
		t.Fatal(err)
	}
	// 修改第 3 行并新增第 4 行，同时添加一个未跟踪新文件 b.go
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n\nfunc f() { _ = 1 }\n// new line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.go"), []byte("package a\nfunc g() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	s, err := Load(dir, LoadOptions{})
	if err != nil {
		t.Fatalf("Load git: %v", err)
	}
	if s.Baseline == nil || len(s.Baseline.Entries) != 1 {
		t.Fatalf("expected baseline loaded, got %+v", s.Baseline)
	}
	if c := s.HeadCommit(); c == "" || c == "none" {
		t.Fatalf("expected valid commit hash, got %q", c)
	}
	changed := s.ChangedLines()
	if changed["a.go"][1] || changed["a.go"][2] {
		t.Fatalf("unchanged lines 1-2 should not be marked changed: %v", changed["a.go"])
	}
	if !changed["a.go"][3] || !changed["a.go"][4] {
		t.Fatalf("modified/added lines 3-4 must be marked changed: %v", changed["a.go"])
	}
	if !changed["b.go"][1] || !changed["b.go"][2] {
		t.Fatalf("untracked file lines must be marked changed: %v", changed["b.go"])
	}
}
