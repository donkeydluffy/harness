package scaffold

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/adapter"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/version"
	"github.com/donkeydluffy/harness/internal/workspace"
)

// Expected 返回纳入版本库的生成文件的期望内容（IF-021）：已登记代理中 hook 配置存在的视为启用，
// 比对其 hook 配置、skill 与代理说明，一个都不存在时要求 claudecode 的（AC-044-3/B1）；hook 配置缺失时报告，
// skill 与代理说明只比对已存在的（缺失时 harness init 补写）；
// CI 配置只比对已存在的那一份（缺少 CI 配置由 ci.01 报告），按其中固定的 harness 版本生成（AC-051-3）。
// git hook 不在版本库中，不比对。
//
// harness:IF-021
func Expected(s *workspace.Snapshot) (map[string][]byte, error) {
	out := map[string][]byte{}
	var enabled []string
	for _, f := range workspace.Agents() {
		if _, err := os.Stat(filepath.Join(s.Root, filepath.FromSlash(f.HookConfig))); err == nil {
			enabled = append(enabled, f.Name)
		}
	}
	if len(enabled) == 0 {
		enabled = []string{"claudecode"}
	}
	for _, name := range enabled {
		a, ok := adapter.Get(name)
		if !ok {
			continue
		}
		files := map[string][]byte{}
		if err := agentFilesForMode(files, a, "harness", s.Config.IsProductMode()); err != nil {
			return nil, err
		}
		hook, _ := a.HookConfig("harness")
		for p, b := range files {
			if _, err := os.Stat(filepath.Join(s.Root, filepath.FromSlash(p))); p == hook || err == nil {
				out[p] = b
			}
		}
	}
	for ci, p := range ciFiles {
		cur, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(p)))
		if err != nil {
			continue
		}
		pin, _ := pinned(cur)
		b, err := ciConfig(ci, s.Config, InitOptions{SelfHosted: selfHosted(s.Root), CIVersion: pin, Mode: s.Config.Mode})
		if err != nil {
			return nil, err
		}
		out[p] = b
	}
	return out, nil
}

// Rule 返回本模块注册的规则 cfg.02：生成文件与 Expected 一致（AC-041-2）。
func Rule() engine.Rule { return cfg02{} }

type cfg02 struct{}

func (cfg02) ID() string       { return "cfg.02" }
func (cfg02) Covers() []string { return []string{"AC-041-2"} }
func (cfg02) Fix() string {
	return "运行 harness upgrade --dry-run 预览并执行 harness upgrade 平滑升级（或删除被改动的生成文件后运行 harness init --lang <语言> 重新生成）；要定制内容时改 harness 的模板而不是生成文件"
}

func (cfg02) Check(s *workspace.Snapshot) []engine.Violation {
	// 没有 harness.json 说明项目尚未执行 harness init，没有生成文件可比对。
	if _, err := os.Stat(filepath.Join(s.Root, workspace.ConfigFile)); err != nil {
		return nil
	}
	want, err := Expected(s)
	if err != nil {
		return []engine.Violation{{File: workspace.ConfigFile, Line: 1, Msg: "无法读取内嵌模板：" + err.Error()}}
	}
	langs := strings.Join(s.Config.Languages, ",")
	if langs == "" {
		langs = "<语言>"
	}
	init := "harness init --lang " + langs
	var paths []string
	for p := range want {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var out []engine.Violation
	local := version.Current()
	for _, p := range paths {
		if got, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(p))); err == nil && version.Release(local) {
			if pin, ok := pinned(got); ok && pin != local {
				out = append(out, engine.Violation{File: p, Line: 1,
					Msg: "CI 固定 " + pin + "，本地 " + local + "；请运行 harness upgrade --dry-run 预览并执行 harness upgrade 平滑升级（或删除 " + p + " 后运行 " + init + " 重新生成 CI 配置）"})
			}
		}
		got, err := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(p)))
		switch {
		case err != nil:
			out = append(out, engine.Violation{File: p, Line: 1, Msg: "缺少生成文件 " + p + "；运行 harness upgrade 或 " + init + " 生成"})
		case !bytes.Equal(got, want[p]):
			out = append(out, engine.Violation{File: p, Line: firstDiff(got, want[p]),
				Msg: p + " 与重新生成的内容不一致；请运行 harness upgrade --dry-run 预览并执行 harness upgrade 平滑升级（或删除后运行 " + init + " 重新生成）"})
		}
	}
	return out
}

// firstDiff 返回两段内容第一处不同所在的行号。
func firstDiff(a, b []byte) int {
	la, lb := strings.Split(string(a), "\n"), strings.Split(string(b), "\n")
	for i := 0; i < len(la) && i < len(lb); i++ {
		if la[i] != lb[i] {
			return i + 1
		}
	}
	if len(la) < len(lb) {
		return len(la)
	}
	return len(lb)
}

var pinRe = regexp.MustCompile(`releases/download/v([^/\s]+)/`)

// pinned 返回 CI 配置中固定的 harness 版本；从源码构建的配置（harness 自身仓库）没有固定版本。
func pinned(ci []byte) (string, bool) {
	if m := pinRe.FindSubmatch(ci); m != nil {
		return string(m[1]), true
	}
	return "", false
}
