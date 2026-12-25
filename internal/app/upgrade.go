package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/approval"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/workspace"
)

var upgradePostCheckHook func(root string) error // 仅用于单测注入后检异常验证自动回滚

// UpgradeOptions 控制项目平滑升级与只读预演参数（IF-092，ADR-054、ADR-055、ADR-056）。
type UpgradeOptions struct {
	DryRun, Diff, ForceManaged, AllowDirty, HooksOnly, Commit bool
	Binary, Version, CIVersion, ConflictStrategy              string
}

// MigrationItem 描述单条幂等状态迁移的探测或执行状态（IF-092）。
type MigrationItem struct {
	ID     string `json:"id"`
	Target string `json:"target"`
	Action string `json:"action"` // needed / applied / noop
	Detail string `json:"detail"`
}

// UpgradeResult 是项目平滑升级或预演的结构化结果（IF-092）。
type UpgradeResult struct {
	Guidance    []GuidanceItem           `json:"guidance,omitempty"`
	Bootstrap   bool                     `json:"bootstrap"`
	DryRun      bool                     `json:"dryRun"`
	Applied     bool                     `json:"applied"`
	RolledBack  bool                     `json:"rolledBack,omitempty"`
	BackupDir   string                   `json:"backupDir,omitempty"`
	CommitHash  string                   `json:"commitHash,omitempty"`
	FromVersion string                   `json:"fromVersion,omitempty"`
	ToVersion   string                   `json:"toVersion"`
	Actions     []scaffold.ManagedAction `json:"actions"`
	Migrations  []MigrationItem          `json:"migrations"`
	Conflicts   []string                 `json:"conflicts,omitempty"`
	StaleDelta  []string                 `json:"staleDelta,omitempty"`
}

// UpgradeConflictError 表示存在被用户修改过的托管文件冲突，未覆盖原文件（AC-089-2/E1）。
type UpgradeConflictError struct{ Paths []string }

func (e *UpgradeConflictError) Error() string {
	return fmt.Sprintf("检测到 %d 个托管文件冲突（未覆盖原文件，已写出 .harness-new 旁路参考文件）：%s；请核对差异后显式运行 harness upgrade --force-managed 收敛", len(e.Paths), strings.Join(e.Paths, ", "))
}

// DirtyWorktreeError 表示 Git 工作区存在未提交改动且未传 --allow-dirty（AC-089-3/E1）。
type DirtyWorktreeError struct{ Files []string }

func (e *DirtyWorktreeError) Error() string {
	return fmt.Sprintf("Git 工作区存在未提交改动（%s），请先提交或暂存后再运行 harness upgrade，或显式传入 --allow-dirty", strings.Join(e.Files, ", "))
}

// ApprovalRegressionError 表示升级后检发现新增意外失效批准单位并已自动回滚（AC-089-3/E1）。
type ApprovalRegressionError struct{ Units []string }

func (e *ApprovalRegressionError) Error() string {
	return fmt.Sprintf("升级后审批不变量守卫失败：检测到新增失效批准单位（%s），已自动从备份快照全量回滚", strings.Join(e.Units, ", "))
}

// PlanUpgrade 严格只读规划升级内容：执行版本漂移守卫、托管资产四态规划与状态迁移探测（IF-092）。
func PlanUpgrade(root string, opt UpgradeOptions) (UpgradeResult, error) {
	_, res, err := planUpgradeInternal(root, opt)
	if err != nil {
		return UpgradeResult{}, err
	}
	res.DryRun = true
	return res, nil
}

func planUpgradeInternal(root string, opt UpgradeOptions) (*scaffold.ManagedPlan, UpgradeResult, error) {
	if err := workspace.CheckVersionCompatFor(root, opt.Version); err != nil {
		return nil, UpgradeResult{}, err
	}
	plan, err := scaffold.PlanManaged(root, scaffold.PlanOptions{
		Binary: opt.Binary, Version: opt.Version, CIVersion: opt.CIVersion, HooksOnly: opt.HooksOnly, ForceManaged: opt.ForceManaged, ConflictStrategy: opt.ConflictStrategy,
	})
	if err != nil {
		return nil, UpgradeResult{}, err
	}
	var conflicts []string
	for _, a := range plan.Actions {
		if a.Action == scaffold.ActionConflict {
			label := a.Path
			if len(a.ConflictLines) > 0 {
				label += " (" + strings.Join(a.ConflictLines, ",") + ")"
			}
			conflicts = append(conflicts, label)
		}
	}
	var migs []MigrationItem
	if !opt.HooksOnly {
		if migs, err = detectMigrations(root); err != nil {
			return nil, UpgradeResult{}, err
		}
	}
	var guidance []GuidanceItem
	if !opt.HooksOnly {
		guidance = upgradeGuidance(root, plan)
	}
	return plan, UpgradeResult{
		Guidance:  guidance,
		Bootstrap: plan.Bootstrap, DryRun: opt.DryRun, FromVersion: plan.FromVersion, ToVersion: plan.ToVersion,
		Actions: plan.Actions, Migrations: migs, Conflicts: conflicts,
	}, nil
}

// Upgrade 执行项目平滑升级事务（IF-092，AC-089-1 ~ AC-089-4）。
//
// harness:IF-092
func Upgrade(root string, opt UpgradeOptions) (UpgradeResult, error) {
	plan, res, err := planUpgradeInternal(root, opt)
	if !opt.DryRun && errors.Is(err, lock.ErrApprovalBusy) {
		if e := recoverForWrite(root); e != nil {
			return res, e
		}
		plan, res, err = planUpgradeInternal(root, opt)
	}
	if err != nil || opt.DryRun {
		return res, err
	}
	beforeSnap, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return res, err
	}
	if opt.Commit && opt.HooksOnly {
		return res, errors.New("--hooks-only 仅同步本机未入库的 .git/hooks，不能与 --commit 同时使用")
	}
	if opt.Commit && beforeSnap.Repo == nil {
		return res, errors.New("--commit 需要有效的 Git 仓库")
	}
	if (!opt.AllowDirty && !opt.HooksOnly) || opt.Commit {
		if dirty := dirtyWorktreeFiles(beforeSnap); len(dirty) > 0 {
			return res, &DirtyWorktreeError{Files: dirty}
		}
	}
	if err := prevalidatePlannedContents(plan.Actions); err != nil {
		return res, err
	}
	if len(res.Conflicts) > 0 && !opt.ForceManaged {
		for _, a := range plan.Actions {
			if a.Action == scaffold.ActionConflict && a.SidecarPath != "" {
				if err := writeFileAtomic(filepath.Join(root, filepath.FromSlash(a.SidecarPath)), a.Content, 0o644); err != nil {
					return res, fmt.Errorf("写出旁路参考文件 %s：%w", a.SidecarPath, err)
				}
			}
		}
		return res, &UpgradeConflictError{Paths: res.Conflicts}
	}
	if isUpgradeNoop(root, plan, res, opt) {
		return res, nil
	}
	beforeApproved, beforeStale := sampleApprovalStates(beforeSnap)
	ts, backupDir, err := createBackup(root, collectTouchedPaths(plan, res, opt))
	if err != nil {
		return res, fmt.Errorf("创建升级备份快照：%w", err)
	}
	res.BackupDir = filepath.ToSlash(filepath.Join(upgradeBackupsDir, ts))
	if applyErr := applyUpgradeTx(root, beforeSnap, plan, &res, opt, beforeApproved, beforeStale); applyErr != nil {
		if rbErr := restoreBackupDir(root, backupDir); rbErr != nil {
			return res, fmt.Errorf("%w（自动回滚失败：%v）", applyErr, rbErr)
		}
		res.RolledBack, res.Applied = true, false
		return res, applyErr
	}
	res.Applied = true
	return res, nil
}

// RollbackUpgrade 从 .harness/backups/ 指定时间戳（空时取最新快照）全量恢复升级前状态（IF-092，AC-089-3/N2）。
func RollbackUpgrade(root, timestamp string) (string, error) {
	base, ts := filepath.Join(root, filepath.FromSlash(upgradeBackupsDir)), strings.TrimSpace(timestamp)
	if ts != "" {
		if strings.ContainsAny(ts, `/\`) || strings.Contains(ts, "..") {
			return "", fmt.Errorf("非法回滚时间戳 %q", ts)
		}
	} else {
		entries, err := os.ReadDir(base)
		if err != nil {
			return "", fmt.Errorf("未找到任何升级备份快照：%w", err)
		}
		var names []string
		for _, e := range entries {
			if _, serr := os.Stat(filepath.Join(base, e.Name(), "receipt.json")); e.IsDir() && serr == nil {
				names = append(names, e.Name())
			}
		}
		if len(names) == 0 {
			return "", errors.New("未找到任何可用的升级备份快照")
		}
		sort.Strings(names)
		ts = names[len(names)-1]
	}
	return ts, restoreBackupDir(root, filepath.Join(base, ts))
}

func applyUpgradeTx(root string, beforeSnap *workspace.Snapshot, plan *scaffold.ManagedPlan, res *UpgradeResult, opt UpgradeOptions, beforeApproved, beforeStale map[string]bool) error {
	for _, a := range plan.Actions {
		abs := filepath.Join(root, filepath.FromSlash(a.Path))
		switch a.Action {
		case scaffold.ActionCreate, scaffold.ActionUpdate, scaffold.ActionMerge:
			mode := a.Mode
			if mode == 0 {
				mode = 0o644
			}
			if err := writeFileAtomic(abs, a.Content, mode); err != nil {
				return fmt.Errorf("写入 %s：%w", a.Path, err)
			}
		case scaffold.ActionPrune:
			if err := os.Remove(abs); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("清理废弃文件 %s：%w", a.Path, err)
			}
		}
	}
	if !opt.HooksOnly {
		for i := range res.Migrations {
			if res.Migrations[i].Action != "needed" {
				continue
			}
			var err error
			if res.Migrations[i].ID == "lock-v1-v2-to-v3" {
				err = migrateLockToV3(root, filepath.Join(root, res.BackupDir))
			} else if res.Migrations[i].ID == "harness-gitignore-sync" {
				err = syncHarnessGitignore(root)
			}
			if err != nil {
				return err
			}
			res.Migrations[i].Action = "applied"
		}
		if head := beforeSnap.HeadCommit(); head != "" && head != "none" {
			plan.NextManifest.LastUpgradeCommit = head
		}
		if err := plan.NextManifest.WriteManifest(filepath.Join(root, filepath.FromSlash(lock.ManifestFile))); err != nil {
			return fmt.Errorf("写入升级清单：%w", err)
		}
	}
	if upgradePostCheckHook != nil {
		if err := upgradePostCheckHook(root); err != nil {
			return err
		}
	}
	if opt.HooksOnly {
		return nil
	}
	afterSnap, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return fmt.Errorf("升级后重载工作区失败：%w", err)
	}
	_, afterStale := sampleApprovalStates(afterSnap)
	var delta []string
	for id := range afterStale {
		if beforeApproved[id] || !beforeStale[id] {
			delta = append(delta, id)
		}
	}
	sort.Strings(delta)
	if len(delta) > 0 {
		res.StaleDelta = delta
		return &ApprovalRegressionError{Units: delta}
	}
	if opt.Commit {
		hash, err := commitUpgradeChanges(root, plan, res)
		if err != nil {
			return err
		}
		res.CommitHash = hash
	}
	return nil
}

// UpgradeCommitError 表示 --commit 在执行真实 git 提交钩子时被拒绝（AC-091-1/E1）。
type UpgradeCommitError struct{ Cause error }

func (e *UpgradeCommitError) Error() string {
	return fmt.Sprintf("创建升级提交失败（已自动回滚并保持提交历史不变）：%v", e.Cause)
}

func (e *UpgradeCommitError) Unwrap() error { return e.Cause }

func commitUpgradeChanges(root string, plan *scaffold.ManagedPlan, res *UpgradeResult) (string, error) {
	paths := collectCommitPaths(root, plan, res)
	if len(paths) == 0 {
		return "", nil
	}
	addArgs := append([]string{"add", "-A", "--"}, paths...)
	if out, err := gitCmd(root, addArgs...); err != nil {
		return "", &UpgradeCommitError{Cause: fmt.Errorf("git add 失败：%v（%s）", err, strings.TrimSpace(string(out)))}
	}
	if _, err := gitCmd(root, "diff", "--cached", "--quiet"); err == nil {
		return "", nil // 无实质入库改动，不创建空提交（AC-091-1/B1）
	}
	subject := fmt.Sprintf("chore(harness): upgrade managed assets (to %s)", res.ToVersion)
	if strings.TrimSpace(res.FromVersion) != "" {
		subject = fmt.Sprintf("chore(harness): upgrade managed assets (%s -> %s)", res.FromVersion, res.ToVersion)
	}
	trailer := "Upgrade: " + res.ToVersion
	if out, err := gitCmd(root, "commit", "-m", subject, "-m", trailer); err != nil {
		_, _ = gitCmd(root, "reset", "-q", "HEAD")
		return "", &UpgradeCommitError{Cause: fmt.Errorf("%v\n%s", err, strings.TrimSpace(string(out)))}
	}
	rev, err := gitCmd(root, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(rev)), nil
}

func collectCommitPaths(root string, plan *scaffold.ManagedPlan, res *UpgradeResult) []string {
	seen := map[string]bool{}
	for _, a := range plan.Actions {
		if (a.Action == scaffold.ActionCreate || a.Action == scaffold.ActionUpdate || a.Action == scaffold.ActionMerge || a.Action == scaffold.ActionPrune) &&
			!strings.HasPrefix(a.Path, ".git/hooks/") {
			seen[filepath.ToSlash(a.Path)] = true
		}
	}
	seen[lock.ManifestFile] = true
	for _, m := range res.Migrations {
		if m.Action != "applied" {
			continue
		}
		if m.ID == "lock-v1-v2-to-v3" {
			seen[lock.File] = true
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(lock.TextStoreFile))); err == nil {
				seen[lock.TextStoreFile] = true
			}
		} else {
			seen[filepath.ToSlash(m.Target)] = true
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		// 跳过被 .gitignore 显式忽略的文件（如 .harness/.gitignore 自身）
		if _, err := gitCmd(root, "check-ignore", "-q", "--", p); err == nil {
			continue
		}
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func gitCmd(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	return cmd.CombinedOutput()
}

func detectMigrations(root string) ([]MigrationItem, error) {
	lockItem := MigrationItem{ID: "lock-v1-v2-to-v3", Target: lock.File, Action: "noop", Detail: "锁文件已是 v3 或尚未创建"}
	if _, err := os.Stat(filepath.Join(root, lock.File)); err == nil {
		lk, err := lock.Read(filepath.Join(root, lock.File))
		if err != nil {
			return nil, err
		}
		_, textErr := os.Stat(filepath.Join(root, filepath.FromSlash(lock.TextStoreFile)))
		if lk.Version < lock.SlimVersion || (len(lk.Units) > 0 && errors.Is(textErr, fs.ErrNotExist)) {
			lockItem.Action = "needed"
			lockItem.Detail = fmt.Sprintf("升级 harness.lock（v%d -> v%d）并同步 %s", lk.Version, lock.SlimVersion, lock.TextStoreFile)
		}
	}
	giItem := MigrationItem{ID: "harness-gitignore-sync", Target: ".harness/.gitignore", Action: "noop", Detail: ".harness/.gitignore 已包含全部本地运行忽略项"}
	if missing := missingGitignoreLines(filepath.Join(root, ".harness", ".gitignore")); len(missing) > 0 {
		giItem.Action, giItem.Detail = "needed", "补齐忽略项："+strings.Join(missing, ", ")
	}
	return []MigrationItem{lockItem, giItem}, nil
}

func migrateLockToV3(root, backup string) error {
	return lock.UpdateApproval(root, "upgrade", func(l *lock.Lock) (bool, error) {
		s, e := workspace.Load(root, workspace.LoadOptions{Current: l})
		if e != nil {
			return false, e
		}
		if !l.ByUnit() {
			migrate(s, l)
		}
		for id := range s.ArchivedTasks {
			trimArchived(l, id)
		}
		l.Version = lock.SlimVersion
		return true, lock.RecordUpgrade(root, backup, l)
	})
}

func dirtyWorktreeFiles(s *workspace.Snapshot) []string {
	if s == nil || s.Repo == nil {
		return nil
	}
	diffs, err := s.Repo.DiffFiles("HEAD")
	if err != nil {
		return nil
	}
	var out []string
	for _, fc := range diffs {
		if p := filepath.ToSlash(strings.TrimSpace(fc.Path)); p != "" && !strings.HasPrefix(p, upgradeBackupsDir+"/") {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

func prevalidatePlannedContents(actions []scaffold.ManagedAction) error {
	for _, a := range actions {
		if a.Action != scaffold.ActionCreate && a.Action != scaffold.ActionUpdate && a.Action != scaffold.ActionMerge {
			continue
		}
		switch strings.ToLower(filepath.Ext(a.Path)) {
		case ".json":
			if !json.Valid(a.Content) {
				return fmt.Errorf("内存预校验失败：%s 不是合法 JSON", a.Path)
			}
		case ".yml", ".yaml":
			if len(bytes.TrimSpace(a.Content)) == 0 || bytes.IndexByte(a.Content, 0) >= 0 {
				return fmt.Errorf("内存预校验失败：%s 不是合法 YAML 文本", a.Path)
			}
		}
	}
	return nil
}

func isUpgradeNoop(root string, plan *scaffold.ManagedPlan, res UpgradeResult, opt UpgradeOptions) bool {
	for _, a := range plan.Actions {
		if a.Action == scaffold.ActionCreate || a.Action == scaffold.ActionUpdate || a.Action == scaffold.ActionMerge || a.Action == scaffold.ActionPrune {
			return false
		}
	}
	for _, m := range res.Migrations {
		if m.Action == "needed" {
			return false
		}
	}
	if opt.HooksOnly {
		return true
	}
	cur, err := lock.ReadManifest(filepath.Join(root, filepath.FromSlash(lock.ManifestFile)))
	return !res.Bootstrap && err == nil && cur != nil && cur.HarnessVersion == plan.NextManifest.HarnessVersion &&
		cur.MinHarnessVersion == plan.NextManifest.MinHarnessVersion && len(cur.Managed) == len(plan.NextManifest.Managed)
}

func sampleApprovalStates(s *workspace.Snapshot) (approved, stale map[string]bool) {
	approved, stale = map[string]bool{}, map[string]bool{}
	if s == nil || s.Lock == nil || !s.Lock.ByUnit() {
		return approved, stale
	}
	for id, st := range approval.Evaluate(s) {
		if st.State == approval.Approved {
			approved[id] = true
		} else if st.State == approval.Stale {
			stale[id] = true
		}
	}
	return approved, stale
}

func collectTouchedPaths(plan *scaffold.ManagedPlan, res UpgradeResult, opt UpgradeOptions) []string {
	seen := map[string]bool{}
	for _, a := range plan.Actions {
		if a.Action == scaffold.ActionCreate || a.Action == scaffold.ActionUpdate || a.Action == scaffold.ActionMerge || a.Action == scaffold.ActionPrune {
			seen[filepath.ToSlash(a.Path)] = true
		}
	}
	if !opt.HooksOnly {
		seen[lock.ManifestFile] = true
		for _, m := range res.Migrations {
			if m.Action == "needed" {
				seen[filepath.ToSlash(m.Target)] = true
				if m.ID == "lock-v1-v2-to-v3" {
					seen[lock.TextStoreFile] = true
				}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}
