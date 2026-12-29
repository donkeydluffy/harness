// Package workspace 一次性加载规则和门禁需要的全部输入，形成只读快照（MOD-09）。
package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/model"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/vcs"
	"github.com/donkeydluffy/harness/internal/version"
)

// Snapshot 是一次检查的只读输入。规则只读快照，不自行读文件。
type Snapshot struct {
	ApprovalTextsLoaded bool     // 写入回调内的记录含同一事务读取的正文
	IntegrationProblems []string // 按报告路径记录运行证据问题

	Root      string
	Config    *Config
	Project   *model.Project
	Lock      *lock.Lock                        // 锁文件不存在时为空 Lock（空基线）
	Repo      vcs.Repo                          // 非 git 仓库时为 nil
	HeadTasks func() (map[string][]byte, error) // 按项目根延迟读取同一个 HEAD 快照
	Ignore    *IgnoreMatcher
	// CommitRange 是要检查的提交范围；为空时依赖 git 的规则检查暂存区（即将形成的提交）。
	CommitRange   string
	Message       string                            // 见 LoadOptions.Message
	Sources       []*SourceFile                     // LoadOptions.WithSources 时加载
	Tests         []testreport.TestCase             // LoadOptions.WithTests 时加载
	Reports       []string                          // 读到的测试报告文件；为空表示没有报告
	Lint          *testreport.LintReport            // LoadOptions.WithTests 时读取 lint 报告；不存在时为 nil
	LintErr       error                             // lint 报告无法读取或解析
	Unit          *testreport.UnitReport            // LoadOptions.WithTests 时读取 unit 报告；不存在时为 nil
	UnitErr       error                             // unit 报告无法读取或解析
	LangLint      map[string]*testreport.LintReport // LoadOptions.WithTests 时读取 lint-<语言>.json（AC-061-3）
	LangLintErr   map[string]error                  // lint-<语言>.json 无法读取或解析
	LangUnit      map[string]*testreport.UnitReport // LoadOptions.WithTests 时读取 unit-<语言>.json（AC-061-3）
	LangUnitErr   map[string]error                  // unit-<语言>.json 无法读取或解析
	OnlyLang      string                            // Run 带 --lang 时由 app 填入：LintView、UnitView 只检查该语言（AC-061-3）
	Perf          *testreport.PerfReport            // LoadOptions.WithTests 时读取 perf 报告；不存在时为 nil
	PerfErr       error                             // perf 报告无法读取或解析
	Commands      []string                          // cli 的子命令名，由 app 从 CheckOptions 填入；为空时不检查子命令（AC-030-2）
	ArchivedTasks map[string]ArchivedTask           // 只读归档任务轻量索引（docs/tasks/archive/release-*.md，ADR-047）
	Baseline      *lock.Baseline                    // 可选违规基线（.harness/baseline.json，不存在时为 nil，ADR-049）
	Manifest      *lock.Manifest                    // 可选项目升级清单（.harness/manifest.json，不存在时为 nil，ADR-054）
	Diags         []model.Diagnostic
}

// LoadOptions 控制加载哪些可选输入；门禁路径使用零值以控制耗时。
type LoadOptions struct {
	WithTests, WithSources bool
	Current                *lock.Lock // 写入回调在独占锁内传入本轮已读的版本
	CommitRange            string
	// Message 是即将形成的提交的信息（commit-msg hook 传入）；检查暂存区时作为该提交的信息。
	Message string
}

// ArtifactGlobs 是作为产物解析的 Markdown 文件，路径相对项目根目录。
var ArtifactGlobs = []string{
	"docs/PRD.md",
	"docs/prd/*.md",
	"docs/architecture/*.md",
	"docs/architecture/modules/*.md",
	"docs/adr/*.md",
	"docs/tasks.md",
	"docs/debt.md",
	"docs/dependencies.md",
	"docs/progress.md",
}

// Load 读取配置和全部产物并组装项目模型（IF-009）。文件存在但不可读时返回错误。
//
// harness:IF-009
func Load(root string, opt LoadOptions) (*Snapshot, error) {
	cfg, err := LoadConfig(filepath.Join(root, ConfigFile))
	if err != nil {
		return nil, err
	}
	lk := opt.Current
	if lk == nil {
		view, err := lock.ReadApprovalView(root, false)
		if err != nil {
			return nil, err
		}
		lk = view.Current
	}
	bl, err := lock.ReadBaseline(filepath.Join(root, filepath.FromSlash(lock.BaselineFile)))
	if err != nil {
		return nil, err
	}
	mf, err := lock.ReadManifest(filepath.Join(root, filepath.FromSlash(ManifestFile)))
	if err != nil {
		return nil, err
	}
	if err := CheckManifestCompat(mf, version.Current()); err != nil {
		return nil, err
	}
	s := &Snapshot{Root: root, Config: cfg, Lock: lk, ApprovalTextsLoaded: opt.Current != nil, Baseline: bl, Manifest: mf, Ignore: LoadIgnore(root), CommitRange: opt.CommitRange, Message: opt.Message}
	r, repoErr := vcs.Open(root)
	if repoErr == nil {
		s.Repo = r
		s.HeadTasks = sync.OnceValues(func() (map[string][]byte, error) {
			files, err := vcs.TaskFiles(r, root, "HEAD")
			if errors.Is(err, vcs.ErrNoCommits) {
				return map[string][]byte{}, nil
			}
			return files, err
		})
	}
	if opt.WithSources {
		if s.Sources, err = loadSources(root, cfg.SourcePaths, s.Ignore); err != nil {
			return nil, err
		}
	}
	if opt.WithTests {
		s.loadReports()
		s.Lint, s.LintErr = testreport.ReadLint(filepath.Join(root, testreport.LintFile))
		s.Unit, s.UnitErr = testreport.ReadUnit(filepath.Join(root, testreport.UnitFile))
		s.LangLint = map[string]*testreport.LintReport{}
		s.LangLintErr = map[string]error{}
		s.LangUnit = map[string]*testreport.UnitReport{}
		s.LangUnitErr = map[string]error{}
		for _, name := range cfg.Languages {
			if r, err := testreport.ReadLint(testreport.LintPath(root, name)); err != nil {
				s.LangLintErr[name] = err
			} else if r != nil {
				s.LangLint[name] = r
			}
			if r, err := testreport.ReadUnit(testreport.UnitPath(root, name)); err != nil {
				s.LangUnitErr[name] = err
			} else if r != nil {
				s.LangUnit[name] = r
			}
		}
		s.Perf, s.PerfErr = testreport.ReadPerf(filepath.Join(root, testreport.PerfFile))
	}
	var docs []*model.Doc
	for _, rel := range artifactFiles(root) {
		src, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			return nil, fmt.Errorf("读取产物 %s：%w", rel, err)
		}
		d, diags := model.ParseMarkdown(rel, src)
		docs = append(docs, d)
		s.Diags = append(s.Diags, diags...)
	}
	p, diags := model.Build(docs)
	s.Project = p
	s.Diags = append(s.Diags, diags...)
	archived, err := loadArchivedTasks(root)
	if err != nil {
		return nil, err
	}
	// 无任务的工具检查不依赖提交历史，保留其自身的诊断。
	if repoErr != nil && !errors.Is(repoErr, vcs.ErrNotRepo) &&
		(len(p.ByKind["T"]) > 0 || len(archived) > 0 || opt.CommitRange != "" || opt.Message != "") {
		return nil, repoErr
	}
	s.ArchivedTasks = archived
	return s, nil
}

func artifactFiles(root string) []string {
	seen := map[string]bool{}
	var out []string
	for _, g := range ArtifactGlobs {
		matches, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(g)))
		sort.Strings(matches)
		for _, m := range matches {
			rel, _ := filepath.Rel(root, m)
			rel = filepath.ToSlash(rel)
			if !seen[rel] {
				seen[rel] = true
				out = append(out, rel)
			}
		}
	}
	return out
}

// Doc 返回指定相对路径的产物，不存在时返回 nil。
func (s *Snapshot) Doc(rel string) *model.Doc {
	for _, d := range s.Project.Docs {
		if d.Path == rel {
			return d
		}
	}
	return nil
}

// PRDDocs 返回 PRD 索引及按领域拆分的 PRD 文件，索引在前。
func (s *Snapshot) PRDDocs() []*model.Doc {
	var out []*model.Doc
	for _, d := range s.Project.Docs {
		if IsPRDPath(d.Path) {
			out = append(out, d)
		}
	}
	return out
}

// PRDIndex 是 PRD 索引文件的路径。
const PRDIndex = "docs/PRD.md"

// IsPRDPath 判断路径是否为 PRD 索引或拆分文件。
func IsPRDPath(rel string) bool {
	return rel == PRDIndex || (strings.HasPrefix(rel, "docs/prd/") && strings.HasSuffix(rel, ".md") && !strings.Contains(rel[len("docs/prd/"):], "/"))
}

// ConfigFile 是项目配置文件名。
const ConfigFile = "harness.json"

// Config 是 harness.json 的内容，字段见 docs/architecture/formats.md 第 6 节。
type Config struct {
	Languages         []string          `json:"languages"`
	SourcePaths       []string          `json:"sourcePaths"`
	TestReports       []string          `json:"testReports"`
	Start             string            `json:"start"` // 启动命令；没有可启动应用时写 none: <原因>（AC-027-1）
	Smoke             string            `json:"smoke"`
	SensitivePaths    []string          `json:"sensitivePaths"`
	SensitiveAllow    []string          `json:"sensitiveAllow"`
	DangerousCommands []string          `json:"dangerousCommands"`
	VagueWords        []string          `json:"vagueWords"`
	CommitMaxLines    int               `json:"commitMaxLines"`
	StopMaxBlocks     int               `json:"stopMaxBlocks"`
	StaleCommits      int               `json:"staleCommits"`
	Rules             []json.RawMessage `json:"rules"`
	// IntegrationInputs 按语言追加测试所需的仓库内文件模式。
	IntegrationInputs map[string][]string `json:"integrationInputs,omitempty"`
	// Tools 按语言覆盖格式化检查（format）与静态检查（lint）命令（AC-014-3）。
	Tools map[string]map[string]string `json:"tools"`
	// PlatformTests 按语言与目标平台声明可选的补充集成测试命令（FR-120，ADR-062）。
	PlatformTests map[string]map[string]string `json:"-"`
	// Stability 是依赖稳定性与扇出的阈值（规则 deps.05、deps.06，AC-036-2、AC-036-3）。
	Stability Stability `json:"stability"`
	// Baseline 是基线分支；test.06 与变异测试取 HEAD 与它的合并基点（AC-022-3、AC-023-1）。
	Baseline string `json:"baseline"`
	// Licenses 是依赖白名单允许的 license；为空时只要求填写（AC-026-2）。
	Licenses []string `json:"licenses"`
	// CooldownDays 是依赖首次发布到允许引入的最少天数（AC-026-3）。
	CooldownDays int `json:"cooldownDays"`
	// UIFormats 是要生成与检查的 UI design token 输出格式列表；为空时默认 css、tailwind（AC-064-1）。
	UIFormats []string `json:"uiFormats"`
	// Quality 是质量场景与适应度函数配置（FR-071，ADR-043）。
	Quality QualityConfig `json:"quality"`
	// Evolution 是演进耦合与模块认知负载观测阈值配置（FR-073，ADR-045）。
	Evolution struct {
		WindowCommits       int     `json:"windowCommits"`
		MinSamples          int     `json:"minSamples"`
		MaxModulesPerCommit int     `json:"maxModulesPerCommit"`
		MinCoChanges        int     `json:"minCoChanges"`
		CouplingThreshold   float64 `json:"couplingThreshold"`
		MinCommits          int     `json:"minCommits"`
		MaxFiles            int     `json:"maxFiles"`
		MaxInterfaces       int     `json:"maxInterfaces"`
		MaxBlocks30d        int     `json:"maxBlocks30d"`
	} `json:"evolution"`
	// Mode 为工作区模式："" 为标准代码模式，"product" 为独立产品模式（FR-080，ADR-049）。
	Mode string `json:"mode,omitempty"`
	// UpstreamContracts 声明多仓协作中消费的上游离线契约包（FR-081，ADR-049）。
	UpstreamContracts []UpstreamContract `json:"upstreamContracts,omitempty"`
	// OnApproveComplete 为全部待批准清零后可选执行的本地命令钩子（FR-083，ADR-050）。
	OnApproveComplete string `json:"onApproveComplete,omitempty"`
}

// Stability 是 harness.json 的 stability 字段；文件中缺省的子字段保持默认值。
type Stability struct {
	Tolerance float64 `json:"tolerance"` // 被依赖模块的不稳定度可比自己高出的量
	MaxFanOut int     `json:"maxFanOut"` // 模块直接依赖的模块数上限
}

// DefaultConfig 返回全部字段取默认值的配置。
func DefaultConfig() *Config {
	cfg := &Config{
		Languages:         []string{},
		SourcePaths:       []string{},
		TestReports:       []string{".harness/reports/*.xml", ".harness/reports/*.jsonl"},
		SensitivePaths:    []string{".env*", "*.pem", "*.key", "id_rsa*"},
		SensitiveAllow:    []string{".env.example"},
		DangerousCommands: []string{"git push --force", "git push -f", "curl * | sh", "wget * | sh"},
		VagueWords:        []string{"快速", "友好", "适当", "尽量", "等等", "之类", "如有必要", "和/或", "大约", "灵活", "高效", "包括但不限于"},
		CommitMaxLines:    400,
		StopMaxBlocks:     3,
		StaleCommits:      10,
		Stability:         Stability{Tolerance: 0, MaxFanOut: 7},
		Baseline:          "origin/main",
		CooldownDays:      30,
	}
	cfg.Evolution.WindowCommits = 200
	cfg.Evolution.MinSamples = 10
	cfg.Evolution.MaxModulesPerCommit = 5
	cfg.Evolution.MinCoChanges = 5
	cfg.Evolution.CouplingThreshold = 0.50
	cfg.Evolution.MinCommits = 8
	cfg.Evolution.MaxFiles = 15
	cfg.Evolution.MaxInterfaces = 8
	cfg.Evolution.MaxBlocks30d = 5
	return cfg
}

func parseConfigJSON(src []byte, cfg *Config) error {
	type configAlias Config
	aux := struct {
		*configAlias
		Tools map[string]map[string]json.RawMessage `json:"tools"`
	}{configAlias: (*configAlias)(cfg)}
	if err := json.Unmarshal(src, &aux); err != nil {
		return err
	}
	if aux.Tools == nil {
		return nil
	}
	cfg.Tools = map[string]map[string]string{}
	for name, fields := range aux.Tools {
		strMap := map[string]string{}
		for k, raw := range fields {
			if k == "platformTests" {
				var pm map[string]string
				if err := json.Unmarshal(raw, &pm); err != nil {
					return fmt.Errorf("tools.%s.platformTests 须为平台到命令的字符串映射：%w", name, err)
				}
				if len(pm) > 0 {
					if cfg.PlatformTests == nil {
						cfg.PlatformTests = map[string]map[string]string{}
					}
					cfg.PlatformTests[name] = pm
				}
				continue
			}
			var v string
			if err := json.Unmarshal(raw, &v); err != nil {
				return fmt.Errorf("tools.%s.%s 须为字符串：%w", name, k, err)
			}
			strMap[k] = v
		}
		if len(strMap) > 0 {
			cfg.Tools[name] = strMap
		}
	}
	return nil
}

// LoadConfig 读取配置，缺省字段填默认值；文件不存在时返回默认配置（IF-010）。
//
// harness:IF-010
func LoadConfig(path string) (*Config, error) {
	cfg := DefaultConfig()
	src, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取配置 %s：%w", path, err)
	}
	// 只覆盖文件中出现的字段，其余保持默认值。
	if err := parseConfigJSON(src, cfg); err != nil {
		return nil, fmt.Errorf("解析配置 %s：%w", path, err)
	}
	if err := cfg.validateInputs(); err != nil {
		return nil, err
	}
	return cfg, nil
}
