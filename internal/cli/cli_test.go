package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestApproveCmd_CascadeArgs(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name string
		args []string
		want int
		err  string
	}{
		{"missing target", []string{"--cascade"}, ExitInternal, "用法"},
		{"unknown flag", []string{"--unknown", "MOD-01"}, ExitInternal, "用法"},
		{"flag before target non-tty", []string{"--cascade", "MOD-01"}, ExitViolated, "交互式终端"},
		{"flag after target non-tty", []string{"MOD-01", "--cascade"}, ExitViolated, "交互式终端"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := approveCmd(dir, tc.args, &out, &errBuf)
			if code != tc.want {
				t.Fatalf("退出码 got=%d want=%d stderr=%s", code, tc.want, errBuf.String())
			}
			if !strings.Contains(errBuf.String(), tc.err) {
				t.Fatalf("stderr 应包含 %q，实际：%s", tc.err, errBuf.String())
			}
		})
	}
}

func TestPreviewCmd_Args(t *testing.T) {
	dir := t.TempDir()
	var out, errBuf bytes.Buffer
	if code := previewCmd(dir, []string{"--bad"}, &out, &errBuf); code != ExitInternal {
		t.Fatalf("未知选项应返回 ExitInternal，实际 %d", code)
	}
	out.Reset()
	errBuf.Reset()
	if code := previewCmd(dir, []string{"a", "b"}, &out, &errBuf); code != ExitInternal {
		t.Fatalf("多余目标应返回 ExitInternal，实际 %d", code)
	}
	out.Reset()
	errBuf.Reset()
	if code := approveCmd(dir, []string{"--view", "MOD-01"}, &out, &errBuf); code != ExitViolated || !strings.Contains(errBuf.String(), "交互式终端") {
		t.Fatalf("非交互终端 --view 应拒绝：%d %s", code, errBuf.String())
	}
}
