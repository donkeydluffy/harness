package builtin

import (
	"fmt"
	"strings"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// base01：违规基线单向棘轮——当 Git 仓库存在 .harness/baseline.json 时，相对 HEAD 或父提交
// 禁止在无有效已批准 ADR 引用 .harness/baseline.json 的情况下新增违规指纹，仅允许删除收缩（AC-079-2，ADR-049）。
type base01 struct{}

func (base01) Needs() engine.Input { return engine.InputGit }
func (base01) ID() string          { return "base.01" }
func (base01) Covers() []string    { return []string{"AC-079-2"} }
func (base01) Fix() string {
	return "删除新增的违规基线条目并当场修复对应违规（仅允许使用 harness baseline shrink 单向收缩）；如确需例外扩展，先新增并由人批准 Relates 含 .harness/baseline.json 的 ADR"
}

func (base01) Check(s *workspace.Snapshot) []engine.Violation {
	if !sameRepoRoot(s) {
		return nil
	}
	if s.CommitRange != "" {
		return checkBaselineRange(s)
	}
	if s.Baseline == nil {
		return nil
	}
	oldBytes, err := s.Repo.FileAt("HEAD", workspace.BaselineFile)
	if err != nil {
		return nil // 首次创建违规基线，HEAD 中尚无历史基线可对比
	}
	oldBase, err := lock.ParseBaseline(oldBytes)
	if err != nil {
		return nil
	}
	added := diffAddedBaselineEntries(oldBase, s.Baseline)
	if len(added) == 0 || hasBaselineADR(s) {
		return nil
	}
	return []engine.Violation{{
		File: workspace.BaselineFile,
		Line: 1,
		Msg:  fmt.Sprintf("违规基线相对 HEAD 新增了 %d 条违规指纹（%s），且无有效已批准 ADR 引用 %s", len(added), strings.Join(added, ", "), workspace.BaselineFile),
	}}
}

func checkBaselineRange(s *workspace.Snapshot) []engine.Violation {
	commits, err := s.Repo.Commits(s.CommitRange)
	if err != nil {
		return nil
	}
	var out []engine.Violation
	for _, c := range commits {
		changes, err := s.Repo.Changes(c)
		if err != nil {
			continue
		}
		touched := false
		for _, fc := range changes {
			if fc.Path == workspace.BaselineFile {
				touched = true
				break
			}
		}
		if !touched {
			continue
		}
		oldBytes, err := s.Repo.FileAt(c.Hash+"~1", workspace.BaselineFile)
		if err != nil {
			continue // 首次引入基线文件
		}
		curBytes, err := s.Repo.FileAt(c.Hash, workspace.BaselineFile)
		if err != nil {
			continue // 删除基线文件（完全收缩）
		}
		oldBase, err1 := lock.ParseBaseline(oldBytes)
		curBase, err2 := lock.ParseBaseline(curBytes)
		if err1 != nil || err2 != nil {
			continue
		}
		added := diffAddedBaselineEntries(oldBase, curBase)
		if len(added) > 0 && !hasBaselineADR(s) {
			short := c.Hash
			if len(short) > 7 {
				short = short[:7]
			}
			out = append(out, engine.Violation{
				File: workspace.BaselineFile,
				Line: 1,
				Msg:  fmt.Sprintf("提交 %s 在无有效已批准 ADR 支撑下向违规基线新增了 %d 条违规指纹（%s）", short, len(added), strings.Join(added, ", ")),
			})
		}
	}
	return out
}

func diffAddedBaselineEntries(oldBase, curBase *lock.Baseline) []string {
	oldSet := make(map[string]bool, len(oldBase.Entries))
	for _, e := range oldBase.Entries {
		oldSet[e.Rule+"\x00"+e.Fingerprint] = true
	}
	var added []string
	for _, e := range curBase.Entries {
		if !oldSet[e.Rule+"\x00"+e.Fingerprint] {
			added = append(added, e.Rule+":"+e.File)
		}
	}
	return added
}

func hasBaselineADR(s *workspace.Snapshot) bool {
	for _, e := range s.Project.ByKind["ADR"] {
		if effective(e) && contains(e.List("Relates"), workspace.BaselineFile) && adrApproved(s, e.ID) {
			return true
		}
	}
	return false
}
