package app_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInterpreterOptions_AC_114_3_N1_AC_114_3_E1_AC_114_3_B1(t *testing.T) {
	t.Parallel()
	evidenceProject(t)

	// AC-114-3/N1 & B1：Bash 无参长选项与 Python 附着警告参数（含 env 与内层 sh -c）绑定真实脚本，
	// 工作目录存在与选项片段同名的普通文件时不会误判为输入文件。
	cases := []struct {
		cmd    string
		script string
		ok     string
		bad    string
		decoys []string
	}{
		{"bash --noprofile --norc run.sh", "run.sh", "exit 0", "exit 7", []string{"noprofile", "norc", "--noprofile"}},
		{"env bash --noprofile --norc run.sh", "run.sh", "exit 0", "exit 7", []string{"noprofile", "norc"}},
		{"sh -c 'bash --noprofile --norc run.sh'", "run.sh", "exit 0", "exit 7", []string{"noprofile", "norc"}},
		{"python3 -Wignore::DeprecationWarning run.py", "run.py", "raise SystemExit(0)", "raise SystemExit(7)", []string{"DeprecationWarning", "ignore", "-Wignore::DeprecationWarning"}},
		{"env python3 -Wignore::DeprecationWarning run.py", "run.py", "raise SystemExit(0)", "raise SystemExit(7)", []string{"DeprecationWarning", "ignore"}},
		{"sh -c 'python3 -Wignore::DeprecationWarning -Xutf8 run.py'", "run.py", "raise SystemExit(0)", "raise SystemExit(7)", []string{"DeprecationWarning", "utf8"}},
	}
	for _, tc := range cases {
		t.Run(tc.cmd, func(t *testing.T) {
			t.Parallel()
			d := evidenceProject(t)
			var cfg map[string]any
			if e := json.Unmarshal([]byte(readFile(t, d, "harness.json")), &cfg); e != nil {
				t.Fatal(e)
			}
			cfg["sourcePaths"] = []string{"internal/**/*.go"}
			cfg["tools"] = map[string]any{"go": map[string]string{"cwd": "internal/core", "test": tc.cmd + " && go test -count=1 -json ../../... > .harness/reports/go.jsonl"}}
			raw, _ := json.Marshal(cfg)
			writeFile(t, d, "harness.json", string(raw))
			writeFile(t, d, "internal/core/"+tc.script, tc.ok)
			addCHG(t, d, "| CHG-002 | 2026-12-28 | 修改 | harness.json | 解释器长选项与附着参数 |")
			r23MustRun(t, d, "lock")
			runReport(t, d)
			// B1：工作目录存在与选项片段同名的普通文件时，不应误绑为输入文件。
			for _, decoy := range tc.decoys {
				writeFile(t, d, "internal/core/"+decoy, tc.bad)
			}
			wantPass(t, checkJSON(t, d, "test.02", "task.08"))
			// 修改真实脚本后，旧证据立即失效且复跑暴露真实退出码 7。
			writeFile(t, d, "internal/core/"+tc.script, tc.bad)
			checkEvidenceBlocked(t, d, "输入或命令已变化")
			if r := runHarness(t, d, "check", "integration"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "退出码 7") {
				t.Fatal(r)
			}
			writeFile(t, d, "internal/core/"+tc.script, tc.ok)
			rerunEvidence(t, d)
		})
	}

	// AC-114-3/E1：未知带参选项、动态代码执行参数或缺失脚本路径在运行前阻断且不触发命令执行。
	t.Run("reject_before_exec", func(t *testing.T) {
		t.Parallel()
		d := evidenceProject(t)
		writeFile(t, d, "run.sh", "exit 0")
		writeFile(t, d, "run.py", "raise SystemExit(0)")
		writeFile(t, d, "other.sh", "exit 0")
		for _, bad := range []string{
			"touch sentinel && bash --login run.sh",
			"touch sentinel && bash -l run.sh",
			"touch sentinel && bash -i run.sh",
			"touch sentinel && bash -n run.sh",
			"touch sentinel && sh -n run.sh",
			"touch sentinel && bash -D run.sh",
			"touch sentinel && sh -o noexec run.sh",
			"touch sentinel && bash --noprofile --rcfile other.sh run.sh",
			"touch sentinel && bash --noprofile --unknown run.sh",
			"touch sentinel && bash --noprofile --norc",
			`touch sentinel && bash --noprofile -c "$CODE"`,
			"touch sentinel && python3 -Wignore::DeprecationWarning --unknown run.py",
			`touch sentinel && python3 -Wignore::DeprecationWarning -c "$CODE"`,
			"touch sentinel && python3 -Wignore::DeprecationWarning",
		} {
			scriptConfig(t, d, bad)
			if r := runHarness(t, d, "check", "integration"); r.Code == 0 || exists(d, "sentinel") {
				t.Fatalf("应运行前阻断 %q：%v sentinel=%v", bad, r, exists(d, "sentinel"))
			}
		}
	})
}
