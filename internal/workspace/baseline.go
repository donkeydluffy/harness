package workspace

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/donkeydluffy/harness/internal/lock"
)

// BaselineFile 复用导出受保护违规基线文件路径常量，供门禁模块使用（ADR-049）。
const BaselineFile = lock.BaselineFile

// UpstreamContract 声明一个消费方仓库依赖的上游离线契约包（FR-081，AC-081-2）。
type UpstreamContract struct {
	Alias string `json:"alias"`
	Path  string `json:"path"`
}

// IsProductMode 判断项目配置是否处于独立产品模式（FR-080，AC-080-1）。
func (c *Config) IsProductMode() bool {
	return c != nil && strings.EqualFold(strings.TrimSpace(c.Mode), "product")
}

// HeadCommit 返回当前 Git 仓库的 HEAD 提交哈希；非 Git 仓库或尚无提交时返回 "none"（AC-081-1）。
func (s *Snapshot) HeadCommit() string {
	if s == nil || s.Repo == nil {
		return "none"
	}
	h, err := s.Repo.LastCommit(nil)
	if err != nil || strings.TrimSpace(h) == "" {
		return "none"
	}
	return strings.TrimSpace(h)
}

// ChangedLines 计算工作区相对 HEAD 新增或修改的 1-based 行号集合（路径 -> 行号集合），
// 供 Clean-as-You-Code 判定变更行不享受违规基线豁免（AC-079-2，ADR-049）。
// 非 Git 仓库或尚无提交时返回空映射。
func (s *Snapshot) ChangedLines() map[string]map[int]bool {
	out := map[string]map[int]bool{}
	if s == nil || s.Repo == nil {
		return out
	}
	diffs, err := s.Repo.DiffFiles("HEAD")
	if err != nil {
		return out
	}
	for _, fc := range diffs {
		if fc.Status == "D" || fc.Path == "" {
			continue
		}
		rel := filepath.ToSlash(fc.Path)
		curBytes, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(rel)))
		if err != nil {
			continue
		}
		newLines := splitLines(string(curBytes))
		oldBytes, err := s.Repo.FileAt("HEAD", rel)
		if err != nil {
			// 新增或未跟踪文件：全部行视为变更行。
			lines := make(map[int]bool, len(newLines))
			for i := 1; i <= len(newLines); i++ {
				lines[i] = true
			}
			if len(lines) > 0 {
				out[rel] = lines
			}
			continue
		}
		oldLines := splitLines(string(oldBytes))
		if changed := diffChangedLines(oldLines, newLines); len(changed) > 0 {
			out[rel] = changed
		}
	}
	return out
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// diffChangedLines 返回 newLines 中相对 oldLines 新增或修改的 1-based 行号集合。
func diffChangedLines(oldLines, newLines []string) map[int]bool {
	m, n := len(oldLines), len(newLines)
	// 先裁剪公共前缀与后缀以缩小 DP 规模。
	pre := 0
	for pre < m && pre < n && oldLines[pre] == newLines[pre] {
		pre++
	}
	suf := 0
	for suf < m-pre && suf < n-pre && oldLines[m-1-suf] == newLines[n-1-suf] {
		suf++
	}
	a := oldLines[pre : m-suf]
	b := newLines[pre : n-suf]
	if len(b) == 0 {
		return nil
	}
	if len(a) == 0 {
		res := make(map[int]bool, len(b))
		for i := range b {
			res[pre+i+1] = true
		}
		return res
	}
	// 超大差异区间回退为整段标记，避免极端内存占用。
	if len(a)*len(b) > 4_000_000 {
		res := make(map[int]bool, len(b))
		for i := range b {
			res[pre+i+1] = true
		}
		return res
	}
	la, lb := len(a), len(b)
	dp := make([][]int, la+1)
	for i := range dp {
		dp[i] = make([]int, lb+1)
	}
	for i := la - 1; i >= 0; i-- {
		for j := lb - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	matched := make([]bool, lb)
	i, j := 0, 0
	for i < la && j < lb {
		if a[i] == b[j] {
			matched[j] = true
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			i++
		} else {
			j++
		}
	}
	res := map[int]bool{}
	for idx, ok := range matched {
		if !ok {
			res[pre+idx+1] = true
		}
	}
	return res
}
