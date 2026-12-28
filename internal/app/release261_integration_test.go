package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/gate"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// 同一仓库经真实钩子提交后，从该版本重新检出两个语言作业和汇总作业。
func TestRelease261Workflow(t *testing.T) {
	t.Setenv("PATH", filepath.Dir(harnessBin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir, yaml := transportRepo(t, "github", true)
	git(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	writeFile(t, dir, ".git/info/exclude", ".venv/\nout/nested/\n")
	const tasks = "docs/tasks.md"
	const progress = "docs/progress.md"
	const core = "internal/core/core.go"
	for _, h := range []string{"pre-commit", "commit-msg"} {
		if !strings.Contains(readFile(t, dir, ".git/hooks/"+h), "harness check") {
			t.Fatal(h)
		}
	}
	r22Stub(t, dir, ".venv/bin/pytest", r22PyStub("1", ""))
	validate := func() {
		t.Helper()
		for _, k := range []string{"integration", "lint", "unit"} {
			r23MustRun(t, dir, "check", k)
		}
		wantPass(t, checkJSON(t, dir))
	}
	validate()
	writeFile(t, dir, tasks, fixtureTasks+task("T-002", "Todo", "AC-001-1", "MOD-01", core, "T-001", ""))
	mustApprove(t, dir, "docs/architecture/overview.md", "docs/architecture/modules/MOD-01-core.md")
	before := readFile(t, dir, lock.File)
	wait := bashTool("harness wait-approve --json --timeout=20s")
	wantAllow(t, hook(t, dir, "PreToolUse", wait))
	if _, busy := gate.Running(dir); busy {
		t.Fatal("wait registered a command snapshot")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, harnessBin, "wait-approve", "--json", "--timeout=20s")
	var output bytes.Buffer
	cmd.Dir, cmd.Stdout = dir, &output
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case e := <-done:
		t.Fatal("premature wake", e, output.String())
	case <-time.After(200 * time.Millisecond):
	}
	if readFile(t, dir, lock.File) != before {
		t.Fatal("reader mutated approval")
	}
	mustApprove(t, dir, tasks)
	var result app.WaitApproveReport
	if e := <-done; e != nil || json.Unmarshal(output.Bytes(), &result) != nil || !result.Completed || !slices.Equal(result.Ready, []string{"T-002"}) {
		t.Fatal(output.String(), e)
	}
	wantAllow(t, hook(t, dir, "PostToolUse", wait))
	texts, e := lock.ReadTexts(filepath.Join(dir, lock.TextStoreFile))
	if e != nil || !strings.Contains(texts["T-002"], "T-001") {
		t.Fatal(texts["T-002"], e)
	}
	git(t, dir, "add", tasks, lock.File, lock.TextStoreFile)
	git(t, dir, "commit", "-m", "plan\n\nChange: CHG-001")
	editFile(t, dir, tasks, "Status: Todo", "Status: InProgress")
	body := strings.Replace(readFile(t, dir, core), "// harness:IF-001", "// Ping returns the current health status.\n//\n// harness:IF-001", 1)
	wantAllow(t, hook(t, dir, "PreToolUse", writeTool(dir, core, body)))
	writeFile(t, dir, core, body)
	checkEvidenceBlocked(t, dir, customOutput)
	validate()
	writeFile(t, dir, progress, readFile(t, dir, progress)+"\n### 2026-12-01 T-002\n- 结论：通过。\n- 遗留：无。\n")
	editFile(t, dir, tasks, "Status: InProgress", "Status: Done")
	git(t, dir, "add", tasks, progress, core)
	git(t, dir, "commit", "-m", "finish\n\nTask: T-002")
	wantPass(t, checkJSON(t, dir, "commits", "HEAD~2..HEAD"))
	t.Setenv("HARNESS_SHARD_ID", "workflow")
	parts := transportJobs(t, dir, "github", yaml)
	merged := restoreShards(t, dir, parts)
	r23MustRun(t, merged, "check", "collect")
	if git(t, dir, "rev-parse", "HEAD") != git(t, merged, "rev-parse", "HEAD") {
		t.Fatal("different release input")
	}
	for _, name := range []string{"go", "python"} {
		p := workspace.IntegrationPath(name)
		var local, ci workspace.IntegrationRun
		if json.Unmarshal([]byte(readFile(t, dir, p)), &local) != nil || json.Unmarshal([]byte(readFile(t, merged, p)), &ci) != nil || local.RunID == ci.RunID || local.IntegrationInputs != ci.IntegrationInputs {
			t.Fatal(name)
		}
	}
	wantPass(t, checkJSON(t, merged))
	writeFile(t, merged, customOutput, "truncated")
	checkEvidenceBlocked(t, merged, customOutput)
}

// 包装命令显式声明脚本依赖时，先验证旧结果被拒绝，再验证复跑的真实退出码。
func TestRelease261DeclaredScripts_AC_097_1_E2(t *testing.T) {
	t.Parallel()
	for _, cmd := range []string{"sh -c 'sh run.sh'", `env sh "$SCRIPT"`} {
		t.Run(cmd, func(t *testing.T) {
			t.Parallel()
			env := []string{"SCRIPT=run.sh"}
			dir := reportProject(t, goJSONCommand)
			cfg, e := json.Marshal(map[string]any{"languages": []string{"go"}, "integrationInputs": map[string][]string{"go": {"run.sh"}}, "tools": map[string]any{"go": map[string]string{"test": cmd + " && " + goJSONCommand}}})
			if e != nil {
				t.Fatal(e)
			}
			writeFile(t, dir, "harness.json", string(cfg))
			writeFile(t, dir, "run.sh", "exit 0\n")
			r23MustRunEnv(t, dir, env, "check", "integration")
			wantPass(t, checkJSONEnv(t, dir, env, "test.02"))
			writeFile(t, dir, "run.sh", "exit 7\n")
			wantViolation(t, checkJSONEnv(t, dir, env, "test.02"), "test.02", "测试输入或命令已变化")
			r := runHarnessEnv(t, dir, env, "check", "integration")
			if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "退出码 7") {
				t.Fatal(r)
			}
		})
	}
}
