package cli

import (
	"fmt"
	"io"
	"sort"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/audit"
)

// auditCmd 运行 harness audit deps：联网审计依赖白名单，逐包输出结果（IF-049，AC-026-3）。
// 有未通过的包时退出码为 1；网络错误时退出码为 2，锁文件不变。
func auditCmd(root string, args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] != "deps" {
		fmt.Fprintf(stderr, "harness audit: 用法：harness audit deps\n")
		return ExitInternal
	}
	res, err := app.AuditDeps(root, audit.Fetch)
	if err != nil {
		fmt.Fprintf(stderr, "harness audit deps: %v\n", err)
		return ExitInternal
	}
	if len(res) == 0 {
		fmt.Fprintln(stdout, "依赖白名单 docs/dependencies.md 中没有包")
		return ExitOK
	}
	keys := make([]string, 0, len(res))
	for k := range res {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	failed := 0
	for _, k := range keys {
		a := res[k]
		switch {
		case !a.OK:
			failed++
			fmt.Fprintf(stdout, "未通过 %s：%s\n", k, a.Reason)
		case a.FirstPublished.IsZero():
			fmt.Fprintf(stdout, "通过 %s（包仓库不提供发布时间，冷却期不适用）\n", k)
		default:
			fmt.Fprintf(stdout, "通过 %s（首次发布于 %s）\n", k, a.FirstPublished.Format("2006-01-02"))
		}
	}
	fmt.Fprintf(stdout, "%d 个包，%d 个未通过；结果已写入 harness.lock\n", len(keys), failed)
	if failed > 0 {
		return ExitViolated
	}
	return ExitOK
}
