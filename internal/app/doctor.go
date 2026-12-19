package app

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// DoctorItem 是单项环境与配置诊断结果（IF-079，ADR-048）。
type DoctorItem struct {
	Name   string `json:"name"`
	Status string `json:"status"` // pass / warn / fail
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
}

// DoctorReport 是只读环境与配置诊断报告（IF-079）。
type DoctorReport struct {
	Items  []DoctorItem `json:"items"`
	Passed int          `json:"passed"`
	Warned int          `json:"warned"`
	Failed int          `json:"failed"`
}

// Doctor 对项目目录执行只读环境与配置诊断，逐项返回 pass/warn/fail 状态与修复命令。
//
// harness:IF-079
func Doctor(root string) (DoctorReport, error) {
	if strings.TrimSpace(root) == "" {
		return DoctorReport{}, fmt.Errorf("项目根目录不能为空")
	}
	rep := DoctorReport{Items: []DoctorItem{}}
	add := func(it DoctorItem) {
		rep.Items = append(rep.Items, it)
		switch it.Status {
		case "pass":
			rep.Passed++
		case "warn":
			rep.Warned++
		default:
			rep.Failed++
		}
	}

	// 1. Git 仓库与本地 pre-commit / commit-msg 钩子
	gitDir := filepath.Join(root, ".git")
	_, gitErr := os.Stat(gitDir)
	hasGit := gitErr == nil
	if !hasGit {
		add(DoctorItem{
			Name:   "git.repo",
			Status: "fail",
			Detail: "未检测到 .git 目录",
			Fix:    "运行 git init 初始化 Git 仓库",
		})
		add(DoctorItem{
			Name:   "git.hooks",
			Status: "fail",
			Detail: "缺少 Git 仓库，无法安装或校验本地 pre-commit/commit-msg 钩子",
			Fix:    "先运行 git init，再执行 harness init --lang <语言> 安装本地钩子",
		})
	} else {
		add(DoctorItem{
			Name:   "git.repo",
			Status: "pass",
			Detail: "已检测到 Git 仓库",
		})
		add(checkGitHooks(root))
	}

	// 2. harness.json 存在性与解析有效性
	cfgPath := filepath.Join(root, workspace.ConfigFile)
	_, cfgStatErr := os.Stat(cfgPath)
	if errors.Is(cfgStatErr, fs.ErrNotExist) {
		add(DoctorItem{
			Name:   "config.file",
			Status: "fail",
			Detail: "尚未初始化：缺少 harness.json",
			Fix:    "运行 harness init --lang <语言> 初始化项目骨架与 harness.json",
		})
		return rep, nil
	}
	if cfgStatErr != nil {
		add(DoctorItem{
			Name:   "config.file",
			Status: "fail",
			Detail: fmt.Sprintf("读取 harness.json 失败：%v", cfgStatErr),
			Fix:    "检查 harness.json 权限后重试",
		})
		return rep, nil
	}
	cfg, cfgErr := workspace.LoadConfig(cfgPath)
	if cfgErr != nil {
		add(DoctorItem{
			Name:   "config.file",
			Status: "fail",
			Detail: fmt.Sprintf("harness.json 解析失败：%v", cfgErr),
			Fix:    "修正 harness.json 的 JSON 格式后重新运行 harness doctor",
		})
		return rep, nil
	}
	add(DoctorItem{
		Name:   "config.file",
		Status: "pass",
		Detail: "harness.json 存在且解析有效",
	})

	// 3. languages / sourcePaths / tools.<lang>.cwd 路径有效性
	add(checkConfigPaths(root, cfg))

	// 4. 目标语言工具链可执行性（format / lint / test）
	langs := sortedUniqueLangs(cfg.Languages)
	for _, langName := range langs {
		add(checkToolchain(root, cfg, langName))
	}

	// 5. 已启用代理的 hook 配置、托管资产一致性与本机/项目版本温和提示（AC-091-1）
	add(checkAgentHooks(root, langs))
	if it, ok := checkManagedAssets(root, langs); ok {
		add(it)
	}
	if it, ok := checkHarnessVersion(root); ok {
		add(it)
	}

	// 6. start / smoke 配置状态
	add(checkStartSmoke(cfg))

	return rep, nil
}

func checkGitHooks(root string) DoctorItem {
	hooksDir, ok := scaffold.GitHooksDir(root)
	if !ok {
		hooksDir = filepath.Join(root, ".git", "hooks")
	}
	var bad []string
	for _, name := range []string{"pre-commit", "commit-msg"} {
		p := filepath.Join(hooksDir, name)
		fi, err := os.Stat(p)
		if err != nil || fi.IsDir() || fi.Size() == 0 {
			bad = append(bad, name+"(缺失)")
			continue
		}
		if runtime.GOOS != "windows" && fi.Mode().Perm()&0o111 == 0 {
			bad = append(bad, name+"(不可执行)")
		}
	}
	if len(bad) > 0 {
		return DoctorItem{
			Name:   "git.hooks",
			Status: "fail",
			Detail: "本地 git 钩子未就绪：" + strings.Join(bad, ", "),
			Fix:    "运行 harness upgrade --hooks-only 或 harness init --lang <语言> 安装本地 pre-commit 与 commit-msg 钩子",
		}
	}
	return DoctorItem{
		Name:   "git.hooks",
		Status: "pass",
		Detail: "pre-commit 与 commit-msg 钩子已安装且可执行",
	}
}

func checkConfigPaths(root string, cfg *workspace.Config) DoctorItem {
	var badCwd []string
	for _, l := range sortedUniqueLangs(cfg.Languages) {
		cwd := cfg.Lang(l).Cwd
		cleaned := filepath.Clean(filepath.FromSlash(cwd))
		if filepath.IsAbs(cleaned) || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(os.PathSeparator)) {
			badCwd = append(badCwd, fmt.Sprintf("%s(%s 越出项目根)", l, cwd))
			continue
		}
		abs := filepath.Join(root, cleaned)
		if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
			badCwd = append(badCwd, fmt.Sprintf("%s(%s 不存在)", l, cwd))
		}
	}
	if len(badCwd) > 0 {
		return DoctorItem{
			Name:   "config.paths",
			Status: "fail",
			Detail: "子工程工作目录 tools.<lang>.cwd 无效：" + strings.Join(badCwd, ", "),
			Fix:    "由人在 harness.json 中将 tools.<lang>.cwd 修正为存在的相对目录",
		}
	}
	var warns []string
	if len(cfg.Languages) == 0 {
		warns = append(warns, "languages 为空")
	}
	if len(cfg.SourcePaths) == 0 {
		warns = append(warns, "sourcePaths 为空")
	}
	if len(warns) > 0 {
		return DoctorItem{
			Name:   "config.paths",
			Status: "warn",
			Detail: "harness.json 缺少关键路径声明：" + strings.Join(warns, "；"),
			Fix:    "由人在 harness.json 补齐 languages 与 sourcePaths",
		}
	}
	return DoctorItem{
		Name:   "config.paths",
		Status: "pass",
		Detail: fmt.Sprintf("languages(%d)、sourcePaths(%d) 与工作目录均有效", len(cfg.Languages), len(cfg.SourcePaths)),
	}
}

func checkToolchain(root string, cfg *workspace.Config, langName string) DoctorItem {
	set := cfg.Lang(langName)
	workDir := filepath.Join(root, filepath.FromSlash(set.Cwd))
	checks := []struct {
		kind, cmd string
	}{
		{"format", set.Format},
		{"lint", set.Lint},
		{"test", set.Test},
	}
	var missing []string
	for _, c := range checks {
		bin := firstCommandBin(c.cmd)
		if bin == "" {
			continue
		}
		if !binAvailable(workDir, bin) {
			missing = append(missing, fmt.Sprintf("%s:%s", c.kind, bin))
		}
	}
	if len(missing) > 0 {
		return DoctorItem{
			Name:   "toolchain." + langName,
			Status: "fail",
			Detail: fmt.Sprintf("语言 %s 工具不可执行：%s", langName, strings.Join(missing, ", ")),
			Fix:    fmt.Sprintf("安装缺失工具并加入 PATH，或由人在 harness.json 的 tools.%s 中调整命令", langName),
		}
	}
	return DoctorItem{
		Name:   "toolchain." + langName,
		Status: "pass",
		Detail: fmt.Sprintf("语言 %s 工具链（format/lint/test）均可用", langName),
	}
}

func checkAgentHooks(root string, langs []string) DoctorItem {
	s, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return DoctorItem{
			Name:   "agent.hooks",
			Status: "fail",
			Detail: fmt.Sprintf("加载工作区失败：%v", err),
			Fix:    "修复工作区产物或配置读取错误后重试",
		}
	}
	want, err := scaffold.Expected(s)
	if err != nil {
		return DoctorItem{
			Name:   "agent.hooks",
			Status: "fail",
			Detail: fmt.Sprintf("计算期望代理钩子失败：%v", err),
			Fix:    "检查模板完整性后重新运行 harness doctor",
		}
	}
	hookSet := map[string]bool{}
	for _, ag := range workspace.Agents() {
		hookSet[ag.HookConfig] = true
	}
	var hookPaths []string
	for p := range want {
		if hookSet[p] {
			hookPaths = append(hookPaths, p)
		}
	}
	sort.Strings(hookPaths)
	var diffs []string
	for _, p := range hookPaths {
		got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			diffs = append(diffs, p+"(缺失)")
		} else if isHook, issues := scaffold.VerifyHookFile(p, got); isHook {
			if len(issues) > 0 {
				diffs = append(diffs, p+"("+strings.Join(issues, "；")+")")
			}
		} else if !bytes.Equal(got, want[p]) {
			diffs = append(diffs, p+"(与模板不一致)")
		}
	}
	langArg := "<语言>"
	if len(langs) > 0 {
		langArg = strings.Join(langs, ",")
	}
	if len(diffs) > 0 {
		return DoctorItem{
			Name:   "agent.hooks",
			Status: "fail",
			Detail: "代理 hook 配置不一致：" + strings.Join(diffs, ", "),
			Fix:    "运行 harness upgrade --dry-run 预览并执行 harness upgrade 平滑升级（或删除漂移文件后运行 harness init --lang " + langArg + " 重新生成）",
		}
	}
	return DoctorItem{
		Name:   "agent.hooks",
		Status: "pass",
		Detail: fmt.Sprintf("已启用代理 hook 配置一致（%s）", strings.Join(hookPaths, ", ")),
	}
}

func checkManagedAssets(root string, langs []string) (DoctorItem, bool) {
	s, err := workspace.Load(root, workspace.LoadOptions{})
	if err != nil {
		return DoctorItem{}, false
	}
	want, err := scaffold.Expected(s)
	if err != nil {
		return DoctorItem{}, false
	}
	hookSet := map[string]bool{}
	for _, ag := range workspace.Agents() {
		hookSet[ag.HookConfig] = true
	}
	var paths []string
	for p := range want {
		if !hookSet[p] {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		return DoctorItem{}, false
	}
	sort.Strings(paths)
	var diffs []string
	for _, p := range paths {
		got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			diffs = append(diffs, p+"(缺失)")
		} else if !bytes.Equal(got, want[p]) {
			diffs = append(diffs, p+"(与模板不一致)")
		}
	}
	if len(diffs) == 0 {
		return DoctorItem{}, false
	}
	langArg := "<语言>"
	if len(langs) > 0 {
		langArg = strings.Join(langs, ",")
	}
	return DoctorItem{
		Name:   "managed.assets",
		Status: "fail",
		Detail: "托管资产（skill / CI）与当前版本不一致：" + strings.Join(diffs, ", "),
		Fix:    "运行 harness upgrade --dry-run 预览并执行 harness upgrade 平滑升级（或删除漂移文件后运行 harness init --lang " + langArg + "）",
	}, true
}

// doctorVersion 便于单测注入当前二进制版本；空串时由 IF-090 取 version.Current()。
var doctorVersion = func() string { return "" }

func checkHarnessVersion(root string) (DoctorItem, bool) {
	mf, err := lock.ReadManifest(filepath.Join(root, filepath.FromSlash(lock.ManifestFile)))
	if err != nil || mf == nil {
		return DoctorItem{}, false
	}
	hint := workspace.UpgradeHint(mf, doctorVersion())
	if hint == "" {
		return DoctorItem{}, false
	}
	return DoctorItem{
		Name:   "harness.version",
		Status: "warn",
		Detail: hint,
		Fix:    "运行 harness upgrade --dry-run 预览并执行 harness upgrade 平滑升级",
	}, true
}

func checkStartSmoke(cfg *workspace.Config) DoctorItem {
	start := strings.TrimSpace(cfg.Start)
	smoke := strings.TrimSpace(cfg.Smoke)
	if start == "" {
		return DoctorItem{
			Name:   "config.start_smoke",
			Status: "warn",
			Detail: "harness.json 尚未配置 start（启动命令）",
			Fix:    `由人在 harness.json 补充 "start": "<启动命令>" 或 "start": "none: <原因>"`,
		}
	}
	if !strings.HasPrefix(start, "none:") && smoke == "" {
		return DoctorItem{
			Name:   "config.start_smoke",
			Status: "warn",
			Detail: "已配置 start 但缺少 smoke 冒烟探测命令",
			Fix:    `由人在 harness.json 补充 "smoke": "<冒烟命令>"`,
		}
	}
	return DoctorItem{
		Name:   "config.start_smoke",
		Status: "pass",
		Detail: "start 与 smoke 配置已就绪",
	}
}

func sortedUniqueLangs(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range in {
		l = strings.TrimSpace(l)
		if l == "" || seen[l] {
			continue
		}
		seen[l] = true
		out = append(out, l)
	}
	sort.Strings(out)
	return out
}

func firstCommandBin(cmd string) string {
	for _, tok := range strings.Fields(cmd) {
		tok = strings.Trim(tok, `"'`)
		if tok == "" {
			continue
		}
		if eq := strings.IndexByte(tok, '='); eq > 0 && !strings.ContainsAny(tok[:eq], `/\`) {
			continue
		}
		return tok
	}
	return ""
}

func binAvailable(workDir, bin string) bool {
	if strings.ContainsAny(bin, `/\`) {
		p := bin
		if !filepath.IsAbs(p) {
			p = filepath.Join(workDir, filepath.FromSlash(bin))
		}
		fi, err := os.Stat(p)
		return err == nil && !fi.IsDir()
	}
	_, err := exec.LookPath(bin)
	return err == nil
}
