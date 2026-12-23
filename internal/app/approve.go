package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// Terminal 是与批准人交互的终端（IF-024）。
type Terminal interface {
	IsInteractive() bool
	Confirm(prompt string) bool
	Notify(msg string)
	Identity() string
}

// ErrNotInteractive 表示不在交互式终端中；批准必须由人执行。
var ErrNotInteractive = errors.New("必须由人在交互式终端中执行，标准输入不是终端")

// ErrDeclined 表示批准人在确认提示处拒绝。
var ErrDeclined = errors.New("未确认，产物状态与锁文件均未改变")

// now 便于测试固定时间。
var now = func() time.Time { return time.Now().UTC().Truncate(time.Second) }

// staleAfter 之前开始的命令前快照视为代理异常退出后留下的残留，不再等待（AC-056-1/B1）。
const staleAfter = 10 * time.Minute

// pollEvery 是等待代理命令结束时的检查间隔。
var pollEvery = 500 * time.Millisecond

// errAgentStarted 表示人确认之后、写入锁文件之前有代理命令开始执行。
var errAgentStarted = errors.New("代理命令开始执行")

// Approve 由人批准（IF-024）：按批准单位批准（approveUnits）。target 可以是产物路径、prd（docs/PRD.md）或单位编号。
// 锁文件仍有 Release 1 的按文件批准时先由 harness lock 迁移；检查未通过时返回 *ViolationsError。
// 代理命令正在执行时先等待其结束，写入锁文件前再查一次，避免命令后比对把批准记录恢复掉（AC-056-1，ADR-018）。
//
// harness:IF-024
func Approve(root, target string, t Terminal) error {
	return approve(root, target, false, t)
}

// ApproveCascade 由人级联批准 target 及其全部受影响的待批准/失效下游单位（AC-068-9，ADR-040）。
func ApproveCascade(root, target string, t Terminal) error {
	return approve(root, target, true, t)
}

func approve(root, target string, cascade bool, t Terminal) error {
	_, err := ApproveTarget(root, target, cascade, t)
	return err
}

// ApproveTarget 返回本次提交在批准互斥内确定的实际增量和通知资格。
func ApproveTarget(root, target string, cascade bool, t Terminal) (ApproveSessionSummary, error) {
	var sum ApproveSessionSummary
	if !t.IsInteractive() {
		return sum, ErrNotInteractive
	}
	registerRules()

	for {
		if err := awaitAgent(root, t); err != nil {
			return sum, err
		}
		s, err := workspace.Load(root, workspace.LoadOptions{})
		if errors.Is(err, lock.ErrApprovalBusy) {
			if err := recoverForWrite(root); err != nil {
				return sum, err
			}
			s, err = workspace.Load(root, workspace.LoadOptions{})
		}
		if err != nil {
			return sum, err
		}
		if !s.Lock.ByUnit() {
			if len(s.Lock.Legacy) > 0 {
				return sum, fmt.Errorf("锁文件是 Release 1 的按文件批准格式，先运行 harness lock 迁移")
			}
			s.Lock.Version, s.Lock.Units = lock.UnitVersion, map[string]lock.UnitApproval{}
		}
		busy := func() bool { _, ok := gate.Running(root); return ok }
		sum, err = approveUnitsSummary(root, s, target, cascade, t, busy)
		if !errors.Is(err, errAgentStarted) {
			return sum, err
		}
		t.Notify("确认之后有代理命令开始执行，锁文件未写入；等它结束后重新列出待批准单位。\n")
	}
}

// awaitAgent 等待正在执行的代理命令结束；命令前快照早于 staleAfter 时询问人是否继续，
// 确认后清理已过期的残留快照再重新检查（避免后续反复提示且不漏等较新的活跃命令），拒绝时返回 ErrDeclined。
func awaitAgent(root string, t Terminal) error {
	notified := false
	for {
		since, ok := gate.Running(root)
		if !ok {
			return nil
		}
		at := since.Local().Format("15:04:05")
		if time.Since(since) >= staleAfter {
			if !t.Confirm("代理命令的快照始于 " + at + "，可能是代理异常退出后留下的。仍要继续批准？输入 y 确认：") {
				return ErrDeclined
			}
			if err := lock.WithSnapshotGuard(root, func() error {
				if !pruneStaleSnaps(root, staleAfter) {
					return fmt.Errorf("无法清理过期快照，请核对 .harness/snap 后重试")
				}
				return nil
			}); err != nil {
				return err
			}
			continue
		}
		if !notified {
			t.Notify("代理命令正在执行（始于 " + at + "），等它结束后继续批准……\n")
			notified = true
		}
		time.Sleep(pollEvery)
	}
}

// pruneStaleSnaps 删除 .harness/snap/ 下超过 maxAge 的残留快照目录，返回是否全部成功清除。
func pruneStaleSnaps(root string, maxAge time.Duration) bool {
	snapRoot := filepath.Join(root, ".harness", "snap")
	ents, err := os.ReadDir(snapRoot)
	if err != nil {
		return false
	}
	ok := true
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil || time.Since(info.ModTime()) < maxAge {
			continue
		}
		if err := os.RemoveAll(filepath.Join(snapRoot, e.Name())); err != nil {
			ok = false
		}
	}
	return ok
}
