package gate

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// stageRank 返回路径所属的治理阶段序号：1=PRD、2=架构/ADR、3=任务列表、4=源码；0 表示不受阶段提交门禁约束。
func stageRank(p string) int {
	switch {
	case workspace.IsPRDPath(p):
		return 1
	case (strings.HasPrefix(p, "docs/architecture/") || strings.HasPrefix(p, "docs/adr/")) && strings.HasSuffix(p, ".md"):
		return 2
	case p == "docs/tasks.md":
		return 3
	case strings.HasPrefix(p, "docs/") || strings.HasPrefix(p, ".harness/") || strings.HasPrefix(p, "../") || p == "..":
		return 0
	default:
		if isExemptFromTaskGate(p) {
			return 0
		}
		return 4
	}
}

func stageLabel(rank int) string {
	switch rank {
	case 1:
		return "需求阶段（PRD）"
	case 2:
		return "架构设计阶段（docs/architecture、docs/adr）"
	default:
		return "上游阶段"
	}
}

// isExemptFromTaskGate 判断文件是否为锁文件、项目配置或生成文件，不计入任务未提交源码检查。
func isExemptFromTaskGate(p string) bool {
	if strings.HasPrefix(p, "docs/") || strings.HasPrefix(p, ".harness/") ||
		contains(protectedFiles(), p) || contains(workspace.RegeneratedFiles, p) {
		return true
	}
	for _, a := range workspace.Agents() {
		if a.SkillDir != "" && strings.HasPrefix(p, a.SkillDir+"/") {
			return true
		}
	}
	return false
}

// checkStageCommitGate 校验阶段提交门禁（AC-067-1）：git 仓库中上游阶段文档相对 HEAD 有未提交改动时，
// 拒绝写入下游阶段文档或源码。非 git 仓库或尚无 HEAD 提交时安全跳过。
func checkStageCommitGate(s *workspace.Snapshot, p string) *Decision {
	if s.Repo == nil {
		return nil
	}
	target := stageRank(p)
	if target <= 1 {
		return nil
	}
	diffs, err := projectChanges(s)
	if err != nil {
		return nil
	}
	var prdDirty, archDirty []string
	for _, p := range diffs {
		switch stageRank(p) {
		case 1:
			prdDirty = append(prdDirty, p)
		case 2:
			archDirty = append(archDirty, p)
		}
	}
	if len(prdDirty) > 0 && target > 1 {
		sort.Strings(prdDirty)
		d := deny("gate.write", "上游%s存在未提交改动（%s）；请先批准并提交 PRD 后再写入 %s", stageLabel(1), strings.Join(prdDirty, ", "), p)
		return &d
	}
	if len(archDirty) > 0 && target > 2 {
		sort.Strings(archDirty)
		d := deny("gate.write", "上游%s存在未提交改动（%s）；请先批准并提交架构设计后再写入 %s", stageLabel(2), strings.Join(archDirty, ", "), p)
		return &d
	}
	return nil
}

// checkTasksWriteGate 在写入 docs/tasks.md 时校验任务提交门禁（AC-067-2）：
// 若把某个任务新设为 InProgress，要求工作区不存在相对 HEAD 新标为 Done 的未提交任务，也不存在该任务范围外的未提交源码改动。
func checkTasksWriteGate(s *workspace.Snapshot, content string) *Decision {
	if content == "" {
		return nil
	}
	newDoc, _ := model.ParseMarkdown("docs/tasks.md", []byte(content))
	if newDoc == nil {
		return nil
	}
	wasInProgress := map[string]bool{}
	for _, t := range tasks(s) {
		if t.Fields["Status"] == "InProgress" {
			wasInProgress[t.ID] = true
		}
	}
	var newTasks []*model.Entity
	for _, e := range newDoc.Entities {
		if e.Kind == "T" {
			newTasks = append(newTasks, e)
		}
	}
	graph := approval.WorkspaceTasks(s, newTasks, false)
	if graph.Err != nil {
		d := deny("gate.write", "%s", graph.Err)
		return &d
	}
	headDone := graph.Done
	for _, t := range newTasks {
		if headDone[t.ID] && t.Fields["Status"] != "Done" {
			d := deny("gate.write", "任务 %s 在 HEAD 中已为 Done，禁止改回 %s；如需后续修正请新建任务（如 Kind: fix）", t.ID, t.Fields["Status"])
			return &d
		}
	}
	for _, t := range newTasks {
		if t.Fields["Status"] == "InProgress" && !wasInProgress[t.ID] {
			if d := checkTaskCommitGate(s, newTasks, t); d != nil {
				return d
			}
		}
	}
	return nil
}

// checkTaskCommitGate 校验任务提交门禁（AC-067-2）：
// (1) 工作区存在相对 HEAD 新标为 Done 但尚未提交的任务时拒绝；
// (2) 工作区存在不属于 targetTask.Scope 的未提交源码改动时拒绝。
func checkTaskCommitGate(s *workspace.Snapshot, curTasks []*model.Entity, targetTask *model.Entity) *Decision {
	if targetTask == nil {
		return nil
	}
	graph := approval.WorkspaceTasks(s, curTasks, false)
	if issues := graph.Issues(targetTask.ID); len(issues) > 0 {
		d := deny("gate.write", "%s", issues[0].String())
		return &d
	}
	if s.Repo == nil {
		return nil
	}
	diffs, err := projectChanges(s)
	if err != nil {
		return nil
	}
	headDone := graph.Done
	var uncommittedDone []string
	for _, t := range curTasks {
		if t.ID != targetTask.ID && t.Fields["Status"] == "Done" && !headDone[t.ID] {
			uncommittedDone = append(uncommittedDone, t.ID)
		}
	}
	if len(uncommittedDone) > 0 {
		sort.Strings(uncommittedDone)
		d := deny("gate.write", "工作区存在新标为 Done 但尚未提交的任务（%s）；请先提交已完成任务再开始 %s", strings.Join(uncommittedDone, ", "), targetTask.ID)
		return &d
	}
	scope := targetTask.List("Scope")
	var dirtyOut []string
	for _, p := range diffs {
		if isExemptFromTaskGate(p) {
			continue
		}
		if !workspace.MatchAny(scope, p) {
			dirtyOut = append(dirtyOut, p)
		}
	}
	if len(dirtyOut) > 0 {
		sort.Strings(dirtyOut)
		d := deny("gate.write", "工作区存在不属于任务 %s 文件范围的未提交源码改动（%s）；请先提交上一任务的改动再继续", targetTask.ID, strings.Join(dirtyOut, ", "))
		return &d
	}
	return nil
}

// Git 返回仓库相对路径，阶段和 Scope 使用项目相对路径。
func projectPrefix(s *workspace.Snapshot) (string, error) {
	root, err := filepath.Abs(s.Root)
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	top, err := filepath.EvalSymlinks(s.Repo.Root())
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(top, root)
	if err != nil || rel == "." {
		return "", err
	}
	return filepath.ToSlash(rel) + "/", nil
}

func projectChanges(s *workspace.Snapshot) ([]string, error) {
	prefix, err := projectPrefix(s)
	if err != nil {
		return nil, err
	}
	diffs, err := s.Repo.DiffFiles("HEAD")
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, fc := range diffs {
		if p, ok := strings.CutPrefix(fc.Path, prefix); ok {
			paths = append(paths, p)
		}
	}
	return paths, nil
}

func hasNewlyDoneTask(s *workspace.Snapshot) bool {
	graph := approval.WorkspaceTasks(s, nil, false)
	if graph.Err != nil {
		return true
	}
	headDone := graph.Done
	for _, t := range tasks(s) {
		if t.Fields["Status"] == "Done" && !headDone[t.ID] {
			return true
		}
	}
	if s.Repo != nil {
		prefix, err := projectPrefix(s)
		if err != nil {
			return true
		}
		if b, err := s.Repo.FileAt("", prefix+"docs/tasks.md"); err == nil {
			if d, _ := model.ParseMarkdown("docs/tasks.md", b); d != nil {
				for _, e := range d.Entities {
					if e.Kind == "T" && e.Fields["Status"] == "Done" && !headDone[e.ID] {
						return true
					}
				}
			}
		}
	}
	return false
}

func stage1StopSelector() engine.Selector {
	return engine.Selector{Prefixes: []string{"prd", "qual", "term", "approve"}}
}

func stage2StopSelector() engine.Selector {
	return engine.Selector{
		IDs:      []string{"arch.01", "arch.02", "arch.03", "arch.04", "evt.01", "evt.02", "evt.03"},
		Prefixes: []string{"prd", "qual", "term", "trace", "adr", "approve"},
	}
}

func stage3StopSelector() engine.Selector {
	return engine.Selector{
		IDs: []string{
			"arch.01", "arch.02", "arch.03", "arch.04",
			"evt.01", "evt.02", "evt.03",
			"task.01", "task.02", "task.03", "task.04", "task.05", "task.06", "task.07", "task.09", "task.10",
		},
		Prefixes: []string{"prd", "qual", "term", "trace", "adr", "debt", "approve"},
	}
}

// pendingUpstreamStopSelector 检查工作区存在未提交的 Stage 1/2 改动且其中尚有未批准或失效单位时，
// 优先返回对应的上游阶段文档检查规则集，避免 InProgress 任务期间等待人工审批上游文档时被下游报告阻断。
func pendingUpstreamStopSelector(s *workspace.Snapshot, stage1Dirty, stage2Dirty map[string]bool) (engine.Selector, string, bool) {
	if (len(stage1Dirty) == 0 && len(stage2Dirty) == 0) || s.Project == nil || s.Lock == nil || !s.Lock.ByUnit() || len(s.Lock.Units) == 0 {
		return engine.Selector{}, "", false
	}
	pending1, pending2 := false, false
	for _, st := range approval.Evaluate(s) {
		if st.State == approval.Approved {
			continue
		}
		if stage1Dirty[st.Unit.File] {
			pending1 = true
		}
		if stage2Dirty[st.Unit.File] {
			pending2 = true
		}
	}
	if pending2 {
		return stage2StopSelector(), "架构设计阶段检查", true
	}
	if pending1 {
		return stage1StopSelector(), "需求阶段检查", true
	}
	return engine.Selector{}, "", false
}

// stopSelector 为 gate.stop 选择治理阶段感知的规则集（ADR-039、AC-067-1）：
//  1. 若存在 InProgress 任务但工作区含未提交且尚有待批/失效单位的 Stage 1（PRD）或 Stage 2（架构/ADR .md）改动，
//     优先按对应上游阶段文档规则检查；否则回退全量检查。
//  2. 当不存在 InProgress 任务且 git 工作区相对 HEAD 的非 .harness/ 改动全部属于 Stage 1（PRD）、
//     Stage 2（架构/ADR .md）、Stage 3（docs/tasks.md、docs/debt.md，且无相对 HEAD 新标 Done 的任务）或 harness.lock 时，
//     与 pre-commit 对齐裁剪为对应阶段文档规则；其余情况（工作区干净、非 git 仓库、新标 Done、含源码/其他文件）回退全量检查。
func stopSelector(s *workspace.Snapshot) (engine.Selector, string) {
	if s.Repo == nil {
		return engine.FullCheck(), "全量检查"
	}
	diffs, err := projectChanges(s)
	if err != nil {
		return engine.FullCheck(), "全量检查"
	}
	hasInProg := false
	for _, t := range tasks(s) {
		if t.Fields["Status"] == "InProgress" {
			hasInProg = true
			break
		}
	}
	stage1Dirty := map[string]bool{}
	stage2Dirty := map[string]bool{}
	for _, p := range diffs {
		switch {
		case workspace.IsPRDPath(p):
			stage1Dirty[p] = true
		case (strings.HasPrefix(p, "docs/architecture/") || strings.HasPrefix(p, "docs/adr/")) && strings.HasSuffix(p, ".md"):
			stage2Dirty[p] = true
		}
	}
	if hasInProg {
		if !hasNewlyDoneTask(s) {
			if sel, label, ok := pendingUpstreamStopSelector(s, stage1Dirty, stage2Dirty); ok {
				return sel, label
			}
		}
		return engine.FullCheck(), "全量检查"
	}
	seen := 0
	maxStage := 0
	for _, p := range diffs {
		if strings.HasPrefix(p, ".harness/") {
			continue
		}
		switch {
		case p == "harness.lock":
			seen++
		case workspace.IsPRDPath(p):
			seen++
			if maxStage < 1 {
				maxStage = 1
			}
		case (strings.HasPrefix(p, "docs/architecture/") || strings.HasPrefix(p, "docs/adr/")) && strings.HasSuffix(p, ".md"):
			seen++
			if maxStage < 2 {
				maxStage = 2
			}
		case p == "docs/tasks.md" || p == "docs/debt.md":
			seen++
			if maxStage < 3 {
				maxStage = 3
			}
		default:
			return engine.FullCheck(), "全量检查"
		}
	}
	if seen == 0 {
		return engine.FullCheck(), "全量检查"
	}
	switch maxStage {
	case 0:
		return engine.Selector{Prefixes: []string{"approve"}}, "锁文件阶段检查"
	case 1:
		return stage1StopSelector(), "需求阶段检查"
	case 2:
		return stage2StopSelector(), "架构设计阶段检查"
	case 3:
		if hasNewlyDoneTask(s) {
			return engine.FullCheck(), "全量检查"
		}
		return stage3StopSelector(), "任务规划阶段检查"
	default:
		return engine.FullCheck(), "全量检查"
	}
}
