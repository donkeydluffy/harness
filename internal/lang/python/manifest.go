package python

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// PyPIURL 是 PyPI JSON API 的地址（AC-026-3）。
const PyPIURL = "https://pypi.org/pypi"

func (Lang) Manifests() []string  { return []string{"pyproject.toml", "requirements*.txt"} }
func (Lang) Ecosystems() []string { return []string{"pypi"} }

var (
	reqName   = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._-]*)\s*(?:\[[^\]]*\])?\s*(.*)$`)
	quoted    = regexp.MustCompile(`"([^"]+)"|'([^']+)'`)
	poetryDep = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._-]*)\s*=\s*(.*)$`)
)

// Dependencies 解析 requirements*.txt 的每行，或 pyproject.toml 中 [project] 的 dependencies 数组
// 与 [tool.poetry.dependencies]、[tool.poetry.group.*.dependencies] 表（跳过 python 本身）（AC-026-1）。
func (Lang) Dependencies(p string, src []byte) []spec.Dependency {
	lines := strings.Split(string(src), "\n")
	if path.Base(p) != "pyproject.toml" {
		var out []spec.Dependency
		for i, l := range lines {
			if d, ok := requirement(l, i+1); ok {
				out = append(out, d)
			}
		}
		return out
	}
	var out []spec.Dependency
	table, inArray := "", false
	for i, raw := range lines {
		l := strings.TrimSpace(strings.SplitN(raw, "#", 2)[0])
		switch {
		case strings.HasPrefix(l, "["):
			table, inArray = strings.Trim(l, "[] "), false
			continue
		case table == "project" && !inArray && strings.HasPrefix(l, "dependencies"):
			_, rest, _ := strings.Cut(l, "=")
			l, inArray = rest, true
		}
		switch {
		case inArray:
			for _, m := range quoted.FindAllStringSubmatch(l, -1) {
				if d, ok := requirement(m[1]+m[2], i+1); ok {
					out = append(out, d)
				}
			}
			inArray = !strings.Contains(l, "]")
		case table == "tool.poetry.dependencies" || strings.HasPrefix(table, "tool.poetry.group.") && strings.HasSuffix(table, ".dependencies"):
			if m := poetryDep.FindStringSubmatch(l); m != nil && m[1] != "python" {
				out = append(out, spec.Dependency{Ecosystem: "pypi", Name: m[1], Version: strings.Trim(m[2], `"' `), Line: i + 1})
			}
		}
	}
	return out
}

// requirement 解析一条 PEP 508 依赖，如 requests[socks]>=2.0; python_version<"3.8"；注释、空行与 -r 等选项返回 false。
func requirement(s string, line int) (spec.Dependency, bool) {
	s = strings.TrimSpace(strings.SplitN(s, "#", 2)[0])
	if s == "" || strings.HasPrefix(s, "-") {
		return spec.Dependency{}, false
	}
	m := reqName.FindStringSubmatch(s)
	if m == nil {
		return spec.Dependency{}, false
	}
	ver, _, _ := strings.Cut(m[2], ";")
	return spec.Dependency{Ecosystem: "pypi", Name: m[1], Version: strings.TrimSpace(ver), Line: line}, true
}

// Lookup 查询 PyPI JSON API，首次发布时间取全部版本文件中最早的上传时间；包不存在时 Exists 为 false。
func (Lang) Lookup(ctx context.Context, fetch spec.Fetch, _ string, name string) (spec.PackageInfo, error) {
	u := PyPIURL + "/" + name + "/json"
	b, found, err := fetch(ctx, u)
	if err != nil || !found {
		return spec.PackageInfo{}, err
	}
	var doc struct {
		Releases map[string][]struct {
			Upload time.Time `json:"upload_time_iso_8601"`
		} `json:"releases"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return spec.PackageInfo{}, fmt.Errorf("%s 的响应无法解析：%w", u, err)
	}
	info := spec.PackageInfo{Exists: true}
	for _, files := range doc.Releases {
		for _, f := range files {
			if !f.Upload.IsZero() && (info.FirstPublished.IsZero() || f.Upload.Before(info.FirstPublished)) {
				info.FirstPublished = f.Upload
			}
		}
	}
	return info, nil
}
