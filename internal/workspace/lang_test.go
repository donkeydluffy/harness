package workspace

import (
	"path/filepath"
	"testing"

	"github.com/donkeydluffy/harness/internal/testreport"
)

func TestLangSetting_IF_062(t *testing.T) {
	cfg := DefaultConfig()
	goDef := cfg.Lang("go")
	if goDef.Format == "" || goDef.Lint == "" || goDef.Test == "" || goDef.Cwd != "." || goDef.Runner != "ubuntu-latest" {
		t.Fatalf("go defaults: %+v", goDef)
	}
	cfg.Tools = map[string]map[string]string{
		"rust": {
			"format":   "cargo fmt --all --check",
			"lint":     "cargo clippy --workspace",
			"test":     "cargo test",
			"mutation": "cargo mutants",
			"cwd":      "crates",
			"runner":   "macos-latest",
		},
	}
	rustSet := cfg.Lang("rust")
	if rustSet.Format != "cargo fmt --all --check" || rustSet.Lint != "cargo clippy --workspace" ||
		rustSet.Test != "cargo test" || rustSet.Mutation != "cargo mutants" ||
		rustSet.Cwd != "crates" || rustSet.Runner != "macos-latest" {
		t.Fatalf("rust overrides: %+v", rustSet)
	}
	// 未覆盖的字段回落默认值
	cfg.Tools["rust"] = map[string]string{"cwd": "crates"}
	rustPartial := cfg.Lang("rust")
	if rustPartial.Cwd != "crates" || rustPartial.Format == "" || rustPartial.Runner != "ubuntu-latest" {
		t.Fatalf("rust partial: %+v", rustPartial)
	}
}

func TestReportView_IF_063(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "harness.json", `{"languages":["go","rust"],"sourcePaths":["internal/**","crates/**"]}`)
	write(t, dir, "internal/a.go", "package a\nfunc F() {}\n")
	write(t, dir, "crates/src/lib.rs", "pub fn f() {}\n")

	s, err := Load(dir, LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		t.Fatal(err)
	}
	if s.LangSourceHash("go") == s.LangSourceHash("rust") || s.LangSourceHash("go") == s.SourceHash() {
		t.Fatalf("LangSourceHash should differ by language")
	}

	// 没有任何报告：两种语言都列入 missing gap
	rep, gaps := s.LintView()
	if rep != nil || len(gaps) != 2 || gaps[0] != (ReportGap{Kind: "lint", Lang: "go", Stale: false}) || gaps[1] != (ReportGap{Kind: "lint", Lang: "rust", Stale: false}) {
		t.Fatalf("missing lint view: %+v %+v", rep, gaps)
	}
	urep, ugaps := s.UnitView()
	if urep != nil || len(ugaps) != 2 || ugaps[0].Kind != "unit" || ugaps[0].Stale || ugaps[1].Stale {
		t.Fatalf("missing unit view: %+v %+v", urep, ugaps)
	}

	// 只写 go 的分语言报告：go 选中，rust 为 missing gap
	if err := (&testreport.LintReport{
		SourceHash: s.LangSourceHash("go"),
		Issues:     []testreport.LintIssue{{File: "internal/a.go", Line: 1, Tool: "go vet", Msg: "m1"}},
	}).Write(testreport.LintPath(dir, "go")); err != nil {
		t.Fatal(err)
	}
	if err := (&testreport.UnitReport{
		SourceHash: s.LangSourceHash("go"),
		Modules:    map[string]float64{"MOD-01": 80},
		Lines:      map[string]testreport.LineCount{"MOD-01": {Hit: 8, Total: 10}},
	}).Write(testreport.UnitPath(dir, "go")); err != nil {
		t.Fatal(err)
	}
	s, err = Load(dir, LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		t.Fatal(err)
	}
	rep, gaps = s.LintView()
	if rep == nil || len(rep.Issues) != 1 || len(gaps) != 1 || gaps[0] != (ReportGap{Kind: "lint", Lang: "rust", Stale: false}) {
		t.Fatalf("partial lint view: %+v %+v", rep, gaps)
	}
	// OnlyLang 过滤：只看 go 时没有缺口
	s.OnlyLang = "go"
	rep, gaps = s.LintView()
	if rep == nil || len(gaps) != 0 {
		t.Fatalf("OnlyLang=go lint view: %+v %+v", rep, gaps)
	}
	urep, ugaps = s.UnitView()
	if urep == nil || len(ugaps) != 0 || urep.Modules["MOD-01"] != 80 {
		t.Fatalf("OnlyLang=go unit view: %+v %+v", urep, ugaps)
	}
	s.OnlyLang = ""

	// 补写过期的 rust 报告：rust 报 stale gap
	if err := (&testreport.LintReport{SourceHash: "sha256:old"}).Write(testreport.LintPath(dir, "rust")); err != nil {
		t.Fatal(err)
	}
	if err := (&testreport.UnitReport{SourceHash: "sha256:old"}).Write(testreport.UnitPath(dir, "rust")); err != nil {
		t.Fatal(err)
	}
	s, err = Load(dir, LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		t.Fatal(err)
	}
	_, gaps = s.LintView()
	if len(gaps) != 1 || gaps[0] != (ReportGap{Kind: "lint", Lang: "rust", Stale: true}) {
		t.Fatalf("stale rust lint gap: %+v", gaps)
	}
	_, ugaps = s.UnitView()
	if len(ugaps) != 1 || ugaps[0] != (ReportGap{Kind: "unit", Lang: "rust", Stale: true}) {
		t.Fatalf("stale rust unit gap: %+v", ugaps)
	}

	// 补写最新的 rust 报告：两份合并，无缺口
	if err := (&testreport.LintReport{
		SourceHash: s.LangSourceHash("rust"),
		Issues:     []testreport.LintIssue{{File: "crates/src/lib.rs", Line: 1, Tool: "clippy", Msg: "m2"}},
	}).Write(testreport.LintPath(dir, "rust")); err != nil {
		t.Fatal(err)
	}
	if err := (&testreport.UnitReport{
		SourceHash: s.LangSourceHash("rust"),
		Modules:    map[string]float64{"MOD-01": 100},
		Lines:      map[string]testreport.LineCount{"MOD-01": {Hit: 10, Total: 10}},
	}).Write(testreport.UnitPath(dir, "rust")); err != nil {
		t.Fatal(err)
	}
	s, err = Load(dir, LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		t.Fatal(err)
	}
	rep, gaps = s.LintView()
	if rep == nil || len(gaps) != 0 || len(rep.Issues) != 2 {
		t.Fatalf("merged lint view: %+v %+v", rep, gaps)
	}
	urep, ugaps = s.UnitView()
	if urep == nil || len(ugaps) != 0 || urep.Modules["MOD-01"] != 90 {
		t.Fatalf("merged unit view (18/20=90%%): %+v %+v", urep, ugaps)
	}

	// 写未过期的全量报告：优先使用全量报告
	if err := (&testreport.LintReport{SourceHash: s.SourceHash()}).Write(filepath.Join(dir, testreport.LintFile)); err != nil {
		t.Fatal(err)
	}
	if err := (&testreport.UnitReport{SourceHash: s.SourceHash(), Modules: map[string]float64{"MOD-01": 95}}).Write(filepath.Join(dir, testreport.UnitFile)); err != nil {
		t.Fatal(err)
	}
	s, err = Load(dir, LoadOptions{WithSources: true, WithTests: true})
	if err != nil {
		t.Fatal(err)
	}
	rep, gaps = s.LintView()
	if rep == nil || len(gaps) != 0 || len(rep.Issues) != 0 {
		t.Fatalf("full lint report preferred: %+v %+v", rep, gaps)
	}
	urep, ugaps = s.UnitView()
	if urep == nil || len(ugaps) != 0 || urep.Modules["MOD-01"] != 95 {
		t.Fatalf("full unit report preferred: %+v %+v", urep, ugaps)
	}
}
