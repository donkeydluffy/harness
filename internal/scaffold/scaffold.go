// Package scaffold 生成项目骨架：产物模板、语言配置包、项目配置、代理 hook 配置（MOD-13）。
// 模板通过 go:embed 打包进二进制（AC-N002-2）。
package scaffold

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/adapter"
	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/vcs"
	"github.com/donkeydluffy/harness/internal/version"
	"github.com/donkeydluffy/harness/internal/workspace"
)

//go:embed all:templates
var templates embed.FS

// InitOptions 是 init 的选项（IF-020）。
type InitOptions struct {
	Languages []string
	Agents    []string // 为空时为 claudecode
	CI        string
	Binary    string // hook 配置中调用的 harness 命令，为空时为 harness
	// SelfHosted 表示目标项目就是 harness 自身（go.mod 的模块路径为 modulePath）：
	// CI 从当前提交的源码构建 harness，生成文件与同一提交的模板一致。
	SelfHosted bool
	Version    string // 当前 harness 版本（IF-037）
	CIVersion  string // --ci-version；为空时用 Version
	Mode       string // ""（标准代码模式）或 "product"（独立产品模式，AC-080-1）
}

// pin 返回 CI 中固定的 harness 版本。
func (o InitOptions) pin() string {
	if o.CIVersion != "" {
		return strings.TrimPrefix(o.CIVersion, "v")
	}
	return o.Version
}

// VersionError 表示 CI 要固定的版本不是发布版本号（AC-051-2）。
type VersionError struct {
	Version string
	detail  string
}

func (e *VersionError) Error() string {
	if e.detail != "" {
		return e.detail
	}
	return fmt.Sprintf("当前 harness 版本 %q 不是发布版本号，生成的 CI 无法固定 harness 版本；改用发布版的 harness，或用 --ci-version <版本> 指定支持所需模板的固定版本", e.Version)
}

// gateIgnoreFile 是忽略门禁运行时目录的 .gitignore。
const gateIgnoreFile = ".harness/.gitignore"

// selfHosted 判断 root 下 go.mod 的模块路径是否为 harness 自身。
func selfHosted(root string) bool {
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[0] == "module" {
			return f[1] == modulePath
		}
	}
	return false
}

// Result 是 init 的结果（IF-020）：Written 为新写入的文件，Skipped 为已存在且内容不同而未覆盖的文件。
type Result struct{ Written, Skipped []string }

// UnsupportedError 表示选项中有不支持的语言或代理。
type UnsupportedError struct {
	What, Name string
	Supported  []string
}

func (e *UnsupportedError) Error() string {
	return fmt.Sprintf("不支持的%s %q，支持：%s", e.What, e.Name, strings.Join(e.Supported, ", "))
}

// Languages 返回有语言配置包（IF-034）的语言。
func Languages() []string {
	var out []string
	for _, l := range lang.All() {
		if _, ok := lang.PackFor(l.Name()); ok {
			out = append(out, l.Name())
		}
	}
	return out
}

// modulePath 是 CI 模板中安装 harness 用的模块路径，与 go.mod 的模块路径一致。
const modulePath = "github.com/donkeydluffy/harness"

// ciFiles 是 --ci 的取值与生成的 CI 配置文件。
var ciFiles = map[string]string{"github": ".github/workflows/harness.yml", "gitlab": ".gitlab-ci.yml"}

// gitHooks 是安装到 .git/hooks 的 hook。
var gitHooks = []string{"commit-msg", "pre-commit"}

// generatedMark 是 harness 生成的 git hook 第二行的开头。已有的 hook 带这一标记而内容不同，
// 是旧版 harness 生成的，直接替换；去掉了标记的视为人改过，跳过（AC-013-3）。
const generatedMark = "# 由 harness init 生成"

func generatedHook(b []byte) bool {
	lines := strings.SplitN(string(b), "\n", 3)
	return len(lines) >= 2 && strings.HasPrefix(lines[1], generatedMark)
}

// GitHooksDir 返回项目的 git hook 目录；不是 git 仓库（或 .git 不是目录，如工作树）时 ok 为 false。
func GitHooksDir(root string) (dir string, ok bool) {
	fi, err := os.Stat(filepath.Join(root, ".git"))
	if err != nil || !fi.IsDir() {
		return "", false
	}
	return filepath.Join(root, ".git", "hooks"), true
}

// Generate 写入模板；已存在且内容相同的文件不动，内容不同的跳过并列入 Skipped（AC-001-2）。
// 选项不合法时不写任何文件（AC-001-1/E1）。git 仓库中同时安装 commit-msg、pre-commit hook（AC-013-3），
// 旧版生成的 hook（带生成标记）替换。
//
// harness:IF-020
func Generate(root string, opt InitOptions) (Result, error) {
	opt.SelfHosted = selfHosted(root)
	if !opt.SelfHosted && !version.Release(opt.pin()) {
		return Result{}, &VersionError{Version: opt.pin()}
	}
	files, err := filesFor(root, opt)
	if err != nil {
		return Result{}, err
	}
	exec := map[string]bool{}
	if _, ok := GitHooksDir(root); ok {
		for _, h := range gitHooks {
			b, err := templates.ReadFile("templates/githooks/" + h)
			if err != nil {
				return Result{}, err
			}
			p := ".git/hooks/" + h
			files[p], exec[p] = render(b, opt), true
		}
	}
	var paths []string
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var res Result
	for _, p := range paths {
		abs := filepath.Join(root, filepath.FromSlash(p))
		old, err := os.ReadFile(abs)
		switch {
		case err == nil && bytes.Equal(old, files[p]):
			continue
		case err == nil && !(exec[p] && generatedHook(old)):
			res.Skipped = append(res.Skipped, p)
			continue
		case err != nil && !errors.Is(err, fs.ErrNotExist):
			return res, err
		}
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			return res, fmt.Errorf("无法创建目录 %s：%w", filepath.Dir(abs), err)
		}
		mode := os.FileMode(0o644)
		if exec[p] {
			mode = 0o755
		}
		if err := os.WriteFile(abs, files[p], mode); err != nil {
			return res, fmt.Errorf("无法写入 %s：%w", abs, err)
		}
		res.Written = append(res.Written, p)
	}
	return res, nil
}

// Files 返回 init 生成的全部文件（仓库相对路径 → 内容）。
func Files(opt InitOptions) (map[string][]byte, error) {
	return filesFor("", opt)
}

func filesFor(root string, opt InitOptions) (map[string][]byte, error) {
	mode := strings.TrimSpace(opt.Mode)
	if mode != "" && mode != "product" {
		return nil, &UnsupportedError{"模式", mode, []string{"product"}}
	}
	agents := opt.Agents
	if len(agents) == 0 {
		agents = []string{"claudecode"}
	}
	binary := opt.Binary
	if binary == "" {
		binary = "harness"
	}
	ci := opt.CI
	if ci == "" {
		ci = "github"
	}
	ciPath, ok := ciFiles[ci]
	if !ok {
		return nil, &UnsupportedError{"CI", ci, []string{"github", "gitlab"}}
	}
	out := map[string][]byte{}
	// 门禁的快照与会话计数是运行时状态：用 .harness/ 下的 .gitignore 忽略它们（连同它自身），
	// 不改项目根目录的 .gitignore，也不需要提交。
	out[gateIgnoreFile] = []byte("snap/\nsession/\n.gitignore\n")

	if mode == "product" {
		prdBytes, err := templates.ReadFile("templates/artifacts/docs/PRD.md")
		if err != nil {
			return nil, err
		}
		out["docs/PRD.md"] = prdBytes
		out[workspace.ConfigFile] = []byte("{\n  \"mode\": \"product\"\n}\n")
		b, err := targetCI(ci, &workspace.Config{Mode: "product"}, opt)
		if err != nil {
			return nil, err
		}
		out[ciPath] = b
		managed := map[string][]byte{ciPath: b}
		for _, name := range agents {
			a, ok := adapter.Get(name)
			if !ok {
				return nil, &UnsupportedError{"代理", name, adapter.Names()}
			}
			if err := agentFilesForMode(managed, a, binary, true); err != nil {
				return nil, err
			}
		}
		for p, content := range managed {
			out[p] = content
		}
		mfBytes, err := marshalManifestDeterministic(buildManifest(nil, opt, mode, agents, ci, managed, collectHookOwned(agents, binary), nil))
		if err != nil {
			return nil, err
		}
		out[lock.ManifestFile] = mfBytes
		return out, nil
	}

	supported := Languages()
	if len(opt.Languages) == 0 {
		return nil, &UnsupportedError{"语言", "", supported}
	}
	if err := copyTree(out, "templates/artifacts"); err != nil {
		return nil, err
	}
	baseline := "origin/main"
	if root != "" {
		baseline = vcs.DefaultBaseline(root)
	}
	cfg := struct {
		Languages   []string                     `json:"languages"`
		SourcePaths []string                     `json:"sourcePaths"`
		Baseline    string                       `json:"baseline"`
		Tools       map[string]map[string]string `json:"tools"`
	}{Languages: []string{}, SourcePaths: []string{}, Baseline: baseline, Tools: map[string]map[string]string{}}
	for _, name := range opt.Languages {
		if !contains(supported, name) {
			return nil, &UnsupportedError{"语言", name, supported}
		}
		if contains(cfg.Languages, name) {
			continue
		}
		cfg.Languages = append(cfg.Languages, name)
		pack, _ := lang.PackFor(name)
		// 写明各语言的格式化与静态检查命令，项目可直接修改（AC-014-1、AC-014-3）。
		cfg.Tools[name] = map[string]string{"format": pack.Format.Cmd, "lint": pack.Lint.Cmd}
		for _, p := range pack.SourcePaths {
			if !contains(cfg.SourcePaths, p) {
				cfg.SourcePaths = append(cfg.SourcePaths, p)
			}
		}
		if err := copyTree(out, "templates/langs/"+name+"/files"); err != nil {
			return nil, err
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // 命令中的 >、& 原样写出
	enc.SetIndent("", "  ")
	enc.Encode(cfg)
	out[workspace.ConfigFile] = buf.Bytes()
	ciCfg := &workspace.Config{Languages: cfg.Languages, Tools: cfg.Tools}
	if root != "" {
		if _, err := os.Stat(filepath.Join(root, workspace.ConfigFile)); err == nil {
			if existing, err := workspace.LoadConfig(filepath.Join(root, workspace.ConfigFile)); err == nil {
				ciCfg = existing
			}
		}
	}
	b, err := targetCI(ci, ciCfg, opt)
	if err != nil {
		return nil, err
	}
	out[ciPath] = b
	managed := map[string][]byte{ciPath: b}
	for _, name := range agents {
		a, ok := adapter.Get(name)
		if !ok {
			return nil, &UnsupportedError{"代理", name, adapter.Names()}
		}
		if err := agentFilesForMode(managed, a, binary, false); err != nil {
			return nil, err
		}
	}
	for p, content := range managed {
		out[p] = content
	}
	mfBytes, err := marshalManifestDeterministic(buildManifest(nil, opt, mode, agents, ci, managed, collectHookOwned(agents, binary), nil))
	if err != nil {
		return nil, err
	}
	out[lock.ManifestFile] = mfBytes
	return out, nil
}

var productSkills = []string{"clarify", "change", "ui"}

// agentFilesForMode 放入一个代理的生成文件：hook 配置、skill 目录下的 skill（产品模式仅分发 clarify/change/ui）
// 与代理说明 docs/agents/<代理>.md（AC-044-2、AC-044-3、AC-044-4、AC-080-1）。
func agentFilesForMode(out map[string][]byte, a adapter.Adapter, binary string, productMode bool) error {
	p, content := a.HookConfig(binary)
	out[p] = content
	if productMode {
		for _, sk := range productSkills {
			if err := copyTreeTo(out, "templates/skills/"+sk, path.Join(a.SkillDir(), sk)); err != nil {
				return err
			}
		}
	} else if err := copyTreeTo(out, "templates/skills", a.SkillDir()); err != nil {
		return err
	}
	doc, err := templates.ReadFile("templates/agents/" + a.Name() + "/README.md")
	if err != nil {
		return fmt.Errorf("代理 %s 缺少说明模板：%w", a.Name(), err)
	}
	out["docs/agents/"+a.Name()+".md"] = doc
	return nil
}

// render 替换模板中的 {{binary}} 与 {{module}}。
func render(b []byte, opt InitOptions) []byte {
	binary := opt.Binary
	if binary == "" {
		binary = "harness"
	}
	s := strings.ReplaceAll(string(b), "{{binary}}", binary)
	return []byte(strings.ReplaceAll(s, "{{module}}", modulePath))
}

// copyTree 把内嵌目录 dir 下的文件按相对路径放入 out。
func copyTree(out map[string][]byte, dir string) error { return copyTreeTo(out, dir, "") }

// copyTreeTo 把内嵌目录 dir 下的文件放到项目的 to 目录下（to 为空时为项目根目录）。
func copyTreeTo(out map[string][]byte, dir, to string) error {
	return fs.WalkDir(templates, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := templates.ReadFile(p)
		if err != nil {
			return err
		}
		out[path.Join(to, strings.TrimPrefix(p, dir+"/"))] = b
		return nil
	})
}

func contains(list []string, x string) bool {
	for _, v := range list {
		if v == x {
			return true
		}
	}
	return false
}
