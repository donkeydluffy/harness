package scaffold_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/workspace"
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

	// 8. 非法冲突策略报错
	if _, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.23.0", ConflictStrategy: "bad"}); err == nil {
		t.Fatal("invalid conflict strategy should error")
	}
}

func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "core.hooksPath=/dev/null"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestPlanManaged_HookMergeAndOfflineMerge3(t *testing.T) {
	dir := t.TempDir()
	gitOutput(t, dir, "init", "-q", "-b", "main")
	if _, err := scaffold.Generate(dir, scaffold.InitOptions{
		Languages: []string{"go"},
		Agents:    []string{"claudecode"},
		CI:        "github",
		CIVersion: "0.23.0",
	}); err != nil {
		t.Fatal(err)
	}

	// 1. 代理 hook 键控合并保留用户配置，且 cfg.02 / VerifyHookFile 放行用户扩展、拦截门禁漂移
	settingsRel := ".claude/settings.json"
	settingsAbs := filepath.Join(dir, filepath.FromSlash(settingsRel))
	customSettings := `{
  "permissions": {"allow": ["Bash(go test:*)"]},
  "env": {"APP_ENV": "dev"},
  "hooks": {
    "PreToolUse": [
      {"matcher": "Write", "hooks": [{"type": "command", "command": "echo user-hook"}]}
    ],
    "OldRemoved": [
      {"hooks": [{"type": "command", "command": "exec harness gate claudecode OldRemoved"}]}
    ]
  }
}`
	if err := os.WriteFile(settingsAbs, []byte(customSettings), 0o644); err != nil {
		t.Fatal(err)
	}
	mfPath := filepath.Join(dir, filepath.FromSlash(lock.ManifestFile))
	mf, err := lock.ReadManifest(mfPath)
	if err != nil {
		t.Fatal(err)
	}
	eHook := mf.Managed[settingsRel]
	eHook.OwnedHooks = append(eHook.OwnedHooks, "claudecode:OldRemoved")
	mf.Managed[settingsRel] = eHook
	if err := mf.WriteManifest(mfPath); err != nil {
		t.Fatal(err)
	}

	planHook, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.24.0"})
	if err != nil {
		t.Fatal(err)
	}
	act := actionMap(planHook)[settingsRel]
	if act.Action != scaffold.ActionUpdate || !strings.Contains(string(act.Content), `"permissions"`) || !strings.Contains(string(act.Content), "echo user-hook") || strings.Contains(string(act.Content), "OldRemoved") {
		t.Fatalf("unexpected merged hook action: action=%s content=%s", act.Action, act.Content)
	}
	if planHook.NextManifest.Managed[settingsRel].Tier != "merged" || len(planHook.NextManifest.Managed[settingsRel].OwnedHooks) != 5 {
		t.Fatalf("expected merged tier with 5 ownedHooks, got %+v", planHook.NextManifest.Managed[settingsRel])
	}
	if err := os.WriteFile(settingsAbs, act.Content, 0o644); err != nil {
		t.Fatal(err)
	}
	if isHook, issues := scaffold.VerifyHookFile(settingsRel, act.Content); !isHook || len(issues) != 0 {
		t.Fatalf("VerifyHookFile should pass merged config: isHook=%v issues=%v", isHook, issues)
	}
	if isHook, _ := scaffold.VerifyHookFile("docs/PRD.md", []byte("# p")); isHook {
		t.Fatal("non-hook file should return isHook=false")
	}
	snap, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if vs := scaffold.Rule().Check(snap); len(vs) != 0 {
		t.Fatalf("cfg.02 should allow user-extended hook config: %+v", vs)
	}
	// 删改门禁 hook 时 cfg.02 精确报事件
	tampered := strings.Replace(string(act.Content), "harness gate claudecode Stop", "true", 1)
	os.WriteFile(settingsAbs, []byte(tampered), 0o644)
	if vs := scaffold.Rule().Check(snap); len(vs) != 1 || !strings.Contains(vs[0].Msg, "Stop") {
		t.Fatalf("cfg.02 should report Stop drift, got %+v", vs)
	}
	// 损坏 JSON 冲突回退 sidecar，ForceManaged 可收敛
	os.WriteFile(settingsAbs, []byte("{corrupt"), 0o644)
	planBad, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.24.0"})
	if err != nil {
		t.Fatal(err)
	}
	if badAct := actionMap(planBad)[settingsRel]; badAct.Action != scaffold.ActionConflict || badAct.SidecarPath != settingsRel+".harness-new" {
		t.Fatalf("corrupt hook json should conflict with sidecar: %+v", badAct)
	}
	planBadForce, _ := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.24.0", ForceManaged: true})
	if actionMap(planBadForce)[settingsRel].Action != scaffold.ActionUpdate {
		t.Fatalf("ForceManaged should recover corrupt hook json")
	}
	os.WriteFile(settingsAbs, act.Content, 0o644)

	// 2. 离线 Git 三方合并：非重叠修改自动合并、重叠冲突回退 sidecar、sidecar 策略与缺失 commit 回退
	ciRel := ".github/workflows/harness.yml"
	ciAbs := filepath.Join(dir, filepath.FromSlash(ciRel))
	gitOutput(t, dir, "add", "-A")
	gitOutput(t, dir, "commit", "-q", "-m", "base-v0.23")
	baseCommit := gitOutput(t, dir, "rev-parse", "HEAD")

	mf, _ = lock.ReadManifest(mfPath)
	mf.LastUpgradeCommit = baseCommit
	mf.WriteManifest(mfPath)
	ciOrig, _ := os.ReadFile(ciAbs)
	// 在 CI 文件尾部追加用户注释（与上游 0.23.0 -> 0.24.0 中间版本行不重叠）
	os.WriteFile(ciAbs, append(ciOrig, []byte("\n# team local CI note\n")...), 0o644)

	planMerge, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.24.0", ConflictStrategy: "merge"})
	if err != nil {
		t.Fatal(err)
	}
	ciAct := actionMap(planMerge)[ciRel]
	if ciAct.Action != scaffold.ActionMerge || !strings.Contains(string(ciAct.Content), "v0.24.0") || !strings.Contains(string(ciAct.Content), "# team local CI note") {
		t.Fatalf("expected clean 3-way merge preserving both sides: action=%s summary=%s content=%s", ciAct.Action, ciAct.MergeSummary, ciAct.Content)
	}
	// 显式 --conflict=sidecar 跳过三方合并直接回退旁路
	planSide, _ := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.24.0", ConflictStrategy: "sidecar"})
	if sa := actionMap(planSide)[ciRel]; sa.Action != scaffold.ActionConflict || sa.SidecarPath != ciRel+".harness-new" {
		t.Fatalf("sidecar strategy should skip 3-way merge: %+v", sa)
	}
	// 行级重叠冲突：改同一行 0.23.0 处，返回冲突与行号
	os.WriteFile(ciAbs, []byte(strings.ReplaceAll(string(ciOrig), "0.23.0", "0.99.9")), 0o644)
	planConf, _ := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.24.0", ConflictStrategy: "merge"})
	if ca := actionMap(planConf)[ciRel]; ca.Action != scaffold.ActionConflict || len(ca.ConflictLines) == 0 || ca.SidecarPath != ciRel+".harness-new" {
		t.Fatalf("overlapping edit should conflict with line hints: %+v", ca)
	}
	// 浅克隆/缺失基线 commit 安全回退旁路，不报错
	mf.LastUpgradeCommit = "deadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
	mf.WriteManifest(mfPath)
	planMiss, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.24.0", ConflictStrategy: "merge"})
	if err != nil {
		t.Fatalf("missing commit should fall back cleanly, got err=%v", err)
	}
	if ma := actionMap(planMiss)[ciRel]; ma.Action != scaffold.ActionConflict || ma.SidecarPath != ciRel+".harness-new" {
		t.Fatalf("missing baseline should fall back to sidecar: %+v", ma)
	}
	// 上游模板相对基线未变化（base == target）而仅用户单方面修改时，必须保持 conflict 不得误判为 sync（T-338）
	mf.LastUpgradeCommit = baseCommit
	mf.WriteManifest(mfPath)
	planSkillRel := ".claude/skills/plan/SKILL.md"
	os.WriteFile(filepath.Join(dir, filepath.FromSlash(planSkillRel)), []byte("unilateral drift\n"), 0o644)
	planDrift, err := scaffold.PlanManaged(dir, scaffold.PlanOptions{Version: "0.24.0", ConflictStrategy: "merge"})
	if err != nil {
		t.Fatal(err)
	}
	if da := actionMap(planDrift)[planSkillRel]; da.Action != scaffold.ActionConflict || da.SidecarPath != planSkillRel+".harness-new" {
		t.Fatalf("unilateral user drift when upstream unchanged must stay conflict, got %+v", da)
	}
}
