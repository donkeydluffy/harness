package app_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 独立项目先验证旧证据的升级与失效，再用同一脚本走两个平台的分片作业。
func TestRelease263Workflow(t *testing.T) {
	t.Parallel()
	var sample map[string]string
	if e := json.Unmarshal([]byte(readFile(t, repoRoot, "internal/app/testdata/evidence263/2f47571-stdin.json")), &sample); e != nil {
		t.Fatal(e)
	}
	d := historicalProject(t, sample)
	for p, b := range sample {
		if strings.HasPrefix(p, ".harness/reports/") {
			writeFile(t, d, p, b)
		}
	}
	checkEvidenceBlocked(t, d, "输入或命令已变化")
	old := readFile(t, d, ".harness/reports/integration-go.json")
	rerunEvidence(t, d)
	writeFile(t, d, "run.sh", "exit 7")
	checkEvidenceBlocked(t, d, "输入或命令已变化")
	if r := runHarness(t, d, "check", "integration"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "退出码 7") {
		t.Fatal(r)
	}
	writeFile(t, d, "run.sh", "exit 0")
	rerunEvidence(t, d)
	if old == readFile(t, d, ".harness/reports/integration-go.json") {
		t.Fatal("expected a new run")
	}
	wantPass(t, checkJSON(t, d))
	r23CommitAll(t, d, "evidence")
	wantDeny(t, hook(t, d, "PreToolUse", editTool(d, "internal/core/core.go", "package core", "package core // edit")), "gate.write")
	ev := latestDenial(t, d)
	if len(ev.Denials) != 1 || ev.Denials[0].Cause != "no_task" || ev.Denials[0].Target != "internal/core/core.go" {
		t.Fatal(ev)
	}
	for _, ci := range []string{"github", "gitlab"} {
		t.Run(ci, func(t *testing.T) {
			t.Parallel()
			repo, yaml := transportProject(t, ci, true, true)
			writeFile(t, repo, "run.sh", readFile(t, d, "run.sh"))
			editFile(t, repo, "harness.json", "mkdir -p out/nested/deep", "env sh -s < run.sh; mkdir -p out/nested/deep")
			addCHG(t, repo, "| CHG-002 | 2026-12-25 | 修改 | harness.json | 脚本入口 |")
			r23MustRun(t, repo, "lock")
			r23CommitAll(t, repo, "script")
			parts := transportJobsEnv(t, repo, ci, yaml, "release263")
			stale := restoreShardsNoEnv(t, repo, parts)
			staleEnv := []string{"HARNESS_SHARD_ID=release263", "HARNESS_SHARD_ROOT=" + stale}
			writeFile(t, stale, "run.sh", "exit 7")
			if r := runHarnessEnv(t, stale, staleEnv, "check", "collect"); r.Code == 0 || exists(stale, deepPyOutput) || exists(stale, customOutput) {
				t.Fatal(r)
			}
			writeFile(t, stale, "run.sh", "exit 0")
			external := t.TempDir()
			writeFile(t, external, "nested/results.jsonl", "original")
			if e := os.Symlink(external, filepath.Join(stale, "out")); e != nil {
				t.Fatal(e)
			}
			if r := runHarnessEnv(t, stale, staleEnv, "check", "collect"); r.Code == 0 || readFile(t, external, "nested/results.jsonl") != "original" || exists(stale, ".harness/reports/integration-go.json") {
				t.Fatal(r)
			}
			clean := restoreShardsNoEnv(t, repo, parts)
			cleanEnv := []string{"HARNESS_SHARD_ID=release263", "HARNESS_SHARD_ROOT=" + clean}
			r23MustRunEnv(t, clean, cleanEnv, "check", "collect", "--json")
			r23MustRunEnv(t, clean, cleanEnv, "check", "smoke")
			wantPass(t, checkJSONEnv(t, clean, cleanEnv))
		})
	}
}
