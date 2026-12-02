package builtin

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// mutation01：mutation 报告中工具退出码非 0 的结果与 Skipped 输出为告警，不影响退出码；
// 相对基线没有改动的源文件时输出说明；报告不存在时不报告（AC-023-1、AC-023-2）。
type mutation01 struct{}

func (mutation01) ID() string          { return "mutation.01" }
func (mutation01) Covers() []string    { return []string{"AC-023-1", "AC-023-2"} }
func (mutation01) Needs() engine.Input { return engine.InputSources }
func (mutation01) Fix() string {
	return "查看存活的变异体，为改动的代码补充能区分变异的断言；需要时安装对应语言的变异测试工具后重新运行 harness check mutation"
}

func (mutation01) Check(s *workspace.Snapshot) []engine.Violation {
	r, err := testreport.ReadMutation(filepath.Join(s.Root, testreport.MutationFile))
	if err != nil {
		return []engine.Violation{{File: testreport.MutationFile, Line: 1, Msg: "mutation 报告无法读取：" + err.Error()}}
	}
	if r == nil {
		return nil
	}
	warn := func(msg string) engine.Violation {
		return engine.Violation{File: testreport.MutationFile, Line: 1, Warn: true, Msg: msg}
	}
	var out []engine.Violation
	if len(r.Results) == 0 && len(r.Skipped) == 0 {
		out = append(out, warn("相对基线没有改动的源文件，未运行变异测试"))
	}
	for _, res := range r.Results {
		if res.Exit != 0 {
			out = append(out, warn(fmt.Sprintf("变异测试（%s）退出码 %d，文件：%s；输出的最后几行：\n%s",
				res.Language, res.Exit, strings.Join(res.Files, " "), strings.Join(res.Output, "\n"))))
		}
	}
	for _, sk := range r.Skipped {
		out = append(out, warn("变异测试跳过 "+sk))
	}
	return out
}
