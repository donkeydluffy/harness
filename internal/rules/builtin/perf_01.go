package builtin

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// perf01：声明了 Measure 的 Active 非功能需求，perf 报告须存在、未过期，测量成功且中位数满足 Threshold（AC-027-2）。
// 只读报告，不运行测量命令（ADR-011、ADR-026）。Threshold 格式不合法时由 perf.02 报告，这里跳过。
type perf01 struct{}

func (perf01) ID() string          { return "perf.01" }
func (perf01) Covers() []string    { return []string{"AC-027-2"} }
func (perf01) Needs() engine.Input { return engine.InputSources | engine.InputTests }
func (perf01) Fix() string {
	return "优化到阈值以内，或修正测量命令后运行 harness check perf 重新生成报告；阈值本身要改时登记需求变更"
}

func (perf01) Check(s *workspace.Snapshot) []engine.Violation {
	var nfrs []*nfrMeasure
	for _, e := range s.Project.ByKind["NFR"] {
		if m := measureOf(e.Fields); m != nil && e.Fields["Status"] == "Active" {
			m.id, m.file, m.line = e.ID, e.File, e.Line
			nfrs = append(nfrs, m)
		}
	}
	if len(nfrs) == 0 {
		return nil
	}
	at := func(msg string) []engine.Violation {
		return []engine.Violation{{File: testreport.PerfFile, Line: 1, Msg: msg}}
	}
	switch {
	case s.PerfErr != nil:
		return at("perf 报告无法读取：" + s.PerfErr.Error())
	case s.Perf == nil:
		return at("没有 perf 报告；运行 harness check perf 生成")
	case s.Perf.SourceHash != s.SourceHash():
		return at("perf 报告已过期：生成报告后源码有改动；运行 harness check perf 重新生成")
	}
	results := map[string]testreport.PerfResult{}
	for _, r := range s.Perf.Results {
		results[r.NFR] = r
	}
	var out []engine.Violation
	add := func(m *nfrMeasure, format string, a ...any) {
		out = append(out, engine.Violation{File: m.file, Line: m.line, Msg: m.id + " " + fmt.Sprintf(format, a...)})
	}
	for _, m := range nfrs {
		r, ok := results[m.id]
		switch {
		case !ok || r.Measure != m.cmd:
			add(m, "的测量结果不在 perf 报告中或测量命令已改；运行 harness check perf 重新生成")
		case r.Error != "":
			add(m, "测量失败：%s", r.Error)
		case !m.pass(r.Median):
			add(m, "测量中位数 %s 不满足阈值 %s %s（各次：%s）", num(r.Median), m.op, num(m.limit), nums(r.Values))
		}
	}
	return out
}

// nfrMeasure 是一条非功能需求声明的测量命令与阈值。
type nfrMeasure struct {
	id, file, cmd, op string
	line              int
	limit             float64
}

// measureOf 解析 Measure 与 Threshold 字段；没有 Measure 或 Threshold 不合法时返回 nil。
func measureOf(f map[string]string) *nfrMeasure {
	cmd := strings.TrimSpace(f["Measure"])
	op, limit, ok := parseThreshold(f["Threshold"])
	if cmd == "" || !ok {
		return nil
	}
	return &nfrMeasure{cmd: cmd, op: op, limit: limit}
}

func (m *nfrMeasure) pass(v float64) bool {
	switch m.op {
	case "<=":
		return v <= m.limit
	case "<":
		return v < m.limit
	case ">=":
		return v >= m.limit
	default:
		return v > m.limit
	}
}

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func nums(vs []float64) string {
	parts := make([]string, len(vs))
	for i, v := range vs {
		parts[i] = num(v)
	}
	return strings.Join(parts, ", ")
}
