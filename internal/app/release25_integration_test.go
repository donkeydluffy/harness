package app_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func r25BuildHarnessInPath(t *testing.T, ver string) (bin string, binDir string) {
	t.Helper()
	binDir = t.TempDir()
	name := "harness"
	if runtime.GOOS == "windows" {
		name = "harness.exe"
	}
	bin = filepath.Join(binDir, name)
	cmd := exec.Command("go", "build", "-ldflags", ciFixtureFlags+" -X github.com/donkeydluffy/harness/internal/version.injected=v"+ver, "-o", bin, "./cmd/harness")
	cmd.Dir = repoRoot
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build harness v%s: %v\n%s", ver, err, out)
	}
	return bin, binDir
}

func r25RunWithPath(t *testing.T, bin, binDir, dir, stdin string, args ...string) result {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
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

// ---- AC-091-1: 新二进制温和提示与 --commit 规范独立升级提交 ----

func TestRelease25_AC_091_1_N1(t *testing.T) {
	bin25, binDir := r25BuildHarnessInPath(t, "0.25.0")
	dir := r24InitRepo(t, "0.24.0", "claudecode")

	// SessionStart 注入单行版本差异与 harness upgrade --dry-run 提示（非阻断）
	ssIn, _ := json.Marshal(map[string]any{"session_id": "r25-hint", "cwd": dir})
	rSS := r25RunWithPath(t, bin25, binDir, dir, string(ssIn), "gate", "claudecode", "SessionStart")
	if rSS.Code != 0 {
		t.Fatalf("B > P SessionStart should exit 0: code=%d out=%s err=%s", rSS.Code, rSS.Stdout, rSS.Stderr)
	}
	var ssOut struct {
		Decision           string `json:"decision"`
		HookSpecificOutput struct {
			AdditionalContext  string `json:"additionalContext"`
			PermissionDecision string `json:"permissionDecision"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(rSS.Stdout), &ssOut); err != nil {
		t.Fatalf("parse SessionStart json: %v\n%s", err, rSS.Stdout)
	}
	if ssOut.Decision != "" || ssOut.HookSpecificOutput.PermissionDecision != "" {
		t.Fatalf("B > P SessionStart must be non-blocking: %+v", ssOut)
	}
	hasSingleLineHint := false
	for _, line := range strings.Split(ssOut.HookSpecificOutput.AdditionalContext, "\n") {
		if strings.Contains(line, "0.25.0") && strings.Contains(line, "0.24.0") && strings.Contains(line, "harness upgrade --dry-run") {
			hasSingleLineHint = true
			break
		}
	}
	if !hasSingleLineHint {
		t.Fatalf("B > P SessionStart missing single-line upgrade hint in additionalContext:\n%s", ssOut.HookSpecificOutput.AdditionalContext)
	}

	// harness doctor 输出 harness.version warn 项（退出码 0，非阻断）
	rDoc := r25RunWithPath(t, bin25, binDir, dir, "", "doctor", "--json")
	if rDoc.Code != 0 {
		t.Fatalf("B > P doctor should remain non-blocking (exit 0): code=%d out=%s err=%s", rDoc.Code, rDoc.Stdout, rDoc.Stderr)
	}
	var doc struct {
		Items []struct {
			Name, Status, Detail, Fix string
		}
	}
	if err := json.Unmarshal([]byte(rDoc.Stdout), &doc); err != nil {
		t.Fatalf("parse doctor json: %v\n%s", err, rDoc.Stdout)
	}
	found := false
	for _, it := range doc.Items {
		if it.Name == "harness.version" && it.Status == "warn" &&
			strings.Contains(it.Detail, "0.25.0") && strings.Contains(it.Detail, "0.24.0") && strings.Contains(it.Detail, "harness upgrade --dry-run") {
			found = true
		}
	}
	if !found {
		t.Fatalf("doctor json missing harness.version warn item: %+v", doc.Items)
	}
}

func TestRelease25_AC_091_1_N2(t *testing.T) {
	bin25, binDir := r25BuildHarnessInPath(t, "0.25.0")
	spec := upgradeFixtureSpec{
		Name:        "commit-standard",
		Mode:        "",
		Agents:      []string{"claudecode"},
		CIVersion:   "0.24.0",
		LockVersion: 2,
	}
	dir, _ := materializeUpgradeFixture(t, bin25, spec)
	r24GitOut(t, dir, "config", "commit.gpgsign", "false")
	beforeHead := r24GitOut(t, dir, "rev-parse", "HEAD")

	// 运行真实 pre-commit 与 commit-msg 钩子的 harness upgrade --commit
	r := r25RunWithPath(t, bin25, binDir, dir, "", "upgrade", "--commit", "--json")
	if r.Code != 0 {
		t.Fatalf("upgrade --commit failed: code=%d out=%s err=%s", r.Code, r.Stdout, r.Stderr)
	}
	var out struct {
		Applied    bool   `json:"applied"`
		CommitHash string `json:"commitHash"`
	}
	if err := json.Unmarshal([]byte(r.Stdout), &out); err != nil {
		t.Fatalf("parse upgrade json: %v\n%s", err, r.Stdout)
	}
	afterHead := r24GitOut(t, dir, "rev-parse", "HEAD")
	if !out.Applied || out.CommitHash == "" || out.CommitHash != afterHead || afterHead == beforeHead {
		t.Fatalf("expected new standalone upgrade commit: before=%s after=%s out=%+v", beforeHead, afterHead, out)
	}
	msg := r24GitOut(t, dir, "log", "-1", "--format=%B")
	if !strings.Contains(msg, "Upgrade: 0.25.0") {
		t.Fatalf("commit message missing Upgrade trailer:\n%s", msg)
	}
	changed := r24GitOut(t, dir, "show", "--name-only", "--format=", "HEAD")
	for _, want := range []string{".harness/manifest.json", r23CI, "harness.lock", ".harness/approved-texts.json.gz"} {
		if !strings.Contains(changed, want) {
			t.Fatalf("upgrade commit missing %s:\n%s", want, changed)
		}
	}
	if strings.Contains(changed, ".harness/backups") {
		t.Fatalf("upgrade commit must not include backups:\n%s", changed)
	}
	// 新提交须真实通过 harness check --commits <range> commit.01 commit.03
	if rc := r25RunWithPath(t, bin25, binDir, dir, "", "check", "--commits", beforeHead+"..HEAD", "commit.01", "commit.03"); rc.Code != 0 {
		t.Fatalf("upgrade commit should pass commit rules: code=%d out=%s err=%s", rc.Code, rc.Stdout, rc.Stderr)
	}
}

func TestRelease25_AC_091_1_E1(t *testing.T) {
	bin25, binDir := r25BuildHarnessInPath(t, "0.25.0")
	spec := upgradeFixtureSpec{Name: "commit-err", Agents: []string{"claudecode"}, CIVersion: "0.24.0", LockVersion: 3}
	dir, _ := materializeUpgradeFixture(t, bin25, spec)
	r24GitOut(t, dir, "config", "commit.gpgsign", "false")
	beforeHead := r24GitOut(t, dir, "rev-parse", "HEAD")
	ciBefore := readFile(t, dir, r23CI)

	// 1) 工作区存在无关未提交改动时拒绝创建提交并保持历史与文件不变
	writeFile(t, dir, "unrelated.txt", "dirty\n")
	if r := r25RunWithPath(t, bin25, binDir, dir, "", "upgrade", "--commit", "--allow-dirty"); r.Code == 0 || !strings.Contains(r.Stderr, "未提交改动") {
		t.Fatalf("dirty worktree must reject --commit with reason: code=%d err=%s", r.Code, r.Stderr)
	}
	if got := r24GitOut(t, dir, "rev-parse", "HEAD"); got != beforeHead {
		t.Fatalf("commit history must remain unchanged on dirty worktree")
	}
	if readFile(t, dir, r23CI) != ciBefore {
		t.Fatalf("dirty worktree rejection must not modify managed files")
	}
	os.Remove(r23Path(dir, "unrelated.txt"))

	// 2) 提交钩子（pre-commit）失败时自动回滚并保持提交历史、暂存区与原文件不变
	hookAbs := filepath.Join(dir, ".git", "hooks", "pre-commit")
	if err := os.WriteFile(hookAbs, []byte("#!/bin/sh\necho forced pre-commit failure >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	rHook := r25RunWithPath(t, bin25, binDir, dir, "", "upgrade", "--commit")
	if rHook.Code == 0 || !strings.Contains(rHook.Stderr, "forced pre-commit failure") {
		t.Fatalf("failing pre-commit hook must fail --commit with hook output: code=%d err=%s", rHook.Code, rHook.Stderr)
	}
	if got := r24GitOut(t, dir, "rev-parse", "HEAD"); got != beforeHead {
		t.Fatalf("commit history must remain unchanged when hook fails")
	}
	if readFile(t, dir, r23CI) != ciBefore {
		t.Fatalf("failed --commit must roll back workspace files")
	}
	if mf := r23ReadManifest(t, dir); mf.HarnessVersion != "0.24.0" {
		t.Fatalf("failed --commit must roll back manifest version to 0.24.0, got %q", mf.HarnessVersion)
	}
	if st := r24GitOut(t, dir, "status", "--porcelain", "--untracked-files=no"); st != "" {
		t.Fatalf("failed --commit must leave tracked worktree and index clean, got:\n%s", st)
	}
	if staged := r24GitOut(t, dir, "diff", "--cached", "--name-only"); staged != "" {
		t.Fatalf("failed --commit must unstage all paths, got:\n%s", staged)
	}
}

func TestRelease25_AC_091_1_B1(t *testing.T) {
	bin25, binDir := r25BuildHarnessInPath(t, "0.25.0")
	dir := r24InitRepo(t, "0.25.0", "claudecode")
	r24GitOut(t, dir, "config", "commit.gpgsign", "false")
	if r := r25RunWithPath(t, bin25, binDir, dir, "", "upgrade", "--ci-version", "0.25.0"); r.Code != 0 {
		t.Fatalf("baseline upgrade to 0.25.0 failed: code=%d out=%s err=%s", r.Code, r.Stdout, r.Stderr)
	}
	r23CommitAll(t, dir, "aligned-0.25.0")
	beforeHead := r24GitOut(t, dir, "rev-parse", "HEAD")

	// 本机版本与项目版本一致时，SessionStart 与 doctor 均不输出冗余升级提示
	ssIn, _ := json.Marshal(map[string]any{"session_id": "r25-same", "cwd": dir})
	rSS := r25RunWithPath(t, bin25, binDir, dir, string(ssIn), "gate", "claudecode", "SessionStart")
	if rSS.Code != 0 || strings.Contains(rSS.Stdout, "harness upgrade --dry-run") {
		t.Fatalf("B == P SessionStart must not emit redundant upgrade hint: code=%d out=%s", rSS.Code, rSS.Stdout)
	}
	rDoc := r25RunWithPath(t, bin25, binDir, dir, "", "doctor", "--json")
	if rDoc.Code != 0 || strings.Contains(rDoc.Stdout, `"harness.version"`) {
		t.Fatalf("B == P doctor must not emit redundant harness.version item: code=%d out=%s", rDoc.Code, rDoc.Stdout)
	}
	// 仓库无变更时 --commit 不创建空提交
	rUp := r25RunWithPath(t, bin25, binDir, dir, "", "upgrade", "--commit", "--json")
	var out struct {
		Applied    bool   `json:"applied"`
		CommitHash string `json:"commitHash"`
	}
	if err := json.Unmarshal([]byte(rUp.Stdout), &out); err != nil {
		t.Fatalf("parse noop upgrade json: %v\n%s", err, rUp.Stdout)
	}
	if rUp.Code != 0 || out.Applied || out.CommitHash != "" {
		t.Fatalf("noop --commit should exit 0 with applied=false and empty commitHash: code=%d out=%+v err=%s", rUp.Code, out, rUp.Stderr)
	}
	if got := r24GitOut(t, dir, "rev-parse", "HEAD"); got != beforeHead {
		t.Fatalf("noop --commit must not create empty commit")
	}
}

// ---- AC-091-2: 历史版本升级回归夹具集与双模式隔离 ----

func TestRelease25_AC_091_2_N1(t *testing.T) {
	bin25, _ := r25BuildHarnessInPath(t, "0.25.0")
	fixtures := loadUpgradeFixtures(t)
	for _, spec := range fixtures {
		if err := runUpgradeFixtureRegression(t, bin25, spec, "0.25.0", nil); err != nil {
			t.Fatalf("golden fixture %s failed: %v", spec.Name, err)
		}
	}
}

func TestRelease25_AC_091_2_E1(t *testing.T) {
	bin25, _ := r25BuildHarnessInPath(t, "0.25.0")
	var legacy upgradeFixtureSpec
	for _, spec := range loadUpgradeFixtures(t) {
		if spec.Name == "legacy-no-manifest-v2" {
			legacy = spec
			break
		}
	}
	if legacy.Name == "" {
		t.Fatal("missing legacy-no-manifest-v2 fixture")
	}
	// 1) 故意破坏导致意外失效批准单位 -> 失败并报告夹具名称
	errStale := runUpgradeFixtureRegression(t, bin25, legacy, "0.25.0", func(dir string) {
		raw := readFile(t, dir, "docs/PRD.md")
		writeFile(t, dir, "docs/PRD.md", strings.Replace(raw, "提供基础探针。", "提供基础探针（已篡改）。", 1))
	})
	if errStale == nil || !strings.Contains(errStale.Error(), legacy.Name) || !strings.Contains(errStale.Error(), "失效") {
		t.Fatalf("expected stale approval failure naming %s, got: %v", legacy.Name, errStale)
	}
	// 2) 故意破坏导致 cfg.02 违规 -> 失败并报告夹具名称
	errCfg := runUpgradeFixtureRegression(t, bin25, legacy, "0.25.0", func(dir string) {
		raw := readFile(t, dir, ".claude/settings.json")
		writeFile(t, dir, ".claude/settings.json", strings.Replace(raw, "harness gate claudecode Stop", "true", 1))
	})
	if errCfg == nil || !strings.Contains(errCfg.Error(), legacy.Name) || !strings.Contains(errCfg.Error(), "cfg.02") {
		t.Fatalf("expected cfg.02 failure naming %s, got: %v", legacy.Name, errCfg)
	}
}

func TestRelease25_AC_091_2_B1(t *testing.T) {
	bin25, _ := r25BuildHarnessInPath(t, "0.25.0")
	var stdSpec, prodSpec upgradeFixtureSpec
	for _, spec := range loadUpgradeFixtures(t) {
		if spec.Mode == "product" && prodSpec.Name == "" {
			prodSpec = spec
		} else if spec.Mode != "product" && stdSpec.Name == "" {
			stdSpec = spec
		}
	}
	if stdSpec.Name == "" || prodSpec.Name == "" {
		t.Fatalf("golden fixtures must cover both standard (%q) and product (%q) modes", stdSpec.Name, prodSpec.Name)
	}
	for _, spec := range []upgradeFixtureSpec{stdSpec, prodSpec} {
		if err := runUpgradeFixtureRegression(t, bin25, spec, "0.25.0", func(dir string) {
			if spec.Mode == "product" {
				if _, err := os.Stat(r23Path(dir, "docs/architecture")); !os.IsNotExist(err) {
					t.Fatalf("product fixture %s should not contain docs/architecture", spec.Name)
				}
			}
		}); err != nil {
			t.Fatalf("mode isolation check failed for %s: %v", spec.Name, err)
		}
	}
}
