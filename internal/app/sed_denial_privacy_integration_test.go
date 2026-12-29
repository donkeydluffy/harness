package app_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donkeydluffy/harness/internal/metrics"
)

func runGateRaw(t *testing.T, dir, agent, event string, in map[string]any) (int, string, string) {
	t.Helper()
	b, _ := json.Marshal(in)
	cmd := exec.Command(harnessBin, "gate", agent, event)
	cmd.Dir, cmd.Stdin = dir, bytes.NewReader(b)
	var out, errBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errBuf
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("harness gate %s %s: %v", agent, event, err)
		}
	}
	return code, out.String(), errBuf.String()
}

func codexBash(dir, command string) map[string]any {
	return map[string]any{
		"session_id": "s1",
		"cwd":        dir,
		"tool_name":  "Bash",
		"tool_input": map[string]any{"command": command},
	}
}

func claudeBash(dir, command string) map[string]any {
	return map[string]any{
		"session_id": "s1",
		"cwd":        dir,
		"tool_name":  "Bash",
		"tool_input": map[string]any{"command": command},
	}
}

func TestSedDenialPrivacy_AC_117_1_N1_AC_117_1_E1_AC_117_1_B1(t *testing.T) {
	const sentinel = "sed-secret-sentinel-264"

	t.Run("N1_confirmed_targets_normalized_and_in_scope_allowed", func(t *testing.T) {
		d := gateDir(t, true, activeTasks)

		// 合规 BSD sed 编辑范围内文件应放行，不误把 .bak 当脚本而把替换式当目标
		m := agentHook(t, d, "codex", "PreToolUse", codexBash(d, `sed -i .bak 's/old/new/g' internal/api/a.go`))
		if reason := codexDeny(m); reason != "" {
			t.Fatalf("范围内 BSD sed 应放行，实际拒绝：%s", reason)
		}

		// 指向越界路径时应拒绝并记录规范化相对路径
		code, stdout, stderr := runGateRaw(t, d, "claudecode", "PreToolUse", claudeBash(d, `sed -i '' 's/old/new/g' ./other/../other/b.go`))
		if code != 0 || !strings.Contains(stdout, `"permissionDecision":"deny"`) || !strings.Contains(stderr, "[gate.write]") {
			t.Fatalf("越界 BSD sed 应返回 claudecode 拒绝输出且退出码 0，实际 code=%d stdout=%s stderr=%s", code, stdout, stderr)
		}
		ev := latestDenial(t, d)
		if !ev.Blocked || !contains(ev.Rules, "gate.write") || len(ev.Denials) != 1 {
			t.Fatalf("越界拒绝事件异常：%+v", ev)
		}
		if got := ev.Denials[0]; got.Rule != "gate.write" || got.Cause != "outside_scope" || got.Task != "T-001" || got.Target != "other/b.go" || got.ScopeMatch != "outside" {
			t.Fatalf("越界拒绝明细未记录规范化路径：%+v", got)
		}
		if !contains(ev.Files, "other/b.go") {
			t.Fatalf("越界事件 files 应含规范化路径 other/b.go：%+v", ev.Files)
		}

		// 指向受保护文件时应拒绝并记录规范化相对路径（含 -- 选项终止符）
		for _, cmd := range []string{
			`sed -i .bak 's/old/new/g' ./harness.lock`,
			`sed -i 's/old/new/g' -- harness.lock`,
			`sed -i '1d' -- harness.lock`,
		} {
			code, stdout, stderr = runGateRaw(t, d, "claudecode", "PreToolUse", claudeBash(d, cmd))
			if code != 0 || !strings.Contains(stdout, `"permissionDecision":"deny"`) || !strings.Contains(stderr, "[gate.protect]") {
				t.Fatalf("受保护文件 sed（%s）应返回拒绝输出且退出码 0，实际 code=%d stdout=%s stderr=%s", cmd, code, stdout, stderr)
			}
			evProtect := latestDenial(t, d)
			if !evProtect.Blocked || !contains(evProtect.Rules, "gate.protect") || !contains(evProtect.Files, "harness.lock") {
				t.Fatalf("受保护文件事件（%s）应记录 harness.lock：%+v", cmd, evProtect)
			}
		}

		// 统计与历史回查正常
		st, err := metrics.Summarize(d, 30, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		blocks := map[string]int{}
		for _, r := range st.Rules {
			blocks[r.Rule] = r.Blocks
		}
		if blocks["gate.write"] < 1 || blocks["gate.protect"] < 1 {
			t.Fatalf("规则统计缺失：%+v", blocks)
		}
	})

	t.Run("E1_bsd_sed_sentinel_never_enters_current_or_rotated_logs", func(t *testing.T) {
		d := gateDir(t, true, activeTasks)

		cmds := []struct {
			name       string
			cmd        string
			wantTarget string
		}{
			{"empty_single_quote", `sed -i '' 's/old/` + sentinel + `/g' other/b.go`, "other/b.go"},
			{"empty_double_quote", `sed -i "" 's/old/` + sentinel + `/g' other/b.go`, "other/b.go"},
			{"dot_bak_suffix", `sed -i .bak 's/old/` + sentinel + `/g' other/b.go`, "other/b.go"},
			{"plain_bak_suffix", `sed -i bak 's/old/` + sentinel + `/g' other/b.go`, "other/b.go"},
			{"combined_Ei_empty", `sed -Ei '' 's/old/` + sentinel + `/g' other/b.go`, "other/b.go"},
			{"regex_glob_chars", `sed -i '' 's/old.*/` + sentinel + `/g' other/b.go`, "other/b.go"},
			{"expr_before_i_bak", `sed -e 's/old/` + sentinel + `/g' -i .bak other/b.go`, "other/b.go"},
			{"attached_e_script", `sed -i '' -es/old/` + sentinel + `/g other/b.go`, "other/b.go"},
			{"line_length_flag", `sed -i -l 80 's/old/` + sentinel + `/g' other/b.go`, "other/b.go"},
			{"protected_with_sentinel", `sed -i .bak 's/old/` + sentinel + `/g' ./harness.lock`, ""},
		}

		for _, tc := range cmds {
			m := agentHook(t, d, "codex", "PreToolUse", codexBash(d, tc.cmd))
			if reason := codexDeny(m); reason == "" {
				t.Fatalf("%s: 应被拒绝 cmd=%s", tc.name, tc.cmd)
			}
			ev := latestDenial(t, d)
			if tc.wantTarget != "" {
				if len(ev.Denials) != 1 || ev.Denials[0].Target != tc.wantTarget {
					t.Fatalf("%s: 期望 target=%q，实际 %+v", tc.name, tc.wantTarget, ev)
				}
			}
			for _, dn := range ev.Denials {
				if strings.Contains(dn.Target, sentinel) {
					t.Fatalf("%s: 敏感哨兵泄漏到 denial.Target：%+v", tc.name, dn)
				}
			}
		}

		// 填充事件日志超过 10 MB 触发轮转，再次执行被拒 BSD sed 命令，验证新旧日志均不含敏感哨兵
		eventsPath := filepath.Join(d, filepath.FromSlash(metrics.EventsFile))
		pad := strings.Repeat(`{"at":"2026-12-20T00:00:00Z","trigger":"check","blocked":false,"millis":1}`+"\n", metrics.MaxSize/60)
		f, err := os.OpenFile(eventsPath, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString(pad); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}

		m := agentHook(t, d, "codex", "PreToolUse", codexBash(d, `sed -i .bak 's/old/`+sentinel+`/g' other/b.go`))
		if reason := codexDeny(m); reason == "" {
			t.Fatal("轮转后越界 BSD sed 仍应拒绝")
		}

		curLog := readFile(t, d, metrics.EventsFile)
		oldLog := readFile(t, d, metrics.OldEventsFile)
		if strings.Contains(curLog, sentinel) {
			t.Fatalf("当前事件日志包含敏感哨兵 %q", sentinel)
		}
		if strings.Contains(oldLog, sentinel) {
			t.Fatalf("轮转事件日志包含敏感哨兵 %q", sentinel)
		}
	})

	t.Run("B1_unconfirmed_command_target_keeps_unknown_and_same_decision", func(t *testing.T) {
		d := gateDir(t, true, activeTasks)

		cases := []struct {
			name string
			cmd  string
		}{
			{"dynamic_i_suffix", `sed -i "$EXT" 's/old/` + sentinel + `/g' other/b.go`},
			{"extra_script_operand", `sed -i '' -e 's/a/b/' 's/old/` + sentinel + `/g'`},
			{"unknown_sed_flag", `sed -i --unknown-opt 's/old/` + sentinel + `/g' other/b.go`},
			{"bare_suffix_non_subst", `sed -i bak '1c` + sentinel + `' other/b.go`},
			{"bare_suffix_non_subst_no_file", `sed -i bak '1c` + sentinel + `'`},
			{"bsd_backslash_cmd", `sed -i bak '1c\` + sentinel + `'`},
			{"bsd_regex_address_slash", `sed -i bak '1,/` + sentinel + `/d'`},
			{"bsd_dotted_token", `sed -i bak '1c token.` + sentinel + `'`},
			{"bsd_single_dot_suffix", `sed -i . '1c token.` + sentinel + `'`},
			{"bsd_dash_dash_non_subst", `sed -i bak -- '1c\` + sentinel + `' other/b.go`},
		}

		for _, tc := range cases {
			code, stdout, stderr := runGateRaw(t, d, "claudecode", "PreToolUse", claudeBash(d, tc.cmd))
			if code != 0 || !strings.Contains(stdout, `"permissionDecision":"deny"`) || !strings.Contains(stderr, "[gate.write]") {
				t.Fatalf("%s: 门禁拒绝结论与退出码异常：code=%d stdout=%s stderr=%s", tc.name, code, stdout, stderr)
			}
			ev := latestDenial(t, d)
			if !ev.Blocked || !contains(ev.Rules, "gate.write") || len(ev.Denials) != 1 {
				t.Fatalf("%s: 应保留 gate.write 审计依据，实际 %+v", tc.name, ev)
			}
			got := ev.Denials[0]
			if got.Rule != "gate.write" || got.Cause != "outside_scope" || got.Task != "T-001" || got.ScopeMatch != "outside" {
				t.Fatalf("%s: 审计明细字段缺失：%+v", tc.name, got)
			}
			if got.Target != "" {
				t.Fatalf("%s: 无法静态确认目标时 Target 应为空（未知），实际 %q", tc.name, got.Target)
			}
			if len(ev.Files) != 0 {
				t.Fatalf("%s: 无法静态确认目标时 Files 不应包含未确认参数，实际 %+v", tc.name, ev.Files)
			}
		}

		if strings.Contains(readFile(t, d, metrics.EventsFile), sentinel) {
			t.Fatalf("事件日志不得包含敏感哨兵 %q", sentinel)
		}
	})
}
