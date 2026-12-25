package workspace

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// 自定义模式以仓库为根。默认报告目录也可位于语言工作目录下。
func (s *Snapshot) reportPatterns() ([]string, error) {
	gs := slices.Clone(s.Config.TestReports)
	for _, g := range s.Config.TestReports {
		if _, e := filepath.Match(g, ""); e != nil || g == "." || !fs.ValidPath(g) || !filepath.IsLocal(g) || strings.Contains(g, "\\") {
			return nil, fmt.Errorf("报告路径越界或模式非法 %s", g)
		}
		if !strings.HasPrefix(g, ".harness/reports/") {
			continue
		}
		for _, name := range s.Config.Languages {
			cwd := filepath.ToSlash(s.Config.Lang(name).Cwd)
			if !filepath.IsLocal(cwd) {
				return nil, fmt.Errorf("tools.%s.cwd 越界", name)
			}
			if cwd != "." {
				gs = append(gs, path.Join(cwd, g))
			}
		}
	}
	return sortedPatterns(gs), nil
}

// 允许子项目的原始报告。批准数据、内部报告、会话和备份永远不是原始报告。
func reservedReport(p string) bool {
	if p == "harness.lock" || p == ConfigFile {
		return true
	}
	parts := strings.Split(p, "/")
	for i, k := range parts {
		if k == ".git" {
			return true
		}
		if k != ".harness" || i+1 == len(parts) {
			continue
		}
		if parts[i+1] != "reports" {
			return true
		}
		if i+3 == len(parts) {
			b := parts[i+2]
			for _, kind := range []string{"integration", "lint", "unit", "mutation", "perf"} {
				if b == kind+".json" || strings.HasPrefix(b, kind+"-") && strings.HasSuffix(b, ".json") {
					return true
				}
			}
		}
	}
	return false
}

func rawReport(globs []string, p string) bool {
	return fs.ValidPath(p) && filepath.IsLocal(p) && !strings.Contains(p, "\\") && !reservedReport(p) && MatchAny(globs, p)
}

// 只进入可能包含匹配文件的目录，独立的 ** 段可继续向下任意层。
func reportPrefix(globs []string, p string) bool {
	parts := strings.Split(p, "/")
nextPattern:
	for _, g := range globs {
		pattern := strings.Split(g, "/")
		for i, part := range parts {
			if i >= len(pattern) {
				continue nextPattern
			}
			if pattern[i] == "**" {
				return true
			}
			if ok, _ := filepath.Match(pattern[i], part); !ok {
				continue nextPattern
			}
		}
		if len(parts) < len(pattern) {
			return true
		}
	}
	return false
}

// ReportPaths 不依赖源码排除表，保留被 Git 忽略的生成报告。
func (s *Snapshot) ReportPaths() ([]string, error) {
	globs, e := s.reportPatterns()
	if e != nil || len(globs) == 0 {
		return nil, e
	}
	root, e := os.OpenRoot(s.Root)
	if e != nil {
		return nil, e
	}
	defer root.Close()
	var paths []string
	e = fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == "." {
			return nil
		}
		if reservedReport(p) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if !reportPrefix(globs, p) {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 && reportPrefix(globs, p) {
			if !rawReport(globs, p) {
				if st, err := root.Stat(p); err == nil && st.Mode().IsRegular() {
					return nil
				}
			}
			return fmt.Errorf("非法报告路径 %s", p)
		}
		if rawReport(globs, p) {
			if !d.Type().IsRegular() {
				return fmt.Errorf("非法报告路径 %s", p)
			}
			paths = append(paths, p)
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	slices.Sort(paths)
	return paths, nil
}
