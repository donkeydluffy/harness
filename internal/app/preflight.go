package app

import (
	"fmt"
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// PreflightDisclaimer 是批准预检的只读免责声明（AC-074-3，ADR-046）。
const PreflightDisclaimer = "仅校验规则与上游链，未写入 harness.lock；需求与设计语义仍须人工评审"

// PreflightUnit 是预检报告中单个待批准单位的摘要（IF-073）。
type PreflightUnit struct {
	ID     string   `json:"id"`
	Kind   string   `json:"kind"`
	File   string   `json:"file"`
	Line   int      `json:"line"`
	Status string   `json:"status"` // added / modified / stale
	Cause  []string `json:"cause,omitempty"`
}

// PreflightSummary 汇总待批准批次的变更类型与级联影响数（IF-073）。
type PreflightSummary struct {
	Total    int `json:"total"`
	Added    int `json:"added"`
	Modified int `json:"modified"`
	Stale    int `json:"stale"`
	Cascade  int `json:"cascade"`
}

// PreflightReport 是批准前只读预检的结构化输出（IF-073，ADR-046）。
type PreflightReport struct {
	Target     string             `json:"target"`
	Cascade    bool               `json:"cascade"`
	Digest     string             `json:"digest"`
	Nothing    bool               `json:"nothing"`
	Disclaimer string             `json:"disclaimer"`
	Command    string             `json:"command"`
	Summary    PreflightSummary   `json:"summary"`
	Pending    []PreflightUnit    `json:"pending"`
	Violations []engine.Violation `json:"violations,omitempty"`
	Hints      []string           `json:"hints,omitempty"`
}

// Preflight 加载快照，计算目标范围内（可选级联）待批单位、8 位批次校验码（IF-072）与全部批准前校验结果
// （文档规则、未来版本用例完整性、上游硬阻断、批准前自定义规则及复用提示）。严格只读，不接收 Terminal，
// 不等待 .harness/snap/，永不写入锁文件（IF-073，ADR-046）。
//
// harness:IF-073
func Preflight(root, target string, cascade bool) (PreflightReport, error) {
	registerRules()
	s, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return PreflightReport{}, err
	}
	if !s.Lock.ByUnit() {
		if len(s.Lock.Legacy) > 0 {
			return PreflightReport{}, fmt.Errorf("锁文件是 Release 1 的按文件批准格式，先运行 harness lock 迁移")
		}
		lk := *s.Lock
		lk.Version = lock.UnitVersion
		lk.Units = map[string]lock.UnitApproval{}
		cp := *s
		cp.Lock = &lk
		s = &cp
	}

	var pending []approval.Pending
	if cascade {
		pending, err = approval.CascadePendingIn(s, target)
	} else {
		pending, err = approval.PendingIn(s, target)
	}
	if err != nil {
		return PreflightReport{}, err
	}
	pending, degraded := approval.HydratePending(s, pending)

	cmd := "harness approve " + target
	if cascade {
		cmd = "harness approve --cascade " + target
	}
	out := PreflightReport{
		Target:     target,
		Cascade:    cascade,
		Disclaimer: PreflightDisclaimer,
		Command:    cmd,
		Pending:    []PreflightUnit{},
	}
	if len(pending) == 0 {
		out.Nothing = true
		return out, nil
	}

	directSet := map[string]bool{}
	if cascade {
		if direct, derr := approval.PendingIn(s, target); derr == nil {
			for _, p := range direct {
				directSet[p.Unit.ID] = true
			}
		}
	}

	out.Digest = approval.BatchDigest(s, pending)
	rep := unitViolations(s, pending)
	out.Violations = rep.Violations
	states := approval.Evaluate(s)

	if degraded {
		out.Hints = append(out.Hints, "提示：缺少旧文本基线（.harness/approved-texts.json.gz 缺失或已损坏），差异展示将降级")
	}

	for _, p := range pending {
		st := states[p.Unit.ID]
		status := classifyPendingStatus(p, st)
		switch status {
		case "added":
			out.Summary.Added++
		case "modified":
			out.Summary.Modified++
		default:
			out.Summary.Stale++
		}
		if cascade && !directSet[p.Unit.ID] {
			out.Summary.Cascade++
		}
		out.Pending = append(out.Pending, PreflightUnit{
			ID:     p.Unit.ID,
			Kind:   string(p.Unit.Kind),
			File:   p.Unit.File,
			Line:   p.Unit.Line,
			Status: status,
			Cause:  st.Cause,
		})
		if hint := reusedCoversHint(s, p.Unit); hint != "" {
			out.Hints = append(out.Hints, hint)
		}
	}
	out.Summary.Total = len(out.Pending)
	return out, nil
}

func classifyPendingStatus(p approval.Pending, st approval.Status) string {
	if st.State == approval.Unapproved {
		return "added"
	}
	for _, c := range st.Cause {
		if c == p.Unit.ID {
			return "modified"
		}
	}
	if p.Before != "" && p.Before != p.Unit.Text {
		return "modified"
	}
	return "stale"
}

// FormatPreflightText 将预检报告格式化为终端可读文本（AC-074-1、AC-074-3）。
func FormatPreflightText(rep PreflightReport) string {
	var b strings.Builder
	if rep.Nothing {
		fmt.Fprintf(&b, "%s\n没有待批准的内容，锁文件未改变\n", rep.Disclaimer)
		return b.String()
	}
	fmt.Fprintf(&b, "%s\n", rep.Disclaimer)
	fmt.Fprintf(&b, "预检目标：%s（批次校验码：%s）\n", rep.Target, rep.Digest)
	fmt.Fprintf(&b, "影响摘要：共 %d 个单位（新增 %d，修改 %d，上游失效 %d", rep.Summary.Total, rep.Summary.Added, rep.Summary.Modified, rep.Summary.Stale)
	if rep.Cascade {
		fmt.Fprintf(&b, "，级联下游 %d", rep.Summary.Cascade)
	}
	b.WriteString("）\n")
	for _, u := range rep.Pending {
		switch u.Status {
		case "added":
			fmt.Fprintf(&b, "  + 新增 %s（%s:%d）\n", u.ID, u.File, u.Line)
		case "modified":
			fmt.Fprintf(&b, "  ~ 修改 %s（%s:%d）\n", u.ID, u.File, u.Line)
		default:
			fmt.Fprintf(&b, "  ! 失效 %s（%s:%d）：上游 %s 已变化\n", u.ID, u.File, u.Line, strings.Join(u.Cause, ", "))
		}
	}
	for _, h := range rep.Hints {
		fmt.Fprintf(&b, "  %s\n", h)
	}
	if len(rep.Violations) > 0 {
		b.WriteString("阻断违规：\n")
		for _, v := range rep.Violations {
			fmt.Fprintf(&b, "%s:%d: [%s] %s\n  修复：%s\n", v.File, v.Line, v.Rule, v.Msg, v.Fix)
		}
		return b.String()
	}
	fmt.Fprintf(&b, "预检通过（0 违规）。人工批准命令：%s\n", rep.Command)
	return b.String()
}
