package builtin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func TestIf05_PublicExportGuard_AC_068_1(t *testing.T) {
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
	write("harness.json", `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	write("docs/architecture/overview.md", `# 架构

- Status: Approved

### MOD-01 api
- Status: Active
- Paths: internal/api/**
- Public: internal/api/api.go
- Depends:
- Interfaces: IF-001
- Covers: FR-001
- Core: false
- Coverage: 70
`)
	write("docs/architecture/modules/api.md", "# api\n\n- Status: Approved\n\n### IF-001 Serve\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\nfunc Serve() error\n```\n")
	write("docs/tasks.md", "# 任务\n\n- Status: Approved\n\n### T-001 普通任务\n- Status: InProgress\n- Covers: FR-001\n- Design: MOD-01, IF-001\n- Scope: internal/api/**\n\n实现。\n")
	write("internal/api/api.go", "package api\n\nfunc Legacy() {}\n")
	write("internal/api/internal.go", "package api\n\nfunc helper() {}\n")

	runGit(t, dir, "init")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-m", "init")

	// N1 + B1: 存量 Legacy 无锚点不报；非 Public 的 internal.go 新增导出不报；Public 新增带 IF-001 锚点的 Serve 通过。
	write("internal/api/api.go", "package api\n\nfunc Legacy() {}\n\n// harness:IF-001\nfunc Serve() error { return nil }\n")
	write("internal/api/internal.go", "package api\n\nfunc helper() {}\nfunc ExtraInternal() {}\n")
	s, err := workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	if err != nil {
		t.Fatal(err)
	}
	if vs := (if05{}).Check(s); len(vs) != 0 {
		t.Fatalf("N1/B1 不应违规：%v", vs)
	}

	// E1: Public 新增无锚点导出 Extra，应失败。
	write("internal/api/api.go", "package api\n\nfunc Legacy() {}\n\n// harness:IF-001\nfunc Serve() error { return nil }\nfunc Extra() {}\n")
	s, _ = workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	vs := (if05{}).Check(s)
	if len(vs) != 1 || !strings.Contains(vs[0].Msg, "Extra") || !strings.Contains(vs[0].Msg, "缺少") {
		t.Fatalf("E1 应报 Extra 缺少锚点，实际：%v", vs)
	}

	// E2: Kind: fix 任务即使带锚点也不允许向 Public 新增导出。
	write("docs/tasks.md", "# 任务\n\n- Status: Approved\n\n### T-002 修复任务\n- Status: InProgress\n- Kind: fix\n- Covers: FR-001\n- Design: MOD-01, IF-001\n- Scope: internal/api/**\n\n修复。\n")
	write("internal/api/api.go", "package api\n\nfunc Legacy() {}\n\n// harness:IF-001\nfunc Serve() error { return nil }\n")
	s, _ = workspace.Load(dir, workspace.LoadOptions{WithSources: true})
	vs = (if05{}).Check(s)
	if len(vs) != 1 || !strings.Contains(vs[0].Msg, "Kind: fix") {
		t.Fatalf("E2 应报 Kind: fix 禁止新增导出，实际：%v", vs)
	}
}
