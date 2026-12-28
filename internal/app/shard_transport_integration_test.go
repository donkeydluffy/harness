package app_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const pyOutput = "out/nested/tests.xml"

func transportRepo(t *testing.T, ci string, multi bool) (string, string) {
	t.Helper()
	return transportProject(t, ci, multi, false)
}

func transportProject(t *testing.T, ci string, multi, recursive bool) (string, string) {
	t.Helper()
	dir := t.TempDir()
	r23Git(t, dir, "init", "-q", "-b", "main")
	langs := []string{"go"}
	tools := map[string]map[string]string{"go": {"test": "mkdir -p out/nested && go test -json ./... > " + customOutput}}
	if multi {
		langs = append(langs, "python")
		tools["python"] = map[string]string{"format": "true", "lint": "true", "test": "mkdir -p out/nested && " + strings.ReplaceAll(emitXML, removedReport, pyOutput)}
	}
	patterns := []string{"out/nested/*.jsonl", "out/nested/*.xml"}
	if recursive {
		patterns = []string{"out/**/*.jsonl", "out/**/*.xml"}
		tools["go"]["test"] = "mkdir -p out/nested/deep && go test -json ./... > out/results.jsonl && go test -json ./... > " + customOutput + " && go test -json ./... > " + deepGoOutput
		if multi {
			tools["python"]["test"] = "mkdir -p out/nested/deep && " + strings.Replace(emitXML, removedReport, deepPyOutput, 1)
		}
	}
	cfg, _ := json.Marshal(map[string]any{
		"languages": langs, "sourcePaths": []string{"internal/**"}, "start": "none: CI fixture",
		"testReports": patterns,
		"tools":       tools,
	})
	writeFile(t, dir, "harness.json", string(cfg))
	initOK(t, dir, "--ci", ci, "--lang", strings.Join(langs, ","), "--ci-version", "0.2.900")
	writeFile(t, dir, "go.mod", "module fixture\n\ngo 1.22\n")
	writeFile(t, dir, "internal/core/core.go", "package core\n\n// harness:IF-001\nfunc Ping() string { return \"ok\" }\n")
	writeFile(t, dir, "internal/core/core_integration_test.go", fixtureGoTests)
	if multi {
		writeFile(t, dir, "internal/core/test_job.py", "def test_job():\n    assert True\n")
	}
	for p, v := range map[string]string{"docs/PRD.md": fixtureStandardPRD, "docs/architecture/overview.md": fixtureArchOverview, "docs/architecture/modules/MOD-01-core.md": fixtureArchMod01, "docs/tasks.md": fixtureTasks, "docs/progress.md": "# 进度记录\n\n### 2026-12-01 T-001\n- 结论：Done。\n- 遗留：无。\n"} {
		writeFile(t, dir, p, v)
	}
	r23MustRun(t, dir, "snapshot")
	mustApprove(t, dir, "prd", "MOD-01", "IF-001", "T-001")
	r23CommitAll(t, dir, "base")
	wantPass(t, checkJSON(t, dir, "cfg.02"))
	r23MustRun(t, dir, "upgrade", "--ci-version", "0.23.0")
	wantPass(t, checkJSON(t, dir, "cfg.02"))
	r23CommitAll(t, dir, "upgrade")
	file := r23CI
	if ci == "gitlab" {
		file = ".gitlab-ci.yml"
	}
	return dir, readFile(t, dir, file)
}

func transportClone(t *testing.T, repo string) string {
	t.Helper()
	dir := t.TempDir()
	r23Git(t, dir, "clone", "-q", "--no-local", repo, ".")
	return dir
}

// 只解析生成器定义的命令行和目录字段，离线模拟两家服务不同的目录还原规则。
type shardZip struct {
	dest string
	data []byte
}

var transportCommands = regexp.MustCompile(`(?m)^\s*(?:run: |- )harness (check (?:unit|lint|integration|collect|smoke)(?: --lang [a-z]+)?|check)$`)

func jobCommands(t *testing.T, dir, body string) {
	t.Helper()
	t.Setenv("HARNESS_SHARD_ROOT", dir)
	jobCommandsEnv(t, dir, body, nil)
}

func jobCommandsEnv(t *testing.T, dir, body string, env []string) {
	t.Helper()
	var ran []string
	for _, m := range transportCommands.FindAllStringSubmatch(body, -1) {
		args := strings.Fields(m[1])
		r23MustRunEnv(t, dir, env, args...)
		ran = append(ran, args[1])
	}
	if strings.Join(ran, ",") != "integration,lint,unit" {
		t.Fatal(ran)
	}
}

func transportJobs(t *testing.T, repo, ci, yaml string) []shardZip {
	t.Helper()
	return transportJobsWith(t, repo, ci, yaml, "")
}

func transportJobsEnv(t *testing.T, repo, ci, yaml, shardID string) []shardZip {
	t.Helper()
	return transportJobsWith(t, repo, ci, yaml, shardID)
}

func transportJobsWith(t *testing.T, repo, ci, yaml, shardID string) []shardZip {
	t.Helper()
	if !strings.Contains(yaml, "HARNESS_SHARD_ID:") || !strings.Contains(yaml, "HARNESS_SHARD_ROOT:") {
		t.Fatal(yaml)
	}
	var archives []shardZip
	for _, name := range []string{"go", "python"} {
		dir := transportClone(t, repo)
		r22Stub(t, dir, ".venv/bin/pytest", r22PyStub("1", ""))
		other := "python"
		if name == "python" {
			other = "go"
		}
		old := ".harness/reports/integration-" + other + ".json"
		writeFile(t, dir, old, "stale")
		r23Git(t, dir, "add", "-f", old)
		prefix := "  " + name + ":"
		end := "\n  "
		if ci == "gitlab" {
			prefix = "harness-" + name + ":"
			end = "\n\n"
		}
		_, body, ok := strings.Cut(yaml, "\n"+prefix+"\n")
		if !ok {
			t.Fatal(prefix)
		}
		if ci == "github" {
			body = regexp.MustCompile(`(?m)^  [a-z]+:$`).Split(body, 2)[0]
		} else {
			body, _, _ = strings.Cut(body, end)
		}
		if shardID != "" {
			jobCommandsEnv(t, dir, body, []string{"HARNESS_SHARD_ID=" + shardID, "HARNESS_SHARD_ROOT=" + dir})
		} else {
			jobCommands(t, dir, body)
		}
		src := transportField(t, body, `(?m)^ +(?:path: |- )(\.harness/session/shards/[^ ]+/)$`)
		dest := src
		if ci == "github" {
			artifact := transportField(t, body, `(?m)^ +name: (harness-reports-\w+)$`)
			dest = transportField(t, yaml, `(?m)^ +path: (\.harness/session/shards/)$`) + artifact + "/"
			if !strings.Contains(body, "include-hidden-files: true") || !strings.Contains(yaml, "merge-multiple: false") {
				t.Fatal(body)
			}
		}
		if src != shardRoot+"harness-reports-"+name+"/" || exists(dir, src+old) {
			t.Fatal(src)
		}
		var buf bytes.Buffer
		w := zip.NewWriter(&buf)
		if e := w.AddFS(os.DirFS(filepath.Join(dir, src))); e != nil {
			t.Fatal(e)
		}
		if e := w.Close(); e != nil {
			t.Fatal(e)
		}
		archives = append(archives, shardZip{dest, buf.Bytes()})
	}
	return archives
}

func transportField(t *testing.T, body, pattern string) string {
	t.Helper()
	matches := regexp.MustCompile(pattern).FindAllStringSubmatch(body, -1)
	if len(matches) != 1 {
		t.Fatal(pattern, body)
	}
	return matches[0][1]
}

func restoreShards(t *testing.T, repo string, archives []shardZip) string {
	t.Helper()
	dir := restoreShardsNoEnv(t, repo, archives)
	t.Setenv("HARNESS_SHARD_ROOT", dir)
	return dir
}

func restoreShardsNoEnv(t *testing.T, repo string, archives []shardZip) string {
	t.Helper()
	dir := transportClone(t, repo)
	for _, a := range archives {
		z, e := zip.NewReader(bytes.NewReader(a.data), int64(len(a.data)))
		if e != nil {
			t.Fatal(e)
		}
		if e = os.CopyFS(filepath.Join(dir, a.dest), z); e != nil {
			t.Fatal(e)
		}
	}
	return dir
}

func TestTransport_AC_102_1_N1(t *testing.T) {
	t.Parallel()
	for _, ci := range []string{"github", "gitlab"} {
		t.Run(ci, func(t *testing.T) {
			t.Parallel()
			repo, yaml := transportRepo(t, ci, true)
			archives := transportJobsEnv(t, repo, ci, yaml, "job-1")
			var first []string
			for i := 0; i < 2; i++ {
				dir := restoreShardsNoEnv(t, repo, archives)
				env := []string{"HARNESS_SHARD_ID=job-1", "HARNESS_SHARD_ROOT=" + dir}
				var steps []string
				for _, m := range transportCommands.FindAllStringSubmatch(yaml, -1) {
					if strings.Contains(m[1], "--lang") {
						continue
					}
					steps = append(steps, m[1])
					r23MustRunEnv(t, dir, env, strings.Fields(m[1])...)
				}
				if strings.Join(steps, ",") != "check collect,check smoke,check" {
					t.Fatal(steps)
				}
				var files []string
				for _, base := range []string{"out", ".harness/reports"} {
					for _, p := range listFiles(t, filepath.Join(dir, base)) {
						rel := base + "/" + p
						files = append(files, rel+":"+readFile(t, dir, rel))
					}
				}
				if !exists(dir, customOutput) || !exists(dir, pyOutput) || len(files) != 8 || i > 0 && !slices.Equal(first, files) {
					t.Fatal(len(files))
				}
				first = files
				slices.Reverse(archives)
			}
		})
	}
}

func TestTransport_AC_102_1_E1(t *testing.T) {
	t.Parallel()
	for _, ci := range []string{"github", "gitlab"} {
		t.Run(ci, func(t *testing.T) {
			t.Parallel()
			repo, yaml := transportRepo(t, ci, true)
			archives := transportJobsEnv(t, repo, ci, yaml, "job-2")
			reject := func(dir, shardID, want string) {
				t.Helper()
				r := runHarnessEnv(t, dir, []string{"HARNESS_SHARD_ID=" + shardID, "HARNESS_SHARD_ROOT=" + dir}, "check", "collect")
				if r.Code != 1 || !strings.Contains(r.Stdout+r.Stderr, want) || exists(dir, customOutput) || exists(dir, ".harness/reports/lint-go.json") {
					t.Fatal(r)
				}
			}
			reject(restoreShardsNoEnv(t, repo, archives[:1]), "job-2", "python")
			dir := restoreShardsNoEnv(t, repo, archives)
			writeFile(t, dir, pyOutput, "keep")
			reject(dir, "job-2", pyOutput)
			if readFile(t, dir, pyOutput) != "keep" {
				t.Fatal("overwrote checkout")
			}
			dir = restoreShardsNoEnv(t, repo, archives)
			writeFile(t, dir, goShard+customOutput, "tampered")
			reject(dir, "job-2", customOutput)
			dir = restoreShardsNoEnv(t, repo, archives)
			p := ".harness/reports/integration-"
			writeFile(t, dir, goShard+p+"go.json", readFile(t, dir, shardRoot+"harness-reports-python/"+p+"python.json"))
			reject(dir, "job-2", "integration-go.json")
			dir = restoreShardsNoEnv(t, repo, archives)
			reject(dir, "different-job", "清单")
		})
	}
}

func TestTransport_AC_102_1_B1(t *testing.T) {
	t.Parallel()
	for _, ci := range []string{"github", "gitlab"} {
		t.Run(ci, func(t *testing.T) {
			t.Parallel()
			repo, yaml := transportRepo(t, ci, false)
			local := transportClone(t, repo)
			for _, kind := range []string{"integration", "lint", "unit", "smoke"} {
				r23MustRun(t, local, "check", kind)
			}
			localResult := r23MustRun(t, local, "check")
			if exists(local, goShard) {
				t.Fatal("local run staged a shard")
			}
			job := transportClone(t, repo)
			env := []string{"HARNESS_SHARD_ROOT=" + job, "HARNESS_SHARD_ID=job-3"}
			var steps []string
			var ciResult result
			for _, m := range transportCommands.FindAllStringSubmatch(yaml, -1) {
				steps = append(steps, m[1])
				ciResult = r23MustRunEnv(t, job, env, strings.Fields(m[1])...)
			}
			if strings.Join(steps, ",") != "check integration,check lint,check unit,check smoke,check" || localResult.Stdout != ciResult.Stdout {
				t.Fatal(steps, localResult, ciResult)
			}
			if !strings.Contains(yaml, goShard) || !exists(job, goShard+customOutput) || !exists(job, goShard+".harness/reports/unit.json") {
				t.Fatal(yaml)
			}
		})
	}
}
