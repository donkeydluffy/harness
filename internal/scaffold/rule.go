package scaffold

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/donkeydluffy/harness/internal/adapter"
	"github.com/donkeydluffy/harness/internal/lock"
	"github.com/donkeydluffy/harness/internal/rules/engine"
	"github.com/donkeydluffy/harness/internal/vcs"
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
		default:
			if isHook, issues := VerifyHookFile(p, got); isHook {
				if len(issues) > 0 {
					out = append(out, engine.Violation{File: p, Line: 1,
						Msg: p + " 与重新生成的内容不一致（" + strings.Join(issues, "；") + "）；请运行 harness upgrade --dry-run 预览并执行 harness upgrade 平滑升级（或删除后运行 " + init + " 重新生成）"})
				}
			} else if !bytes.Equal(got, want[p]) {
				out = append(out, engine.Violation{File: p, Line: firstDiff(got, want[p]),
					Msg: p + " 与重新生成的内容不一致；请运行 harness upgrade --dry-run 预览并执行 harness upgrade 平滑升级（或删除后运行 " + init + " 重新生成）"})
			}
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

// VerifyHookFile 判断 path 是否为已注册编程代理的 hook 配置文件，并执行切片语义校验（IF-093，AC-090-1）。
// 供 cfg.02 与 MOD-02 doctor 共用，避免增加 MOD-02 扇出（ADR-055）。
func VerifyHookFile(path string, got []byte) (bool, []string) {
	a, ok := hookAdapterForPath(path)
	if !ok {
		return false, nil
	}
	issues := adapter.VerifyHookConfig(a, got, "harness")
	if len(issues) == 0 {
		return true, nil
	}
	out := make([]string, 0, len(issues))
	for _, iss := range issues {
		if iss.Event != "" && !strings.Contains(iss.Detail, iss.Event) {
			out = append(out, fmt.Sprintf("%s: %s", iss.Event, iss.Detail))
		} else {
			out = append(out, iss.Detail)
		}
	}
	return true, out
}

func hookAdapterForPath(path string) (adapter.Adapter, bool) {
	norm := filepath.ToSlash(strings.TrimSpace(path))
	for _, name := range adapter.Names() {
		a, ok := adapter.Get(name)
		if !ok {
			continue
		}
		if hp, _ := a.HookConfig("harness"); hp == norm {
			return a, true
		}
	}
	return nil, false
}

func hookAdaptersFor(agents []string, binary string) map[string]adapter.Adapter {
	out := map[string]adapter.Adapter{}
	for _, name := range agents {
		if a, ok := adapter.Get(name); ok {
			hp, _ := a.HookConfig(binary)
			if hp != "" {
				out[hp] = a
			}
		}
	}
	return out
}

func collectHookOwned(agents []string, binary string) map[string][]string {
	out := map[string][]string{}
	for _, name := range agents {
		if a, ok := adapter.Get(name); ok {
			hp, _ := a.HookConfig(binary)
			if _, owned, err := adapter.MergeHookConfig(a, nil, binary, nil); err == nil && len(owned) > 0 {
				out[hp] = owned
			}
		}
	}
	return out
}

// readGitBaseline 离线从本地 Git 对象库按 lastUpgradeCommit 取回 relPath 的基线原文（IF-007，AC-090-2）。
// 浅克隆缺失对象或非 Git 仓库时静默返回 nil, false，由调用方安全回退旁路模式。
func readGitBaseline(root, commit, relPath, baseHash string) ([]byte, bool) {
	commit = strings.TrimSpace(commit)
	if commit == "" {
		return nil, false
	}
	repo, err := vcs.Open(root)
	if err != nil {
		return nil, false
	}
	raw, err := repo.FileAt(commit, relPath)
	if err != nil {
		return nil, false
	}
	if baseHash == "" || lock.HashContent(raw) == baseHash {
		return raw, true
	}
	if commits, cerr := repo.Commits(commit + "..HEAD"); cerr == nil {
		for i := len(commits) - 1; i >= 0; i-- {
			if cand, ferr := repo.FileAt(commits[i].Hash, relPath); ferr == nil && lock.HashContent(cand) == baseHash {
				return cand, true
			}
		}
	}
	return raw, true
}

func planHookAction(p string, ag adapter.Adapter, binary string, diskBytes []byte, diskExists bool, targetBytes []byte, mode fs.FileMode, baseHash string, prevOwned []string, force bool, hookOwned map[string][]string, mergedTargets map[string][]byte) ManagedAction {
	var existing []byte
	if diskExists {
		existing = diskBytes
	}
	merged, owned, err := adapter.MergeHookConfig(ag, existing, binary, prevOwned)
	if err != nil {
		_, freshOwned, _ := adapter.MergeHookConfig(ag, nil, binary, nil)
		hookOwned[p] = freshOwned
		mergedTargets[p] = targetBytes
		curHash := lock.HashContent(diskBytes)
		targetHash := lock.HashContent(targetBytes)
		if force {
			return ManagedAction{Path: p, Action: ActionUpdate, BaseHash: baseHash, CurrentHash: curHash, TargetHash: targetHash, Content: targetBytes, Mode: mode, Diff: unifiedDiff(string(diskBytes), string(targetBytes), p), OwnedHooks: freshOwned}
		}
		return ManagedAction{Path: p, Action: ActionConflict, BaseHash: baseHash, CurrentHash: curHash, TargetHash: targetHash, Content: targetBytes, Mode: mode, Diff: unifiedDiff(string(diskBytes), string(targetBytes), p), SidecarPath: p + ".harness-new", MergeSummary: err.Error(), OwnedHooks: freshOwned}
	}
	hookOwned[p] = owned
	mergedTargets[p] = merged
	mergedHash := lock.HashContent(merged)
	if !diskExists {
		return ManagedAction{Path: p, Action: ActionCreate, TargetHash: mergedHash, Content: merged, Mode: mode, Diff: unifiedDiff("", string(merged), p), OwnedHooks: owned}
	}
	curHash := lock.HashContent(diskBytes)
	if curHash == mergedHash {
		return ManagedAction{Path: p, Action: ActionSync, BaseHash: baseHash, CurrentHash: curHash, TargetHash: mergedHash, OwnedHooks: owned}
	}
	return ManagedAction{Path: p, Action: ActionUpdate, BaseHash: baseHash, CurrentHash: curHash, TargetHash: mergedHash, Content: merged, Mode: mode, Diff: unifiedDiff(string(diskBytes), string(merged), p), OwnedHooks: owned}
}

func planConflictAction(root, p, strategy string, curManifest *lock.Manifest, diskBytes, targetBytes []byte, mode fs.FileMode, baseHash, curHash, targetHash string) ManagedAction {
	if strategy == "sidecar" {
		return ManagedAction{Path: p, Action: ActionConflict, BaseHash: baseHash, CurrentHash: curHash, TargetHash: targetHash, Content: targetBytes, Mode: mode, Diff: unifiedDiff(string(diskBytes), string(targetBytes), p), SidecarPath: p + ".harness-new", MergeSummary: "按 --conflict=sidecar 策略生成旁路参考文件"}
	}
	if curManifest != nil {
		if baseBytes, ok := readGitBaseline(root, curManifest.LastUpgradeCommit, p, baseHash); ok {
			if lock.HashContent(baseBytes) == targetHash {
				return ManagedAction{Path: p, Action: ActionConflict, BaseHash: baseHash, CurrentHash: curHash, TargetHash: targetHash, Content: targetBytes, Mode: mode, Diff: unifiedDiff(string(diskBytes), string(targetBytes), p), SidecarPath: p + ".harness-new", MergeSummary: "上游模板相对基线未变化，检测到本地偏离，已生成旁路参考文件"}
			}
			mres := Merge3(baseBytes, diskBytes, targetBytes)
			if !mres.Conflicted {
				mergedHash := lock.HashContent(mres.Content)
				if mergedHash == curHash {
					return ManagedAction{Path: p, Action: ActionSync, BaseHash: baseHash, CurrentHash: curHash, TargetHash: targetHash, MergeSummary: mres.Summary}
				}
				return ManagedAction{Path: p, Action: ActionMerge, BaseHash: baseHash, CurrentHash: curHash, TargetHash: targetHash, Content: mres.Content, Mode: mode, Diff: unifiedDiff(string(diskBytes), string(mres.Content), p), MergeSummary: mres.Summary}
			}
			return ManagedAction{Path: p, Action: ActionConflict, BaseHash: baseHash, CurrentHash: curHash, TargetHash: targetHash, Content: targetBytes, Mode: mode, Diff: unifiedDiff(string(diskBytes), string(targetBytes), p), SidecarPath: p + ".harness-new", ConflictLines: mres.ConflictLines, MergeSummary: mres.Summary}
		}
	}
	return ManagedAction{Path: p, Action: ActionConflict, BaseHash: baseHash, CurrentHash: curHash, TargetHash: targetHash, Content: targetBytes, Mode: mode, Diff: unifiedDiff(string(diskBytes), string(targetBytes), p), SidecarPath: p + ".harness-new", MergeSummary: "未找到本地 Git 基线对象，已回退旁路参考文件模式"}
}
