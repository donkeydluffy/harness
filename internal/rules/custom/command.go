package custom

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/shell"
	"github.com/donkeydluffy/harness/internal/workspace"
	"os/exec"
	"strings"
	"time"
)

const DefaultTimeout = time.Second * 30

func clipped(s string, limit int) string {
	s = strings.TrimSpace(s)
	chars := []rune(s)
	if limit < 0 && len(chars) > -limit {
		return "…" + string(chars[len(chars)+limit:])
	}
	if limit > 0 && len(chars) > limit {
		return string(chars[:limit]) + "…"
	}
	return s
}
func (r *Rule) execute(s *workspace.Snapshot) []engine.Violation {
	d := r.Def
	fail := func(msg string) []engine.Violation {
		return []engine.Violation{{
			File: workspace.ConfigFile, Line: 1, Msg: "外部命令规则 " + d.ID + " " + msg,
			Fix: "修正命令 " + d.Command + "，使其在超时内以退出码 0 输出违规 JSON 数组（formats.md 第 11 节）"}}
	}
	input, e := model.Export(s.Project)
	if e != nil {
		return fail("无法导出项目模型：" + e.Error())
	}
	duration := DefaultTimeout
	if d.Timeout > 0 {
		duration = time.Second * time.Duration(d.Timeout)
	}
	ctx, end := context.WithTimeout(context.Background(), duration)
	defer end()
	proc := shell.Command(ctx, r.root, d.Command)
	var stderr bytes.Buffer
	proc.Stdin = bytes.NewReader(input)
	proc.Stderr = &stderr
	proc.WaitDelay = time.Second
	output, e := proc.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return fail(fmt.Sprintf("运行超时（%d 秒）", duration/time.Second))
	}
	if e != nil {
		var code *exec.ExitError
		if errors.As(e, &code) {
			return fail(fmt.Sprintf("退出码 %d，标准错误末尾：%s", code.ExitCode(), clipped(stderr.String(), -500)))
		}
		return fail("无法运行：" + e.Error())
	}
	var rows []struct {
		File         string
		Line         int
		Message, Fix string
	}
	decoder := json.NewDecoder(bytes.NewReader(output))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&rows) != nil || rows == nil || decoder.More() {
		return fail("的输出不是合法的违规 JSON 数组，输出开头：" + clipped(string(output), 200))
	}
	var result []engine.Violation
	for _, v := range rows {
		if v.File == "" || v.Message == "" {
			return fail("的输出中有违规缺少 file 或 message，输出开头：" + clipped(string(output), 200))
		}
		result = append(result, engine.Violation{File: v.File, Msg: v.Message, Line: v.Line, Fix: v.Fix})
	}
	return result
}
