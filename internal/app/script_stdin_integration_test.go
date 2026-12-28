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
)

func TestInterpreterCLI_AC_107_1_N1_AC_107_1_N2_AC_107_1_E1(t *testing.T) {
	t.Parallel()
	evidenceProject(t)
	for _, cmd := range []string{"env sh -s < run.sh", "env sh -c 'sh < run.sh'", "sh -c 'sh < scripts/a.sh'", "env python3 -s run.py", "sh -o errexit run.sh", "env bash -o errexit run.sh", "env bash -O extglob run.sh", "sh -c 'bash -o errexit run.sh'"} {
		t.Run(cmd, func(t *testing.T) {
			t.Parallel()
			d := evidenceProject(t)
			var cfg map[string]any
			if e := json.Unmarshal([]byte(readFile(t, d, "harness.json")), &cfg); e != nil {
				t.Fatal(e)
			}
			cfg["sourcePaths"] = []string{"internal/**/*.go"}
			cfg["tools"] = map[string]any{"go": map[string]string{"cwd": "internal/core", "test": cmd + " && go test -count=1 -json ../../... > .harness/reports/go.jsonl"}}
			raw, _ := json.Marshal(cfg)
			writeFile(t, d, "harness.json", string(raw))
			p, ok, bad := "run.sh", "exit 0", "exit 7"
			if strings.Contains(cmd, "scripts") {
				p = "scripts/a.sh"
			}
			if strings.Contains(cmd, "python") {
				p, ok, bad = "run.py", "raise SystemExit(0)", "raise SystemExit(7)"
			}
			writeFile(t, d, "internal/core/"+p, ok)
			addCHG(t, d, "| CHG-002 | 2026-12-25 | 修改 | harness.json | 子项目入口 |")
			r23MustRun(t, d, "lock")
			runReport(t, d)
			writeFile(t, d, p, bad)
			for _, f := range []string{"errexit", "extglob"} {
				writeFile(t, d, "internal/core/"+f, bad)
			}
			wantPass(t, checkJSON(t, d))
			old := readFile(t, d, "internal/core/"+goOutput)
			writeFile(t, d, "internal/core/"+p, bad)
			for _, id := range []string{"test.02", "task.08"} {
				wantViolation(t, checkJSON(t, d, id), id, "integration --lang go")
			}
			full := checkJSON(t, d)
			for _, id := range []string{"test.02", "task.08"} {
				wantViolation(t, full, id, "输入或命令已变化")
			}
			if readFile(t, d, "internal/core/"+goOutput) != old {
				t.Fatal("report changed")
			}
			if r := runHarness(t, d, "check", "integration"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "退出码 7") {
				t.Fatal(r)
			}
			writeFile(t, d, "internal/core/"+p, ok)
			rerunEvidence(t, d)
		})
	}
}
func TestStdinRace_AC_107_1_B1(t *testing.T) {
	t.Parallel()
	for _, remove := range []bool{true, false} {
		d := evidenceProject(t)
		scriptConfig(t, d, "sh -s < run.sh")
		writeFile(t, d, "run.sh", "touch started; while ! test -f release; do sleep .02; done\n")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		c := exec.CommandContext(ctx, harnessBin, "check", "integration")
		var out bytes.Buffer
		c.Dir, c.Stdout, c.Stderr = d, &out, &out
		if e := c.Start(); e != nil {
			t.Fatal(e)
		}
		defer writeFile(t, d, "release", "")
		waitFile(t, d, "started")
		if remove {
			if e := os.Rename(filepath.Join(d, "run.sh"), filepath.Join(d, "away")); e != nil {
				t.Fatal(e)
			}
		} else {
			writeFile(t, d, "run.sh", "exit 7")
		}
		writeFile(t, d, "release", "")
		if e := c.Wait(); e == nil || !strings.Contains(out.String(), "输入") {
			t.Fatal(e, out.String())
		}
		wantViolation(t, checkJSON(t, d, "test.02"), "test.02", "未完成或失败")
		scriptConfig(t, d, "touch sentinel && sh -s < $(echo run.sh)")
		if r := runHarness(t, d, "check", "integration"); r.Code == 0 || exists(d, "sentinel") {
			t.Fatal(r)
		}
	}
}
