package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/version"
)

const upgradeUsage = "用法：harness upgrade [--dry-run] [--diff] [--json] [--conflict merge|sidecar] [--commit] [--force-managed] [--allow-dirty] [--hooks-only] [--rollback [时间戳]] [--ci-version <版本>] [--yes]"

// upgradeCmd 执行项目离线平滑升级、只读预演或备份回滚（FR-089，IF-092，ADR-054）。
func upgradeCmd(root string, args []string, stdout, stderr io.Writer) int {
	var (
		opt        = app.UpgradeOptions{Version: version.Current()}
		asJSON     bool
		doRollback bool
		rollbackTS string
	)
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--dry-run" || a == "--dry-run=true":
			opt.DryRun = true
		case a == "--dry-run=false":
			opt.DryRun = false
		case a == "--diff":
			opt.Diff = true
		case a == "--json":
			asJSON = true
		case a == "--force-managed":
			opt.ForceManaged = true
		case a == "--allow-dirty":
			opt.AllowDirty = true
		case a == "--hooks-only":
			opt.HooksOnly = true
		case a == "--commit":
			opt.Commit = true
		case a == "--yes" || a == "-y":
			// 预留非交互确认参数，默认命令行显式执行即确认
		case a == "--rollback":
			doRollback = true
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				rollbackTS = args[i]
			}
		case strings.HasPrefix(a, "--rollback="):
			doRollback = true
			rollbackTS = strings.TrimPrefix(a, "--rollback=")
		case a == "--conflict":
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "harness upgrade: --conflict 需要参数（%s）\n", upgradeUsage)
				return ExitInternal
			}
			i++
			opt.ConflictStrategy = args[i]
		case strings.HasPrefix(a, "--conflict="):
			opt.ConflictStrategy = strings.TrimPrefix(a, "--conflict=")
		case a == "--ci-version":
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "harness upgrade: --ci-version 需要参数（%s）\n", upgradeUsage)
				return ExitInternal
			}
			i++
			opt.CIVersion = args[i]
		case strings.HasPrefix(a, "--ci-version="):
			opt.CIVersion = strings.TrimPrefix(a, "--ci-version=")
		default:
			fmt.Fprintf(stderr, "harness upgrade: 未知参数 %q（%s）\n", a, upgradeUsage)
			return ExitInternal
		}
	}

	if opt.ConflictStrategy != "" && opt.ConflictStrategy != "merge" && opt.ConflictStrategy != "sidecar" {
		fmt.Fprintf(stderr, "harness upgrade: 不支持的 --conflict 策略 %q（支持 merge、sidecar；%s）\n", opt.ConflictStrategy, upgradeUsage)
		return ExitInternal
	}
	if doRollback {
		ts, err := app.RollbackUpgrade(root, rollbackTS)
		if err != nil {
			fmt.Fprintln(stderr, "harness upgrade:", err)
			return ExitViolated
		}
		if asJSON {
			writeJSON(stdout, map[string]any{"rolledBack": true, "timestamp": ts})
		} else {
			fmt.Fprintf(stdout, "已从备份快照 %s 恢复升级前状态\n", ts)
		}
		return ExitOK
	}

	res, err := app.Upgrade(root, opt)
	if len(res.Actions) > 0 || res.ToVersion != "" {
		if asJSON {
			writeJSON(stdout, res)
		} else {
			writeUpgradeText(stdout, res, opt.Diff)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "harness upgrade:", err)
		return upgradeErrorCode(err)
	}
	return ExitOK
}

func upgradeErrorCode(err error) int {
	var (
		confErr   *app.UpgradeConflictError
		dirtyErr  *app.DirtyWorktreeError
		regErr    *app.ApprovalRegressionError
		commitErr *app.UpgradeCommitError
		verErr    *scaffold.VersionError
		unsupErr  *scaffold.UnsupportedError
	)
	if errors.As(err, &confErr) || errors.As(err, &dirtyErr) || errors.As(err, &regErr) ||
		errors.As(err, &commitErr) || errors.As(err, &verErr) || errors.As(err, &unsupErr) ||
		strings.Contains(err.Error(), "brew upgrade harness") {
		return ExitViolated
	}
	return ExitInternal
}

func writeJSON(w io.Writer, v any) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeUpgradeText(w io.Writer, res app.UpgradeResult, showDiff bool) {
	title := "项目平滑升级"
	if res.DryRun {
		title = "项目平滑升级预演（只读，未写入磁盘）"
	}
	from := res.FromVersion
	if from == "" {
		from = "unknown"
	}
	modeTag := ""
	if res.Bootstrap {
		modeTag = " [冷启动建档]"
	}
	fmt.Fprintf(w, "# %s%s（%s -> %s）\n", title, modeTag, from, res.ToVersion)
	for _, item := range res.Guidance {
		fmt.Fprintf(w, "保留项目指引 %s，请核对%s。升级成功后参考 %s，遇到冲突请先核对旁路文件。\n", item.Path, item.Topic, item.Skill)
	}
	counts := map[scaffold.ActionKind]int{}
	for _, a := range res.Actions {
		counts[a.Action]++
		if a.Action == scaffold.ActionSync {
			continue
		}
		line := fmt.Sprintf("- [%s] %s", strings.ToUpper(string(a.Action)), a.Path)
		if len(a.ConflictLines) > 0 {
			line += fmt.Sprintf("（冲突行：%s）", strings.Join(a.ConflictLines, ", "))
		}
		if a.SidecarPath != "" {
			line += fmt.Sprintf("（旁路参考：%s）", a.SidecarPath)
		}
		if a.MergeSummary != "" {
			line += " — " + a.MergeSummary
		}
		fmt.Fprintln(w, line)
		if showDiff && a.Diff != "" {
			for _, dl := range strings.Split(strings.TrimRight(a.Diff, "\n"), "\n") {
				fmt.Fprintln(w, "    "+dl)
			}
		}
	}
	fmt.Fprintf(w, "汇总：create=%d update=%d merge=%d sync=%d conflict=%d prune=%d orphan=%d\n",
		counts[scaffold.ActionCreate], counts[scaffold.ActionUpdate], counts[scaffold.ActionMerge], counts[scaffold.ActionSync],
		counts[scaffold.ActionConflict], counts[scaffold.ActionPrune], counts[scaffold.ActionOrphan])
	for _, m := range res.Migrations {
		if m.Action != "noop" {
			fmt.Fprintf(w, "- [MIGRATE:%s] %s: %s\n", strings.ToUpper(m.Action), m.ID, m.Detail)
		}
	}
	if res.Applied && res.BackupDir != "" {
		fmt.Fprintf(w, "升级完成，备份快照：%s（如需回退可运行 harness upgrade --rollback）\n", res.BackupDir)
		if res.CommitHash != "" {
			fmt.Fprintf(w, "已创建规范升级提交：%s\n", res.CommitHash)
		}
	} else if !res.DryRun && !res.Applied && len(res.Conflicts) == 0 && !res.RolledBack {
		fmt.Fprintln(w, "全部托管资产与状态已收敛，无需写入。")
	}
}
