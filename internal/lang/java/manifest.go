package java

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// MavenSearchURL 是 Maven Central 搜索接口的地址（AC-026-3）。
const MavenSearchURL = "https://search.maven.org/solrsearch/select"

func (Lang) Manifests() []string  { return []string{"pom.xml", "build.gradle", "build.gradle.kts"} }
func (Lang) Ecosystems() []string { return []string{"maven"} }

var (
	xmlTag     = regexp.MustCompile(`<(groupId|artifactId|version)>\s*([^<]*?)\s*</`)
	gradleDecl = regexp.MustCompile(`^\s*(?:implementation|api|compileOnly|runtimeOnly|testImplementation|testRuntimeOnly|testCompileOnly|annotationProcessor|kapt|ksp)\s*\(?\s*["']([^"':]+):([^"':]+)(?::([^"']*))?["']`)
)

// Dependencies 解析 pom.xml 的 <dependency>（名称写作 groupId:artifactId，行号取 artifactId 所在行），
// 或 build.gradle、build.gradle.kts 中常见配置的 "group:artifact:version" 声明（AC-026-1）。
// <parent>、<plugin> 等不在 <dependency> 中的坐标不计入。
func (Lang) Dependencies(p string, src []byte) []spec.Dependency {
	var out []spec.Dependency
	lines := strings.Split(string(src), "\n")
	if path.Base(p) != "pom.xml" {
		for i, l := range lines {
			if m := gradleDecl.FindStringSubmatch(l); m != nil {
				out = append(out, spec.Dependency{Ecosystem: "maven", Name: m[1] + ":" + m[2], Version: m[3], Line: i + 1})
			}
		}
		return out
	}
	in := false
	var group, artifact, version string
	line := 0
	for i, l := range lines {
		if strings.Contains(l, "<dependency>") {
			in, group, artifact, version, line = true, "", "", "", 0
		}
		if !in {
			continue
		}
		for _, m := range xmlTag.FindAllStringSubmatch(l, -1) {
			switch m[1] {
			case "groupId":
				group = m[2]
			case "artifactId":
				artifact, line = m[2], i+1
			case "version":
				version = m[2]
			}
		}
		if strings.Contains(l, "</dependency>") {
			in = false
			if group != "" && artifact != "" {
				out = append(out, spec.Dependency{Ecosystem: "maven", Name: group + ":" + artifact, Version: version, Line: line})
			}
		}
	}
	return out
}

// Lookup 按 groupId:artifactId 查询 Maven Central 的版本列表，首次发布时间取返回版本中最早的时间戳；
// 没有任何版本时 Exists 为 false。
func (Lang) Lookup(ctx context.Context, fetch spec.Fetch, _ string, name string) (spec.PackageInfo, error) {
	g, a, ok := strings.Cut(name, ":")
	if !ok {
		return spec.PackageInfo{}, fmt.Errorf("maven 包名应写作 groupId:artifactId：%s", name)
	}
	q := url.Values{"q": {fmt.Sprintf(`g:"%s" AND a:"%s"`, g, a)}, "core": {"gav"}, "rows": {"200"}, "wt": {"json"}}
	u := MavenSearchURL + "?" + q.Encode()
	b, found, err := fetch(ctx, u)
	if err != nil || !found {
		return spec.PackageInfo{}, err
	}
	var doc struct {
		Response struct {
			Docs []struct {
				Timestamp int64 `json:"timestamp"`
			} `json:"docs"`
		} `json:"response"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return spec.PackageInfo{}, fmt.Errorf("%s 的响应无法解析：%w", u, err)
	}
	var info spec.PackageInfo
	for _, d := range doc.Response.Docs {
		t := time.UnixMilli(d.Timestamp).UTC()
		info.Exists = true
		if d.Timestamp > 0 && (info.FirstPublished.IsZero() || t.Before(info.FirstPublished)) {
			info.FirstPublished = t
		}
	}
	return info, nil
}
