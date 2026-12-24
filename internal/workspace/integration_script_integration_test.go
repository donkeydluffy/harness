package workspace

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 通过真实 CLI 写记录，再从独立快照检查包装命令的输入边界。
func TestScriptSnapshot_AC_103_1_N1_AC_103_1_E1_AC_103_1_E2_AC_103_1_B1(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "harness.exe")
	if b, e := exec.Command("go", "build", "-o", bin, "../../cmd/harness").CombinedOutput(); e != nil {
		t.Fatal(e, string(b))
	}
	for _, cmd := range []string{"sh run.sh", "sh -c 'sh run.sh'", "env sh run.sh", `env bash -c 'sh "test dir/run.sh"'`, `sh -c 'sh first.sh && sh ./first.sh && env sh run.sh'`} {
		t.Run(cmd, func(t *testing.T) {
			d := t.TempDir()
			const emit = ` && printf '%s' '<testsuite><testcase name="ok"/></testsuite>' > .harness/reports/go.xml`
			cfg, e := json.Marshal(map[string]any{"languages": []string{"go"}, "tools": map[string]any{"go": map[string]string{"cwd": "sub", "test": cmd + emit}}})
			if e != nil {
				t.Fatal(e)
			}
			write(t, d, "harness.json", string(cfg))
			write(t, d, "sub/a.go", "package a")
			p := "run.sh"
			if strings.Contains(cmd, "test dir") {
				p = "test dir/run.sh"
			}
			write(t, d, "sub/"+p, "exit 0")
			write(t, d, "sub/first.sh", "exit 0")
			run := func(want string) {
				t.Helper()
				c := exec.Command(bin, "check", "integration", "--lang", "go")
				c.Dir = d
				b, e := c.CombinedOutput()
				if (e == nil) != (want == "") || !strings.Contains(string(b), want) {
					t.Fatal(e, string(b))
				}
			}
			load := func(want string) {
				t.Helper()
				s, e := Load(d, LoadOptions{WithSources: true, WithTests: true})
				if e != nil {
					t.Fatal(e)
				}
				problems := strings.Join(s.IntegrationProblems, ",")
				if len(s.Reports) != 1 || (want == "") != (problems == "") || !strings.Contains(problems, want) {
					t.Fatal(s.Reports, problems)
				}
			}
			run("")
			write(t, d, p, "exit 7")
			load("")
			if strings.Contains(cmd, "first.sh") {
				write(t, d, "sub/first.sh", "exit 7")
				load("输入或命令已变化")
				write(t, d, "sub/first.sh", "exit 0")
			}
			write(t, d, "sub/"+p, "exit 7")
			load("integration --lang go")
			run("退出码 7")
			write(t, d, "sub/"+p, "exit 0")
			run("")
			load("")
			write(t, d, "sub/"+p, "rm \"$0\"\n")
			run("输入已变化")
			if _, e := os.Stat(filepath.Join(d, "sub", p)); !os.IsNotExist(e) {
				t.Fatal(e)
			}
			load("未完成")
		})
	}
}
