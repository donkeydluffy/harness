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
	return checkReportNamesFold(paths, runtime.GOOS == "windows" || runtime.GOOS == "darwin")
}

func checkReportNamesFold(paths []string, ci bool) error {
	seen := map[string]string{}
	parents := map[string]string{}
	for _, p := range paths {
		if _, e := filepath.Localize(p); e != nil {
			return fmt.Errorf("请使用可移植的报告名称 %s", p)
		}
		key := pathKey(p, ci)
		if other, ok := seen[key]; ok && other != p {
			return fmt.Errorf("报告路径冲突 %s 与 %s", p, other)
		}
		seen[key] = p
		for parent := path.Dir(p); parent != "." && parent != ""; parent = path.Dir(parent) {
			parents[pathKey(parent, ci)] = p
		}
	}
	for _, p := range paths {
		if child, ok := parents[pathKey(p, ci)]; ok {
			return fmt.Errorf("报告路径冲突 %s 与 %s", p, child)
		}
	}
	return nil
}

func pathKey(p string, ci bool) string {
	if ci {
		return strings.ToLower(p)
	}
	return p
}

func matchPath(pattern, p string, ci bool) bool {
	if ci {
		return Match(strings.ToLower(pattern), strings.ToLower(p))
	}
	return Match(pattern, p)
}

func matchAnyPath(patterns []string, p string, ci bool) bool {
	for _, g := range patterns {
		if matchPath(g, p, ci) {
			return true
		}
	}
	return false
}

func flipASCIICase(s string) (string, bool) {
	b := []byte(s)
	changed := false
	for i, c := range b {
		switch {
		case c >= 'a' && c <= 'z':
			b[i] = c - ('a' - 'A')
			changed = true
		case c >= 'A' && c <= 'Z':
			b[i] = c + ('a' - 'A')
			changed = true
		}
	}
	return string(b), changed
}

// dirCaseInsensitive 以只读方式探测工作区所在卷的实际大小写等价语义，无法探测时回退平台默认值。
func dirCaseInsensitive(root *os.Root) bool {
	probe := func(name string) (bool, bool) {
		flipped, ok := flipASCIICase(name)
		if !ok {
			return false, false
		}
		st1, e1 := root.Lstat(name)
		if e1 != nil {
			return false, false
		}
		st2, e2 := root.Lstat(flipped)
		if e2 == nil {
			return os.SameFile(st1, st2), true
		}
		if os.IsNotExist(e2) {
			return false, true
		}
		return false, false
	}
	for _, cand := range []string{"harness.json", ".harness", "docs"} {
		if ci, ok := probe(cand); ok {
			return ci
		}
	}
	if entries, err := os.ReadDir(root.Name()); err == nil {
		for _, ent := range entries {
			if ci, ok := probe(ent.Name()); ok {
				return ci
			}
		}
	}
	return runtime.GOOS == "windows" || runtime.GOOS == "darwin"
}
