package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/design"
	"github.com/donkeydluffy/harness/internal/scaffold"
	"github.com/donkeydluffy/harness/internal/tokenfmt"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// UIBuild 由 design/tokens.json 生成全部 token 输出格式的文件（IF-056 Build），返回写入的路径（AC-015-1）。
// skeleton 为真且 token 文件不存在时先写入 scaffold.TokenSkeleton（harness init --ui，AC-015-4）。
// token 文件不存在或解析失败时返回错误并列出出错的 token 路径，不写任何文件（AC-015-1/E1）。
// harness:IF-057
func UIBuild(root string, skeleton bool) ([]string, error) {
	tokenPath := filepath.Join(root, filepath.FromSlash(design.TokenFile))
	data, err := os.ReadFile(tokenPath)
	var written []string
	switch {
	case errors.Is(err, os.ErrNotExist) && skeleton:
		data = scaffold.TokenSkeleton()
		if err := writeUIFile(tokenPath, data); err != nil {
			return nil, err
		}
		written = append(written, design.TokenFile)
	case errors.Is(err, os.ErrNotExist):
		return nil, fmt.Errorf("没有 %s：运行 harness init --ui 生成骨架，或按 ui skill 新建", design.TokenFile)
	case err != nil:
		return nil, err
	}
	tk, errs := design.Parse(data)
	if errs != nil {
		lines := make([]string, len(errs))
		for i, e := range errs {
			lines[i] = "  " + e.Error()
		}
		return written, fmt.Errorf("%s 有 %d 处错误，未生成文件：\n%s", design.TokenFile, len(errs), strings.Join(lines, "\n"))
	}
	cfg, err := workspace.LoadConfig(filepath.Join(root, workspace.ConfigFile))
	if err != nil {
		return written, err
	}
	files, err := tokenfmt.BuildFor(tk, cfg.UIFormats)
	if err != nil {
		return written, err
	}
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if err := writeUIFile(filepath.Join(root, filepath.FromSlash(p)), files[p]); err != nil {
			return written, err
		}
		written = append(written, p)
	}
	return written, nil
}

func writeUIFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
