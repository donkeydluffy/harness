package app

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ErrNothingPending 表示范围内没有待批准的单位（AC-047-2/B1）。
var ErrNothingPending = errors.New("没有待批准的内容")

// downstreamRules 要求下游已覆盖上游或与上游一致，批准单位时不运行（AC-047-2）：
// if.03 比对的是代码；task.07 要求任务的批准有效，正是批准任务要解决的问题。
var downstreamRules = []string{"trace.01", "task.02", "if.03", "task.07"}

// approveUnits 按批准单位批准（锁文件第 2 版，ADR-009）：列出 target 范围内待批准的单位与差异，
// 运行这些单位自身的检查并要求上游已批准，确认后写入批准记录。不修改产物文件。
// 确认之后 busy 报告有代理命令开始执行时不写锁文件，返回 errAgentStarted。
func approveUnits(root string, s *workspace.Snapshot, target string, cascade bool, t Terminal, busy func() bool) error {
	_, err := approveUnitsSummary(root, s, target, cascade, t, busy)
	return err
}

func approveUnitsSummary(root string, s *workspace.Snapshot, target string, cascade bool, t Terminal, busy func() bool) (ApproveSessionSummary, error) {
	pending, degraded, err := pendingWithTexts(s, target, cascade)
	if err != nil {
		return ApproveSessionSummary{}, err
	}
	if len(pending) == 0 {
		return ApproveSessionSummary{}, ErrNothingPending
	}

	if rep := unitViolations(s, pending); len(rep.Violations) > 0 {
		return ApproveSessionSummary{}, &ViolationsError{Report: rep}
	}
	digest := approval.BatchDigest(s, pending)
	states := approval.Evaluate(s)
	var b strings.Builder
	if degraded {
		b.WriteString("提示：缺少旧文本基线（.harness/approved-texts.json.gz 缺失或已损坏），以下差异仅作参考\n")
	}
	batch := review(s, pending)
	batch.target, batch.cascade = target, cascade
	for _, p := range pending {
		st := states[p.Unit.ID]
		switch {
		case st.State == approval.Unapproved:
			fmt.Fprintf(&b, "新增 %s（%s:%d）\n", p.Unit.ID, p.Unit.File, p.Unit.Line)
		case p.Before == "" && degraded:
			fmt.Fprintf(&b, "修改 %s（%s:%d）\n", p.Unit.ID, p.Unit.File, p.Unit.Line)
		case p.Before != p.Unit.Text:
			fmt.Fprintf(&b, "修改 %s（%s:%d）\n", p.Unit.ID, p.Unit.File, p.Unit.Line)
		default:
			fmt.Fprintf(&b, "失效 %s（%s:%d）：上游 %s 已变化\n", p.Unit.ID, p.Unit.File, p.Unit.Line, strings.Join(st.Cause, ", "))
		}
		for _, l := range lineDiff(p.Before, p.Unit.Text) {
			b.WriteString("    " + l + "\n")
		}
		if hint := reusedCoversHint(s, p.Unit); hint != "" {
			b.WriteString("    " + hint + "\n")
		}
	}
	fmt.Fprintf(&b, "批次校验码：%s\n批准以上 %d 个单位？输入 y 确认：", digest, len(pending))
	if !t.Confirm(b.String()) {
		return ApproveSessionSummary{}, ErrDeclined
	}
	return batch.commit(root, digest, t.Identity(), busy)
}

// unitViolations 返回待批准单位自身的检查结果：产物文档规则中不要求下游覆盖的那些，只保留落在这些单位内的违规；
// 再加上未批准的上游（AC-047-3）。同一批中一起批准的上游视为已批准。
func unitViolations(s *workspace.Snapshot, pending []approval.Pending) engine.Report {
	skip := map[string]bool{}
	for _, id := range append(append([]string{}, downstreamRules...), engine.CoverageRules...) {
		skip[id] = true
	}
	var ids []string
	for _, id := range docRules().IDs {
		if !skip[id] && !strings.HasPrefix(id, "approve.") {
			ids = append(ids, id)
		}
	}
	rep := engine.Run(provisionalSnapshot(s, pending), engine.Selector{IDs: ids})
	var keep []engine.Violation
	for _, v := range rep.Violations {
		for _, p := range pending {
			if p.Unit.Owns(v.File, v.Line) {
				keep = append(keep, v)
				break
			}
		}
	}
	keep = append(keep, approveCaseViolations(s, pending, keep)...)
	keep = append(keep, approveChecks(s, pending)...)
	batch := map[string]bool{}
	for _, p := range pending {
		batch[p.Unit.ID] = true
	}
	states := approval.Evaluate(s)
	for _, p := range pending {
		for _, up := range p.Unit.Upstream {
			if st := states[up]; !batch[up] && st.State != approval.Approved {
				keep = append(keep, engine.Violation{Rule: "approve.01", File: p.Unit.File, Line: p.Unit.Line,
					Msg: fmt.Sprintf("%s 引用的 %s %s，不能批准", p.Unit.ID, up, describe(st)),
					Fix: "先批准上游：harness approve " + up})
			}
		}
	}
	rep.Violations = keep
	return rep
}

// provisionalSnapshot 返回一个浅拷贝快照，把同批待批准单位临时写入锁文件副本，
// 使 deps.05 等校验 ADR 批准状态的文档规则与“同一批中一起批准的上游视为已批准”一致。
func provisionalSnapshot(s *workspace.Snapshot, pending []approval.Pending) *workspace.Snapshot {
	if !s.Lock.ByUnit() || len(pending) == 0 {
		return s
	}
	units := make([]approval.Unit, len(pending))
	for i, p := range pending {
		units[i] = p.Unit
	}
	lk := *s.Lock
	lk.Units = make(map[string]lock.UnitApproval, len(s.Lock.Units)+len(pending))
	for k, v := range s.Lock.Units {
		lk.Units[k] = v
	}
	for id, rec := range approval.Record(s, units, "pending", now()) {
		lk.Units[id] = rec
	}
	cp := *s
	cp.Lock = &lk
	return &cp
}

// describe 用文字说明非 approved 的状态。
func describe(st approval.Status) string {
	if st.State == approval.Unapproved {
		return "未批准"
	}
	return "批准已失效（" + strings.Join(st.Cause, ", ") + " 已变化）"
}

var approveCaseRe = regexp.MustCompile(`^(AC-N?\d+-\d+)/([NBE])\d+$`)

// approveCaseViolations 校验待批准的 Active 需求的验收用例完整性：
// 即使 Release 大于 Current-Release，只要某条验收标准已编写至少一条未 Removed 用例，
// 就要求同时具备至少一个 N 用例和一个 B 或 E 用例（AC-065-3，ADR-036）；0 条用例的未来版本占位不拒绝。
// 已由 prd.07 报告过的行不重复添加。
func approveCaseViolations(s *workspace.Snapshot, pending []approval.Pending, existing []engine.Violation) []engine.Violation {
	seen := map[string]bool{}
	for _, v := range existing {
		if v.Rule == "prd.07" {
			seen[fmt.Sprintf("%s:%d", v.File, v.Line)] = true
		}
	}
	var out []engine.Violation
	for _, p := range pending {
		e := s.Project.ByID[p.Unit.ID]
		if e == nil || (e.Kind != "FR" && e.Kind != "NFR") || e.Fields["Status"] != "Active" {
			continue
		}
		for _, it := range e.Items {
			if seen[fmt.Sprintf("%s:%d", e.File, it.Line)] {
				continue
			}
			var count int
			var n, be bool
			for _, c := range it.Children {
				m := approveCaseRe.FindStringSubmatch(c.ID)
				if m == nil || m[1] != it.ID || workspace.CaseRemoved(c.Text) {
					continue
				}
				count++
				n = n || m[2] == "N"
				be = be || m[2] == "B" || m[2] == "E"
			}
			if count > 0 && (!n || !be) {
				out = append(out, engine.Violation{
					Rule: "prd.07",
					File: e.File,
					Line: it.Line,
					Msg:  fmt.Sprintf("验收标准 %s 需要至少一个 N 用例和一个 B 或 E 用例", it.ID),
					Fix:  `在验收标准下缩进两格列出用例 "  - AC-001-1/N1: …"，类别只能是 N、B、E，每条验收标准至少一个 N 和一个 B 或 E`,
				})
			}
		}
	}
	return out
}

// lineDiff 返回 before 到 after 的逐行差异，删除行前加 "- "，新增行前加 "+ "，相同行省略。
func lineDiff(before, after string) []string {
	a, b := split(before), split(after)
	// 最长公共子序列
	n, m := len(a), len(b)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []string
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			i, j = i+1, j+1
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			out = append(out, "+ "+b[j])
			j++
		default:
			out = append(out, "- "+a[i])
			i++
		}
	}
	return out
}

func split(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// reusedCoversHint 在展示待批准任务时提示其 Covers 中已被 Done 任务覆盖的条目（AC-068-2）。
func reusedCoversHint(s *workspace.Snapshot, u approval.Unit) string {
	if u.Kind != approval.Task {
		return ""
	}
	t := s.Project.ByID[u.ID]
	if t == nil {
		return ""
	}
	d := s.Doc("docs/tasks.md")
	if d == nil {
		return ""
	}
	coveredBy := map[string][]string{}
	for _, e := range d.Entities {
		if e.Kind != "T" || e.ID == t.ID || e.Fields["Status"] != "Done" {
			continue
		}
		for _, c := range e.List("Covers") {
			coveredBy[c] = append(coveredBy[c], e.ID)
		}
	}
	var dupRefs []string
	doneSet := map[string]bool{}
	for _, ref := range t.List("Covers") {
		ids := coveredBy[ref]
		if len(ids) == 0 && strings.HasPrefix(ref, "AC-") {
			for _, req := range s.Project.ByKind["FR"] {
				for _, it := range req.Items {
					if it.ID == ref {
						ids = coveredBy[req.ID]
					}
				}
			}
		}
		if len(ids) > 0 {
			dupRefs = append(dupRefs, ref)
			for _, id := range ids {
				doneSet[id] = true
			}
		}
	}
	if len(dupRefs) == 0 {
		return ""
	}
	var doneIDs []string
	for id := range doneSet {
		doneIDs = append(doneIDs, id)
	}
	sort.Strings(doneIDs)
	return fmt.Sprintf("提示：Covers 中的 %s 已被已完成任务（%s）覆盖", strings.Join(dupRefs, ", "), strings.Join(doneIDs, ", "))
}

func pendingWithTexts(s *workspace.Snapshot, target string, cascade bool) ([]approval.Pending, bool, error) {
	if cascade {
		pending, err := approval.CascadePendingIn(s, target)
		if err != nil {
			return nil, false, err
		}
		return approval.HydratePending(s, pending)
	}
	pending, err := approval.PendingIn(s, target)
	for _, p := range pending {
		if p.TextMissing {
			return pending, true, err
		}
	}
	return pending, false, err
}
