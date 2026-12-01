package app

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/workspace"
)

// CodeownersFile 是生成的 CODEOWNERS 相对项目根的路径。
const CodeownersFile = ".github/CODEOWNERS"

// CodeownersMarker 是生成文件的第一行；已有文件第一行不是它时不覆盖（AC-009-6）。
const CodeownersMarker = "# 由 harness codeowners 根据架构声明中模块的 Owner 生成，请勿手改"

// ErrNotGenerated 表示已有的 CODEOWNERS 不是 harness 生成的。
var ErrNotGenerated = errors.New(CodeownersFile + " 已存在且不是 harness 生成的，未覆盖")

// harness:IF-042
func Codeowners(root string) (path string, err error) {
	p := filepath.Join(root, filepath.FromSlash(CodeownersFile))
	if old, err := os.ReadFile(p); err == nil && strings.SplitN(string(old), "\n", 2)[0] != CodeownersMarker {
		return CodeownersFile, ErrNotGenerated
	}
	s, err := workspace.Load(root, workspace.LoadOptions{WithSources: true})
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", err
	}
	return CodeownersFile, os.WriteFile(p, []byte(codeowners(s)), 0o644)
}

// codeowners 生成文件内容：先按模块编号列出 Paths，再按文件路径列出接口锚点所在文件；
// CODEOWNERS 中后出现的行优先，接口文件的 owner 因此覆盖其模块路径的 owner。
func codeowners(s *workspace.Snapshot) string {
	var ids []string
	for _, d := range s.Project.Docs {
		if strings.HasPrefix(d.Path, "docs/architecture/") {
			for _, e := range d.Entities {
				if e.Kind == "MOD" && e.Fields["Status"] != "Removed" {
					ids = append(ids, e.ID)
				}
			}
		}
	}
	sort.Strings(ids)
	b := []string{CodeownersMarker}
	for _, id := range ids {
		m := s.Project.ByID[id]
		if own := m.List("Owner"); len(own) > 0 {
			for _, g := range m.List("Paths") {
				b = append(b, "/"+g+" "+strings.Join(own, " "))
			}
		}
	}
	files := map[string][]string{}
	for _, d := range s.Anchors() {
		e := s.Project.ByID[d.ID]
		if e == nil {
			continue
		}
		mod := e.Fields["Module"]
		var own []string
		if m := s.Project.ByID[mod]; m != nil {
			own = m.List("Owner")
		}
		for _, id := range ids {
			if m := s.Project.ByID[id]; contains(m.List("Depends"), mod) {
				own = union(own, m.List("Owner"))
			}
		}
		files[d.File] = union(files[d.File], own)
	}
	var paths []string
	for f, own := range files {
		if len(own) > 0 {
			paths = append(paths, f)
		}
	}
	sort.Strings(paths)
	for _, f := range paths {
		b = append(b, "/"+f+" "+strings.Join(files[f], " "))
	}
	return strings.Join(b, "\n") + "\n"
}

func contains(list []string, x string) bool {
	for _, v := range list {
		if v == x {
			return true
		}
	}
	return false
}

// union 把 add 中尚未出现的项按顺序追加到 a 后。
func union(a, add []string) []string {
	for _, x := range add {
		if !contains(a, x) {
			a = append(a, x)
		}
	}
	return a
}
