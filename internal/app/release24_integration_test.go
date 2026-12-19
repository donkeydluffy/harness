package app_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/lock"
)

type r24Action struct {
	Path          string   `json:"path"`
	Action        string   `json:"action"`
	SidecarPath   string   `json:"sidecarPath"`
	ConflictLines []string `json:"conflictLines"`
	MergeSummary  string   `json:"mergeSummary"`
}

type r24UpgradeOut struct {
	Applied   bool        `json:"applied"`
	Conflicts []string    `json:"conflicts"`
	Actions   []r24Action `json:"actions"`
}

func r24GitOut(t *testing.T, dir string, args ...string) string {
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

func r24InitRepo(t *testing.T, ver, agents string) string {
	t.Helper()
	dir := t.TempDir()
	r24GitOut(t, dir, "init", "-q", "-b", "main")
	r23MustRun(t, dir, "init", "--lang", "go", "--agent", agents, "--ci-version", ver)
	r23CommitAll(t, dir, "init-"+ver)
	return dir
}

func r24ParseOut(t *testing.T, stdout string) r24UpgradeOut {
	t.Helper()
	var out r24UpgradeOut
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("parse upgrade json: %v\n%s", err, stdout)
	}
	return out
}

func r24FindAction(t *testing.T, actions []r24Action, path string) r24Action {
	t.Helper()
	for _, a := range actions {
		if a.Path == path {
			return a
		}
	}
	t.Fatalf("actions missing %s: %+v", path, actions)
	return r24Action{}
}

// ---- AC-090-1: 代理 Hook 键控 JSON 合并与切片语义校验 ----

func TestRelease24_AC_090_1_N1(t *testing.T) {
	dir := r24InitRepo(t, "0.23.0", "claudecode,codex,agy")
	ccRel, codexRel, agyRel := ".claude/settings.json", ".codex/hooks.json", ".agents/hooks.json"
	writeFile(t, dir, ccRel, `{
  "permissions": {"allow": ["Bash(go test:*)"]},
  "env": {"TEAM_MODE": "strict"},
  "model": "claude-sonnet",
  "hooks": {
    "PreToolUse": [
      {"matcher": "Write", "hooks": [{"type": "command", "command": "echo user-before"}]},
      {"matcher": "OldMatcher", "hooks": [{"type": "command", "command": "exec harness gate claudecode PreToolUse"}]},
      {"matcher": "Read", "hooks": [{"type": "command", "command": "echo user-after"}]}
    ]
  }
}`)
	writeFile(t, dir, codexRel, `{
  "env": {"CODEX_USER": "1"},
  "hooks": {
    "PreToolUse": [
      {"matcher": "Bash", "hooks": [{"type": "command", "command": "echo codex-user-hook"}]}
    ]
  }
}`)
	writeFile(t, dir, agyRel, `{
  "custom-plugin": {"Stop": [{"type": "command", "command": "echo keep-agy-plugin"}]},
  "harness": {
    "SessionStart": [{"type": "command", "command": "echo user-start"}]
  }
}`)
	r23CommitAll(t, dir, "user-custom-hooks")

	r23MustRun(t, dir, "upgrade", "--ci-version", "0.24.0")
	ccAfter := readFile(t, dir, ccRel)
	if !strings.Contains(ccAfter, `"permissions"`) || !strings.Contains(ccAfter, `"TEAM_MODE"`) || !strings.Contains(ccAfter, `"claude-sonnet"`) {
		t.Fatalf("user top-level fields must be preserved:\n%s", ccAfter)
	}
	if i1, i2, i3 := strings.Index(ccAfter, "echo user-before"), strings.Index(ccAfter, "harness gate claudecode PreToolUse"), strings.Index(ccAfter, "echo user-after"); !(i1 >= 0 && i1 < i2 && i2 < i3) {
		t.Fatalf("user hooks relative order must be preserved:\n%s", ccAfter)
	}
	codexAfter := readFile(t, dir, codexRel)
	if !strings.Contains(codexAfter, `"CODEX_USER"`) || !strings.Contains(codexAfter, "echo codex-user-hook") || !strings.Contains(codexAfter, "harness gate codex PreToolUse") {
		t.Fatalf("codex user config and custom hook must be preserved:\n%s", codexAfter)
	}
	agyAfter := readFile(t, dir, agyRel)
	if !strings.Contains(agyAfter, `"custom-plugin"`) || !strings.Contains(agyAfter, "echo user-start") || !strings.Contains(agyAfter, "harness gate agy SessionStart") {
		t.Fatalf("agy custom named hook and user hook must be preserved:\n%s", agyAfter)
	}
	mf := r23ReadManifest(t, dir)
	if mf.Managed[ccRel].Tier != "merged" || len(mf.Managed[ccRel].OwnedHooks) != 5 ||
		mf.Managed[codexRel].Tier != "merged" || len(mf.Managed[codexRel].OwnedHooks) != 4 ||
		mf.Managed[agyRel].Tier != "merged" || len(mf.Managed[agyRel].OwnedHooks) != 4 {
		t.Fatalf("manifest should record merged tier and exact ownedHooks counts: %+v", mf.Managed)
	}
	wantPass(t, checkJSON(t, dir, "cfg.02"))
	if rDoc := runHarness(t, dir, "doctor", "--json"); rDoc.Code != 0 {
		t.Fatalf("doctor should pass after merged hook upgrade: code=%d out=%s err=%s", rDoc.Code, rDoc.Stdout, rDoc.Stderr)
	}
	// 全部代理 hook 配置文件继续受 gate.protect 写保护
	gDir := gateDir(t, true, activeTasks)
	for _, rel := range []string{ccRel, codexRel, agyRel} {
		wantDeny(t, hook(t, gDir, "PreToolUse", writeTool(gDir, rel, "{}")), "gate.protect")
	}
}

func TestRelease24_AC_090_1_N2(t *testing.T) {
	dir := r24InitRepo(t, "0.23.0", "claudecode")
	ccRel := ".claude/settings.json"
	// 注入两条清单登记的旧废弃事件（纯 harness 与混合用户 hook），并移除 PostToolUseFailure 模拟新版新增事件
	writeFile(t, dir, ccRel, `{
  "hooks": {
    "SessionStart": [{"hooks": [{"type": "command", "command": "exec harness gate claudecode SessionStart"}]}],
    "PreToolUse": [{"matcher": "Read|Edit|Write|MultiEdit|NotebookEdit|Bash", "hooks": [{"type": "command", "command": "exec harness gate claudecode PreToolUse"}]}],
    "PostToolUse": [{"matcher": "Edit|Write|MultiEdit|NotebookEdit|Bash", "hooks": [{"type": "command", "command": "exec harness gate claudecode PostToolUse"}]}],
    "Stop": [{"hooks": [{"type": "command", "command": "exec harness gate claudecode Stop"}]}],
    "LegacyPure": [{"hooks": [{"type": "command", "command": "exec harness gate claudecode LegacyPure"}]}],
    "LegacyMixed": [{"hooks": [{"type": "command", "command": "echo keep-user-legacy"}, {"type": "command", "command": "exec harness gate claudecode LegacyMixed"}]}]
  }
}`)
	mfPath := r23Path(dir, lock.ManifestFile)
	mf := r23ReadManifest(t, dir)
	e := mf.Managed[ccRel]
	e.OwnedHooks = []string{"claudecode:SessionStart", "claudecode:PreToolUse", "claudecode:PostToolUse", "claudecode:Stop", "claudecode:LegacyPure", "claudecode:LegacyMixed"}
	mf.Managed[ccRel] = e
	if err := mf.WriteManifest(mfPath); err != nil {
		t.Fatal(err)
	}
	r23CommitAll(t, dir, "prep-legacy-hooks")

	r23MustRun(t, dir, "upgrade", "--ci-version", "0.24.0")
	after := readFile(t, dir, ccRel)
	if strings.Contains(after, "LegacyPure") || strings.Contains(after, "gate claudecode LegacyMixed") {
		t.Fatalf("deprecated harness hooks should be pruned:\n%s", after)
	}
	if !strings.Contains(after, "echo keep-user-legacy") || !strings.Contains(after, "PostToolUseFailure") {
		t.Fatalf("user hook in legacy event should remain and new PostToolUseFailure should be inserted:\n%s", after)
	}
	ownedAfter := r23ReadManifest(t, dir).Managed[ccRel].OwnedHooks
	if slices.Contains(ownedAfter, "claudecode:LegacyPure") || slices.Contains(ownedAfter, "claudecode:LegacyMixed") || !slices.Contains(ownedAfter, "claudecode:PostToolUseFailure") {
		t.Fatalf("manifest ownedHooks should prune legacy keys and record PostToolUseFailure: %v", ownedAfter)
	}
	wantPass(t, checkJSON(t, dir, "cfg.02"))
}

func TestRelease24_AC_090_1_E1(t *testing.T) {
	dir := r24InitRepo(t, "0.23.0", "claudecode,agy")
	ccRel, agyRel := ".claude/settings.json", ".agents/hooks.json"
	writeFile(t, dir, ccRel, strings.Replace(readFile(t, dir, ccRel), "harness gate claudecode Stop", "true", 1))
	writeFile(t, dir, agyRel, strings.Replace(readFile(t, dir, agyRel), "read_file", "only_read", 1))

	chk := checkJSON(t, dir, "cfg.02")
	if chk.code == 0 {
		t.Fatalf("cfg.02 must fail on weakened harness hooks")
	}
	wantViolation(t, chk, "cfg.02", ccRel, "Stop")
	wantViolation(t, chk, "cfg.02", agyRel, "PreToolUse")
}

func TestRelease24_AC_090_1_B1(t *testing.T) {
	dir := r24InitRepo(t, "0.23.0", "claudecode,agy")
	ccRel, agyRel := ".claude/settings.json", ".agents/hooks.json"
	// 场景 A：文件缺失；场景 B：文件为空对象 {}
	os.Remove(r23Path(dir, ccRel))
	writeFile(t, dir, agyRel, "{}\n")

	r23MustRun(t, dir, "upgrade", "--ci-version", "0.24.0", "--allow-dirty")
	for _, rel := range []string{ccRel, agyRel} {
		raw := readFile(t, dir, rel)
		if !strings.HasSuffix(raw, "\n") || !json.Valid([]byte(raw)) || !strings.Contains(raw, "\n  \"") {
			t.Fatalf("%s should be 2-space indented json ending with newline:\n%s", rel, raw)
		}
	}
	ccRaw := readFile(t, dir, ccRel)
	if i1, i2, i3, i4, i5 := strings.Index(ccRaw, `"PostToolUse":`), strings.Index(ccRaw, `"PostToolUseFailure":`), strings.Index(ccRaw, `"PreToolUse":`), strings.Index(ccRaw, `"SessionStart":`), strings.Index(ccRaw, `"Stop":`); !(i1 >= 0 && i1 < i2 && i2 < i3 && i3 < i4 && i4 < i5) {
		t.Fatalf("hook keys should be sorted deterministically:\n%s", ccRaw)
	}
	wantPass(t, checkJSON(t, dir, "cfg.02"))
	// 再次升级幂等，内容逐字节不变
	ccBefore, agyBefore := readFile(t, dir, ccRel), readFile(t, dir, agyRel)
	r23MustRun(t, dir, "upgrade", "--ci-version", "0.24.0", "--allow-dirty")
	if readFile(t, dir, ccRel) != ccBefore || readFile(t, dir, agyRel) != agyBefore {
		t.Fatalf("repeated hook merge should be byte-identical")
	}
}

// ---- AC-090-2: 托管冲突离线 Git 三方合并与安全回退 ----

func TestRelease24_AC_090_2_N1(t *testing.T) {
	dir := r24InitRepo(t, "0.23.0", "claudecode")
	baseCommit := r24GitOut(t, dir, "rev-parse", "HEAD")
	mf := r23ReadManifest(t, dir)
	mf.LastUpgradeCommit = baseCommit
	if err := mf.WriteManifest(r23Path(dir, lock.ManifestFile)); err != nil {
		t.Fatal(err)
	}
	// 在托管 CI 文件尾部新增用户注释（与上游 0.23.0 -> 0.24.0 变更区域不重叠）
	ciBefore := readFile(t, dir, r23CI)
	writeFile(t, dir, r23CI, ciBefore+"\n# team custom CI footer\n")
	r23CommitAll(t, dir, "user-tail-comment")

	r := r23MustRun(t, dir, "upgrade", "--conflict=merge", "--json", "--ci-version", "0.24.0")
	out := r24ParseOut(t, r.Stdout)
	if !out.Applied {
		t.Fatalf("expected upgrade applied=true: %+v", out)
	}
	act := r24FindAction(t, out.Actions, r23CI)
	if act.Action != "merge" || act.MergeSummary == "" {
		t.Fatalf("expected CI action=merge with summary, got %+v", act)
	}
	ciAfter := readFile(t, dir, r23CI)
	if !strings.Contains(ciAfter, "v0.24.0") || !strings.Contains(ciAfter, "# team custom CI footer") {
		t.Fatalf("3-way merged CI should retain both upstream v0.24.0 and user footer:\n%s", ciAfter)
	}
}

func TestRelease24_AC_090_2_E1(t *testing.T) {
	dir := r24InitRepo(t, "0.23.0", "claudecode")
	baseCommit := r24GitOut(t, dir, "rev-parse", "HEAD")
	mf := r23ReadManifest(t, dir)
	mf.LastUpgradeCommit = baseCommit
	if err := mf.WriteManifest(r23Path(dir, lock.ManifestFile)); err != nil {
		t.Fatal(err)
	}
	// 与上游修改同一行区段制造行级重叠冲突
	edited := strings.ReplaceAll(readFile(t, dir, r23CI), "0.23.0", "0.99.9-local")
	writeFile(t, dir, r23CI, edited)
	r23CommitAll(t, dir, "overlapping-edit")

	r := runHarness(t, dir, "upgrade", "--conflict=merge", "--json", "--ci-version", "0.24.0")
	if r.Code != 1 {
		t.Fatalf("overlapping conflict should exit 1, got code=%d out=%s err=%s", r.Code, r.Stdout, r.Stderr)
	}
	out := r24ParseOut(t, r.Stdout)
	act := r24FindAction(t, out.Actions, r23CI)
	if act.Action != "conflict" || len(act.ConflictLines) == 0 || act.SidecarPath != r23CI+".harness-new" {
		t.Fatalf("expected conflict with conflictLines & sidecarPath, got %+v", act)
	}
	// 原文件必须毫发无损，绝不写入冲突标记
	gotCI := readFile(t, dir, r23CI)
	if gotCI != edited || strings.Contains(gotCI, "<<<<<<<") {
		t.Fatalf("conflicted file must remain unmodified without conflict markers:\n%s", gotCI)
	}
	sidecar := readFile(t, dir, r23CI+".harness-new")
	if !strings.Contains(sidecar, "v0.24.0") {
		t.Fatalf("sidecar should hold v0.24.0 template:\n%s", sidecar)
	}
}

func TestRelease24_AC_090_2_B1(t *testing.T) {
	// 1) 真实浅克隆仓库缺少 lastUpgradeCommit 基线对象：安全回退旁路模式，不报内部异常（退出码 1 而非 2）
	origin := r24InitRepo(t, "0.23.0", "claudecode")
	oldCommit := r24GitOut(t, origin, "rev-parse", "HEAD")
	mf := r23ReadManifest(t, origin)
	mf.LastUpgradeCommit = oldCommit
	if err := mf.WriteManifest(r23Path(origin, lock.ManifestFile)); err != nil {
		t.Fatal(err)
	}
	edited := readFile(t, origin, r23CI) + "\n# shallow user note\n"
	writeFile(t, origin, r23CI, edited)
	r23CommitAll(t, origin, "commit-2")

	shallow := filepath.Join(t.TempDir(), "shallow")
	originURL := filepath.ToSlash(origin)
	if !strings.HasPrefix(originURL, "/") {
		originURL = "/" + originURL
	}
	r24GitOut(t, t.TempDir(), "clone", "--depth", "1", "file://"+originURL, shallow)
	if cnt := r24GitOut(t, shallow, "rev-list", "--count", "HEAD"); cnt != "1" {
		t.Fatalf("expected shallow clone depth 1, got %s", cnt)
	}
	rShallow := runHarness(t, shallow, "upgrade", "--conflict=merge", "--json", "--ci-version", "0.24.0")
	if rShallow.Code != 1 {
		t.Fatalf("shallow clone missing baseline should fall back to sidecar with exit 1 (not internal error 2): code=%d out=%s err=%s", rShallow.Code, rShallow.Stdout, rShallow.Stderr)
	}
	outShallow := r24ParseOut(t, rShallow.Stdout)
	if act := r24FindAction(t, outShallow.Actions, r23CI); act.Action != "conflict" || act.SidecarPath != r23CI+".harness-new" {
		t.Fatalf("shallow clone expected conflict sidecar fallback, got %+v", act)
	}
	if readFile(t, shallow, r23CI) != edited {
		t.Fatalf("shallow clone fallback must not overwrite original file")
	}
	if _, err := os.Stat(r23Path(shallow, r23CI+".harness-new")); err != nil {
		t.Fatalf("shallow clone fallback should write .harness-new sidecar: %v", err)
	}

	// 2) 显式 --conflict=sidecar 在具备完整历史的仓库也跳过三方合并，直接回退旁路模式
	rSide := runHarness(t, origin, "upgrade", "--conflict=sidecar", "--json", "--ci-version", "0.24.0")
	if rSide.Code != 1 {
		t.Fatalf("--conflict=sidecar should return exit 1: code=%d out=%s err=%s", rSide.Code, rSide.Stdout, rSide.Stderr)
	}
	outSide := r24ParseOut(t, rSide.Stdout)
	if act := r24FindAction(t, outSide.Actions, r23CI); act.Action != "conflict" || act.SidecarPath != r23CI+".harness-new" {
		t.Fatalf("sidecar strategy expected conflict, got %+v", act)
	}
	if readFile(t, origin, r23CI) != edited {
		t.Fatalf("--conflict=sidecar must not modify original file")
	}
	if _, err := os.Stat(r23Path(origin, r23CI+".harness-new")); err != nil {
		t.Fatalf("--conflict=sidecar should write .harness-new sidecar: %v", err)
	}
}
