package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/scaffold"
)

func cliGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "core.hooksPath=/dev/null"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestUpgradeCmd_ArgsAndFlow(t *testing.T) {
	dir := t.TempDir()
	// 1. 非法参数返回 ExitInternal (2)
	for _, badArgs := range [][]string{
		{"--unknown"},
		{"--ci-version"},
		{"--conflict"},
		{"--conflict=invalid"},
		{"extra-arg"},
	} {
		var out, errBuf bytes.Buffer
		if code := upgradeCmd(dir, badArgs, &out, &errBuf); code != ExitInternal {
			t.Fatalf("args %v expected ExitInternal, got %d stderr=%s", badArgs, code, errBuf.String())
		}
	}

	// 2. 初始化干净仓库并运行 --dry-run --diff --json
	cliGit(t, dir, "init", "-q", "-b", "main")
	if _, err := app.Init(dir, scaffold.InitOptions{Languages: []string{"go"}, Agents: []string{"claudecode"}, CI: "github", CIVersion: "0.22.0"}); err != nil {
		t.Fatal(err)
	}
	cliGit(t, dir, "add", "-A")
	cliGit(t, dir, "commit", "-q", "-m", "init")

	var out, errBuf bytes.Buffer
	code := upgradeCmd(dir, []string{"--dry-run", "--diff", "--json", "--ci-version", "0.23.0"}, &out, &errBuf)
	if code != ExitOK {
		t.Fatalf("dry-run json failed: code=%d stderr=%s", code, errBuf.String())
	}
	var plan app.UpgradeResult
	if err := json.Unmarshal(out.Bytes(), &plan); err != nil {
		t.Fatalf("invalid json output: %v\n%s", err, out.String())
	}
	if !plan.DryRun || plan.ToVersion != "0.23.0" {
		t.Fatalf("unexpected plan json: %+v", plan)
	}

	// 3. 脏工作区返回 ExitViolated (1)
	os.WriteFile(filepath.Join(dir, "dirty.txt"), []byte("x\n"), 0o644)
	out.Reset()
	errBuf.Reset()
	if code := upgradeCmd(dir, []string{"--ci-version", "0.23.0"}, &out, &errBuf); code != ExitViolated || !strings.Contains(errBuf.String(), "--allow-dirty") {
		t.Fatalf("dirty worktree expected ExitViolated, got %d stderr=%s", code, errBuf.String())
	}
	os.Remove(filepath.Join(dir, "dirty.txt"))

	// 4. 正常升级 + 冲突 ExitViolated + --force-managed + --rollback
	out.Reset()
	errBuf.Reset()
	if code := upgradeCmd(dir, []string{"--ci-version", "0.23.0", "--yes"}, &out, &errBuf); code != ExitOK || !strings.Contains(out.String(), "升级完成") {
		t.Fatalf("upgrade failed: code=%d stdout=%s stderr=%s", code, out.String(), errBuf.String())
	}

	skillAbs := filepath.Join(dir, ".claude/skills/plan/SKILL.md")
	os.WriteFile(skillAbs, []byte("local edit\n"), 0o644)
	out.Reset()
	errBuf.Reset()
	if code := upgradeCmd(dir, []string{"--ci-version", "0.24.0", "--allow-dirty", "--diff"}, &out, &errBuf); code != ExitViolated || !strings.Contains(out.String(), "[CONFLICT]") {
		t.Fatalf("conflict expected ExitViolated with [CONFLICT], got %d out=%s err=%s", code, out.String(), errBuf.String())
	}
	os.Remove(skillAbs + ".harness-new")

	out.Reset()
	errBuf.Reset()
	if code := upgradeCmd(dir, []string{"--ci-version", "0.24.0", "--allow-dirty", "--force-managed"}, &out, &errBuf); code != ExitOK {
		t.Fatalf("force-managed upgrade failed: code=%d err=%s", code, errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := upgradeCmd(dir, []string{"--rollback", "--json"}, &out, &errBuf); code != ExitOK || !strings.Contains(out.String(), `"rolledBack": true`) {
		t.Fatalf("rollback json failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}
	if b, _ := os.ReadFile(skillAbs); string(b) != "local edit\n" {
		t.Fatalf("rollback should restore skill content, got %q", b)
	}

	// 5. --conflict=sidecar 合法参数与冲突渲染
	out.Reset()
	errBuf.Reset()
	if code := upgradeCmd(dir, []string{"--ci-version", "0.24.0", "--allow-dirty", "--conflict=sidecar"}, &out, &errBuf); code != ExitViolated || !strings.Contains(out.String(), "merge=0") {
		t.Fatalf("sidecar conflict expected ExitViolated with merge=0 summary, got %d out=%s err=%s", code, out.String(), errBuf.String())
	}
	os.Remove(skillAbs + ".harness-new")

	// 6. --commit 参数在脏工作区被拒并返回 ExitViolated
	out.Reset()
	errBuf.Reset()
	if code := upgradeCmd(dir, []string{"--ci-version", "0.25.0", "--commit"}, &out, &errBuf); code != ExitViolated {
		t.Fatalf("dirty --commit expected ExitViolated, got %d err=%s", code, errBuf.String())
	}
}

// 固定版本样本与历史迁移测试只使用当前源码构建，登记仅对本包测试有效。
func init() {
	scaffold.VerifiedCIBuilds = "0.2.900:2,0.22.0:2,0.23.0:2,0.24.0:2,0.25.0:2"
}
