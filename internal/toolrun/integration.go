package toolrun

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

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

// 多语言共用目录时，显式输出或按语言命名的文件必须有唯一归属。
var reportArg = regexp.MustCompile(`(?:^|[\s=>"'();])([^\s"'<>;|()=]+\.(?:jsonl|xml|json))\b`)

func outputs(s *workspace.Snapshot, name string) (map[string]string, error) {
	owners := map[string]string{}
	for _, l := range s.Config.Languages {
		cwd, _ := langCwd(s, l)
		if !filepath.IsLocal(cwd) {
			return nil, fmt.Errorf("tools.%s.cwd 越界 %s", l, cwd)
		}
		for _, m := range reportArg.FindAllStringSubmatch(s.Config.Lang(l).Test, -1) {
			p := path.Join(cwd, m[1])
			if path.IsAbs(m[1]) || !filepath.IsLocal(p) || strings.HasPrefix(p, ".git/") || p == "harness.json" {
				return nil, fmt.Errorf("报告路径越界 %s", m[1])
			}
			if other := owners[p]; other != "" && other != l && (other == name || l == name) {
				return nil, fmt.Errorf("报告路径冲突 %s", p)
			}
			owners[p] = l
		}
	}
	return owners, nil
}

func owner(s *workspace.Snapshot, explicit map[string]string, p string) string {
	if v := explicit[p]; v != "" {
		return v
	}
	for _, l := range s.Config.Languages {
		if strings.TrimSuffix(path.Base(p), path.Ext(p)) == l {
			return l
		}
	}
	if len(s.Config.Languages) == 1 && (strings.Contains("/"+p, "/.harness/reports/") || slices.Contains(s.Config.TestReports, p)) {
		return s.Config.Languages[0]
	}
	return ""
}

func integrate(root *os.Root, s *workspace.Snapshot, name string) error {
	r := workspace.IntegrationRun{Version: 1, Language: name}
	if err := publishRun(root, r); err != nil {
		return err
	}
	r, err := s.IntegrationRun(name)
	if err != nil {
		return err
	}
	explicit, err := outputs(s, name)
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
	keep := map[string]string{}
	backup := path.Join(".harness/session", "reports-"+rand.Text())
	for _, p := range paths {
		l := owner(s, explicit, p)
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
		if owner(s, explicit, p) != name {
			return fmt.Errorf("报告路径冲突 %s", p)
		}
		if err := completeReport(p, b); err != nil {
			return fmt.Errorf("%s：%w", p, err)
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
	cases, err := testreport.ParseReport(p, bytes.NewReader(b))
	if err != nil {
		return err
	}
	if len(cases) == 0 {
		return fmt.Errorf("报告为空")
	}
	for _, c := range cases {
		if c.Status == testreport.Failed || c.Name == "" {
			return fmt.Errorf("测试失败或缺少名称 %s", c.Name)
		}
	}
	if strings.EqualFold(path.Ext(p), ".xml") {
		// 普通解析器只消费首个元素，执行器还需拒绝截断、尾随内容及缺失的用例。
		dec := xml.NewDecoder(bytes.NewReader(b))
		var suite struct {
			Tests *int `xml:"tests,attr"`
		}
		if err := dec.Decode(&suite); err != nil {
			return err
		}
		if suite.Tests != nil && *suite.Tests != len(cases) {
			return fmt.Errorf("JUnit 用例数不匹配")
		}
		for {
			token, err := dec.Token()
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return err
			}
			if data, ok := token.(xml.CharData); ok && len(bytes.TrimSpace(data)) == 0 {
				continue
			}
			if _, ok := token.(xml.Comment); !ok {
				return fmt.Errorf("JUnit 存在多余内容")
			}
		}
	}
	pending := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, 16<<20)
	for sc.Scan() {
		var e struct{ Action, Package, Test string }
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return err
		}
		key := e.Package + "\x00" + e.Test
		switch e.Action {
		case "start", "run":
			pending[key] = true
		case "pass", "skip":
			delete(pending, key)
		case "fail":
			return fmt.Errorf("报告含失败结果")
		}
	}
	if len(pending) > 0 {
		return fmt.Errorf("报告不完整")
	}
	return sc.Err()
}
