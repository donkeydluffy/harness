package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/version"
)

// initCmd：harness init --lang <语言列表> [--agent <代理列表>] [--ci github|gitlab] [--ci-version <版本>] [--ui]。
func initCmd(root string, args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("init", flag.ContinueOnError)
	fl.SetOutput(stderr)
	langs := fl.String("lang", "", "项目语言，逗号分隔（"+strings.Join(scaffold.Languages(), ", ")+"）")
	agents := fl.String("agent", "claudecode", "编程代理，逗号分隔")
	ci := fl.String("ci", "", "CI 配置模板：github（默认）或 gitlab")
	ciVersion := fl.String("ci-version", "", "CI 中固定的 harness 发布版本（默认为当前版本；从源码构建时必须指定）")
	ui := fl.Bool("ui", false, "另写设计 token 骨架 design/tokens.json 并生成 CSS 变量与 Tailwind 主题（AC-015-4）")
	if err := fl.Parse(args); err != nil {
		return ExitInternal
	}
	res, err := app.Init(root, scaffold.InitOptions{Languages: split(*langs), Agents: split(*agents), CI: *ci,
		Version: version.Current(), CIVersion: *ciVersion})
	for _, p := range res.Written {
		fmt.Fprintln(stdout, "写入", p)
	}
	for _, p := range res.Skipped {
		fmt.Fprintln(stdout, "跳过", p, "（已存在且内容不同，未覆盖）")
	}
	if err != nil {
		var ue *scaffold.UnsupportedError
		var ve *scaffold.VersionError
		if errors.As(err, &ue) || errors.As(err, &ve) {
			fmt.Fprintln(stderr, "harness init:", err)
			return ExitViolated
		}
		fmt.Fprintln(stderr, "harness init:", err)
		return ExitInternal
	}
	if _, ok := scaffold.GitHooksDir(root); !ok {
		fmt.Fprintln(stdout, "不是 git 仓库（或 .git 不是目录），跳过 git hook 安装；git init 后重新运行 harness init 安装")
	}
	fmt.Fprintf(stdout, "写入 %d 个文件，跳过 %d 个\n", len(res.Written), len(res.Skipped))
	if *ui {
		return uiBuild(root, true, stdout, stderr)
	}
	return ExitOK
}

func split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
