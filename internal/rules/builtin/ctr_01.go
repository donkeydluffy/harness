package builtin

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ctr01：100% 离线跨仓契约引用校验——当项目配置 upstreamContracts 或锁文件含 contracts 段时，
// 扫描架构文档与流程步骤中的 <alias>:IF-n / <alias>:EVT-n 引用并核验其存在于本地 harness.lock 的 contracts 段，
// 绝不访问网络或上游目录（AC-081-2，ADR-049）。
type ctr01 struct{}

func (ctr01) ID() string       { return "ctr.01" }
func (ctr01) Covers() []string { return []string{"AC-081-2"} }
func (ctr01) Fix() string {
	return "核对上游别名与接口/事件编号，或更新 harness.json 的 upstreamContracts 后运行 harness sync contracts 重新锁定本地契约快照"
}

var crossContractRe = regexp.MustCompile(`([A-Za-z][A-Za-z0-9_-]*):((?:IF|EVT)-\d+)`)

func (ctr01) Check(s *workspace.Snapshot) []engine.Violation {
	if len(s.Config.UpstreamContracts) == 0 && len(s.Lock.Contracts) == 0 {
		return nil
	}
	var out []engine.Violation
	for _, d := range s.Project.Docs {
		if !strings.HasPrefix(d.Path, "docs/architecture/") || !strings.HasSuffix(d.Path, ".md") {
			continue
		}
		inCode := false
		for i, line := range d.Lines {
			t := strings.TrimSpace(line)
			if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
				inCode = !inCode
				continue
			}
			if inCode {
				continue
			}
			seen := map[string]bool{}
			for _, m := range crossContractRe.FindAllStringSubmatchIndex(line, -1) {
				if !crossRefBoundary(line, m[0], m[1]) {
					continue
				}
				alias := line[m[2]:m[3]]
				targetID := line[m[4]:m[5]]
				if alias == "harness" || alias == "snapshot" || alias == "http" || alias == "https" {
					continue
				}
				key := alias + ":" + targetID
				if seen[key] {
					continue
				}
				seen[key] = true
				cl, ok := s.Lock.Contracts[alias]
				if !ok {
					out = append(out, engine.Violation{
						File: d.Path,
						Line: i + 1,
						Msg:  fmt.Sprintf("跨仓契约引用 %s 的上游别名 %q 未锁定在 harness.lock 的 contracts 段中", key, alias),
					})
					continue
				}
				if strings.HasPrefix(targetID, "IF-") {
					if cl.Interfaces[targetID] == "" {
						out = append(out, engine.Violation{
							File: d.Path,
							Line: i + 1,
							Msg:  fmt.Sprintf("跨仓契约引用 %s 在本地锁定的上游契约 %q 中不存在", key, alias),
						})
					}
				} else if strings.HasPrefix(targetID, "EVT-") {
					if cl.Events[targetID] == "" {
						out = append(out, engine.Violation{
							File: d.Path,
							Line: i + 1,
							Msg:  fmt.Sprintf("跨仓契约引用 %s 在本地锁定的上游契约 %q 中不存在", key, alias),
						})
					}
				}
			}
		}
	}
	return out
}

func crossRefBoundary(text string, start, end int) bool {
	word := func(c byte) bool {
		return c == '-' || c == '_' || c == '/' || (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
	}
	return (start == 0 || !word(text[start-1])) && (end == len(text) || !word(text[end]))
}
