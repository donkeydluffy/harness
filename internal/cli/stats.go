package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/metrics"
)

// statsCmd 输出规则统计（IF-045，AC-028-3）。
func statsCmd(root string, args []string, stdout, stderr io.Writer) int {
	days := 30
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--days" && i+1 < len(args):
			n, err := strconv.Atoi(args[i+1])
			if err != nil || n <= 0 {
				fmt.Fprintf(stderr, "harness stats: --days 需要正整数，得到 %q\n", args[i+1])
				return ExitInternal
			}
			days, i = n, i+1
		default:
			fmt.Fprintf(stderr, "harness stats: 未知参数 %q（用法：harness stats [--days N]）\n", args[i])
			return ExitInternal
		}
	}
	app.RegisterRules()
	st, err := metrics.Summarize(root, days, time.Now().UTC())
	if err != nil {
		fmt.Fprintln(stderr, "harness stats: 内部错误：", err)
		return ExitInternal
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# 规则统计（近 %d 天）\n\n| 规则 | 拦截次数 |\n|---|---|\n", days)
	for _, r := range st.Rules {
		fmt.Fprintf(&b, "| %s | %d |\n", r.Rule, r.Blocks)
	}
	if st.FirstPass == nil {
		b.WriteString("\n任务首次检查通过率：无数据\n")
	} else {
		fmt.Fprintf(&b, "\n任务首次检查通过率：%s%%\n", strings.TrimSuffix(strconv.FormatFloat(*st.FirstPass, 'f', 1, 64), ".0"))
	}
	silent := "无"
	if len(st.Silent) > 0 {
		silent = strings.Join(st.Silent, ", ")
	}
	fmt.Fprintf(&b, "\n从未触发的规则：%s\n", silent)
	io.WriteString(stdout, b.String())
	return ExitOK
}
