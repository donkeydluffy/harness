package app

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/workspace"
)

func upgradeGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "core.hooksPath=/dev/null"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestUpgrade_IF_092(t *testing.T) {
	dir := t.TempDir()
	upgradeGit(t, dir, "init", "-q", "-b", "main")
	if _, err := Init(dir, scaffold.InitOptions{Languages: []string{"go"}, Agents: []string{"claudecode"}, CI: "github", CIVersion: "0.22.0"}); err != nil {
		t.Fatal(err)
	}
	// 构造含已批准 PRD 单位的 v2 锁文件 + 自定义保留行 .harness/.gitignore
	prdPath := filepath.Join(dir, "docs/PRD.md")
	if err := os.WriteFile(prdPath, []byte("# PRD\n\n- Current-Release: 1\n\n### FR-001 demo\n- Status: Active\n- Release: 1\n- Priority: P0\n\n- AC-001-1: ok\n  - AC-001-1/N1: ok\n  - AC-001-1/E1: err\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	snap0, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	lk := &lock.Lock{Version: lock.UnitVersion, Items: snap0.LockItems(), Units: map[string]lock.UnitApproval{}}
	for _, u := range approval.Units(snap0) {
		lk.Units[u.ID] = lock.UnitApproval{Hash: u.Hash, Text: u.Text, By: "tester"}
	}
	if err := lk.Write(filepath.Join(dir, lock.File)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".harness/.gitignore"), []byte("snap/\nsession/\n.gitignore\ncustom-ignore/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 删除清单模拟老项目冷启动，并提交干净基线
	os.Remove(filepath.Join(dir, filepath.FromSlash(lock.ManifestFile)))
	upgradeGit(t, dir, "add", "-A")
	upgradeGit(t, dir, "commit", "-q", "-m", "initial")

	// 1. 只读预演零落盘
	plan, err := PlanUpgrade(dir, UpgradeOptions{Version: "0.23.0"})
	if err != nil {
		t.Fatalf("PlanUpgrade: %v", err)
	}
	if !plan.Bootstrap || !plan.DryRun {
		t.Fatalf("expected bootstrap dry-run plan: %+v", plan)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(lock.ManifestFile))); !os.IsNotExist(err) {
		t.Fatalf("PlanUpgrade must not write manifest")
	}

	// 2. 脏工作区拒绝执行，传 AllowDirty 或干净工作区放行
	os.WriteFile(filepath.Join(dir, "dirty.tmp"), []byte("x\n"), 0o644)
	var dirtyErr *DirtyWorktreeError
	if _, err := Upgrade(dir, UpgradeOptions{Version: "0.23.0"}); !errors.As(err, &dirtyErr) {
		t.Fatalf("expected DirtyWorktreeError, got %v", err)
	}
	os.Remove(filepath.Join(dir, "dirty.tmp"))

	// 3. 正式升级：冷启动建档 + lock v2->v3 零审批失效 + gitignore 保留用户行并补齐 backups/
	res, err := Upgrade(dir, UpgradeOptions{Version: "0.23.0"})
	if err != nil {
		t.Fatalf("Upgrade: %v", err)
	}
	if !res.Applied || res.BackupDir == "" {
		t.Fatalf("expected applied with backup: %+v", res)
	}
	lkAfter, err := lock.Read(filepath.Join(dir, lock.File))
	if err != nil || lkAfter.Version != lock.SlimVersion {
		t.Fatalf("expected lock v3 after upgrade: v=%d err=%v", lkAfter.Version, err)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(lock.TextStoreFile))); err != nil {
		t.Fatalf("expected approved-texts.json.gz created: %v", err)
	}
	giBytes, _ := os.ReadFile(filepath.Join(dir, ".harness/.gitignore"))
	if !strings.Contains(string(giBytes), "backups/") || !strings.Contains(string(giBytes), "custom-ignore/") {
		t.Fatalf("expected backups/ added and custom-ignore/ preserved: %q", giBytes)
	}
	snapAfter, err := workspace.Load(dir, workspace.LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for id, st := range approval.Evaluate(snapAfter) {
		if st.State != approval.Approved {
			t.Fatalf("unit %s should remain Approved after upgrade, got %s", id, st.State)
		}
	}

	// 4. 重复升级幂等（Applied == false）
	upgradeGit(t, dir, "add", "-A")
	upgradeGit(t, dir, "commit", "-q", "-m", "upgraded")
	res2, err := Upgrade(dir, UpgradeOptions{Version: "0.23.0"})
	if err != nil || res2.Applied {
		t.Fatalf("second upgrade should be noop: applied=%v err=%v", res2.Applied, err)
	}

	// 5. 托管冲突：默认写出旁路文件并报错不覆盖；ForceManaged 备份覆盖；RollbackUpgrade 恢复
	skillRel := ".claude/skills/plan/SKILL.md"
	skillAbs := filepath.Join(dir, filepath.FromSlash(skillRel))
	if err := os.WriteFile(skillAbs, []byte("manual edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var confErr *UpgradeConflictError
	if _, err := Upgrade(dir, UpgradeOptions{Version: "0.24.0", AllowDirty: true}); !errors.As(err, &confErr) {
		t.Fatalf("expected UpgradeConflictError, got %v", err)
	}
	if got, _ := os.ReadFile(skillAbs); string(got) != "manual edit\n" {
		t.Fatalf("conflicted file must not be overwritten: %q", got)
	}
	if _, err := os.Stat(skillAbs + ".harness-new"); err != nil {
		t.Fatalf("expected sidecar file created: %v", err)
	}
	os.Remove(skillAbs + ".harness-new")

	// 5b. 注入后检异常验证自动全量回滚
	prevHook := upgradePostCheckHook
	upgradePostCheckHook = func(string) error { return errors.New("injected post-check failure") }
	resFail, err := Upgrade(dir, UpgradeOptions{Version: "0.24.0", AllowDirty: true, ForceManaged: true})
	upgradePostCheckHook = prevHook
	if err == nil || !resFail.RolledBack {
		t.Fatalf("expected auto rollback on post-check failure: res=%+v err=%v", resFail, err)
	}
	if got, _ := os.ReadFile(skillAbs); string(got) != "manual edit\n" {
		t.Fatalf("auto rollback should restore manual edit, got %q", got)
	}

	// 5c. 正常 ForceManaged 升级 + 手动 RollbackUpgrade 恢复
	resForce, err := Upgrade(dir, UpgradeOptions{Version: "0.24.0", AllowDirty: true, ForceManaged: true})
	if err != nil || !resForce.Applied {
		t.Fatalf("ForceManaged upgrade failed: res=%+v err=%v", resForce, err)
	}
	if got, _ := os.ReadFile(skillAbs); string(got) == "manual edit\n" {
		t.Fatal("ForceManaged should converge skill to new template")
	}
	if _, err := RollbackUpgrade(dir, ""); err != nil {
		t.Fatalf("RollbackUpgrade failed: %v", err)
	}
	if got, _ := os.ReadFile(skillAbs); string(got) != "manual edit\n" {
		t.Fatalf("RollbackUpgrade should restore original content, got %q", got)
	}

	// 6. 旧二进制 Fail-Closed 拦截
	var skew *workspace.VersionSkewError
	if _, err := PlanUpgrade(dir, UpgradeOptions{Version: "0.22.0"}); !errors.As(err, &skew) {
		t.Fatalf("older binary should fail-closed with VersionSkewError, got %v", err)
	}

	// 7. Doctor 托管资产漂移修复提示包含 harness upgrade
	docRep, err := Doctor(dir)
	if err != nil {
		t.Fatal(err)
	}
	foundUpgradeHint := false
	for _, it := range docRep.Items {
		if it.Name == "managed.assets" && it.Status == "fail" && strings.Contains(it.Fix, "harness upgrade --dry-run") && strings.Contains(it.Fix, "harness upgrade") {
			foundUpgradeHint = true
		}
	}
	if !foundUpgradeHint {
		t.Fatalf("expected doctor managed.assets fail with harness upgrade hint, got %+v", docRep.Items)
	}

	// 9. Release 24: 代理 hook 键控合并后保留用户字段且 Doctor agent.hooks 通过；非重叠托管修改经三方合并自动收敛
	dirR24 := t.TempDir()
	upgradeGit(t, dirR24, "init", "-q", "-b", "main")
	if _, err := Init(dirR24, scaffold.InitOptions{Languages: []string{"go"}, Agents: []string{"claudecode"}, CI: "github", CIVersion: "0.23.0"}); err != nil {
		t.Fatal(err)
	}
	upgradeGit(t, dirR24, "add", "-A")
	upgradeGit(t, dirR24, "commit", "-q", "-m", "init-r24")
	outRev, _ := exec.Command("git", "-C", dirR24, "rev-parse", "HEAD").Output()
	settingsAbs := filepath.Join(dirR24, ".claude/settings.json")
	customSettings := `{
  "permissions": {"allow": ["Bash(go test:*)"]},
  "env": {"TEAM": "core"},
  "hooks": {
    "PreToolUse": [{"matcher": "Write", "hooks": [{"type": "command", "command": "echo my-hook"}]}]
  }
}`
	os.WriteFile(settingsAbs, []byte(customSettings), 0o644)
	ciAbs := filepath.Join(dirR24, ".github/workflows/harness.yml")
	ciOrig, _ := os.ReadFile(ciAbs)
	mfAbs := filepath.Join(dirR24, filepath.FromSlash(lock.ManifestFile))
	mf24, _ := lock.ReadManifest(mfAbs)
	mf24.LastUpgradeCommit = strings.TrimSpace(string(outRev))
	mf24.WriteManifest(mfAbs)
	os.WriteFile(ciAbs, append(ciOrig, []byte("\n# user ci comment\n")...), 0o644)
	upgradeGit(t, dirR24, "add", "-A")
	upgradeGit(t, dirR24, "commit", "-q", "-m", "user-tail-edit")

	resR24, err := Upgrade(dirR24, UpgradeOptions{Version: "0.24.0", ConflictStrategy: "merge"})
	if err != nil || !resR24.Applied {
		t.Fatalf("R24 upgrade with hook merge + 3-way merge failed: res=%+v err=%v", resR24, err)
	}
	gotSettings, _ := os.ReadFile(settingsAbs)
	if !strings.Contains(string(gotSettings), `"permissions"`) || !strings.Contains(string(gotSettings), "echo my-hook") {
		t.Fatalf("merged settings lost user customization:\n%s", gotSettings)
	}
	gotCI, _ := os.ReadFile(ciAbs)
	if !strings.Contains(string(gotCI), "v0.24.0") || !strings.Contains(string(gotCI), "# user ci comment") {
		t.Fatalf("3-way merged CI lost edits:\n%s", gotCI)
	}
	docR24, err := Doctor(dirR24)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range docR24.Items {
		if it.Name == "agent.hooks" && it.Status != "pass" {
			t.Fatalf("doctor agent.hooks should pass user-extended hook config: %+v", it)
		}
	}

	// 10. Release 25: Doctor B>P 温和提示与 B==P 零冗余；--commit 脏工作区拦截、成功提交与 noop 不建空提交（AC-091-1）
	prevDocVer := doctorVersion
	t.Cleanup(func() { doctorVersion = prevDocVer })
	doctorVersion = func() string { return "0.25.0" }
	docWarn, err := Doctor(dirR24)
	if err != nil {
		t.Fatal(err)
	}
	foundVerWarn := false
	for _, it := range docWarn.Items {
		if it.Name == "harness.version" && it.Status == "warn" && strings.Contains(it.Detail, "0.25.0") && strings.Contains(it.Detail, "0.24.0") && strings.Contains(it.Detail, "harness upgrade --dry-run") {
			foundVerWarn = true
		}
	}
	if !foundVerWarn {
		t.Fatalf("doctor should emit harness.version warn when B > P: %+v", docWarn.Items)
	}
	doctorVersion = func() string { return "0.24.0" }
	docSame, _ := Doctor(dirR24)
	for _, it := range docSame.Items {
		if it.Name == "harness.version" {
			t.Fatalf("doctor must not emit redundant harness.version when B == P: %+v", it)
		}
	}

	dirC := t.TempDir()
	upgradeGit(t, dirC, "init", "-q", "-b", "main")
	upgradeGit(t, dirC, "config", "user.name", "tester")
	upgradeGit(t, dirC, "config", "user.email", "tester@example.com")
	if _, err := Init(dirC, scaffold.InitOptions{Languages: []string{"go"}, Agents: []string{"claudecode"}, CI: "github", CIVersion: "0.24.0"}); err != nil {
		t.Fatal(err)
	}
	// 用空钩子隔离单测环境 PATH，真实 pre-commit/commit-msg 钩子在端到端测试验证
	upgradeGit(t, dirC, "config", "core.hooksPath", "/dev/null")
	upgradeGit(t, dirC, "add", "-A")
	upgradeGit(t, dirC, "commit", "-q", "-m", "init-r25")
	// 脏工作区即使带 AllowDirty 也拒绝 --commit
	os.WriteFile(filepath.Join(dirC, "extra.txt"), []byte("dirty\n"), 0o644)
	if _, err := Upgrade(dirC, UpgradeOptions{Version: "0.25.0", Commit: true, AllowDirty: true}); err == nil {
		t.Fatal("--commit must reject dirty worktree even with AllowDirty")
	}
	os.Remove(filepath.Join(dirC, "extra.txt"))
	resC, err := Upgrade(dirC, UpgradeOptions{Version: "0.25.0", Commit: true})
	if err != nil || !resC.Applied || resC.CommitHash == "" {
		t.Fatalf("--commit upgrade failed: res=%+v err=%v", resC, err)
	}
	msgOut, _ := exec.Command("git", "-C", dirC, "log", "-1", "--format=%B").Output()
	if !strings.Contains(string(msgOut), "Upgrade: 0.25.0") {
		t.Fatalf("expected Upgrade trailer in commit msg:\n%s", msgOut)
	}
	// 无变更时不建空提交
	resNoop, err := Upgrade(dirC, UpgradeOptions{Version: "0.25.0", Commit: true})
	if err != nil || resNoop.Applied || resNoop.CommitHash != "" {
		t.Fatalf("noop --commit must not create empty commit: res=%+v err=%v", resNoop, err)
	}
}
