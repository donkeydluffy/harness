package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donkeydluffy/harness/internal/app"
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

func TestTraceCmd_Quality(t *testing.T) {
	dir := t.TempDir()
	prdPath := filepath.Join(dir, "docs", "PRD.md")
	if err := os.MkdirAll(filepath.Dir(prdPath), 0o755); err != nil {
		t.Fatal(err)
	}
	prd := "# PRD\n- Status: Draft\n- Current-Release: 1\n\n## 功能需求\n### FR-001 示例\n- Status: Active\n- Release: 1\n- Priority: P0\n\n## 非功能需求\n" +
		"### NFR-001 响应性能\n- Status: Active\n- Release: 1\n- Type: Quantitative\n- Priority: P1\n- Attribute: Performance\n- Stimulus: 并发请求\n- Environment: 正常负载\n- Response: 耗时 < 100ms\n- Fitness: prd.13\n\n" +
		"### NFR-002 扩展场景\n- Status: Active\n- Release: 1\n- Type: Scenario\n- Priority: P1\n- Adds: x\n- Allowed-Paths: a\n- Closed-Modules: b\n"
	if err := os.WriteFile(prdPath, []byte(prd), 0o644); err != nil {
		t.Fatal(err)
	}

	// 无 --quality 保持与 app.Trace 输出逐字节一致。
	var out, errBuf bytes.Buffer
	if code := traceCmd(dir, []string{"--format", "md"}, &out, &errBuf); code != ExitOK {
		t.Fatalf("trace md 失败：%d %s", code, errBuf.String())
	}
	wantTrace, err := app.Trace(dir, "md")
	if err != nil || out.String() != string(wantTrace) {
		t.Fatalf("无 --quality 输出变化：got=%q want=%q err=%v", out.String(), string(wantTrace), err)
	}

	// --quality 默认 md 输出质量场景树。
	out.Reset()
	errBuf.Reset()
	if code := traceCmd(dir, []string{"--quality"}, &out, &errBuf); code != ExitOK {
		t.Fatalf("trace --quality 失败：%d %s", code, errBuf.String())
	}
	for _, want := range []string{"# 质量场景树", "## Performance", "## Modifiability", "NFR-001", "prd.13", "通过 (pass)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("trace --quality md 缺少 %q：\n%s", want, out.String())
		}
	}

	// --quality --format=json 输出合法 JSON 且与 IF-069 一致。
	out.Reset()
	errBuf.Reset()
	if code := traceCmd(dir, []string{"--quality", "--format=json"}, &out, &errBuf); code != ExitOK {
		t.Fatalf("trace --quality --format=json 失败：%d %s", code, errBuf.String())
	}
	var rep app.QualityTreeReport
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil || len(rep.Groups) != 2 {
		t.Fatalf("JSON 解析或分组异常：%v %s", err, out.String())
	}

	// 非法格式返回非 0 退出码并列出支持格式。
	out.Reset()
	errBuf.Reset()
	if code := traceCmd(dir, []string{"--quality", "--format", "xml"}, &out, &errBuf); code == ExitOK || !strings.Contains(errBuf.String(), "md, json") {
		t.Fatalf("非法格式应非 0 且列出支持格式：code=%d err=%s", code, errBuf.String())
	}

	// --format 缺参或未知参数返回 ExitInternal。
	for _, args := range [][]string{{"--quality", "--format"}, {"--quality", "--unknown"}} {
		out.Reset()
		errBuf.Reset()
		if code := traceCmd(dir, args, &out, &errBuf); code != ExitInternal {
			t.Fatalf("args=%v 期望 ExitInternal，实际 %d", args, code)
		}
	}

	// help 输出包含 --quality。
	out.Reset()
	errBuf.Reset()
	if code := Main([]string{"help"}, &out, &errBuf); code != ExitOK || !strings.Contains(out.String(), "--quality") {
		t.Fatalf("help 应包含 --quality：code=%d", code)
	}
}

func TestCheckIntegrationLanguage(t *testing.T) {
	for _, args := range [][]string{
		{"integration", "--lang="},
		{"integration", "--lang", ""},
		{"integration", "--lang", "go", "--platform="},
		{"integration", "--lang", "go", "--platform", ""},
		{"integration", "--lang", "go", "--platform"},
		{"integration", "--platform", "windows"},
		{"collect", "--platform", "windows"},
		{"lint", "--lang", "go", "--platform", "windows"},
		{"--platform", "windows"},
	} {
		var out, errs bytes.Buffer
		if code := check(t.TempDir(), args, &out, &errs); code != ExitInternal {
			t.Fatalf("args=%v got code=%d stderr=%s", args, code, errs.String())
		}
	}
	var out, errs bytes.Buffer
	if code := Main([]string{"help"}, &out, &errs); code != ExitOK || !strings.Contains(out.String(), "--platform") {
		t.Fatalf("help 应包含 --platform：code=%d", code)
	}
}
