package csharp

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

// NuGetURL 是 NuGet v3 Registration API 的基地址（AC-063-6，ADR-035）。
const NuGetURL = "https://api.nuget.org/v3/registration5-semver1"

var (
	pkgTagRe  = regexp.MustCompile(`<(?:PackageReference|PackageVersion)\b([^>]*)>`)
	incAttrRe = regexp.MustCompile(`\bInclude\s*=\s*"([^"]+)"`)
	verAttrRe = regexp.MustCompile(`\bVersion\s*=\s*"([^"]+)"`)
	verElemRe = regexp.MustCompile(`<Version>\s*([^<\s]+)\s*</Version>`)
)

// Manifests 返回 C# 依赖清单文件模式（IF-046，AC-063-6）。
func (Lang) Manifests() []string { return []string{"*.csproj", "Directory.Packages.props"} }

// Ecosystems 返回 NuGet 生态名（IF-046）。
func (Lang) Ecosystems() []string { return []string{"nuget"} }

// Dependencies 解析 *.csproj 的 PackageReference 与 Directory.Packages.props 的 PackageVersion（AC-063-6）。
func (Lang) Dependencies(p string, src []byte) []spec.Dependency {
	base := path.Base(p)
	if !strings.EqualFold(path.Ext(base), ".csproj") && !strings.EqualFold(base, "Directory.Packages.props") {
		return nil
	}
	stripped := stripCSComments(src)
	var out []spec.Dependency
	for _, loc := range pkgTagRe.FindAllStringSubmatchIndex(stripped, -1) {
		attrs := stripped[loc[2]:loc[3]]
		im := incAttrRe.FindStringSubmatch(attrs)
		if im == nil {
			continue
		}
		ver := ""
		if vm := verAttrRe.FindStringSubmatch(attrs); vm != nil {
			ver = vm[1]
		} else if !strings.HasSuffix(strings.TrimSpace(attrs), "/") {
			rest := stripped[loc[1]:]
			if end := strings.Index(rest, "</Package"); end >= 0 {
				if vm := verElemRe.FindStringSubmatch(rest[:end]); vm != nil {
					ver = vm[1]
				}
			}
		}
		line := strings.Count(stripped[:loc[0]], "\n") + 1
		out = append(out, spec.Dependency{
			Ecosystem: "nuget",
			Name:      strings.TrimSpace(im[1]),
			Version:   ver,
			Line:      line,
		})
	}
	return out
}

type regLeaf struct {
	CatalogEntry struct {
		Published string `json:"published"`
	} `json:"catalogEntry"`
}

type regPage struct {
	ID    string    `json:"@id"`
	Items []regLeaf `json:"items"`
}

// Lookup 经 Fetch 查询 NuGet v3 Registration API，404 为不存在，首次发布时间取最早版本的 published（AC-063-6）。
func (Lang) Lookup(ctx context.Context, fetch spec.Fetch, ecosystem, name string) (spec.PackageInfo, error) {
	if ecosystem != "nuget" {
		return spec.PackageInfo{}, fmt.Errorf("csharp 不支持生态 %s", ecosystem)
	}
	u := NuGetURL + "/" + strings.ToLower(strings.TrimSpace(name)) + "/index.json"
	body, found, err := fetch(ctx, u)
	if err != nil {
		return spec.PackageInfo{}, err
	}
	if !found {
		return spec.PackageInfo{Exists: false}, nil
	}
	var idx struct {
		Items []regPage `json:"items"`
	}
	if err := json.Unmarshal(body, &idx); err != nil {
		return spec.PackageInfo{}, fmt.Errorf("解析 NuGet 响应 %s：%w", u, err)
	}
	var earliest time.Time
	consider := func(leaves []regLeaf) {
		for _, lf := range leaves {
			if ts, ok := parseNuGetTime(lf.CatalogEntry.Published); ok && ts.Year() > 1900 {
				if earliest.IsZero() || ts.Before(earliest) {
					earliest = ts
				}
			}
		}
	}
	for _, page := range idx.Items {
		consider(page.Items)
	}
	if earliest.IsZero() && len(idx.Items) > 0 && len(idx.Items[0].Items) == 0 && idx.Items[0].ID != "" {
		pb, ok, err := fetch(ctx, idx.Items[0].ID)
		if err != nil {
			return spec.PackageInfo{}, err
		}
		if ok {
			var page regPage
			if err := json.Unmarshal(pb, &page); err != nil {
				return spec.PackageInfo{}, fmt.Errorf("解析 NuGet 分页 %s：%w", idx.Items[0].ID, err)
			}
			consider(page.Items)
		}
	}
	return spec.PackageInfo{Exists: true, FirstPublished: earliest}, nil
}

func parseNuGetTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05.9999999", "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}
