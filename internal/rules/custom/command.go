package custom

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/shell"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// DefaultTimeout 是外部命令规则的默认超时（AC-046-2）。
const DefaultTimeout = 30 * time.Second

// cmdViolation 是外部命令标准输出中的一条违规（formats.md 第 11 节）。
type cmdViolation struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
	Fix     string `json:"fix"`
}

// command 经 IF-050 把快照的项目模型写入命令的标准输入，解析标准输出的违规数组（AC-046-2，ADR-023）。
// 退出码非 0、超时或输出不合法时返回一条失败，不采信其输出。
func (r *Rule) command(s *workspace.Snapshot) []engine.Violation {
	fail := func(format string, a ...any) []engine.Violation {
		return []engine.Violation{{File: workspace.ConfigFile, Line: 1, Msg: "外部命令规则 " + r.Def.ID + " " + fmt.Sprintf(format, a...),
			Fix: "修正命令 " + r.Def.Command + "，使其在超时内以退出码 0 输出违规 JSON 数组（formats.md 第 11 节）"}}
	}
	in, err := model.Export(s.Project)
	if err != nil {
		return fail("无法导出项目模型：%v", err)
	}
	timeout := DefaultTimeout
	if r.Def.Timeout > 0 {
		timeout = time.Duration(r.Def.Timeout) * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := shell.Command(ctx, r.root, r.Def.Command)
	cmd.Stdin = bytes.NewReader(in)
	cmd.WaitDelay = time.Second
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err = cmd.Run()
	var ee *exec.ExitError
	switch {
	case ctx.Err() == context.DeadlineExceeded:
		return fail("运行超时（%d 秒）", int(timeout/time.Second))
	case errors.As(err, &ee):
		return fail("退出码 %d，标准错误末尾：%s", ee.ExitCode(), tail(errb.String(), 500))
	case err != nil:
		return fail("无法运行：%v", err)
	}
	var vs []cmdViolation
	dec := json.NewDecoder(bytes.NewReader(out.Bytes()))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&vs); err != nil || vs == nil || dec.More() {
		return fail("的输出不是合法的违规 JSON 数组，输出开头：%s", head(out.String(), 200))
	}
	var res []engine.Violation
	for _, v := range vs {
		if v.File == "" || v.Message == "" {
			return fail("的输出中有违规缺少 file 或 message，输出开头：%s", head(out.String(), 200))
		}
		res = append(res, engine.Violation{File: v.File, Line: v.Line, Msg: v.Message, Fix: v.Fix})
	}
	return res
}

func head(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func tail(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return "…" + string(r[len(r)-n:])
	}
	return s
}
