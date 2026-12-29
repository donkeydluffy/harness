package app_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestScriptRebindEdge_AC_114_2_N1_AC_114_2_E1_AC_114_2_B1(t *testing.T) {
	t.Parallel()
	evidenceProject(t)

	// AC-114-2/N1 & B1：可唯一确定的文件描述符重定向、环境展开、无关 readonly 变量与普通输出 fd 操作正常绑定真实脚本。
	okCases := []struct {
		name     string
		cmd      string
		patterns []string
		env      []string
		second   bool
	}{
		{"fd_dup", "sh -s 3< run.sh 0<&3 2>&1", nil, nil, false},
		{"exec_fd", "bash -c 'exec 3< run.sh; sh -s <&3 2>&1'", nil, nil, false},
		{"env_unquoted_clean", "env sh $SCRIPT 2>&1", []string{"internal/core/*.sh"}, []string{"SCRIPT=run.sh"}, false},
		{"unrelated_readonly_and_out_fd", "bash -c 'readonly UNRELATED=1; exec 3>&1; sh first.sh 2>&1 && sh -s 3< run.sh <&3 2>&1'", nil, nil, true},
	}
	for _, tc := range okCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := evidenceProject(t)
			var cfg map[string]any
			if e := json.Unmarshal([]byte(readFile(t, d, "harness.json")), &cfg); e != nil {
				t.Fatal(e)
			}
			cfg["sourcePaths"] = []string{"internal/**/*.go"}
			cfg["tools"] = map[string]any{"go": map[string]string{"cwd": "internal/core", "test": tc.cmd + " && go test -count=1 -json ../../... > .harness/reports/go.jsonl"}}
			if len(tc.patterns) > 0 {
				cfg["integrationInputs"] = map[string][]string{"go": tc.patterns}
			}
			raw, _ := json.Marshal(cfg)
			writeFile(t, d, "harness.json", string(raw))
			writeFile(t, d, "internal/core/run.sh", "exit 0\n")
			if tc.second {
				writeFile(t, d, "internal/core/first.sh", "exit 0\n")
			}
			addCHG(t, d, "| CHG-002 | 2026-12-28 | 修改 | harness.json | 脚本重绑边角回归 |")
			r23MustRunEnv(t, d, tc.env, "lock")
			r23MustRunEnv(t, d, tc.env, "check", "integration")
			wantPass(t, checkJSONEnv(t, d, tc.env, "test.02", "task.08"))

			// 仅将实际脚本改为 exit 7，旧报告失效且复跑可见退出码 7。
			writeFile(t, d, "internal/core/run.sh", "exit 7\n")
			c := checkJSONEnv(t, d, tc.env, "test.02", "task.08")
			for _, id := range []string{"test.02", "task.08"} {
				wantViolation(t, c, id, "输入或命令已变化")
			}
			if r := runHarnessEnv(t, d, tc.env, "check", "integration"); r.Code == 0 || !strings.Contains(r.Stdout+r.Stderr, "退出码 7") {
				t.Fatal(r)
			}
			writeFile(t, d, "internal/core/run.sh", "exit 0\n")
			r23MustRunEnv(t, d, tc.env, "check", "integration")
			wantPass(t, checkJSONEnv(t, d, tc.env, "test.02", "task.08"))

			// B1：多参与脚本时，修改第一脚本同样令旧证据失效。
			if tc.second {
				writeFile(t, d, "internal/core/first.sh", "exit 7\n")
				wantViolation(t, checkJSONEnv(t, d, tc.env, "test.02"), "test.02", "输入或命令已变化")
			}
		})
	}

	// AC-114-2/E1：未加引号环境展开歧义、只读变量重赋值失败与不确定 fd 重定向在执行前与只读验收均阻断且不回显环境值。
	t.Run("fail_closed_and_no_env_leak", func(t *testing.T) {
		t.Parallel()
		d := evidenceProject(t)
		savedRec := readFile(t, d, ".harness/reports/integration-go.json")
		writeFile(t, d, "run.sh", "exit 0\n")
		writeFile(t, d, "evil.sh", "exit 0\n")
		writeFile(t, d, "dir/secret-token.sh", "exit 0\n")
		badCases := []struct {
			cmd      string
			patterns []string
			env      []string
			secret   string
		}{
			{`touch sentinel && env sh $SCRIPT`, []string{"*.sh"}, []string{"SCRIPT=secret-a.sh secret-b.sh"}, "secret-a"},
			{`touch sentinel && env sh $SCRIPT`, []string{"*.sh"}, []string{"SCRIPT=secret-*.sh"}, "secret-"},
			{`touch sentinel && env IFS=/ sh -c 'sh $SCRIPT'`, []string{"dir/*.sh"}, []string{"SCRIPT=dir/secret-token.sh"}, "secret-token"},
			{`touch sentinel && env FOO=$SECRET sh run.sh`, nil, []string{"SECRET=1 sh secret-token.sh"}, "secret-token"},
			{`touch sentinel && bash -c 'readonly SCRIPT=evil.sh; printf -v SCRIPT %s run.sh; env sh "$SCRIPT"'`, []string{"*.sh"}, nil, ""},
			{`touch sentinel && bash -c 'declare -r SCRIPT=evil.sh; printf -v SCRIPT %s run.sh; env sh "$SCRIPT"'`, []string{"*.sh"}, nil, ""},
			{`touch sentinel && bash -c 'readonly X=1; X=2; sh run.sh'`, nil, nil, ""},
			{`touch sentinel && bash -c 'readonly X=1; let X=2; sh run.sh'`, nil, nil, ""},
			{`touch sentinel && bash -c 'readonly X=1; builtin export X=2; sh run.sh'`, nil, nil, ""},
			{`touch sentinel && bash -c 'readonly X=1; mapfile -t X; sh run.sh'`, nil, nil, ""},
			{`touch sentinel && sh -s <&3 3< run.sh`, nil, nil, ""},
			{`touch sentinel && sh -s 3< run.sh 4< evil.sh 3>&4 <&3`, nil, nil, ""},
			{`touch sentinel && sh -s 3< run.sh 4< evil.sh 03>&4 <&3`, nil, nil, ""},
			{`touch sentinel && sh -s < run.sh 00< evil.sh`, nil, nil, ""},
			{`touch sentinel && bash -c 'sh -s < run.sh 4<&0-'`, nil, nil, ""},
			{`touch sentinel && bash -c 'sh -s 3< run.sh 4>&3- <&3'`, nil, nil, ""},
			{`touch sentinel && bash -c 'sh -s 2< run.sh &>/dev/null <&2'`, nil, nil, ""},
			{`touch sentinel && bash -c 'fd=3; exec 3< run.sh; exec {fd}>&-; sh -s <&3'`, nil, nil, ""},
			{`touch sentinel && bash -c 'exec 3< run.sh; exec 4< evil.sh; exec 3>&4; sh -s <&3'`, nil, nil, ""},
			{`touch sentinel && bash /dev/fd/3 3< run.sh 4< evil.sh 3>&4`, nil, nil, ""},
			{`touch sentinel && sh -s 3<> run.sh <&3`, nil, nil, ""},
			{`touch sentinel && bash -c 'if true; then exec 3< evil.sh; fi; sh -s <&3'`, nil, nil, ""},
		}
		for _, tc := range badCases {
			writeFile(t, d, ".harness/reports/integration-go.json", savedRec)
			scriptConfig(t, d, tc.cmd, tc.patterns...)
			c := checkJSONEnv(t, d, tc.env, "test.02", "task.08")
			wantViolation(t, c, "test.02", "integrationInputs.go")
			wantViolation(t, c, "task.08", "integrationInputs.go")
			if tc.secret != "" {
				for _, v := range c.vs {
					if strings.Contains(v.Msg+v.Fix, tc.secret) {
						t.Fatalf("只读验收泄漏了环境值 %q：%+v", tc.secret, v)
					}
				}
			}
			r := runHarnessEnv(t, d, tc.env, "check", "integration")
			if r.Code == 0 || exists(d, "sentinel") {
				t.Fatalf("应运行前阻断 %q：%v sentinel=%v", tc.cmd, r, exists(d, "sentinel"))
			}
			if tc.secret != "" && strings.Contains(r.Stdout+r.Stderr, tc.secret) {
				t.Fatalf("错误输出泄漏了环境值 %q：%s%s", tc.secret, r.Stdout, r.Stderr)
			}
		}
	})
}
