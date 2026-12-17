package app

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ErrDigestDrift 与 ErrOutOfOrder 分别表示批次内容漂移与跳序提交（AC-083-2/E1）。
var (
	ErrDigestDrift = errors.New("批次内容已变化，校验码漂移，请刷新后重新审阅")
	ErrOutOfOrder  = errors.New("必须按拓扑顺序处理当前首位待批批次")
)

// ChoiceTerminal 是 Terminal 的可选扩展，支持引导批准的 y/s/q 三选输入（AC-082-3）。
type ChoiceTerminal interface {
	Terminal
	Choose(prompt string) string
}

// GuidedBatchSummary 是引导批准计划中单个有序批次的摘要与差异（IF-086，ADR-050）。
type GuidedBatchSummary struct {
	ID         string              `json:"id"`
	Layer      string              `json:"layer"`
	File       string              `json:"file"`
	Title      string              `json:"title"`
	Digest     string              `json:"digest"`
	DependsOn  []string            `json:"dependsOn,omitempty"`
	Status     string              `json:"status"` // pending / approved / skipped
	SkipReason string              `json:"skipReason,omitempty"`
	Units      []PreflightUnit     `json:"units"`
	Diffs      map[string][]string `json:"diffs,omitempty"`
	Hints      []string            `json:"hints,omitempty"`
}

// GuidedPreflightReport 是无参全局试算预检的结构化报告（IF-086，ADR-050）。
type GuidedPreflightReport struct {
	ByUnit     bool                 `json:"byUnit"`
	Nothing    bool                 `json:"nothing"`
	Disclaimer string               `json:"disclaimer"`
	Cycle      []string             `json:"cycle,omitempty"`
	Summary    PreflightSummary     `json:"summary"`
	Batches    []GuidedBatchSummary `json:"batches"`
	Violations []engine.Violation   `json:"violations,omitempty"`
	Hints      []string             `json:"hints,omitempty"`
}

// ApproveSessionSummary 汇总一次批准会话的结果与下一步指引（IF-086，ADR-050）。
type ApproveSessionSummary struct {
	ApprovedUnits int      `json:"approvedUnits"`
	SkippedUnits  int      `json:"skippedUnits"`
	Remaining     int      `json:"remaining"`
	Ready         []string `json:"ready"`
	InProgress    []string `json:"inProgress"`
	NextSkill     string   `json:"nextSkill"`
	HookCmd       string   `json:"-"`
}

func loadUnitSnapshot(root string) (*workspace.Snapshot, error) {
	s, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return nil, err
	}
	if !s.Lock.ByUnit() {
		if len(s.Lock.Legacy) > 0 {
			return nil, fmt.Errorf("锁文件是 Release 1 的按文件批准格式，先运行 harness lock 迁移")
		}
		lk := *s.Lock
		lk.Version, lk.Units = lock.UnitVersion, map[string]lock.UnitApproval{}
		cp := *s
		cp.Lock = &lk
		s = &cp
	}
	return s, nil
}

// PreflightAll 扫描全项目全部待批与失效单位，经 IF-085 生成全局拓扑批次，并将全部队列写入临时快照试算批准前规则，
// 消除前置未批上游引发的假性 approve.01 报错，一次性暴露全部真实阻断违规与成环引用（IF-086，ADR-050）。
//
// harness:IF-086
func PreflightAll(root string, byUnit bool) (GuidedPreflightReport, error) {
	registerRules()
	s, err := loadUnitSnapshot(root)
	if err != nil {
		return GuidedPreflightReport{}, err
	}
	plan, err := approval.Plan(s, byUnit)
	if err != nil {
		return GuidedPreflightReport{}, err
	}
	out := GuidedPreflightReport{ByUnit: byUnit, Disclaimer: PreflightDisclaimer, Batches: []GuidedBatchSummary{}}
	if len(plan.Cycle) > 0 {
		out.Cycle = plan.Cycle
		out.Violations = []engine.Violation{{
			Rule: "approve.01", File: "docs/PRD.md", Line: 1,
			Msg: fmt.Sprintf("检测到上游引用环，无法生成拓扑批准顺序：%s", strings.Join(plan.Cycle, ", ")),
			Fix: "打破上述单位之间的循环 Relates/Covers 引用后重试",
		}}
		return out, nil
	}
	if len(plan.All) == 0 {
		out.Nothing = true
		return out, nil
	}
	if plan.Degraded {
		out.Hints = append(out.Hints, "提示：缺少旧文本基线（.harness/approved-texts.json.gz 缺失或已损坏），差异展示将降级")
	}
	out.Violations = unitViolations(s, plan.All).Violations
	states := approval.Evaluate(s)
	for _, b := range plan.Batches {
		gb := GuidedBatchSummary{
			ID: b.ID, Layer: b.Layer, File: b.File, Title: b.Title, Digest: b.Digest,
			DependsOn: append([]string(nil), b.DependsOn...), Status: "pending",
			Units: make([]PreflightUnit, 0, len(b.Units)), Diffs: map[string][]string{},
		}
		for _, p := range b.Units {
			st := states[p.Unit.ID]
			status := classifyPendingStatus(p, st)
			if status == "added" {
				out.Summary.Added++
			} else if status == "modified" {
				out.Summary.Modified++
			} else {
				out.Summary.Stale++
			}
			gb.Units = append(gb.Units, PreflightUnit{ID: p.Unit.ID, Kind: string(p.Unit.Kind), File: p.Unit.File, Line: p.Unit.Line, Status: status, Cause: st.Cause})
			if diff := lineDiff(p.Before, p.Unit.Text); len(diff) > 0 {
				gb.Diffs[p.Unit.ID] = diff
			}
			if h := reusedCoversHint(s, p.Unit); h != "" {
				gb.Hints, out.Hints = append(gb.Hints, h), append(out.Hints, h)
			}
		}
		out.Batches = append(out.Batches, gb)
	}
	out.Summary.Total = len(plan.All)
	return out, nil
}

// FormatGuidedPreflightText 将全量拓扑预检报告格式化为终端可读文本（AC-082-1、AC-082-2）。
func FormatGuidedPreflightText(rep GuidedPreflightReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", rep.Disclaimer)
	if rep.Nothing {
		return b.String() + "没有待批准的内容，锁文件未改变\n"
	}
	if len(rep.Cycle) == 0 {
		fmt.Fprintf(&b, "全局拓扑预检：共 %d 批，%d 个单位（新增 %d，修改 %d，上游失效 %d）\n",
			len(rep.Batches), rep.Summary.Total, rep.Summary.Added, rep.Summary.Modified, rep.Summary.Stale)
		glyphs := map[string]string{"added": "+ 新增", "modified": "~ 修改", "stale": "! 失效"}
		for i, bt := range rep.Batches {
			fmt.Fprintf(&b, "  %d. [%s] %s（校验码：%s，%d 个单位）\n", i+1, bt.ID, bt.Title, bt.Digest, len(bt.Units))
			for _, u := range bt.Units {
				fmt.Fprintf(&b, "     %s %s（%s:%d）\n", glyphs[u.Status], u.ID, u.File, u.Line)
			}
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
	cmd := "harness approve"
	if rep.ByUnit {
		cmd = "harness approve --by-unit"
	}
	return b.String() + fmt.Sprintf("全局预检通过（0 违规）。人工批准命令：%s\n", cmd)
}

// GuidedSession 封装全量拓扑引导批准的有状态批次控制器，供终端与回环网页共享（IF-086，ADR-050）。
type GuidedSession struct {
	mu                          sync.Mutex
	root, identity              string
	batches                     []GuidedBatchSummary
	approvedUnits, skippedUnits int
}

// NewGuidedSession 运行全量预检并在 0 违规且无环时构造引导会话（IF-086）。
func NewGuidedSession(root string, byUnit bool, identity string) (*GuidedSession, error) {
	rep, err := PreflightAll(root, byUnit)
	if err != nil {
		return nil, err
	}
	if len(rep.Violations) > 0 {
		return nil, &ViolationsError{Report: engine.Report{Violations: rep.Violations}}
	}
	if rep.Nothing {
		return nil, ErrNothingPending
	}
	if identity == "" {
		identity = "unknown"
	}
	return &GuidedSession{root: root, identity: identity, batches: rep.Batches}, nil
}

func (g *GuidedSession) Batches() []GuidedBatchSummary {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]GuidedBatchSummary(nil), g.batches...)
}

func (g *GuidedSession) CurrentIndex() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	for i := range g.batches {
		if g.batches[i].Status == "pending" {
			return i
		}
	}
	return -1
}

// ApproveCurrent 现场重载快照、校验批次校验码与规则后落盘批准当前首位批次（AC-082-3、AC-083-2）。
func (g *GuidedSession) ApproveCurrent(expectedDigest string) (GuidedBatchSummary, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	idx := -1
	for i := range g.batches {
		if g.batches[i].Status == "pending" {
			idx = i
			break
		}
	}
	if idx < 0 {
		return GuidedBatchSummary{}, ErrNothingPending
	}
	b := &g.batches[idx]
	s, err := loadUnitSnapshot(g.root)
	if err != nil {
		return GuidedBatchSummary{}, err
	}
	if since, running := gate.Running(g.root); running && time.Since(since) < staleAfter {
		return GuidedBatchSummary{}, errAgentStarted
	}
	byID := map[string]approval.Unit{}
	for _, u := range approval.Units(s) {
		byID[u.ID] = u
	}
	live, units := make([]approval.Pending, 0, len(b.Units)), make([]approval.Unit, 0, len(b.Units))
	for _, pu := range b.Units {
		u, ok := byID[pu.ID]
		if !ok {
			return GuidedBatchSummary{}, ErrDigestDrift
		}
		live, units = append(live, approval.Pending{Unit: u, Before: s.Lock.Units[u.ID].Text}), append(units, u)
	}
	if expectedDigest != "" && approval.BatchDigest(s, live) != expectedDigest {
		return GuidedBatchSummary{}, ErrDigestDrift
	}
	if rep := unitViolations(s, live); len(rep.Violations) > 0 {
		return GuidedBatchSummary{}, &ViolationsError{Report: rep}
	}
	for id, rec := range approval.Record(s, units, g.identity, now()) {
		s.Lock.Units[id] = rec
	}
	if err := writeSlimLock(g.root, s.Lock, nil); err != nil {
		return GuidedBatchSummary{}, err
	}
	b.Status = "approved"
	g.approvedUnits += len(units)
	return *b, nil
}

// SkipCurrent 跳过当前首位批次，并自动级联跳过直接或传递依赖它的下游批次（AC-082-3、AC-083-2）。
func (g *GuidedSession) SkipCurrent() (GuidedBatchSummary, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	idx := -1
	for i := range g.batches {
		if g.batches[i].Status == "pending" {
			idx = i
			break
		}
	}
	if idx < 0 {
		return GuidedBatchSummary{}, ErrNothingPending
	}
	g.batches[idx].Status, g.batches[idx].SkipReason = "skipped", "人工跳过"
	g.skippedUnits += len(g.batches[idx].Units)
	skipped := map[string]bool{g.batches[idx].ID: true}
	for j := idx + 1; j < len(g.batches); j++ {
		if g.batches[j].Status != "pending" {
			continue
		}
		var hit []string
		for _, dep := range g.batches[j].DependsOn {
			if skipped[dep] {
				hit = append(hit, dep)
			}
		}
		if len(hit) > 0 {
			g.batches[j].Status, g.batches[j].SkipReason = "skipped", "上游批次 "+strings.Join(hit, ", ")+" 已跳过"
			g.skippedUnits += len(g.batches[j].Units)
			skipped[g.batches[j].ID] = true
		}
	}
	return g.batches[idx], nil
}

func (g *GuidedSession) Summary() ApproveSessionSummary {
	g.mu.Lock()
	a, sk := g.approvedUnits, g.skippedUnits
	g.mu.Unlock()
	return BuildApproveSummary(g.root, a, sk)
}

func BuildApproveSummary(root string, approved, skipped int) ApproveSessionSummary {
	out := ApproveSessionSummary{ApprovedUnits: approved, SkippedUnits: skipped, Ready: []string{}, InProgress: []string{}}
	s, err := loadUnitSnapshot(root)
	if err != nil {
		return out
	}
	if plan, err := approval.Plan(s, false); err == nil {
		out.Remaining = len(plan.All)
	}
	sum := approval.Summarize(s)
	if sum.Ready != nil {
		out.Ready = sum.Ready
	}
	if sum.InProgress != nil {
		out.InProgress = sum.InProgress
	}
	out.NextSkill = sum.Skill
	if s.Config != nil {
		out.HookCmd = strings.TrimSpace(s.Config.OnApproveComplete)
	}
	return out
}

// ApproveGuided 在交互式终端按拓扑批次依次提示 y/s/q 确认并逐批落盘（IF-086，AC-082-3）。
func ApproveGuided(root string, byUnit bool, t Terminal) (ApproveSessionSummary, error) {
	if !t.IsInteractive() {
		return ApproveSessionSummary{}, ErrNotInteractive
	}
	var accepted time.Time
	if err := awaitAgent(root, t, &accepted); err != nil {
		return ApproveSessionSummary{}, err
	}
	sess, err := NewGuidedSession(root, byUnit, t.Identity())
	if err != nil {
		return ApproveSessionSummary{}, err
	}
	for idx := sess.CurrentIndex(); idx >= 0; idx = sess.CurrentIndex() {
		batches := sess.Batches()
		bt := batches[idx]
		var prompt strings.Builder
		fmt.Fprintf(&prompt, "\n[%d/%d] %s %s（批次校验码：%s，%d 个单位）\n", idx+1, len(batches), bt.ID, bt.Title, bt.Digest, len(bt.Units))
		for _, u := range bt.Units {
			fmt.Fprintf(&prompt, "  - %s (%s:%d) [%s]\n", u.ID, u.File, u.Line, u.Status)
			for _, l := range bt.Diffs[u.ID] {
				prompt.WriteString("    " + l + "\n")
			}
		}
		for _, h := range bt.Hints {
			prompt.WriteString("  " + h + "\n")
		}
		prompt.WriteString("批准此批？输入 y 批准 / s 跳过 / q 退出：")
		choice := "q"
		if ct, ok := t.(ChoiceTerminal); ok {
			choice = strings.ToLower(strings.TrimSpace(ct.Choose(prompt.String())))
		} else if t.Confirm(prompt.String()) {
			choice = "y"
		}
		switch choice {
		case "y", "yes":
			if err := awaitAgent(root, t, &accepted); err != nil {
				return sess.Summary(), err
			}
			if _, err := sess.ApproveCurrent(bt.Digest); err != nil {
				return sess.Summary(), err
			}
			t.Notify(fmt.Sprintf("已批准 %s（%s）\n", bt.ID, bt.Title))
		case "s", "skip":
			if _, err := sess.SkipCurrent(); err != nil {
				return sess.Summary(), err
			}
			t.Notify(fmt.Sprintf("已跳过 %s，依赖它的下游批次已自动标记跳过\n", bt.ID))
		default:
			t.Notify("已退出引导批准，此前已批准的批次已写入 harness.lock\n")
			return sess.Summary(), nil
		}
	}
	return sess.Summary(), nil
}
