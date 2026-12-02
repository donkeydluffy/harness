package builtin

import (
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// perf02：非功能需求的 Measure 与 Threshold 成对出现，Threshold 为比较符（<=、<、>=、>）加数值（AC-027-2）。
type perf02 struct{}

func (perf02) ID() string       { return "perf.02" }
func (perf02) Covers() []string { return []string{"AC-027-2"} }
func (perf02) Fix() string {
	return "同时写 - Measure: <测量命令>（标准输出最后一行为数值）与 - Threshold: <比较符> <数值>，如 - Threshold: <= 200"
}

func (perf02) Check(s *workspace.Snapshot) []engine.Violation {
	var out []engine.Violation
	for _, e := range s.Project.ByKind["NFR"] {
		m, th := strings.TrimSpace(e.Fields["Measure"]), strings.TrimSpace(e.Fields["Threshold"])
		msg := ""
		switch {
		case m == "" && th == "":
			continue
		case th == "":
			msg = e.ID + " 声明了 Measure 但没有 Threshold"
		case m == "":
			msg = e.ID + " 声明了 Threshold 但没有 Measure"
		default:
			if _, _, ok := parseThreshold(th); !ok {
				msg = e.ID + " 的 Threshold " + th + " 不是比较符（<=、<、>=、>）加数值"
			}
		}
		if msg != "" {
			out = append(out, engine.Violation{File: e.File, Line: e.Line, Msg: msg})
		}
	}
	return out
}

var thresholdOps = []string{"<=", ">=", "<", ">"}

// parseThreshold 解析形如 "<= 200" 的阈值。
func parseThreshold(v string) (string, float64, bool) {
	v = strings.TrimSpace(v)
	for _, op := range thresholdOps {
		if rest, ok := strings.CutPrefix(v, op); ok {
			n, err := strconv.ParseFloat(strings.TrimSpace(rest), 64)
			return op, n, err == nil
		}
	}
	return "", 0, false
}
