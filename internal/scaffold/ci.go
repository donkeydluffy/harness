package scaffold

import (
	"fmt"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// releaseURL 是发布资产的下载地址前缀。
const releaseURL = "https://" + modulePath + "/releases/download/v"

// selfTag 在 harness 自身仓库的 CI 工作区给当前提交打临时的发布版本 tag（不推送）：Go 从源码构建时取 tag 为模块版本，
// 未打 tag 的提交也按发布构建的版本运行测试，依赖构建版本的问题不必等到发布才暴露（AC-051-2）。
const selfTag = "git tag -f v0.0.0"

// CIConfig 返回 harness init 为语言列表 langs 生成、固定 harness 版本 pin 的 CI 配置（ci 为 github 或 gitlab）。
func CIConfig(ci string, langs []string, pin string) ([]byte, error) {
	return targetCI(ci, &workspace.Config{Languages: langs}, InitOptions{CIVersion: pin})
}

// ciLang 是一种语言在 CI 中的配置。
type ciLang struct {
	name          string
	test          string
	runner        string
	platformTests map[string]string
}

func ciLangs(cfg *workspace.Config) []ciLang {
	if cfg == nil {
		return nil
	}
	var out []ciLang
	seen := map[string]bool{}
	for _, name := range cfg.Languages {
		if seen[name] {
			continue
		}
		seen[name] = true
		set := cfg.Lang(name)
		out = append(out, ciLang{name: name, test: set.Test, runner: set.Runner, platformTests: set.PlatformTests})
	}
	return out
}

func hasPlatformTests(items []ciLang) bool {
	for _, it := range items {
		if len(it.platformTests) > 0 {
			return true
		}
	}
	return false
}

func platformNames(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for p := range m {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func platformRunner(platform string) string {
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case "windows":
		return "windows-latest"
	case "darwin":
		return "macos-latest"
	default:
		return "ubuntu-latest"
	}
}

// ciConfig 为 Expected 生成比较基准。检出中缺少固定版本时保留模板占位符，
// 使 cfg.02 同时报告 CI 差异及独立的 hook 问题。生成和升级始终走 targetCI。
func ciConfig(ci string, cfg *workspace.Config, opt InitOptions) ([]byte, error) {
	if !opt.SelfHosted && opt.pin() == "" {
		opt.CIVersion = "{{version}}"
		return renderCI(ci, cfg, opt)
	}
	return targetCI(ci, cfg, opt)
}

func targetCI(ci string, cfg *workspace.Config, opt InitOptions) ([]byte, error) {
	if err := validateCITarget(cfg, opt, VerifiedCIBuilds); err != nil {
		return nil, err
	}
	return renderCI(ci, cfg, opt)
}

// renderCI 按 Config.Lang 渲染 CI 配置：产品模式仅运行 prd/term/ui/approve 检查；
// 单一语言保持单任务，多种语言按语言生成任务并由汇总任务收集报告（AC-061-4、AC-080-1，ADR-033、ADR-049）。
func renderCI(ci string, cfg *workspace.Config, opt InitOptions) ([]byte, error) {
	if opt.Mode == "product" || (cfg != nil && cfg.IsProductMode()) {
		return ciProductConfig(ci, opt), nil
	}
	items := ciLangs(cfg)
	if len(items) > 1 || hasPlatformTests(items) {
		return ciMulti(ci, items, opt)
	}
	tmpl, err := templates.ReadFile("templates/ci/" + ci + ".yml")
	if err != nil {
		return nil, err
	}
	runner := "ubuntu-latest"
	var langs []string
	if len(items) == 1 {
		runner = items[0].runner
		langs = []string{items[0].name}
	}
	out := string(render(tmpl, opt))
	out = strings.ReplaceAll(out, "{{runner}}", runner)
	out = strings.ReplaceAll(out, "{{testSteps}}", testSteps(ci, items, false))
	out = strings.ReplaceAll(out, "{{install}}", installSteps(ci, runner, langs, opt))
	image := gitlabImage(opt.SelfHosted, langs)
	out = strings.ReplaceAll(out, "{{image}}", image)
	var upload string
	if len(items) == 1 {
		upload = shardUpload(ci, items[0].name)
	}
	return []byte(strings.ReplaceAll(out, "{{upload}}", upload)), nil
}

func shardUpload(ci, name string) string {
	if ci == "github" {
		return fmt.Sprintf("      - uses: actions/upload-artifact@v4\n        with:\n          name: harness-reports-%s\n          path: .harness/session/shards/harness-reports-%s/\n          include-hidden-files: true\n          if-no-files-found: error\n", name, name)
	}
	return fmt.Sprintf("  artifacts:\n    paths:\n      - .harness/session/shards/harness-reports-%s/\n", name)
}

func ciMulti(ci string, items []ciLang, opt InitOptions) ([]byte, error) {
	tmpl, err := templates.ReadFile("templates/ci/" + ci + "-multi.yml")
	if err != nil {
		return nil, err
	}
	out := string(render(tmpl, opt))
	var jobs strings.Builder
	var needs []string
	if ci == "github" {
		for _, it := range items {
			needs = append(needs, it.name)
			writeGitHubLangJob(&jobs, it, opt)
			for _, plat := range platformNames(it.platformTests) {
				jobName := it.name + "-" + plat
				needs = append(needs, jobName)
				writeGitHubPlatformJob(&jobs, jobName, it, plat, opt)
			}
		}
		out = strings.ReplaceAll(out, "{{langJobs}}", jobs.String())
		out = strings.ReplaceAll(out, "{{needs}}", strings.Join(needs, ", "))
		out = strings.ReplaceAll(out, "{{summaryInstall}}", installSteps("github", "ubuntu-latest", nil, opt))
		return []byte(out), nil
	}
	for _, it := range items {
		jobName := "harness-" + it.name
		needs = append(needs, jobName)
		writeGitLabLangJob(&jobs, jobName, it, opt)
		for _, plat := range platformNames(it.platformTests) {
			platJob := jobName + "-" + plat
			needs = append(needs, platJob)
			writeGitLabPlatformJob(&jobs, platJob, it, plat, opt)
		}
	}
	out = strings.ReplaceAll(out, "{{langJobs}}", jobs.String())
	out = strings.ReplaceAll(out, "{{needs}}", strings.Join(needs, ", "))
	out = strings.ReplaceAll(out, "{{summaryImage}}", gitlabImage(opt.SelfHosted, nil))
	out = strings.ReplaceAll(out, "{{summaryInstall}}", installSteps("gitlab", "ubuntu-latest", nil, opt))
	return []byte(out), nil
}

func writeGitHubPlatformJob(b *strings.Builder, jobName string, it ciLang, plat string, opt InitOptions) {
	runner := platformRunner(plat)
	fmt.Fprintf(b, "  %s:\n", jobName)
	fmt.Fprintf(b, "    runs-on: %s\n", runner)
	b.WriteString("    defaults:\n      run:\n        shell: bash\n")
	b.WriteString("    steps:\n")
	if strings.HasPrefix(strings.ToLower(runner), "windows") {
		b.WriteString("      - name: 禁用换行转换（保持跨平台输入摘要一致）\n        run: git config --global core.autocrlf false\n")
	}
	b.WriteString("      - uses: actions/checkout@v7\n        with:\n          fetch-depth: 0\n")
	b.WriteString(installSteps("github", runner, []string{it.name}, opt))
	if opt.SelfHosted && plat == "windows" {
		b.WriteString("      - name: 准备 WSL2（Windows+WSL 跨环境验收）\n")
		b.WriteString("        uses: Vampire/setup-wsl@v7\n")
		b.WriteString("        with:\n")
		b.WriteString("          distribution: Ubuntu-24.04\n")
		b.WriteString("          wsl-version: 2\n")
		b.WriteString("          update: false\n")
		b.WriteString("      - name: 安装 WSL2 Linux harness\n")
		b.WriteString("        run: |\n")
		b.WriteString("          GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o \"$RUNNER_TEMP/harness-linux\" ./cmd/harness\n")
		b.WriteString("          linux_bin=\"$(wsl -d Ubuntu-24.04 -e wslpath -u \"$RUNNER_TEMP/harness-linux\")\"\n")
		b.WriteString("          wsl -d Ubuntu-24.04 -u root -e install -m 0755 \"$linux_bin\" /usr/local/bin/harness\n")
	}
	if it.name == "rust" {
		b.WriteString(rustSetup("github"))
	}
	fmt.Fprintf(b, "      - name: 集成测试（%s / %s）\n        run: harness check integration --lang %s --platform %s\n", it.name, plat, it.name, plat)
	b.WriteString(shardUpload("github", it.name+"--"+plat))
}

func writeGitLabPlatformJob(b *strings.Builder, jobName string, it ciLang, plat string, opt InitOptions) {
	fmt.Fprintf(b, "%s:\n", jobName)
	b.WriteString("  stage: lang\n")
	fmt.Fprintf(b, "  image: %s\n", gitlabImage(opt.SelfHosted, []string{it.name}))
	b.WriteString("  variables:\n    GIT_DEPTH: \"0\"\n")
	b.WriteString("  script:\n")
	b.WriteString(installSteps("gitlab", "ubuntu-latest", []string{it.name}, opt))
	if it.name == "rust" {
		b.WriteString(rustSetup("gitlab"))
	}
	fmt.Fprintf(b, "    - harness check integration --lang %s --platform %s\n", it.name, plat)
	b.WriteString(shardUpload("gitlab", it.name+"--"+plat) + "\n")
}

func writeGitHubLangJob(b *strings.Builder, it ciLang, opt InitOptions) {
	fmt.Fprintf(b, "  %s:\n", it.name)
	fmt.Fprintf(b, "    runs-on: %s\n", it.runner)
	b.WriteString("    defaults:\n      run:\n        shell: bash\n")
	b.WriteString("    steps:\n")
	b.WriteString("      - uses: actions/checkout@v7\n        with:\n          fetch-depth: 0\n")
	b.WriteString(installSteps("github", it.runner, []string{it.name}, opt))
	b.WriteString(testSteps("github", []ciLang{it}, true))
	fmt.Fprintf(b, "      - name: harness check lint (%s)\n        run: harness check lint --lang %s\n", it.name, it.name)
	fmt.Fprintf(b, "      - name: harness check unit (%s)\n        run: harness check unit --lang %s\n", it.name, it.name)
	b.WriteString(shardUpload("github", it.name))
}

func writeGitLabLangJob(b *strings.Builder, jobName string, it ciLang, opt InitOptions) {
	fmt.Fprintf(b, "%s:\n", jobName)
	b.WriteString("  stage: lang\n")
	fmt.Fprintf(b, "  image: %s\n", gitlabImage(opt.SelfHosted, []string{it.name}))
	b.WriteString("  variables:\n    GIT_DEPTH: \"0\"\n")
	b.WriteString("  script:\n")
	b.WriteString(installSteps("gitlab", "ubuntu-latest", []string{it.name}, opt))
	b.WriteString(testSteps("gitlab", []ciLang{it}, true))
	fmt.Fprintf(b, "    - harness check lint --lang %s\n", it.name)
	fmt.Fprintf(b, "    - harness check unit --lang %s\n", it.name)
	b.WriteString(shardUpload("gitlab", it.name) + "\n")
}

func gitlabImage(selfHosted bool, langs []string) string {
	if selfHosted || contains(langs, "go") {
		return "golang:latest"
	}
	return "buildpack-deps:stable"
}

// installSteps 渲染 CI 中安装 harness 的步骤：harness 自身仓库从源码构建；用户项目按 runner 平台下载固定版本归档并用 checksums.txt 校验（AC-051-1、AC-061-4）。
func installSteps(ci, runner string, langs []string, opt InitOptions) string {
	var b strings.Builder
	if ci == "github" {
		if opt.SelfHosted || contains(langs, "go") {
			b.WriteString("      - uses: actions/setup-go@v7\n        with:\n          go-version: stable\n")
		}
		if opt.SelfHosted {
			b.WriteString("      - name: 打临时的发布版本 tag\n        run: " + selfTag + "\n")
			b.WriteString("      - name: 安装 harness\n        run: go install ./cmd/harness\n")
			return b.String()
		}
		fmt.Fprintf(&b, "      - name: 安装 harness %s\n        run: |\n", opt.pin())
		for _, l := range githubDownloadLines(runner, opt.pin()) {
			b.WriteString("          " + l + "\n")
		}
		return b.String()
	}
	if opt.SelfHosted {
		return "    - " + selfTag + "\n    - go install ./cmd/harness\n"
	}
	archive := "harness_" + opt.pin() + "_linux_amd64.tar.gz"
	download := []string{
		"curl -fsSLO " + releaseURL + opt.pin() + "/" + archive,
		"curl -fsSLO " + releaseURL + opt.pin() + "/checksums.txt",
		"grep ' " + archive + "$' checksums.txt | sha256sum -c -",
		"tar -xzf " + archive + " harness",
		"install harness /usr/local/bin/harness",
	}
	for _, l := range download {
		b.WriteString("    - " + l + "\n")
	}
	return b.String()
}

func githubDownloadLines(runner, pin string) []string {
	r := strings.ToLower(runner)
	switch {
	case strings.HasPrefix(r, "macos"):
		archive := "harness_" + pin + "_darwin_arm64.tar.gz"
		return []string{
			"curl -fsSLO " + releaseURL + pin + "/" + archive,
			"curl -fsSLO " + releaseURL + pin + "/checksums.txt",
			"grep ' " + archive + "$' checksums.txt | shasum -a 256 -c -",
			"tar -xzf " + archive + " harness",
			"sudo install harness /usr/local/bin/harness",
		}
	case strings.HasPrefix(r, "windows"):
		archive := "harness_" + pin + "_windows_amd64.zip"
		return []string{
			"curl -fsSLO " + releaseURL + pin + "/" + archive,
			"curl -fsSLO " + releaseURL + pin + "/checksums.txt",
			"grep ' " + archive + "$' checksums.txt | sha256sum -c -",
			"unzip -o " + archive + " harness.exe",
			`mkdir -p "$HOME/bin" && mv harness.exe "$HOME/bin/harness.exe" && echo "$HOME/bin" >> "$GITHUB_PATH"`,
		}
	default:
		archive := "harness_" + pin + "_linux_amd64.tar.gz"
		return []string{
			"curl -fsSLO " + releaseURL + pin + "/" + archive,
			"curl -fsSLO " + releaseURL + pin + "/checksums.txt",
			"grep ' " + archive + "$' checksums.txt | sha256sum -c -",
			"tar -xzf " + archive + " harness",
			"sudo install harness /usr/local/bin/harness",
		}
	}
}

func rustSetup(ci string) string {
	if ci == "github" {
		return `      - name: Rust 工具链
        uses: taiki-e/install-action@v2
        with:
          tool: rust+rustfmt+clippy+llvm-tools-preview,cargo-nextest,cargo-llvm-cov
          fallback: none
`
	}
	return `    - |
      if ! command -v cargo >/dev/null 2>&1; then
        curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y --profile minimal --component clippy,rustfmt,llvm-tools-preview
        . "$HOME/.cargo/env"
      elif command -v rustup >/dev/null 2>&1; then
        rustup component add llvm-tools-preview
      fi
      if [ "$(uname -sm)" = "Linux x86_64" ]; then
        bin="${CARGO_HOME:-$HOME/.cargo}/bin"
        mkdir -p "$bin"
        curl -LsSf https://get.nexte.st/latest/linux | tar zxf - -C "$bin"
        curl -LsSf https://github.com/taiki-e/cargo-llvm-cov/releases/latest/download/cargo-llvm-cov-x86_64-unknown-linux-gnu.tar.gz | tar zxf - -C "$bin"
        export PATH="$bin:$PATH"
      else
        cargo install --locked cargo-nextest cargo-llvm-cov
      fi
`
}

// 由仓库根的 harness 解析运行目录与测试命令，避免把命令或凭据复制到 CI。
func testSteps(ci string, items []ciLang, shard bool) string {
	var b strings.Builder
	for _, it := range items {
		if it.name == "rust" {
			b.WriteString(rustSetup(ci))
		}
		cmd := "harness check integration"
		if shard {
			cmd += " --lang " + it.name
		}
		indent := "    "
		if ci == "github" {
			indent = "      "
		}
		if it.test == "" {
			fmt.Fprintf(&b, "%s# 请先在 harness.json 配置 tools.%s.test 和 testReports，参见 docs/lang/%s.md。\n", indent, it.name, it.name)
		}
		if ci == "github" {
			fmt.Fprintf(&b, "      - name: 集成测试（%s）\n        run: %s\n", it.name, cmd)
		} else {
			fmt.Fprintf(&b, "    - %s\n", cmd)
		}
	}
	return b.String()
}

func ciProductConfig(ci string, opt InitOptions) []byte {
	var b strings.Builder
	b.WriteString("# 由 harness init 生成。修改后 harness check（规则 cfg.02）会失败；需要调整时删除本文件并重新运行 harness init --mode product。\n")
	if ci == "gitlab" {
		b.WriteString("harness:\n")
		fmt.Fprintf(&b, "  image: %s\n", gitlabImage(opt.SelfHosted, nil))
		b.WriteString("  variables:\n    GIT_DEPTH: \"0\"\n  script:\n")
		b.WriteString(installSteps("gitlab", "ubuntu-latest", nil, opt))
		b.WriteString("    - harness check prd term ui approve\n")
		return []byte(b.String())
	}
	b.WriteString("name: harness\non: [push, pull_request]\njobs:\n  harness:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: actions/checkout@v7\n        with:\n          fetch-depth: 0\n")
	b.WriteString(installSteps("github", "ubuntu-latest", nil, opt))
	b.WriteString("      - name: harness check (product)\n        run: harness check prd term ui approve\n")
	return []byte(b.String())
}
