package scaffold_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/scaffold"
)

func actionMap(plan *scaffold.ManagedPlan) map[string]scaffold.ManagedAction {
	out := map[string]scaffold.ManagedAction{}
	for _, a := range plan.Actions {
		out[a.Path] = a
	}
	return out
}

func TestPlanManaged_IF_091(t *testing.T) {
	// 1. 未初始化目录返回错误
	if _, err := scaffold.PlanManaged(t.TempDir(), scaffold.PlanOptions{Version: "0.23.0"}); err == nil {
		t.Fatal("missing harness.json should error")
	}

	// 2. 新 init 项目包含初始 manifest 且同版本规划全部 SYNC
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "-b", "main")
	res, err := scaffold.Generate(dir, scaffold.InitOptions{
		Languages: []string{"go"},
		Agents:    []string{"claudecode"},
		CI:        "github",
		CIVersion: "0.22.0",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(lock.ManifestFile))); err != nil {
		t.Fatalf("Generate should write %s: %v (written=%v)", lock.ManifestFile, err, res.Written)
	}
	planSame, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.22.0"})
	if err != nil {
		t.Fatal(err)
	}
	if planSame.Bootstrap || planSame.FromVersion != "0.22.0" || planSame.ToVersion != "0.22.0" {
		t.Fatalf("unexpected planSame meta: %+v", planSame)
	}
	for _, a := range planSame.Actions {
		if a.Action != scaffold.ActionSync {
			t.Errorf("expected all sync on same version, got %s -> %s", a.Path, a.Action)
		}
	}

	// 3. CRLF 换行符等价不误报冲突
	skillRel := ".claude/skills/plan/SKILL.md"
	origSkill, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(skillRel)))
	if err != nil {
		t.Fatal(err)
	}
	crlfSkill := strings.ReplaceAll(string(origSkill), "\n", "\r\n")
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(skillRel)), []byte(crlfSkill), 0o644); err != nil {
		t.Fatal(err)
	}
	planCRLF, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.22.0"})
	if err != nil {
		t.Fatal(err)
	}
	if got := actionMap(planCRLF)[skillRel].Action; got != scaffold.ActionSync {
		t.Fatalf("CRLF file should stay sync, got %s", got)
	}

	// 4. 四态矩阵：新增 CREATE、未改 UPDATE、双方修改 CONFLICT（含 sidecar）、废弃 PRUNE 与用户改动 ORPHAN
	if err := os.Remove(filepath.Join(dir, ".claude/skills/evolve/SKILL.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(skillRel)), []byte("custom edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 在 manifest 中登记两个旧版废弃文件：一个未改（PRUNE），一个用户改过（ORPHAN）
	mfPath := filepath.Join(dir, filepath.FromSlash(lock.ManifestFile))
	mf, err := lock.ReadManifest(mfPath)
	if err != nil {
		t.Fatal(err)
	}
	oldPruneRel := ".claude/skills/legacy_prune/SKILL.md"
	oldOrphanRel := ".claude/skills/legacy_orphan/SKILL.md"
	for _, f := range []struct{ rel, body string }{
		{oldPruneRel, "old pristine\n"},
		{oldOrphanRel, "user edited orphan\n"},
	} {
		abs := filepath.Join(dir, filepath.FromSlash(f.rel))
		os.MkdirAll(filepath.Dir(abs), 0o755)
		os.WriteFile(abs, []byte(f.body), 0o644)
	}
	mf.Managed[oldPruneRel] = lock.ManagedFile{Tier: "managed", SHA256: lock.HashContent([]byte("old pristine\n"))}
	mf.Managed[oldOrphanRel] = lock.ManagedFile{Tier: "managed", SHA256: lock.HashContent([]byte("original upstream\n"))}
	if err := mf.WriteManifest(mfPath); err != nil {
		t.Fatal(err)
	}

	plan, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.23.0"})
	if err != nil {
		t.Fatal(err)
	}
	byPath := actionMap(plan)
	if byPath[".claude/skills/evolve/SKILL.md"].Action != scaffold.ActionCreate {
		t.Fatalf("missing skill should be create, got %+v", byPath[".claude/skills/evolve/SKILL.md"])
	}
	if byPath[".github/workflows/harness.yml"].Action != scaffold.ActionUpdate || !strings.Contains(byPath[".github/workflows/harness.yml"].Diff, "0.23.0") {
		t.Fatalf("CI pin change should be update with diff, got %+v", byPath[".github/workflows/harness.yml"])
	}
	if c := byPath[skillRel]; c.Action != scaffold.ActionConflict || c.SidecarPath != skillRel+".harness-new" || c.Diff == "" {
		t.Fatalf("edited skill should be conflict with sidecar & diff, got %+v", c)
	}
	if byPath[oldPruneRel].Action != scaffold.ActionPrune {
		t.Fatalf("unmodified deprecated skill should be prune, got %+v", byPath[oldPruneRel])
	}
	if byPath[oldOrphanRel].Action != scaffold.ActionOrphan {
		t.Fatalf("user-modified deprecated skill should be orphan, got %+v", byPath[oldOrphanRel])
	}
	// 用户脚手架永不纳入托管计划
	for _, forbid := range []string{"docs/PRD.md", "docs/tasks.md", "harness.json", "docs/lang/go.md"} {
		if _, exists := byPath[forbid]; exists {
			t.Fatalf("scaffold file %s must never appear in managed plan", forbid)
		}
	}

	// 5. ForceManaged 将冲突收敛为 UPDATE
	planForce, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.23.0", ForceManaged: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := actionMap(planForce)[skillRel].Action; got != scaffold.ActionUpdate {
		t.Fatalf("ForceManaged should turn conflict into update, got %s", got)
	}

	// 6. HooksOnly 仅规划带生成标记的 git hooks，跳过用户自定义 hook
	if err := os.WriteFile(filepath.Join(dir, ".git/hooks/pre-commit"), []byte("#!/bin/sh\n# 由 harness init 生成\necho old\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git/hooks/commit-msg"), []byte("#!/bin/sh\necho custom user hook\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	planHooks, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{HooksOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(planHooks.Actions) != 1 || planHooks.Actions[0].Path != ".git/hooks/pre-commit" || planHooks.Actions[0].Action != scaffold.ActionUpdate {
		t.Fatalf("HooksOnly should only update generated pre-commit hook, got %+v", planHooks.Actions)
	}

	// 7. 无清单老项目 Bootstrap 自动推断
	os.Remove(mfPath)
	planBoot, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.23.0"})
	if err != nil {
		t.Fatal(err)
	}
	if !planBoot.Bootstrap || planBoot.FromVersion != "0.22.0" || planBoot.CI != "github" {
		t.Fatalf("unexpected bootstrap inference: %+v", planBoot)
	}
	if got := actionMap(planBoot)[skillRel].Action; got != scaffold.ActionUpdate {
		t.Fatalf("bootstrap mode should classify differing managed file as update, got %s", got)
	}
}
