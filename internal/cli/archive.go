package cli

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/donkeydluffy/harness/internal/app"
)

func archiveCmd(root string, args []string, stdout, stderr io.Writer) int {
	var opt app.ArchiveOptions
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--only-done":
			opt.OnlyDone = true
		case a == "--dry-run":
			opt.DryRun = true
		case a == "--release" || strings.HasPrefix(a, "--release="):
			var raw string
			if strings.Contains(a, "=") {
				_, raw, _ = strings.Cut(a, "=")
			} else {
				if i+1 >= len(args) {
					fmt.Fprintln(stderr, "harness archive: --release 需要正整数参数")
					return ExitInternal
				}
				i++
				raw = args[i]
			}
			n, err := strconv.Atoi(raw)
			if err != nil || n <= 0 {
				fmt.Fprintf(stderr, "harness archive: --release 需要正整数，得到 %q\n", raw)
				return ExitInternal
			}
			opt.Release = n
		default:
			fmt.Fprintf(stderr, "harness archive: 未知参数 %q（用法：harness archive --release <R> [--only-done] [--dry-run]）\n", a)
			return ExitInternal
		}
	}
	if opt.Release <= 0 {
		fmt.Fprintln(stderr, "用法：harness archive --release <R> [--only-done] [--dry-run]")
		return ExitInternal
	}
	res, err := app.Archive(root, opt)
	if err != nil {
		fmt.Fprintln(stderr, "harness archive:", err)
		return ExitViolated
	}
	if len(res.Tasks) == 0 {
		fmt.Fprintf(stdout, "Release <= %d 没有可归档的已完成任务，未修改文件\n", opt.Release)
		return ExitOK
	}
	prefix := "已归档"
	if opt.DryRun {
		prefix = "[dry-run] 拟归档"
	}
	fmt.Fprintf(stdout, "%s %d 个任务至 %s（迁移 %d 条进度记录至 %s）：%s\n",
		prefix, len(res.Tasks), res.TaskArchiveFile, res.ProgressCount, res.ProgressArchiveFile, strings.Join(res.Tasks, ", "))
	return ExitOK
}

func shardCmd(root string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "prd" {
		fmt.Fprintln(stderr, "用法：harness shard prd [--by release|group] [--dry-run] [--force]")
		return ExitInternal
	}
	var opt app.ShardOptions
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--dry-run":
			opt.DryRun = true
		case a == "--force":
			opt.Force = true
		case a == "--by" || strings.HasPrefix(a, "--by="):
			var raw string
			if strings.Contains(a, "=") {
				_, raw, _ = strings.Cut(a, "=")
			} else {
				if i+1 >= len(args) {
					fmt.Fprintln(stderr, "harness shard prd: --by 需要参数（支持：release, group）")
					return ExitInternal
				}
				i++
				raw = args[i]
			}
			if raw != "release" && raw != "group" {
				fmt.Fprintf(stderr, "harness shard prd: 不支持的分片维度 %q，支持：release, group\n", raw)
				return ExitInternal
			}
			opt.By = raw
		default:
			fmt.Fprintf(stderr, "harness shard prd: 未知参数 %q（用法：harness shard prd [--by release|group] [--dry-run] [--force]）\n", a)
			return ExitInternal
		}
	}
	plan, err := app.ShardPRD(root, opt)
	if err != nil {
		fmt.Fprintln(stderr, "harness shard prd:", err)
		return ExitViolated
	}
	if len(plan.Files) == 0 {
		fmt.Fprintln(stdout, "docs/PRD.md 中没有可拆分的功能需求条目，未修改文件")
		return ExitOK
	}
	paths := make([]string, 0, len(plan.Files))
	for p := range plan.Files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	prefix := "已拆分"
	if opt.DryRun {
		prefix = "[dry-run] 拟拆分"
	}
	fmt.Fprintf(stdout, "%s为 %d 个分片文件：\n", prefix, len(paths))
	for _, p := range paths {
		fmt.Fprintf(stdout, "  %s: %s\n", p, strings.Join(plan.Files[p], ", "))
	}
	return ExitOK
}
