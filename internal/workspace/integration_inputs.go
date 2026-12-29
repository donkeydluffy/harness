package workspace

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
)

func (c *Config) validateInputs() error {
	for language, patterns := range c.IntegrationInputs {
		if _, ok := lang.PackFor(language); !ok || len(c.Languages) > 0 && !slices.Contains(c.Languages, language) {
			return fmt.Errorf("integrationInputs.%s 未知或未启用的语言", language)
		}
		for _, g := range patterns {
			if _, err := path.Match(g, ""); err != nil || !fs.ValidPath(g) || g == "." || !filepath.IsLocal(g) || strings.Contains(g, "\\") || strings.HasPrefix(g, ".git/") || strings.HasPrefix(g, ".harness/") {
				return fmt.Errorf("integrationInputs.%s 无效项目路径 %q", language, g)
			}
		}
	}
	for language, pm := range c.PlatformTests {
		if _, ok := lang.PackFor(language); !ok || len(c.Languages) > 0 && !slices.Contains(c.Languages, language) {
			return fmt.Errorf("tools.%s.platformTests 未知或未启用的语言", language)
		}
		for plat, cmd := range pm {
			if !ValidPlatform(plat) {
				return fmt.Errorf("tools.%s.platformTests.%s 平台标识无效", language, plat)
			}
			if strings.TrimSpace(cmd) == "" {
				return fmt.Errorf("tools.%s.platformTests.%s 命令不能为空", language, plat)
			}
		}
	}
	return nil
}

func languageConfigs(language string) []string {
	names := map[string][]string{"go": {"go.work", "go.work.sum"}, "python": {"pytest.ini"}, "typescript": {"vitest.config.ts", "jest.config.js"}}[language]
	for _, l := range lang.All() {
		if l.Name() != language {
			continue
		}
		if m, ok := l.(lang.Manifester); ok {
			names = append(names, m.Manifests()...)
		}
		if a, ok := l.(lang.Artifacts); ok {
			names = append(names, a.Lockfiles()...)
		}
	}
	return names
}

func sortedPatterns(patterns []string) []string {
	p := append([]string{}, patterns...)
	slices.Sort(p)
	return slices.Compact(p)
}

func (s *Snapshot) inputConfigHash(language string) (string, error) {
	return s.inputConfigHashFor(language, "")
}

func (s *Snapshot) inputConfigHashFor(language, cmdOverride string) (string, error) {
	set := s.Config.Lang(language)
	if cmdOverride != "" {
		set.Test = cmdOverride
	}
	patterns := sortedPatterns(s.Config.IntegrationInputs[language])
	cfg, _ := json.Marshal([]any{language, set.Test, set.Cwd, patterns, s.Config.SourcePaths, s.Config.TestReports})
	h := sha256.New()
	h.Write(cfg)
	files := map[string]bool{}
	root, err := os.OpenRoot(s.Root)
	if err != nil {
		return "", err
	}
	defer root.Close()
	var selections []string
	if e := s.inputResourcesFor(root, language, set, files, &selections, nil, nil); e != nil {
		return "", e
	}
	if len(selections) > 0 {
		data, _ := json.Marshal(selections)
		fmt.Fprintf(h, "\x00scripts-v2\x00%d\x00", len(data))
		h.Write(data)
	}
	patternsOut, e := s.reportPatterns()
	if e != nil {
		return "", e
	}
	for _, rel := range slices.Sorted(maps.Keys(files)) {
		if rawReport(patternsOut, rel) {
			return "", fmt.Errorf("integrationInputs.%s 与报告重合 %s", language, rel)
		}
		if _, err := checkedPath(root, ".", rel, false); err != nil {
			return "", fmt.Errorf("integrationInputs.%s 文件缺失、越界或不可读 %s", language, rel)
		}
		info, err := root.Lstat(rel)
		if err != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("integrationInputs.%s 文件缺失、越界或不可读 %s", language, rel)
		}
		b, err := root.ReadFile(rel)
		if err != nil {
			return "", fmt.Errorf("integrationInputs.%s %s: %w", language, rel, err)
		}
		fmt.Fprintf(h, "%s\x00%d\x00", rel, len(b))
		h.Write(b)
	}
	return fmt.Sprintf("sha256:%x", h.Sum(nil)), nil
}

func (s *Snapshot) inputFiles(root *os.Root, language string, files map[string]bool, selections *[]string) error {
	return s.inputResources(root, language, files, selections, nil, nil)
}

func (s *Snapshot) inputResources(root *os.Root, language string, files map[string]bool, selections *[]string, goPkgs map[string]bool, goEmbeds *[]embedScope) error {
	return s.inputResourcesFor(root, language, s.Config.Lang(language), files, selections, goPkgs, goEmbeds)
}

func (s *Snapshot) inputResourcesFor(root *os.Root, language string, set LangSetting, files map[string]bool, selections *[]string, goPkgs map[string]bool, goEmbeds *[]embedScope) error {
	patterns := sortedPatterns(s.Config.IntegrationInputs[language])
	names := languageConfigs(language)
	matched := map[string]bool{}
	packages := map[string]bool{".": true}
	for _, src := range s.Sources {
		if src.Lang.Name() == language {
			packages[path.Dir(src.Path)] = true
		}
	}
	if goPkgs != nil && language == "go" {
		for pkg := range packages {
			goPkgs[pkg] = true
		}
	}
	err := filepath.WalkDir(s.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(s.Root, p)
		rel = filepath.ToSlash(rel)
		if !d.IsDir() {
			for _, g := range patterns {
				if Match(g, rel) {
					matched[g] = true
					files[rel] = true
				}
			}
		}
		if base, _, ok := strings.Cut("/"+rel, "/testdata/"); ok && packages[path.Clean(strings.TrimPrefix(base, "/"))] && language == "go" {
			if d.Type().IsRegular() {
				files[rel] = true
			}
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == ".harness" {
				return filepath.SkipDir
			}
			if rel != "." && len(patterns) == 0 && (d.Name() == "testdata" && !(language == "go" && packages[path.Dir(rel)]) || s.Ignore.Ignored(rel, true)) {
				return filepath.SkipDir
			}
			return nil
		}
		if language == "go" && strings.HasSuffix(rel, ".go") && !s.Ignore.Ignored(rel, false) && !strings.Contains("/"+rel, "/testdata/") {
			if err := embedFiles(root.FS(), rel, files, goEmbeds); err != nil {
				return fmt.Errorf("请核对 integrationInputs.go: %w", err)
			}
		}
		if MatchAny(names, d.Name()) && !s.Ignore.Ignored(rel, false) && !strings.Contains("/"+rel, "/testdata/") {
			files[rel] = true
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, g := range patterns {
		if !matched[g] {
			return fmt.Errorf("integrationInputs.%s 未匹配到文件 %q", language, g)
		}
	}

	if err := runnerInputs(root, language, set, patterns, files, selections); err != nil {
		return fmt.Errorf("请核对 integrationInputs.%s: %w", language, err)
	}
	return nil
}
