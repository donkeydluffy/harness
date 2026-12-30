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
	Platform    string `json:"platform,omitempty"`
	Cwd         string `json:"cwd"`
	CommandHash string `json:"commandHash"`
	ExitCode    *int   `json:"exitCode"`
	Complete    bool   `json:"complete"`
	IntegrationInputs
	Reports []ReportDigest `json:"reports"`
}

func Digest(data []byte) string { return fmt.Sprintf("sha256:%x", sha256.Sum256(data)) }

// ValidPlatform 判断平台标识是否为可移植小写标识（[a-z0-9-]，不含双连字符，首尾为字母数字）。
func ValidPlatform(name string) bool {
	if name == "" || len(name) > 32 || strings.Contains(name, "--") {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || (c == '-' && i > 0 && i < len(name)-1) {
			continue
		}
		return false
	}
	return true
}

func IntegrationPath(name string) string { return ".harness/reports/integration-" + name + ".json" }

// IntegrationPathFor 返回主记录或平台补充运行记录路径（FR-120，ADR-062）。
func IntegrationPathFor(language, platform string) string {
	if platform == "" {
		return IntegrationPath(language)
	}
	return ".harness/reports/integration-" + language + "--" + platform + ".json"
}

// ParseIntegrationRecordName 解析 integration-<lang>.json 或 integration-<lang>--<platform>.json 文件名。
func ParseIntegrationRecordName(base string) (language, platform string, ok bool) {
	body, ok := strings.CutPrefix(base, "integration-")
	if !ok {
		return "", "", false
	}
	if body, ok = strings.CutSuffix(body, ".json"); !ok || body == "" {
		return "", "", false
	}
	if langName, plat, hasPlat := strings.Cut(body, "--"); hasPlat {
		return langName, plat, langName != "" && ValidPlatform(plat)
	}
	return body, "", true
}

// IntegrationInputs 按语言及显式依赖分组计算验证输入。
//
// harness:IF-096
func (s *Snapshot) IntegrationInputs(language string) (IntegrationInputs, error) {
	return s.integrationInputsFor(language, "")
}

func (s *Snapshot) integrationInputsFor(language, cmdOverride string) (IntegrationInputs, error) {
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
	inputs.ConfigHash, err = s.inputConfigHashFor(language, cmdOverride)
	return inputs, err
}

// IntegrationRun 仅构造输入，必须由执行器在测试成功后补齐输出和退出信息。
func (s *Snapshot) IntegrationRun(name string) (IntegrationRun, error) {
	return s.IntegrationRunFor(name, "")
}

// IntegrationRunFor 构造主平台或指定补充平台的运行记录输入（FR-120，ADR-062）。
func (s *Snapshot) IntegrationRunFor(name, platform string) (IntegrationRun, error) {
	set := s.Config.Lang(name)
	cmd := set.Test
	if platform != "" {
		if !ValidPlatform(platform) {
			return IntegrationRun{Version: IntegrationVersion, Language: name, Platform: platform}, fmt.Errorf("平台标识无效 %q", platform)
		}
		cmd = set.PlatformTests[platform]
		if cmd == "" {
			return IntegrationRun{Version: IntegrationVersion, Language: name, Platform: platform}, fmt.Errorf("请配置 tools.%s.platformTests.%s 和 testReports", name, platform)
		}
	}
	inputs, err := s.integrationInputsFor(name, cmd)
	if err == nil && cmd == "" {
		err = fmt.Errorf("请配置 tools.%s.test 和 testReports", name)
	}
	return IntegrationRun{Version: IntegrationVersion, Language: name, Platform: platform, Cwd: path.Clean(strings.ReplaceAll(set.Cwd, "\\", "/")), CommandHash: Digest([]byte(cmd)), IntegrationInputs: inputs}, err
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
	platforms := map[string]string{}
	runs := map[string]bool{}
	rerun := func(language, platform string) string {
		if language == "" || len(s.Config.Languages) > 0 && !slices.Contains(s.Config.Languages, language) {
			return "，请核对已移除语言的记录并运行 harness check integration"
		}
		if platform != "" && ValidPlatform(platform) {
			return "，请运行 harness check integration --lang " + language + " --platform " + platform
		}
		return "，请运行 harness check integration --lang " + language
	}
	records, _ := fs.Glob(root.FS(), IntegrationPath("*"))
	slices.Sort(records)
	for _, p := range records {
		var r IntegrationRun
		data, err := root.ReadFile(p)
		language, platform, okName := ParseIntegrationRecordName(path.Base(p))
		if !okName || err != nil || json.Unmarshal(data, &r) != nil || r.Language != language || r.Platform != platform || r.Version != IntegrationVersion || strings.TrimSpace(r.RunID) == "" || runs[r.RunID] {
			problem(p, "运行记录损坏、版本过旧或运行标识无效"+rerun(language, platform))
			continue
		}
		runs[r.RunID] = true
		if !r.Complete || r.ExitCode == nil || *r.ExitCode != 0 || len(r.Reports) == 0 {
			problem(p, "运行未完成或失败"+rerun(language, platform))
			continue
		}
		current, err := s.IntegrationRunFor(r.Language, r.Platform)
		var previous string
		for _, f := range r.Reports {
			if f.Path <= previous || !fs.ValidPath(f.Path) || f.Hash == "" {
				problem(p, "报告路径或顺序无效 "+f.Path+rerun(language, platform))
			}
			previous = f.Path
			languages[f.Path] = language
			platforms[f.Path] = platform
			if _, ok := expected[f.Path]; ok {
				problem(f.Path, "报告归属冲突")
			}
			expected[f.Path] = f.Hash
			if err != nil {
				problem(f.Path, "测试输入或命令已变化："+err.Error()+rerun(language, platform))
			} else if current.Cwd != r.Cwd || current.CommandHash != r.CommandHash || current.IntegrationInputs != r.IntegrationInputs {
				problem(f.Path, "测试输入或命令已变化"+rerun(language, platform))
			}
		}
	}
	paths, err := s.ReportPaths()
	if err != nil {
		problem("testReports", err.Error())
		return
	}
	targets, targetErr := s.ReportTargets(paths)
	targetOf := func(language, platform string) string {
		if platform == "" {
			return language
		}
		return language + "--" + platform
	}
	for _, p := range paths {
		raw, err := root.ReadFile(filepath.FromSlash(p))
		hash, ok := expected[p]
		delete(expected, p)
		if err != nil {
			problem(p, err.Error())
			continue
		}
		if !ok {
			language, platform, _ := strings.Cut(targets[p], "--")
			if language == "" {
				language = strings.TrimSuffix(path.Base(p), path.Ext(p))
			}
			problem(p, "缺失运行记录"+rerun(language, platform))
		} else if hash != Digest(raw) {
			problem(p, "报告内容已变化"+rerun(languages[p], platforms[p]))
		} else if len(s.Config.Languages) > 0 && (targetErr != nil || targets[p] != targetOf(languages[p], platforms[p])) {
			problem(p, "报告归属冲突"+rerun(languages[p], platforms[p]))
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
