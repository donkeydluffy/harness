package app

import (
	"fmt"
	"os"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// CheckOptions 是 harness check 的参数（IF-022）。
type CheckOptions struct {
	Rules       []string // 规则编号（含点，如 prd.01）或前缀（如 prd、tasks）；空表示全部
	Commits     string   // 提交范围，如 origin/main..HEAD；为空时检查暂存区
	MessageFile string   // 即将形成的提交的信息文件（commit-msg hook 的参数）
	JSON        bool
	Commands    []string // cli 的全部子命令名（AC-030-2）
}

// Check 加载项目快照并运行选中的规则（IF-022）。
// 返回的 error 表示内部错误（如产物不可读、选择器无效），与"有违规"区分。
//
// harness:IF-022
func Check(root string, opt CheckOptions) (engine.Report, error) {
	registerRules()
	lo := workspace.LoadOptions{CommitRange: opt.Commits, WithSources: true, WithTests: true}
	if opt.MessageFile != "" {
		b, err := os.ReadFile(opt.MessageFile)
		if err != nil {
			return engine.Report{}, fmt.Errorf("读取提交信息：%w", err)
		}
		lo.Message = stripComments(string(b))
	}
	s, err := workspace.Load(root, lo)
	if err != nil {
		return engine.Report{}, err
	}
	s.Commands = opt.Commands
	rawRules := expandPreCommit(s, opt.Rules)
	if len(rawRules) == 0 && s.Config.IsProductMode() {
		rawRules = productModeRules
	}
	sel := selector(rawRules)
	rules, bad := projectRules(s)
	var unknown []string
	for _, u := range sel.Unknown() {
		if !projectSelected(u, rules, bad) {
			unknown = append(unknown, u)
		}
	}
	if len(unknown) > 0 {
		return engine.Report{}, fmt.Errorf("没有匹配的规则：%s（可用规则：%s）",
			strings.Join(unknown, ", "), strings.Join(engine.IDs(), ", "))
	}
	rep := engine.Run(s, sel)
	if len(rep.Errors) > 0 {
		return rep, rep.Errors[0]
	}
	runProject(s, sel, rules, bad, &rep)
	filterBaseline(s, &rep)
	return rep, nil
}

// projectSelected 判断选择器条目是否匹配某条项目规则（含定义有误的规则）。
func projectSelected(item string, rules []engine.Rule, bad []engine.Violation) bool {
	one := selector([]string{item})
	for _, r := range rules {
		if selected(one, r.ID()) {
			return true
		}
	}
	for _, v := range bad {
		if selected(one, v.Rule) {
			return true
		}
	}
	return false
}

// stripComments 去掉提交信息中 git 的注释行（以 # 开头）。
func stripComments(msg string) string {
	var keep []string
	for _, l := range strings.Split(msg, "\n") {
		if !strings.HasPrefix(l, "#") {
			keep = append(keep, l)
		}
	}
	return strings.TrimSpace(strings.Join(keep, "\n"))
}

// docRules 选中只读取产物文档的规则（不需要源码、测试报告、git）。
func docRules() engine.Selector {
	var sel engine.Selector
	for _, id := range engine.IDs() {
		if r, _ := engine.Lookup(id); engine.Needs(r) == 0 {
			sel.IDs = append(sel.IDs, id)
		}
	}
	return sel
}

func run(root string, sel engine.Selector, opt workspace.LoadOptions) (engine.Report, error) {
	s, err := workspace.Load(root, opt)
	if err != nil {
		return engine.Report{}, err
	}
	rep := engine.Run(s, sel)
	if len(rep.Errors) > 0 {
		return rep, rep.Errors[0]
	}
	return rep, nil
}

var (
	preCommitAllRules    = []string{"prd", "qual", "term", "arch.01", "arch.02", "arch.03", "arch.04", "evt.01", "evt.02", "evt.03", "trace", "adr", "debt", "task", "approve"}
	preCommitStage1Rules = []string{"prd", "qual", "term", "approve"}
	preCommitStage2Rules = []string{"prd", "qual", "term", "arch.01", "arch.02", "arch.03", "arch.04", "evt.01", "evt.02", "evt.03", "trace", "adr", "approve"}
	preCommitLockRules   = []string{"approve"}
)

// expandPreCommit 将选择器中的 "pre-commit" 按 git 暂存区所处治理阶段展开为对应规则集：
// 仅暂存 Stage 1（PRD 与 harness.lock）或 Stage 2（架构/ADR 与 harness.lock）时不运行下游覆盖规则，
// 避免同版本新增需求时与 AC-067-1 阶段提交门禁形成死锁；暂存区为空或含任务/源码时保持全套 pre-commit 规则。
func expandPreCommit(s *workspace.Snapshot, rules []string) []string {
	var out []string
	for _, r := range rules {
		if r != "pre-commit" {
			out = append(out, r)
			continue
		}
		out = append(out, preCommitRulesFor(s)...)
	}
	return out
}

func preCommitRulesFor(s *workspace.Snapshot) []string {
	if s.Repo == nil {
		return preCommitAllRules
	}
	staged, err := s.Repo.Staged()
	if err != nil || len(staged) == 0 {
		return preCommitAllRules
	}
	maxStage := 0
	for _, fc := range staged {
		p := fc.Path
		switch {
		case p == "harness.lock" || p == workspace.LockTextsFile:
		case workspace.IsPRDPath(p):
			if maxStage < 1 {
				maxStage = 1
			}
		case (strings.HasPrefix(p, "docs/architecture/") || strings.HasPrefix(p, "docs/adr/")) && strings.HasSuffix(p, ".md"):
			if maxStage < 2 {
				maxStage = 2
			}
		default:
			return preCommitAllRules
		}
	}
	switch maxStage {
	case 0:
		return preCommitLockRules
	case 1:
		return preCommitStage1Rules
	case 2:
		return preCommitStage2Rules
	default:
		return preCommitAllRules
	}
}

func selector(args []string) engine.Selector {
	var sel engine.Selector
	for _, a := range args {
		if strings.Contains(a, ".") {
			sel.IDs = append(sel.IDs, a)
		} else {
			sel.Prefixes = append(sel.Prefixes, a)
		}
	}
	return sel
}
