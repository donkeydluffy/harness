package builtin

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/donkeydluffy/harness/internal/design"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// uiTokens 读取并解析设计 token 文件；文件不存在时 exists 为假，ui.* 都不报告（AC-015-1/B1）。
func uiTokens(s *workspace.Snapshot) (data []byte, tk *design.Tokens, errs []design.TokenError, exists bool) {
	data, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(design.TokenFile)))
	if err != nil {
		return nil, nil, nil, false
	}
	tk, errs = design.Parse(data)
	return data, tk, errs, true
}

// tokenLine 返回 token 路径最后一段（作为 JSON 键）在文件中首次出现的行号；找不到时为 1。
func tokenLine(data []byte, path string) int {
	seg := path[strings.LastIndex(path, ".")+1:]
	if i := strings.Index(seg, "["); i >= 0 {
		seg = seg[:i]
	}
	if i := bytes.Index(data, []byte(`"`+seg+`"`)); i >= 0 {
		return bytes.Count(data[:i], []byte("\n")) + 1
	}
	return 1
}

// 未配置 sourcePaths 时遍历项目，跳过这些目录（与源码加载相同，ADR-029）。
var uiSkipDirs = map[string]bool{".git": true, ".harness": true, "node_modules": true, "vendor": true, "testdata": true}

// styleFiles 返回 sourcePaths 内扩展名属于 StyleExts 的文件，跳过 skip 中的生成文件，按路径排序。
func styleFiles(s *workspace.Snapshot, skip map[string]bool) ([]string, error) {
	exts := map[string]bool{}
	for _, e := range design.StyleExts {
		exts[e] = true
	}
	var out []string
	err := filepath.WalkDir(s.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(s.Root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel != "." && uiSkipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !exts[filepath.Ext(rel)] || skip[rel] || len(s.Config.SourcePaths) > 0 && !workspace.MatchAny(s.Config.SourcePaths, rel) {
			return nil
		}
		out = append(out, rel)
		return nil
	})
	return out, err
}
