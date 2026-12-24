package workspace

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
)

var managedHash = regexp.MustCompile(`^sha256:[a-f0-9]{64}$`)

// RetiredReports 在语言锁内检查移除状态及整份清单，拒绝隔离配置输入或其他记录的输出。
func (s *Snapshot) RetiredReports(root *os.Root, name string, validate func(string, []byte) error) ([]string, error) {
	if len(s.Config.Languages) == 0 || slices.Contains(s.Config.Languages, name) {
		return nil, fmt.Errorf("语言配置已变化")
	}
	record := IntegrationPath(name)
	if e := safeOutput(s.Root, record); e != nil {
		return nil, e
	}
	raw, err := root.ReadFile(record)
	if os.IsNotExist(err) {
		return nil, nil
	}
	var r IntegrationRun
	if err != nil || json.Unmarshal(raw, &r) != nil || r.Language != name || r.Version != IntegrationVersion || strings.TrimSpace(r.RunID) == "" || !fs.ValidPath(r.Cwd) || !r.Complete || r.ExitCode == nil || *r.ExitCode != 0 || len(r.Reports) == 0 {
		return nil, fmt.Errorf("无法确认旧记录")
	}
	for _, hash := range []string{r.CommandHash, r.ConfigHash, r.SourceHash, r.TestHash} {
		if !managedHash.MatchString(hash) {
			return nil, fmt.Errorf("旧记录摘要无效")
		}
	}
	var paths []string
	previous := ""
	for _, f := range r.Reports {
		p := f.Path
		if p <= previous || !fs.ValidPath(p) || strings.Contains(p, "\\") || path.Dir(p) != path.Join(r.Cwd, ".harness/reports") && path.Dir(p) != ".harness/reports" || !slices.Contains([]string{".xml", ".jsonl"}, path.Ext(p)) {
			return nil, fmt.Errorf("非受管输出 %s", p)
		}
		paths = append(paths, p)
		previous = p
	}
	owners, err := s.reportOwners(paths, name)
	if err != nil {
		return nil, err
	}
	for _, f := range r.Reports {
		b, e := root.ReadFile(f.Path)
		if owners[f.Path] != name || e != nil || Digest(b) != f.Hash {
			return nil, fmt.Errorf("报告已变化或归属冲突 %s", f.Path)
		}
		if e := validate(f.Path, b); e != nil {
			return nil, e
		}
	}
	records, err := fs.Glob(root.FS(), IntegrationPath("*"))
	if err != nil {
		return nil, err
	}
	for _, p := range records {
		if p == record {
			continue
		}
		var other IntegrationRun
		b, e := root.ReadFile(p)
		if e != nil || json.Unmarshal(b, &other) != nil || other.RunID == r.RunID {
			return nil, fmt.Errorf("请核对冲突记录 %s", p)
		}
		for _, f := range other.Reports {
			if slices.Contains(paths, f.Path) {
				return nil, fmt.Errorf("报告归属冲突 %s %s", p, f.Path)
			}
		}
	}
	return append(paths, record), nil
}
