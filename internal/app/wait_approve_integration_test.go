package app

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWaitApprove_IF_086_ImmediateAndAsyncWakeupAndTimeout(t *testing.T) {
	origPoll := waitPollEvery
	waitPollEvery = 20 * time.Millisecond
	t.Cleanup(func() { waitPollEvery = origPoll })

	// 1. 已无待批项时立即返回 Completed=true 且不修改锁文件（AC-083-3/B1）
	dir := cascadeRepo(t)
	lockBefore, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	rep, err := WaitApprove(context.Background(), dir, 2*time.Second)
	if err != nil || !rep.Completed || rep.Remaining != 0 || len(rep.Ready) != 1 || rep.Ready[0] != "T-001" {
		t.Fatalf("无待批时应立即完成并返回可开工任务：err=%v rep=%+v", err, rep)
	}
	if txt := FormatWaitApproveText(rep); !strings.Contains(txt, "批准已全部完成") || !strings.Contains(txt, "T-001") {
		t.Fatalf("输出文本不符：\n%s", txt)
	}
	lockAfter, _ := os.ReadFile(filepath.Join(dir, "harness.lock"))
	if !bytes.Equal(lockBefore, lockAfter) {
		t.Fatal("WaitApprove 不得修改 harness.lock")
	}

	// 2. 存在待批单位时超时返回 ErrWaitTimeout 并列出剩余待批摘要（AC-083-3/E1）
	defEdit(t, dir, "docs/PRD.md", "正常流程。", "异步唤醒测试。")
	repTimeout, err := WaitApprove(context.Background(), dir, 80*time.Millisecond)
	if !errors.Is(err, ErrWaitTimeout) || repTimeout.Completed || repTimeout.Remaining == 0 || len(repTimeout.PendingIDs) == 0 {
		t.Fatalf("超时应返回 ErrWaitTimeout 与剩余待批：err=%v rep=%+v", err, repTimeout)
	}

	// 3. 后台等待期间人工落盘批准全部批次，自动检测完成唤醒（AC-083-3/N1）
	go func() {
		time.Sleep(60 * time.Millisecond)
		term := &seqChoiceTerm{interactive: true, choices: []string{"y", "y", "y", "y"}}
		_, _ = ApproveGuided(dir, false, term)
	}()
	repDone, err := WaitApprove(context.Background(), dir, 5*time.Second)
	if err != nil || !repDone.Completed || repDone.Remaining != 0 || repDone.NextSkill != "implement" {
		t.Fatalf("异步批准完成后应自动唤醒返回 0：err=%v rep=%+v", err, repDone)
	}
}
