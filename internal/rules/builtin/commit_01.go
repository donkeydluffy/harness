package builtin

import (
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// commit01：每个提交恰好一个 Task 尾注，且引用存在的任务；只改产物与锁文件的提交可改用一个 Change 尾注（AC-013-5）；
// 仅改动升级托管资产与状态文件的 harness 升级提交可使用单个 Upgrade 尾注（AC-091-1，ADR-056）。
// 检查暂存区且没有提交信息时不检查。
type commit01 struct{}

func (commit01) Needs() engine.Input { return engine.InputGit }
func (commit01) ID() string          { return "commit.01" }
func (commit01) Covers() []string    { return []string{"AC-013-1", "AC-013-5", "AC-068-7", "AC-091-1"} }
func (commit01) Fix() string {
	return "在提交信息末尾空一行后写一个尾注 Task: T-001，引用任务列表中存在的任务；只改 docs/ 与 harness.lock 的需求提交可改用 Change: CHG-001；仅改升级托管与状态文件的提交可用 Upgrade: <版本>；不相关的改动拆成多个提交"
}

func (commit01) Check(s *workspace.Snapshot) []engine.Violation {
	sets, missing := changeSets(s)
	if missing != nil {
		return []engine.Violation{*missing}
	}
	var out []engine.Violation
	for _, cs := range sets {
		if cs.Commit == nil {
			continue
		}
		ts, chg, up := cs.Commit.Trailers["Task"], cs.Commit.Trailers["Change"], cs.Commit.Trailers["Upgrade"]
		kinds := 0
		if len(ts) > 0 {
			kinds++
		}
		if len(chg) > 0 {
			kinds++
		}
		if len(up) > 0 {
			kinds++
		}
		switch {
		case len(ts) > 0 && len(chg) > 0:
			out = append(out, commitViolation(cs, "", "提交信息同时有 Task 与 Change 尾注，只能用其中一种"))
		case kinds > 1:
			out = append(out, commitViolation(cs, "", "提交信息同时有多种尾注（Task/Change/Upgrade），只能用其中一种"))
		case len(chg) > 1:
			out = append(out, commitViolation(cs, "", "提交信息有 %d 个 Change 尾注（%s），一个提交只能对应一个变更", len(chg), strings.Join(chg, ", ")))
		case len(chg) == 1:
			out = append(out, changeTrailer(s, cs, chg[0])...)
		case len(up) > 1:
			out = append(out, commitViolation(cs, "", "提交信息有 %d 个 Upgrade 尾注（%s），一个提交只能对应一次升级", len(up), strings.Join(up, ", ")))
		case len(up) == 1:
			out = append(out, upgradeTrailer(cs, up[0])...)
		case len(ts) == 0:
			out = append(out, commitViolation(cs, "", "提交信息没有 Task 尾注"))
		case len(ts) > 1:
			out = append(out, commitViolation(cs, "", "提交信息有 %d 个 Task 尾注（%s），一个提交只能对应一个任务", len(ts), strings.Join(ts, ", ")))
		case commitTask(s, cs) == nil:
			if _, archived := archivedTaskByID(s, ts[0]); !archived {
				out = append(out, commitViolation(cs, "", "Task 尾注引用的 %s 不存在", ts[0]))
			}
		}
	}
	return out
}

// upgradeTrailer 校验 Upgrade 尾注：仅允许 harness 升级涉及的托管资产与状态文件，严禁混入业务源码或核心产物（AC-091-1，ADR-056）。
func upgradeTrailer(cs changeSet, ver string) []engine.Violation {
	var out []engine.Violation
	if strings.TrimSpace(ver) == "" {
		out = append(out, commitViolation(cs, "", "Upgrade 尾注缺少目标版本号"))
	}
	for _, f := range cs.Files {
		if !isUpgradeCommitFile(f.Path) {
			out = append(out, commitViolation(cs, f.Path, "带 Upgrade 尾注的提交只能改动升级托管与状态文件，%s 需要关联任务", f.Path))
		}
	}
	return out
}

func isUpgradeCommitFile(p string) bool {
	switch p {
	case workspace.ManifestFile, "harness.lock", workspace.LockTextsFile, ".harness/.gitignore",
		".github/workflows/harness.yml", ".gitlab-ci.yml":
		return true
	}
	if strings.HasPrefix(p, "docs/agents/") && strings.HasSuffix(p, ".md") {
		return true
	}
	for _, a := range workspace.Agents() {
		if p == a.HookConfig || (a.SkillDir != "" && strings.HasPrefix(p, a.SkillDir+"/")) {
			return true
		}
	}
	return false
}

// changeTrailer 校验 Change 尾注：引用变更日志中存在的 CHG，且提交只改动 docs/ 下的产物与锁文件；
// 存在父提交且本次提交修改了 PRD 时，要求该 CHG 在本次提交的变更日志中实际新增或修改（AC-068-7）。
func changeTrailer(s *workspace.Snapshot, cs changeSet, id string) []engine.Violation {
	var out []engine.Violation
	found := false
	for _, c := range s.Project.Changes {
		found = found || c.ID == id
	}
	if !found {
		out = append(out, commitViolation(cs, "", "Change 尾注引用的 %s 不在变更日志中", id))
	}
	var prdFiles []string
	for _, f := range cs.Files {
		if !strings.HasPrefix(f.Path, "docs/") && f.Path != "harness.lock" && f.Path != workspace.LockTextsFile {
			out = append(out, commitViolation(cs, f.Path, "带 Change 尾注的提交只能改动 docs/ 与 harness.lock，%s 需要关联任务", f.Path))
		}
		if workspace.IsPRDPath(f.Path) {
			prdFiles = append(prdFiles, f.Path)
		}
	}
	if found && len(prdFiles) > 0 && cs.Before(workspace.PRDIndex) != nil {
		if !changeModifiedInCommit(cs, prdFiles, id) {
			out = append(out, commitViolation(cs, workspace.PRDIndex, "本次提交修改了 PRD，但 Change 尾注引用的 %s 未在本提交的变更日志中新增或修改", id))
		}
	}
	return out
}

func changeModifiedInCommit(cs changeSet, prdFiles []string, id string) bool {
	rowsFor := func(src []byte) []string {
		d := parseAt(workspace.PRDIndex, src)
		if d == nil {
			return nil
		}
		var rows []string
		for _, t := range d.Tables {
			for _, r := range t.Rows {
				if len(r.Cells) > 0 && strings.TrimSpace(r.Cells[0]) == id {
					rows = append(rows, strings.Join(r.Cells, "|"))
				}
			}
		}
		return rows
	}
	for _, p := range prdFiles {
		before := strings.Join(rowsFor(cs.Before(p)), "\n")
		after := strings.Join(rowsFor(cs.After(p)), "\n")
		if after != "" && after != before {
			return true
		}
	}
	return false
}
