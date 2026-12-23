package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
)

// ErrWaitTimeout 表示 harness wait-approve 在超时前仍有未批准或失效单位（AC-083-3/E1）。
var ErrWaitTimeout = errors.New("等待人工批准超时，仍有待批准单位")

// DefaultWaitApproveTimeout 是 wait-approve 的默认超时时间（AC-083-3）。
const DefaultWaitApproveTimeout = 30 * time.Minute

// waitPollEvery 便于测试加速轮询。
var waitPollEvery = 500 * time.Millisecond

// WaitApproveReport 是只读等待唤醒命令的结构化输出（IF-086，ADR-050）。
type WaitApproveReport struct {
	Completed  bool     `json:"completed"`
	Remaining  int      `json:"remaining"`
	Ready      []string `json:"ready"`
	InProgress []string `json:"inProgress"`
	NextSkill  string   `json:"nextSkill"`
	PendingIDs []string `json:"pendingIds,omitempty"`
}

func snapshotWaitReport(root string) (WaitApproveReport, error) {
	s, err := loadUnitSnapshot(root)
	if err != nil {
		return WaitApproveReport{}, err
	}
	plan, err := approval.Plan(s, false)
	if err != nil {
		return WaitApproveReport{}, err
	}
	sum := approval.Summarize(s)
	rep := WaitApproveReport{
		Ready:      []string{},
		InProgress: []string{},
		NextSkill:  sum.Skill,
	}
	if sum.Ready != nil {
		rep.Ready = sum.Ready
	}
	if sum.InProgress != nil {
		rep.InProgress = sum.InProgress
	}
	if len(plan.Cycle) > 0 {
		rep.Remaining = len(plan.Cycle)
		rep.PendingIDs = append([]string(nil), plan.Cycle...)
		return rep, nil
	}
	if len(plan.All) == 0 {
		rep.Completed = true
		return rep, nil
	}
	rep.Remaining = len(plan.All)
	rep.PendingIDs = make([]string, 0, len(plan.All))
	for _, p := range plan.All {
		rep.PendingIDs = append(rep.PendingIDs, p.Unit.ID)
	}
	return rep, nil
}

// WaitApprove 严格只读地等待项目全部待批准与失效单位清零：启动时已清零则立即返回，
// 否则按轮询间隔监听直至清零或超时（IF-086，AC-083-3，ADR-050）。永不写入锁文件。
func WaitApprove(ctx context.Context, root string, timeout time.Duration) (WaitApproveReport, error) {
	if timeout <= 0 {
		timeout = DefaultWaitApproveTimeout
	}
	deadline, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	type result struct {
		rep WaitApproveReport
		err error
	}
	latest := WaitApproveReport{Remaining: -1, Ready: []string{}, InProgress: []string{}}
	expired := func() (WaitApproveReport, error) {
		if ctx.Err() != nil {
			return latest, ctx.Err()
		}
		if latest.Remaining < 0 {
			return latest, fmt.Errorf("%w：状态不可读，请重试或由写入者恢复未决事务", ErrWaitTimeout)
		}
		return latest, ErrWaitTimeout
	}
	for {
		if deadline.Err() != nil {
			return expired()
		}
		read := make(chan result, 1)
		go func() { rep, err := snapshotWaitReport(root); read <- result{rep, err} }()
		select {
		case <-deadline.Done():
			return expired()
		case r := <-read:
			if deadline.Err() != nil {
				return expired()
			}
			if r.err == nil {
				latest = r.rep
				if latest.Completed {
					return latest, nil
				}
			} else if !errors.Is(r.err, lock.ErrApprovalBusy) {
				return latest, r.err
			}
		}
		select {
		case <-deadline.Done():
			return expired()
		case <-time.After(waitPollEvery):
		}
	}
}

// FormatWaitApproveText 将等待唤醒结果格式化为终端文本（AC-083-3）。
func FormatWaitApproveText(rep WaitApproveReport) string {
	var b strings.Builder
	none := func(l []string) string {
		if len(l) == 0 {
			return "无"
		}
		return strings.Join(l, "、")
	}
	if rep.Remaining < 0 {
		return "批准状态不可读，请稍后重试或由写入者恢复。\n"
	}
	if rep.Completed {
		b.WriteString("批准已全部完成（剩余待批：0）。\n")
	} else {
		fmt.Fprintf(&b, "仍有 %d 个待批准或失效单位：%s\n", rep.Remaining, strings.Join(rep.PendingIDs, ", "))
	}
	fmt.Fprintf(&b, "可开工任务：%s；进行中任务：%s\n", none(rep.Ready), none(rep.InProgress))
	if rep.NextSkill != "" {
		fmt.Fprintf(&b, "下一步建议 skill：%s\n", rep.NextSkill)
	}
	return b.String()
}
