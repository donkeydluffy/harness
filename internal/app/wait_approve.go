package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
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
	rep, err := snapshotWaitReport(root)
	if err != nil || rep.Completed {
		return rep, err
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	ticker := time.NewTicker(waitPollEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			latest, _ := snapshotWaitReport(root)
			return latest, ctx.Err()
		case <-timer.C:
			latest, _ := snapshotWaitReport(root)
			return latest, ErrWaitTimeout
		case <-ticker.C:
			cur, cerr := snapshotWaitReport(root)
			if cerr != nil {
				continue
			}
			rep = cur
			if rep.Completed {
				return rep, nil
			}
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
