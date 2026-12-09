package testreport

import (
	"path/filepath"
	"testing"
)

func TestReports_IF_033(t *testing.T) {
	dir := t.TempDir()
	if r, err := ReadLint(filepath.Join(dir, "none.json")); r != nil || err != nil {
		t.Fatalf("不存在时返回 nil：%v %v", r, err)
	}
	p := filepath.Join(dir, "r", "lint.json")
	in := &LintReport{SourceHash: "h", Issues: []LintIssue{{File: "b.go", Line: 2}, {File: "a.go", Line: 9}, {File: "a.go", Line: 1}}}
	if err := in.Write(p); err != nil {
		t.Fatal(err)
	}
	out, err := ReadLint(p)
	if err != nil || out.SourceHash != "h" || out.Issues[0] != (LintIssue{File: "a.go", Line: 1}) || out.Issues[2].File != "b.go" {
		t.Fatalf("问题应按文件、行号排序：%v %+v", err, out)
	}
	u := filepath.Join(dir, "unit.json")
	(&UnitReport{SourceHash: "h", Modules: map[string]float64{"MOD-01": 80}}).Write(u)
	if r, err := ReadUnit(u); err != nil || r.Modules["MOD-01"] != 80 || r.Skipped == nil {
		t.Fatalf("unit 报告：%v %+v", err, r)
	}
	m := filepath.Join(dir, "mutation.json")
	if r, err := ReadMutation(m); r != nil || err != nil {
		t.Fatalf("mutation 报告不存在时返回 nil：%v %v", r, err)
	}
	(&MutationReport{SourceHash: "h", Base: "abc", Results: []MutationResult{{Language: "go", Files: []string{"a.go"}, Exit: 1}}}).Write(m)
	if r, err := ReadMutation(m); err != nil || r.Base != "abc" || r.Results[0].Exit != 1 || r.Skipped == nil {
		t.Fatalf("mutation 报告：%v %+v", err, r)
	}
}

func TestPathsAndMerge_IF_033(t *testing.T) {
	if got := LintPath("/proj", ""); got != filepath.Join("/proj", LintFile) {
		t.Fatalf("LintPath empty: %q", got)
	}
	if got := LintPath("/proj", "rust"); got != filepath.Join("/proj", ".harness", "reports", "lint-rust.json") {
		t.Fatalf("LintPath rust: %q", got)
	}
	if got := UnitPath("/proj", ""); got != filepath.Join("/proj", UnitFile) {
		t.Fatalf("UnitPath empty: %q", got)
	}
	if got := UnitPath("/proj", "go"); got != filepath.Join("/proj", ".harness", "reports", "unit-go.json") {
		t.Fatalf("UnitPath go: %q", got)
	}

	ml := MergeLint(
		nil,
		&LintReport{SourceHash: "h1", Issues: []LintIssue{{File: "z.go", Line: 5}}},
		&LintReport{SourceHash: "h2", Issues: []LintIssue{{File: "a.rs", Line: 2}, {File: "a.rs", Line: 1}}},
	)
	if ml.SourceHash != "" || len(ml.Issues) != 3 || ml.Issues[0].File != "a.rs" || ml.Issues[0].Line != 1 || ml.Issues[2].File != "z.go" {
		t.Fatalf("MergeLint: %+v", ml)
	}

	mu := MergeUnit(
		nil,
		&UnitReport{
			SourceHash: "h1",
			Interfaces: map[string]IFCoverage{
				"IF-001": {Tests: []string{}, Passed: false, EntryHit: false},
				"IF-002": {Tests: []string{"TestA_IF_002"}, Passed: true, EntryHit: true},
			},
			Modules: map[string]float64{"MOD-01": 50, "MOD-02": 90},
			Lines:   map[string]LineCount{"MOD-01": {Hit: 5, Total: 10}}, // MOD-02 缺 Lines，沿用旧值 90
			Skipped: []string{"python"},
		},
		&UnitReport{
			SourceHash: "h2",
			Interfaces: map[string]IFCoverage{
				"IF-001": {Tests: []string{"TestB_IF_001"}, Passed: true, EntryHit: true},
				"IF-002": {Tests: []string{"TestFail_IF_002"}, Passed: false, EntryHit: false},
			},
			Modules: map[string]float64{"MOD-01": 100},
			Lines:   map[string]LineCount{"MOD-01": {Hit: 30, Total: 30}},
			Skipped: []string{"python", "cpp"},
		},
	)
	if mu.SourceHash != "" {
		t.Fatalf("MergeUnit SourceHash should be empty: %q", mu.SourceHash)
	}
	if !mu.Interfaces["IF-001"].Passed || !mu.Interfaces["IF-001"].EntryHit {
		t.Fatalf("IF-001 should take passing+entryHit: %+v", mu.Interfaces["IF-001"])
	}
	if !mu.Interfaces["IF-002"].Passed || !mu.Interfaces["IF-002"].EntryHit {
		t.Fatalf("IF-002 should keep passing+entryHit: %+v", mu.Interfaces["IF-002"])
	}
	// MOD-01: (5+30)/(10+30) = 35/40 = 87.5%
	if mu.Modules["MOD-01"] != 87.5 || mu.Lines["MOD-01"] != (LineCount{Hit: 35, Total: 40}) {
		t.Fatalf("MOD-01 weighted coverage: %.1f %+v", mu.Modules["MOD-01"], mu.Lines["MOD-01"])
	}
	// MOD-02: 旧报告无 Lines，直接取 Modules 中的 90
	if mu.Modules["MOD-02"] != 90 {
		t.Fatalf("MOD-02 legacy fallback: %.1f", mu.Modules["MOD-02"])
	}
	if len(mu.Skipped) != 2 || mu.Skipped[0] != "python" || mu.Skipped[1] != "cpp" {
		t.Fatalf("Skipped dedup: %+v", mu.Skipped)
	}
}
