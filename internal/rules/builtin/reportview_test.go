package builtin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func writeRV(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReportViewRules(t *testing.T) {
	dir := t.TempDir()
	writeRV(t, dir, "harness.json", `{"languages":["go","rust"],"sourcePaths":["internal/**","crates/**"]}`)
	writeRV(t, dir, "docs/architecture/overview.md", "# 总览\n\n### MOD-01 m\n- Status: Active\n- Paths: internal/**, crates/**\n- Public: internal/a.go\n- Depends:\n- Interfaces: IF-001, IF-002\n- Covers: FR-001\n- Core: true\n- Coverage: 80\n")
	writeRV(t, dir, "docs/architecture/modules/m.md", "# m\n\n### IF-001 A\n- Module: MOD-01\n- Covers: FR-001\n\n### IF-002 B\n- Module: MOD-01\n- Covers: FR-001\n")
	writeRV(t, dir, "internal/a.go", "package a\n\n// harness:IF-001\nfunc A() {}\n")
	writeRV(t, dir, "crates/src/lib.rs", "// harness:IF-002\npub fn b() {}\n")
	writeRV(t, dir, ".harness/reports/go.jsonl", `{"Action":"start","Package":"p"}
{"Action":"run","Package":"p","Test":"TestA_IF_001"}
{"Action":"pass","Package":"p","Test":"TestA_IF_001"}
{"Action":"pass","Package":"p"}`+"\n")

	load := func() *workspace.Snapshot {
		s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true, WithTests: true})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}

	// 只写 go 的分语言报告，缺少 rust：lint.01 和 unit.02 各报 1 条缺失 rust 并提示 --lang rust
	s := load()
	if err := (&testreport.LintReport{SourceHash: s.LangSourceHash("go")}).Write(testreport.LintPath(dir, "go")); err != nil {
		t.Fatal(err)
	}
	if err := (&testreport.UnitReport{
		SourceHash: s.LangSourceHash("go"),
		Interfaces: map[string]testreport.IFCoverage{"IF-001": {Tests: []string{"TestA_IF_001"}, Passed: true, EntryHit: true}},
		Modules:    map[string]float64{"MOD-01": 60},
		Lines:      map[string]testreport.LineCount{"MOD-01": {Hit: 6, Total: 10}},
	}).Write(testreport.UnitPath(dir, "go")); err != nil {
		t.Fatal(err)
	}

	s = load()
	lvs := (lint01{}).Check(s)
	if len(lvs) != 1 || !strings.Contains(lvs[0].Msg, "harness check lint --lang rust") {
		t.Fatalf("missing rust lint gap: %+v", lvs)
	}
	uvs := (unit02{}).Check(s)
	if len(uvs) != 1 || !strings.Contains(uvs[0].Msg, "harness check unit --lang rust") {
		t.Fatalf("missing rust unit gap: %+v", uvs)
	}

	// OnlyLang = "go" 时，不报 rust 缺失，unit.01 也只查 Go 接口 IF-001
	s.OnlyLang = "go"
	if got := (lint01{}).Check(s); len(got) != 0 {
		t.Fatalf("OnlyLang=go lint.01: %+v", got)
	}
	if got := (unit01{}).Check(s); len(got) != 0 {
		t.Fatalf("OnlyLang=go unit.01: %+v", got)
	}
	if got := (unit02{}).Check(s); len(got) != 0 {
		t.Fatalf("OnlyLang=go unit.02: %+v", got)
	}

	// 补写过期的 rust 报告：报过期并提示重新生成
	if err := (&testreport.LintReport{SourceHash: "sha256:stale"}).Write(testreport.LintPath(dir, "rust")); err != nil {
		t.Fatal(err)
	}
	if err := (&testreport.UnitReport{SourceHash: "sha256:stale"}).Write(testreport.UnitPath(dir, "rust")); err != nil {
		t.Fatal(err)
	}
	s = load()
	if got := (lint01{}).Check(s); len(got) != 1 || !strings.Contains(got[0].Msg, "过期") || !strings.Contains(got[0].Msg, "harness check lint --lang rust") {
		t.Fatalf("stale rust lint: %+v", got)
	}
	if got := (unit02{}).Check(s); len(got) != 1 || !strings.Contains(got[0].Msg, "过期") || !strings.Contains(got[0].Msg, "harness check unit --lang rust") {
		t.Fatalf("stale rust unit: %+v", got)
	}

	// 补写最新的 rust 报告：合并后 MOD-01 覆盖率 = (6+10)/(10+10) = 80% 达标，lint.01 / unit.02 / unit.03 均通过
	if err := (&testreport.LintReport{SourceHash: s.LangSourceHash("rust")}).Write(testreport.LintPath(dir, "rust")); err != nil {
		t.Fatal(err)
	}
	if err := (&testreport.UnitReport{
		SourceHash: s.LangSourceHash("rust"),
		Interfaces: map[string]testreport.IFCoverage{"IF-002": {Tests: []string{"test_b_IF_002"}, Passed: true, EntryHit: true}},
		Modules:    map[string]float64{"MOD-01": 100},
		Lines:      map[string]testreport.LineCount{"MOD-01": {Hit: 10, Total: 10}},
	}).Write(testreport.UnitPath(dir, "rust")); err != nil {
		t.Fatal(err)
	}
	s = load()
	if got := (lint01{}).Check(s); len(got) != 0 {
		t.Fatalf("merged lint.01: %+v", got)
	}
	if got := (unit02{}).Check(s); len(got) != 0 {
		t.Fatalf("merged unit.02: %+v", got)
	}
	if got := (unit03{}).Check(s); len(got) != 0 {
		t.Fatalf("merged unit.03: %+v", got)
	}
}
