package metrics

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPrune_IF_080(t *testing.T) {
	if _, err := Prune(""); err == nil {
		t.Fatal("empty root should fail")
	}
	// 覆盖全部 7 类确定性候选，并校验排序确定性
	dir := t.TempDir()
	writeFile(t, dir, "go.mod", "module example.com/demo\n\ngo 1.24\n")
	writeFile(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	writeFile(t, dir, "docs/PRD.md", strings.Join([]string{
		"# PRD", "- Status: Draft", "- Current-Release: 1", "",
		"## 3. 功能需求", "",
		"### FR-001 保留需求", "- Status: Active", "- Release: 1", "- Priority: P0", "",
		"- AC-001-1: 正常处理。",
		"  - AC-001-1/N1: 正常",
		"  - AC-001-1/E1: Removed 旧异常", "",
		"### FR-002 废弃需求", "- Status: Removed", "- Release: 1", "- Priority: P1", "",
		"- AC-002-1: 旧行为。",
		"  - AC-002-1/N1: 旧正常",
	}, "\n"))
	writeFile(t, dir, "docs/architecture/overview.md", strings.Join([]string{
		"# 架构", "- Status: Draft", "",
		"### MOD-01 alpha", "- Status: Active", "- Paths: internal/a/**", "- Public: internal/a/a.go", "- Depends: MOD-02", "- Interfaces: IF-001", "- Covers: FR-001", "- Core: false", "- Coverage: 80", "",
		"### MOD-02 beta", "- Status: Active", "- Paths: internal/b/**", "- Public: internal/b/b.go", "- Depends:", "- Interfaces: IF-002", "- Covers: FR-001", "- Core: false", "- Coverage: 80",
	}, "\n"))
	writeFile(t, dir, "docs/architecture/modules/MOD-01-alpha.md", "# MOD-01\n- Status: Draft\n\n### IF-001 Alpha\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\nfunc Alpha()\n```\n")
	writeFile(t, dir, "docs/architecture/modules/MOD-02-beta.md", "# MOD-02\n- Status: Draft\n\n### IF-002 Beta\n- Module: MOD-02\n- Covers: FR-001\n\n```go\n// IF-002\nfunc Beta()\n```\n\n### IF-003 Old\n- Module: MOD-02\n- Status: Removed\n- Covers: FR-002\n\n```go\n// IF-003\nfunc Old()\n```\n")
	writeFile(t, dir, "docs/architecture/events.md", strings.Join([]string{
		"# 事件", "- Status: Draft", "",
		"### EVT-01 OrphanEvt", "- Status: Active", "- Publisher: MOD-01", "- Subscribers:", "- Covers: FR-001", "",
		"```go\n// EVT-01\ntype OrphanEvt struct{}\n```", "",
		"### EVT-02 RemovedEvt", "- Status: Removed", "- Publisher: MOD-01", "- Subscribers: MOD-02", "- Covers: FR-002", "",
		"```go\n// EVT-02\ntype RemovedEvt struct{}\n```",
	}, "\n"))
	writeFile(t, dir, "docs/architecture/flows.md", "# 流程\n- Status: Draft\n\n### FLOW-01 主流程\n- Covers: FR-001\n- Steps: MOD-01 => EVT-02\n")
	writeFile(t, dir, "docs/dependencies.md", "# 依赖白名单\n\n| 包 | 生态 | License | ADR |\n|---|---|---|---|\n| github.com/stale/pkg | go | MIT | ADR-001 |\n")

	// 源码：alpha 不 import beta（触发 ghost-dep MOD-01->MOD-02，同时 beta 的 IF-002 触发 unused-interface）
	writeFile(t, dir, "internal/a/a.go", "package a\n// harness:IF-001\nfunc Alpha() {}\n")
	writeFile(t, dir, "internal/b/b.go", "package b\n// harness:IF-002\nfunc Beta() {}\n// harness:IF-003\nfunc Old() {}\n")
	writeFile(t, dir, "internal/orphan/x.go", "package orphan\nfunc X() {}\n")
	writeFile(t, dir, "internal/a/dead_integration_test.go", "package a\nimport \"testing\"\nfunc TestOld_AC_002_1_N1(t *testing.T) {}\nfunc TestLive_AC_001_1_N1(t *testing.T) {}\n")

	rep1, err := Prune(dir)
	if err != nil {
		t.Fatalf("Prune: %v", err)
	}
	rep2, err := Prune(dir)
	if err != nil {
		t.Fatalf("Prune 2nd: %v", err)
	}
	if !reflect.DeepEqual(rep1, rep2) {
		t.Fatalf("Prune must be deterministic:\n%#v\nvs\n%#v", rep1, rep2)
	}
	if rep1.Total != len(rep1.Candidates) {
		t.Fatalf("Total mismatch: %+v", rep1)
	}
	cats := map[string]int{}
	for _, c := range rep1.Candidates {
		cats[c.Category]++
	}
	for _, want := range []string{"orphan-source", "stale-anchor", "unused-interface", "orphan-event", "dead-test", "ghost-dep", "unused-dep"} {
		if cats[want] == 0 {
			t.Errorf("missing category %q in candidates: %+v", want, rep1.Candidates)
		}
	}
}

func TestPrune_AC_078_1_N1(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "go.mod", "module example.com/n1\n\ngo 1.24\n")
	writeFile(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	writeFile(t, dir, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n\n## 3. 功能需求\n\n### FR-001 old\n- Status: Removed\n- Release: 1\n- Priority: P1\n\n- AC-001-1: x。\n  - AC-001-1/N1: x\n")
	writeFile(t, dir, "docs/architecture/overview.md", strings.Join([]string{
		"# 架构", "- Status: Draft", "",
		"### MOD-01 a", "- Status: Active", "- Paths: internal/a/**", "- Public: internal/a/a.go", "- Depends: MOD-02", "- Interfaces:", "- Covers: FR-001", "- Core: false", "- Coverage: 80", "",
		"### MOD-02 b", "- Status: Active", "- Paths: internal/b/**", "- Public: internal/b/b.go", "- Depends:", "- Interfaces:", "- Covers: FR-001", "- Core: false", "- Coverage: 80",
	}, "\n"))
	writeFile(t, dir, "internal/a/a.go", "package a\n// harness:IF-999\nfunc A() {}\n")
	writeFile(t, dir, "internal/b/b.go", "package b\nfunc B() {}\n")
	writeFile(t, dir, "internal/unowned/u.go", "package unowned\nfunc U() {}\n")
	writeFile(t, dir, "internal/a/a_integration_test.go", "package a\nimport \"testing\"\nfunc TestDead_AC_001_1_N1(t *testing.T) {}\n")

	before, _ := os.ReadFile(filepath.Join(dir, "internal/unowned/u.go"))
	rep, err := Prune(dir)
	if err != nil {
		t.Fatalf("Prune N1: %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "internal/unowned/u.go"))
	if string(before) != string(after) {
		t.Fatal("Prune must not modify files")
	}
	cats := map[string]bool{}
	for _, c := range rep.Candidates {
		cats[c.Category] = true
	}
	for _, want := range []string{"orphan-source", "stale-anchor", "ghost-dep", "dead-test"} {
		if !cats[want] {
			t.Errorf("AC-078-1/N1 missing %s: %+v", want, rep.Candidates)
		}
	}
}

func TestPrune_AC_078_1_N2(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "go.mod", "module example.com/clean\n\ngo 1.24\n")
	writeFile(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["cmd/**","internal/**"]}`)
	writeFile(t, dir, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n\n## 3. 功能需求\n\n### FR-001 正常\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: ok。\n  - AC-001-1/N1: ok\n")
	writeFile(t, dir, "docs/architecture/overview.md", strings.Join([]string{
		"# 架构", "- Status: Draft", "",
		"### MOD-01 cli", "- Status: Active", "- Paths: cmd/app/**", "- Public: cmd/app/main.go", "- Depends: MOD-02", "- Interfaces:", "- Covers: FR-001", "- Core: false", "- Coverage: 80", "",
		"### MOD-02 core", "- Status: Active", "- Paths: internal/core/**", "- Public: internal/core/core.go", "- Depends:", "- Interfaces: IF-001", "- Covers: FR-001", "- Core: true", "- Coverage: 80",
	}, "\n"))
	writeFile(t, dir, "docs/architecture/modules/MOD-02-core.md", "# MOD-02\n- Status: Draft\n\n### IF-001 Run\n- Module: MOD-02\n- Covers: FR-001\n\n```go\n// IF-001\nfunc Run()\n```\n")
	writeFile(t, dir, "docs/architecture/flows.md", "# 流程\n- Status: Draft\n\n### FLOW-01 主流程\n- Covers: FR-001\n- Steps: MOD-01 -> IF-001\n")
	writeFile(t, dir, "cmd/app/main.go", "package main\nimport \"example.com/clean/internal/core\"\nfunc main() { core.Run() }\n")
	writeFile(t, dir, "internal/core/core.go", "package core\n// harness:IF-001\nfunc Run() {}\n")
	writeFile(t, dir, "internal/core/core_integration_test.go", "package core\nimport \"testing\"\nfunc TestRun_AC_001_1_N1(t *testing.T) {}\n")

	rep, err := Prune(dir)
	if err != nil {
		t.Fatalf("Prune N2: %v", err)
	}
	if rep.Total != 0 || len(rep.Candidates) != 0 {
		t.Fatalf("clean repo should have 0 candidates, got %+v", rep.Candidates)
	}
}

func TestPrune_AC_078_1_B1(t *testing.T) {
	// EXT-n 扩展点接口与尚无源文件的计划中模块不误报为 unused-interface 或 ghost-dep
	dir := t.TempDir()
	writeFile(t, dir, "go.mod", "module example.com/ext\n\ngo 1.24\n")
	writeFile(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	writeFile(t, dir, "docs/PRD.md", "# PRD\n- Status: Draft\n- Current-Release: 1\n\n## 3. 功能需求\n\n### FR-001 插件\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: x。\n  - AC-001-1/N1: x\n")
	writeFile(t, dir, "docs/architecture/overview.md", strings.Join([]string{
		"# 架构", "- Status: Draft", "",
		"### MOD-01 plugin", "- Status: Active", "- Paths: internal/plugin/**", "- Public: internal/plugin/plugin.go", "- Depends: MOD-02", "- Interfaces: IF-001", "- Covers: FR-001", "- Core: true", "- Coverage: 80", "",
		"### MOD-02 planned", "- Status: Active", "- Paths: internal/planned/**", "- Public: internal/planned/p.go", "- Depends: MOD-01", "- Interfaces:", "- Covers: FR-001", "- Core: false", "- Coverage: 80", "",
		"### EXT-01 新增插件", "- Status: Active", "- Interface: IF-001", "- Paths: internal/plugin/**", "- Closed: MOD-01", "- Relates: NFR-001",
	}, "\n"))
	writeFile(t, dir, "docs/architecture/modules/MOD-01-plugin.md", "# MOD-01\n- Status: Draft\n\n### IF-001 Plugin\n- Module: MOD-01\n- Covers: FR-001\n\n```go\n// IF-001\ntype Plugin interface{}\n```\n")
	writeFile(t, dir, "internal/plugin/plugin.go", "package plugin\n// harness:IF-001\ntype Plugin interface{}\n")

	rep, err := Prune(dir)
	if err != nil {
		t.Fatalf("Prune B1: %v", err)
	}
	for _, c := range rep.Candidates {
		if c.Category == "unused-interface" || c.Category == "ghost-dep" {
			t.Fatalf("EXT-n interface and planned module without sources must not be flagged: %+v", c)
		}
	}
}

func TestPrune_DeadTestIgnoresActiveRemovedPrefixACAndReplaces(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "go.mod", "module example.com/deadfix\n\ngo 1.24\n")
	writeFile(t, dir, "harness.json", `{"languages":["go"],"sourcePaths":["internal/**"]}`)
	writeFile(t, dir, "docs/PRD.md", strings.Join([]string{
		"# PRD", "- Status: Draft", "- Current-Release: 2", "",
		"## 3. 功能需求", "",
		"### FR-001 规则约束", "- Status: Active", "- Release: 1", "- Priority: P0", "",
		"- AC-001-1: Removed 的需求编号保留在文档中。",
		"  - AC-001-1/N1: 标记为 Removed 的需求保留在文档中",
		"  - AC-001-1/B1: Removed 已删除的历史边界",
		"- AC-001-2: 单次提交不超过 400 行。",
		"  - AC-001-2/N1: 400 行通过", "",
		"### FR-002 机械改动豁免", "- Status: Active", "- Release: 2", "- Priority: P1", "- Replaces: AC-001-2", "",
		"- AC-002-1: 机械改动免于行数上限。",
		"  - AC-002-1/N1: 机械改动通过", "",
		"### FR-003 已退役需求", "- Status: Removed", "- Release: 1", "- Priority: P1", "",
		"- AC-003-1: 旧功能。",
		"  - AC-003-1/N1: 旧路径",
	}, "\n")+"\n")
	writeFile(t, dir, "docs/architecture/overview.md", strings.Join([]string{
		"# 架构", "- Status: Draft", "",
		"### MOD-01 a", "- Status: Active", "- Paths: internal/a/**", "- Public: internal/a/a.go", "- Depends:", "- Interfaces:", "- Covers: FR-001, FR-002", "- Core: false", "- Coverage: 80",
	}, "\n")+"\n")
	writeFile(t, dir, "internal/a/a.go", "package a\nfunc A() {}\n")
	writeFile(t, dir, "internal/a/a_integration_test.go", strings.Join([]string{
		"package a", `import "testing"`,
		"func TestKeep_AC_001_1_N1(t *testing.T) {}",
		"func TestDeadCase_AC_001_1_B1(t *testing.T) {}",
		"func TestKeepReplaced_AC_001_2_N1(t *testing.T) {}",
		"func TestDeadReq_AC_003_1_N1(t *testing.T) {}",
	}, "\n")+"\n")

	rep, err := Prune(dir)
	if err != nil {
		t.Fatalf("Prune: %v", err)
	}
	got := map[string]bool{}
	for _, c := range rep.Candidates {
		if c.Category == "dead-test" {
			got[c.Ref] = true
		}
	}
	if !got["TestDeadCase_AC_001_1_B1"] || !got["TestDeadReq_AC_003_1_N1"] {
		t.Fatalf("真实 Removed 用例与需求应检出为 dead-test，实际：%v", got)
	}
	if got["TestKeep_AC_001_1_N1"] || got["TestKeepReplaced_AC_001_2_N1"] {
		t.Fatalf("以 Removed 开头的活跃 AC 或被 Replaces 补充的活跃 AC 不应误报为 dead-test，实际：%v", got)
	}
}
