package builtin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestApprove01_HistoricalDoneCascade_AC_068_8(t *testing.T) {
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
	write("docs/PRD.md", "# PRD\n\n- Status: Approved\n- Current-Release: 1\n\n### FR-001 需求一\n- Status: Active\n- Release: 1\n- Priority: P0\n")
	write("docs/architecture/overview.md", "# 架构\n\n- Status: Approved\n\n### MOD-01 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: true\n- Coverage: 80\n")
	write("docs/tasks.md", `# 任务列表

- Status: Approved

### T-001 已完成任务
- Status: Done
- Covers: FR-001
- Design: MOD-01
- Scope: internal/core/**

实现核心逻辑。

### T-002 进行中任务
- Status: InProgress
- Covers: FR-001
- Design: MOD-01
- Scope: internal/core/**

持续迭代。

### T-003 修改后的已完成任务
- Status: Done
- Covers: FR-001
- Design: MOD-01
- Scope: internal/core/**

初始说明。
`)
	runGit(t, dir, "init")
	s, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	lk := &lock.Lock{Version: 2, Units: approval.Record(s, approval.Units(s), "human", time.Now().UTC())}
	if err := lk.Write(filepath.Join(dir, lock.File)); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "init")

	// 上游 MOD-01 扩充内容，同时修改 T-003 自身正文并新增未批准的 T-004（Done）。
	write("docs/architecture/overview.md", "# 架构\n\n- Status: Approved\n\n### MOD-01 core\n- Status: Active\n- Paths: internal/core/**\n- Public: internal/core/core.go\n- Depends:\n- Interfaces:\n- Covers: FR-001\n- Core: true\n- Coverage: 85\n")
	write("docs/tasks.md", `# 任务列表

- Status: Approved

### T-001 已完成任务
- Status: Done
- Covers: FR-001
- Design: MOD-01
- Scope: internal/core/**

实现核心逻辑。

### T-002 进行中任务
- Status: InProgress
- Covers: FR-001
- Design: MOD-01
- Scope: internal/core/**

持续迭代。

### T-003 修改后的已完成任务
- Status: Done
- Covers: FR-001
- Design: MOD-01
- Scope: internal/core/**

被修改过的说明。

### T-004 未批准的已完成任务
- Status: Done
- Covers: FR-001
- Design: MOD-01
- Scope: internal/core/**

未批准记录。
`)

	s, err = workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	vs := approve01{}.Check(s)
	var msgs []string
	for _, v := range vs {
		msgs = append(msgs, v.Msg)
	}
	joined := strings.Join(msgs, "\n")
	if strings.Contains(joined, "T-001") {
		t.Fatalf("历史 Done 且自身未变的 T-001 不应告警：\n%s", joined)
	}
	for _, want := range []string{"T-002 批准已失效", "T-003 批准已失效", "T-004 未批准"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("期望包含 %q，实际：\n%s", want, joined)
		}
	}
}
