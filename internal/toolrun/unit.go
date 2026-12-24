package toolrun

import (
	"math"
	"path"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/lang"
	"github.com/donkeydluffy/harness/internal/testreport"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// Unit 对每个带锚点的接口单独运行测试名含其编号的单元测试，记录锚点所在函数的入口行是否执行；
// 再全量运行一次测试统计各模块行覆盖率与行数；结果与源码哈希写入 unit.json（only 非空时只处理该语言，
// 写入 unit-<only>.json，源码哈希为 LangSourceHash）（AC-021-2、AC-021-3、AC-061-2、AC-061-3）。
// 每种语言的 Coverer 以该语言的 cwd 为 root 运行，返回的路径加上 cwd 前缀。快照须以 WithSources 加载。
//
// harness:IF-031
func Unit(s *workspace.Snapshot, only string) (*testreport.UnitReport, error) {
	langs, err := selectLangs(s, only)
	if err != nil {
		return nil, err
	}
	hash := s.SourceHash()
	if only != "" {
		hash = s.LangSourceHash(only)
	}
	rep := &testreport.UnitReport{
		SourceHash: hash,
		Interfaces: map[string]testreport.IFCoverage{},
		Modules:    map[string]float64{},
		Lines:      map[string]testreport.LineCount{},
		Skipped:    []string{},
	}
	analyzers := map[string]lang.Coverer{} // 语言名 -> Coverer
	cwds := map[string][2]string{}         // 语言名 -> [cwdRel, cwdAbs]
	for _, name := range langs {
		cwdRel, cwdAbs := langCwd(s, name)
		if !hasSourcesInCwd(s, name, cwdRel) {
			continue
		}
		cwds[name] = [2]string{cwdRel, cwdAbs}
		if a, ok := analyzerOfInCwd(s, name, cwdRel); ok {
			analyzers[name] = a
		} else {
			rep.Skipped = append(rep.Skipped, name)
		}
	}
	design := map[string]bool{}
	for _, e := range s.Project.ByKind["IF"] {
		design[e.ID] = true
	}
	for _, d := range s.Anchors() {
		l, ok := lang.ForPath(d.File)
		if !ok || (only != "" && l.Name() != only) {
			continue
		}
		a, ok := lang.CovererFor(d.File)
		if _, seen := rep.Interfaces[d.ID]; !ok || seen || !design[d.ID] || d.Signature == "" {
			continue
		}
		cwdRel, cwdAbs := langCwd(s, l.Name())
		if _, inside := inCwd(d.File, cwdRel); !inside {
			continue
		}
		passed, tests, executed, _, err := a.Coverage(cwdAbs, testPattern(d.ID))
		if err != nil {
			return nil, err
		}
		executed = prefixMap(cwdRel, executed)
		rep.Interfaces[d.ID] = testreport.IFCoverage{
			Tests:    nonNil(tests),
			Passed:   passed && len(tests) > 0,
			EntryHit: d.EntryLine > 0 && contains(executed[d.File], d.EntryLine),
		}
	}
	names := make([]string, 0, len(analyzers))
	for name := range analyzers {
		names = append(names, name)
	}
	sort.Strings(names)
	hit, total := map[string]int{}, map[string]int{} // 模块编号 -> 行数
	for _, name := range names {
		cwd := cwds[name]
		_, _, executed, statements, err := analyzers[name].Coverage(cwd[1], "")
		if err != nil {
			return nil, err
		}
		executed = prefixMap(cwd[0], executed)
		statements = prefixMap(cwd[0], statements)
		for _, m := range s.Project.ByKind["MOD"] {
			for file, lines := range statements {
				if !workspace.MatchAny(m.List("Paths"), file) {
					continue
				}
				total[m.ID] += len(lines)
				for _, n := range lines {
					if contains(executed[file], n) {
						hit[m.ID]++
					}
				}
			}
		}
	}
	for id, n := range total {
		if n > 0 {
			rep.Lines[id] = testreport.LineCount{Hit: hit[id], Total: n}
			rep.Modules[id] = math.Floor(float64(hit[id])*1000/float64(n)) / 10 // 保留一位小数，向下取整
		}
	}
	if e := rep.Write(testreport.UnitPath(s.Root, only)); e != nil {
		return rep, e
	}
	return rep, stageTool(s, only, "unit", testreport.UnitPath("", only))
}

func prefixMap(cwdRel string, in map[string][]int) map[string][]int {
	if cwdRel == "" || cwdRel == "." || len(in) == 0 {
		return in
	}
	out := make(map[string][]int, len(in))
	for k, v := range in {
		out[path.Join(cwdRel, k)] = v
	}
	return out
}

// testPattern 返回匹配测试名含接口编号的正则：IF-002 匹配 TestSave_IF_002、TestSave_IF_002_Empty，不匹配 IF_0021。
func testPattern(id string) string {
	return strings.ReplaceAll(id, "-", "_") + "([^0-9]|$)"
}

// analyzerOfInCwd 返回该语言在 cwd 下的源文件的 Coverer。
func analyzerOfInCwd(s *workspace.Snapshot, name, cwdRel string) (lang.Coverer, bool) {
	for _, f := range s.Sources {
		if f.Lang != nil && f.Lang.Name() == name {
			if _, ok := inCwd(f.Path, cwdRel); !ok {
				continue
			}
			if a, ok := lang.CovererFor(f.Path); ok {
				return a, true
			}
		}
	}
	return nil, false
}

func contains(sorted []int, n int) bool {
	i := sort.SearchInts(sorted, n)
	return i < len(sorted) && sorted[i] == n
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
