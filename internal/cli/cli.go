// Package cli 是命令行入口：参数解析、输出格式、退出码（MOD-01）。
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/app"
	"github.com/donkeydluffy/harness/internal/preview"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/version"
)

// 退出码（AC-N004-2）。
const (
	ExitOK       = 0
	ExitViolated = 1
	ExitInternal = 2
)

const usage = `用法：harness <命令> [参数]

命令：
  check [规则或前缀...] [--commits <范围>] [--msg-file <文件>] [--json]
                                   不指定规则时运行全部检查。commit 默认检查暂存区。
                                   --commits 逐提交检查，等价于 check commits origin/main..HEAD 等范围用法。
                                   --msg-file 指定提交信息文件，供 commit-msg 钩子使用。
  check integration|lint|unit [--lang <语言>] [--platform <平台>] [--json]
                                   运行工具并核对本次报告。--lang 仅运行指定语言；--platform 仅与 integration 及 --lang 配合运行平台补充测试。
  check smoke|mutation|perf [--json]
                                   执行冒烟、变异或性能测试。mutation 检查相对基线的改动并给出告警。
                                   perf 对声明了 Measure 的非功能需求测量 3 次并取中位数。
  check collect [--json]           整体汇总多语言 CI 分片，不支持 --lang，不重跑测试。
    各作业共用同一流水线标识 HARNESS_SHARD_ID。可选 HARNESS_SHARD_ROOT 仅限定暂存的检出根目录。
    每种语言依次执行 integration、lint、unit，使用 --lang <语言>。全部完成后，
    将分片下载到同一提交的干净检出，保留目录 .harness/session/shards/harness-reports-<语言>/。
    执行 harness check collect 或 harness check collect --json，再执行 harness check smoke 和 harness check。
    缺片、标识不符或目标冲突时，核对流水线标识，重跑分片并在新检出重试，保留已有文件。
    单语言 CI 在同一作业完成检查。普通本地运行无须设置分片变量。
  lock                             产物文档检查通过后更新 harness.lock
  snapshot                         从接口锚点提取签名，写入 docs/architecture/interfaces.txt
  codeowners                       按模块 Owner 生成 .github/CODEOWNERS；已有文件不是 harness 生成的不覆盖
  approve [--by-unit] [--no-view] [--cascade] [--view] [--dry-run] [--json] [<产物或单位>]
                                   由人在终端批准；无目标参数时全量扫描并全局试算预检后默认打开本机回环 4 位 PIN 审批页按拓扑序逐批确认（--no-view 回退终端 y/s/q，--by-unit 逐单位分批）；指定目标时保留单目标与 --cascade/--view 兼容，--dry-run 路由至只读预检
  wait-approve [--timeout <时长>] [--json]
                                   严格只读等待全部待批单位清零（默认超时 30m，绝不写锁文件），批完立即退出并输出可开工任务与下一步建议 skill
  preflight [--by-unit] [--cascade] [--json] [<产物或单位>]
                                   批准前只读预检：无目标时执行全量拓扑分批与全局去假阳性试算，指定目标时兼容单目标与 --cascade（永不写 harness.lock）
  preview [目标] [--open] [--no-open] [--cascade]
                                   生成离线单文件 HTML 图文评审页至 .harness/preview/；交互终端且非 CI 默认自动打开浏览器（--no-open 关闭，--open 强制打开）
  archive --release <R> [--only-done] [--dry-run]
                                   将已完成 Release 的历史任务与进度迁入只读归档目录，并升级写出 version: 3 锁文件与裁剪后的正文快照
  shard prd [--by release|group] [--dry-run] [--force]
                                   将单体 docs/PRD.md 的功能需求按原文保哈希拆分至 docs/prd/*.md 分片并在主 PRD 写入索引表
  index [--format md|json]         输出全项目全部活跃实体的紧凑摘要索引表
  context <实体编号> [--format md|json]
                                   按追溯图提取目标实体的最小依赖锥上下文与命中术语定义
  trace [--quality] [--format md|json]
                                   输出需求 × 设计元素覆盖矩阵；--quality 输出按质量属性分组的质量场景树与适应度状态
  init [--mode product] [--lang <语言列表>] [--agent <代理列表>] [--ci github|gitlab] [--ci-version <版本>] [--ui]
                                   生成项目骨架；--mode product 生成独立产品模式工作区；已存在且内容不同的文件跳过不覆盖；--ui 另写设计 token 骨架并生成主题文件
  upgrade [--dry-run] [--diff] [--json] [--conflict merge|sidecar] [--commit] [--force-managed] [--allow-dirty] [--hooks-only] [--rollback [时间戳]] [--ci-version <版本>] [--yes]
                                   离线平滑升级项目托管资产（含代理 hook 键控合并与离线三方合并）与状态文件，支持只读预演、冲突旁路保护、备份回滚、规范升级提交与审批不变量守卫
  migrate scan [--format md|json]  老工程只读存量盘点：输出语言分布、源文件数及按规则区分可冻结噪音与不可冻结红线的违规统计
  baseline freeze|shrink           冻结白名单存量噪音违规至 .harness/baseline.json（需人执行），或单向移除已消除条目（只减不增）
  export spec --out <目录>         从产品模式工作区导出离线规格包与确定性清单 spec-manifest.json
  export --contracts [--out <文件>]
                                   确定性导出本仓库全部 Active 接口与领域事件离线契约包（默认 harness-contracts.json）
  sync spec <目录> [--dry-run]     校验并同步上游离线规格包至本地工作区与锁文件（--dry-run 仅预演不写盘）
  sync contracts                   校验 harness.json 的 upstreamContracts 并将契约快照离线锁入本地锁文件，检出 Breaking 差异
  workspace trace [--format md|json]
                                   基于 harness.work.json 汇总跨仓需求到 <repo>:<MOD-n> 覆盖矩阵
  workspace check [--json]         基于 harness.work.json 核验跨仓消费方锁定契约与提供方当前 Active 快照一致性
  gate <代理> <事件>               代理 hook 入口：从标准输入读取 hook 输入，输出门禁判定
  stats [--days N]                 按事件日志输出各规则的拦截次数、任务首次检查通过率与 N 天（默认 30）内从未触发的规则
  stats --modules [--format md|json]
                                   按模块输出覆盖率与阈值、依赖违规、无效测试、Open 技术债、未通过的验收用例与近 30 天拦截次数
  stats --evolution [--commits N] [--by task|commit] [--xray <MOD-n>] [--format md|json]
                                   按滑动窗口提交历史输出模块演进事实表、按规则拦截分布与变更共现对（--xray 下钻单模块文件热点与共现簇；只列事实、不打分）
  doctor [--json]                  只读环境与配置诊断（Git 钩子、harness.json、语言工具链、代理钩子与 start/smoke）
  prune [--format md|json]         零外部依赖只读扫描 7 类需求/架构驱动的无用代码与冗余依赖候选（只列事实、退出码 0）
  audit deps                       联网查询包仓库，审计依赖白名单中的包（存在、首次发布早于冷却期），结果写入 harness.lock
  ui build                         由 design/tokens.json 生成 CSS 变量 design/tokens.css 与 Tailwind 主题 design/tailwind.theme.js
  version                          输出 harness 版本（也可写作 --version）
`

// commands 是全部子命令名，传给文档引用检查（AC-030-2）；与 Main 中的分支一致。
var commands = []string{"check", "lock", "snapshot", "codeowners", "approve", "wait-approve", "preflight", "preview", "archive", "shard", "index", "context", "doctor", "prune", "migrate", "baseline", "export", "sync", "workspace", "phase", "trace", "init", "upgrade", "gate", "stats", "audit", "ui", "version", "help"}

// Main 执行命令并返回退出码。
func Main(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return ExitInternal
	}
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "harness:", err)
		return ExitInternal
	}
	switch args[0] {
	case "check":
		return check(root, args[1:], stdout, stderr)
	case "lock":
		return lockCmd(root, stdout, stderr)
	case "snapshot":
		if err := app.Snapshot(root); err != nil {
			fmt.Fprintln(stderr, "harness snapshot: 内部错误：", err)
			return ExitInternal
		}
		fmt.Fprintln(stdout, "已更新", app.InterfacesFile)
		return ExitOK
	case "codeowners":
		return codeownersCmd(root, stdout, stderr)
	case "approve":
		return approveCmd(root, args[1:], stdout, stderr)
	case "wait-approve":
		return waitApproveCmd(root, args[1:], stdout, stderr)
	case "preflight":
		return preflightCmd(root, args[1:], stdout, stderr)
	case "preview":
		app.RegisterRules()
		return previewCmd(root, args[1:], stdout, stderr)
	case "archive":
		return archiveCmd(root, args[1:], stdout, stderr)
	case "shard":
		return shardCmd(root, args[1:], stdout, stderr)
	case "index":
		return indexCmd(root, args[1:], stdout, stderr)
	case "context":
		return contextCmd(root, args[1:], stdout, stderr)
	case "doctor":
		return doctorCmd(root, args[1:], stdout, stderr)
	case "prune":
		return pruneCmd(root, args[1:], stdout, stderr)
	case "migrate":
		return migrateCmd(root, args[1:], stdout, stderr)
	case "baseline":
		return baselineCmd(root, args[1:], stdout, stderr)
	case "export":
		return exportCmd(root, args[1:], stdout, stderr)
	case "sync":
		return syncCmd(root, args[1:], stdout, stderr)
	case "workspace":
		return workspaceCmd(root, args[1:], stdout, stderr)
	case "phase":
		return phaseCmd(stderr)
	case "trace":
		return traceCmd(root, args[1:], stdout, stderr)
	case "init":
		return initWithModeCmd(root, args[1:], stdout, stderr)
	case "upgrade":
		return upgradeCmd(root, args[1:], stdout, stderr)
	case "gate":
		return gateCmd(root, args[1:], os.Stdin, stdout, stderr)
	case "stats":
		return statsCmd(root, args[1:], stdout, stderr)
	case "audit":
		return auditCmd(root, args[1:], stdout, stderr)
	case "ui":
		return uiCmd(root, args[1:], stdout, stderr)
	case "version", "--version":
		if len(args) > 1 {
			fmt.Fprintf(stderr, "harness: version 不接受参数\n\n%s", usage)
			return ExitInternal
		}
		fmt.Fprintln(stdout, "harness", version.Current())
		return ExitOK
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return ExitOK
	default:
		fmt.Fprintf(stderr, "harness: 未知命令 %q\n\n%s", args[0], usage)
		return ExitInternal
	}
}

func check(root string, args []string, stdout, stderr io.Writer) int {
	start, trigger := time.Now(), "check"
	opt := app.CheckOptions{Commands: commands}
	onlyLang := ""
	platform := ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--json":
			opt.JSON = true
		case a == "--lang=" || a == "--lang" && i+1 < len(args) && args[i+1] == "":
			fmt.Fprintln(stderr, "harness check: --lang 需要语言名")
			return ExitInternal
		case a == "--lang":
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "harness check: %s 需要参数\n", a)
				return ExitInternal
			}
			i++
			onlyLang = args[i]
		case strings.HasPrefix(a, "--lang="):
			onlyLang = strings.TrimPrefix(a, "--lang=")
		case a == "--platform=" || a == "--platform" && i+1 < len(args) && args[i+1] == "":
			fmt.Fprintln(stderr, "harness check: --platform 需要平台名")
			return ExitInternal
		case a == "--platform":
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "harness check: %s 需要参数\n", a)
				return ExitInternal
			}
			i++
			platform = args[i]
		case strings.HasPrefix(a, "--platform="):
			platform = strings.TrimPrefix(a, "--platform=")
		case a == "--commits" || a == "--msg-file":
			if i+1 >= len(args) {
				fmt.Fprintf(stderr, "harness check: %s 需要参数\n", a)
				return ExitInternal
			}
			i++
			if a == "--commits" {
				opt.Commits = args[i]
			} else {
				opt.MessageFile = args[i]
			}
		case strings.Contains(a, "..") && len(opt.Rules) > 0 && strings.HasPrefix(opt.Rules[len(opt.Rules)-1], "commit"):
			opt.Commits = a // check commits <范围>
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(stderr, "harness check: 未知参数 %q\n", a)
			return ExitInternal
		case a == "pre-commit":
			trigger = "pre-commit"
			opt.Rules = append(opt.Rules, "pre-commit")
		default:
			opt.Rules = append(opt.Rules, a)
		}
	}
	if len(opt.Rules) == 1 && opt.Commits == "" && slices.Contains(app.ToolKinds, opt.Rules[0]) {
		rep, err := app.RunPlatform(root, opt.Rules[0], onlyLang, platform)
		var mt *app.MissingTool
		if errors.As(err, &mt) {
			fmt.Fprintf(stderr, "harness check %s: %s 的工具 %s 未安装，请先安装：%s\n", opt.Rules[0], mt.Language, mt.Command, mt.Hint)
			return ExitViolated
		}
		if err != nil {
			fmt.Fprintln(stderr, "harness check: 内部错误：", err)
			return ExitInternal
		}
		recordCheck(root, trigger, rep, start, stderr)
		return printReport(rep, opt.JSON, stdout, stderr)
	}
	if onlyLang != "" {
		fmt.Fprintln(stderr, "harness check: --lang 只对 lint、unit、integration 有效")
		return ExitInternal
	}
	if platform != "" {
		fmt.Fprintln(stderr, "harness check: --platform 只对 integration 有效")
		return ExitInternal
	}
	rep, err := app.Check(root, opt)
	if err != nil {
		fmt.Fprintln(stderr, "harness check: 内部错误：", err)
		return ExitInternal
	}
	recordCheck(root, trigger, rep, start, stderr)
	return printReport(rep, opt.JSON, stdout, stderr)
}

func traceCmd(root string, args []string, stdout, stderr io.Writer) int {
	format, quality := "md", false
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--quality":
			quality = true
		case a == "--format":
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "harness trace: --format 需要参数（支持：md, json）")
				return ExitInternal
			}
			format = args[i+1]
			i++
		case strings.HasPrefix(a, "--format="):
			format = strings.TrimPrefix(a, "--format=")
		default:
			fmt.Fprintf(stderr, "harness trace: 未知参数 %q\n", a)
			return ExitInternal
		}
	}
	var (
		out []byte
		err error
	)
	if quality {
		out, err = app.QualityTree(root, format)
	} else {
		out, err = app.Trace(root, format)
	}
	if err != nil {
		fmt.Fprintln(stderr, "harness trace:", err)
		return ExitInternal
	}
	stdout.Write(out)
	return ExitOK
}

func lockCmd(root string, stdout, stderr io.Writer) int {
	err := app.Lock(root)
	var ve *app.ViolationsError
	if errors.As(err, &ve) {
		printReport(ve.Report, false, stdout, stderr)
		fmt.Fprintln(stderr, "harness lock: 检查未通过，锁文件未更新")
		return ExitViolated
	}
	if err != nil {
		fmt.Fprintln(stderr, "harness lock: 内部错误：", err)
		return ExitInternal
	}
	fmt.Fprintln(stdout, "已更新 harness.lock")
	return ExitOK
}

// printReport 按文本或 JSON 输出报告，返回退出码。
func printReport(rep engine.Report, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintln(stderr, "harness check:", err)
			return ExitInternal
		}
	} else {
		for _, v := range rep.Violations {
			fmt.Fprintf(stdout, "%s:%d: [%s] %s\n  修复：%s\n", v.File, v.Line, v.Rule, v.Msg, v.Fix)
		}
		for _, v := range rep.Warnings {
			fmt.Fprintf(stdout, "%s:%d: [%s] 告警：%s\n  修复：%s\n", v.File, v.Line, v.Rule, v.Msg, v.Fix)
		}
		if len(rep.Warnings) > 0 {
			fmt.Fprintf(stdout, "%d 条违规，%d 条告警，运行 %d 条规则\n", len(rep.Violations), len(rep.Warnings), len(rep.Ran))
		} else {
			fmt.Fprintf(stdout, "%d 条违规，运行 %d 条规则\n", len(rep.Violations), len(rep.Ran))
		}
	}
	if len(rep.Violations) > 0 {
		return ExitViolated
	}
	return ExitOK
}

func approveCmd(root string, args []string, stdout, stderr io.Writer) int {
	start := time.Now()
	var cascade, view, noView, byUnit, dryRun, asJSON bool
	var targets []string
	const approveUsage = "用法：harness approve [--by-unit] [--no-view] [--cascade] [--view] [--dry-run] [--json] [<产物或单位>]（无目标时全量引导批准；指定目标可为 prd、产物路径如 docs/architecture/overview.md，或单位编号如 FR-047）"
	for _, a := range args {
		switch a {
		case "--cascade":
			cascade = true
			continue
		case "--view":
			view = true
			continue
		case "--no-view":
			noView = true
			continue
		case "--by-unit":
			byUnit = true
			continue
		case "--dry-run":
			dryRun = true
			continue
		case "--json":
			asJSON = true
			continue
		}
		if strings.HasPrefix(a, "-") {
			fmt.Fprintln(stderr, approveUsage)
			return ExitInternal
		}
		targets = append(targets, a)
	}
	if dryRun && view {
		fmt.Fprintln(stderr, "harness approve: --dry-run 与 --view 不能同时使用（只读预检不打开浏览器）")
		return ExitInternal
	}
	if dryRun && noView {
		fmt.Fprintln(stderr, "harness approve: --dry-run 与 --no-view 不能同时使用（只读预检不启动审批会话）")
		return ExitInternal
	}
	if view && noView {
		fmt.Fprintln(stderr, "harness approve: --view 与 --no-view 不能同时使用")
		return ExitInternal
	}
	if !dryRun && asJSON {
		fmt.Fprintln(stderr, "harness approve: --json 仅与 --dry-run 配合使用")
		return ExitInternal
	}
	if len(targets) > 1 {
		fmt.Fprintln(stderr, approveUsage)
		return ExitInternal
	}
	if len(targets) == 0 {
		if cascade {
			fmt.Fprintln(stderr, approveUsage)
			return ExitInternal
		}
		if dryRun {
			var pArgs []string
			if byUnit {
				pArgs = append(pArgs, "--by-unit")
			}
			if asJSON {
				pArgs = append(pArgs, "--json")
			}
			return preflightCmd(root, pArgs, stdout, stderr)
		}
		return runGuidedApprove(root, byUnit, noView, stdout, stderr, start)
	}
	if byUnit || noView {
		fmt.Fprintln(stderr, "harness approve: --by-unit 与 --no-view 仅用于无目标引导批准")
		return ExitInternal
	}
	if dryRun {
		var pArgs []string
		if cascade {
			pArgs = append(pArgs, "--cascade")
		}
		if asJSON {
			pArgs = append(pArgs, "--json")
		}
		pArgs = append(pArgs, targets[0])
		return preflightCmd(root, pArgs, stdout, stderr)
	}
	term := makeTerminal(stdout)
	if view {
		if !term.IsInteractive() {
			fmt.Fprintln(stderr, "harness approve:", app.ErrNotInteractive)
			return ExitViolated
		}
		app.RegisterRules()
		res, perr := buildPreview(root, preview.Options{Target: targets[0], Cascade: cascade, Open: true})
		if perr != nil {
			fmt.Fprintln(stderr, "harness approve: 生成评审页失败：", perr)
			return ExitViolated
		}
		fmt.Fprintln(stdout, "已生成评审页：", res.Path)
		if res.OpenErr != nil {
			fmt.Fprintf(stderr, "harness approve: 无法自动打开浏览器（%v），请手动打开：%s\n", res.OpenErr, res.Path)
		}
	}
	sum, err := app.ApproveTarget(root, targets[0], cascade, term)
	if code, handled := handleApproveErr(err, stdout, stderr); handled {
		return code
	}
	finalizeApprove(root, sum, start, stderr)
	fmt.Fprintf(stdout, "已批准 %d 个单位，剩余待批 %d 个单位（harness.lock）\n", sum.ApprovedUnits, sum.Remaining)
	return ExitOK
}

// phaseCmd：阶段已取消（AC-048-1），提示改由批准状态判定。
func phaseCmd(stderr io.Writer) int {
	fmt.Fprintln(stderr, "harness phase: 阶段已取消，改由批准状态判定（FR-048）；运行 harness check approve 查看批准状态")
	return ExitViolated
}

// codeownersCmd 生成 CODEOWNERS（AC-009-6）；没有任何模块声明 Owner 时只写生成标记行并提示。
func codeownersCmd(root string, stdout, stderr io.Writer) int {
	p, err := app.Codeowners(root)
	switch {
	case errors.Is(err, app.ErrNotGenerated):
		fmt.Fprintln(stderr, "harness codeowners:", err, "；删除或改名该文件后重新生成")
		return ExitViolated
	case err != nil:
		fmt.Fprintln(stderr, "harness codeowners: 内部错误：", err)
		return ExitInternal
	}
	if b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(p))); string(b) == app.CodeownersMarker+"\n" {
		fmt.Fprintln(stdout, "没有模块声明 Owner，"+p+" 只有生成标记行；在 docs/architecture/overview.md 的模块中加 - Owner: @user")
		return ExitOK
	}
	fmt.Fprintln(stdout, "已更新", p)
	return ExitOK
}
