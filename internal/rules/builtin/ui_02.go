package builtin

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/tokenfmt"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// ui02：项目配置声明的每种 token 输出格式的生成文件存在，且与由 token 文件重新生成的内容一致（AC-015-1、AC-064-1，ADR-029、ADR-037）。
type ui02 struct{}

func (ui02) Needs() engine.Input { return engine.InputSources }
func (ui02) ID() string          { return "ui.02" }
func (ui02) Covers() []string    { return []string{"AC-015-1", "AC-064-1"} }
func (ui02) Fix() string {
	return "运行 harness ui build 重新生成；不要手改生成文件，改动写在 design/tokens.json"
}

func (ui02) Check(s *workspace.Snapshot) []engine.Violation {
	_, tk, _, exists := uiTokens(s)
	if !exists || tk == nil { // token 文件有错误时由 ui.01 报告
		return nil
	}
	fs, err := tokenfmt.Select(s.Config.UIFormats)
	if err != nil {
		return []engine.Violation{{File: workspace.ConfigFile, Line: 1, Msg: err.Error()}}
	}
	var out []engine.Violation
	for _, f := range fs {
		files, err := tokenfmt.Files(f, tk)
		if err != nil {
			out = append(out, engine.Violation{File: f.Output(), Line: 1, Msg: fmt.Sprintf("无法生成 %s 格式：%v", f.Name(), err)})
			continue
		}
		paths := make([]string, 0, len(files))
		for p := range files {
			paths = append(paths, p)
		}
		sort.Strings(paths)
		for _, p := range paths {
			want := files[p]
			got, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(p)))
			switch {
			case err != nil:
				out = append(out, engine.Violation{File: p, Line: 1, Msg: fmt.Sprintf("缺少 %s 格式的生成文件 %s", f.Name(), p)})
			case !bytes.Equal(got, want):
				out = append(out, engine.Violation{File: p, Line: firstDiff(got, want),
					Msg: fmt.Sprintf("%s 与由 design/tokens.json 重新生成的内容不一致", p)})
			}
		}
	}
	return out
}

// firstDiff 返回两段内容第一处不同所在的行号。
func firstDiff(a, b []byte) int {
	n := min(len(a), len(b))
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return bytes.Count(a[:i], []byte("\n")) + 1
}
