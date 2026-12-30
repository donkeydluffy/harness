package toolrun

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"runtime"
	"slices"
	"strings"

	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// Integration 只执行项目中声明的测试命令，逐语言独立发布运行记录。
//
// harness:IF-097
func Integration(s *workspace.Snapshot, only string) error {
	return IntegrationPlatform(s, only, "")
}

// IntegrationPlatform 执行主平台或指定目标操作系统的补充集成测试并发布对应运行记录（FR-120，ADR-062）。
func IntegrationPlatform(s *workspace.Snapshot, only, platform string) error {
	if platform != "" {
		if only == "" {
			return fmt.Errorf("--platform 需要同时指定 --lang")
		}
		if !workspace.ValidPlatform(platform) {
			return fmt.Errorf("平台标识无效 %q", platform)
		}
		if platform != runtime.GOOS {
			return fmt.Errorf("平台 %s 与当前运行系统 %s 不一致，禁止跨平台伪造集成证据", platform, runtime.GOOS)
		}
	}
	langs, err := selectLangs(s, only)
	if err != nil {
		return err
	}
	if platform != "" && strings.TrimSpace(s.Config.Lang(only).PlatformTests[platform]) == "" {
		return fmt.Errorf("未配置 tools.%s.platformTests.%s", only, platform)
	}
	root, err := os.OpenRoot(s.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	if platform == "" {
		if err := retireRemoved(root, s); err != nil {
			return err
		}
	}
	ran := false
	for _, name := range langs {
		if !slices.ContainsFunc(s.Sources, func(f *workspace.SourceFile) bool { return f.Lang.Name() == name }) {
			continue
		}
		ran = true
		if err := withRunLockTarget(root, name, platform, func() error {
			fresh, e := workspace.Load(s.Root, workspace.LoadOptions{WithSources: true})
			if e != nil {
				return e
			}
			if !slices.Contains(fresh.Config.Languages, name) {
				return fmt.Errorf("%s 语言配置已变化", name)
			}
			if platform != "" && strings.TrimSpace(fresh.Config.Lang(name).PlatformTests[platform]) == "" {
				return fmt.Errorf("未配置 tools.%s.platformTests.%s", name, platform)
			}
			return integrateTarget(root, fresh, name, platform)
		}); err != nil {
			rerun := fmt.Sprintf("harness check integration --lang %s", name)
			if platform != "" {
				rerun += " --platform " + platform
			}
			return fmt.Errorf("%s 集成测试失败：%w，请运行 %s", name, err, rerun)
		}
	}
	if !ran {
		return fmt.Errorf("没有可验证的源码，请检查 languages、sourcePaths 和 tools 后运行 harness check integration")
	}
	return nil
}

func publishRun(root *os.Root, r workspace.IntegrationRun) error {
	p := workspace.IntegrationPathFor(r.Language, r.Platform)
	if err := root.MkdirAll(path.Dir(p), 0755); err != nil {
		return err
	}
	tmp := p + "." + rand.Text()
	b, _ := json.MarshalIndent(r, "", "  ")
	if err := root.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	defer root.Remove(tmp)
	return root.Rename(tmp, p)
}

func targetKey(name, platform string) string {
	if platform == "" {
		return name
	}
	return name + "--" + platform
}

func integrate(root *os.Root, s *workspace.Snapshot, name string) error {
	return integrateTarget(root, s, name, "")
}

func integrateTarget(root *os.Root, s *workspace.Snapshot, name, platform string) (result error) {
	id := rand.Text()
	target := targetKey(name, platform)
	recPath := workspace.IntegrationPathFor(name, platform)
	r := workspace.IntegrationRun{Version: workspace.IntegrationVersion, Language: name, Platform: platform, RunID: id}
	if err := publishRun(root, r); err != nil {
		return err
	}
	publish := func(rec workspace.IntegrationRun) error {
		raw, err := root.ReadFile(recPath)
		var current workspace.IntegrationRun
		if err != nil || json.Unmarshal(raw, &current) != nil || current.RunID != id || current.Complete || current.Language != name || current.Platform != platform || current.Version != workspace.IntegrationVersion {
			return fmt.Errorf("运行标识不符，保留现场")
		}
		return publishRun(root, rec)
	}
	r, err := s.IntegrationRunFor(name, platform)
	r.RunID = id
	if err != nil {
		return err
	}
	cwd, dir := langCwd(s, name)
	if st, err := root.Stat(cwd); err != nil || !st.IsDir() || !hasSourcesInCwd(s, name, cwd) {
		return fmt.Errorf("tools.%s.cwd 无效或没有源码：%s", name, cwd)
	}
	if err := root.MkdirAll(path.Join(cwd, ".harness/reports"), 0755); err != nil {
		return err
	}
	paths, err := s.ReportPaths()
	if err != nil {
		return err
	}
	targets, err := s.ReportTargets(paths)
	if err != nil {
		return err
	}
	backup := path.Join(".harness/session", "reports-"+rand.Text())
	var move []string
	for _, p := range paths {
		if targets[p] != target {
			continue
		}
		move = append(move, p)
	}
	if len(move) > 0 {
		defer func() {
			if result != nil {
				result = fmt.Errorf("%w，旧报告找回目录 %s", result, backup)
			}
		}()
	}
	for _, p := range move {
		dst := path.Join(backup, p)
		if err := root.MkdirAll(path.Dir(dst), 0700); err != nil {
			return err
		}
		if err := root.Rename(p, dst); err != nil {
			return fmt.Errorf("隔离 %s 至 %s：%w", p, dst, err)
		}
	}
	if _, err := s.ReportTargets(paths); err != nil {
		return err
	}
	cmd := s.Config.Lang(name).Test
	if platform != "" {
		cmd = s.Config.Lang(name).PlatformTests[platform]
	}
	exit, err := executeIntegrationTarget(root, target, id, dir, cmd)
	if err != nil {
		return err
	}
	r.ExitCode = &exit
	if exit != 0 {
		if err := publish(r); err != nil {
			return err
		}
		if platform == "" && name == "rust" && cmd == "cargo nextest run --profile ci" {
			return fmt.Errorf("tools.rust.test 退出码 %d，请检查测试输出和 Rust 工具链，缺少 nextest 时运行 cargo install --locked cargo-nextest", exit)
		}
		if platform != "" {
			return fmt.Errorf("tools.%s.platformTests.%s 退出码 %d，请检查工具是否已安装及测试输出", name, platform, exit)
		}
		return fmt.Errorf("tools.%s.test 退出码 %d，请检查工具是否已安装及测试输出", name, exit)
	}
	after, err := workspace.Load(s.Root, workspace.LoadOptions{WithSources: true})
	if err != nil {
		return err
	}
	latest, err := after.IntegrationRunFor(name, platform)
	if err != nil || latest.IntegrationInputs != r.IntegrationInputs {
		return fmt.Errorf("执行期间测试输入已变化")
	}
	paths, err = after.ReportPaths()
	if err != nil {
		return err
	}
	targets, err = after.ReportTargets(paths)
	if err != nil {
		return err
	}
	for _, p := range paths {
		if targets[p] != target {
			continue
		}
		if fi, e := root.Lstat(p); e != nil || !fi.Mode().IsRegular() {
			return fmt.Errorf("非法报告路径 %s", p)
		}
		b, err := root.ReadFile(p)
		if err != nil {
			return err
		}
		hash := workspace.Digest(b)
		if err := completeReport(p, b); err != nil {
			return err
		}
		r.Reports = append(r.Reports, workspace.ReportDigest{Path: p, Hash: hash})
	}
	if len(r.Reports) == 0 {
		return fmt.Errorf("未生成新报告，请检查 testReports 和 %s", backup)
	}
	r.Complete = true
	if err := publish(r); err != nil {
		return err
	}
	return stageCIPlatform(root, name, platform, "integration", r.Reports)
}

func completeReport(p string, b []byte) error {
	cases, err := testreport.ParseIntegration(p, bytes.NewReader(b))
	if err != nil {
		return err
	}
	if len(cases) == 0 {
		return fmt.Errorf("%s：报告为空", p)
	}
	for _, c := range cases {
		if c.Status == testreport.Failed || c.Name == "" {
			return fmt.Errorf("%s：测试失败或缺少名称 %s", p, c.Name)
		}
	}
	return nil
}
