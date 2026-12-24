package workspace

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/testreport"
)

type IntegrationInputs struct {
	SourceHash string `json:"sourceHash"`
	TestHash   string `json:"testHash"`
	ConfigHash string `json:"configHash"`
}

type ReportDigest struct {
	Path string `json:"path"`
	Hash string `json:"hash"`
}

const IntegrationVersion = 2

type IntegrationRun struct {
	RunID       string `json:"runId"`
	Version     int    `json:"version"`
	Language    string `json:"language"`
	Cwd         string `json:"cwd"`
	CommandHash string `json:"commandHash"`
	ExitCode    *int   `json:"exitCode"`
	Complete    bool   `json:"complete"`
	IntegrationInputs
	Reports []ReportDigest `json:"reports"`
}

func Digest(data []byte) string { return fmt.Sprintf("sha256:%x", sha256.Sum256(data)) }

func IntegrationPath(name string) string { return ".harness/reports/integration-" + name + ".json" }

// IntegrationInputs 按语言及显式依赖分组计算验证输入。
//
// harness:IF-096
func (s *Snapshot) IntegrationInputs(language string) (IntegrationInputs, error) {
	var inputs IntegrationInputs
	if language == "" || !s.hasLangSource(language, false) || len(s.Config.Languages) > 0 && !slices.Contains(s.Config.Languages, language) {
		return inputs, fmt.Errorf("%s 没有已加载的验证输入", language)
	}
	var sources, tests []*SourceFile
	for _, f := range s.Sources {
		if f.Lang.Name() != language && !MatchAny(s.Config.IntegrationInputs[language], f.Path) {
			continue
		}
		if _, err := f.Content(); err != nil {
			return inputs, err
		}
		if f.Kind == lang.NotTest {
			sources = append(sources, f)
		} else if f.Lang.Name() == language {
			tests = append(tests, f)
		}
	}
	inputs.SourceHash, inputs.TestHash = hashFiles(sources), hashFiles(tests)
	var err error
	inputs.ConfigHash, err = s.inputConfigHash(language)
	return inputs, err
}

// IntegrationRun 仅构造输入，必须由执行器在测试成功后补齐输出和退出信息。
func (s *Snapshot) IntegrationRun(name string) (IntegrationRun, error) {
	inputs, err := s.IntegrationInputs(name)
	set := s.Config.Lang(name)
	if err == nil && set.Test == "" {
		err = fmt.Errorf("请配置 tools.%s.test 和 testReports", name)
	}
	return IntegrationRun{Version: IntegrationVersion, Language: name, Cwd: path.Clean(strings.ReplaceAll(set.Cwd, "\\", "/")), CommandHash: Digest([]byte(set.Test)), IntegrationInputs: inputs}, err
}

// ReportPaths 返回去重后的项目相对路径，排除证据记录本身。
func (s *Snapshot) ReportPaths() ([]string, error) {
	globs := slices.Clone(s.Config.TestReports)
	for _, name := range s.Config.Languages {
		cwd := s.Config.Lang(name).Cwd
		if cwd != "." {
			for _, g := range s.Config.TestReports {
				if strings.HasPrefix(g, ".harness/reports/") {
					globs = append(globs, path.Join(cwd, g))
				}
			}
		}
	}
	var paths []string
	for _, g := range globs {
		if !filepath.IsLocal(g) {
			return nil, fmt.Errorf("报告路径越界 %s", g)
		}
		matches, err := filepath.Glob(filepath.Join(s.Root, filepath.FromSlash(g)))
		if err != nil {
			return nil, err
		}
		for _, m := range matches {
			rel, _ := filepath.Rel(s.Root, m)
			rel = filepath.ToSlash(rel)
			if ok, _ := path.Match(IntegrationPath("*"), rel); !ok {
				paths = append(paths, rel)
			}
		}
	}
	slices.Sort(paths)
	return slices.Compact(paths), nil
}

func (s *Snapshot) loadReports() {
	problem := func(p, reason string) { s.IntegrationProblems = append(s.IntegrationProblems, p+"："+reason) }
	root, err := os.OpenRoot(s.Root)
	if err != nil {
		problem(s.Root, err.Error())
		return
	}
	defer root.Close()
	expected := map[string]string{}
	languages := map[string]string{}
	runs := map[string]bool{}
	rerun := func(language string) string {
		if len(s.Config.Languages) > 0 && !slices.Contains(s.Config.Languages, language) {
			return "，请核对已移除语言的记录并运行 harness check integration"
		}
		return "，请运行 harness check integration --lang " + language
	}
	records, _ := fs.Glob(root.FS(), IntegrationPath("*"))
	for _, p := range records {
		var r IntegrationRun
		data, err := root.ReadFile(p)
		language := strings.TrimSuffix(strings.TrimPrefix(path.Base(p), "integration-"), ".json")
		if err != nil || json.Unmarshal(data, &r) != nil || r.Language != language || language == "" || r.Version != IntegrationVersion || strings.TrimSpace(r.RunID) == "" || runs[r.RunID] {
			problem(p, "运行记录损坏、版本过旧或运行标识无效"+rerun(language))
			continue
		}
		runs[r.RunID] = true
		if !r.Complete || r.ExitCode == nil || *r.ExitCode != 0 || len(r.Reports) == 0 {
			problem(p, "运行未完成或失败"+rerun(language))
			continue
		}
		current, err := s.IntegrationRun(r.Language)
		var previous string
		for _, f := range r.Reports {
			if f.Path <= previous || !fs.ValidPath(f.Path) || f.Hash == "" {
				problem(p, "报告路径或顺序无效 "+f.Path+rerun(language))
			}
			previous = f.Path
			languages[f.Path] = language
			if _, ok := expected[f.Path]; ok {
				problem(f.Path, "报告归属冲突")
			}
			expected[f.Path] = f.Hash
			if err != nil {
				problem(f.Path, "测试输入或命令已变化："+err.Error()+rerun(language))
			} else if current.Cwd != r.Cwd || current.CommandHash != r.CommandHash || current.IntegrationInputs != r.IntegrationInputs {
				problem(f.Path, "测试输入或命令已变化"+rerun(language))
			}
		}
	}
	paths, err := s.ReportPaths()
	if err != nil {
		problem("testReports", err.Error())
		return
	}
	owners, ownerErr := s.ReportOwners(paths)
	for _, p := range paths {
		raw, err := root.ReadFile(filepath.FromSlash(p))
		hash, ok := expected[p]
		delete(expected, p)
		if err != nil {
			problem(p, err.Error())
			continue
		}
		if !ok {
			language := owners[p]
			if language == "" {
				language = strings.TrimSuffix(path.Base(p), path.Ext(p))
			}
			problem(p, "缺失运行记录"+rerun(language))
		} else if hash != Digest(raw) {
			problem(p, "报告内容已变化"+rerun(languages[p]))
		} else if len(s.Config.Languages) > 0 && (ownerErr != nil || owners[p] != languages[p]) {
			problem(p, "报告归属冲突"+rerun(languages[p]))
		}
		cases, err := testreport.ParseIntegration(p, bytes.NewReader(raw))
		if err != nil && !ok {
			// 无成功记录的历史或失败报告仅保留诊断，仍由缺证和完整性错误阻断验收。
			problem(p, err.Error())
			cases, err = testreport.ParseReport(p, bytes.NewReader(raw))
		}
		if err != nil {
			problem(p, err.Error())
			continue
		}
		if len(cases) == 0 {
			problem(p, "测试报告为空")
		}
		if ok {
			for _, tc := range cases {
				if tc.Status == testreport.Failed {
					problem(p, "测试失败 "+tc.Name)
				}
			}
		}
		s.Reports = append(s.Reports, p)
		s.Tests = append(s.Tests, cases...)
	}
	for p := range expected {
		problem(p, "报告缺失或不在配置范围")
	}
	slices.Sort(s.IntegrationProblems)
}
