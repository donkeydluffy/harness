package approval

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestCascadePendingIn_AC_068_9(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("docs/PRD.md", "# PRD\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 需求\n- Status: Active\n- Release: 1\n- Priority: P0\n")
	write("docs/architecture/overview.md", "# 架构\n\n- Status: Approved\n\n### MOD-01 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: true\n- Coverage: 80\n")
	write("docs/adr/ADR-001-core.md", "# ADR-001 核心决策\n\n- Status: Accepted\n- Relates: MOD-01\n\n## 背景\n无。\n\n## 决策\n采用方案一。\n\n## 后果\n无。\n")
	write("docs/tasks.md", "# 任务列表\n\n- Status: Approved\n\n### T-001 核心实现\n- Status: Todo\n- Covers: FR-001\n- Design: MOD-01, ADR-001\n- Scope: internal/core/**\n\n实现。\n")

	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	lk := &lock.Lock{Version: 2, Units: Record(s, Units(s), "human", time.Now().UTC())}
	if err := lk.Write(filepath.Join(dir, lock.File)); err != nil {
		t.Fatal(err)
	}

	// B1: 全部已有效批准时返回空列表。
	s, _ = workspace.Load(dir, workspace.LoadOptions{})
	if got, err := CascadePendingIn(s, "MOD-01"); err != nil || len(got) != 0 {
		t.Fatalf("全部已批准时应返回空，got=%d err=%v", len(got), err)
	}

	// N1: 修改 MOD-01 使 MOD-01 -> ADR-001 -> T-001 级联失效，按拓扑顺序返回。
	write("docs/architecture/overview.md", "# 架构\n\n- Status: Approved\n\n### MOD-01 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: true\n- Coverage: 85\n")
	s, _ = workspace.Load(dir, workspace.LoadOptions{})
	got, err := CascadePendingIn(s, "MOD-01")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, p := range got {
		ids = append(ids, p.Unit.ID)
	}
	want := []string{"MOD-01", "ADR-001", "T-001"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("级联顺序不对：got=%v want=%v", ids, want)
	}

	// N2: 仅批准 MOD-01 后，再次对 MOD-01 级联应返回剩余失效下游 ADR-001 -> T-001。
	for id, rec := range Record(s, []Unit{got[0].Unit}, "human", time.Now().UTC()) {
		s.Lock.Units[id] = rec
	}
	got2, err := CascadePendingIn(s, "MOD-01")
	if err != nil {
		t.Fatal(err)
	}
	ids = nil
	for _, p := range got2 {
		ids = append(ids, p.Unit.ID)
	}
	if !reflect.DeepEqual(ids, []string{"ADR-001", "T-001"}) {
		t.Fatalf("上游已批准时应仅返回失效下游：got=%v", ids)
	}

	// 无效目标返回错误。
	if _, err := CascadePendingIn(s, "NO-SUCH-UNIT"); err == nil {
		t.Fatal("无效目标应返回错误")
	}
}
