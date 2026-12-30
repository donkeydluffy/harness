package workspace

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// 命令中的普通文件参数只可能是输入。只有输出重定向与已知输出选项能声明报告。
func reportArguments(cmd string, add func(string, bool) error) error {
	return scanRunner(cmd, "", 0, func(string, bool) error { return nil }, func(name string, dynamic, wrapped bool) error {
		if name == "" || dynamic {
			return nil
		} // 动态脚本由 integrationInputs 的实际选择校验。
		return add(name, false)
	}, os.Getenv, func(tree *syntax.File, bodies map[*syntax.Word]bool) error {
		var err error
		word := func(w *syntax.Word) string { return runnerWords([]*syntax.Word{w})[0] }
		syntax.Walk(tree, func(n syntax.Node) bool {
			if err != nil {
				return false
			}
			switch v := n.(type) {
			case *syntax.Redirect:
				if v.Word != nil {
					p := word(v.Word)
					output := v.Op == syntax.RdrOut || v.Op == syntax.AppOut || v.Op == syntax.ClbOut || v.Op == syntax.RdrInOut || v.Op == syntax.RdrAll || v.Op == syntax.AppAll
					if output && p == "" {
						err = fmt.Errorf("无法确认动态输出，请显式配置报告路径")
					} else {
						err = add(p, output)
					}
				}
			case *syntax.CallExpr:
				args := v.Args
				for i := 1; i < len(args) && err == nil; i++ {
					// -c 正文在内层语法树单独处理，不能再次按普通文件参数拆分。
					if bodies[args[i]] {
						continue
					}
					raw := word(args[i])
					k, p, eq := strings.Cut(raw, "=")
					output := false
					switch k {
					case "--gtest_output", "--junitxml", "--junit-xml", "--xunit-output", "--outputFile", "--output-file", "--report-file", "junit;LogFilePath":
						output = true
						if !eq && i+1 < len(args) {
							i++
							p = word(args[i])
						}
						if k == "--gtest_output" {
							p = strings.TrimPrefix(p, "xml:")
						}
						if p == "" {
							err = fmt.Errorf("无法确认 %s 报告路径", k)
							break
						}
					default:
						if !eq {
							p = raw
						}
					}
					if err == nil {
						err = add(p, output)
					}
				}
			}
			return err == nil
		})
		return err
	})
}

func safeOutput(root, p string) error {
	if !filepath.IsLocal(p) || strings.HasPrefix(p, ".git/") || p == ConfigFile || strings.HasPrefix(p, ".harness/session/") {
		return fmt.Errorf("报告路径越界或受保护 %s", p)
	}
	for part := p; part != "."; part = path.Dir(part) {
		st, e := os.Lstat(filepath.Join(root, part))
		if os.IsNotExist(e) {
			continue
		}
		if e != nil || st.Mode()&os.ModeSymlink != 0 || part == p && !st.Mode().IsRegular() {
			return fmt.Errorf("非法报告路径 %s", p)
		}
	}
	return nil
}

// ReportOwners 校验整份清单后才返回可供隔离的路径与所属语言。
func (s *Snapshot) ReportOwners(paths []string) (map[string]string, error) {
	owners, _, err := s.reportOwnersFull(paths, "")
	return owners, err
}

// ReportTargets 校验整份清单并返回各报告路径归属的目标标识（主平台为 "<语言>"，补充平台为 "<语言>--<平台>"）。
func (s *Snapshot) ReportTargets(paths []string) (map[string]string, error) {
	_, targets, err := s.reportOwnersFull(paths, "")
	return targets, err
}

func (s *Snapshot) reportOwners(paths []string, retired string) (map[string]string, error) {
	owners, _, err := s.reportOwnersFull(paths, retired)
	return owners, err
}

func (s *Snapshot) reportOwnersFull(paths []string, retired string) (map[string]string, map[string]string, error) {
	root, e := os.OpenRoot(s.Root)
	if e != nil {
		return nil, nil, e
	}
	defer root.Close()
	return s.reportOwnersTargetsFold(root, paths, retired, dirCaseInsensitive(root))
}

func (s *Snapshot) reportOwnersFold(root *os.Root, paths []string, retired string, ci bool) (map[string]string, error) {
	owners, _, err := s.reportOwnersTargetsFold(root, paths, retired, ci)
	return owners, err
}

func sameExistingFile(root *os.Root, p string, discovered map[string]bool) bool {
	stP, err := root.Lstat(p)
	if err != nil {
		return false
	}
	for f := range discovered {
		if stF, err := root.Lstat(f); err == nil && os.SameFile(stP, stF) {
			return true
		}
	}
	return false
}

func (s *Snapshot) reportOwnersTargetsFold(root *os.Root, paths []string, retired string, ci bool) (map[string]string, map[string]string, error) {
	globs, e := s.reportPatterns()
	if e != nil {
		return nil, nil, e
	}
	owners := map[string]string{}
	targets := map[string]string{}
	targetKeys := map[string]string{}
	inputs := map[string]bool{}
	scanCmd := func(name, target, cmd, cwdRaw, cwd string) error {
		return reportArguments(cmd, func(arg string, output bool) error {
			if !slices.Contains([]string{".json", ".jsonl", ".xml"}, strings.ToLower(path.Ext(arg))) {
				return nil
			}
			p := path.Join(cwd, arg)
			if !output {
				inputs[pathKey(p, ci)] = true
				return nil
			}
			if filepath.IsAbs(arg) || !filepath.IsLocal(p) {
				return fmt.Errorf("报告路径越界 %s", arg)
			}
			if actual, e := checkedPath(root, cwdRaw, arg, true); e != nil || actual != p {
				return fmt.Errorf("非法报告路径 %s，请检查 tools.%s 的目录和链接", arg, name)
			}
			if !rawReport(globs, p) {
				return fmt.Errorf("报告输出 %s 是保留路径或不在 testReports 中", p)
			}
			if err := safeOutput(s.Root, p); err != nil {
				return err
			}
			key := pathKey(p, ci)
			if other := targetKeys[key]; other != "" && other != target {
				return fmt.Errorf("报告路径冲突 %s", p)
			}
			owners[p] = name
			targets[p] = target
			targetKeys[key] = target
			return nil
		})
	}
	for _, name := range s.Config.Languages {
		set := s.Config.Lang(name)
		cwd := path.Clean(filepath.ToSlash(set.Cwd))
		if !filepath.IsLocal(cwd) {
			return nil, nil, fmt.Errorf("tools.%s.cwd 越界 %s", name, cwd)
		}
		if err := scanCmd(name, name, set.Test, set.Cwd, cwd); err != nil {
			return nil, nil, err
		}
		plats := make([]string, 0, len(set.PlatformTests))
		for plat := range set.PlatformTests {
			plats = append(plats, plat)
		}
		slices.Sort(plats)
		for _, plat := range plats {
			if err := scanCmd(name, name+"--"+plat, set.PlatformTests[plat], set.Cwd, cwd); err != nil {
				return nil, nil, err
			}
		}
	}
	candidates := slices.Clone(paths)
	for p := range owners {
		candidates = append(candidates, p)
	}
	for _, l := range s.Config.Languages {
		discovered := map[string]bool{}
		var choices []string
		var goPkgs map[string]bool
		var goEmbeds []embedScope
		if l == "go" {
			goPkgs = map[string]bool{}
		}
		set := s.Config.Lang(l)
		if e := s.inputResourcesFor(root, l, set, discovered, &choices, goPkgs, &goEmbeds); e != nil {
			return nil, nil, e
		}
		plats := make([]string, 0, len(set.PlatformTests))
		for plat := range set.PlatformTests {
			plats = append(plats, plat)
		}
		slices.Sort(plats)
		for _, plat := range plats {
			pSet := set
			pSet.Test = set.PlatformTests[plat]
			if e := s.inputResourcesFor(root, l, pSet, discovered, &choices, goPkgs, &goEmbeds); e != nil {
				return nil, nil, e
			}
		}
		discoveredKeys := make(map[string]bool, len(discovered))
		for f := range discovered {
			discoveredKeys[pathKey(f, ci)] = true
		}
		for _, p := range candidates {
			if discoveredKeys[pathKey(p, ci)] || sameExistingFile(root, p, discovered) || matchAnyPath(s.Config.IntegrationInputs[l], p, ci) || matchAnyPath(languageConfigs(l), path.Base(p), ci) {
				return nil, nil, fmt.Errorf("报告与输入重合 %s（integrationInputs.%s），请收窄 testReports", p, l)
			}
			if l == "go" {
				if inGoTestdataScope(goPkgs, p, ci) {
					return nil, nil, fmt.Errorf("报告与输入重合 %s（integrationInputs.go，目标落入 Go testdata 范围），请收窄 testReports", p)
				}
				for _, sc := range goEmbeds {
					if matchesEmbedScope(sc, p, ci) {
						return nil, nil, fmt.Errorf("报告与输入重合 %s（integrationInputs.go，目标落入 go:embed 范围 %s），请收窄 testReports", p, sc.pattern)
					}
				}
			}
		}
	}
	for _, p := range candidates {
		if retired == "" && !rawReport(globs, p) {
			return nil, nil, fmt.Errorf("报告 %s 不在有效 testReports 范围", p)
		}
		if e := safeOutput(s.Root, p); e != nil {
			return nil, nil, e
		}
		if inputs[pathKey(p, ci)] {
			return nil, nil, fmt.Errorf("报告与输入重合 %s，请收窄 testReports", p)
		}
		if owners[p] != "" {
			continue
		}
		if strings.Contains("/"+p, "/.harness/reports/") {
			base := strings.TrimSuffix(path.Base(p), path.Ext(p))
			for _, l := range s.Config.Languages {
				if base == l || l == "typescript" && (path.Base(p) == "ts.xml" || path.Base(p) == "playwright.xml") {
					owners[p], targets[p] = l, l
				} else if plat, ok := strings.CutPrefix(base, l+"-"); ok && ValidPlatform(plat) && s.Config.Lang(l).PlatformTests[plat] != "" {
					owners[p], targets[p] = l, l+"--"+plat
				}
			}
		}
		if owners[p] == "" && retired != "" && slices.Contains(paths, p) {
			owners[p], targets[p] = retired, retired
		}
		if owners[p] == "" {
			return nil, nil, fmt.Errorf("无法确定报告归属 %s，请配置独立输出参数并收窄 testReports", p)
		}
	}
	if e := checkReportNamesFold(candidates, ci); e != nil {
		return nil, nil, e
	}
	return owners, targets, nil
}
