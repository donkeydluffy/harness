package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/metrics"
	"github.com/donkeydluffy/harness/internal/preview"
	"github.com/donkeydluffy/harness/internal/shell"
)

var (
	serveApproval      = preview.ServeApproval
	serveOpenFunc      func(string) error
	serveIdleTimeout   time.Duration
	approveHookTimeout = 30 * time.Second
)

// guidedSessionAdapter 把 MOD-02 的 GuidedSession 适配为 MOD-24 的 ApprovalController（DIP，ADR-050）。
type guidedSessionAdapter struct {
	sess *app.GuidedSession
}

func (a *guidedSessionAdapter) Batches() []preview.ApprovalBatchView {
	src := a.sess.Batches()
	out := make([]preview.ApprovalBatchView, 0, len(src))
	for _, b := range src {
		uids := make([]string, 0, len(b.Units))
		for _, u := range b.Units {
			uids = append(uids, u.ID)
		}
		out = append(out, preview.ApprovalBatchView{
			ID:         b.ID,
			Layer:      b.Layer,
			File:       b.File,
			Title:      b.Title,
			Digest:     b.Digest,
			DependsOn:  append([]string(nil), b.DependsOn...),
			Status:     b.Status,
			SkipReason: b.SkipReason,
			UnitIDs:    uids,
			Diffs:      b.Diffs,
			Hints:      b.Hints,
		})
	}
	return out
}

func (a *guidedSessionAdapter) CurrentIndex() int { return a.sess.CurrentIndex() }

func (a *guidedSessionAdapter) ApproveCurrent(expectedDigest string) error {
	_, err := a.sess.ApproveCurrent(expectedDigest)
	if errors.Is(err, app.ErrDigestDrift) {
		return preview.ErrDigestDrift
	}
	return err
}

func (a *guidedSessionAdapter) SkipCurrent() error {
	_, err := a.sess.SkipCurrent()
	return err
}

func runGuidedApprove(root string, byUnit, noView bool, stdout, stderr io.Writer, start time.Time) int {
	term := makeTerminal(stdout)
	if !term.IsInteractive() {
		fmt.Fprintln(stderr, "harness approve:", app.ErrNotInteractive)
		return ExitViolated
	}
	if !noView {
		sess, err := app.NewGuidedSession(root, byUnit, term.Identity())
		if code, handled := handleApproveErr(err, stdout, stderr); handled {
			return code
		}
		app.RegisterRules()
		serr := serveApproval(root, &guidedSessionAdapter{sess: sess}, preview.ServeOptions{
			IdleTimeout: serveIdleTimeout,
			Notify:      term.Notify,
			OpenBrowser: true,
			OpenFunc:    serveOpenFunc,
		})
		switch {
		case serr == nil:
			sum := sess.Summary()
			finalizeApprove(root, sum, start, stderr)
			printGuidedSummary(stdout, sum)
			return ExitOK
		case errors.Is(serr, preview.ErrOpenBrowser):
			fmt.Fprintf(stderr, "harness approve: 无法自动打开浏览器（%v），自动回退终端按序确认\n", serr)
			// 落入下方终端引导批准流程
		case errors.Is(serr, preview.ErrPinLocked), errors.Is(serr, preview.ErrSessionTimeout):
			if sum := sess.Summary(); sum.ApprovedUnits > 0 {
				record(root, metrics.Event{Trigger: "approve_complete", Approved: sum.ApprovedUnits, Skipped: sum.SkippedUnits, Remaining: sum.Remaining}, start, stderr)
			}
			fmt.Fprintln(stderr, "harness approve:", serr)
			return ExitViolated
		default:
			fmt.Fprintln(stderr, "harness approve: 内部错误：", serr)
			return ExitInternal
		}
	}
	sum, err := app.ApproveGuided(root, byUnit, term)
	if code, handled := handleApproveErr(err, stdout, stderr); handled {
		return code
	}
	finalizeApprove(root, sum, start, stderr)
	printGuidedSummary(stdout, sum)
	return ExitOK
}

func handleApproveErr(err error, stdout, stderr io.Writer) (int, bool) {
	if err == nil {
		return ExitOK, false
	}
	var ve *app.ViolationsError
	switch {
	case errors.Is(err, app.ErrNothingPending):
		fmt.Fprintln(stdout, "没有待批准的内容，锁文件未改变")
		return ExitOK, true
	case errors.As(err, &ve):
		printReport(ve.Report, false, stdout, stderr)
		fmt.Fprintln(stderr, "harness approve: 检查未通过，拒绝批准")
		return ExitViolated, true
	case errors.Is(err, app.ErrNotInteractive), errors.Is(err, app.ErrDeclined):
		fmt.Fprintln(stderr, "harness approve:", err)
		return ExitViolated, true
	default:
		fmt.Fprintln(stderr, "harness approve: 内部错误：", err)
		return ExitInternal, true
	}
}

func printGuidedSummary(stdout io.Writer, sum app.ApproveSessionSummary) {
	fmt.Fprintf(stdout, "引导批准完成：已批准 %d 个单位，跳过 %d 个单位，剩余待批 %d 个单位（记录已写入 harness.lock）\n",
		sum.ApprovedUnits, sum.SkippedUnits, sum.Remaining)
}

// finalizeApprove 记录 approve_complete 事件；若全部待批清零且配置了 onApproveComplete 则执行完成钩子（失败仅告警不回滚，ADR-050）。
func finalizeApprove(root string, sum app.ApproveSessionSummary, start time.Time, stderr io.Writer) {
	record(root, metrics.Event{
		Trigger:   "approve_complete",
		Approved:  sum.ApprovedUnits,
		Skipped:   sum.SkippedUnits,
		Remaining: sum.Remaining,
	}, start, stderr)
	if sum.Remaining != 0 || strings.TrimSpace(sum.HookCmd) == "" {
		return
	}
	payload, _ := json.Marshal(sum)
	ctx, cancel := context.WithTimeout(context.Background(), approveHookTimeout)
	defer cancel()
	cmd := shell.Command(ctx, root, sum.HookCmd)
	cmd.Stdin = bytes.NewReader(payload)
	if out, err := cmd.CombinedOutput(); err != nil {
		detail := strings.TrimSpace(string(out))
		if detail != "" {
			fmt.Fprintf(stderr, "harness approve: 警告：onApproveComplete 钩子执行失败（harness.lock 已保留）：%v：%s\n", err, detail)
		} else {
			fmt.Fprintf(stderr, "harness approve: 警告：onApproveComplete 钩子执行失败（harness.lock 已保留）：%v\n", err)
		}
		record(root, metrics.Event{
			Trigger:   "approve_complete",
			Blocked:   true,
			Rules:     []string{"approve.hook"},
			Approved:  sum.ApprovedUnits,
			Skipped:   sum.SkippedUnits,
			Remaining: sum.Remaining,
		}, start, stderr)
	}
}

func waitApproveCmd(root string, args []string, stdout, stderr io.Writer) int {
	timeout := app.DefaultWaitApproveTimeout
	asJSON := false
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--json":
			asJSON = true
		case a == "--timeout":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "用法：harness wait-approve [--timeout <时长>] [--json]")
				return ExitInternal
			}
			i++
			d, err := time.ParseDuration(args[i])
			if err != nil || d <= 0 {
				fmt.Fprintf(stderr, "harness wait-approve: 无效的 --timeout 时长 %q\n", args[i])
				return ExitInternal
			}
			timeout = d
		case strings.HasPrefix(a, "--timeout="):
			raw := strings.TrimPrefix(a, "--timeout=")
			d, err := time.ParseDuration(raw)
			if err != nil || d <= 0 {
				fmt.Fprintf(stderr, "harness wait-approve: 无效的 --timeout 时长 %q\n", raw)
				return ExitInternal
			}
			timeout = d
		default:
			fmt.Fprintln(stderr, "用法：harness wait-approve [--timeout <时长>] [--json]")
			return ExitInternal
		}
	}
	rep, err := app.WaitApprove(context.Background(), root, timeout)
	if err != nil && !errors.Is(err, app.ErrWaitTimeout) {
		fmt.Fprintln(stderr, "harness wait-approve: 内部错误：", err)
		return ExitInternal
	}
	if asJSON {
		if jerr := encodeJSON(stdout, rep); jerr != nil {
			fmt.Fprintln(stderr, "harness wait-approve:", jerr)
			return ExitInternal
		}
	} else {
		fmt.Fprint(stdout, app.FormatWaitApproveText(rep))
	}
	if errors.Is(err, app.ErrWaitTimeout) {
		fmt.Fprintln(stderr, "harness wait-approve:", err)
		return ExitViolated
	}
	return ExitOK
}
