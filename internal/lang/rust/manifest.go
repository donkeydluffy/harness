package rust

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/donkeydluffy/harness/internal/lang/spec"
)

// CratesURL 是 crates.io API 的地址（AC-059-6）。
const CratesURL = "https://crates.io/api/v1/crates"

func (Lang) Manifests() []string  { return []string{"Cargo.toml"} }
func (Lang) Ecosystems() []string { return []string{"crates"} }

var (
	depSections = []string{"dependencies", "dev-dependencies", "build-dependencies", "workspace.dependencies"}
	fieldRe     = regexp.MustCompile(`\b(version|package|path|git)\s*=\s*"([^"]*)"`)
)

// Dependencies 按行扫描 Cargo.toml 的 dependencies、dev-dependencies、build-dependencies、workspace.dependencies 段
// （含 target 下的同名段与 [段.名称] 子表），返回 crates.io 依赖；带 path、git 或 workspace = true 的不返回（ADR-031）。
// package 改名时 Name 为 crates.io 上的包名。
func (Lang) Dependencies(_ string, src []byte) []spec.Dependency {
	type dep struct {
		name, version, pkg string
		local              bool // path、git 或 workspace = true
		line               int
	}
	var out []spec.Dependency
	var sub *dep // 当前 [段.名称] 子表
	flush := func(d *dep) {
		if d == nil || d.local {
			return
		}
		name := d.name
		if d.pkg != "" {
			name = d.pkg
		}
		out = append(out, spec.Dependency{Ecosystem: "crates", Name: name, Version: d.version, Line: d.line})
	}
	inDeps := func(s string) bool {
		for _, x := range depSections {
			if s == x || strings.HasPrefix(s, "target.") && strings.HasSuffix(s, "."+x) {
				return true
			}
		}
		return false
	}
	section := ""
	for i, raw := range strings.Split(string(src), "\n") {
		l := strings.TrimSpace(stripTomlComment(raw))
		if m := sectionRe.FindStringSubmatch(l); m != nil {
			flush(sub)
			sub, section = nil, strings.TrimSpace(m[1])
			if j := strings.LastIndexByte(section, '.'); j > 0 && inDeps(section[:j]) {
				sub = &dep{name: section[j+1:], line: i + 1}
			}
			continue
		}
		m := keyRe.FindStringSubmatch(l)
		switch {
		case m == nil:
		case sub != nil:
			field(m[1]+" = "+m[2], &sub.version, &sub.pkg, &sub.local)
		case inDeps(section):
			d := dep{name: m[1], line: i + 1}
			if v := strValRe.FindStringSubmatch(m[2]); v != nil {
				d.version = v[1]
			} else {
				field(m[2], &d.version, &d.pkg, &d.local)
			}
			flush(&d)
		}
	}
	flush(sub)
	return out
}

// field 从 `version = "1", path = "…"` 形式的键值中取出版本与 package 改名，并记录是否为本地或 workspace 依赖。
func field(kv string, version, pkg *string, local *bool) {
	for _, f := range fieldRe.FindAllStringSubmatch(kv, -1) {
		switch f[1] {
		case "version":
			*version = f[2]
		case "package":
			*pkg = f[2]
		default:
			*local = true
		}
	}
	*local = *local || wsTrueRe.MatchString(kv)
}

// stripTomlComment 去掉字符串外的 # 注释。
func stripTomlComment(l string) string {
	in := false
	for i := 0; i < len(l); i++ {
		switch {
		case l[i] == '"' && (i == 0 || l[i-1] != '\\'):
			in = !in
		case l[i] == '#' && !in:
			return l[:i]
		}
	}
	return l
}

// Lookup 查询 crates.io 的 crate 接口，首次发布时间取 crate.created_at；404 时 Exists 为 false。
// 请求的 User-Agent 由 fetch（IF-051）设置，crates.io 拒绝不带 User-Agent 的请求。
func (Lang) Lookup(ctx context.Context, fetch spec.Fetch, _ string, name string) (spec.PackageInfo, error) {
	u := CratesURL + "/" + name
	b, found, err := fetch(ctx, u)
	if err != nil || !found {
		return spec.PackageInfo{}, err
	}
	var doc struct {
		Crate struct {
			Created time.Time `json:"created_at"`
		} `json:"crate"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return spec.PackageInfo{}, fmt.Errorf("%s 的响应无法解析：%w", u, err)
	}
	return spec.PackageInfo{Exists: true, FirstPublished: doc.Crate.Created}, nil
}
