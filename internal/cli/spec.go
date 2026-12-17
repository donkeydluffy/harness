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

func parseOutFlag(cmd string, args []string, stderr io.Writer) (string, bool) {
	out := ""
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--out":
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "%s: --out 需要路径参数\n", cmd)
				return "", false
			}
			i++
			out = args[i]
		case strings.HasPrefix(a, "--out="):
			out = strings.TrimPrefix(a, "--out=")
		default:
			fmt.Fprintf(stderr, "%s: 未知参数 %q\n", cmd, a)
			return "", false
		}
	}
	return out, true
}

// initWithModeCmd 扩展 harness init 支持 --mode product（AC-080-1），未指定 --mode 时直接委托既有 initCmd。
func initWithModeCmd(root string, args []string, stdout, stderr io.Writer) int {
	hasMode := false
	for _, a := range args {
		if a == "--mode" || a == "-mode" || strings.HasPrefix(a, "--mode=") || strings.HasPrefix(a, "-mode=") {
			hasMode = true
			break
		}
	}
	if !hasMode {
		return initCmd(root, args, stdout, stderr)
	}
	fl := flag.NewFlagSet("init", flag.ContinueOnError)
	fl.SetOutput(stderr)
	mode, langs, agents := fl.String("mode", "", ""), fl.String("lang", "", ""), fl.String("agent", "claudecode", "")
	ci, ciVersion, ui := fl.String("ci", "", ""), fl.String("ci-version", "", ""), fl.Bool("ui", false, "")
	if err := fl.Parse(args); err != nil {
		return ExitInternal
	}
	m := strings.TrimSpace(*mode)
	if m != "" && m != "product" {
		fmt.Fprintf(stderr, "harness init: 不支持的模式 %q，支持：product\n", m)
		return ExitInternal
	}
	res, err := app.Init(root, scaffold.InitOptions{Mode: m, Languages: split(*langs), Agents: split(*agents), CI: *ci, Version: version.Current(), CIVersion: *ciVersion})
	for _, p := range res.Written {
		fmt.Fprintln(stdout, "写入", p)
	}
	for _, p := range res.Skipped {
		fmt.Fprintln(stdout, "跳过", p, "（已存在且内容不同，未覆盖）")
	}
	if err != nil {
		var ue *scaffold.UnsupportedError
		var ve *scaffold.VersionError
		fmt.Fprintln(stderr, "harness init:", err)
		if errors.As(err, &ue) || errors.As(err, &ve) {
			return ExitViolated
		}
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

// exportCmd：harness export spec --out <目录> 或 harness export --contracts [--out <文件>]（IF-083、IF-084）。
func exportCmd(root string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "harness export: 用法：harness export spec --out <目录> | harness export --contracts [--out <文件>]")
		return ExitInternal
	}
	switch args[0] {
	case "spec":
		outDir, ok := parseOutFlag("harness export spec", args[1:], stderr)
		if !ok || strings.TrimSpace(outDir) == "" {
			if ok {
				fmt.Fprintln(stderr, "harness export spec: 必须指定 --out <目录>")
			}
			return ExitInternal
		}
		m, err := app.ExportSpec(root, outDir)
		if err != nil {
			var ve *app.ViolationsError
			if errors.As(err, &ve) {
				return printReport(ve.Report, false, stdout, stderr)
			}
			fmt.Fprintln(stderr, "harness export spec:", err)
			return ExitViolated
		}
		fmt.Fprintf(stdout, "已导出规格包至 %s（%d 个文件，%d 个已批准产品单位）\n", outDir, len(m.Files), len(m.Units))
		return ExitOK
	case "--contracts":
		outFile, ok := parseOutFlag("harness export --contracts", args[1:], stderr)
		if !ok {
			return ExitInternal
		}
		b, err := app.ExportContracts(root, outFile)
		if err != nil {
			fmt.Fprintln(stderr, "harness export --contracts:", err)
			return ExitInternal
		}
		target := outFile
		if strings.TrimSpace(target) == "" {
			target = app.DefaultContractsFile
		}
		fmt.Fprintf(stdout, "已导出离线契约包至 %s（%d 个接口，%d 个领域事件，commit=%s）\n", target, len(b.Interfaces), len(b.Events), b.Commit)
		return ExitOK
	default:
		fmt.Fprintf(stderr, "harness export: 未知参数 %q\n", args[0])
		return ExitInternal
	}
}

// syncCmd：harness sync spec <目录> [--dry-run] 或 harness sync contracts（IF-083、IF-084）。
func syncCmd(root string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "harness sync: 用法：harness sync spec <目录> [--dry-run] | harness sync contracts")
		return ExitInternal
	}
	switch args[0] {
	case "spec":
		dir, dryRun := "", false
		for _, a := range args[1:] {
			switch {
			case a == "--dry-run":
				dryRun = true
			case strings.HasPrefix(a, "-") || dir != "":
				fmt.Fprintf(stderr, "harness sync spec: 无效参数 %q\n", a)
				return ExitInternal
			default:
				dir = a
			}
		}
		if dir == "" {
			fmt.Fprintln(stderr, "harness sync spec: 用法：harness sync spec <规格包目录> [--dry-run]")
			return ExitInternal
		}
		res, err := app.SyncSpec(root, dir, dryRun)
		if err != nil {
			fmt.Fprintln(stderr, "harness sync spec:", err)
			return ExitViolated
		}
		prefix := "已同步规格包"
		if dryRun {
			prefix = "[dry-run] 预演同步规格包（未修改磁盘）"
		}
		fmt.Fprintf(stdout, "%s（来源 %s）：变更文件 %d 个，同步产品单位 %d 个，受波及下游单位 %d 个\n",
			prefix, res.Source, len(res.ChangedFiles), len(res.SyncedUnits), len(res.AffectedUnits))
		if len(res.ChangedFiles) > 0 {
			fmt.Fprintln(stdout, "变更文件：", strings.Join(res.ChangedFiles, ", "))
		}
		if len(res.AffectedUnits) > 0 {
			fmt.Fprintln(stdout, "受波及下游单位：", strings.Join(res.AffectedUnits, ", "))
		}
		return ExitOK
	case "contracts":
		if len(args) > 1 {
			fmt.Fprintf(stderr, "harness sync contracts: 不接受参数 %q\n", args[1])
			return ExitInternal
		}
		res, err := app.SyncContracts(root)
		if err != nil {
			fmt.Fprintln(stderr, "harness sync contracts:", err)
			return ExitViolated
		}
		fmt.Fprintf(stdout, "已离线锁定上游契约：%s\n", strings.Join(res.Aliases, ", "))
		for _, d := range res.Breaking {
			fmt.Fprintf(stdout, "Breaking: %s:%s (%s) %q -> %q\n", d.Alias, d.ID, d.Kind, d.Before, d.After)
		}
		return ExitOK
	default:
		fmt.Fprintf(stderr, "harness sync: 未知子命令 %q\n", args[0])
		return ExitInternal
	}
}
