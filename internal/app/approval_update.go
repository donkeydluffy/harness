package app

import (
	"maps"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// reviewBatch 保留人所见的完整内容、原始差异基线及上游集合。短校验码仅供交互核对。
type reviewBatch struct {
	expected, previous map[string]lock.UnitApproval
	target             string
	cascade, byUnit    bool
}

func review(s *workspace.Snapshot, pending []approval.Pending) reviewBatch {
	units := make([]approval.Unit, 0, len(pending))
	previous := map[string]lock.UnitApproval{}
	for _, p := range pending {
		units = append(units, p.Unit)
		rec := s.Lock.Units[p.Unit.ID]
		rec.Text = p.Before
		previous[p.Unit.ID] = rec
	}
	return reviewBatch{expected: approval.Record(s, units, "", time.Time{}), previous: previous}
}

func (b reviewBatch) pending(s *workspace.Snapshot) ([]approval.Pending, error) {
	if b.cascade {
		return approval.CascadePendingIn(s, b.target)
	}
	if b.target != "" {
		return approval.PendingIn(s, b.target)
	}
	plan, err := approval.Plan(s, b.byUnit)
	if err != nil {
		return nil, err
	}
	if len(plan.Cycle) > 0 {
		return nil, ErrDigestDrift
	}
	for _, batch := range plan.Batches {
		for _, p := range batch.Units {
			if _, ok := b.expected[p.Unit.ID]; ok {
				return batch.Units, nil
			}
		}
	}
	return nil, nil
}

func sameApproval(a, b lock.UnitApproval) bool {
	return a.Hash == b.Hash && a.Text == b.Text && maps.Equal(a.Upstream, b.Upstream)
}

func (b reviewBatch) commit(root, digest, identity string, busy func() bool) (ApproveSessionSummary, error) {
	var sum ApproveSessionSummary
	err := lock.UpdateApproval(root, digest, func(current *lock.Lock) (bool, error) {
		if busy() {
			return false, errAgentStarted
		}
		s, err := workspace.Load(root, workspace.LoadOptions{Current: current})
		if err != nil {
			return false, err
		}
		if !current.ByUnit() {
			current.Version = lock.UnitVersion
		}
		live, err := b.pending(s)
		if err != nil {
			return false, ErrDigestDrift
		}
		units := make([]approval.Unit, 0, len(live))
		for _, p := range live {
			id := p.Unit.ID
			prior, ok := b.previous[id]
			if !ok || !sameApproval(prior, current.Units[id]) {
				return false, ErrDigestDrift
			}
			units = append(units, p.Unit)
		}
		records := approval.Record(s, units, identity, now())
		states := approval.Evaluate(s)
		for id, want := range b.expected {
			if rec, ok := records[id]; ok {
				if !sameApproval(want, rec) {
					return false, ErrDigestDrift
				}
			} else if states[id].State != approval.Approved || !sameApproval(want, current.Units[id]) {
				return false, ErrDigestDrift
			}
		}
		before, err := approval.Plan(s, false)
		if err != nil {
			return false, err
		}
		if len(records) == 0 {
			sum = approvalSummary(s, 0, 0, len(before.All))
			return false, nil
		}
		if rep := unitViolations(s, live); len(rep.Violations) > 0 {
			return false, &ViolationsError{Report: rep}
		}
		if busy() {
			return false, errAgentStarted
		}
		maps.Copy(current.Units, records)
		after, err := approval.Plan(s, false)
		if err != nil {
			return false, err
		}
		sum = approvalSummary(s, len(records), 0, len(after.All))
		if len(before.All) > 0 && len(after.All) == 0 && s.Config != nil {
			sum.HookCmd = strings.TrimSpace(s.Config.OnApproveComplete)
		}
		return true, nil
	})
	if err != nil {
		return ApproveSessionSummary{}, err
	}
	return sum, nil
}

// recoverForWrite 仅供批准入口遇到未决状态时使用，查询不触发恢复。
func recoverForWrite(root string) error {
	return lock.UpdateApproval(root, "恢复", func(*lock.Lock) (bool, error) { return false, nil })
}
