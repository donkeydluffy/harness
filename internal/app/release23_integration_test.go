package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lock"
)

const (
	r23CI     = ".github/workflows/harness.yml"
	r23Plan   = ".claude/skills/plan/SKILL.md"
	r23Evolve = ".claude/skills/evolve/SKILL.md"
)

type r23Action struct{ Path, Action, Diff string }
type r23UpgradeOut struct {
	DryRun    bool        `json:"dryRun"`
	Applied   bool        `json:"applied"`
	BackupDir string      `json:"backupDir"`
	Actions   []r23Action `json:"actions"`
}

func r23Git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "core.hooksPath=/dev/null"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func r23CommitAll(t *testing.T, dir, msg string) {
	t.Helper()
	r23Git(t, dir, "add", "-A")
	r23Git(t, dir, "commit", "-q", "-m", msg)
}

func r23InitCommittedRepo(t *testing.T, ver string) string {
	t.Helper()
	dir := t.TempDir()
	r23Git(t, dir, "init", "-q", "-b", "main")
	r23MustRun(t, dir, "init", "--lang", "go", "--ci-version", ver)
	r23CommitAll(t, dir, "initial")
	return dir
}

func r23Path(dir, rel string) string { return filepath.Join(dir, filepath.FromSlash(rel)) }

func r23MustRun(t *testing.T, dir string, args ...string) result {
	t.Helper()
	r := runHarness(t, dir, args...)
	if r.Code != 0 {
		t.Fatalf("harness %v failed: code=%d out=%s err=%s", args, r.Code, r.Stdout, r.Stderr)
	}
	return r
}

func r23ReadManifest(t *testing.T, dir string) *lock.Manifest {
	t.Helper()
	mf, err := lock.ReadManifest(filepath.Join(dir, filepath.FromSlash(lock.ManifestFile)))
	if err != nil || mf == nil {
		t.Fatalf("read manifest: mf=%v err=%v", mf, err)
	}
	return mf
}

func r23RunBin(t *testing.T, bin, dir, stdin string, args ...string) result {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var out, errBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errBuf
	err := cmd.Run()
	r := result{Stdout: out.String(), Stderr: errBuf.String()}
	if ee, ok := err.(*exec.ExitError); ok {
		r.Code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("exec %s %v: %v", bin, args, err)
	}
	return r
}

func r23ParseUpgrade(t *testing.T, stdout string) r23UpgradeOut {
	t.Helper()
	var out r23UpgradeOut
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("json parse: %v\n%s", err, stdout)
	}
	return out
}

func r23FindAction(t *testing.T, actions []r23Action, path string) r23Action {
	t.Helper()
	for _, a := range actions {
		if a.Path == path {
			return a
		}
	}
	t.Fatalf("actions missing %s", path)
	return r23Action{}
}

// ---- AC-089-1: 升级清单、冷启动、门禁保护与 CRLF/LF ----

func TestRelease23_AC_089_1_N1(t *testing.T) {
	dir := initDir(t, "go")
	mf := r23ReadManifest(t, dir)
	if mf.HarnessVersion != "0.2.900" || len(mf.Managed) < 10 {
		t.Fatalf("unexpected manifest content: %+v", mf)
	}
	for rel, entry := range mf.Managed {
		raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil || entry.SHA256 == "" || entry.SHA256 != lock.HashContent(raw) {
			t.Fatalf("manifest hash mismatch for %s: entry=%+v err=%v", rel, entry, err)
		}
	}
	wantPass(t, checkJSON(t, dir))
}

func TestRelease23_AC_089_1_N2(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.22.0")
	r23MustRun(t, dir, "lock")
	os.Remove(filepath.Join(dir, filepath.FromSlash(lock.ManifestFile)))
	r23CommitAll(t, dir, "pre-manifest")
	cfgBefore := readFile(t, dir, "harness.json")

	r23MustRun(t, dir, "upgrade", "--ci-version", "0.23.0")
	if readFile(t, dir, "harness.json") != cfgBefore || !strings.Contains(readFile(t, dir, r23CI), "v0.23.0") {
		t.Fatalf("harness.json must stay unchanged and CI pin must update to v0.23.0")
	}
	mf := r23ReadManifest(t, dir)
	if mf.HarnessVersion != "0.23.0" || mf.CI != "github" || !slices.Contains(mf.Agents, "claudecode") {
		t.Fatalf("bootstrap manifest mismatch: %+v", mf)
	}
	wantPass(t, checkJSON(t, dir, "cfg.01"))
}

func TestRelease23_AC_089_1_E1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	wantDeny(t, hook(t, dir, "PreToolUse", writeTool(dir, ".harness/manifest.json", "{}")), "gate.protect")
	wantDeny(t, hook(t, dir, "PreToolUse", bashTool("echo '{}' > .harness/manifest.json")), "gate.protect")
	wantDeny(t, hook(t, dir, "PreToolUse", bashTool("rm -f .harness/manifest.json")), "gate.protect")
}

func TestRelease23_AC_089_1_B1(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.22.0")
	writeFile(t, dir, r23Plan, strings.ReplaceAll(readFile(t, dir, r23Plan), "\n", "\r\n"))
	plan := r23ParseUpgrade(t, r23MustRun(t, dir, "upgrade", "--dry-run", "--json", "--ci-version", "0.22.0").Stdout)
	if a := r23FindAction(t, plan.Actions, r23Plan); a.Action != "sync" {
		t.Fatalf("CRLF file should be sync, got %s", a.Action)
	}
}

// ---- AC-089-2: 四态协调、只读预演、冲突保护与脚手架保护 ----

func TestRelease23_AC_089_2_N1(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.22.0")
	os.Remove(filepath.Join(dir, filepath.FromSlash(r23Evolve)))
	oldRel := ".claude/skills/old_deprecated/SKILL.md"
	origPlan := readFile(t, dir, r23Plan)
	writeFile(t, dir, r23Plan, "old plan template\n")
	writeFile(t, dir, oldRel, "deprecated skill\n")
	mfPath := filepath.Join(dir, filepath.FromSlash(lock.ManifestFile))
	mf := r23ReadManifest(t, dir)
	mf.Managed[r23Plan] = lock.ManagedFile{Tier: "managed", SHA256: lock.HashContent([]byte("old plan template\n"))}
	mf.Managed[oldRel] = lock.ManagedFile{Tier: "managed", SHA256: lock.HashContent([]byte("deprecated skill\n"))}
	if err := mf.WriteManifest(mfPath); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	r23CommitAll(t, dir, "prep-4state")

	r23MustRun(t, dir, "upgrade", "--ci-version", "0.23.0")
	if _, err := os.Stat(r23Path(dir, r23Evolve)); err != nil {
		t.Fatalf("new skill should be created: %v", err)
	}
	if readFile(t, dir, r23Plan) != origPlan || !strings.Contains(readFile(t, dir, r23CI), "v0.23.0") {
		t.Fatalf("unmodified older skill and CI pin should auto-update")
	}
	if _, err := os.Stat(r23Path(dir, oldRel)); !os.IsNotExist(err) {
		t.Fatalf("unmodified deprecated skill should be pruned")
	}
	mfAfter := r23ReadManifest(t, dir)
	if mfAfter.HarnessVersion != "0.23.0" || mfAfter.Managed[r23Evolve].SHA256 == "" || mfAfter.Managed[oldRel].SHA256 != "" {
		t.Fatalf("manifest not updated: %+v", mfAfter)
	}
}

func TestRelease23_AC_089_2_N2(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.22.0")
	ciBefore, mfBefore := readFile(t, dir, r23CI), readFile(t, dir, lock.ManifestFile)
	out := r23ParseUpgrade(t, r23MustRun(t, dir, "upgrade", "--dry-run", "--diff", "--json", "--ci-version", "0.23.0").Stdout)
	if !out.DryRun || out.Applied {
		t.Fatalf("expected dryRun=true applied=false, got %+v", out)
	}
	a := r23FindAction(t, out.Actions, r23CI)
	if a.Action != "update" || !strings.Contains(a.Diff, "--- a/") || !strings.Contains(a.Diff, "+++ b/") || !strings.Contains(a.Diff, "v0.23.0") {
		t.Fatalf("unexpected CI diff action: %+v", a)
	}
	if readFile(t, dir, r23CI) != ciBefore || readFile(t, dir, lock.ManifestFile) != mfBefore {
		t.Fatalf("dry-run must not modify any workspace file or manifest")
	}
}

func TestRelease23_AC_089_2_E1(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.22.0")
	writeFile(t, dir, r23Plan, "user manual patch\n")
	if r := runHarness(t, dir, "upgrade", "--ci-version", "0.23.0", "--allow-dirty"); r.Code == 0 || !strings.Contains(r.Stderr, "--force-managed") {
		t.Fatalf("conflict should fail with --force-managed hint: code=%d err=%s", r.Code, r.Stderr)
	}
	sidecar := filepath.Join(dir, filepath.FromSlash(r23Plan+".harness-new"))
	if readFile(t, dir, r23Plan) != "user manual patch\n" {
		t.Fatalf("conflicted file must not be overwritten")
	}
	if _, err := os.Stat(sidecar); err != nil {
		t.Fatalf("expected sidecar .harness-new file: %v", err)
	}
	os.Remove(sidecar)

	out := r23ParseUpgrade(t, r23MustRun(t, dir, "upgrade", "--json", "--ci-version", "0.23.0", "--allow-dirty", "--force-managed").Stdout)
	bak, err := os.ReadFile(filepath.Join(r23Path(dir, out.BackupDir), "files", filepath.FromSlash(r23Plan)))
	if readFile(t, dir, r23Plan) == "user manual patch\n" || err != nil || string(bak) != "user manual patch\n" {
		t.Fatalf("force-managed should converge skill and back up original under %s: err=%v got=%q", out.BackupDir, err, string(bak))
	}
}

func TestRelease23_AC_089_2_B1(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.22.0")
	writeFile(t, dir, "docs/PRD.md", "# Custom PRD\n")
	writeFile(t, dir, "docs/tasks.md", "# Custom Tasks\n")
	customSkill := ".claude/skills/my-custom/SKILL.md"
	writeFile(t, dir, customSkill, "# My Custom Skill\n")
	cfgBefore := readFile(t, dir, "harness.json")

	r23MustRun(t, dir, "upgrade", "--ci-version", "0.23.0", "--allow-dirty", "--force-managed")
	if readFile(t, dir, "docs/PRD.md") != "# Custom PRD\n" || readFile(t, dir, "docs/tasks.md") != "# Custom Tasks\n" ||
		readFile(t, dir, "harness.json") != cfgBefore || readFile(t, dir, customSkill) != "# My Custom Skill\n" {
		t.Fatalf("user scaffolds & custom skill must remain untouched")
	}
	writeFile(t, dir, ".git/hooks/pre-commit", "#!/bin/sh\n# 由 harness init 生成\necho stale\n")
	writeFile(t, dir, ".git/hooks/commit-msg", "#!/bin/sh\necho user-owned\n")
	r23MustRun(t, dir, "upgrade", "--hooks-only")
	if strings.Contains(readFile(t, dir, ".git/hooks/pre-commit"), "echo stale") || readFile(t, dir, ".git/hooks/commit-msg") != "#!/bin/sh\necho user-owned\n" {
		t.Fatalf("hooks-only should refresh generated pre-commit and keep user commit-msg")
	}
}

// ---- AC-089-3: 锁迁移零审批失效、回滚、脏工作区/故障自动回滚与幂等 ----

func TestRelease23_AC_089_3_N1(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.22.0")
	r23MustRun(t, dir, "lock")
	mustApprove(t, dir, "prd")
	lk, err := lock.Read(filepath.Join(dir, lock.File))
	if err != nil {
		t.Fatal(err)
	}
	texts, _ := lock.ReadTexts(r23Path(dir, lock.TextStoreFile))
	lk.Version = lock.UnitVersion
	for id, u := range lk.Units {
		if texts[id] != "" {
			u.Text = texts[id]
			lk.Units[id] = u
		}
	}
	if err := lk.Write(filepath.Join(dir, lock.File)); err != nil {
		t.Fatal(err)
	}
	os.Remove(r23Path(dir, lock.TextStoreFile))
	r23CommitAll(t, dir, "v2-lock")

	r23MustRun(t, dir, "upgrade", "--ci-version", "0.23.0")
	lkAfter, err := lock.Read(filepath.Join(dir, lock.File))
	if _, statErr := os.Stat(r23Path(dir, lock.TextStoreFile)); err != nil || statErr != nil || lkAfter.Version != lock.SlimVersion || len(lkAfter.Units) != len(lk.Units) || len(lkAfter.Units) == 0 {
		t.Fatalf("expected v3 lock (%d units) & text store: v=%d got=%d err=%v stat=%v", len(lk.Units), lkAfter.Version, len(lkAfter.Units), err, statErr)
	}
	if w := approvalWarnings(t, dir); strings.Contains(w, "批准已失效") || strings.Contains(w, "docs/PRD.md") {
		t.Fatalf("upgrade must not stale approved units:\n%s", w)
	}
}

func TestRelease23_AC_089_3_N2(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.22.0")
	ciBefore, mfBefore := readFile(t, dir, r23CI), readFile(t, dir, lock.ManifestFile)
	r23MustRun(t, dir, "upgrade", "--ci-version", "0.23.0")
	if readFile(t, dir, r23CI) == ciBefore || readFile(t, dir, lock.ManifestFile) == mfBefore {
		t.Fatalf("upgrade should have updated CI & manifest before rollback")
	}
	r23MustRun(t, dir, "upgrade", "--rollback")
	if readFile(t, dir, r23CI) != ciBefore || readFile(t, dir, lock.ManifestFile) != mfBefore {
		t.Fatalf("rollback did not restore pre-upgrade files")
	}
}

func TestRelease23_AC_089_3_E1(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.22.0")
	writeFile(t, dir, "uncommitted.txt", "dirty\n")
	if r := runHarness(t, dir, "upgrade", "--ci-version", "0.23.0"); r.Code == 0 || !strings.Contains(r.Stderr, "--allow-dirty") {
		t.Fatalf("dirty worktree should fail: code=%d err=%s", r.Code, r.Stderr)
	}
	os.Remove(filepath.Join(dir, "uncommitted.txt"))
	if os.Getuid() == 0 {
		return
	}
	os.Remove(filepath.Join(dir, filepath.FromSlash(r23Evolve)))
	r23CommitAll(t, dir, "drop-evolve")
	ciDir := filepath.Join(dir, ".github/workflows")
	ciBefore, mfBefore := readFile(t, dir, r23CI), readFile(t, dir, lock.ManifestFile)
	os.Chmod(ciDir, 0o555)
	defer os.Chmod(ciDir, 0o755)
	if r := runHarness(t, dir, "upgrade", "--ci-version", "0.23.0"); r.Code == 0 {
		os.Chmod(ciDir, 0o755)
		t.Fatalf("unwritable target should fail upgrade")
	}
	os.Chmod(ciDir, 0o755)
	if _, err := os.Stat(r23Path(dir, r23Evolve)); !os.IsNotExist(err) || readFile(t, dir, r23CI) != ciBefore || readFile(t, dir, lock.ManifestFile) != mfBefore {
		t.Fatalf("failed upgrade must roll back created %s, CI, and manifest", r23Evolve)
	}
}

func TestRelease23_AC_089_3_B1(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.22.0")
	r23MustRun(t, dir, "upgrade", "--ci-version", "0.23.0")
	r23CommitAll(t, dir, "after-upgrade")
	if out := r23ParseUpgrade(t, r23MustRun(t, dir, "upgrade", "--json", "--ci-version", "0.23.0").Stdout); out.Applied || out.BackupDir != "" {
		t.Fatalf("second upgrade should be idempotent noop with no backup: %+v", out)
	}
}

// ---- AC-089-4: 漂移指引、旧二进制 Fail-Closed 与门禁边界 ----

func TestRelease23_AC_089_4_N1(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.22.0")
	writeFile(t, dir, r23Plan, "drifted\n")
	bin23 := buildIn(t, repoRoot, "-ldflags", ciFixtureFlags+" -X github.com/donkeydluffy/harness/internal/version.injected=v0.23.0")
	for _, args := range [][]string{{"check", "cfg.02"}, {"doctor"}} {
		if r := r23RunBin(t, bin23, dir, "", args...); r.Code == 0 || !strings.Contains(r.Stdout, "harness upgrade --dry-run") {
			t.Fatalf("%v should guide harness upgrade: code=%d out=%s", args, r.Code, r.Stdout)
		}
	}
}

func TestRelease23_AC_089_4_E1(t *testing.T) {
	dir := r23InitCommittedRepo(t, "0.23.0")
	bin22 := buildIn(t, repoRoot, "-ldflags", ciFixtureFlags+" -X github.com/donkeydluffy/harness/internal/version.injected=v0.22.0")
	for _, args := range [][]string{{"check"}, {"lock"}, {"approve", "--dry-run", "prd"}, {"upgrade"}} {
		r := r23RunBin(t, bin22, dir, "", args...)
		if combined := r.Stdout + r.Stderr; r.Code == 0 || !strings.Contains(combined, "0.23.0") || !strings.Contains(combined, "升级") {
			t.Errorf("older binary %v should fail-closed: code=%d out=%s", args, r.Code, combined)
		}
	}
	if _, err := exec.LookPath("script"); err == nil {
		var cmd *exec.Cmd
		if runtime.GOOS == "darwin" || runtime.GOOS == "freebsd" {
			cmd = exec.Command("script", "-q", "/dev/null", bin22, "approve", "prd")
		} else if runtime.GOOS == "linux" {
			cmd = exec.Command("script", "-qec", fmt.Sprintf("%q approve prd", bin22), "/dev/null")
		}
		if cmd != nil {
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "0.23.0") || !strings.Contains(string(out), "升级") {
				t.Errorf("older binary interactive approve should fail-closed: err=%v out=%s", err, out)
			}
		}
	}
	gateIn, _ := json.Marshal(writeTool(dir, "docs/PRD.md", "# edit\n"))
	rg := r23RunBin(t, bin22, dir, string(gateIn), "gate", "claudecode", "PreToolUse")
	if !strings.Contains(rg.Stdout, `"deny"`) || !strings.Contains(rg.Stdout, "0.23.0") || !strings.Contains(rg.Stdout, "升级") {
		t.Fatalf("older binary write gate should fail-closed deny: %s%s", rg.Stdout, rg.Stderr)
	}
}

func TestRelease23_AC_089_4_E2(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	for _, cmd := range []string{"harness upgrade", "harness upgrade --force-managed", "harness upgrade --rollback"} {
		wantDeny(t, hook(t, dir, "PreToolUse", bashTool(cmd)), "gate.protect", "终端")
	}
}

func TestRelease23_AC_089_4_B1(t *testing.T) {
	dir := gateDir(t, true, activeTasks)
	for _, cmd := range []string{"harness upgrade --dry-run", "harness upgrade --dry-run --json"} {
		wantAllow(t, hook(t, dir, "PreToolUse", bashTool(cmd)))
	}
}
