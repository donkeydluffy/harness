package toolrun

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"slices"

	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// Integration 只执行项目中声明的测试命令，逐语言独立发布运行记录。
//
// harness:IF-097
func Integration(s *workspace.Snapshot, only string) error {
	langs, err := selectLangs(s, only)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(s.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	ran := false
	for _, name := range langs {
		if !slices.ContainsFunc(s.Sources, func(f *workspace.SourceFile) bool { return f.Lang.Name() == name }) {
			continue
		}
		ran = true
		if err := integrate(root, s, name); err != nil {
			return fmt.Errorf("%s 集成测试失败：%w，请运行 harness check integration --lang %s", name, err, name)
		}
	}
	if !ran {
		return fmt.Errorf("没有可验证的源码，请检查 languages、sourcePaths 和 tools 后运行 harness check integration")
	}
	return nil
}

func publishRun(root *os.Root, r workspace.IntegrationRun) error {
	p := workspace.IntegrationPath(r.Language)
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

func integrate(root *os.Root, s *workspace.Snapshot, name string) (result error) {
	r := workspace.IntegrationRun{Version: 1, Language: name}
	if err := publishRun(root, r); err != nil {
		return err
	}
	r, err := s.IntegrationRun(name)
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
	owners, err := s.ReportOwners(paths)
	if err != nil {
		return err
	}
	keep := map[string]string{}
	backup := path.Join(".harness/session", "reports-"+rand.Text())
	var move []string
	for _, p := range paths {
		l := owners[p]
		if l == "" {
			return fmt.Errorf("无法确定报告归属 %s", p)
		}
		fi, err := root.Lstat(p)
		if err != nil || !fi.Mode().IsRegular() {
			return fmt.Errorf("非法报告路径 %s", p)
		}
		if l != name {
			b, err := root.ReadFile(p)
			if err != nil {
				return err
			}
			keep[p] = workspace.Digest(b)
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
	_, exit := run(dir, s.Config.Lang(name).Test)
	r.ExitCode = &exit
	if exit != 0 {
		if err := publishRun(root, r); err != nil {
			return err
		}
		return fmt.Errorf("tools.%s.test 退出码 %d，请检查工具是否已安装及测试输出", name, exit)
	}
	after, err := workspace.Load(s.Root, workspace.LoadOptions{WithSources: true})
	if err != nil {
		return err
	}
	latest, err := after.IntegrationRun(name)
	if err != nil || latest.IntegrationInputs != r.IntegrationInputs {
		return fmt.Errorf("执行期间测试输入已变化")
	}
	paths, err = after.ReportPaths()
	if err != nil {
		return err
	}
	owners, err = after.ReportOwners(paths)
	if err != nil {
		return err
	}
	for _, p := range paths {
		if fi, e := root.Lstat(p); e != nil || !fi.Mode().IsRegular() {
			return fmt.Errorf("非法报告路径 %s", p)
		}
		b, err := root.ReadFile(p)
		if err != nil {
			return err
		}
		hash := workspace.Digest(b)
		if old, ok := keep[p]; ok && old == hash {
			delete(keep, p)
			continue
		}
		if owners[p] != name {
			return fmt.Errorf("报告路径冲突 %s", p)
		}
		if err := completeReport(p, b); err != nil {
			return err
		}
		r.Reports = append(r.Reports, workspace.ReportDigest{Path: p, Hash: hash})
	}
	for p := range keep {
		return fmt.Errorf("其他分片报告被移除 %s", p)
	}
	if len(r.Reports) == 0 {
		return fmt.Errorf("未生成新报告，请检查 testReports 和 %s", backup)
	}
	r.Complete = true
	return publishRun(root, r)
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
