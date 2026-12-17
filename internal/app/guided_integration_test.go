package app

import (
	"errors"
	"strings"
	"testing"
)

type seqChoiceTerm struct {
	interactive    bool
	choices        []string
	idx            int
	prompts, notes []string
}

func (f *seqChoiceTerm) IsInteractive() bool   { return f.interactive }
func (f *seqChoiceTerm) Confirm(p string) bool { c := f.Choose(p); return c == "y" || c == "yes" }
func (f *seqChoiceTerm) Choose(p string) string {
	f.prompts = append(f.prompts, p)
	if f.idx >= len(f.choices) {
		return "q"
	}
	c := f.choices[f.idx]
	f.idx++
	return c
}
func (f *seqChoiceTerm) Notify(m string)  { f.notes = append(f.notes, m) }
func (f *seqChoiceTerm) Identity() string { return "human <h@example.com>" }

func TestGuided_IF_086(t *testing.T) {
	// 1. 跨层修改：全局预检去顺序假阳性 + 终端逐批全部批准
	dir := cascadeRepo(t)
	defEdit(t, dir, "docs/PRD.md", "正常流程。", "全量引导流程。")
	defEdit(t, dir, "docs/architecture/overview.md", "- Coverage: 80", "- Coverage: 85")
	rep, err := PreflightAll(dir, false)
	if err != nil || rep.Nothing || len(rep.Violations) != 0 || len(rep.Batches) < 3 {
		t.Fatalf("PreflightAll 异常：err=%v rep=%+v", err, rep)
	}
	if txt := FormatGuidedPreflightText(rep); !strings.Contains(txt, "全局预检通过") || !strings.Contains(txt, rep.Batches[0].Digest) {
		t.Fatalf("文本输出不完整：\n%s", txt)
	}
	sum, err := ApproveGuided(dir, false, &seqChoiceTerm{interactive: true, choices: []string{"y", "y", "y", "y"}})
	if err != nil || sum.Remaining != 0 || sum.ApprovedUnits == 0 || defApprovalWarnings(t, dir) != "" {
		t.Fatalf("ApproveGuided 异常：err=%v sum=%+v warn=%s", err, sum, defApprovalWarnings(t, dir))
	}

	// 2. 违规前置阻断（首次提示前直接拦截）
	dirBad := cascadeRepo(t)
	defEdit(t, dirBad, "docs/PRD.md", "  - AC-001-1/E1: 异常\n",
		"  - AC-001-1/E1: 异常\n\n### FR-002 未来\n- Status: Active\n- Release: 2\n- Priority: P1\n\n- AC-002-1: 缺用例。\n  - AC-002-1/N1: 正常\n")
	termBad := &seqChoiceTerm{interactive: true, choices: []string{"y"}}
	var ve *ViolationsError
	if _, err := ApproveGuided(dirBad, false, termBad); !errors.As(err, &ve) || len(termBad.prompts) != 0 {
		t.Fatalf("违规应前置阻断：err=%v prompts=%d", err, len(termBad.prompts))
	}

	// 3. 跳过上游自动级联跳过下游 + 漂移拦截 + q 中途退出保留已批
	dirSkip := cascadeRepo(t)
	defEdit(t, dirSkip, "docs/PRD.md", "正常流程。", "跳过测试。")
	sess, err := NewGuidedSession(dirSkip, false, "human")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sess.SkipCurrent(); err != nil || sess.CurrentIndex() != -1 {
		t.Fatalf("跳过根批次应级联跳过全部下游：err=%v batches=%+v", err, sess.Batches())
	}

	dirDrift := cascadeRepo(t)
	defEdit(t, dirDrift, "docs/PRD.md", "正常流程。", "漂移测试。")
	sess2, _ := NewGuidedSession(dirDrift, false, "human")
	if _, err := sess2.ApproveCurrent(sess2.Batches()[0].Digest); err != nil {
		t.Fatal(err)
	}
	b1 := sess2.Batches()[sess2.CurrentIndex()]
	defEdit(t, dirDrift, "docs/architecture/overview.md", "- Coverage: 80", "- Coverage: 88")
	if _, err := sess2.ApproveCurrent(b1.Digest); !errors.Is(err, ErrDigestDrift) {
		t.Fatalf("磁盘改动后应返回 ErrDigestDrift，实际：%v", err)
	}

	dirQuit := cascadeRepo(t)
	defEdit(t, dirQuit, "docs/PRD.md", "正常流程。", "中途退出。")
	if sQuit, err := ApproveGuided(dirQuit, false, &seqChoiceTerm{interactive: true, choices: []string{"y", "q"}}); err != nil || sQuit.ApprovedUnits == 0 || sQuit.Remaining == 0 {
		t.Fatalf("中途退出异常：err=%v sum=%+v", err, sQuit)
	}
}
