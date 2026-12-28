package workspace

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

// 按实际访问顺序检查目录，在遇到 .. 之前就拒绝链接。只允许输出缺少尾部目录。
func checkedPath(root *os.Root, cwd, name string, output bool) (string, error) {
	bad := fmt.Errorf("路径未能确认、经过链接或越界")
	if name == "" || filepath.IsAbs(cwd) || filepath.VolumeName(cwd) != "" {
		return "", bad
	}
	raw := filepath.ToSlash(cwd) + "/" + filepath.ToSlash(name)
	if filepath.IsAbs(name) {
		var ok bool
		raw, ok = strings.CutPrefix(filepath.ToSlash(name), strings.TrimSuffix(filepath.ToSlash(root.Name()), "/")+"/")
		if !ok || output {
			return "", bad
		}
	} else if filepath.VolumeName(name) != "" {
		return "", bad
	}
	p := "."
	missing := false
	parts := strings.Split(raw, "/")
	for i, part := range parts {
		switch part {
		case "", ".":
			continue
		case "..":
			if p == "." || missing {
				return "", bad
			}
			p = path.Dir(p)
		default:
			if !filepath.IsLocal(part) || strings.Contains(part, "\\") {
				return "", bad
			}
			p = path.Join(p, part)
			if missing {
				if !output && i < len(parts)-1 {
					return "", bad
				}
				continue
			}
			st, e := root.Lstat(p)
			if os.IsNotExist(e) && (output || i == len(parts)-1) {
				missing = true
				continue
			}
			if e != nil || st.Mode()&os.ModeSymlink != 0 || i < len(parts)-1 && !st.IsDir() {
				return "", bad
			}
		}
	}
	return p, nil
}

func checkReportNames(paths []string) error {
	seen := map[string]string{}
	for _, p := range paths {
		if _, e := filepath.Localize(p); e != nil {
			return fmt.Errorf("请使用可移植的报告名称 %s", p)
		}
		key := p
		if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
			key = strings.ToLower(p)
		}
		if other, ok := seen[key]; ok && other != p {
			return fmt.Errorf("报告路径冲突 %s 与 %s", p, other)
		}
		seen[key] = p
	}
	return nil
}
