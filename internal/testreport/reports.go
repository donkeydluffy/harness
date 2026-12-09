package testreport

import (
	"encoding/json"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
)

// LintIssue 是格式化检查或静态检查发现的一个问题；Line 为 0 表示不针对某一行（IF-033）。
type LintIssue struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Tool string `json:"tool"`
	Msg  string `json:"msg"`
}

// LintReport 是 harness check lint 的报告（AC-014-4）。
type LintReport struct {
	SourceHash string      `json:"sourceHash"`
	Issues     []LintIssue `json:"issues"`
}

// IFCoverage 是一个接口的单元测试结果。
type IFCoverage struct {
	Tests    []string `json:"tests"`
	Passed   bool     `json:"passed"`
	EntryHit bool     `json:"entryHit"`
}

// LineCount 是模块的命中与总行数，合并报告时按行数加权（IF-033，ADR-033）。
type LineCount struct {
	Hit   int `json:"hit"`
	Total int `json:"total"`
}

// UnitReport 是 harness check unit 的报告（AC-021-2、AC-021-3）。
type UnitReport struct {
	SourceHash string                `json:"sourceHash"`
	Interfaces map[string]IFCoverage `json:"interfaces"`
	Modules    map[string]float64    `json:"modules"`
	Lines      map[string]LineCount  `json:"lines,omitempty"`
	Skipped    []string              `json:"skipped"`
}

// MutationResult 是一种语言的变异测试运行结果（AC-023-1）。
type MutationResult struct {
	Language string   `json:"language"`
	Files    []string `json:"files"`  // 送入工具的改动文件
	Exit     int      `json:"exit"`   // 工具退出码
	Output   []string `json:"output"` // 工具输出的最后 50 行
}

// MutationReport 是 harness check mutation 的报告。
type MutationReport struct {
	SourceHash string           `json:"sourceHash"`
	Base       string           `json:"base"` // 基线合并基点
	Results    []MutationResult `json:"results"`
	Skipped    []string         `json:"skipped"` // "<语言>: <原因>"：没有工具或工具未安装（AC-023-2）
}

// PerfResult 是一条非功能需求的测量结果（AC-027-2）。
type PerfResult struct {
	NFR     string    `json:"nfr"`
	Measure string    `json:"measure"` // 运行的测量命令
	Values  []float64 `json:"values"`  // 各次的数值
	Median  float64   `json:"median"`
	Error   string    `json:"error,omitempty"` // 命令失败或输出最后一行不是数值时的说明与输出末尾
}

// PerfReport 是 harness check perf 的报告。
type PerfReport struct {
	SourceHash string       `json:"sourceHash"`
	Results    []PerfResult `json:"results"`
}

// 报告的默认路径。
const (
	LintFile     = ".harness/reports/lint.json"
	UnitFile     = ".harness/reports/unit.json"
	MutationFile = ".harness/reports/mutation.json"
	PerfFile     = ".harness/reports/perf.json"
)

// LintPath 返回 lint 报告路径：lang 为空时为 lint.json，否则为 lint-<lang>.json（AC-061-3）。
func LintPath(root, lang string) string {
	if lang == "" {
		return filepath.Join(root, LintFile)
	}
	return filepath.Join(root, ".harness", "reports", "lint-"+lang+".json")
}

// UnitPath 返回 unit 报告路径：lang 为空时为 unit.json，否则为 unit-<lang>.json（AC-061-3）。
func UnitPath(root, lang string) string {
	if lang == "" {
		return filepath.Join(root, UnitFile)
	}
	return filepath.Join(root, ".harness", "reports", "unit-"+lang+".json")
}

// MergeLint 合并多份 lint 报告的问题列表并按文件、行号排序，SourceHash 置空（IF-033）。
func MergeLint(reps ...*LintReport) *LintReport {
	out := &LintReport{Issues: []LintIssue{}}
	for _, r := range reps {
		if r == nil {
			continue
		}
		out.Issues = append(out.Issues, r.Issues...)
	}
	sort.SliceStable(out.Issues, func(i, j int) bool {
		a, b := out.Issues[i], out.Issues[j]
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	return out
}

// MergeUnit 合并多份 unit 报告：同一接口取任一份通过且入口行已执行的结果，按 Lines 重算模块覆盖率
// （缺少 Lines 的旧报告直接取 Modules 中的值），合并 Skipped，SourceHash 置空（IF-033）。
func MergeUnit(reps ...*UnitReport) *UnitReport {
	out := &UnitReport{
		Interfaces: map[string]IFCoverage{},
		Modules:    map[string]float64{},
		Lines:      map[string]LineCount{},
		Skipped:    []string{},
	}
	fallback := map[string]float64{}
	for _, r := range reps {
		if r == nil {
			continue
		}
		for id, cov := range r.Interfaces {
			if prev, ok := out.Interfaces[id]; !ok || ifCovRank(cov) > ifCovRank(prev) {
				cp := cov
				if cov.Tests != nil {
					cp.Tests = append([]string(nil), cov.Tests...)
				} else {
					cp.Tests = []string{}
				}
				out.Interfaces[id] = cp
			}
		}
		for mod, lc := range r.Lines {
			cur := out.Lines[mod]
			cur.Hit += lc.Hit
			cur.Total += lc.Total
			out.Lines[mod] = cur
		}
		for mod, pct := range r.Modules {
			if _, hasLines := r.Lines[mod]; !hasLines {
				fallback[mod] = pct
			}
		}
		for _, s := range r.Skipped {
			if !slices.Contains(out.Skipped, s) {
				out.Skipped = append(out.Skipped, s)
			}
		}
	}
	for mod, pct := range fallback {
		out.Modules[mod] = pct
	}
	for mod, lc := range out.Lines {
		if lc.Total > 0 {
			out.Modules[mod] = math.Floor(float64(lc.Hit)*1000/float64(lc.Total)) / 10
		}
	}
	return out
}

func ifCovRank(c IFCoverage) int {
	switch {
	case c.Passed && c.EntryHit:
		return 3
	case len(c.Tests) > 0 && c.Passed:
		return 2
	case len(c.Tests) > 0:
		return 1
	default:
		return 0
	}
}

// ReadPerf 读取 perf 报告；文件不存在时返回 nil 与 nil 错误。
func ReadPerf(path string) (*PerfReport, error) {
	var r PerfReport
	if ok, err := readJSON(path, &r); !ok {
		return nil, err
	}
	return &r, nil
}

// Write 写入报告。
func (r *PerfReport) Write(path string) error {
	if r.Results == nil {
		r.Results = []PerfResult{}
	}
	return writeJSON(path, r)
}

// ReadMutation 读取 mutation 报告；文件不存在时返回 nil 与 nil 错误。
func ReadMutation(path string) (*MutationReport, error) {
	var r MutationReport
	if ok, err := readJSON(path, &r); !ok {
		return nil, err
	}
	return &r, nil
}

// Write 写入报告。
func (r *MutationReport) Write(path string) error {
	if r.Results == nil {
		r.Results = []MutationResult{}
	}
	if r.Skipped == nil {
		r.Skipped = []string{}
	}
	return writeJSON(path, r)
}

// ReadLint 读取 lint 报告；文件不存在时返回 nil 与 nil 错误（IF-033）。
//
// harness:IF-033
func ReadLint(path string) (*LintReport, error) {
	var r LintReport
	if ok, err := readJSON(path, &r); !ok {
		return nil, err
	}
	return &r, nil
}

// ReadUnit 读取 unit 报告；文件不存在时返回 nil 与 nil 错误。
func ReadUnit(path string) (*UnitReport, error) {
	var r UnitReport
	if ok, err := readJSON(path, &r); !ok {
		return nil, err
	}
	return &r, nil
}

// Write 写入报告，问题按文件、行号排序。
func (r *LintReport) Write(path string) error {
	if r.Issues == nil {
		r.Issues = []LintIssue{}
	}
	sort.SliceStable(r.Issues, func(i, j int) bool {
		a, b := r.Issues[i], r.Issues[j]
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	return writeJSON(path, r)
}

// Write 写入报告。
func (r *UnitReport) Write(path string) error {
	if r.Skipped == nil {
		r.Skipped = []string{}
	}
	return writeJSON(path, r)
}

func readJSON(path string, v any) (bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return false, err
	}
	return true, nil
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(v, "", "  ")
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
