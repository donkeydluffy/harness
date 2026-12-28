package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/workspace"
)

func scriptConfig(t *testing.T, d, command string, patterns ...string) {
	t.Helper()
	var cfg map[string]any
	if err := json.Unmarshal([]byte(readFile(t, d, "harness.json")), &cfg); err != nil {
		t.Fatal(err)
	}
	cfg["tools"] = map[string]any{"go": map[string]string{"test": command + " && " + goJSONCommand}}
	if len(patterns) > 0 {
		cfg["integrationInputs"] = map[string][]string{"go": patterns}
	} else {
		delete(cfg, "integrationInputs")
	}
	raw, e := json.Marshal(cfg)
	if e != nil {
		t.Fatal(e)
	}
	writeFile(t, d, "harness.json", string(raw))
}

func TestScriptGates_AC_103_1_E1_AC_103_1_B1_AC_103_2_N1_AC_103_2_E2_AC_103_2_B1(t *testing.T) {
	t.Parallel()
	d := evidenceProject(t)
	for _, p := range []string{"scripts/a.sh", "scripts/b.sh"} {
		writeFile(t, d, p, "exit 0")
	}
	envA := []string{"SCRIPT=scripts/a.sh"}
	checkBlockedEnv := func(env []string, problem string) {
		t.Helper()
		c := checkJSONEnv(t, d, env, "test.02", "task.08")
		for _, id := range []string{"test.02", "task.08"} {
			v := wantViolation(t, c, id, problem)
			if !strings.Contains(v.Fix, "harness check integration") {
				t.Fatalf("缺重跑方法: %+v", v)
			}
		}
	}
	for i, dynamic := range []bool{false, true} {
		if dynamic {
			scriptConfig(t, d, `env sh "$SCRIPT"`, "scripts/*.sh")
		} else {
			scriptConfig(t, d, `env bash -c 'sh scripts/b.sh && sh scripts/a.sh'`)
		}
		addCHG(t, d, "| "+[]string{"CHG-002", "CHG-003"}[i]+" | 2026-12-24 | 修改 | harness.json | 核对测试脚本 |")
		r23MustRunEnv(t, d, envA, "lock")
		r23MustRunEnv(t, d, envA, "check", "integration")
		wantPass(t, checkJSONEnv(t, d, envA, "test.02"))
		wantPass(t, checkJSONEnv(t, d, envA))
		if dynamic {
			wantPass(t, checkJSONEnv(t, d, []string{"SCRIPT=scripts/a.sh", "UNRELATED=different"}, "test.02", "task.08"))
			checkBlockedEnv([]string{"SCRIPT=scripts/b.sh"}, "输入或命令已变化")
		}
		old := readFile(t, d, goOutput)
		writeFile(t, d, "scripts/a.sh", "exit 7")
		checkBlockedEnv(envA, "integration --lang go")
		full := checkJSONEnv(t, d, envA)
		for _, rule := range []string{"test.02", "task.08"} {
			wantViolation(t, full, rule, "测试输入或命令已变化")
		}
		if readFile(t, d, goOutput) != old {
			t.Fatal("read-only check changed report")
		}
		r := runHarnessEnv(t, d, envA, "check", "integration")
		if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "退出码 7") {
			t.Fatal(r)
		}
		writeFile(t, d, "scripts/a.sh", "exit 0")
		checkBlockedEnv(envA, "未完成或失败")
		r23MustRunEnv(t, d, envA, "check", "integration")
		wantPass(t, checkJSONEnv(t, d, envA, "test.02"))
		wantPass(t, checkJSONEnv(t, d, envA))
	}
	// 有运行编号、缺脚本绑定的历史证据不能沿用。
	p := workspace.IntegrationPath("go")
	var rec workspace.IntegrationRun
	if e := json.Unmarshal([]byte(readFile(t, d, p)), &rec); e != nil || rec.RunID == "" {
		t.Fatal(e)
	}
	rec.ConfigHash = ""
	b, e := json.Marshal(rec)
	if e != nil {
		t.Fatal(e)
	}
	writeFile(t, d, p, string(b))
	checkBlockedEnv(envA, "输入或命令已变化")
}

func TestScriptReadOnly_AC_103_1_E2(t *testing.T) {
	t.Parallel()
	d := reportProject(t, goJSONCommand)
	scriptConfig(t, d, `sh -c 'touch sentinel && sh run.sh'`)
	writeFile(t, d, "run.sh", "exit 0")
	runReport(t, d)
	if e := os.Remove(filepath.Join(d, "sentinel")); e != nil {
		t.Fatal(e)
	}
	wantPass(t, checkJSON(t, d, "test.02"))
	if exists(d, "sentinel") {
		t.Fatal("read executed command")
	}
	writeFile(t, d, "run.sh", "touch started\nwhile ! test -f release; do sleep .02; done\n")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, harnessBin, "check", "integration")
	buf := new(bytes.Buffer)
	c.Dir, c.Stdout, c.Stderr = d, buf, buf
	if e := c.Start(); e != nil {
		t.Fatal(e)
	}
	defer writeFile(t, d, "release", "")
	waitFile(t, d, "started")
	writeFile(t, d, "run.sh", "exit 7")
	writeFile(t, d, "release", "")
	if e := c.Wait(); e == nil || !strings.Contains(buf.String(), "输入已变化") {
		t.Fatal(e, buf)
	}
	wantViolation(t, checkJSON(t, d, "test.02"), "test.02", "未完成或失败")
}

func TestScriptDeclaration_AC_103_2_E1(t *testing.T) {
	t.Parallel()
	d := reportProject(t, goJSONCommand)
	writeFile(t, d, "run.sh", "exit 0")
	writeFile(t, d, "other.sh", "exit 0")
	for _, tc := range []struct{ v, pattern string }{{"run.sh", ""}, {"run.sh", "other.sh"}, {"", "*.sh"}, {"../private-value", "*.sh"}} {
		scriptConfig(t, d, `env TOKEN=private-value sh "$SCRIPT"`, "*.sh")
		r23MustRunEnv(t, d, []string{"SCRIPT=run.sh"}, "check", "integration")
		wantPass(t, checkJSONEnv(t, d, []string{"SCRIPT=run.sh"}, "test.02"))
		if tc.pattern == "" {
			scriptConfig(t, d, `env TOKEN=private-value sh "$SCRIPT"`)
		} else {
			scriptConfig(t, d, `env TOKEN=private-value sh "$SCRIPT"`, tc.pattern)
		}
		envTC := []string{"SCRIPT=" + tc.v}
		wantViolation(t, checkJSONEnv(t, d, envTC, "test.02"), "test.02", "integrationInputs.go")
		r := runHarnessEnv(t, d, envTC, "check", "integration")
		if r.Code == 0 || strings.Contains(r.Stdout+r.Stderr, "private-value") || !strings.Contains(r.Stdout+r.Stderr, "integrationInputs.go") {
			t.Fatal(r)
		}
	}
}

func TestScriptShard_AC_103_2_N1_AC_103_2_E2(t *testing.T) {
	t.Parallel()
	project := func() string {
		d := writeTree(t, map[string]string{"harness.json": `{"languages":["go"]}`, "go.mod": "module demo\n\ngo 1.22\n", "a.go": "package a\n", "a_integration_test.go": strings.TrimSpace(goTests("TestGood")) + "\n", "a.sh": "exit 0", "b.sh": "exit 0"})
		scriptConfig(t, d, `env sh "$SCRIPT"`, "*.sh")
		return d
	}
	envA := []string{"SCRIPT=a.sh", "HARNESS_SHARD_ID=script", "HARNESS_SHARD_ROOT="}
	d := project()
	for _, k := range []string{"integration", "lint", "unit"} {
		r23MustRunEnv(t, d, envA, "check", k)
	}
	target := project()
	if e := os.CopyFS(filepath.Join(target, shardRoot), os.DirFS(filepath.Join(d, shardRoot))); e != nil {
		t.Fatal(e)
	}
	if r := runHarnessEnv(t, target, []string{"SCRIPT=b.sh", "HARNESS_SHARD_ID=script", "HARNESS_SHARD_ROOT="}, "check", "collect"); r.Code == 0 || exists(target, goOutput) {
		t.Fatal(r)
	}
	r23MustRunEnv(t, target, envA, "check", "collect")
	if readFile(t, target, goOutput) != readFile(t, d, goOutput) {
		t.Fatal("different bytes")
	}
}

func TestScriptForwarding_AC_103_1_B1_AC_103_2_E1_AC_103_2_B1(t *testing.T) {
	t.Parallel()
	d := reportProject(t, goJSONCommand)
	for _, cmd := range []string{`sh -c 'exec sh run.sh'`, `env bash -c 'command sh run.sh'`} {
		t.Run(cmd, func(t *testing.T) {
			scriptConfig(t, d, cmd)
			writeFile(t, d, "run.sh", "exit 0")
			runReport(t, d)
			writeFile(t, d, "run.sh", "exit 7")
			wantViolation(t, checkJSON(t, d, "test.02"), "test.02", "输入或命令已变化")
		})
	}
	t.Run("loop", func(t *testing.T) {
		writeFile(t, d, "run.sh", "exit 0")
		writeFile(t, d, "declared.sh", "exit 0")
		scriptConfig(t, d, `sh -c 'for SCRIPT in run.sh; do env sh "$SCRIPT"; done'`, "declared.sh")
		r := runHarnessEnv(t, d, []string{"SCRIPT=declared.sh"}, "check", "integration")
		if r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "integrationInputs.go") {
			t.Fatal(r)
		}
	})
	t.Run("ordinary", func(t *testing.T) {
		scriptConfig(t, d, "export LC_ALL=C && true")
		runReport(t, d)
	})
}
